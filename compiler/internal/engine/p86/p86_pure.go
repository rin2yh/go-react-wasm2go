package p86

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p85"
	"unsafe"
)

func Fn3034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ai, b, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, f, aK, aL int32
	var aM, aN, aO, aP, aQ, o, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, p, a3, a4, a5, a6, g, h, q, a7, a8, a9, ba, r, bb int32
	var s, bc, bd, be, bf int32
	var c, bg, bh, bi, bj, t, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int64
	var bu, bv, u, bw, bx, by, bz, bA, v, bB, bC, bD, bE, w, bF, bG int64
	var bH, bI, x, bJ, bK, bL, bM, y, bN, bO, bP, bQ, z, bR, bS, bT int64
	var bU, A, B, bV, bW, bX, C, D, bY, bZ, b0, b1, b2, b3, E, i int64
	var F, G, b4, j, b5, b6, b7, b8, b9, ca, H, I, cb, cc, cd, ce int64
	var cf, cg, e, J, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs int64
	var ct, cu, cv, cw, cx, cy, K, L, N, O, cz, cA, cB, cC, cD, cE int64
	var cF, cG, P, cH, cI, cJ, cK, cL, cM, cN, cO, cP, Q, R, cQ, cR int64
	var cS, cT, cU, cV, cW, cX, k, cY, cZ, c0, S, T, U, c1, V, c2 int64
	var c3, c4 int64
	var c5, W, X, c6, Y, Z, aa, l, ab, n, ac, ad, ae, af, ag, c7 float64
	var c8, c9, da, db, ah, d float64
	ai = m.G0
	b = ai - 3296
	m.G0 = b
	if 33030144 <= uint32(b+1232) {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aj-(b+1232)) < 131073 {
		goto f
	}
	Fn8678(m, b+1232)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
f:
	c = 0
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
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bh
	Fn10157(m, b+1216, b+912, 146936, 4257528)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+1224))
	if am != 72 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 1
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	ao = *(*int32)(unsafe.Add(a, uint32(an+base.I32_trunc_sat_f64_u(c5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(ao)
q:
	t = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if 1 < uint64(t+-1) {
		goto r
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) != 1 {
		goto d
	}
s:
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bv
	Fn10157(m, b+3280, b+864, 146936, 4257744)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = u
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bw
	if base.I32_wrap_i64(u) != 72 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 1
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+base.I32_trunc_sat_f64_u(c6))))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(ax)
u:
	v = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if 1 < uint64(v+-1) {
		goto v
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto g
	}
h:
	d = float64(1)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 3296
	return
a:
	return
p:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bj
	Fn9872(m, b+1200, b+896)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto q
i:
	d = float64(0)
	goto b
j:
	Fn10017(m, 42, 97192)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bp
	Fn10157(m, b+1168, b+32, 146936, 4257600)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+1192))
	if as == 0 {
		goto w
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b))) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	Fn9166(m, b+1152, b+16, 146936, b, 4257672, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto h
r:
	if t == 0 {
		goto d
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bl
	aq = Fn10003(m, b+880)
	a = m.M
	if aq != 0 {
		goto s
	}
	goto d
w:
	Fn10017(m, 42, 96824)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = by
	Fn9872(m, b+3280, b+848)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bA
	goto u
g:
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bE
	Fn3035(m, b+3280, b+816)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	if 1 < uint64(w+-1) {
		goto x
	}
	l = float64(0)
	ab = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	if base.F64_gt(ab, l)|base.F64_lt(ab, l) == 1 {
		d = l
		goto b
	}
k:
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bI
	Fn3035(m, b+3280, b+784)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	if 1 < uint64(x+-1) {
		goto y
	}
	n = float64(0)
	ac = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	if base.F64_gt(ac, n)|base.F64_lt(ac, n) != 1 {
		goto e
	}
	d = n
	goto b
v:
	aa = float64(1)
	if v == 0 {
		d = aa
		goto b
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bC
	az = Fn10003(m, b+832)
	a = m.M
	if az == 0 {
		d = aa
		goto b
	}
	goto g
x:
	if w == 0 {
		goto k
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bG
	aB = Fn10003(m, b+800)
	a = m.M
	if aB != 0 {
		goto i
	}
	goto k
e:
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bM
	Fn3036(m, b+3280, b+752)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	if 1 < uint64(y+-1) {
		goto z
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto l
	}
c:
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cX
	Fn10157(m, b+3280, b+128, 146936, 4258968)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = k
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cY
	if k == 0 {
		goto j
	}
	if k != 7 {
		goto A
	}
	db = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	if base.I32_trunc_sat_f64_u(db) == 0 {
		goto j
	}
A:
	r = 0
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	s = Fn10106(m, r, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb+s))) = r
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c0
	Fn10157(m, b+3280, b+112, 146936, 4259040)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ah = base.F64_convert_i32_u(s)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = ah
	S = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = T
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c1
	Fn9212(m, b+3280, b+96, b+80)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ah
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c4
	Fn9899(m, b+3280, b+64, b+48)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto h
y:
	if x == 0 {
		goto e
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bK
	aD = Fn10003(m, b+768)
	a = m.M
	if aD != 0 {
		goto i
	}
	goto e
l:
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bQ
	Fn3036(m, b+3280, b+720)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	if 1 < uint64(z+-1) {
		goto B
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) == 1 {
		goto m
	}
n:
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cg
	Fn10157(m, b+3280, b+448, 146936, 4258680)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = e
	J = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = J
	if e == 0 {
		goto C
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	o = base.I32_trunc_sat_f64_u(c9)
	if e != 7 {
		goto o
	}
	if o != 0 {
		goto o
	}
C:
	Fn10017(m, 42, 97192)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if y == 0 {
		goto c
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bO
	aF = Fn10003(m, b+736)
	a = m.M
	if aF == 0 {
		goto c
	}
	goto l
m:
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bU
	Fn10157(m, b+3280, b+688, 146936, 4258464)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = B
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	f = aJ + l1
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(f)+112)))
	c7 = *(*float64)(unsafe.Add(a, uint32(f)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bX
	Fn10157(m, b+1152, b+672, 146936, 4258536)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = C
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = C
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bZ
	Fn9878(m, b+1136, b+656, b+640)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b1
	Fn10157(m, b+1120, b+624, 147544, 4258608)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = b3
	E = int64(*(*uint8)(unsafe.Add(a, uint32(f)+128)))
	c8 = *(*float64)(unsafe.Add(a, uint32(f)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = c8
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = i
	F = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = E
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b4
	Fn9870(m, b+1072, b+608, b+592, b+576)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ca
	Fn9876(m, b+1056, b+560, b+544, b+528, b+512)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = H
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = H
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ce
	Fn9873(m, b+3280, b+496, b+480, b+464)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto c
B:
	if z == 0 {
		goto n
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bS
	aH = Fn10003(m, b+704)
	a = m.M
	if aH == 0 {
		goto n
	}
	goto m
o:
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ci
	Fn10157(m, b+1184, b+432, 146936, 4258752)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+1192))
	if aT != 72 {
		goto D
	}
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	da = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+base.I32_trunc_sat_f64_u(da))+12))
	if aW == aU {
		goto E
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ck
	Fn10157(m, b+1136, b+368, 212672, 4258824)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = co
	Fn9881(m, b+1152, b+352, b+336)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
F:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cs
G:
	if base.I32_wrap_i64(e) != 72 {
		goto H
	}
	a2 = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	a3 = *(*int32)(unsafe.Add(a, uint32(p+o)+12))
	if a3 == a2 {
		goto I
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	Fn10157(m, b+3280, b+240, 435512, 4258896)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cC
	Fn9870(m, b+3280, b+224, b+208, b+192)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cE
J:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cN
	goto c
D:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cu
	Fn10157(m, b+1104, b+416, 212672, 6241776)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cy
	Fn9881(m, b+1168, b+400, b+384)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto G
E:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cq
	Fn8737(m, b+1152, b+320)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto F
H:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cP
	Fn10157(m, b+1088, b+304, 435512, 6241848)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Q
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cT
	Fn9870(m, b+3280, b+288, b+272, b+256)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cV
	goto c
I:
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	g = Fn10049(m, a6, 72)
	a = m.M
	h = p + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + 16
	q = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cG
	Fn10109(m, g, q, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(g)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cJ
	Fn8742(m, b+3280, b+160, b+144)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cL
	goto J
}
func Fn5809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ec, b, ed, ee, f, H, i, ef, eg, am, an, D, I, eh, h, ao int32
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, N, ap, O, j, aq int32
	var et, eu, ev, P, ew, ex, ey, ar, ez, eA, eB, eC, eD, eE, J, E int32
	var eF, as, eG, eH, at, Q, eI, eJ, eK, eL, eM, eN, R, eO, eP, eQ int32
	var au, S, d, av, eR, eS, eT, T, eU, eV, eW, aw, eX, eY, eZ, e int32
	var e0, e1, q, g, e2, e3, e4, ax, e5, e6, e7, e8, e9, fa, fb, fc int32
	var ay, fd, fe, ff, fg, fh, fi, fj, fk, az, fl, fm, aA, fn, fo, fp int32
	var aB, fq, aC, aD, fr, fs, ft, fu, fv, aE, fw, fx, fy, fz, fA, fB int32
	var fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR int32
	var aF, aG, aH, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4 int32
	var f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, aI, aJ, gh, U int32
	var gi, gj, aK, k, gk, gl, aL, gm, gn, aM, r, gp, gq, aN, gr, gs int32
	var gt, gu, gv, aO, V, gw, gx, F, W, gy, gz, aP, l, gA, gB, aQ int32
	var gC, gD, aR, s, gE, gF, aS, gG, gH, gI, gJ, gK, gL, gM, gN, gO int32
	var aT, aU, gP, aV, t, aW, gQ, gR, gS, gT, gU, aX, n, aY, aZ, gV int32
	var gW, gX, gY, gZ, g0, g1, g2, a0, a1, g3, a2, u, a3, g4, g5, g6 int32
	var g7, g8, a4, o, a5, a6, g9, ha, hb, hc, hd int32
	var c, a7, he, hf, a8, hg, hh, hi, hj, hk, a9, hl, hm, hn, ho, hp int64
	var hq, hr, hs, ba, bb, ht, hu, hv, hw, hx, hy, bc, bd, hz, be, hA int64
	var hB, bf, bg, bh, bi, v, hC, hD, hE, hF, w, bj, bk, hG, hH, hI int64
	var hJ, hK, hL, hM, bl, bm, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW int64
	var bn, bo, hX, bp, hY, hZ, X, bq, br, h0, h1, bs, bt, Y, bu, h2 int64
	var h3, h4, h5, h6, K, x, bv, bw, bx, h7, h8, by, bz, h9, ia, ib int64
	var bA, Z, ic, bB, id, ie, bC, aa, ab, ig, ih, ii, ij, bD, bE, bF int64
	var ik, il, im, in, A, y, io, ip, iq, ir, z, bG, bH, is, it, iu int64
	var iv, iw, ix, bI, bJ, iy, bK, iz, ac, ad, bL, bM, bN, iA, iB, bO int64
	var iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, bP, bQ, iO, iP int64
	var bR, iQ, iR, bS, bT, bU, bV, bW, bX, bY, bZ, iS, iT, b0, b1, iU int64
	var iV, b2, b3, iW, iX, b4, b5, iY, b6, b7, iZ, i0, b8, b9, ae, i1 int64
	var ca, cb, i2, i3, cc, i4, i5, cd, ce, af, ag, cf, cg, ch, i6, i7 int64
	var i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, ci, cj int64
	var ck, cl, cm, cn, jm, jn, jo, jp, jq, jr, js, jt, co, cp, cq, cr int64
	var cs, ct, ju, jv, cu, jw, jx, cv, jy, jz, ah, jA, B, cw, cx, cy int64
	var jB, ai, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, cz, cA, aj, ak int64
	var jM, jN, jO, jP, jQ, jR, L, jS, jT, jU, jV, jW, jX, cB, jY, jZ int64
	var j0, j1, cC, cD, cE, cF, j2, j3, p, j4, j5, j6, j7, j8, j9, cG int64
	var cH, cI, cJ, ka, kb, cK, kc, kd, ke, kf, cL, cM, cN, cO, cP, cQ int64
	var kg, kh, cR, ki, kj, cS, cT, kk, cU, cV, kl, km, cW, cX, cY, cZ int64
	var kn, ko, kp, c0, kq, kr, ks, kt, ku, c1, kv, kw, kx, ky, kz, kA int64
	var kB, kC, kD, kE, kF, kG, kH, c2, c3, c4, kI, kJ, kK, kL, kM, kN int64
	var kO, kP, kQ, kR, kS, c5, c6, kT, kU, kV, c7, kW, kX, kY, kZ, k0 int64
	var c8, k1, k2, k3, k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf int64
	var c9, da, db, dc, lg, lh, dd, li, lj, de, df, dg, dh, di, lk, dj int64
	var dk, ll, lm, dl, ln, lo, lp, lq, lr, ls, lt, lu, lv, dm, dn, do int64
	var dp, lw, lx, ly, lz, lA, dq, lB, lC, lD, lE, lF, lG, lH, lI, lJ int64
	var lK, lL, lM, lN, lO, lP, lQ, lR, dr, ds, lS, lT, dt, lU, lV, du int64
	var dv, dw, dx, dy, lW, dz, dA, lX, lY, dB, lZ, l7, l8, l9, ma, mb int64
	var mc, md, me, dC, dD, dE, dF, mf, mg, dG, dH, mh, mi, mj, dI, mk int64
	var ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my int64
	var mz, mA, mB, dJ, dK, mC, dL, mD, dM, dN, mE, mF, mG, mH, mI, mJ float64
	var al, dO, C, mK, dP, dQ, mL, mM, dR, dS, dT, dU, mN, dV, dW, dX float64
	var dY, dZ, G, d0, d1, d2, d3, mO, d4, d5, mP, mQ, d6, mR, mS, mT float64
	var mU, d7, mV, d8, d9, mW, mX, mY, mZ, ea, eb, m0, m1, m2, m3 float64
	ec = m.G0
	b = ec - 6352
	m.G0 = b
	if 33030144 <= uint32(b+4288) {
		goto v
	}
	ed = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ed-(b+4288)) < 131073 {
		goto v
	}
	Fn8678(m, b+4288)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
v:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = c
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	H = Fn10114(m, l2, 1)
	a = m.M
	i = f + H
	mz = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = mz
	a7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(a7)
	if uint32(base.I32_wrap_i64(a7)) < 3 {
		goto G
	}
	Fn10056(m, H)
	a = m.M
G:
	ef = *(*int32)(unsafe.Add(a, uint32(i)))
	he = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = hf
	Fn5854(m, b+4272, ef, b+3136)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 37
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = base.F64_convert_i32_u(am)
	an = f + am
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(an)+1120)))
	mA = *(*float64)(unsafe.Add(a, uint32(an)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = mA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = a8
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = hg
	D = b + 3728
	I = b + 3120
	eh = m.G0
	h = eh - 48
	m.G0 = h
	ao = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if ao == 6 {
		goto H
	}
	if ao != 33 {
		goto I
	}
	hh = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = hi
	Fn8721(m, h+32, h+16)
	a = m.M
	hj = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h))) = hk
	Fn8779(m, D, h)
	a = m.M
w:
	m.G0 = h + 48
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	if 1 < uint64(a9+-1) {
		goto J
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	dK = float64(0)
	if base.F64_gt(dJ, dK)|base.F64_lt(dJ, dK) == 1 {
		goto x
	}
y:
	Fn10017(m, 42, 243456)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
H:
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	ei = *(*int32)(unsafe.Add(a, _consts[1]))
	mB = *(*float64)(unsafe.Add(a, uint32(I)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei+base.I32_trunc_sat_f64_u(mB))))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+uint32(_consts[27]))))
	*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_convert_i32_u(int32(uint32(ek)>>4) & 1)
	goto w
I:
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(D))) = 0
	goto w
x:
	Fn9120(m, b+4208, 4)
	a = m.M
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ho
	Fn10157(m, b+4192, b+3088, 376, 5042616)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = hs
	Fn9306(m, b+6336, b+3072, b+3056)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = -2251799813685248
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bb
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bb
	Fn9895(m, b+4256, b+3040, b+3024, b+3008, 0, b+3720)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = hw
	Fn10157(m, b+4240, b+2992, 127048, 5042688)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = hy
	Fn10157(m, b+4224, b+2976, 622128, 5042760)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bd
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = hz
	be = bd & 4294967295
	if be == 72 {
		goto K
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = hB
	Fn9115(m, b+6336, b+2960)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bf
	Fn10116(m, b+2944)
	a = m.M
K:
	es = 0
	N = *(*int32)(unsafe.Add(a, _consts[30]))
	mC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	ap = base.I32_trunc_sat_f64_u(mC)
	O = f + ap
	bh = be
	bi = 7
	dL = float64(0)
	j = es
L:
	if base.I32_wrap_i64(bh) != 72 {
		goto M
	}
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	if aq <= j {
		goto f
	}
	if uint32(aq) <= uint32(j) {
		goto g
	}
	et = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(et) <= uint32(j) {
		goto g
	}
	eu = *(*int32)(unsafe.Add(a, uint32(O)+4))
	v = *(*int64)(unsafe.Add(a, uint32(f+eu+j<<3)))
	if v == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(v) {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = v
h:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bo
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = hX
	if base.I32_wrap_i64(bo) != 0 {
		goto O
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3704)) = base.F64_convert_i32_u(ap)
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bp
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = hY
	Fn9424(m, b+4160, b+2800, j)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
O:
	J = j + 1
i:
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = hZ
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = X
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bq
	E = base.I32_wrap_i64(bq)
	if uint32(E+-80) < 12 {
		bv = X
		goto z
	}
	mF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	br = 0
	if E == 72 {
		K = br
		goto j
	}
	if E == 195 {
		K = br
		goto j
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = h1
	Fn9115(m, b+6336, b+2784)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bs
	Fn10116(m, b+2768)
	a = m.M
	mG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	as = base.I32_trunc_sat_f64_u(mG)
	Y = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	bu = Y & 4294967295
	if bu != 0 {
		goto P
	}
	if as == 0 {
		K = Y
		goto j
	}
P:
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = h3
	Fn8912(m, b+6336, b+2736)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = h5
	Fn9207(m, b+6336, b+2720)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	mH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	R = base.B2i32(bu == 0) | base.B2i32(as != 0)
	aa = h6
	al = mH
	ab = Y
A:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = al
	if ab != 0 {
		goto Q
	}
	if R == 0 {
		goto R
	}
Q:
	Fn10117(m)
	a = m.M
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ih
	Fn9116(m, b+6336, b+2640)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
R:
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ij
	Fn10157(m, b+6336, b+2624, 622176, 5042832)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bE
	dO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = dO
	bF = bE & 4294967295
	if bF == 72 {
		goto S
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = il
	Fn9115(m, b+4112, b+2608)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = in
	Fn10116(m, b+2592)
	a = m.M
S:
	au = base.I32_trunc_sat_f64_u(dO)
	S = f + au
	d = 0
	A = bi
	C = dL
b:
	if bF != 72 {
		goto T
	}
	av = *(*int32)(unsafe.Add(a, uint32(S)))
	if av <= d {
		goto k
	}
	if uint32(av) <= uint32(d) {
		goto l
	}
	eR = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(eR) <= uint32(d) {
		goto l
	}
	eS = *(*int32)(unsafe.Add(a, uint32(S)+4))
	y = *(*int64)(unsafe.Add(a, uint32(f+eS+d<<3)))
	if y == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(y) {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = y
m:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = bJ
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = iy
	if base.I32_wrap_i64(bJ) != 0 {
		goto V
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3624)) = base.F64_convert_i32_u(au)
	bK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bK
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = iz
	Fn9424(m, b+4080, b+2528, d)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
V:
	e = d + 1
n:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ac
	Fn10157(m, b+6336, b+2512, 3152, 5042904)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bL
	Fn10157(m, b+4048, b+2496, 139696, 5042976)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4056))
	if q|128 != 195 {
		d = e
		goto b
	}
	mM = *(*float64)(unsafe.Add(a, uint32(b)+4048))
	g = f + base.I32_trunc_sat_f64_u(mM)
	e2 = *(*int32)(unsafe.Add(a, uint32(g)))
	switch e2 + -9 {
	case 0:
		goto W
	case 1:
		goto X
	default:
		d = e
		goto b
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto aa
	case 9:
		goto ab
	}
J:
	if a9 == 0 {
		goto y
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = hm
	el = Fn10003(m, b+3104)
	a = m.M
	if el == 0 {
		goto y
	}
	goto x
g:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bn
	goto h
f:
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if hI != 0 {
		goto ac
	}
	mE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if base.I32_trunc_sat_f64_u(mE) == 0 {
		goto ad
	}
ac:
	Fn10117(m)
	a = m.M
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = hK
	Fn9116(m, b+6336, b+2896)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
ad:
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = hM
	Fn10157(m, b+6336, b+2880, 631168, 5047296)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bl
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = hO
	Fn9881(m, b+6336, b+2864, b+2848)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = hQ
	eD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eD == 0 {
		goto ae
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = hU
	Fn10004(m, l0, b+2832, b+2816)
	a = m.M
af:
	m.G0 = b + 6352
	return
M:
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = hD
	Fn9207(m, b+6336, b+2928)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = hF
	mD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	P = f + base.I32_trunc_sat_f64_u(mD)
	ew = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(ew) < 3 {
		goto o
	}
	ex = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(ex) <= 2 {
		goto o
	}
	ey = *(*int32)(unsafe.Add(a, uint32(P)+4))
	w = *(*int64)(unsafe.Add(a, uint32(f+ey)+16))
	if w == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(w) {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = w
p:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	if 1 < uint64(bk+-1) {
		goto ah
	}
	dM = *(*float64)(unsafe.Add(a, uint32(b)+3688))
	dN = float64(0)
	if base.F64_gt(dM, dN)|base.F64_lt(dM, dN) != 1 {
		J = j
		goto i
	}
	goto f
N:
	if v&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto h
o:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = bj
	goto p
ag:
	if w&4398046511104 != 0 {
		ar = b + 3688
		*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto p
ah:
	if bk == 0 {
		J = j
		goto i
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = hH
	ez = Fn10003(m, b+2912)
	a = m.M
	if ez == 0 {
		J = j
		goto i
	}
	goto f
ae:
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hW
	goto af
d:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Z
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ic
	if base.I32_wrap_i64(Z) != 0 {
		bC = Z
		goto ai
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3672)) = base.F64_convert_i32_u(at)
	bB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bB
	id = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = id
	Fn9424(m, b+4128, b+2752, 1)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	bC = ie
ai:
	mJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	R = 0
	aa = bC
	al = mJ
	ab = K
	goto A
q:
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bA
	goto d
z:
	if E&-129 != 67 {
		goto aj
	}
	bw = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = bw
	bx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bx
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = h8
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bx
	Fn9060(m, b+6336, b+2672, b+2656)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
ak:
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	mI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	R = 0
	aa = ib
	al = mI
	ab = bv
	goto A
j:
	if E != 72 {
		bv = K
		goto z
	}
	at = base.I32_trunc_sat_f64_u(mF)
	Q = f + at
	eI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(eI) < 2 {
		goto q
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(eJ) <= 1 {
		goto q
	}
	eK = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	x = *(*int64)(unsafe.Add(a, uint32(f+eK)+8))
	if x == 0 {
		goto q
	}
	if !(18444492273895866367 < uint64(x)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = x
		goto d
	}
	if x&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto d
aj:
	by = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = by
	bz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = bz
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bz
	Fn9878(m, b+6336, b+2704, b+2688)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto ak
l:
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bI
	goto m
k:
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if iu != 0 {
		goto al
	}
	mL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if base.I32_trunc_sat_f64_u(mL) == 0 {
		goto am
	}
al:
	Fn10117(m)
	a = m.M
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = iw
	Fn9116(m, b+6336, b+2544)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
am:
	ix = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))))
	bh = ix
	bi = A
	dL = C
	j = J
	goto L
T:
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = ip
	Fn9207(m, b+6336, b+2576)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = ir
	mK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	T = f + base.I32_trunc_sat_f64_u(mK)
	eU = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(eU) < 3 {
		goto r
	}
	eV = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(eV) <= 2 {
		goto r
	}
	eW = *(*int32)(unsafe.Add(a, uint32(T)+4))
	z = *(*int64)(unsafe.Add(a, uint32(f+eW)+16))
	if z == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(z) {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = z
s:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	if 1 < uint64(bH+-1) {
		goto ao
	}
	dP = *(*float64)(unsafe.Add(a, uint32(b)+3608))
	dQ = float64(0)
	if base.F64_gt(dP, dQ)|base.F64_lt(dP, dQ) != 1 {
		e = d
		goto n
	}
	goto k
U:
	if y&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto m
r:
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = bG
	goto s
an:
	if z&4398046511104 != 0 {
		aw = b + 3608
		*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3608)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto s
ao:
	if bH == 0 {
		e = d
		goto n
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = it
	eX = Fn10003(m, b+2560)
	a = m.M
	if eX == 0 {
		e = d
		goto n
	}
	goto k
e:
	if base.I32_wrap_i64(A) != 7 {
		goto ap
	}
	if base.I32_trunc_sat_f64_u(C) == 0 {
		goto aq
	}
ap:
	de = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = de
	Fn10157(m, b+6336, b+2288, 593312, 5046648)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = 37
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+3968)) = base.F64_convert_i32_u(aT)
	aU = f + aT
	di = int64(*(*uint8)(unsafe.Add(a, uint32(aU)+1104)))
	mW = *(*float64)(unsafe.Add(a, uint32(aU)+1096))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = mW
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = di
	lk = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = lk
	Fn10157(m, b+6336, b+2272, 465008, 5046720)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = dj
	aV = 4
	Fn9120(m, b+6336, aV)
	a = m.M
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = lm
	mX = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	t = f + base.I32_trunc_sat_f64_u(mX)
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 130270147
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = 4693997589186478080
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 4693997383028047872
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = 4693998138942291968
	*(*int64)(unsafe.Add(a, uint32(t)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(aV)
	aW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	if aW != 0 {
		goto ar
	}
	gQ = Fn10115(m, 669800)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = base.F64_convert_i32_u(gQ)
	dl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = dl
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = lp
	Fn9394(m, b+6336, b+2256, 2427072, b+2240)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
as:
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = lv
	Fn9870(m, b+6336, b+2224, b+2208, b+2192)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dm
	Fn10157(m, b+6336, b+2176, 593496, 5046792)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = do
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = lx
	Fn10157(m, b+3824, b+2160, 128032, 5046864)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	ly = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = lz
	aX = 3
	Fn9120(m, b+3776, aX)
	a = m.M
	mY = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	n = f + base.I32_trunc_sat_f64_u(mY)
	aY = 195
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(aY)
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4688354277037441024
	mZ = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = mZ
	lA = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(lA)
	*(*uint8)(unsafe.Add(a, uint32(n)+18)) = uint8(aY)
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = 4694001162599268352
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aX)
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	if aZ != 0 {
		goto at
	}
	gV = Fn10115(m, 669888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = base.F64_convert_i32_u(gV)
	dq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = dq
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = lD
	Fn9394(m, b+6336, b+2144, 2427144, b+2128)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
au:
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = lJ
	Fn9870(m, b+3760, b+2112, b+2096, b+2080)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	lK = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = lP
	Fn9870(m, b+6336, b+2064, b+2048, b+2032)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	d = e
	goto b
t:
	le = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = lf
	Fn10157(m, b+6336, b+2368, 183536, 5046504)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c9
	Fn10157(m, b+6336, b+2352, 111736, 5046576)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = dc
	lg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = lh
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = db
	Fn9886(m, b+3232, b+2336, b+2320)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	if 1 < uint64(dd+-1) {
		goto av
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	d9 = float64(0)
	if base.F64_gt(d8, d9)|base.F64_lt(d8, d9) != 1 {
		d = e
		goto b
	}
	goto e
aw:
	if ch == 0 {
		goto t
	}
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ld
	gJ = Fn10003(m, b+2384)
	a = m.M
	if gJ != 0 {
		goto e
	}
	goto t
c:
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = base.F64_convert_i32_s(F)
	W = Fn10106(m, 0, 2)
	a = m.M
	kR = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = kS
	Fn10157(m, b+6336, b+1536, 3152, 5046144)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = c5
	Fn10157(m, b+3872, b+1520, 128032, 5046216)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = kU
	aP = 3
	Fn9120(m, b+3840, aP)
	a = m.M
	mT = *(*float64)(unsafe.Add(a, uint32(b)+3840))
	l = f + base.I32_trunc_sat_f64_u(mT)
	gA = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(gA)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4688354277037441024
	mU = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = mU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(kV)
	gB = 7
	*(*uint8)(unsafe.Add(a, uint32(l)+18)) = uint8(gB)
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	if aQ != 0 {
		goto ax
	}
	gC = Fn10115(m, 669328)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = base.F64_convert_i32_u(gC)
	c7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c7
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = kY
	Fn9394(m, b+6336, b+1504, 2426928, b+1488)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
ay:
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = k0
	Fn10112(m, W, 0, b+1472)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+W))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = 72
	d7 = base.F64_convert_i32_u(W)
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = d7
	aR = 3
	Fn9120(m, b+3808, aR)
	a = m.M
	mV = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	s = f + base.I32_trunc_sat_f64_u(mV)
	gE = 195
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(gE)
	gF = 18439
	*(*uint16)(unsafe.Add(a, uint32(s)+17)) = uint16(gF)
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = 4693996008638513152
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(s)+40)) = d7
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(aR)
	aS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	if aS != 0 {
		goto az
	}
	gG = Fn10115(m, 669368)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(gG)
	c8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c8
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = k3
	Fn9394(m, b+6336, b+1456, 2427000, b+1440)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
aA:
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = lb
	Fn9876(m, b+6336, b+1424, b+1408, b+1392, b+1376)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	d = e
	A = 7
	C = float64(0)
	goto b
aB:
	aO = base.I32_wrap_i64(ae)
	V = base.I32_wrap_i64(ca)
	if V&-129 != 67 {
		goto B
	}
	if aO&-129 != 67 {
		goto B
	}
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = kM
	gw = Fn10130(m, b+1568, b+1552)
	a = m.M
	F = gw
	goto c
aC:
	cR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = cR
	ki = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = kj
	cS = 4693597229515014144
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cR
	gg = Fn10130(m, b+1328, b+1312)
	a = m.M
	if gg == 0 {
		d = e
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 37
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = base.F64_convert_i32_u(aI)
	aJ = f + aI
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(aJ)+1120)))
	mO = *(*float64)(unsafe.Add(a, uint32(aJ)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = mO
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cT
	kk = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = kk
	Fn10157(m, b+6336, b+1296, 487464, 5045568)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = 2
	if base.I32_trunc_sat_f64_u(C) != 0 {
		goto aD
	}
	d4 = float64(1)
aE:
	if base.I32_wrap_i64(A) == 7 {
		goto aF
	}
	d5 = float64(0)
aG:
	*(*float64)(unsafe.Add(a, uint32(b)+3968)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = cU
	U = Fn10106(m, 0, 2)
	a = m.M
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = km
	Fn10157(m, b+6336, b+1280, 3152, 5045640)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cW
	Fn10157(m, b+6336, b+1264, 128032, 5045712)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = cY
	aK = 3
	Fn9120(m, b+6336, aK)
	a = m.M
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = ko
	mP = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	k = f + base.I32_trunc_sat_f64_u(mP)
	gk = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(gk)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4688354277037441024
	mQ = *(*float64)(unsafe.Add(a, uint32(b)+3920))
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = mQ
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(kp)
	gl = 7
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(gl)
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aK)
	aL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	if aL != 0 {
		goto aH
	}
	gm = Fn10115(m, 669168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = base.F64_convert_i32_u(gm)
	c0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c0
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ks
	Fn9394(m, b+6336, b+1248, 2426784, b+1232)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
aI:
	kt = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ku
	Fn10112(m, U, 0, b+1216)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+U))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 72
	d6 = base.F64_convert_i32_u(U)
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = d6
	aM = 3
	Fn9120(m, b+3856, aM)
	a = m.M
	mR = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	r = f + base.I32_trunc_sat_f64_u(mR)
	gp = 195
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(gp)
	gq = 18439
	*(*uint16)(unsafe.Add(a, uint32(r)+17)) = uint16(gq)
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 4693994909126885376
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(r)+40)) = d6
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(aM)
	aN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	if aN != 0 {
		goto aJ
	}
	gr = Fn10115(m, 669208)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_convert_i32_u(gr)
	c1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c1
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = kx
	Fn9394(m, b+6336, b+1200, 2426856, b+1184)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
aK:
	ky = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = kF
	Fn9876(m, b+6336, b+1168, b+1152, b+1136, b+1120)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	kG = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = kH
	Fn10157(m, b+6336, b+1104, 3152, 5045784)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c2
	Fn10157(m, b+6336, b+1088, 633248, 5045856)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = c4
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = kI
	mS = *(*float64)(unsafe.Add(a, uint32(b)+4016))
	d = e
	A = c4
	C = mS
	goto b
C:
	aF = 0
	aG = Fn10106(m, aF, 2)
	a = m.M
	aH = f + aG
	*(*int32)(unsafe.Add(a, uint32(aH))) = aF
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = jz
	Fn10157(m, b+6336, b+1040, 3152, 5044416)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = ah
	jA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = 72
	dZ = base.F64_convert_i32_u(aG)
	*(*float64)(unsafe.Add(a, uint32(b)+3448)) = dZ
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = B
	fT = *(*int32)(unsafe.Add(a, uint32(i)))
	G = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	cw = ah + -1
	if 3 < uint64(cw) {
		goto u
	}
	switch base.I32_wrap_i64(cw) {
	default:
	case 1, 2:
		goto u
	case 3:
		goto aL
	}
	cx = base.I64_reinterpret_f64(G)
	if 18444492273895866367 < uint64(cx) {
		goto aM
	}
	cy = cx
aN:
	ai = cy
D:
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = ai
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = jH
	Fn9927(m, b+3432, 2, N+7352, b+1024, fT, b+1008, b+992, 1, b+3376)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = jL
	Fn9212(m, b+6336, b+976, b+960)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = dZ
	fW = Fn10113(m, N+8394, H)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = base.F64_convert_i32_u(fW)
	fX = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if fX == 0 {
		goto aO
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cz
	Fn10157(m, b+6336, b+944, 266656, 5044992)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aj
	jM = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = jP
	Fn9870(m, b+6336, b+928, b+912, b+896)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = jR
aP:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	if 1 < uint64(cB+-1) {
		goto aQ
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+3984))
	d1 = float64(0)
	if base.F64_gt(d0, d1)|base.F64_lt(d0, d1) != 1 {
		d = e
		goto b
	}
aR:
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = j1
	Fn10157(m, b+6336, b+816, 3152, 5045064)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cC
	Fn10157(m, b+6336, b+800, 597000, 5045136)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cE
	Fn10157(m, b+6336, b+784, 596928, 5045208)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = j3
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+3896))
	if f5 == 6 {
		goto aS
	}
	f6 = Fn10113(m, N+8393, H)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = base.F64_convert_i32_u(f6)
aS:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = p
	f7 = *(*int32)(unsafe.Add(a, uint32(i)))
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = p
	j8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = j9
	Fn5809(m, b+6336, b+768, f7, b+752, b+736, b+720, b+704)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cG
	Fn10157(m, b+6336, b+688, 596896, 5045280)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cI
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = kb
	Fn9881(m, b+3312, b+672, b+656)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	if 1 < uint64(cK+-1) {
		goto aT
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	d3 = float64(0)
	if base.F64_gt(d2, d3)|base.F64_lt(d2, d3) != 1 {
		d = e
		goto b
	}
aU:
	ke = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = kf
	Fn10157(m, b+6336, b+624, 594632, 5045352)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cL
	Fn10157(m, b+6336, b+608, 183536, 5045424)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cN
	Fn10157(m, b+6336, b+592, 111736, 5045496)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = cQ
	kg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = kh
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cP
	Fn9887(m, b+6336, b+576, b+560)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	d = e
	goto b
aV:
	cu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = cu
	jw = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = jx
	cv = 4681506106302791680
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cu
	fR = Fn10130(m, b+1072, b+1056)
	a = m.M
	if fR == 0 {
		d = e
		goto b
	}
	goto C
E:
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jl
	Fn10157(m, b+6336, b+400, 3152, 5043840)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ci
	Fn10157(m, b+6336, b+384, 594632, 5043912)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ck
	Fn10157(m, b+6336, b+368, 594416, 5043984)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cm
	Fn10157(m, b+3920, b+352, 183536, 5044056)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jn
	Fn10157(m, b+3904, b+336, 111736, 5044128)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	jo = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jr
	Fn9887(m, b+6336, b+320, b+304)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jt
	Fn10157(m, b+6336, b+288, 594632, 5044200)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = co
	Fn10157(m, b+6336, b+272, 183536, 5044272)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cq
	Fn10157(m, b+6336, b+256, 111736, 5044344)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = ct
	ju = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jv
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cs
	Fn9887(m, b+6336, b+240, b+224)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	d = e
	goto b
aW:
	if b0 == 0 {
		d = e
		goto b
	}
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jj
	fG = Fn10003(m, b+416)
	a = m.M
	if fG == 0 {
		d = e
		goto b
	}
	goto E
F:
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i9
	Fn10157(m, b+3968, b+64, 594632, 5043336)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jb
	Fn10157(m, b+3952, b+48, 183536, 5043408)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jd
	Fn10157(m, b+3936, b+32, 111736, 5043480)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	je = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b))) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jh
	Fn9887(m, b+6336, b+16, b)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	d = e
	goto b
aX:
	if bP == 0 {
		d = e
		goto b
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i7
	fB = Fn10003(m, b+80)
	a = m.M
	if fB == 0 {
		d = e
		goto b
	}
	goto F
aa:
	if q != 195 {
		goto aY
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	aE = fu
aZ:
	if aE != 67 {
		d = e
		goto b
	}
	cb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = cb
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = i3
	cc = 4681533044337672192
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cb
	fw = Fn10130(m, b+2480, b+2464)
	a = m.M
	if fw == 0 {
		d = e
		goto b
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = i5
	Fn10157(m, b+6336, b+2448, 3152, 5046288)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cd
	Fn10157(m, b+6336, b+2432, 129200, 5046360)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = af
	Fn10157(m, b+6336, b+2416, 183536, 5046432)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cf
	Fn5793(m, b+6336, b+2400)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if 1 < uint64(ch+-1) {
		goto aw
	}
	dX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	dY = float64(0)
	if base.F64_gt(dX, dY)|base.F64_lt(dX, dY) != 1 {
		goto t
	}
	goto e
Z:
	if q != 195 {
		goto a0
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	aB = fo
a1:
	if aB != 70 {
		d = e
		goto b
	}
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = b3
	iW = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = iX
	b4 = 4693596817198153728
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = b3
	fq = Fn10130(m, b+1680, b+1664)
	a = m.M
	if fq == 0 {
		d = e
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 37
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = base.F64_convert_i32_u(aC)
	aD = f + aC
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(aD)+1120)))
	mN = *(*float64)(unsafe.Add(a, uint32(aD)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = mN
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = b5
	iY = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = iY
	Fn10157(m, b+6336, b+1648, 487464, 5045928)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+3968)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = b6
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = i0
	Fn10157(m, b+6336, b+1632, 3152, 5046000)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = b8
	Fn10157(m, b+6336, b+1616, 633248, 5046072)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = ae
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = i1
	dV = *(*float64)(unsafe.Add(a, uint32(b)+3968))
	dW = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	if ca != 1 {
		goto aB
	}
	F = base.B2i32(ae == 1) & base.F64_eq(dV, dW)
	goto c
ab:
	if q != 195 {
		goto a2
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	aA = fl
a3:
	if aA != 70 {
		d = e
		goto b
	}
	b1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = b1
	iU = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = iV
	b2 = 4681508855081861120
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = b1
	fn = Fn10130(m, b+1360, b+1344)
	a = m.M
	if fn == 0 {
		d = e
		goto b
	}
	goto C
Y:
	if q != 195 {
		goto a4
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	az = fj
a5:
	switch az&65535 + -79 {
	case 0:
		goto aV
	default:
		d = e
		goto b
	case 4:
		goto aC
	}
X:
	if q != 195 {
		goto a6
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	ay = fb
a7:
	if ay != 83 {
		d = e
		goto b
	}
	bQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = bQ
	iO = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iP
	bR = 4693360284759228416
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bQ
	fd = Fn10130(m, b+544, b+528)
	a = m.M
	if fd == 0 {
		d = e
		goto b
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iR
	Fn10157(m, b+6336, b+512, 3152, 5043552)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bS
	Fn10157(m, b+6336, b+496, 3152, 5043624)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bU
	Fn10157(m, b+6336, b+480, 183536, 5043696)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bW
	Fn10157(m, b+6336, b+464, 111736, 5043768)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = bZ
	iS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bY
	Fn9886(m, b+3464, b+448, b+432)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	if 1 < uint64(b0+-1) {
		goto aW
	}
	dT = *(*float64)(unsafe.Add(a, uint32(b)+3464))
	dU = float64(0)
	if base.F64_gt(dT, dU)|base.F64_lt(dT, dU) != 1 {
		d = e
		goto b
	}
	goto E
W:
	if q != 195 {
		goto a8
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	ax = e3
a9:
	if ax != 76 {
		d = e
		goto b
	}
	bN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = bN
	iA = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iB
	bO = 4693353069214171136
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bN
	e5 = Fn10130(m, b+208, b+192)
	a = m.M
	if e5 == 0 {
		d = e
		goto b
	}
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iD
	Fn10157(m, b+4032, b+176, 3152, 5043048)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	iE = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iF
	Fn10157(m, b+4016, b+160, 594416, 5043120)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iH
	Fn10157(m, b+4000, b+144, 183536, 5043192)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iJ
	Fn10157(m, b+3984, b+128, 111736, 5043264)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	iK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iN
	Fn9886(m, b+3480, b+112, b+96)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	if 1 < uint64(bP+-1) {
		goto aX
	}
	dR = *(*float64)(unsafe.Add(a, uint32(b)+3480))
	dS = float64(0)
	if base.F64_gt(dR, dS)|base.F64_lt(dR, dS) != 1 {
		d = e
		goto b
	}
	goto F
a8:
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	ax = e4
	goto a9
a6:
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	ay = fc
	goto a7
a4:
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	az = fk
	goto a5
a2:
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	aA = fm
	goto a3
a0:
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	aB = fp
	goto a1
aY:
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	aE = fv
	goto aZ
u:
	ai = ah<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(G)) | -2251799813685248
	goto D
aL:
	if base.F64_ge(G, float64(0)) == 0 {
		goto ba
	}
	if base.F64_lt(G, float64(4.294967296e+09)) != 0 {
		goto u
	}
ba:
	jB = Fn9997(m, G)
	a = m.M
	ai = jB
	goto D
aM:
	cy = 9221120237041090560
	goto aN
aO:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = L
	jS = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = jV
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = L
	Fn9195(m, b+6336, b+880, b+864, b+848)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = jX
	goto aP
aQ:
	if cB == 0 {
		d = e
		goto b
	}
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = jZ
	f1 = Fn10003(m, b+832)
	a = m.M
	if f1 == 0 {
		d = e
		goto b
	}
	goto aR
aT:
	if cK == 0 {
		d = e
		goto b
	}
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = kd
	gb = Fn10003(m, b+640)
	a = m.M
	if gb == 0 {
		d = e
		goto b
	}
	goto aU
aD:
	d4 = float64(0)
	goto aE
aF:
	d5 = d4
	goto aG
aH:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(aL)
	goto aI
aJ:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(aN)
	goto aK
B:
	if V != aO {
		F = 0
		goto c
	}
	if V == 4 {
		kN = *(*int64)(unsafe.Add(a, uint32(b)+3976))
		*(*int64)(unsafe.Add(a, uint32(b)+1608)) = kN
		kO = *(*int64)(unsafe.Add(a, uint32(b)+3968))
		*(*int64)(unsafe.Add(a, uint32(b)+1600)) = kO
		kP = *(*int64)(unsafe.Add(a, uint32(b)+3936))
		*(*int64)(unsafe.Add(a, uint32(b)+1584)) = kP
		kQ = *(*int64)(unsafe.Add(a, uint32(b)+3944))
		*(*int64)(unsafe.Add(a, uint32(b)+1592)) = kQ
		gx = Fn10146(m, b+1600, b+1584)
		a = m.M
		F = base.B2i32(gx == 0)
		goto c
	}
	F = base.B2i32(base.I32_trunc_sat_f64_u(dV) == base.I32_trunc_sat_f64_u(dW))
	goto c
ax:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(aQ)
	goto ay
az:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(aS)
	goto aA
av:
	if dd == 0 {
		d = e
		goto b
	}
	li = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = lj
	gN = Fn10003(m, b+2304)
	a = m.M
	if gN == 0 {
		d = e
		goto b
	}
	goto e
aq:
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = lR
	Fn10157(m, b+6336, b+2016, 111736, 5046936)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = ds
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = lT
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = dr
	Fn9886(m, b+3184, b+2000, b+1984)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	if 1 < uint64(dt+-1) {
		goto bb
	}
	ea = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	eb = float64(0)
	if base.F64_gt(ea, eb)|base.F64_lt(ea, eb) != 1 {
		d = e
		goto b
	}
bc:
	du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = du
	Fn10157(m, b+6336, b+1952, 593312, 5047008)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 37
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = base.F64_convert_i32_u(a0)
	a1 = f + a0
	dy = int64(*(*uint8)(unsafe.Add(a, uint32(a1)+1104)))
	m0 = *(*float64)(unsafe.Add(a, uint32(a1)+1096))
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = m0
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = dy
	lW = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = lW
	Fn10157(m, b+6336, b+1936, 465008, 5047080)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = dz
	a2 = 4
	Fn9120(m, b+6336, a2)
	a = m.M
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = lY
	m1 = *(*float64)(unsafe.Add(a, uint32(b)+3872))
	u = f + base.I32_trunc_sat_f64_u(m1)
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 130270147
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = 4694001849794035712
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = 4693997383028047872
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = 4694002399549849600
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(a2)
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37])))
	if a3 != 0 {
		goto bd
	}
	g4 = Fn10115(m, 670136)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = base.F64_convert_i32_u(g4)
	dB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dB
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = lZ
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = l8
	Fn9394(m, b+6336, b+1920, 2427216, b+1904)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
be:
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = me
	Fn9870(m, b+6336, b+1888, b+1872, b+1856)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dC
	Fn10157(m, b+6336, b+1840, 593496, 5047152)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = dE
	mf = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = mg
	Fn10157(m, b+6336, b+1824, 128032, 5047224)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = dG
	a4 = 3
	Fn9120(m, b+6336, a4)
	a = m.M
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = mi
	m2 = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	o = f + base.I32_trunc_sat_f64_u(m2)
	a5 = 195
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(a5)
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 4688354277037441024
	m3 = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = m3
	mj = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*uint8)(unsafe.Add(a, uint32(o)+17)) = uint8(mj)
	*(*uint8)(unsafe.Add(a, uint32(o)+18)) = uint8(a5)
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = 4694004048817291264
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(a4)
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	if a6 != 0 {
		goto bf
	}
	g9 = Fn10115(m, 670216)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = base.F64_convert_i32_u(g9)
	dI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = dI
	mk = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = mm
	Fn9394(m, b+6336, b+1808, 2427288, b+1792)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
bg:
	mn = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ms
	Fn9870(m, b+3744, b+1776, b+1760, b+1744)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = my
	Fn9870(m, b+6336, b+1728, b+1712, b+1696)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	d = e
	goto b
ar:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(aW)
	goto as
at:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(aZ)
	goto au
bb:
	if dt == 0 {
		d = e
		goto b
	}
	lU = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = lV
	g1 = Fn10003(m, b+1968)
	a = m.M
	if g1 == 0 {
		d = e
		goto b
	}
	goto bc
bd:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(a3)
	goto be
bf:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(a6)
	goto bg
}
func Fn8377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var fn, b, fo, fp, bm, c, g, fq, h, av, fr, bn, bo, bp, fs, ft int32
	var bq, i, fu, j, aw, fv, br, bs, bt, fw, fx, fy, fz, fA, fB, fC int32
	var bu, k, fD, l, ax, fE, bv, bw, bx, fF, fG, by, n, fH, o, ay int32
	var fI, bz, bA, bB, fJ, fK, fL, bC, p, fM, q, az, fN, bD, bE, bF int32
	var fO, fP, fQ, fR, bG, r, fS, s, aA, fT, bH, bI, bJ, fU, fV, bK int32
	var t, fW, u, aB, fX, bL, bM, bN, fY, fZ, bO, v, f0, w, aC, f1 int32
	var bP, bQ, bR, f2, f3, f4, f5, bS, x, f6, y, aD, f7, bT, bU, bV int32
	var f8, f9, bW, z, ga, A, aE, gb, bX, bY, bZ, gc, gd, ge, b0, B int32
	var gf, C, aF, gg, b1, b2, b3, gh, gi, gj, gk, gl, gm, b4, gn, D int32
	var E, gp, b5, aG, gq, gr, gs, b6, gt, gu, gv, gw, gx, gy, b7, b8 int32
	var gz, b9, F, gA, G, aH, gB, ca, cb, cc, gC, gD, gE, gF, gG, gH int32
	var gI, gJ, gK, gL, gM, cd, H, gN, I, aI, gO, ce, cf, cg, gP, gQ int32
	var ch, J, gR, K, aJ, gS, ci, cj, ck, gT, gU, e, gV, gW, gX, cl int32
	var L, gY, N, aK, gZ, cm, cn, co, g0, g1, cp, O, g2, P, aL, g3 int32
	var cq, cr, cs, g4, g5, ct, Q, g6, R, aM, g7, cu, cv, cw, g8, cx int32
	var S, g9, T, aN, ha, cy, cz, cA, hb, hc, hd, cB, U, he, V, aO int32
	var hf, cC, cD, cE, hg, hh, cF, W, hi, X, aP, hj, cG, cH, cI, hk int32
	var hl, hm, cJ, cK, Y, hn, Z, aQ, ho, cL, cM, cN, hp, hq, cO, aa int32
	var hr, ab, aR, hs, cP, cQ, cR, ht, hu, hv, cS, ac, hw, ad, aS, hx int32
	var cT, cU, cV, hy, hz, cW, ae, hA, af, aT, hB, cX, cY, cZ, hC, hD int32
	var c0, ag, hE, ah, aU, hF, c1, c2, c3, hG, hH, hI, c4, hJ, hK, hL int32
	var hM, c5, hN, hO, hP, c6, ai, hQ, aj, aV, hR, c7, c8, c9, hS, hT int32
	var hU, hV, hW, da, ak, hX, al, aW, hY, db, dc, dd, hZ, h0, de, h1 int32
	var h2, h3, h4, h5, h6, df, am, h7, an, aX, h8, dg, dh, di, h9, ia int32
	var ib, ic, id, dj, ao, ie, ap, aY, ig, dk, dl, dm, ih, ii, ij int32
	var d, ik, il, im, in, io, ip, aZ, a0, dn, do, iq, ir, is, it, iu int64
	var iv, dp, dq, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, a1, iG, iH int64
	var iI, iJ, iK, iL, iM, dr, ds, iN, iO, iP, iQ, iR, iS, iT, iU, dt int64
	var du, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, dv, dw, i7 int64
	var i8, i9, ja, a2, jb, jc, jd, je, jf, jg, jh, dx, dy, ji, jj, jk int64
	var jl, jm, jn, jo, jp, a3, a4, dz, dA, jq, jr, js, jt, ju, jv, dB int64
	var dC, jw, jx, jy, jz, dD, jA, jB, jC, jD, jE, jF, dE, dF, jG, jH int64
	var jI, jJ, jK, jL, jM, jN, dG, dH, jO, jP, jQ, jR, jS, jT, jU, jV int64
	var jW, jX, jY, jZ, dI, dJ, j0, j1, j2, j3, dK, dL, dM, dN, aq, j4 int64
	var j5, j6, j7, dO, j8, j9, f, dP, dQ, ka, kb, kc, kd, dR, dS, ke int64
	var kf, kg, kh, dT, dU, ki, dV, kj, kk, kl, km, kn, dW, dX, dY, ar int64
	var ko, dZ, kp, kq, d0, as, kr, ks, kt, d1, ku, kv, kw, kx, ky, kz int64
	var kA, kB, d2, d3, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN int64
	var kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3 int64
	var k4, k5, d4, k6, k7, k8, k9, la, lb, lc, ld, a5, a6, d5, d6, le int64
	var lf, lg, lh, li, lj, d7, d8, lk, ll, lm, ln, lo, lp, d9, lq, lr int64
	var ls, lt, lu, lv, lw, lx, a7, a8, ea, eb, ly, lz, lA, lB, lC, lD int64
	var ec, ed, lE, lF, lG, lH, lI, lJ, lK, lL, ee, ef, lM, lN, lO, lP int64
	var lQ, lR, lS, lT, a9, ba, eg, eh, lU, lV, ei, ej, lW, lX, lY, lZ int64
	var l5, l6, l7, l8, l9, ma, ek, el, mb, mc, md, me, mf, mg, mh, mi int64
	var bb, bc, em, en, mj, mk, eo, ml, mm, mn, mo, mp, mq, mr, ms, bd int64
	var be, ep, eq, mt, mu, mv, mw, mx, my, mz, mA, bf, bg, er, es, mB int64
	var mC, et, mD, mE, mF, mG, mH, mI, eu, ev, mJ, mK, mL, mM, mN, mO int64
	var mP, mQ, bh, bi, ew, ex, mR, mS, mT, mU, mV, mW, ey, ez, mX, mY int64
	var mZ, m0, at, m1, m2, m3, m4, m5, eA, m6, m7, m8, m9, au, na, nb int64
	var nc, nd, ne, eB, nf, ng, nh, ni, nj, nk, nl, nm, eC, eD, nn, no int64
	var np, nq, eE, eF, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, eG, eH int64
	var nB, nC, eI, nD, nE, eJ, nF, nG, eK, eL, bj, bk, nH, nI, nJ, nK int64
	var nL, nM, nN, nO, nP, nQ, eM, eN, nR, nS, nT, nU, nV, nW, nX, nY int64
	var nZ, n0, n1, n2, eO, eP, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc int64
	var od, oe, of, og, oh, oi, eQ, eR, oj, ok, ol, om, on, oo, op, oq int64
	var or, os, ot, ou, ov, ow, eS, eT, ox, oy, oz, oA, eU int64
	var oB, oC, oD, oE, bl, eV, eW, eX, oF, oG, oH, oI, oJ, oK, eY, eZ float64
	var oL, oM, oN, oO, oP, oQ, e0, e1, oR, oS, oT, oU, oV, oW, oX, e2 float64
	var e3, e4, oY, oZ, e5, e6, o0, e7, e8, o1, o2, o3, o4, e9, fa, o5 float64
	var o6, o7, o8, o9, fb, fc, pa, pb, pc, pd, pe, pf, pg, ph, pi, pj float64
	var pk, pl, fd, fe, pm, pn, po, pp, ff, fg, pq, pr, ps, pt, pu, pv float64
	var pw, fh, fi, px, fj, fk, py, pz, pA, pB, pC, fl, fm, pD, pE, pF float64
	var pG float64
	_ = gp
	fn = m.G0
	b = fn - 5376
	m.G0 = b
	if 33030144 <= uint32(b+3328) {
		goto o
	}
	fo = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(fo-(b+3328)) < 131073 {
		goto o
	}
	Fn8678(m, b+3328)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
o:
	d = 0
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
	ik = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = il
	bm = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	oB = *(*float64)(unsafe.Add(a, uint32(l3)))
	im = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if im == 7 {
		goto ae
	}
	g = bm
af:
	if g == 0 {
		h = bm
		goto ag
	}
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = fq
ag:
	if h == 0 {
		goto p
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[39])))
	if int32(uint32(av)>>16) != h {
		goto p
	}
	fr = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	bn = c + fr
	bo = av & 65535
	bp = bo << 3
	in = int64(*(*uint8)(unsafe.Add(a, uint32(bn+bo+bp&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = in
	oC = *(*float64)(unsafe.Add(a, uint32(bn+bp+av&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = oC
ah:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = aZ
	dn = 4683249381988630528
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = dn
	do = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = a0
	iq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = dn
	Fn9870(m, b+3088, b+2752, b+2736, b+2720)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	bq = 0
	oD = *(*float64)(unsafe.Add(a, uint32(l3)))
	is = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if is == 7 {
		goto ai
	}
	i = bq
aj:
	if i == 0 {
		j = bq
		goto ak
	}
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = fu
ak:
	if j == 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[40])))
	if int32(uint32(aw)>>16) != j {
		goto q
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	br = c + fv
	bs = aw & 65535
	bt = bs << 3
	it = int64(*(*uint8)(unsafe.Add(a, uint32(br+bs+bt&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = it
	oE = *(*float64)(unsafe.Add(a, uint32(br+bt+aw&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = oE
al:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = dp
	iw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ix
	Fn9881(m, b+3088, b+2688, b+2672)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	iy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = iz
	Fn10157(m, b+3312, b+2656, 148536, 3894792)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = iB
	fz = Fn10129(m, b+2640, 97528, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 2
	bl = base.F64_convert_i32_s(fz)
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = bl
	eV = float64(0)
	if base.F64_gt(bl, eV)|base.F64_lt(bl, eV) != 0 {
		goto am
	}
	iC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = iD
	Fn10157(m, b+3280, b+2624, 148536, 3894864)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = iF
	fB = Fn10129(m, b+2608, 123920, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = base.F64_convert_i32_s(fB)
am:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = a1
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = iG
	if 1 < uint64(a1+-1) {
		goto an
	}
	eW = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	eX = float64(0)
	if base.F64_gt(eW, eX)|base.F64_lt(eW, eX) == 1 {
		goto r
	}
s:
	i9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ja
	Fn10157(m, b+3088, b+2400, 139328, 3895224)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = a2
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = jb
	if 1 < uint64(a2+-1) {
		goto ao
	}
	eY = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	eZ = float64(0)
	if base.F64_gt(eY, eZ)|base.F64_lt(eY, eZ) == 1 {
		goto t
	}
u:
	jy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = jz
	Fn10157(m, b+3296, b+2208, 148520, 3895512)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	if 1 < uint64(dD+-1) {
		goto ap
	}
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	e1 = float64(0)
	if base.F64_gt(e0, e1)|base.F64_lt(e0, e1) == 1 {
		goto v
	}
b:
	j2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = j3
	Fn10157(m, b+3088, b+2000, 146936, 3895872)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = dL
	dM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = dM
	dN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = dK
	Fn9877(m, b+3200, b+1984, b+1968)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	aq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3208)))
	if aq != 72 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 1
	oX = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	gl = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oX))))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = base.F64_convert_i32_u(gl)
ar:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	if 1 < uint64(dO+-1) {
		goto as
	}
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	e3 = float64(0)
	if base.F64_gt(e2, e3)|base.F64_lt(e2, e3) == 1 {
		goto w
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 0
	if aq != 72 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 1
	o9 = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	gV = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(o9))))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = base.F64_convert_i32_u(gV)
au:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	if 1 < uint64(d9+-1) {
		goto av
	}
	fb = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	fc = float64(0)
	if base.F64_gt(fb, fc)|base.F64_lt(fb, fc) == 1 {
		goto x
	}
y:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	if 1 < uint64(eo+-1) {
		goto aw
	}
	fd = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	fe = float64(0)
	cJ = base.F64_gt(fd, fe) | base.F64_lt(fd, fe) ^ 1
ax:
	if e|cJ != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4607182418800017408
	mn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = mo
	cK = 0
	pm = *(*float64)(unsafe.Add(a, uint32(l3)))
	mp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if mp == 7 {
		goto ay
	}
	Y = cK
az:
	if Y == 0 {
		Z = cK
		goto aA
	}
	hn = int32(*(*uint16)(unsafe.Add(a, uint32(c+Y)+6)))
	Z = hn
aA:
	if Z == 0 {
		goto z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+Z<<2&28)+uint32(_consts[41])))
	if int32(uint32(aQ)>>16) != Z {
		goto z
	}
	ho = *(*int32)(unsafe.Add(a, uint32(c+Y)+12))
	cL = c + ho
	cM = aQ & 65535
	cN = cM << 3
	mq = int64(*(*uint8)(unsafe.Add(a, uint32(cL+cM+cN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = mq
	pn = *(*float64)(unsafe.Add(a, uint32(cL+cN+aQ&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = pn
aB:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bd
	ep = 4638355772470722560
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ep
	eq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = be
	mt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = mu
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ep
	Fn9870(m, b+3088, b+960, b+944, b+928)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	mv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = mw
	cO = 0
	po = *(*float64)(unsafe.Add(a, uint32(l3)))
	mx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if mx == 7 {
		goto aC
	}
	aa = cO
aD:
	if aa == 0 {
		ab = cO
		goto aE
	}
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(c+aa)+6)))
	ab = hr
aE:
	if ab == 0 {
		goto A
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+ab<<2&28)+uint32(_consts[42])))
	if int32(uint32(aR)>>16) != ab {
		goto A
	}
	hs = *(*int32)(unsafe.Add(a, uint32(c+aa)+12))
	cP = c + hs
	cQ = aR & 65535
	cR = cQ << 3
	my = int64(*(*uint8)(unsafe.Add(a, uint32(cP+cQ+cR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = my
	pp = *(*float64)(unsafe.Add(a, uint32(cP+cR+aR&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = pp
aF:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bf
	er = 4638496509959077888
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = er
	es = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bg
	mB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = mC
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = er
	Fn9870(m, b+3088, b+896, b+880, b+864)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
g:
	if e != 0 {
		goto h
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	if 1 < uint64(et+-1) {
		goto aG
	}
	ff = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	fg = float64(0)
	if base.F64_gt(ff, fg)|base.F64_lt(ff, fg) == 1 {
		goto h
	}
i:
	mZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = m0
	Fn10157(m, b+3088, b+672, 146384, 3897024)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = at
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = m1
	if at == 0 {
		goto d
	}
	pw = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	c4 = base.I32_trunc_sat_f64_u(pw)
	if at != 7 {
		goto aH
	}
	if c4 == 0 {
		goto d
	}
aH:
	if base.I32_wrap_i64(at) != 72 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 1
	hJ = *(*int32)(unsafe.Add(a, uint32(c+c4)))
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = base.F64_convert_i32_u(hJ)
aJ:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	if 1 < uint64(eA+-1) {
		goto aK
	}
	fh = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	fi = float64(0)
	if base.F64_gt(fh, fi)|base.F64_lt(fh, fi) != 1 {
		goto d
	}
j:
	nh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ni
	c6 = 0
	py = *(*float64)(unsafe.Add(a, uint32(l3)))
	nj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if nj == 7 {
		goto aL
	}
	ai = c6
aM:
	if ai == 0 {
		aj = c6
		goto aN
	}
	hQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+ai)+6)))
	aj = hQ
aN:
	if aj == 0 {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+aj<<2&28)+uint32(_consts[43])))
	if int32(uint32(aV)>>16) != aj {
		goto B
	}
	hR = *(*int32)(unsafe.Add(a, uint32(c+ai)+12))
	c7 = c + hR
	c8 = aV & 65535
	c9 = c8 << 3
	nk = int64(*(*uint8)(unsafe.Add(a, uint32(c7+c8+c9&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = nk
	pz = *(*float64)(unsafe.Add(a, uint32(c7+c9+aV&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = pz
aO:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = eC
	hT = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if hT != 9 {
		goto aP
	}
	nn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = no
	Fn8799(m, b+3232, b+544)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
aQ:
	eE = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = eE
	eF = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = eF
	nr = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	nu = *(*int64)(unsafe.Add(a, uint32(l3)))
	nv = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = nw
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = nu
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = nt
	Fn9876(m, b+3088, b+528, b+512, b+496, b+480)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	da = 0
	pA = *(*float64)(unsafe.Add(a, uint32(l3)))
	nx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if nx == 7 {
		goto aR
	}
	ak = da
aS:
	if ak == 0 {
		al = da
		goto aT
	}
	hX = int32(*(*uint16)(unsafe.Add(a, uint32(c+ak)+6)))
	al = hX
aT:
	if al == 0 {
		goto C
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+al<<2&28)+uint32(_consts[44])))
	if int32(uint32(aW)>>16) != al {
		goto C
	}
	hY = *(*int32)(unsafe.Add(a, uint32(c+ak)+12))
	db = c + hY
	dc = aW & 65535
	dd = dc << 3
	ny = int64(*(*uint8)(unsafe.Add(a, uint32(db+dc+dd&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ny
	pB = *(*float64)(unsafe.Add(a, uint32(db+dd+aW&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = pB
aU:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eG
	nB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = nC
	Fn9881(m, b+3088, b+448, b+432)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = base.F64_convert_i32_u(l1)
	de = c + l1
	eI = int64(*(*uint8)(unsafe.Add(a, uint32(de)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = eI
	pC = *(*float64)(unsafe.Add(a, uint32(de)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = pC
	if eI != 6 {
		goto aV
	}
	nD = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = nE
	Fn8778(m, b+2784, b+320)
	a = m.M
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if 1 < uint64(eJ+-1) {
		goto aW
	}
	fl = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	fm = float64(0)
	if base.F64_gt(fl, fm)|base.F64_lt(fl, fm) == 1 {
		goto D
	}
E:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eP
	n3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n8
	Fn9876(m, b+3088, b+192, b+176, b+160, b+144)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = oa
aX:
	ob = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = oc
F:
	dj = 0
	pF = *(*float64)(unsafe.Add(a, uint32(l3)))
	ot = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ot == 7 {
		goto aY
	}
	ao = dj
aZ:
	if ao == 0 {
		ap = dj
		goto a0
	}
	ie = int32(*(*uint16)(unsafe.Add(a, uint32(c+ao)+6)))
	ap = ie
a0:
	if ap == 0 {
		goto G
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+ap<<2&28)+uint32(_consts[45])))
	if int32(uint32(aY)>>16) != ap {
		goto G
	}
	ig = *(*int32)(unsafe.Add(a, uint32(c+ao)+12))
	dk = c + ig
	dl = aY & 65535
	dm = dl << 3
	ou = int64(*(*uint8)(unsafe.Add(a, uint32(dk+dl+dm&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ou
	pG = *(*float64)(unsafe.Add(a, uint32(dk+dm+aY&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = pG
a1:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eS
	ox = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = oy
	Fn9881(m, b+3088, b+16, b)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	ij = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ij == 0 {
		goto a2
	}
	oz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oA
a3:
	m.G0 = b + 5376
	return
a:
	return
ae:
	g = base.I32_trunc_sat_f64_u(oB)
	goto af
p:
	io = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ip
	Fn9162(m, b+3088, b+2768, 444072, 3894648)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto ah
ai:
	i = base.I32_trunc_sat_f64_u(oD)
	goto aj
q:
	iu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = iv
	Fn9162(m, b+3088, b+2704, 444040, 3894720)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto al
r:
	bu = 0
	oF = *(*float64)(unsafe.Add(a, uint32(l3)))
	iJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if iJ == 7 {
		goto a4
	}
	k = bu
a5:
	if k == 0 {
		l = bu
		goto a6
	}
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = fD
a6:
	if l == 0 {
		goto H
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[46])))
	if int32(uint32(ax)>>16) != l {
		goto H
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	bv = c + fE
	bw = ax & 65535
	bx = bw << 3
	iK = int64(*(*uint8)(unsafe.Add(a, uint32(bv+bw+bx&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = iK
	oG = *(*float64)(unsafe.Add(a, uint32(bv+bx+ax&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = oG
a7:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = dr
	iN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = iO
	Fn9881(m, b+3088, b+2560, b+2544)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	iP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = iQ
	by = 0
	oH = *(*float64)(unsafe.Add(a, uint32(l3)))
	iR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if iR == 7 {
		goto a8
	}
	n = by
a9:
	if n == 0 {
		o = by
		goto ba
	}
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = fH
ba:
	if o == 0 {
		goto I
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[47])))
	if int32(uint32(ay)>>16) != o {
		goto I
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	bz = c + fI
	bA = ay & 65535
	bB = bA << 3
	iS = int64(*(*uint8)(unsafe.Add(a, uint32(bz+bA+bB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = iS
	oI = *(*float64)(unsafe.Add(a, uint32(bz+bB+ay&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = oI
bb:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = dt
	iV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = iW
	Fn10157(m, b+3248, b+2512, 148536, 3895080)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	i0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = i2
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = i0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = iZ
	Fn9870(m, b+3088, b+2496, b+2480, b+2464)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	bC = 0
	oJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	i3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if i3 == 7 {
		goto bc
	}
	p = bC
bd:
	if p == 0 {
		q = bC
		goto be
	}
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = fM
be:
	if q == 0 {
		goto J
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[48])))
	if int32(uint32(az)>>16) != q {
		goto J
	}
	fN = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	bD = c + fN
	bE = az & 65535
	bF = bE << 3
	i4 = int64(*(*uint8)(unsafe.Add(a, uint32(bD+bE+bF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = i4
	oK = *(*float64)(unsafe.Add(a, uint32(bD+bF+az&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = oK
bf:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = dv
	i7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = i8
	Fn9881(m, b+3088, b+2432, b+2416)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	goto b
an:
	if a1 == 0 {
		goto s
	}
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = iI
	fC = Fn10003(m, b+2592)
	a = m.M
	if fC == 0 {
		goto s
	}
	goto r
a4:
	k = base.I32_trunc_sat_f64_u(oF)
	goto a5
H:
	iL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = iM
	Fn9162(m, b+3088, b+2576, 444576, 3894936)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	goto a7
a8:
	n = base.I32_trunc_sat_f64_u(oH)
	goto a9
I:
	iT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = iU
	Fn9162(m, b+3088, b+2528, 444072, 3895008)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	goto bb
bc:
	p = base.I32_trunc_sat_f64_u(oJ)
	goto bd
J:
	i5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = i6
	Fn9162(m, b+3088, b+2448, 444040, 3895152)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	goto bf
t:
	bG = 0
	oL = *(*float64)(unsafe.Add(a, uint32(l3)))
	je = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if je == 7 {
		goto bg
	}
	r = bG
bh:
	if r == 0 {
		s = bG
		goto bi
	}
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = fS
bi:
	if s == 0 {
		goto K
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[49])))
	if int32(uint32(aA)>>16) != s {
		goto K
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	bH = c + fT
	bI = aA & 65535
	bJ = bI << 3
	jf = int64(*(*uint8)(unsafe.Add(a, uint32(bH+bI+bJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = jf
	oM = *(*float64)(unsafe.Add(a, uint32(bH+bJ+aA&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = oM
bj:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = dx
	ji = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = jj
	Fn9881(m, b+3088, b+2352, b+2336)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	jk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = jl
	bK = 0
	oN = *(*float64)(unsafe.Add(a, uint32(l3)))
	jm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jm == 7 {
		goto bk
	}
	t = bK
bl:
	if t == 0 {
		u = bK
		goto bm
	}
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = fW
bm:
	if u == 0 {
		goto L
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[50])))
	if int32(uint32(aB)>>16) != u {
		goto L
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	bL = c + fX
	bM = aB & 65535
	bN = bM << 3
	jn = int64(*(*uint8)(unsafe.Add(a, uint32(bL+bM+bN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = jn
	oO = *(*float64)(unsafe.Add(a, uint32(bL+bN+aB&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = oO
bn:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = a3
	dz = 4684027286465282048
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = dz
	dA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = a4
	jq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = jr
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = dz
	Fn9870(m, b+3088, b+2304, b+2288, b+2272)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	bO = 0
	oP = *(*float64)(unsafe.Add(a, uint32(l3)))
	js = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if js == 7 {
		goto bo
	}
	v = bO
bp:
	if v == 0 {
		w = bO
		goto bq
	}
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = f0
bq:
	if w == 0 {
		goto M
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[51])))
	if int32(uint32(aC)>>16) != w {
		goto M
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	bP = c + f1
	bQ = aC & 65535
	bR = bQ << 3
	jt = int64(*(*uint8)(unsafe.Add(a, uint32(bP+bQ+bR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = jt
	oQ = *(*float64)(unsafe.Add(a, uint32(bP+bR+aC&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = oQ
br:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = dB
	jw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = jx
	Fn9881(m, b+3088, b+2240, b+2224)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto b
ao:
	if a2 == 0 {
		goto u
	}
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = jd
	fR = Fn10003(m, b+2384)
	a = m.M
	if fR == 0 {
		goto u
	}
	goto t
bg:
	r = base.I32_trunc_sat_f64_u(oL)
	goto bh
K:
	jg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = jh
	Fn9162(m, b+3088, b+2368, 444576, 3895296)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	goto bj
bk:
	t = base.I32_trunc_sat_f64_u(oN)
	goto bl
L:
	jo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = jp
	Fn9162(m, b+3088, b+2320, 444072, 3895368)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	goto bn
bo:
	v = base.I32_trunc_sat_f64_u(oP)
	goto bp
M:
	ju = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = jv
	Fn9162(m, b+3088, b+2256, 444040, 3895440)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	goto br
v:
	bS = 0
	oR = *(*float64)(unsafe.Add(a, uint32(l3)))
	jC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jC == 7 {
		goto bs
	}
	x = bS
bt:
	if x == 0 {
		y = bS
		goto bu
	}
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = f6
bu:
	if y == 0 {
		goto N
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[52])))
	if int32(uint32(aD)>>16) != y {
		goto N
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	bT = c + f7
	bU = aD & 65535
	bV = bU << 3
	jD = int64(*(*uint8)(unsafe.Add(a, uint32(bT+bU+bV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = jD
	oS = *(*float64)(unsafe.Add(a, uint32(bT+bV+aD&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = oS
bv:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = dE
	jG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = jH
	Fn9881(m, b+3088, b+2160, b+2144)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	jI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = jJ
	bW = 0
	oT = *(*float64)(unsafe.Add(a, uint32(l3)))
	jK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jK == 7 {
		goto bw
	}
	z = bW
bx:
	if z == 0 {
		A = bW
		goto by
	}
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = ga
by:
	if A == 0 {
		goto O
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[53])))
	if int32(uint32(aE)>>16) != A {
		goto O
	}
	gb = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	bX = c + gb
	bY = aE & 65535
	bZ = bY << 3
	jL = int64(*(*uint8)(unsafe.Add(a, uint32(bX+bY+bZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = jL
	oU = *(*float64)(unsafe.Add(a, uint32(bX+bZ+aE&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = oU
bz:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = dG
	jO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = jP
	Fn10157(m, b+3216, b+2112, 148520, 3895728)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	jT = *(*int64)(unsafe.Add(a, uint32(l3)))
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = jV
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = jT
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = jS
	Fn9870(m, b+3088, b+2096, b+2080, b+2064)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	b0 = 0
	oV = *(*float64)(unsafe.Add(a, uint32(l3)))
	jW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jW == 7 {
		goto bA
	}
	B = b0
bB:
	if B == 0 {
		C = b0
		goto bC
	}
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = gf
bC:
	if C == 0 {
		goto P
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[54])))
	if int32(uint32(aF)>>16) != C {
		goto P
	}
	gg = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	b1 = c + gg
	b2 = aF & 65535
	b3 = b2 << 3
	jX = int64(*(*uint8)(unsafe.Add(a, uint32(b1+b2+b3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = jX
	oW = *(*float64)(unsafe.Add(a, uint32(b1+b3+aF&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = oW
bD:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = dI
	j0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = j1
	Fn9881(m, b+3088, b+2032, b+2016)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	goto b
ap:
	if dD == 0 {
		goto b
	}
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = jB
	f5 = Fn10003(m, b+2192)
	a = m.M
	if f5 == 0 {
		goto b
	}
	goto v
bs:
	x = base.I32_trunc_sat_f64_u(oR)
	goto bt
N:
	jE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = jF
	Fn9162(m, b+3088, b+2176, 444576, 3895584)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	goto bv
bw:
	z = base.I32_trunc_sat_f64_u(oT)
	goto bx
O:
	jM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = jN
	Fn9162(m, b+3088, b+2128, 444072, 3895656)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	goto bz
bA:
	B = base.I32_trunc_sat_f64_u(oV)
	goto bB
P:
	jY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = jZ
	Fn9162(m, b+3088, b+2048, 444040, 3895800)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	goto bD
aq:
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = j5
	Fn9872(m, b+3088, b+1952)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = j7
	goto ar
w:
	D = c + l1
	e4 = base.F64_convert_i32_u(l1)
	E = base.I32_wrap_i64(aq)
	gp = base.B2i32(E != 72)
f:
	if E != 72 {
		goto bE
	}
	oY = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	b5 = base.I32_trunc_sat_f64_u(oY)
	aG = c + b5
	gq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if gq == 0 {
		goto k
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if gr == 0 {
		goto k
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	f = *(*int64)(unsafe.Add(a, uint32(c+gs)))
	if f == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(f) {
		goto bF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = f
l:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = dU
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ki
	if base.I32_wrap_i64(dU) != 0 {
		goto bG
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(b5)
	dV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = dV
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = kj
	Fn9424(m, b+3088, b+1856, 0)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = kl
bG:
	km = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = kn
Q:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 37
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = e4
	dY = int64(*(*uint8)(unsafe.Add(a, uint32(D)+144)))
	oZ = *(*float64)(unsafe.Add(a, uint32(D)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = oZ
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = dX
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = dY
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ko
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dW
	Fn9870(m, b+2976, b+1840, b+1824, b+1808)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if 1 < uint64(dZ+-1) {
		goto bH
	}
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	e6 = float64(0)
	if base.F64_gt(e5, e6)|base.F64_lt(e5, e6) != 1 {
		goto m
	}
n:
	kw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = kx
	b9 = 0
	o1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	ky = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ky == 7 {
		goto bI
	}
	F = b9
bJ:
	if F == 0 {
		G = b9
		goto bK
	}
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = gA
bK:
	if G == 0 {
		goto R
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+3895944+G<<2&28)))
	if int32(uint32(aH)>>16) != G {
		goto R
	}
	gB = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	ca = c + gB
	cb = aH & 65535
	cc = cb << 3
	kz = int64(*(*uint8)(unsafe.Add(a, uint32(ca+cb+cc&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = kz
	o2 = *(*float64)(unsafe.Add(a, uint32(ca+cc+aH&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = o2
bL:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = d2
	if E != 72 {
		goto bM
	}
	o3 = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	gD = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(o3))+12))
	if gD == 0 {
		goto bN
	}
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = kD
	Fn10157(m, b+3152, b+1648, 212672, 3896016)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = kH
	Fn9881(m, b+3168, b+1632, b+1616)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
bO:
	kM = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = kN
bP:
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	kZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = k1
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = kZ
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = kY
	Fn9870(m, b+3088, b+1584, b+1568, b+1552)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	if aq != 72 {
		goto bQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = 1
	o4 = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	gK = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(o4))))
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_convert_i32_u(gK)
bR:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	if 1 < uint64(d4+-1) {
		goto bS
	}
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	fa = float64(0)
	if base.F64_gt(e9, fa)|base.F64_lt(e9, fa) != 1 {
		goto f
	}
bT:
	k8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = k9
	cd = 0
	o5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	la = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if la == 7 {
		goto bU
	}
	H = cd
bV:
	if H == 0 {
		I = cd
		goto bW
	}
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = gN
bW:
	if I == 0 {
		goto S
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+3896088+I<<2&28)))
	if int32(uint32(aI)>>16) != I {
		goto S
	}
	gO = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	ce = c + gO
	cf = aI & 65535
	cg = cf << 3
	lb = int64(*(*uint8)(unsafe.Add(a, uint32(ce+cf+cg&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = lb
	o6 = *(*float64)(unsafe.Add(a, uint32(ce+cg+aI&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = o6
bX:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = a5
	d5 = 4631389266797133824
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = d5
	d6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = a6
	le = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = lf
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = d5
	Fn9870(m, b+3088, b+1488, b+1472, b+1456)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	ch = 0
	o7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	lg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if lg == 7 {
		goto bY
	}
	J = ch
bZ:
	if J == 0 {
		K = ch
		goto b0
	}
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = gR
b0:
	if K == 0 {
		goto T
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+3896160+K<<2&28)))
	if int32(uint32(aJ)>>16) != K {
		goto T
	}
	gS = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	ci = c + gS
	cj = aJ & 65535
	ck = cj << 3
	lh = int64(*(*uint8)(unsafe.Add(a, uint32(ci+cj+ck&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = lh
	o8 = *(*float64)(unsafe.Add(a, uint32(ci+ck+aJ&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = o8
b1:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d7
	lk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ll
	Fn9881(m, b+3088, b+1424, b+1408)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	goto f
as:
	b4 = 0
	if dO == 0 {
		e = b4
		goto c
	}
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = j9
	gn = Fn10003(m, b+1936)
	a = m.M
	if gn == 0 {
		e = b4
		goto c
	}
	goto w
k:
	dT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = dT
	goto l
bE:
	if E&-129 != 67 {
		goto b2
	}
	dP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = dP
	dQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = dQ
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = kb
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dQ
	Fn9060(m, b+3088, b+1888, b+1872)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = kd
	goto Q
bF:
	if f&4398046511104 != 0 {
		b6 = b + 3088
		*(*int64)(unsafe.Add(a, uint32(b6)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b6))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto l
b2:
	dR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = dR
	dS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = dS
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = kf
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dS
	Fn9878(m, b+3088, b+1920, b+1904)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = kh
	goto Q
m:
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = e4
	d0 = int64(*(*uint8)(unsafe.Add(a, uint32(D)+160)))
	o0 = *(*float64)(unsafe.Add(a, uint32(D)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = o0
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = as
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = kt
	Fn9870(m, b+2944, b+1776, b+1760, b+1744)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	if 1 < uint64(d1+-1) {
		goto b3
	}
	b7 = 1
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	e8 = float64(0)
	if base.F64_gt(e7, e8)|base.F64_lt(e7, e8) == b7 {
		goto n
	}
	e = b7
	goto c
bH:
	if dZ == 0 {
		goto m
	}
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = kq
	gx = Fn10003(m, b+1792)
	a = m.M
	if gx != 0 {
		goto n
	}
	goto m
b3:
	b8 = 1
	if d1 == 0 {
		e = b8
		goto c
	}
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = kv
	gz = Fn10003(m, b+1728)
	a = m.M
	if gz == 0 {
		e = b8
		goto c
	}
	goto n
bI:
	F = base.I32_trunc_sat_f64_u(o1)
	goto bJ
R:
	kA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = kB
	Fn9162(m, b+3088, b+1712, 443768, 3895944)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	goto bL
bM:
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = kP
	Fn10157(m, b+3120, b+1696, 212672, 6222264)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = kT
	Fn9881(m, b+3088, b+1680, b+1664)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = kV
	goto bP
bN:
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = kJ
	Fn8737(m, b+3088, b+1600)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = kL
	goto bO
bQ:
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = k3
	Fn9872(m, b+3088, b+1536)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = k5
	goto bR
bS:
	if d4 == 0 {
		goto f
	}
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = k7
	gM = Fn10003(m, b+1520)
	a = m.M
	if gM == 0 {
		goto f
	}
	goto bT
bU:
	H = base.I32_trunc_sat_f64_u(o5)
	goto bV
S:
	lc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ld
	Fn9162(m, b+3088, b+1504, 444056, 3896088)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	goto bX
bY:
	J = base.I32_trunc_sat_f64_u(o7)
	goto bZ
T:
	li = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = lj
	Fn9162(m, b+3088, b+1440, 444040, 3896160)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	goto b1
at:
	lm = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ln
	Fn9872(m, b+3088, b+1392)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = lp
	goto au
x:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4607182418800017408
	ls = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = lt
	cl = 0
	pa = *(*float64)(unsafe.Add(a, uint32(l3)))
	lu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if lu == 7 {
		goto b4
	}
	L = cl
b5:
	if L == 0 {
		N = cl
		goto b6
	}
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = gY
b6:
	if N == 0 {
		goto U
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[55])))
	if int32(uint32(aK)>>16) != N {
		goto U
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	cm = c + gZ
	cn = aK & 65535
	co = cn << 3
	lv = int64(*(*uint8)(unsafe.Add(a, uint32(cm+cn+co&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = lv
	pb = *(*float64)(unsafe.Add(a, uint32(cm+co+aK&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = pb
b7:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = a7
	ea = 4638355772470722560
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ea
	eb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = a8
	ly = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = lz
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ea
	Fn9870(m, b+3088, b+1344, b+1328, b+1312)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	cp = 0
	pc = *(*float64)(unsafe.Add(a, uint32(l3)))
	lA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if lA == 7 {
		goto b8
	}
	O = cp
b9:
	if O == 0 {
		P = cp
		goto ca
	}
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+O)+6)))
	P = g2
ca:
	if P == 0 {
		goto V
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+P<<2&28)+uint32(_consts[56])))
	if int32(uint32(aL)>>16) != P {
		goto V
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(c+O)+12))
	cq = c + g3
	cr = aL & 65535
	cs = cr << 3
	lB = int64(*(*uint8)(unsafe.Add(a, uint32(cq+cr+cs&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = lB
	pd = *(*float64)(unsafe.Add(a, uint32(cq+cs+aL&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = pd
cb:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ec
	lE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = lF
	Fn9881(m, b+3088, b+1280, b+1264)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	lG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = lH
	ct = 0
	pe = *(*float64)(unsafe.Add(a, uint32(l3)))
	lI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if lI == 7 {
		goto cc
	}
	Q = ct
cd:
	if Q == 0 {
		R = ct
		goto ce
	}
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+Q)+6)))
	R = g6
ce:
	if R == 0 {
		goto W
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+R<<2&28)+uint32(_consts[57])))
	if int32(uint32(aM)>>16) != R {
		goto W
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(c+Q)+12))
	cu = c + g7
	cv = aM & 65535
	cw = cv << 3
	lJ = int64(*(*uint8)(unsafe.Add(a, uint32(cu+cv+cw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = lJ
	pf = *(*float64)(unsafe.Add(a, uint32(cu+cw+aM&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = pf
cf:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ee
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = lP
	cx = 0
	pg = *(*float64)(unsafe.Add(a, uint32(l3)))
	lQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if lQ == 7 {
		goto cg
	}
	S = cx
ch:
	if S == 0 {
		T = cx
		goto ci
	}
	g9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+S)+6)))
	T = g9
ci:
	if T == 0 {
		goto X
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+T<<2&28)+uint32(_consts[58])))
	if int32(uint32(aN)>>16) != T {
		goto X
	}
	ha = *(*int32)(unsafe.Add(a, uint32(c+S)+12))
	cy = c + ha
	cz = aN & 65535
	cA = cz << 3
	lR = int64(*(*uint8)(unsafe.Add(a, uint32(cy+cz+cA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = lR
	ph = *(*float64)(unsafe.Add(a, uint32(cy+cA+aN&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = ph
cj:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = a9
	eg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = eg
	eh = 4683344489744433152
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ba
	lU = *(*int64)(unsafe.Add(a, uint32(l3)))
	lV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = lV
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = lU
	Fn9870(m, b+3088, b+1216, b+1200, b+1184)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ej
	lW = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	lZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = l6
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = lZ
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = lY
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ei
	Fn9876(m, b+3088, b+1168, b+1152, b+1136, b+1120)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	cB = 0
	pi = *(*float64)(unsafe.Add(a, uint32(l3)))
	l7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if l7 == 7 {
		goto ck
	}
	U = cB
cl:
	if U == 0 {
		V = cB
		goto cm
	}
	he = int32(*(*uint16)(unsafe.Add(a, uint32(c+U)+6)))
	V = he
cm:
	if V == 0 {
		goto Y
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+V<<2&28)+uint32(_consts[59])))
	if int32(uint32(aO)>>16) != V {
		goto Y
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c+U)+12))
	cC = c + hf
	cD = aO & 65535
	cE = cD << 3
	l8 = int64(*(*uint8)(unsafe.Add(a, uint32(cC+cD+cE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = l8
	pj = *(*float64)(unsafe.Add(a, uint32(cC+cE+aO&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = pj
cn:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ek
	mb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = mc
	Fn9881(m, b+3088, b+1088, b+1072)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	md = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = md
	me = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = me
	cF = 0
	pk = *(*float64)(unsafe.Add(a, uint32(l3)))
	mf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if mf == 7 {
		goto co
	}
	W = cF
cp:
	if W == 0 {
		X = cF
		goto cq
	}
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(c+W)+6)))
	X = hi
cq:
	if X == 0 {
		goto Z
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+X<<2&28)+uint32(_consts[60])))
	if int32(uint32(aP)>>16) != X {
		goto Z
	}
	hj = *(*int32)(unsafe.Add(a, uint32(c+W)+12))
	cG = c + hj
	cH = aP & 65535
	cI = cH << 3
	mg = int64(*(*uint8)(unsafe.Add(a, uint32(cG+cH+cI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = mg
	pl = *(*float64)(unsafe.Add(a, uint32(cG+cI+aP&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = pl
cr:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bb
	em = 4638496509959077888
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = em
	en = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bc
	mj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = mk
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = em
	Fn9870(m, b+3088, b+1040, b+1024, b+1008)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	goto g
av:
	if d9 == 0 {
		goto y
	}
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = lr
	gX = Fn10003(m, b+1376)
	a = m.M
	if gX == 0 {
		goto y
	}
	goto x
b4:
	L = base.I32_trunc_sat_f64_u(pa)
	goto b5
U:
	lw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = lx
	Fn9162(m, b+3088, b+1360, 444056, 3896232)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	goto b7
b8:
	O = base.I32_trunc_sat_f64_u(pc)
	goto b9
V:
	lC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = lD
	Fn9162(m, b+3088, b+1296, 444040, 3896304)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	goto cb
cc:
	Q = base.I32_trunc_sat_f64_u(pe)
	goto cd
W:
	lK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = lL
	Fn9162(m, b+3088, b+1248, 444120, 3896376)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	goto cf
cg:
	S = base.I32_trunc_sat_f64_u(pg)
	goto ch
X:
	lS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = lT
	Fn9162(m, b+3088, b+1232, 444136, 3896448)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	goto cj
ck:
	U = base.I32_trunc_sat_f64_u(pi)
	goto cl
Y:
	l9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ma
	Fn9162(m, b+3088, b+1104, 444040, 3896520)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	goto cn
co:
	W = base.I32_trunc_sat_f64_u(pk)
	goto cp
Z:
	mh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = mi
	Fn9162(m, b+3088, b+1056, 444056, 3896592)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	goto cr
aw:
	if eo == 0 {
		goto g
	}
	ml = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = mm
	hm = Fn10003(m, b+992)
	a = m.M
	cJ = base.B2i32(hm == 0)
	goto ax
ay:
	Y = base.I32_trunc_sat_f64_u(pm)
	goto az
z:
	mr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ms
	Fn9162(m, b+3088, b+976, 444056, 3896664)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	goto aB
aC:
	aa = base.I32_trunc_sat_f64_u(po)
	goto aD
A:
	mz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = mA
	Fn9162(m, b+3088, b+912, 444056, 3896736)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	goto aF
h:
	cS = 0
	pq = *(*float64)(unsafe.Add(a, uint32(l3)))
	mF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if mF == 7 {
		goto cs
	}
	ac = cS
ct:
	if ac == 0 {
		ad = cS
		goto cu
	}
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(c+ac)+6)))
	ad = hw
cu:
	if ad == 0 {
		goto aa
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+ad<<2&28)+uint32(_consts[61])))
	if int32(uint32(aS)>>16) != ad {
		goto aa
	}
	hx = *(*int32)(unsafe.Add(a, uint32(c+ac)+12))
	cT = c + hx
	cU = aS & 65535
	cV = cU << 3
	mG = int64(*(*uint8)(unsafe.Add(a, uint32(cT+cU+cV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = mG
	pr = *(*float64)(unsafe.Add(a, uint32(cT+cV+aS&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = pr
cv:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eu
	mJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = mK
	Fn9881(m, b+3088, b+816, b+800)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	mL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = mM
	cW = 0
	ps = *(*float64)(unsafe.Add(a, uint32(l3)))
	mN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if mN == 7 {
		goto cw
	}
	ae = cW
cx:
	if ae == 0 {
		af = cW
		goto cy
	}
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(c+ae)+6)))
	af = hA
cy:
	if af == 0 {
		goto ab
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+af<<2&28)+uint32(_consts[62])))
	if int32(uint32(aT)>>16) != af {
		goto ab
	}
	hB = *(*int32)(unsafe.Add(a, uint32(c+ae)+12))
	cX = c + hB
	cY = aT & 65535
	cZ = cY << 3
	mO = int64(*(*uint8)(unsafe.Add(a, uint32(cX+cY+cZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = mO
	pt = *(*float64)(unsafe.Add(a, uint32(cX+cZ+aT&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = pt
cz:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = bh
	ew = 4687774422092742656
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ew
	ex = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bi
	mR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = mS
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ew
	Fn9870(m, b+3088, b+768, b+752, b+736)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	c0 = 0
	pu = *(*float64)(unsafe.Add(a, uint32(l3)))
	mT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if mT == 7 {
		goto cA
	}
	ag = c0
cB:
	if ag == 0 {
		ah = c0
		goto cC
	}
	hE = int32(*(*uint16)(unsafe.Add(a, uint32(c+ag)+6)))
	ah = hE
cC:
	if ah == 0 {
		goto ac
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+ah<<2&28)+uint32(_consts[63])))
	if int32(uint32(aU)>>16) != ah {
		goto ac
	}
	hF = *(*int32)(unsafe.Add(a, uint32(c+ag)+12))
	c1 = c + hF
	c2 = aU & 65535
	c3 = c2 << 3
	mU = int64(*(*uint8)(unsafe.Add(a, uint32(c1+c2+c3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = mU
	pv = *(*float64)(unsafe.Add(a, uint32(c1+c3+aU&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = pv
cD:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ey
	mX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = mY
	Fn9881(m, b+3088, b+704, b+688)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	goto i
aG:
	if et == 0 {
		goto i
	}
	mD = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = mE
	hv = Fn10003(m, b+848)
	a = m.M
	if hv == 0 {
		goto i
	}
	goto h
cs:
	ac = base.I32_trunc_sat_f64_u(pq)
	goto ct
aa:
	mH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = mI
	Fn9162(m, b+3088, b+832, 444040, 3896808)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	goto cv
cw:
	ae = base.I32_trunc_sat_f64_u(ps)
	goto cx
ab:
	mP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = mQ
	Fn9162(m, b+3088, b+784, 444072, 3896880)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	goto cz
cA:
	ag = base.I32_trunc_sat_f64_u(pu)
	goto cB
ac:
	mV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = mW
	Fn9162(m, b+3088, b+720, 444040, 3896952)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	goto cD
e:
	od = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = oe
	df = 0
	pD = *(*float64)(unsafe.Add(a, uint32(l3)))
	of = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if of == 7 {
		goto cE
	}
	am = df
cF:
	if am == 0 {
		an = df
		goto cG
	}
	h7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+am)+6)))
	an = h7
cG:
	if an == 0 {
		goto ad
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+an<<2&28)+uint32(_consts[64])))
	if int32(uint32(aX)>>16) != an {
		goto ad
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(c+am)+12))
	dg = c + h8
	dh = aX & 65535
	di = dh << 3
	og = int64(*(*uint8)(unsafe.Add(a, uint32(dg+dh+di&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = og
	pE = *(*float64)(unsafe.Add(a, uint32(dg+di+aX&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = pE
cH:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = eQ
	ia = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ia != 9 {
		goto cI
	}
	oj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ok
	Fn8799(m, b+3232, b+96)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
cJ:
	on = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	oq = *(*int64)(unsafe.Add(a, uint32(l3)))
	or = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = os
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = oq
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = op
	Fn9870(m, b+3088, b+80, b+64, b+48)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	goto F
d:
	m8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = m9
	Fn10157(m, b+3088, b+624, 146424, 3897096)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = au
	na = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = na
	if au == 0 {
		goto e
	}
	px = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	c5 = base.I32_trunc_sat_f64_u(px)
	if au != 7 {
		goto cK
	}
	if c5 == 0 {
		goto e
	}
cK:
	if base.I32_wrap_i64(au) != 72 {
		goto cL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = 1
	hN = *(*int32)(unsafe.Add(a, uint32(c+c5)))
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_convert_i32_u(hN)
cM:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	if 1 < uint64(eB+-1) {
		goto cN
	}
	fj = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	fk = float64(0)
	if base.F64_gt(fj, fk)|base.F64_lt(fj, fk) == 1 {
		goto j
	}
	goto e
aI:
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = m3
	Fn9872(m, b+3088, b+656)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = m5
	goto aJ
aK:
	if eA == 0 {
		goto d
	}
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = m7
	hL = Fn10003(m, b+640)
	a = m.M
	if hL != 0 {
		goto j
	}
	goto d
cL:
	nb = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = nc
	Fn9872(m, b+3088, b+608)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	nd = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ne
	goto cM
cN:
	if eB == 0 {
		goto e
	}
	nf = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ng
	hP = Fn10003(m, b+592)
	a = m.M
	if hP == 0 {
		goto e
	}
	goto j
aL:
	ai = base.I32_trunc_sat_f64_u(py)
	goto aM
B:
	nl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = nm
	Fn9162(m, b+3088, b+576, 443768, 3897168)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	goto aO
aP:
	np = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = nq
	Fn10157(m, b+3232, b+560, 46288, 3897240)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	goto aQ
aR:
	ak = base.I32_trunc_sat_f64_u(pA)
	goto aS
C:
	nz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = nA
	Fn9162(m, b+3088, b+464, 444040, 3897312)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	goto aU
aV:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eM
	Fn10157(m, b+3104, b+416, 96720, 6222336)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	nR = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n0
	Fn9933(m, b+3088, b+400, b+384, b+368, b+352, b+336)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = n2
	goto F
D:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eK
	Fn10157(m, b+3088, b+288, 96720, 3897384)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bj
	nH = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = nI
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bj
	nJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = nO
	Fn9933(m, b+3088, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	nP = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = nQ
	goto aX
aW:
	if eJ == 0 {
		goto E
	}
	nF = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = nG
	h1 = Fn10003(m, b+304)
	a = m.M
	if h1 == 0 {
		goto E
	}
	goto D
cE:
	am = base.I32_trunc_sat_f64_u(pD)
	goto cF
ad:
	oh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = oi
	Fn9162(m, b+3088, b+128, 443768, 3897456)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	goto cH
cI:
	ol = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = om
	Fn10157(m, b+3232, b+112, 46288, 3897528)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	goto cJ
aY:
	ao = base.I32_trunc_sat_f64_u(pF)
	goto aZ
G:
	ov = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ow
	Fn9162(m, b+3088, b+32, 268064, 3897600)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	goto a1
a2:
	eU = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eU
	*(*int64)(unsafe.Add(a, uint32(l0))) = eU
	goto a3
}
func Fn9128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, cS, b, bd, c, d, g, h, i, j, k, l, e, f, Y, be int32
	var ax, bf, cT, o, bg, cU, Z, ag, cV, F, bh, cW, cX, cY, bi, ay int32
	var p, bj, R, q, cZ, c0, az, S, bk, bl, ah, bm, c1, aA, c2, ai int32
	var aB, aC, J, C, H, c3, bn, c4, c5, bo, c6, c7, c8, c9, bp, da int32
	var db, aj, dc, aD, ak, al, dd, de, bq, br, bs, df, aE, dg, am, aF int32
	var aG, I, E, G, dh, bt, di, dj, bu, dk, dl, dm, dn, bv, do, dp int32
	var aa, aH, ab, an, bw, aI, dq, ac, ao, ap, bx, T, aq, aJ, aK, aL int32
	var by, bz, dr, ds, aM, dt, du, dv, dw, dx, bA, dy, dz, dA, aN, bB int32
	var dB, dC, bC, dD, aO, dE, dF, dG, dH, aP, dI, dJ, bD, aQ, aR, ad int32
	var bE, aS, aT, aU, U, ar, aV, aW, aX, bF, bG, dK, dL, aY, V, W int32
	var dM, dN, dO, dP, dQ, bH, v, w, x, y, z, A, D, B, as, aZ int32
	var bI, L, dR, a0, bJ, dS, dT, at, dU, dV, dW, dX, dY, dZ, d0, d1 int32
	var bK, bL, d2, d3, bM, a1, a2, ae, bN, d4, d5, bO, d6, bP, d7, bQ int32
	var bR, d8, d9, ea, eb, bS, ec, ed, ee, bT, bU, a3, bV, bW, ef, a4 int32
	var eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, au int32
	var n, eu, ev, X, ew, ex, ey, bX, bY, av, ez, eA, eB, bZ, b0, a5 float64
	var eC, eD, eE, t, af, b1, b2, s, eF, b3, b4, eG float64
	var r, b5, a6, a7, b6, eH, eI, eJ, eK, eL, eM, a8, b7, eN, b8, b9 int64
	var eO, eP, eQ, eR, N, eS, eT, O, ca, cb, eU, eV, eW, eX, eY, cc int64
	var eZ, e0, cd, ce, e1, e2, cf, e3, e4, e5, e6, e7, e8, e9, fa, fb int64
	var fc, fd, fe, ff, cg, fg, fh, fi, fj, fk, fl, fm, fn, fo, P, fp int64
	var fq, fr, fs, Q, ch, ci, ft, fu, fv, fw, fx, cj, fy, fz, ck, cl int64
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP int64
	var aw, fQ, a9, cm, cn, fR, fS, fT, fU, fV, fW, co, cp, fX, fY, fZ int64
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, cq, ba, cr, cs, gb int64
	var gc, bb, ct, K, gd, ge, gf, gg, cu, cv, cw, cx, gh, gi, gj, gk int64
	var gl, gm, cy, bc, cz, cA, cB, gn, gp, gq, gr, gs, gt, gu, gv, gw int64
	var gx, cC, gy, gz, gA, gB, gC, cD, gD, gE, gF, gG, gH, gI, gJ, cE int64
	var cF, cG, gK, gL, gM, gN, gO, cH, gP, gQ, gR, gS, gT, gU, gV, cI int64
	var cJ, cK, gW, gX, gY, gZ, g0, cL, g1, g2, g3, g4, g5, g6, g7, g8 int64
	var g9, ha, cM, cN, hb, hc, hd, he, hf, hg, hh, hi, cO, hj, hk, hl int64
	var cP, cQ, cR, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx int64
	_, _, _, _, _ = dX, d1, d3, d4, ea
	u = 0
	cS = m.G0
	b = cS - 2208
	m.G0 = b
	bd = -1
	c = u
	d = u
	n = float64(0)
	g = u
	h = u
	i = u
	j = u
	k = u
	l = u
	e = u
	f = u
	Y = u
	be = u
	ax = u
	bf = u
O:
	if bd == 1 {
		goto P
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = r
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if b5 != r {
		a7 = b5
		goto Q
	}
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(l3))) = a6
	a7 = a6
Q:
	cT = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if cT != 0 {
		goto R
	}
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = b6
	*(*int64)(unsafe.Add(a, uint32(l4))) = b6
R:
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = Y
	o = l3 + 8
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	bg = ax & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(bg)
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eu = *(*float64)(unsafe.Add(a, uint32(l1)))
	eH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eI
	Z = b + 1840
	ag = b + 1240
	cV = m.G0
	F = cV - 48
	m.G0 = F
	bh = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if bh == 6 {
		goto S
	}
	if bh != 33 {
		goto T
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = eK
	Fn8721(m, F+32, F+16)
	a = m.M
	eL = *(*int64)(unsafe.Add(a, uint32(F)+40))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(F)+32))
	*(*int64)(unsafe.Add(a, uint32(F))) = eM
	Fn8779(m, Z, F)
	a = m.M
t:
	m.G0 = F + 48
	X = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	if base.F64_gt(X, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(X, float64(2.147483648e+09)) == 0 {
		goto u
	}
	p = Y
	bj = base.I32_trunc_sat_f64_s(X)
U:
	R = base.I32_wrap_i64(a7)
	q = base.B2i32(R == 0)
	if R == 0 {
		goto v
	}
	if R == 6 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	Fn10017(m, 42, 49496)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	hw = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hx
	m.G0 = b + 2208
	return
f:
	goto V
a:
	ee = int32(m.ExcTag)
	hv = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ee == 0 {
		goto W
	}
	m.ExcPending = 1
X:
	return
w:
	aZ = bH
	s = b2
	bI = bf
x:
	switch aZ {
	case 0:
		goto Y
	default:
	}
	if bI != 0 {
		goto Z
	}
	at = as & 1
	if at != 0 {
		goto aa
	}
	dU = *(*int32)(unsafe.Add(a, uint32(B)))
	if dU != 6 {
		goto ab
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = g2
	*(*int64)(unsafe.Add(a, uint32(x))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = B
	g3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	g6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g5
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ha
	Fn9876(m, b+1456, b+248, b+232, b+216, b+200)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cN
aa:
	*(*int64)(unsafe.Add(a, uint32(w))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(at)
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hg
	Fn9291(m, b+1440, b+184, b+168, b+152)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = 0
	dY = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = dY + -1
	aZ = 0
	s = base.F64_add(s, float64(1))
	goto x
c:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	fM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fN
	fO = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fO
	fP = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fP
	Fn9290(m, b+2080, b+872, b+856)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aw
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fQ
	if aw == 0 {
		goto ac
	}
	if aw != 7 {
		goto y
	}
	eC = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.I32_trunc_sat_f64_u(eC) != 0 {
		goto y
	}
ac:
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a9 == 0 {
		goto ad
	}
	if a9 != 7 {
		goto z
	}
	eD = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(eD) != 0 {
		goto z
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	Fn10017(m, 42, 4816)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = ap
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	bx = 0
	if bx < ac {
		goto ae
	}
	T = bx
af:
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = aq + ah
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if uint32(aK) <= uint32(T) {
		aM = aq
		goto A
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if uint32(aL) <= uint32(T) {
		aM = aq
		goto A
	}
	if uint32(aK) < uint32(aL) {
		goto ag
	}
	by = aL
ah:
	bz = (by - T) << 3
	if bz == 0 {
		goto ai
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	base.MemoryFill(m, aq+dr+T<<3, int32(0), bz)
ai:
	ds = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = ds
A:
	*(*int32)(unsafe.Add(a, uint32(aM+ah))) = T
	au = b + 2096
	goto f
aj:
	bs = 0
	if b9 == 72 {
		aE = bs
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fm
	Fn9115(m, b+2064, b+1016)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fo
	Fn10116(m, b+1000)
	a = m.M
	eA = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	aE = base.I32_trunc_sat_f64_u(eA)
ak:
	dg = 0
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	eB = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	aF = am + base.I32_trunc_sat_f64_u(eB)
	aG = am + aE
	I = bs
	E = e
	G = dg
B:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+2088))
	if dh != 72 {
		goto al
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bt <= G {
		goto g
	}
	if uint32(bt) <= uint32(G) {
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if uint32(di) <= uint32(G) {
		goto h
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	P = *(*int64)(unsafe.Add(a, uint32(am+dj+G<<3)))
	if P == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(P) {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = P
i:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fz
	aa = G + 1
j:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 1
	a5 = base.F64_convert_i32_s(I)
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = a5
	if I <= -1 {
		goto an
	}
	ab = E
	an = I
ao:
	bw = I + 1
	if bw < I {
		goto ap
	}
	aI = bw
aq:
	if 2147483646 < uint32(an) {
		goto C
	}
	if base.F64_ne(a5, base.F64_convert_i32_u(an)) != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fB
	Fn10112(m, ah, an, b+888)
	a = m.M
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fD
	I = aI
	E = ab
	G = aa
	goto B
P:
	bH = 1
	b2 = n
	v = g
	w = h
	x = i
	y = j
	z = k
	A = l
	D = Y
	B = be
	as = ax
	goto w
S:
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 2
	cW = *(*int32)(unsafe.Add(a, _consts[1]))
	ev = *(*float64)(unsafe.Add(a, uint32(ag)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW+base.I32_trunc_sat_f64_u(ev))))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+uint32(_consts[27]))))
	*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_convert_i32_u(int32(uint32(cY)>>4) & 1)
	goto t
T:
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(Z))) = 0
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(bg)
	if base.F64_lt(X, float64(0)) != 0 {
		goto ar
	}
	bi = 2147483647
as:
	if base.F64_ne(X, X) != 0 {
		goto at
	}
	ay = bi
au:
	p = ay
	bj = ay
	goto U
ar:
	bi = -2147483648
	goto as
at:
	ay = 0
	goto au
v:
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a8 == 0 {
		goto av
	}
	if a8 != 7 {
		goto D
	}
	ew = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ew) != 0 {
		goto D
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	Fn10017(m, 42, 49544)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto b
D:
	az = (base.B2i32(cU != 6) | base.B2i32(base.I32_trunc_sat_f64_u(eu) != 87744)) & base.B2i32(bj&1 != 0)
	if az != 0 {
		goto c
	}
	S = base.I32_wrap_i64(a8)
	if uint32(S+-80) < 12 {
		goto e
	}
	if 66 < S {
		goto aw
	}
	bk = S + -11
	if 27 < uint32(bk) {
		goto c
	}
	if int32(1)<<(uint(bk)%32)&134217731 == 0 {
		goto c
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	bl = 0
	ah = Fn10106(m, bl, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 72
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = b7
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(ah)
	eN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = eN
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = b8
	b9 = b8 & 4294967295
	if R == bl {
		goto aj
	}
	bm = 0
	if b9 == 72 {
		aA = bm
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	eO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eP
	Fn9115(m, b+2064, b+1224)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eR
	Fn10116(m, b+1208)
	a = m.M
	ex = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	aA = base.I32_trunc_sat_f64_u(ex)
ax:
	c2 = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	ey = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	aB = ai + base.I32_trunc_sat_f64_u(ey)
	aC = ai + aA
	J = bm
	C = f
	H = c2
ay:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+2088))
	if c3 != 72 {
		goto az
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bn <= H {
		goto k
	}
	if uint32(bn) <= uint32(H) {
		goto l
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if uint32(c4) <= uint32(H) {
		goto l
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	N = *(*int64)(unsafe.Add(a, uint32(ai+c5+H<<3)))
	if N == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(N) {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = N
m:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = e0
	aj = H + 1
n:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cd
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = e2
	if R != 6 {
		goto aB
	}
	cf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = C
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = e4
	av = base.F64_convert_i32_s(J)
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	e8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = e7
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fb
	Fn9876(m, b+2000, b+1144, b+1128, b+1112, b+1096)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	ez = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	if J <= -1 {
		goto aC
	}
	ak = C
	al = J
aD:
	if 2147483646 < uint32(al) {
		goto E
	}
	if base.F64_ne(av, base.F64_convert_i32_u(al)) != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = ak
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fd
	Fn10112(m, base.I32_trunc_sat_f64_u(ez), al, b+1032)
	a = m.M
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ff
aE:
	bq = J + 1
	if bq < J {
		goto aF
	}
	br = bq
aG:
	J = br
	C = ak
	H = aj
	goto ay
aw:
	if S == 67 {
		goto e
	}
	if S == 195 {
		goto e
	}
	if S != 72 {
		goto c
	}
	goto e
l:
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cc
	goto m
k:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if eW != 0 {
		goto aH
	}
	if aA == 0 {
		ac = J
		ao = e
		ap = C
		goto d
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = C
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	Fn10117(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = C
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eY
	Fn9116(m, b+1760, b+1160)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	ac = J
	ao = e
	ap = C
	goto d
az:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = C
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eT
	Fn9207(m, b+2016, b+1192)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if uint32(c7) < 3 {
		goto o
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if uint32(c8) <= 2 {
		goto o
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	O = *(*int64)(unsafe.Add(a, uint32(ai+c9)+16))
	if O == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(O) {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = O
p:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if 1 < uint64(cb+-1) {
		goto aJ
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	bY = float64(0)
	if base.F64_gt(bX, bY)|base.F64_lt(bX, bY) != 1 {
		aj = H
		goto n
	}
	goto k
aA:
	if N&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
		*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+2192)) = C
		*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
		*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
		bo = b + 1824
		*(*int64)(unsafe.Add(a, uint32(bo)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bo))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(N)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = int64(uint64(N)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(base.I32_wrap_i64(N))
	goto m
o:
	ca = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ca
	goto p
aI:
	if O&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
		*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+2192)) = C
		*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
		*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
		bp = b + 1808
		*(*int64)(unsafe.Add(a, uint32(bp)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bp))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(O)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = int64(uint64(O)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(base.I32_wrap_i64(O))
	goto p
aJ:
	if cb == 0 {
		aj = H
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = C
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eV
	da = Fn10003(m, b+1176)
	a = m.M
	if da == 0 {
		aj = H
		goto n
	}
	goto k
E:
	cg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cg
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = ak
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cg
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fk
	Fn9292(m, b+1984, b+1080, b+1064, b+1048)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto aE
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = C
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	Fn10017(m, 42, 49576)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto b
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = C
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	if base.F64_gt(av, float64(0)) != 0 {
		goto aK
	}
	aD = 0
aL:
	ak = aD
	al = aD
	goto aD
aK:
	aD = -1
	goto aL
aF:
	br = 2147483647
	goto aG
h:
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cj
	goto i
g:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if fv != 0 {
		goto aM
	}
	if aE == 0 {
		ac = I
		ao = E
		ap = f
		goto d
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	Fn10117(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fx
	Fn9116(m, b+1680, b+952)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	ac = I
	ao = E
	ap = f
	goto d
al:
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fq
	Fn9207(m, b+1728, b+984)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fs
	dl = *(*int32)(unsafe.Add(a, uint32(aG)))
	if uint32(dl) < 3 {
		goto q
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if uint32(dm) <= 2 {
		goto q
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	Q = *(*int64)(unsafe.Add(a, uint32(am+dn)+16))
	if Q == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(Q) {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = Q
r:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if 1 < uint64(ci+-1) {
		goto aO
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	b0 = float64(0)
	if base.F64_gt(bZ, b0)|base.F64_lt(bZ, b0) != 1 {
		aa = G
		goto j
	}
	goto g
am:
	if P&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
		*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+2188)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
		*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
		*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
		bu = b + 1744
		*(*int64)(unsafe.Add(a, uint32(bu)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bu))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(P)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = int64(uint64(P)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(base.I32_wrap_i64(P))
	goto i
q:
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ch
	goto r
aN:
	if Q&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
		*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+2188)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
		*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
		*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
		bv = b + 1712
		*(*int64)(unsafe.Add(a, uint32(bv)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bv))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Q)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = int64(uint64(Q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(base.I32_wrap_i64(Q))
	goto r
aO:
	if ci == 0 {
		aa = G
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fu
	do = Fn10003(m, b+968)
	a = m.M
	if do == 0 {
		aa = G
		goto j
	}
	goto g
an:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	if base.F64_gt(a5, float64(0)) != 0 {
		goto aP
	}
	aH = 0
aQ:
	ab = aH
	an = aH
	goto ao
aP:
	aH = -1
	goto aQ
ap:
	aI = 2147483647
	goto aq
C:
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fJ
	Fn9292(m, b+1696, b+936, b+920, b+904)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fL
	I = aI
	E = ab
	G = aa
	goto B
ae:
	T = ac
	goto af
ag:
	by = aK
	goto ah
z:
	aO = base.I32_wrap_i64(a9)
	if uint32(aO+-1) < 2 {
		goto F
	}
	if aO == 195 {
		goto F
	}
	if aO != 67 {
		goto aR
	}
F:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = K
	gd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ge
	Fn8968(m, b+1408, b+648, b+632, b+616)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
aS:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cu
	Fn9188(m, b+1392, b+600)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	if az == 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	Fn9120(m, b+2064, 4)
	a = m.M
	cw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cw
	cx = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	gh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cw
	Fn9303(m, b+2048, b+584, b+568, 132808088)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gm
	Fn9306(m, b+1360, b+552, b+536)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[68]))) = 2
	*(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[69]))) = 9008642363752449
	cy = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(cy) {
		goto aU
	}
	bc = cy
aV:
	if bc == 0 {
		goto aW
	}
	cz = bc
aX:
	*(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[70]))) = cz
	cA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cA
	cB = 4701758698169565184
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	gn = *(*int64)(unsafe.Add(a, uint32(l1)))
	gp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gn
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	gt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gs
	Fn9894(m, b+1344, b+520, b+504, b+488, b+472)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gv
	V = c
	W = d
aY:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gx
	if base.F64_gt(t, float64(0)) == 0 {
		goto aZ
	}
	af = float64(0)
a0:
	cC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cC
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cC
	Fn9193(m, b+1312, b+456, b+440)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gC
	if R == 0 {
		goto a1
	}
	if a7 != 6 {
		goto a2
	}
	cD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cD
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	gD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	gG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gF
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gJ
	Fn9876(m, b+1296, b+424, b+408, b+392, b+376)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cF
a1:
	cG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cG
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cG
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gO
	Fn9291(m, b+1280, b+360, b+344, b+328)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	b1 = base.F64_add(af, float64(1))
	if base.F64_lt(b1, t) != 0 {
		af = b1
		goto a0
	}
aZ:
	cH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cH
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cH
	Fn9236(m, b+1264, b+312, b+296)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	au = b + 1952
	goto f
y:
	if base.I32_wrap_i64(aw) == 6 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	Fn10017(m, 42, 49648)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto b
a3:
	if az == 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	Fn9120(m, b+2064, 4)
	a = m.M
	cm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cm
	cn = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	fR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cm
	Fn9303(m, b+2048, b+840, b+824, 132808088)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fW
	Fn9306(m, b+1648, b+808, b+792)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[71]))) = 2
	*(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[72]))) = 9008023888461824
	co = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = co
	cp = 4701758388931919872
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	fX = *(*int64)(unsafe.Add(a, uint32(l1)))
	fY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fX
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	f2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f1
	Fn9894(m, b+1632, b+776, b+760, b+744, b+728)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = f4
a5:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = f6
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ga
	Fn9881(m, b+1600, b+712, b+696)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cq
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ba
	aN = base.I32_wrap_i64(ba)
	if aN&-129 == 67 {
		goto G
	}
	if aN < 6 {
		goto G
	}
	eE = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	bB = 0
	if base.B2i32(aN == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eE) == bB) == bB {
		goto a6
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	Fn10017(m, 42, 49688)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto b
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	dz = Fn10106(m, 0, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(dz)
	goto a5
a6:
	cr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cr
	cs = 4662589008746905600
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cr
	Fn9303(m, b+1584, b+680, b+664, 1083501751)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bb
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bb
	if base.I32_wrap_i64(bb) == 6 {
		bC = b + 2088
		bH = 0
		b2 = float64(0)
		v = bC
		w = bC
		x = b + 2056
		y = b + 1480
		z = b + 1528
		A = b + 1912
		D = p
		B = o
		as = q
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	Fn10017(m, 42, 49576)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto b
aR:
	gf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gg
	goto aS
aT:
	if base.F64_gt(t, float64(2.147483647e+09)) == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	Fn10017(m, 45, 6008)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto b
aU:
	bc = 9221120237041090560
	goto aV
aW:
	cz = -2243003720663040
	goto aX
a7:
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto H
	}
	aR = base.I32_trunc_sat_f64_s(t)
	ad = d
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	if 65536 < aR {
		goto a9
	}
	bE = aR
ba:
	aS = Fn10106(m, 0, bE)
	a = m.M
	if base.F64_gt(t, float64(-1)) == 0 {
		goto I
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto I
	}
	aU = c
	U = base.I32_trunc_sat_f64_u(t)
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = aU
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = ar + aS
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if uint32(aW) <= uint32(U) {
		aY = ar
		goto J
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if uint32(aX) <= uint32(U) {
		aY = ar
		goto J
	}
	if uint32(aW) < uint32(aX) {
		goto bc
	}
	bF = aX
bd:
	bG = (bF - U) << 3
	if bG == 0 {
		goto be
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	base.MemoryFill(m, ar+dK+U<<3, int32(0), bG)
be:
	dL = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = dL
J:
	*(*int32)(unsafe.Add(a, uint32(aY+aS))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(aS)
	V = aU
	W = ad
	goto aY
H:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	if base.F64_lt(t, float64(0)) != 0 {
		goto bf
	}
	bD = 2147483647
bg:
	if base.F64_ne(t, t) != 0 {
		goto bh
	}
	aQ = bD
bi:
	aR = aQ
	ad = aQ
	goto a8
bf:
	bD = -2147483648
	goto bg
bh:
	aQ = 0
	goto bi
a9:
	bE = 4
	goto ba
I:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	if base.F64_gt(t, float64(0)) != 0 {
		goto bj
	}
	aT = 0
bk:
	aU = aT
	U = aT
	goto bb
bj:
	aT = -1
	goto bk
bc:
	bF = aW
	goto bd
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	Fn10017(m, 42, 49576)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto b
Z:
	ea = 0
	eb = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = eb + -1
	hp = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = hp
	hq = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = hq
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	bS = as & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(bS)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = B
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hs
	Fn9006(m, b+1424, b+280)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(bS)
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hu
	Fn10015(m, b+264)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(at)
	Fn10017(m, 42, 49576)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto b
K:
	cR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cR
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(L)
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cR
	Fn9236(m, b+1504, b+56, b+40)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	au = b + 1952
	goto f
s:
	*(*int64)(unsafe.Add(a, uint32(y))) = 195
	cO = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(L)
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cO
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hl
	Fn9303(m, b+1488, b+24, b+8, 344506837)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = 0
	bK = *(*int32)(unsafe.Add(a, _consts[65]))
	bL = bK + 1
	*(*int32)(unsafe.Add(a, _consts[65])) = bL
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cQ
	d2 = *(*int32)(unsafe.Add(a, _consts[75]))
	if bK < d2 {
		bP = bL
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(L)
	d3 = 0
	bM = *(*int32)(unsafe.Add(a, _consts[65]))
	a1 = *(*int32)(unsafe.Add(a, _consts[75]))
	if bM <= a1 {
		bN = a1
		goto bl
	}
	a2 = a1
bm:
	if a2 != 0 {
		goto bn
	}
	ae = 8
bo:
	if ae < bM {
		a2 = ae
		goto bm
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = ae
	bN = ae
bl:
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[76]))
	bO = Fn8674(m, d5, bN*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[76])) = bO
	if bO != 0 {
		goto bp
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	if cL == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(L)
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hi
	dZ = Fn10003(m, b+72)
	a = m.M
	if dZ != 0 {
		goto K
	}
	goto s
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = B
	L = as & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(L)
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gV
	Fn9881(m, b+1552, b+136, b+120)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cJ
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if a0&-129 == 67 {
		goto M
	}
	if a0 < 6 {
		goto M
	}
	eF = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	bJ = 0
	if base.B2i32(a0 == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eF) == bJ) == bJ {
		goto br
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(L)
	Fn10017(m, 42, 49720)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto b
br:
	*(*int64)(unsafe.Add(a, uint32(z))) = 195
	cK = 4662782522793394176
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(L)
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cK
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gY
	Fn9303(m, b+1536, b+104, b+88, 931225541)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = g0
	cL = *(*int64)(unsafe.Add(a, uint32(v)))
	if 1 < uint64(cL+-1) {
		goto bq
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) == 1 {
		goto K
	}
	goto s
L:
	d7 = *(*int32)(unsafe.Add(a, _consts[76]))
	bQ = d7 + bP*164 + -164
	bR = b + 1260
	if bR == 0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	aZ = 1
	bI = 0
	goto x
bp:
	d6 = *(*int32)(unsafe.Add(a, _consts[65]))
	bP = d6
	goto L
bn:
	ae = a2 << 1
	goto bo
bs:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bT = int32(hv)
	m.G0 = b
	bU = *(*int32)(unsafe.Add(a, uint32(bT+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = b + 1260
	bW = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if bW == 0 {
		goto N
	}
	if bV == 0 {
		goto N
	}
	ef = *(*int32)(unsafe.Add(a, uint32(a3)))
	if ef == bV {
		goto bt
	}
	a4 = 0
bu:
	if a4 != 0 {
		eg = *(*int32)(unsafe.Add(a, uint32(b)+2204))
		eh = *(*int32)(unsafe.Add(a, uint32(b)+2200))
		ei = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2199)))
		ej = *(*int32)(unsafe.Add(a, uint32(b)+2192))
		ek = *(*int32)(unsafe.Add(a, uint32(b)+2188))
		el = *(*int32)(unsafe.Add(a, uint32(b)+2184))
		em = *(*int32)(unsafe.Add(a, uint32(b)+2180))
		en = *(*int32)(unsafe.Add(a, uint32(b)+2176))
		eo = *(*int32)(unsafe.Add(a, uint32(b)+2172))
		ep = *(*int32)(unsafe.Add(a, uint32(b)+2168))
		eq = *(*int32)(unsafe.Add(a, uint32(b)+2164))
		eG = *(*float64)(unsafe.Add(a, uint32(b)+2152))
		er = *(*int32)(unsafe.Add(a, uint32(b)+2148))
		es = *(*int32)(unsafe.Add(a, uint32(b)+2144))
		bd = a4
		c = es
		d = er
		n = eG
		g = eq
		h = ep
		i = eo
		j = en
		k = em
		l = el
		e = ek
		f = ej
		Y = eh
		be = eg
		ax = ei
		bf = bU
		goto O
	}
	Fn66(m, a3, bU)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	a4 = bW
	goto bu
}
func Fn9739(m *base.Module, l0 int32) {
	b := m.M
	var dF, a, dG, dH, dI, dJ, g, ac, dK, dL, dM, dN, dO, aI, v, aJ int32
	var an, dP, dQ, dR, aK, dS, dT, dU, dV, dW, h, dX, aL, ao, dY, dZ int32
	var d0, aM, d1, d2, d3, d4, d5, aN, ap, d6, d7, d8, aO, d9, ea, eb int32
	var ec, ed, ee, ef, eg, eh, ei, ej, ek, aP, w, aQ, aq, el, em, en int32
	var aR, eo, ep, eq, er, es, aS, x, aT, ar, et, eu, ev, aU, ew, ex int32
	var ey, ez, eA, aV, y, aW, as, eB, eC, eD, aX, eE, eF, eG, eH, eI int32
	var eJ, eK, at, eL, aY, ad, eM, eN, eO, aZ, ae, a0, a1, au, eP, eQ int32
	var T, a2, a3, eR, eS, eT, a4, a5, a6, a7, a8, eU, a9, ba, eV, eW int32
	var eX, eY, bb, av, eZ, e0, e1, bc, e2, e3, e4, e5, aw, e6, bd, af int32
	var e7, e8, e9, be, ag, bf, bg, ax, fa, fb, U, bh, bi, fc, fd, fe int32
	var bj, bk, bl, bm, bn, ff, bo, bp, fg, fh, fi, fj, fk, i, j, fl int32
	var fm, fn, fo, fp, fq, bq, z, br, ay, fr, fs, ft, bs, fu, fv, fw int32
	var fx, fy, bt, A, bu, az, fz, fA, fB, bv, fC, fD, fE, fF, fG, bw int32
	var B, bx, aA, fH, fI, fJ, by, fK, fL, fM, fN, fO, fP, fQ, fR, aB int32
	var fS, bz, ah, fT, fU, fV, bA, ai, bB, bC, aC, fW, fX, V, bD, bE int32
	var fY, fZ, f0, bF, bG, bH, bI, bJ, f1, bK, bL, f2, f3, f4, f5, f6 int32
	var f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, bM, aj, Q, bN, gh, gi int32
	var bO, d, bP, gj, gk, gl int32
	var c, gm, gn, bQ, ak, bR, bS, gp, gq, gr, gs, gt, gu, gv, gw, C int64
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM int64
	var bT, bU, gN, bV, gO, gP, gQ, bW, gR, gS, bX, D, bY, gT, gU, bZ int64
	var b0, b1, gV, gW, gX, gY, b2, b3, gZ, b4, g0, g1, g2, g3, g4, b5 int64
	var g5, g6, b6, R, b7, b8, b9, g7, g8, E, ca, cb, g9, ha, hb, hc int64
	var cc, cd, hd, he, hf, hg, ce, cf, hh, cg, hi, hj, hk, hl, hm, hn int64
	var ch, ci, ho, hp, hq, hr, hs, ht, hu, hv, cj, hw, hx, ck, hy, hz int64
	var hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, F, hK, hL, hM, hN, hO int64
	var hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, cl, cm, h2 int64
	var cn, h3, h4, h5, h6, h7, co, h8, h9, cp, ia, ib, G, ic, id, ie int64
	var ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, cq int64
	var cr, iv, cs, iw, ix, iy, ct, cu, iz, iA, iB, iC, iD, iE, H, iF int64
	var iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, cv int64
	var cw, iV, cx, iW, iX, iY, iZ, cy, cz, i0, i1, i2, i3, i4, i5, i6 int64
	var i7, cA, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, cB, ji, jj, jk int64
	var jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA int64
	var jB, jC, jD, jE, I, cC, cD, jF, jG, jH, jI, cE, cF, jJ, jK, jL int64
	var jM, cG, cH, jN, cI, jO, jP, jQ, jR, jS, cJ, cK, jT, jU, jV, jW int64
	var cL, jX, cM, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka int64
	var kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq int64
	var kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, S, cN, kE int64
	var kF, al, cO, cP, kG, kH, kI, kJ, kK, kL, kM, kN, kO, J, kP, kQ int64
	var kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6 int64
	var cQ, cR, k7, cS, k8, k9, la, lb, lc, cT, ld, le, cU, lf, lg, K int64
	var lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw int64
	var lx, ly, cV, cW, lz, cX, lA, lB, lC, lD, lE, cY, cZ, lF, lG, lH int64
	var lI, lJ, lK, L, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW int64
	var lX, lY, lZ, l1, l2, l3, c0, c1, l4, c2, l5, l6, l7, l8, c3, c4 int64
	var l9, ma, mb, mc, md, me, mf, mg, c5, c6, c7, am, c8, c9, mh, mi int64
	var mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, da, mu, mv, mw, mx int64
	var my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN int64
	var mO, aD, db, dc, mP, mQ, mR, mS, mT, mU, mV, mW, dd, de, l, df int64
	var n, dg, dh, o, di, dj, dk, p, mX, mY, dl, q, dm, dn, r, do int64
	var dp, s, dq, dr, ds, t, mZ, m0, dt, u, du, m1, m2, m3, m4, dv int64
	var m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, dw int64
	var nk, nl, nm int64
	var k, nn, no, np, nq, nr, ns, nt, f, nu, nv, nw, nx, ny, nz, nA float64
	var nB, W, nC, nD, dx, nE, nF, N, X, nG, nH, dy, aE, dz, nI, nJ float64
	var Y, nK, nL, O, Z, nM, nN, dA, aF, dB, nO, e, nP, nQ, nR, nS float64
	var nT, nU, nV, aa, nW, nX, nY, P, ab, nZ, n0, dC, aG, dD, n1, n2 float64
	var aH, dE, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe float64
	_, _, _, _, _ = dK, dX, eg, fl, fm
	dF = m.G0
	a = dF - 6544
	m.G0 = a
	if 33030144 <= uint32(a+4496) {
		goto F
	}
	dG = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(dG-(a+4496)) < 131073 {
		goto F
	}
	Fn8678(m, a+4496)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
F:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = c
	gm = *(*int64)(unsafe.Add(b, _consts[97]))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = gm
	gn = *(*int64)(unsafe.Add(b, _consts[98]))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = gn
	bQ = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = c
	Fn9870(m, a+4480, a+3040, a+3024, a+3008)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = ak
	bR = 4697488229367021568
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = ak
	bS = 4697483178485481472
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = ak
	Fn9644(m, a+4448, a+2992, a+2976)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[1]))
	k = float64(0)
aq:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = k
	ac = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	dK = base.B2i32(ac != 72)
	if ac != 72 {
		goto ar
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = 1
	nn = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	dL = *(*int32)(unsafe.Add(b, uint32(g+base.I32_trunc_sat_f64_u(nn))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = base.F64_convert_i32_u(dL)
as:
	gr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99])))
	if gr != 1 {
		goto G
	}
	gs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	if gs != 1 {
		goto G
	}
	no = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[100])))
	np = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	if base.F64_lt(no, np) != 0 {
		goto H
	}
at:
	S = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = S
	cN = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = cN
	kE = *(*int64)(unsafe.Add(b, _consts[97]))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = kE
	kF = *(*int64)(unsafe.Add(b, _consts[98]))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = kF
	Fn9870(m, a+4192, a+2912, a+2896, a+2880)
	b = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	al = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = al
	cO = 4697488229367021568
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = al
	cP = 4697488538604666880
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = al
	Fn9644(m, a+4176, a+2864, a+2848)
	b = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	j = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	fl = base.B2i32(j != 72)
	fm = base.B2i32(j&-129 != 67)
	e = float64(0)
au:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = e
	if j != 72 {
		goto av
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = 1
	nP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	fn = *(*int32)(unsafe.Add(b, uint32(i+base.I32_trunc_sat_f64_u(nP))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = base.F64_convert_i32_u(fn)
aw:
	kK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	if kK != 1 {
		goto ax
	}
	nQ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	if base.F64_lt(e, nQ) != 0 {
		goto I
	}
ay:
	db = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = dc
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = dc
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = db
	Fn10157(m, a+4080, a+2784, 1104832, 6332784)
	b = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	mP = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = mP
	mQ = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = mQ
	f6 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[99])))
	if f6 == 0 {
		goto az
	}
	mR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = mR
	mS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = mS
	mT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = mT
	mU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = mU
	Fn9166(m, a+4080, a+2768, 1104824, a+2752, 6332856, 1)
	b = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	mV = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = mV
	mW = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = mW
	dd = 4697496063387369472
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = dd
	de = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = de
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = de
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = l
	Fn9732(m, a+4464, a+2736, a+2720, a+2704)
	b = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	df = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = df
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = n
	dg = 4697507161582862336
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = dg
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = dg
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = df
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = n
	Fn9732(m, a+4432, a+2688, a+2672, a+2656)
	b = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	dh = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = dh
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = o
	di = 4697507539539984384
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = di
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = di
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = dh
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = o
	Fn9732(m, a+4400, a+2640, a+2624, a+2608)
	b = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	dj = 4697517194626465792
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = dj
	dk = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = dk
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = dj
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = dk
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = p
	mX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = mX
	mY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = mY
	Fn9732(m, a+4368, a+2592, a+2576, a+2560)
	b = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	dl = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = dl
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = q
	dm = 4697517675662802944
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = dm
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = dm
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = dl
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = q
	Fn9732(m, a+4320, a+2544, a+2528, a+2512)
	b = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	dn = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = dn
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = r
	do = 4697518603375738880
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = do
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = do
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = dn
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = r
	Fn9732(m, a+4304, a+2496, a+2480, a+2464)
	b = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	dp = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = dp
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = s
	dq = 4697518946973122560
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = dp
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = s
	Fn9732(m, a+4272, a+2448, a+2432, a+2416)
	b = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	dr = 4697519015692599296
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = dr
	ds = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = ds
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = dr
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = t
	mZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = mZ
	m0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = m0
	Fn9732(m, a+4240, a+2400, a+2384, a+2368)
	b = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	dt = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = dt
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = u
	du = 4697519118771814400
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = du
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = du
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = dt
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = u
	Fn9732(m, a+4224, a+2352, a+2336, a+2320)
	b = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	bM = 2
	Fn9120(m, a+4080, bM)
	b = m.M
	m1 = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = m1
	m2 = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = m2
	aj = *(*int32)(unsafe.Add(b, _consts[1]))
	dE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	Q = aj + base.I32_trunc_sat_f64_u(dE)
	n3 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(b, uint32(Q)+24)) = n3
	m3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*uint8)(unsafe.Add(b, uint32(Q)+16)) = uint8(m3)
	n4 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(b, uint32(Q)+32)) = n4
	m4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*uint8)(unsafe.Add(b, uint32(Q)+17)) = uint8(m4)
	*(*uint16)(unsafe.Add(b, uint32(Q))) = uint16(bM)
	bN = *(*int32)(unsafe.Add(b, uint32(aj)+uint32(_consts[105])))
	if bN != 0 {
		goto aA
	}
	gh = Fn10115(m, 1110248)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3072)) = base.F64_convert_i32_u(gh)
	dv = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = dv
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = dv
	m5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = m5
	m6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = m6
	m7 = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = m7
	Fn9394(m, a+4080, a+2304, 6328896, a+2288)
	b = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
aB:
	m8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	bO = 10
	Fn9120(m, a+4080, bO)
	b = m.M
	m9 = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = m9
	na = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(l0))) = na
	n5 = *(*float64)(unsafe.Add(b, uint32(l0)))
	d = aj + base.I32_trunc_sat_f64_u(n5)
	n6 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[100])))
	*(*float64)(unsafe.Add(b, uint32(d)+24)) = n6
	nb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99])))
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(nb)
	n7 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*float64)(unsafe.Add(b, uint32(d)+32)) = n7
	nc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*uint8)(unsafe.Add(b, uint32(d)+17)) = uint8(nc)
	n8 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*float64)(unsafe.Add(b, uint32(d)+40)) = n8
	nd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*uint8)(unsafe.Add(b, uint32(d)+18)) = uint8(nd)
	n9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*float64)(unsafe.Add(b, uint32(d)+48)) = n9
	ne = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*uint8)(unsafe.Add(b, uint32(d)+19)) = uint8(ne)
	oa = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(b, uint32(d)+56)) = oa
	nf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*uint8)(unsafe.Add(b, uint32(d)+20)) = uint8(nf)
	ob = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*float64)(unsafe.Add(b, uint32(d)+64)) = ob
	ng = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*uint8)(unsafe.Add(b, uint32(d)+21)) = uint8(ng)
	oc = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*float64)(unsafe.Add(b, uint32(d)+72)) = oc
	nh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*uint8)(unsafe.Add(b, uint32(d)+22)) = uint8(nh)
	od = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(b, uint32(d)+80)) = od
	ni = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(b, uint32(d)+23)) = uint8(ni)
	oe = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(b, uint32(d)+96)) = oe
	nj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*uint8)(unsafe.Add(b, uint32(d)+88)) = uint8(nj)
	*(*uint8)(unsafe.Add(b, uint32(d)+89)) = uint8(m8)
	*(*float64)(unsafe.Add(b, uint32(d)+104)) = dE
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(bO)
	bP = *(*int32)(unsafe.Add(b, uint32(aj)+uint32(_consts[106])))
	if bP != 0 {
		goto aC
	}
	gj = Fn10115(m, 1110416)
	b = m.M
	dw = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = dw
	*(*float64)(unsafe.Add(b, uint32(a)+3056)) = base.F64_convert_i32_u(gj)
	nk = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = nk
	nl = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = nl
	nm = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = nm
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = dw
	Fn9394(m, a+4080, a+2272, 6328968, a+2256)
	b = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
aD:
	m.G0 = a + 6544
	return
a:
	return
aE:
	Fn10017(m, 42, 1103040)
	b = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	gp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = gq
	Fn9872(m, a+4432, a+2960)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto as
H:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = k
	if ac != 72 {
		goto aF
	}
	if base.F64_gt(k, float64(-1)) == 0 {
		goto J
	}
	if base.F64_lt(k, float64(4.294967296e+09)) == 0 {
		goto J
	}
	v = base.I32_trunc_sat_f64_u(k)
aG:
	if 2147483646 < uint32(v) {
		goto K
	}
	if base.F64_ne(k, base.F64_convert_i32_u(v)) != 0 {
		goto K
	}
	nq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	aJ = base.I32_trunc_sat_f64_u(nq)
	an = g + aJ
	dP = *(*int32)(unsafe.Add(b, uint32(an)))
	if uint32(dP) <= uint32(v) {
		goto c
	}
	dQ = *(*int32)(unsafe.Add(b, uint32(an)+8))
	if uint32(dQ) <= uint32(v) {
		goto c
	}
	dR = *(*int32)(unsafe.Add(b, uint32(an)+4))
	C = *(*int64)(unsafe.Add(b, uint32(g+dR+v<<3)))
	if C == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(C) {
		goto aH
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = C
d:
	bU = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = bU
	gN = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = gN
	if base.I32_wrap_i64(bU) != 0 {
		goto aI
	}
	*(*float64)(unsafe.Add(b, uint32(a)+4064)) = base.F64_convert_i32_u(aJ)
	bV = 72
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = bV
	gO = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = gO
	Fn9424(m, a+4368, a+1424, v)
	b = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
aI:
	gP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = gQ
e:
	bW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = bW
	gR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = gS
	bX = 4697488263726759936
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = bW
	Fn9644(m, a+4416, a+1408, a+1392)
	b = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	dX = base.B2i32(h != 72)
	if h != 72 {
		goto aJ
	}
	nr = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	aL = base.I32_trunc_sat_f64_u(nr)
	ao = g + aL
	dY = *(*int32)(unsafe.Add(b, uint32(ao)))
	if dY == 0 {
		goto f
	}
	dZ = *(*int32)(unsafe.Add(b, uint32(ao)+8))
	if dZ == 0 {
		goto f
	}
	d0 = *(*int32)(unsafe.Add(b, uint32(ao)+4))
	D = *(*int64)(unsafe.Add(b, uint32(g+d0)))
	if D == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(D) {
		goto aK
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = D
g:
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = b3
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = gZ
	if base.I32_wrap_i64(b3) != 0 {
		goto aL
	}
	*(*float64)(unsafe.Add(b, uint32(a)+4032)) = base.F64_convert_i32_u(aL)
	b4 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = b4
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = g0
	Fn9424(m, a+4080, a+1312, 0)
	b = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = g2
aL:
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = g4
L:
	b5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = b5
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = g6
	b6 = 4697488298086498304
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = b5
	Fn9879(m, a+4352, a+1296, a+1280)
	b = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	R = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = R
	b7 = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = R
	b8 = *(*int64)(unsafe.Add(b, _consts[98]))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = b8
	b9 = *(*int64)(unsafe.Add(b, _consts[97]))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = b8
	Fn9870(m, a+4336, a+1264, a+1248, a+1232)
	b = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = g8
	if h != 72 {
		goto aM
	}
	ns = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	aN = base.I32_trunc_sat_f64_u(ns)
	ap = g + aN
	d6 = *(*int32)(unsafe.Add(b, uint32(ap)))
	if d6 == 0 {
		goto h
	}
	d7 = *(*int32)(unsafe.Add(b, uint32(ap)+8))
	if d7 == 0 {
		goto h
	}
	d8 = *(*int32)(unsafe.Add(b, uint32(ap)+4))
	E = *(*int64)(unsafe.Add(b, uint32(g+d8)))
	if E == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(E) {
		goto aN
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = E
i:
	cf = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = cf
	hh = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = hh
	if base.I32_wrap_i64(cf) != 0 {
		goto aO
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3936)) = base.F64_convert_i32_u(aN)
	cg = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = cg
	hi = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = hi
	Fn9424(m, a+4080, a+1152, 0)
	b = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = hk
aO:
	hl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = hm
M:
	hn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	if hn != 1 {
		goto aP
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = 1
	nt = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = base.F64_add(nt, float64(1))
aQ:
	hs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = hv
	Fn9877(m, a+4320, a+1104, a+1088)
	b = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	ee = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	if ee == 0 {
		goto aR
	}
	cj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = cj
	hw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = hx
	ck = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = cj
	hy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = hz
	Fn9292(m, a+4304, a+1072, a+1056, a+1040)
	b = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eg = base.B2i32(h&-129 != 67)
	f = float64(1)
aS:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = f
	if h != 72 {
		goto aT
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = 1
	nu = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	eh = *(*int32)(unsafe.Add(b, uint32(g+base.I32_trunc_sat_f64_u(nu))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = base.F64_convert_i32_u(eh)
aU:
	hE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	if hE != 1 {
		goto N
	}
	hF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	if hF != 1 {
		goto N
	}
	nv = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	nw = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	if base.F64_lt(nv, nw) != 0 {
		goto O
	}
aV:
	if h != 72 {
		goto aW
	}
	nI = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	bb = base.I32_trunc_sat_f64_u(nI)
	av = g + bb
	eZ = *(*int32)(unsafe.Add(b, uint32(av)))
	if eZ == 0 {
		goto j
	}
	e0 = *(*int32)(unsafe.Add(b, uint32(av)+8))
	if e0 == 0 {
		goto j
	}
	e1 = *(*int32)(unsafe.Add(b, uint32(av)+4))
	I = *(*int64)(unsafe.Add(b, uint32(g+e1)))
	if I == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(I) {
		goto aX
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = I
k:
	cH = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = cH
	jN = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = jN
	if base.I32_wrap_i64(cH) != 0 {
		goto aY
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3760)) = base.F64_convert_i32_u(bb)
	cI = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cI
	jO = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = jO
	Fn9424(m, a+4080, a+912, 0)
	b = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	jP = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = jP
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = jQ
aY:
	jR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = jR
	jS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = jS
P:
	cJ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = cJ
	cK = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = cK
	jT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = jT
	jU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = jU
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cK
	jV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = jV
	jW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = jW
	Fn9874(m, a+4080, a+896, a+880, a+864)
	b = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = cL
	jX = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = jX
	cM = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))))
	if base.I32_wrap_i64(cL) != 1 {
		goto aZ
	}
	aw = base.I32_wrap_i64(cM)
	if aw == 72 {
		goto a0
	}
	if aw == 81 {
		goto a1
	}
	if aw != 0 {
		goto a2
	}
	Fn10017(m, 42, 1103040)
	b = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	gt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = gw
	dN = Fn10149(m, a+2944, a+2928)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN != -1 {
		goto at
	}
	goto H
c:
	bT = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = bT
	goto d
aF:
	if ac&-129 != 67 {
		goto a3
	}
	gB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = gE
	Fn9060(m, a+4080, a+1488, a+1472)
	b = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = gG
	goto e
J:
	if base.F64_gt(k, float64(0)) != 0 {
		goto a4
	}
	aI = 0
a5:
	v = aI
	goto aG
a4:
	aI = -1
	goto a5
K:
	gx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = gA
	Fn9878(m, a+4384, a+1456, a+1440)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto e
aH:
	if C&4398046511104 != 0 {
		aK = a + 4080
		*(*int64)(unsafe.Add(b, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+4080)) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto d
a3:
	gH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = gK
	Fn9878(m, a+4080, a+1520, a+1504)
	b = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = gM
	goto e
f:
	b2 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = b2
	goto g
aJ:
	if h&-129 != 67 {
		goto a6
	}
	bY = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = bY
	gT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = gU
	bZ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = bY
	Fn9060(m, a+4400, a+1344, a+1328)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto L
aK:
	if D&4398046511104 != 0 {
		aM = a + 4080
		*(*int64)(unsafe.Add(b, uint32(aM)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+4080)) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto g
a6:
	b0 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = b0
	b1 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = b1
	gV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = gW
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = b1
	Fn9878(m, a+4080, a+1376, a+1360)
	b = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = gY
	goto L
h:
	ce = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = ce
	goto i
aM:
	if h&-129 != 67 {
		goto a7
	}
	ca = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = ca
	cb = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = cb
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ha
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = cb
	Fn9060(m, a+4080, a+1184, a+1168)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = hc
	goto M
aN:
	if E&4398046511104 != 0 {
		aO = a + 4080
		*(*int64)(unsafe.Add(b, uint32(aO)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+4080)) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto i
a7:
	cc = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = cc
	cd = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = cd
	hd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = he
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = cd
	Fn9878(m, a+4080, a+1216, a+1200)
	b = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = hg
	goto M
aP:
	ch = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = ch
	ci = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = ci
	ho = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = hp
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = ci
	Fn9558(m, a+4080, a+1136, a+1120)
	b = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	hq = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = hr
	goto aQ
aR:
	Fn10017(m, 42, 1103040)
	b = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	Fn10017(m, 42, 1103040)
	b = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	hA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = hA
	hB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = hB
	Fn9872(m, a+4080, a+1024)
	b = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	hC = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = hD
	goto aU
O:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = f
	if h != 72 {
		goto a9
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto Q
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto Q
	}
	w = base.I32_trunc_sat_f64_u(f)
ba:
	if 2147483646 < uint32(w) {
		goto R
	}
	if base.F64_ne(f, base.F64_convert_i32_u(w)) != 0 {
		goto R
	}
	nx = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	aQ = base.I32_trunc_sat_f64_u(nx)
	aq = g + aQ
	el = *(*int32)(unsafe.Add(b, uint32(aq)))
	if uint32(el) <= uint32(w) {
		goto l
	}
	em = *(*int32)(unsafe.Add(b, uint32(aq)+8))
	if uint32(em) <= uint32(w) {
		goto l
	}
	en = *(*int32)(unsafe.Add(b, uint32(aq)+4))
	F = *(*int64)(unsafe.Add(b, uint32(g+en+w<<3)))
	if F == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(F) {
		goto bb
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = F
m:
	cm = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = cm
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = h2
	if base.I32_wrap_i64(cm) != 0 {
		goto bc
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3856)) = base.F64_convert_i32_u(aQ)
	cn = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cn
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+3856))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = h3
	Fn9424(m, a+4080, a+560, w)
	b = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = h5
bc:
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = h6
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = h7
n:
	co = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = co
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = h8
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = h9
	cp = 4697488504244928512
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = co
	Fn9879(m, a+4288, a+544, a+528)
	b = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = f
	ia = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = ia
	ib = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = ib
	if h != 72 {
		goto bd
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto S
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto S
	}
	x = base.I32_trunc_sat_f64_u(f)
be:
	if 2147483646 < uint32(x) {
		goto T
	}
	if base.F64_ne(f, base.F64_convert_i32_u(x)) != 0 {
		goto T
	}
	ny = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	aT = base.I32_trunc_sat_f64_u(ny)
	ar = g + aT
	et = *(*int32)(unsafe.Add(b, uint32(ar)))
	if uint32(et) <= uint32(x) {
		goto o
	}
	eu = *(*int32)(unsafe.Add(b, uint32(ar)+8))
	if uint32(eu) <= uint32(x) {
		goto o
	}
	ev = *(*int32)(unsafe.Add(b, uint32(ar)+4))
	G = *(*int64)(unsafe.Add(b, uint32(g+ev+x<<3)))
	if G == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(G) {
		goto bf
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = G
p:
	cr = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = cr
	iv = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = iv
	if base.I32_wrap_i64(cr) != 0 {
		goto bg
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3824)) = base.F64_convert_i32_u(aT)
	cs = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cs
	iw = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = iw
	Fn9424(m, a+4272, a+416, x)
	b = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
bg:
	ix = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = iy
q:
	ct = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = ct
	cu = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = cu
	iz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = iz
	iA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = iA
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = cu
	iB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = iC
	Fn9874(m, a+4080, a+400, a+384, a+368)
	b = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = iE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = f
	if h != 72 {
		goto bh
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto U
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto U
	}
	y = base.I32_trunc_sat_f64_u(f)
bi:
	if 2147483646 < uint32(y) {
		goto V
	}
	if base.F64_ne(f, base.F64_convert_i32_u(y)) != 0 {
		goto V
	}
	nz = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	aW = base.I32_trunc_sat_f64_u(nz)
	as = g + aW
	eB = *(*int32)(unsafe.Add(b, uint32(as)))
	if uint32(eB) <= uint32(y) {
		goto r
	}
	eC = *(*int32)(unsafe.Add(b, uint32(as)+8))
	if uint32(eC) <= uint32(y) {
		goto r
	}
	eD = *(*int32)(unsafe.Add(b, uint32(as)+4))
	H = *(*int64)(unsafe.Add(b, uint32(g+eD+y<<3)))
	if H == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(H) {
		goto bj
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = H
s:
	cw = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = cw
	iV = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = iV
	if base.I32_wrap_i64(cw) != 0 {
		goto bk
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3792)) = base.F64_convert_i32_u(aW)
	cx = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cx
	iW = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = iW
	Fn9424(m, a+4224, a+256, y)
	b = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
bk:
	iX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = iX
	iY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = iY
t:
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	if iZ != 1 {
		goto bl
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = 1
	nA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = base.F64_add(nA, float64(1))
bm:
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = i4
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = i5
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = i6
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = i7
	Fn9877(m, a+4208, a+208, a+192)
	b = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	cA = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))))
	eK = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	if eK != 1 {
		goto bn
	}
	at = base.I32_wrap_i64(cA)
	if at == 72 {
		goto bo
	}
	if at == 81 {
		goto bp
	}
	if at != 0 {
		goto bq
	}
	Fn10017(m, 42, 1103040)
	b = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	hG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = hH
	hI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = hJ
	ej = Fn10149(m, a+1008, a+992)
	b = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ej != -1 {
		goto aV
	}
	goto O
l:
	cl = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = cl
	goto m
a9:
	if h&-129 != 67 {
		goto br
	}
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = hQ
	hR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = hT
	Fn9060(m, a+4080, a+624, a+608)
	b = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	hU = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = hV
	goto n
Q:
	if base.F64_gt(f, float64(0)) != 0 {
		goto bs
	}
	aP = 0
bt:
	w = aP
	goto ba
bs:
	aP = -1
	goto bt
R:
	hK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = hN
	Fn9878(m, a+4080, a+592, a+576)
	b = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = hP
	goto n
bb:
	if F&4398046511104 != 0 {
		aR = a + 4080
		*(*int64)(unsafe.Add(b, uint32(aR)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aR))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+4080)) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto m
br:
	hW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = hX
	hY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = hZ
	Fn9878(m, a+4080, a+656, a+640)
	b = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = h1
	goto n
o:
	cq = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = cq
	goto p
bd:
	if h&-129 != 67 {
		goto bu
	}
	ij = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ij
	ik = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ik
	il = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = im
	Fn9060(m, a+4080, a+480, a+464)
	b = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = in
	io = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = io
	goto q
S:
	if base.F64_gt(f, float64(0)) != 0 {
		goto bv
	}
	aS = 0
bw:
	x = aS
	goto be
bv:
	aS = -1
	goto bw
T:
	ic = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ic
	id = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ie
	ig = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ig
	Fn9878(m, a+4080, a+448, a+432)
	b = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ih = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = ih
	ii = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = ii
	goto q
bf:
	if G&4398046511104 != 0 {
		aU = a + 4080
		*(*int64)(unsafe.Add(b, uint32(aU)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aU))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(G)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+4080)) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto p
bu:
	ip = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = iq
	ir = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ir
	is = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = is
	Fn9878(m, a+4080, a+512, a+496)
	b = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	it = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = it
	iu = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = iu
	goto q
r:
	cv = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = cv
	goto s
bh:
	if h&-129 != 67 {
		goto bx
	}
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = iJ
	iK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = iK
	iL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = iL
	iM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = iM
	Fn9060(m, a+4080, a+320, a+304)
	b = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	iN = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = iN
	iO = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = iO
	goto t
U:
	if base.F64_gt(f, float64(0)) != 0 {
		goto by
	}
	aV = 0
bz:
	y = aV
	goto bi
by:
	aV = -1
	goto bz
V:
	iF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = iF
	iG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = iG
	iH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = iH
	iI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = iI
	Fn9878(m, a+4240, a+288, a+272)
	b = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto t
bj:
	if H&4398046511104 != 0 {
		aX = a + 4080
		*(*int64)(unsafe.Add(b, uint32(aX)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aX))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(H)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+4080)) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto s
bx:
	iP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = iP
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = iQ
	iR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = iR
	iS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = iS
	Fn9878(m, a+4080, a+352, a+336)
	b = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	iT = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = iT
	iU = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = iU
	goto t
bl:
	cy = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = cy
	cz = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = cz
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = i0
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = i1
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cz
	Fn9558(m, a+4080, a+240, a+224)
	b = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = i2
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = i3
	goto bm
b:
	f = base.F64_add(f, float64(1))
	goto aS
bn:
	if cA == 0 {
		goto a8
	}
	jz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = jz
	jA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = jA
	jB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = jB
	jC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = jC
	jD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = jD
	jE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = jE
	Fn9292(m, a+4080, a+176, a+160, a+144)
	b = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto b
bq:
	jt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = jt
	ju = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ju
	jv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = jv
	jw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = jw
	jx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a))) = jx
	jy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = jy
	Fn9292(m, l0, a+32, a+16, a)
	b = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto b
bp:
	ji = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	if ji != 1 {
		goto bA
	}
	nE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	N = nE
bB:
	X = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	if base.F64_gt(X, float64(-1)) == 0 {
		goto W
	}
	if base.F64_lt(X, float64(4.294967296e+09)) == 0 {
		goto W
	}
	ae = base.I32_trunc_sat_f64_u(X)
bC:
	if base.F64_ne(X, base.F64_convert_i32_u(ae)) != 0 {
		goto X
	}
	nG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	a0 = g + base.I32_trunc_sat_f64_u(nG)
	a1 = *(*int32)(unsafe.Add(b, uint32(a0)))
	if a1 != -1 {
		a8 = a1
		goto bD
	}
	jn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = jn
	jo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = jo
	au = a + 112
	eP = 0
	eQ = m.G0
	T = eQ - 16
	m.G0 = T
	a2 = *(*int32)(unsafe.Add(b, _consts[1]))
	nH = *(*float64)(unsafe.Add(b, uint32(au)))
	a3 = a2 + base.I32_trunc_sat_f64_u(nH)
	eR = *(*int32)(unsafe.Add(b, uint32(a3)+4))
	eS = *(*int32)(unsafe.Add(b, uint32(a3)+8))
	eT = *(*int32)(unsafe.Add(b, uint32(eR-eS+a2)))
	if eT&2147483647 == 2147483646 {
		a7 = eP
		goto bE
	}
	jp = *(*int64)(unsafe.Add(b, uint32(au)+8))
	*(*int64)(unsafe.Add(b, uint32(T)+8)) = jp
	jq = *(*int64)(unsafe.Add(b, uint32(au)))
	*(*int64)(unsafe.Add(b, uint32(T))) = jq
	a4 = Fn9061(m, T)
	b = m.M
	a5 = 0
	if a5 < a4 {
		goto bF
	}
	a6 = a5
bG:
	a7 = a6
bE:
	m.G0 = T + 16
	a8 = a7
bD:
	if uint32(a8) <= uint32(ae) {
		goto X
	}
	eU = *(*int32)(unsafe.Add(b, uint32(a0)+4))
	if base.F64_lt(base.F64_abs(N), float64(9.223372036854776e+18)) == 0 {
		goto bH
	}
	ba = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
bI:
	*(*uint8)(unsafe.Add(b, uint32(g+eU+ae)+4)) = uint8(ba)
X:
	jr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = jr
	js = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(l0))) = js
	goto b
bo:
	nB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	W = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	if base.F64_gt(W, float64(-1)) == 0 {
		goto Y
	}
	if base.F64_lt(W, float64(4.294967296e+09)) == 0 {
		goto Y
	}
	ad = base.I32_trunc_sat_f64_u(W)
bJ:
	if 2147483646 < uint32(ad) {
		goto Z
	}
	if base.F64_ne(W, base.F64_convert_i32_u(ad)) != 0 {
		goto Z
	}
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = i8
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = i9
	Fn10112(m, base.I32_trunc_sat_f64_u(nB), ad, a+48)
	b = m.M
	ja = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	nC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	cB = ja
	dx = nC
bK:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cB
	*(*float64)(unsafe.Add(b, uint32(l0))) = dx
	goto b
Y:
	if base.F64_gt(W, float64(0)) != 0 {
		goto bL
	}
	aY = 0
bM:
	ad = aY
	goto bJ
bL:
	aY = -1
	goto bM
Z:
	jb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = jb
	jc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = jc
	jd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = jd
	je = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = je
	jf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = jf
	jg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = jg
	Fn9292(m, a+4080, a+96, a+80, a+64)
	b = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	jh = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	nD = *(*float64)(unsafe.Add(b, uint32(a)+4080))
	cB = jh
	dx = nD
	goto bK
bA:
	eN = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	if eN != 1 {
		goto bN
	}
	jj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = jj
	jk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = jk
bO:
	nF = *(*float64)(unsafe.Add(b, uint32(a)+4080))
	N = nF
	goto bB
bN:
	jl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = jl
	jm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = jm
	Fn9062(m, a+4080, a+128)
	b = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto bO
W:
	if base.F64_gt(X, float64(0)) != 0 {
		goto bP
	}
	aZ = 0
bQ:
	ae = aZ
	goto bC
bP:
	aZ = -1
	goto bQ
bF:
	a6 = a4
	goto bG
bH:
	if 9218868437227405311 < base.I64_reinterpret_f64(N)&9223372036854775807 {
		a9 = 0
		goto bR
	}
	dy = float64(4.294967296e+09)
	aE = base.F64_copysign(base.F64_sub(N, base.F64_mul(base.F64_trunc(base.F64_mul(N, float64(2.3283064365386963e-10))), dy)), N)
	if base.F64_lt(aE, float64(0)) != 0 {
		goto bS
	}
	dz = aE
bT:
	a9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dz))
bR:
	ba = a9
	goto bI
bS:
	dz = base.F64_add(aE, dy)
	goto bT
j:
	cG = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = cG
	goto k
aW:
	if h&-129 != 67 {
		goto bU
	}
	cC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = cC
	cD = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = cD
	jF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = jF
	jG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = jG
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = cD
	Fn9060(m, a+4080, a+944, a+928)
	b = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	jH = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = jH
	jI = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = jI
	goto P
aX:
	if I&4398046511104 != 0 {
		bc = a + 4080
		*(*int64)(unsafe.Add(b, uint32(bc)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(bc))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(I)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+4080)) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto k
bU:
	cE = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = cE
	cF = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = cF
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = jJ
	jK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = jK
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cF
	Fn9878(m, a+4080, a+976, a+960)
	b = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	jL = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = jL
	jM = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = jM
	goto P
aa:
	k = base.F64_add(k, float64(1))
	goto aq
aZ:
	if cM == 0 {
		goto aE
	}
	kx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = kx
	ky = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ky
	kz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = kz
	kA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = kA
	kB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = kB
	kC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = kC
	Fn9292(m, a+4080, a+848, a+832, a+816)
	b = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	kD = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = kD
	nO = *(*float64)(unsafe.Add(b, uint32(a)+4080))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = nO
	goto aa
u:
	kv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = kv
	kw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = kw
	goto aa
a2:
	kn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = kn
	ko = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ko
	kp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = kp
	kq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = kq
	kr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = kr
	ks = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = ks
	Fn9292(m, a+4080, a+704, a+688, a+672)
	b = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	kt = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = kt
	ku = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = ku
	goto u
a1:
	kc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	if kc != 1 {
		goto bV
	}
	nK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	O = nK
bW:
	Z = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	if base.F64_gt(Z, float64(-1)) == 0 {
		goto ab
	}
	if base.F64_lt(Z, float64(4.294967296e+09)) == 0 {
		goto ab
	}
	ag = base.I32_trunc_sat_f64_u(Z)
bX:
	if base.F64_ne(Z, base.F64_convert_i32_u(ag)) != 0 {
		goto ac
	}
	nM = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[104])))
	bf = g + base.I32_trunc_sat_f64_u(nM)
	bg = *(*int32)(unsafe.Add(b, uint32(bf)))
	if bg != -1 {
		bn = bg
		goto bY
	}
	kh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = kh
	ki = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ki
	ax = a + 784
	fa = 0
	fb = m.G0
	U = fb - 16
	m.G0 = U
	bh = *(*int32)(unsafe.Add(b, _consts[1]))
	nN = *(*float64)(unsafe.Add(b, uint32(ax)))
	bi = bh + base.I32_trunc_sat_f64_u(nN)
	fc = *(*int32)(unsafe.Add(b, uint32(bi)+4))
	fd = *(*int32)(unsafe.Add(b, uint32(bi)+8))
	fe = *(*int32)(unsafe.Add(b, uint32(fc-fd+bh)))
	if fe&2147483647 == 2147483646 {
		bm = fa
		goto bZ
	}
	kj = *(*int64)(unsafe.Add(b, uint32(ax)+8))
	*(*int64)(unsafe.Add(b, uint32(U)+8)) = kj
	kk = *(*int64)(unsafe.Add(b, uint32(ax)))
	*(*int64)(unsafe.Add(b, uint32(U))) = kk
	bj = Fn9061(m, U)
	b = m.M
	bk = 0
	if bk < bj {
		goto b0
	}
	bl = bk
b1:
	bm = bl
bZ:
	m.G0 = U + 16
	bn = bm
bY:
	if uint32(bn) <= uint32(ag) {
		goto ac
	}
	ff = *(*int32)(unsafe.Add(b, uint32(bf)+4))
	if base.F64_lt(base.F64_abs(O), float64(9.223372036854776e+18)) == 0 {
		goto b2
	}
	bp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(O))
b3:
	*(*uint8)(unsafe.Add(b, uint32(g+ff+ag)+4)) = uint8(bp)
ac:
	kl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = kl
	km = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = km
	goto u
a0:
	nJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[104])))
	Y = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	if base.F64_gt(Y, float64(-1)) == 0 {
		goto ad
	}
	if base.F64_lt(Y, float64(4.294967296e+09)) == 0 {
		goto ad
	}
	af = base.I32_trunc_sat_f64_u(Y)
b4:
	if 2147483646 < uint32(af) {
		goto ae
	}
	if base.F64_ne(Y, base.F64_convert_i32_u(af)) != 0 {
		goto ae
	}
	jY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = jY
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = jZ
	Fn10112(m, base.I32_trunc_sat_f64_u(nJ), af, a+720)
	b = m.M
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = j0
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = j1
b5:
	ka = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = ka
	kb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = kb
	goto u
ad:
	if base.F64_gt(Y, float64(0)) != 0 {
		goto b6
	}
	bd = 0
b7:
	af = bd
	goto b4
b6:
	bd = -1
	goto b7
ae:
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = j2
	j3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = j3
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = j4
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = j5
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = j6
	j7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = j7
	Fn9292(m, a+4080, a+768, a+752, a+736)
	b = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = j8
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = j9
	goto b5
bV:
	e8 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	if e8 != 1 {
		goto b8
	}
	kd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = kd
	ke = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = ke
b9:
	nL = *(*float64)(unsafe.Add(b, uint32(a)+4080))
	O = nL
	goto bW
b8:
	kf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = kf
	kg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = kg
	Fn9062(m, a+4080, a+800)
	b = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto b9
ab:
	if base.F64_gt(Z, float64(0)) != 0 {
		goto ca
	}
	be = 0
cb:
	ag = be
	goto bX
ca:
	be = -1
	goto cb
b0:
	bl = bj
	goto b1
b2:
	if 9218868437227405311 < base.I64_reinterpret_f64(O)&9223372036854775807 {
		bo = 0
		goto cc
	}
	dA = float64(4.294967296e+09)
	aF = base.F64_copysign(base.F64_sub(O, base.F64_mul(base.F64_trunc(base.F64_mul(O, float64(2.3283064365386963e-10))), dA)), O)
	if base.F64_lt(aF, float64(0)) != 0 {
		goto cd
	}
	dB = aF
ce:
	bo = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dB))
cc:
	bp = bo
	goto b3
cd:
	dB = base.F64_add(aF, dA)
	goto ce
cf:
	Fn10017(m, 42, 1103040)
	b = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	kG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = kG
	kH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = kH
	Fn9872(m, a+4080, a+2832)
	b = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	kI = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = kI
	kJ = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = kJ
	goto aw
I:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = e
	if j != 72 {
		goto cg
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto af
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto af
	}
	z = base.I32_trunc_sat_f64_u(e)
ch:
	if 2147483646 < uint32(z) {
		goto ag
	}
	if base.F64_ne(e, base.F64_convert_i32_u(z)) != 0 {
		goto ag
	}
	nR = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	br = base.I32_trunc_sat_f64_u(nR)
	ay = i + br
	fr = *(*int32)(unsafe.Add(b, uint32(ay)))
	if uint32(fr) <= uint32(z) {
		goto v
	}
	fs = *(*int32)(unsafe.Add(b, uint32(ay)+8))
	if uint32(fs) <= uint32(z) {
		goto v
	}
	ft = *(*int32)(unsafe.Add(b, uint32(ay)+4))
	J = *(*int64)(unsafe.Add(b, uint32(i+ft+z<<3)))
	if J == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(J) {
		goto ci
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = J
w:
	cR = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = cR
	k7 = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = k7
	if base.I32_wrap_i64(cR) != 0 {
		goto cj
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3632)) = base.F64_convert_i32_u(br)
	cS = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = cS
	k8 = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = k8
	Fn9424(m, a+4080, a+2144, z)
	b = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	k9 = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = k9
	la = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = la
cj:
	lb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = lb
	lc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = lc
x:
	cT = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = cT
	ld = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = ld
	le = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = le
	cU = 4697488298086498304
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = cT
	Fn9879(m, a+4160, a+2128, a+2112)
	b = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = e
	lf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = lf
	lg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = lg
	if j != 72 {
		goto ck
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto ah
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto ah
	}
	A = base.I32_trunc_sat_f64_u(e)
cl:
	if 2147483646 < uint32(A) {
		goto ai
	}
	if base.F64_ne(e, base.F64_convert_i32_u(A)) != 0 {
		goto ai
	}
	nS = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	bu = base.I32_trunc_sat_f64_u(nS)
	az = i + bu
	fz = *(*int32)(unsafe.Add(b, uint32(az)))
	if uint32(fz) <= uint32(A) {
		goto y
	}
	fA = *(*int32)(unsafe.Add(b, uint32(az)+8))
	if uint32(fA) <= uint32(A) {
		goto y
	}
	fB = *(*int32)(unsafe.Add(b, uint32(az)+4))
	K = *(*int64)(unsafe.Add(b, uint32(i+fB+A<<3)))
	if K == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(K) {
		goto cm
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = K
z:
	cW = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = cW
	lz = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = lz
	if base.I32_wrap_i64(cW) != 0 {
		goto cn
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3600)) = base.F64_convert_i32_u(bu)
	cX = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = cX
	lA = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = lA
	Fn9424(m, a+4080, a+2000, A)
	b = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	lB = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = lB
	lC = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = lC
cn:
	lD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = lD
	lE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = lE
A:
	cY = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = cY
	cZ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = cZ
	lF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = lF
	lG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = lG
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = cZ
	lH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = lH
	lI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = lI
	Fn9874(m, a+4080, a+1984, a+1968, a+1952)
	b = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	lJ = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = lJ
	lK = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = lK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = e
	if j != 72 {
		goto co
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto aj
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto aj
	}
	B = base.I32_trunc_sat_f64_u(e)
cp:
	if 2147483646 < uint32(B) {
		goto ak
	}
	if base.F64_ne(e, base.F64_convert_i32_u(B)) != 0 {
		goto ak
	}
	nT = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	bx = base.I32_trunc_sat_f64_u(nT)
	aA = i + bx
	fH = *(*int32)(unsafe.Add(b, uint32(aA)))
	if uint32(fH) <= uint32(B) {
		goto B
	}
	fI = *(*int32)(unsafe.Add(b, uint32(aA)+8))
	if uint32(fI) <= uint32(B) {
		goto B
	}
	fJ = *(*int32)(unsafe.Add(b, uint32(aA)+4))
	L = *(*int64)(unsafe.Add(b, uint32(i+fJ+B<<3)))
	if L == 0 {
		goto B
	}
	if 18444492273895866367 < uint64(L) {
		goto cq
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = L
C:
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = c1
	l4 = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = l4
	if base.I32_wrap_i64(c1) != 0 {
		goto cr
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3568)) = base.F64_convert_i32_u(bx)
	c2 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = c2
	l5 = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = l5
	Fn9424(m, a+4256, a+1840, B)
	b = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
cr:
	l6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = l6
	l7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = l7
D:
	l8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	if l8 != 1 {
		goto cs
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = 1
	nU = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = base.F64_add(nU, float64(1))
ct:
	md = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = md
	me = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = me
	mf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = mf
	mg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = mg
	Fn9877(m, a+4080, a+1792, a+1776)
	b = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = c6
	c7 = 4697488263726759936
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = c7
	am = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = am
	c8 = 4697488504244928512
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = c7
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = c5
	Fn9732(m, a+4224, a+1760, a+1744, a+1728)
	b = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	c9 = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))))
	fR = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	if fR != 1 {
		goto cu
	}
	aB = base.I32_wrap_i64(c9)
	if aB == 72 {
		goto cv
	}
	if aB == 81 {
		goto cw
	}
	if aB != 0 {
		goto cx
	}
	Fn10017(m, 42, 1103040)
	b = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	kL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = kL
	kM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = kM
	kN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = kN
	kO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = kO
	fp = Fn10149(m, a+2816, a+2800)
	b = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	if fp != -1 {
		goto ay
	}
	goto I
v:
	cQ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = cQ
	goto w
cg:
	if j&-129 != 67 {
		goto cy
	}
	kV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = kV
	kW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = kW
	kX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = kX
	kY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = kY
	Fn9060(m, a+4080, a+2208, a+2192)
	b = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	kZ = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = kZ
	k0 = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = k0
	goto x
af:
	if base.F64_gt(e, float64(0)) != 0 {
		goto cz
	}
	bq = 0
cA:
	z = bq
	goto ch
cz:
	bq = -1
	goto cA
ag:
	kP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = kP
	kQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = kQ
	kR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = kR
	kS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = kS
	Fn9878(m, a+4080, a+2176, a+2160)
	b = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	kT = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = kT
	kU = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = kU
	goto x
ci:
	if J&4398046511104 != 0 {
		bs = a + 4080
		*(*int64)(unsafe.Add(b, uint32(bs)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(bs))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = int64(uint64(J)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+4080)) = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	goto w
cy:
	k1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = k1
	k2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = k2
	k3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = k3
	k4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = k4
	Fn9878(m, a+4080, a+2240, a+2224)
	b = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	k5 = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = k5
	k6 = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = k6
	goto x
y:
	cV = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = cV
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = cV
	goto z
ck:
	if j&-129 != 67 {
		goto cB
	}
	ln = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = ln
	lo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = lo
	lp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = lp
	lq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = lq
	Fn9060(m, a+4080, a+2064, a+2048)
	b = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	lr = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = lr
	ls = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = ls
	goto A
ah:
	if base.F64_gt(e, float64(0)) != 0 {
		goto cC
	}
	bt = 0
cD:
	A = bt
	goto cl
cC:
	bt = -1
	goto cD
ai:
	lh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = lh
	li = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = li
	lj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = lj
	lk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = lk
	Fn9878(m, a+4080, a+2032, a+2016)
	b = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	ll = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = ll
	lm = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = lm
	goto A
cm:
	if K&4398046511104 != 0 {
		bv = a + 4080
		*(*int64)(unsafe.Add(b, uint32(bv)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(bv))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(K)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = int64(uint64(K)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+4080)) = base.F64_convert_i32_u(base.I32_wrap_i64(K))
	goto z
cB:
	lt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = lt
	lu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = lu
	lv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = lv
	lw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = lw
	Fn9878(m, a+4080, a+2096, a+2080)
	b = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	lx = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = lx
	ly = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = ly
	goto A
B:
	c0 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = c0
	goto C
co:
	if j&-129 != 67 {
		goto cE
	}
	lR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = lR
	lS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = lS
	lT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = lT
	lU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = lU
	Fn9060(m, a+4080, a+1904, a+1888)
	b = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	lV = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = lV
	lW = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = lW
	goto D
aj:
	if base.F64_gt(e, float64(0)) != 0 {
		goto cF
	}
	bw = 0
cG:
	B = bw
	goto cp
cF:
	bw = -1
	goto cG
ak:
	lL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = lL
	lM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = lM
	lN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = lN
	lO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = lO
	Fn9878(m, a+4080, a+1872, a+1856)
	b = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	lP = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = lP
	lQ = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = lQ
	goto D
cq:
	if L&4398046511104 != 0 {
		by = a + 4080
		*(*int64)(unsafe.Add(b, uint32(by)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(by))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
		goto C
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = int64(uint64(L)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+4080)) = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	goto C
cE:
	lX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = lX
	lY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = lY
	lZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = lZ
	l1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = l1
	Fn9878(m, a+4080, a+1936, a+1920)
	b = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	l2 = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = l2
	l3 = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = l3
	goto D
cs:
	c3 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = c3
	c4 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = c4
	l9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = l9
	ma = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = ma
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = c4
	Fn9558(m, a+4080, a+1824, a+1808)
	b = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	mb = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = mb
	mc = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = mc
	goto ct
E:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = aD
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = aH
	e = base.F64_add(e, float64(1))
	goto au
al:
	mO = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	n2 = *(*float64)(unsafe.Add(b, uint32(a)+4080))
	aD = mO
	aH = n2
	goto E
cu:
	if c9 == 0 {
		goto cf
	}
	mI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = mI
	mJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = mJ
	mK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = mK
	mL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = mL
	mM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = mM
	mN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = mN
	Fn9292(m, a+4080, a+1712, a+1696, a+1680)
	b = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto al
cx:
	mC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = mC
	mD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = mD
	mE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = mE
	mF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = mF
	mG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = mG
	mH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = mH
	Fn9292(m, a+4080, a+1568, a+1552, a+1536)
	b = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	goto al
cw:
	da = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	if da != 1 {
		goto cH
	}
	nX = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	P = nX
cI:
	ab = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	if base.F64_gt(ab, float64(-1)) == 0 {
		goto am
	}
	if base.F64_lt(ab, float64(4.294967296e+09)) == 0 {
		goto am
	}
	ai = base.I32_trunc_sat_f64_u(ab)
cJ:
	if base.F64_ne(ab, base.F64_convert_i32_u(ai)) != 0 {
		goto an
	}
	nZ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	bB = i + base.I32_trunc_sat_f64_u(nZ)
	bC = *(*int32)(unsafe.Add(b, uint32(bB)))
	if bC != -1 {
		bJ = bC
		goto cK
	}
	my = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = my
	mz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = mz
	aC = a + 1648
	fW = 0
	fX = m.G0
	V = fX - 16
	m.G0 = V
	bD = *(*int32)(unsafe.Add(b, _consts[1]))
	n0 = *(*float64)(unsafe.Add(b, uint32(aC)))
	bE = bD + base.I32_trunc_sat_f64_u(n0)
	fY = *(*int32)(unsafe.Add(b, uint32(bE)+4))
	fZ = *(*int32)(unsafe.Add(b, uint32(bE)+8))
	f0 = *(*int32)(unsafe.Add(b, uint32(fY-fZ+bD)))
	if f0&2147483647 == 2147483646 {
		bI = fW
		goto cL
	}
	mA = *(*int64)(unsafe.Add(b, uint32(aC)+8))
	*(*int64)(unsafe.Add(b, uint32(V)+8)) = mA
	mB = *(*int64)(unsafe.Add(b, uint32(aC)))
	*(*int64)(unsafe.Add(b, uint32(V))) = mB
	bF = Fn9061(m, V)
	b = m.M
	bG = 0
	if bG < bF {
		goto cM
	}
	bH = bG
cN:
	bI = bH
cL:
	m.G0 = V + 16
	bJ = bI
cK:
	if uint32(bJ) <= uint32(ai) {
		goto an
	}
	f1 = *(*int32)(unsafe.Add(b, uint32(bB)+4))
	if base.F64_lt(base.F64_abs(P), float64(9.223372036854776e+18)) == 0 {
		goto cO
	}
	bL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(P))
cP:
	*(*uint8)(unsafe.Add(b, uint32(i+f1+ai)+4)) = uint8(bL)
an:
	n1 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	aD = da
	aH = n1
	goto E
cv:
	nV = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	aa = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	if base.F64_gt(aa, float64(-1)) == 0 {
		goto ao
	}
	if base.F64_lt(aa, float64(4.294967296e+09)) == 0 {
		goto ao
	}
	ah = base.I32_trunc_sat_f64_u(aa)
cQ:
	if 2147483646 < uint32(ah) {
		goto ap
	}
	if base.F64_ne(aa, base.F64_convert_i32_u(ah)) != 0 {
		goto ap
	}
	mh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = mh
	mi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = mi
	Fn10112(m, base.I32_trunc_sat_f64_u(nV), ah, a+1584)
	b = m.M
	mj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = mj
	mk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(l0))) = mk
cR:
	mt = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	nW = *(*float64)(unsafe.Add(b, uint32(l0)))
	aD = mt
	aH = nW
	goto E
ao:
	if base.F64_gt(aa, float64(0)) != 0 {
		goto cS
	}
	bz = 0
cT:
	ah = bz
	goto cQ
cS:
	bz = -1
	goto cT
ap:
	ml = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = ml
	mm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = mm
	mn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = mn
	mo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = mo
	mp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = mp
	mq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = mq
	Fn9292(m, a+4080, a+1632, a+1616, a+1600)
	b = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	mr = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = mr
	ms = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ms
	goto cR
cH:
	fU = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	if fU != 1 {
		goto cU
	}
	mu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = mu
	mv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = mv
cV:
	nY = *(*float64)(unsafe.Add(b, uint32(a)+4080))
	P = nY
	goto cI
cU:
	mw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = mw
	mx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = mx
	Fn9062(m, a+4080, a+1664)
	b = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	goto cV
am:
	if base.F64_gt(ab, float64(0)) != 0 {
		goto cW
	}
	bA = 0
cX:
	ai = bA
	goto cJ
cW:
	bA = -1
	goto cX
cM:
	bH = bF
	goto cN
cO:
	if 9218868437227405311 < base.I64_reinterpret_f64(P)&9223372036854775807 {
		bK = 0
		goto cY
	}
	dC = float64(4.294967296e+09)
	aG = base.F64_copysign(base.F64_sub(P, base.F64_mul(base.F64_trunc(base.F64_mul(P, float64(2.3283064365386963e-10))), dC)), P)
	if base.F64_lt(aG, float64(0)) != 0 {
		goto cZ
	}
	dD = aG
c0:
	bK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dD))
cY:
	bL = bK
	goto cP
cZ:
	dD = base.F64_add(aG, dC)
	goto c0
az:
	Fn10017(m, 42, 1103040)
	b = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*uint16)(unsafe.Add(b, uint32(Q)+6)) = uint16(bN)
	goto aB
aC:
	*(*uint16)(unsafe.Add(b, uint32(d)+6)) = uint16(bP)
	goto aD
}
