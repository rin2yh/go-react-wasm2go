package p40

import (
	base "github.com/rin2yh/goreact/internal/engine/base"
	_ "github.com/rin2yh/goreact/internal/engine/p39"
	"unsafe"
)

func Fn71(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var S, b, T, U, V, W, X, Y, Z, aa, ab, ac, k, ad, ae, af int32
	var f, d, ag, ah, ai, l, aj, ak, al, am, n, an, ao, ap, o, aq int32
	var ar, as, at, au, p, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var e, aE, aF, g, aG, aH, aI, aJ, aK, aL, h, aM, aN, aO, aP, aQ int64
	var aR, aS, q, aT, aU, r, s, t, u, aV, aW, v, aX, w, aY, aZ int64
	var x, y, a0, a1, z, A, a2, a3, B, C, a4, a5, D, E, a6, a7 int64
	var F, c, a8, a9, ba, bb, bc, bd, G, be, bf, H, bg, bh, I, J int64
	var bi, bj, bk, bl, bm, bn, i, j, bo, bp, bq, br, bs, bt, K int64
	var L, N, bu, O, P, Q, R, bv float64
	S = m.G0
	b = S - 2816
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(T-(b+768)) < 131073 {
		goto g
	}
	Fn946(m, b+768)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	aE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aF
	Fn2673(m, b+736, b+496, 93184, 1343600)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g
	aG = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aG
	if 1 < uint64(g+-1) {
		goto l
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+736))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) == 1 {
		goto h
	}
d:
	h = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = h
	aM = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aM
	if 1 < uint64(h+-1) {
		goto m
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+736))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto i
	}
e:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	k = aa
c:
	q = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(q+-1) {
		goto n
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+752))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		goto j
	}
k:
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD == 0 {
		goto o
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
p:
	m.G0 = b + 2816
	return
a:
	return
h:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aK
	Fn2673(m, b+720, b+464, 71464, 1343672)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 2
	aL = *(*int64)(unsafe.Add(a, uint32(b)+728))
	bu = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.B2i32(aL == 1) & base.F64_eq(bu, float64(10)))
	goto d
l:
	if g == 0 {
		goto d
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aI
	W = Fn2548(m, b+480)
	a = m.M
	if W == 0 {
		goto d
	}
	goto h
i:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aQ
	Fn2673(m, b+704, b+432, 96888, 1343744)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aS
	goto e
m:
	if h == 0 {
		goto e
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aO
	Y = Fn2548(m, b+448)
	a = m.M
	if Y == 0 {
		goto e
	}
	goto i
j:
	r = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	Fn2673(m, b+656, b+400, 96888, 1343816)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = t
	aV = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aW
	Fn2673(m, b+656, b+384, 94168, 1343888)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = v
	aX = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aX
	f = base.I32_wrap_i64(v)
	if f|128 != 195 {
		goto b
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+736))
	d = ac + base.I32_trunc_sat_f64_u(bv)
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	switch ag + -4 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
b:
	bk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
	Fn2673(m, b+656, b+48, 91648, 1344032)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	bo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b))) = br
	Fn1728(m, b+656, b+32, b+16, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
n:
	if q == 0 {
		goto k
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aU
	ad = Fn2548(m, b+416)
	a = m.M
	if ad == 0 {
		goto k
	}
	goto j
t:
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = G
	be = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bf
	H = 4681409349279547392
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	ax = Fn2655(m, b+304, b+288)
	a = m.M
	if ax == 0 {
		goto b
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bh
	Fn2673(m, b+656, b+272, 88040, 1343960)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = I
	Fn1745(m, b+512, b+256)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bj
	aA = Fn2654(m, b+240, 88080, 10)
	a = m.M
	if aA != 0 {
		goto c
	}
	goto b
f:
	if k&1 == 0 {
		as = 0
		at = Fn2542(m, as, 6)
		a = m.M
		au = *(*int32)(unsafe.Add(a, _consts[2]))
		p = at + au
		*(*int32)(unsafe.Add(a, uint32(p)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(p))) = ab + 769
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	ba = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	Fn71(m, b+656, b+128, l2, b+112, b+96, b+80)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	Fn55(m, b+656, l2, b+64)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	k = 1
	goto c
u:
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = E
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a7
	F = 4682170761081782272
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	ar = Fn2655(m, b+224, b+208)
	a = m.M
	if ar == 0 {
		goto b
	}
	goto f
r:
	if f != 195 {
		goto v
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	o = ao
w:
	if o != 83 {
		goto b
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = C
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a5
	D = 4681408249767919616
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = C
	aq = Fn2655(m, b+368, b+352)
	a = m.M
	if aq != 0 {
		goto c
	}
	goto b
s:
	if f != 195 {
		goto x
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	n = al
y:
	if n != 83 {
		goto b
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = A
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a3
	B = 4681407150256291840
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = A
	an = Fn2655(m, b+336, b+320)
	a = m.M
	if an != 0 {
		goto c
	}
	goto b
q:
	if f != 195 {
		goto z
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	l = ah
A:
	switch l&65535 + -66 {
	case 0:
		goto u
	default:
		goto b
	case 6:
		goto B
	case 10:
		goto t
	}
z:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	l = ai
	goto A
B:
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = w
	aY = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aZ
	x = 4681393956116758528
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	aj = Fn2655(m, b+192, b+176)
	a = m.M
	if aj != 0 {
		goto f
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = y
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a1
	z = 4682170211325968384
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	ak = Fn2655(m, b+160, b+144)
	a = m.M
	if ak != 0 {
		goto f
	}
	goto b
x:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	n = am
	goto y
v:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	o = ap
	goto w
o:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto p
}
func Fn103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32) {
	a := m.M
	var a8, b, a9, ba, bb, z, c, bc, bd, be, H, I, J, o, bf, K int32
	var bg, p, L, bh, q, bi, bj, N, bk, O, P, bl, bm, bn, bo, Q int32
	var bp, R, S, bq, br, bs, bt, T, bu, U, V, bv, bw, bx, W, by int32
	var X, Y, bz, bA, bB, Z, bC, aa, ab, bD, bE, bF, ac, bG, ad, ae int32
	var bH, bI, bJ, af, bK, ag, ah, bL, bM, bN, bO, bP, ai, aj, ak, A int32
	var r, bQ, bR, bS, k, s, al, bT, am, bU, B, an, ao, bV, bW, ap int32
	var bX, bY, bZ, aq, ar, as, C, t, b0, b1, b2, l, u, at, b3, au int32
	var b4, D, av, aw, b5, b6, ax, b7, b8, b9 int32
	var n, E, ay, az, ca, cb, aA, cc, cd, v, ce, cf, aB, cg, ch, ci int64
	var cj, aC, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, aD, cw int64
	var cx, aE, cy, cz, aF, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int64
	var cL, cM, cN, cO, cP, cQ, cR, aG, aH, aI, aJ, aK, aL, aM, aN, w int64
	var aO, h, aP, aQ, aR, cS, d, cT, cU, cV, cW, aS, aT, aU, aV, aW int64
	var aX, aY, x, aZ, i, a0, a1, a2, cX, e, cY, cZ, c0, c1 int64
	var c2, a3, c3, j, a4, F, a5, y, a6, G, a7, c4, c5, c6, c7, f float64
	var g float64
	a8 = m.G0
	b = a8 - 2960
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a9-(b+896)) < 131073 {
		goto k
	}
	Fn946(m, b+896)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
k:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = n
	E = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if E == n {
		goto u
	}
	ay = 7
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ay
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = az
	ca = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ca
	Fn1576(m, b+2944, b+544, 90400, b+528, 1332440, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	c = z + l1
l:
	Fn104(m, b+2944, l1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))))
	if bd != 1 {
		goto l
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	if base.F64_ne(c2, float64(0)) != 0 {
		goto l
	}
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2544)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aA
	a3 = *(*float64)(unsafe.Add(a, uint32(c)+2536))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = a3
	if aA == 1 {
		j = a3
		goto v
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cd
	Fn1125(m, b+2944, b+512)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	j = c3
v:
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
x:
	if I&6 != 0 {
		goto y
	}
	y = *(*float64)(unsafe.Add(a, uint32(l5)))
	J = base.I32_trunc_sat_f64_u(y)
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	o = base.I32_wrap_i64(v)
	if o != 7 {
		goto z
	}
	if J == 0 {
		goto A
	}
z:
	ce = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cf
	Fn2673(m, b+880, b+336, 69896, 1332512)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = v
	aB = *(*int64)(unsafe.Add(a, uint32(b)+888))
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if v != 1 {
		goto B
	}
	if aB != 1 {
		goto b
	}
	if base.F64_eq(y, a6) != 0 {
		goto c
	}
b:
	G = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = base.I64_extend_i32_u(p)
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = G
	a7 = *(*float64)(unsafe.Add(a, uint32(l4)))
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aC != 1 {
		goto C
	}
	q = base.B2i32(p == 1) & base.F64_eq(a7, G)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_s(q)
	if q == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(l1)
	bi = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2400)) = uint8(bi)
	*(*int64)(unsafe.Add(a, uint32(c)+2392)) = 0
	bj = 0
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	if N == bj {
		goto o
	}
	if uint32(l1) < uint32(N) {
		goto D
	}
	bk = *(*int32)(unsafe.Add(a, _consts[6]))
	O = int32(uint32(l1) >> 5)
	P = bk + O&134217472 + O&224
	co = *(*int64)(unsafe.Add(a, uint32(P)))
	cp = *(*int64)(unsafe.Add(a, uint32(P)+16))
	if co&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(cp^-1) == 0 {
		goto o
	}
D:
	bl = *(*int32)(unsafe.Add(a, _consts[7]))
	bm = 1
	*(*uint8)(unsafe.Add(a, uint32(bl+int32(uint32(l1)>>9)))) = uint8(bm)
o:
	bn = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = uint8(bn)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = 0
	bo = 0
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	if Q == bo {
		goto p
	}
	if uint32(l1) < uint32(Q) {
		goto E
	}
	bp = *(*int32)(unsafe.Add(a, _consts[6]))
	R = int32(uint32(l1) >> 5)
	S = bp + R&134217472 + R&224
	cq = *(*int64)(unsafe.Add(a, uint32(S)))
	cr = *(*int64)(unsafe.Add(a, uint32(S)+16))
	if cq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(cr^-1) == 0 {
		goto p
	}
E:
	bq = *(*int32)(unsafe.Add(a, _consts[7]))
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(bq+int32(uint32(l1)>>9)))) = uint8(br)
p:
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2592)) = uint8(bs)
	*(*int64)(unsafe.Add(a, uint32(c)+2584)) = 0
n:
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))) = y
	if uint32(o) < 3 {
		goto d
	}
	bt = 0
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	if T == bt {
		goto d
	}
	if uint32(l1) < uint32(T) {
		goto F
	}
	bu = *(*int32)(unsafe.Add(a, _consts[6]))
	U = int32(uint32(l1) >> 5)
	V = bu + U&134217472 + U&224
	cs = *(*int64)(unsafe.Add(a, uint32(V)))
	ct = *(*int64)(unsafe.Add(a, uint32(V)+16))
	if cs&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ct^-1) == 0 {
		goto d
	}
F:
	bv = *(*int32)(unsafe.Add(a, _consts[7]))
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(bv+int32(uint32(l1)>>9)))) = uint8(bw)
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+1632)) = uint8(E)
	c4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+1624)) = c4
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto e
	}
	bx = 0
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	if W == bx {
		goto e
	}
	if uint32(l1) < uint32(W) {
		goto G
	}
	by = *(*int32)(unsafe.Add(a, _consts[6]))
	X = int32(uint32(l1) >> 5)
	Y = by + X&134217472 + X&224
	cu = *(*int64)(unsafe.Add(a, uint32(Y)))
	cv = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	if cu&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(cv^-1) == 0 {
		goto e
	}
G:
	bz = *(*int32)(unsafe.Add(a, _consts[7]))
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(bz+int32(uint32(l1)>>9)))) = uint8(bA)
e:
	c5 = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = c5
	aD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = uint8(aD)
	if uint32(base.I32_wrap_i64(aD)) < 3 {
		goto f
	}
	bB = 0
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	if Z == bB {
		goto f
	}
	if uint32(l1) < uint32(Z) {
		goto H
	}
	bC = *(*int32)(unsafe.Add(a, _consts[6]))
	aa = int32(uint32(l1) >> 5)
	ab = bC + aa&134217472 + aa&224
	cw = *(*int64)(unsafe.Add(a, uint32(ab)))
	cx = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	if cw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(cx^-1) == 0 {
		goto f
	}
H:
	bD = *(*int32)(unsafe.Add(a, _consts[7]))
	bE = 1
	*(*uint8)(unsafe.Add(a, uint32(bD+int32(uint32(l1)>>9)))) = uint8(bE)
f:
	c6 = *(*float64)(unsafe.Add(a, uint32(l8)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = c6
	aE = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = uint8(aE)
	if uint32(base.I32_wrap_i64(aE)) < 3 {
		goto g
	}
	bF = 0
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	if ac == bF {
		goto g
	}
	if uint32(l1) < uint32(ac) {
		goto I
	}
	bG = *(*int32)(unsafe.Add(a, _consts[6]))
	ad = int32(uint32(l1) >> 5)
	ae = bG + ad&134217472 + ad&224
	cy = *(*int64)(unsafe.Add(a, uint32(ae)))
	cz = *(*int64)(unsafe.Add(a, uint32(ae)+16))
	if cy&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(cz^-1) == 0 {
		goto g
	}
I:
	bH = *(*int32)(unsafe.Add(a, _consts[7]))
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(bH+int32(uint32(l1)>>9)))) = uint8(bI)
g:
	c7 = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = c7
	aF = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = uint8(aF)
	if uint32(base.I32_wrap_i64(aF)) < 3 {
		goto h
	}
	bJ = 0
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	if af == bJ {
		goto h
	}
	if uint32(l1) < uint32(af) {
		goto J
	}
	bK = *(*int32)(unsafe.Add(a, _consts[6]))
	ag = int32(uint32(l1) >> 5)
	ah = bK + ag&134217472 + ag&224
	cA = *(*int64)(unsafe.Add(a, uint32(ah)))
	cB = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	if cA&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(cB^-1) == 0 {
		goto h
	}
J:
	bL = *(*int32)(unsafe.Add(a, _consts[7]))
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(bL+int32(uint32(l1)>>9)))) = uint8(bM)
h:
	cC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l11)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l12)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l15)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l15)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cP
	Fn164(m, b+2944, l1, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
A:
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bO == 0 {
		goto K
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cR
L:
	m.G0 = b + 2960
	return
a:
	return
c:
	aq = 72
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[19]))))
	C = ar * 12
	t = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[20])))
	b0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[21])))
	if uint32(b0) <= uint32(t) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[20]))) = t + as
	b1 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(t)>>4)))) = uint8(aq)
	l = t
N:
	u = z + l
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l + 16
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	aS = 4640431650423963648
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aS
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aS
	at = b + 288
	g = *(*float64)(unsafe.Add(a, uint32(at)))
	aU = *(*int64)(unsafe.Add(a, uint32(at)+8))
	aV = aU + -1
	if 3 < uint64(aV) {
		goto i
	}
	switch base.I32_wrap_i64(aV) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto O
	}
	aW = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aW) {
		goto P
	}
	aX = aW
Q:
	x = aX
q:
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[2]))
	ax = b6 + l
	*(*int32)(unsafe.Add(a, uint32(ax))) = 1
	if x == 0 {
		goto R
	}
	aZ = x
S:
	*(*int64)(unsafe.Add(a, uint32(ax+b5)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = i
	a0 = 4640431650423963648
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(l)
	a2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a2
	cX = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cX
	Fn840(m, b+864, b+272, b+256, b+240, b+224)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	cY = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cZ
	Fn1108(m, b+608, b+208, b+192, b+176, b+160)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c1
	Fn2560(m, b+144)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ai = 72
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[19]))))
	A = aj * 12
	r = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[20])))
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[21])))
	if uint32(bQ) <= uint32(r) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[20]))) = r + ak
	bR = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(bR+int32(uint32(r)>>4)))) = uint8(ai)
	k = r
U:
	s = z + k
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = k + 16
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	aH = 4644460261028134912
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aH
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aH
	al = b + 496
	f = *(*float64)(unsafe.Add(a, uint32(al)))
	aJ = *(*int64)(unsafe.Add(a, uint32(al)+8))
	aK = aJ + -1
	if 3 < uint64(aK) {
		goto j
	}
	switch base.I32_wrap_i64(aK) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto V
	}
	aL = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aL) {
		goto W
	}
	aM = aL
X:
	w = aM
r:
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[2]))
	ap = bW + k
	*(*int32)(unsafe.Add(a, uint32(ap))) = 1
	if w == 0 {
		goto Y
	}
	aO = w
Z:
	*(*int64)(unsafe.Add(a, uint32(ap+bV)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = h
	aP = 4644460261028134912
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = h
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aQ
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(k)
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cS
	Fn840(m, b+864, b+480, b+464, b+448, b+432)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	cT = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cU
	Fn1108(m, b+752, b+416, b+400, b+384, b+368)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cW
	Fn2560(m, b+352)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn2562(m, 42, 67664)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		H = 0
		goto aa
	}
	a4 = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), a4)), j)
	if base.F64_lt(F, float64(0)) != 0 {
		goto ab
	}
	a5 = F
ac:
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a5))
aa:
	I = H
	goto x
ab:
	a5 = base.F64_add(F, a4)
	goto ac
B:
	K = base.I32_wrap_i64(aB)
	if o&-129 != 67 {
		goto ad
	}
	if K&-129 == 67 {
		goto ae
	}
ad:
	if o != K {
		goto b
	}
	if J != base.I32_trunc_sat_f64_u(a6) {
		goto b
	}
	goto c
ae:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cj
	bg = Fn2655(m, b+320, b+304)
	a = m.M
	if bg != 0 {
		goto c
	}
	goto b
C:
	L = base.I32_wrap_i64(aC)
	if L&-129 != 67 {
		goto af
	}
	if p&127 == 67 {
		ck = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = ck
		cl = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = cl
		cm = *(*int64)(unsafe.Add(a, uint32(b)+2944))
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = cm
		cn = *(*int64)(unsafe.Add(a, uint32(b)+2952))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = cn
		bh = Fn2655(m, b+128, b+112)
		a = m.M
		q = bh
		goto m
	}
af:
	if L != p {
		*(*int64)(unsafe.Add(a, uint32(b)+888)) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+880)) = 0
		goto n
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(a7) == base.I32_trunc_sat_f64_u(G))
	goto m
K:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto L
T:
	bS = Fn2564(m, ak, ai)
	a = m.M
	k = bS
	goto U
j:
	w = aJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto r
V:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto j
	}
ag:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto s
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto s
	}
	ao = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ah:
	w = base.I64_extend_i32_u(ao) | -2212217395085312
	goto r
W:
	aM = 9221120237041090560
	goto X
s:
	bT = 0
	am = Fn2542(m, bT, 4)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, _consts[2]))
	B = am + bU
	aN = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(B))) = base.F64_lt(f, float64(0))
	if uint64(aN) < 4294967296 {
		goto ai
	}
	an = 2
aj:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = an
	ao = am
	goto ah
ai:
	an = 1
	goto aj
Y:
	aO = -2243003720663040
	goto Z
M:
	b2 = Fn2564(m, as, aq)
	a = m.M
	l = b2
	goto N
i:
	x = aU<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto q
O:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto i
	}
ak:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto t
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto t
	}
	aw = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
al:
	x = base.I64_extend_i32_u(aw) | -2212217395085312
	goto q
P:
	aX = 9221120237041090560
	goto Q
t:
	b3 = 0
	au = Fn2542(m, b3, 4)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, _consts[2]))
	D = au + b4
	aY = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(D))) = base.F64_lt(g, float64(0))
	if uint64(aY) < 4294967296 {
		goto am
	}
	av = 2
an:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = av
	aw = au
	goto al
am:
	av = 1
	goto an
R:
	aZ = -2243003720663040
	goto S
}
func Fn104(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, v, w, c, x, y, z, A, j, B, k, l, C, D int32
	var E, F, G, H int32
	var d, i, I, J, K, L, N, O, P, e, n, Q, f, o, R, g int64
	var p, S, h, q, T int64
	var U, r, s, V, W, X, Y float64
	t = m.G0
	b = t - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+304)) < 131073 {
		goto c
	}
	Fn946(m, b+304)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	c = w + l1
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))))
	if i == 7 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 4607182418800017408
	U = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	s = U
e:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	I = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	Fn2673(m, b+256, b+160, 90672, 1143512)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	Fn1739(m, b+240, b+144, b+128)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = 0
	A = 0
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	if j == A {
		goto b
	}
	if uint32(l1) < uint32(j) {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	k = int32(uint32(l1) >> 5)
	l = B + k&134217472 + k&224
	O = *(*int64)(unsafe.Add(a, uint32(l)))
	P = *(*int64)(unsafe.Add(a, uint32(l)+16))
	if O&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(P^-1) == 0 {
		goto b
	}
f:
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(l1)>>9)))) = uint8(D)
b:
	V = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = V
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	Fn1739(m, b+240, b+112, b+96)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	W = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = W
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	R = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	Fn1739(m, b+240, b+80, b+64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = X
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	Fn1739(m, b+240, b+48, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = Y
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	T = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	Fn1739(m, l0, b+16, b)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		m.G0 = b + 2352
		return
	}
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 2
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	if base.I32_trunc_sat_f64_u(r) == 0 {
		goto b
	}
	s = r
	goto e
}
func Fn147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aR, b, aS, aT, aU, G, H, I, J, aV, K, L, N, aW, O, P int32
	var Q, aX, aY, aZ, R, S, a0, T, U, V, W, q, X, Y, r, Z int32
	var a1, a2, aa, ab, ac, ad, d, a3, a4, a5, ae, a6, a7, a8, a9, ba int32
	var af, ag, ah, bb, ai, aj, ak, al, am, an int32
	var h, s, bc, bd, be, ao, bf, bg, bh, bi, ap, aq, bj, bk, bl, t int64
	var bm, bn, ar, as, bo, bp, bq, br, p, at, bs, bt, bu, bv, bw, bx int64
	var by, bz, e, bA, u, au, bB, bC, v, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int64
	var b0, b1, b2 int64
	var i, av, w, aw, j, ax, x, ay, k, az, y, aA, aB, b3, f, aC float64
	var z, aD, l, aE, A, aF, aG, b4, g, b5, b6, c, aH, B, aI, b7 float64
	var aJ, b8, C, n, aK, D, aL, o, aM, E, aN, aO, F, aP, aQ float64
	aR = m.G0
	b = aR - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aS-(b+448)) < 131073 {
		goto d
	}
	Fn946(m, b+448)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if s == 1 {
		G = l3
		goto i
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bd
	Fn1125(m, b+368, b+304)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	G = b + 368
i:
	i = *(*float64)(unsafe.Add(a, uint32(G)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto j
	}
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
k:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	J = int32(uint32(I)>>3) & 1
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(J)
	if J == 0 {
		aq = s
		goto l
	}
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = be
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ao
	if ao == 1 {
		K = b + 416
		goto m
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bg
	Fn1125(m, b+368, b+288)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	K = b + 368
m:
	j = *(*float64)(unsafe.Add(a, uint32(K)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
o:
	if s == 1 {
		O = l3
		goto p
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bi
	Fn1125(m, b+352, b+272)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	O = b + 352
p:
	k = *(*float64)(unsafe.Add(a, uint32(O)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	Q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
r:
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ap
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(Q&32 | N)
	aq = ap
l:
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bk
	Fn2673(m, b+432, b+256, 90488, 1139120)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bl
	t = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	aB = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if t != 1 {
		goto s
	}
	if base.F64_eq(aB, float64(0)) != 0 {
		goto e
	}
s:
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bn
	Fn2673(m, b+368, b+240, 90512, 1139192)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = as
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(l2))) = as
	if t == 1 {
		f = aB
		goto t
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bp
	Fn1125(m, b+368, b+224)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	f = b3
t:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
v:
	if aq == 1 {
		T = l3
		goto w
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = br
	Fn1125(m, b+352, b+208)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	T = b + 352
w:
	l = *(*float64)(unsafe.Add(a, uint32(T)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto x
	}
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
y:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	W = V & S
	aG = base.F64_convert_i32_s(W)
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aG
	if W < 1 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	X = q + l1
	b4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = base.I32_trunc_sat_f64_u(b4)
	r = q + Y
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	g = aG
z:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 37
	b5 = *(*float64)(unsafe.Add(a, uint32(X)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = b5
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	at = int64(*(*uint8)(unsafe.Add(a, uint32(X)+640)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	bs = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bu
	Fn1728(m, b+384, b+192, b+176, b+160)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if bv == 1 {
		aa = b + 384
		goto A
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bx
	Fn1125(m, b+368, b+144)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	aa = b + 368
A:
	b6 = *(*float64)(unsafe.Add(a, uint32(aa)))
	c = base.F64_sub(float64(31), b6)
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	ac = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
C:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = c
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bz
	if Z != 72 {
		goto D
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto f
	}
	d = base.I32_trunc_sat_f64_u(c)
E:
	if 2147483646 < uint32(d) {
		goto g
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(a3) <= uint32(d) {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(a4) <= uint32(d) {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = *(*int64)(unsafe.Add(a, uint32(q+a5+d<<3)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto F
	}
	v = 1
	C = base.F64_reinterpret_i64(e)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = C
c:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if bV == 1 {
		af = b + 432
		goto G
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bX
	Fn1125(m, b+368, b+16)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	af = b + 368
G:
	n = *(*float64)(unsafe.Add(a, uint32(af)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto H
	}
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
I:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if bY == 1 {
		ai = b + 384
		goto J
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = b0
	Fn1125(m, b+352, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ai = b + 352
J:
	o = *(*float64)(unsafe.Add(a, uint32(ai)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto K
	}
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
L:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(ak | ah)
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto M
	}
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
N:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	an = am & int32(int64(int32(1)<<(uint(ac)%32))^int64(int32(-1)))
	aQ = base.F64_convert_i32_s(an)
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aQ
	if 0 < an {
		g = aQ
		goto z
	}
e:
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b2
	m.G0 = b + 2496
	return
a:
	return
j:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		H = 0
		goto O
	}
	av = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), av)), i)
	if base.F64_lt(w, float64(0)) != 0 {
		goto P
	}
	aw = w
Q:
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aw))
O:
	I = H
	goto k
P:
	aw = base.F64_add(w, av)
	goto Q
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		L = 0
		goto R
	}
	ax = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), ax)), j)
	if base.F64_lt(x, float64(0)) != 0 {
		goto S
	}
	ay = x
T:
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ay))
R:
	N = L
	goto o
S:
	ay = base.F64_add(x, ax)
	goto T
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		P = 0
		goto U
	}
	az = float64(4.294967296e+09)
	y = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), az)), k)
	if base.F64_lt(y, float64(0)) != 0 {
		goto V
	}
	aA = y
W:
	P = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aA))
U:
	Q = P
	goto r
V:
	aA = base.F64_add(y, az)
	goto W
u:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		R = 0
		goto X
	}
	aC = float64(4.294967296e+09)
	z = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), aC)), f)
	if base.F64_lt(z, float64(0)) != 0 {
		goto Y
	}
	aD = z
Z:
	R = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aD))
X:
	S = R
	goto v
Y:
	aD = base.F64_add(z, aC)
	goto Z
x:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		U = 0
		goto aa
	}
	aE = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), aE)), l)
	if base.F64_lt(A, float64(0)) != 0 {
		goto ab
	}
	aF = A
ac:
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aF))
aa:
	V = U
	goto y
ab:
	aF = base.F64_add(A, aE)
	goto ac
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		ab = 0
		goto ad
	}
	aH = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), aH)), c)
	if base.F64_lt(B, float64(0)) != 0 {
		goto ae
	}
	aI = B
af:
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aI))
ad:
	ac = ab
	goto C
ae:
	aI = base.F64_add(B, aH)
	goto af
D:
	if Z&-129 != 67 {
		goto ag
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bM
	Fn1070(m, b+368, b+96, b+80)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bO
	goto c
f:
	if base.F64_gt(c, float64(0)) != 0 {
		goto ah
	}
	ad = 0
ai:
	d = ad
	goto E
ah:
	ad = -1
	goto ai
g:
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	Fn1729(m, b+368, b+64, b+48)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bI
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(Y)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	bB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bB
	Fn1554(m, b+368, b+32, d)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+376))
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	v = bC
	C = b8
	goto h
F:
	if e&4398046511104 == 0 {
		goto aj
	}
	ae = b + 368
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	bA = *(*int64)(unsafe.Add(a, uint32(b)+376))
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	u = bA
	aJ = b7
ak:
	if base.I32_wrap_i64(u) != 0 {
		v = u
		C = aJ
		goto h
	}
	goto b
aj:
	u = int64(uint64(e)>>43) & 255
	aJ = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto ak
ag:
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bS
	Fn1729(m, b+368, b+128, b+112)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bU
	goto c
H:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		ag = 0
		goto al
	}
	aK = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), aK)), n)
	if base.F64_lt(D, float64(0)) != 0 {
		goto am
	}
	aL = D
an:
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aL))
al:
	ah = ag
	goto I
am:
	aL = base.F64_add(D, aK)
	goto an
K:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		aj = 0
		goto ao
	}
	aM = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), aM)), o)
	if base.F64_lt(E, float64(0)) != 0 {
		goto ap
	}
	aN = E
aq:
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aN))
ao:
	ak = aj
	goto L
ap:
	aN = base.F64_add(E, aM)
	goto aq
M:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		al = 0
		goto ar
	}
	aO = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), aO)), g)
	if base.F64_lt(F, float64(0)) != 0 {
		goto as
	}
	aP = F
at:
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aP))
ar:
	am = al
	goto N
as:
	aP = base.F64_add(F, aO)
	goto at
}
func Fn149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var aC, a, aD, aE, aF, aG, aH, v, w, x, aI, y, z, A, aJ, aK int32
	var aL, B, C, D, aM, E, F, aN, aO, G, aP, aQ, H, aR, aS, I int32
	var J, K, aT, L, N, O, aU, aV, aW, aX, aY, P, Q, R, aZ, S int32
	var T, U, a0, a1 int32
	var c, V, W, a2, a3, a4, a5, a6, X, a7, a8, Y, a9, ba, bb, Z int64
	var aa, bc, bd, ab, be, bf, bg, bh, bi, ac, bj, bk, bl, ad, l, bm int64
	var bn, bo, bp, bq, br, ae, af, bs, bt, ag, bu, bv, bw, bx, by, ah int64
	var bz, bA, bB, bC, bD, bE, bF, bG, ai, bH, bI, bJ, bK, bL, bM, bN int64
	var bO, bP, aj, bQ, bR, bS, bT, bU, ak int64
	var d, al, n, am, e, an, o, ao, f, ap, p, aq, g, ar, q, as float64
	var bV, bW, h, at, r, au, av, i, aw, s, ax, bX, j, ay, t, az float64
	var k, aA, u, aB float64
	aC = m.G0
	a = aC - 2800
	m.G0 = a
	if 33030144 <= uint32(a+752) {
		goto b
	}
	aD = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aD-(a+752)) < 131073 {
		goto b
	}
	Fn946(m, a+752)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c
	aF = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if aF == 0 {
		goto c
	}
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = V
	W = 4680756239372648448
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = W
	a2 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = V
	Fn1266(m, a+736, a+480, a+464, 639743193)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+744))
	if a4 == 1 {
		v = a + 736
		goto d
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = a6
	Fn1125(m, a+592, a+448)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	v = a + 592
d:
	d = *(*float64)(unsafe.Add(b, uint32(v)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
f:
	X = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if X == 1 {
		y = l3
		goto g
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = a8
	Fn1125(m, a+576, a+432)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	y = a + 576
g:
	e = *(*float64)(unsafe.Add(b, uint32(y)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
i:
	Y = 1
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = Y
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = base.F64_convert_i32_s(A | x)
	a9 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = Y
	Fn1576(m, a+624, a+416, 87600, a+400, 1141136, 1)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Z = 4680951952442392576
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = Z
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aa
	bc = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aa
	Fn1266(m, a+624, a+384, a+368, -1053101416)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ab
	be = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = be
	if ab == 1 {
		B = a + 736
		goto j
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bg
	Fn1125(m, a+592, a+352)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	B = a + 592
j:
	f = *(*float64)(unsafe.Add(b, uint32(B)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
l:
	bh = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bi
	Fn1125(m, a+576, a+336)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(b, uint32(a)+576))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
n:
	ac = 1
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ac
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = base.F64_convert_i32_s(D & (F ^ -1))
	bj = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ac
	Fn1576(m, a+624, a+320, 90448, a+304, 1141208, 1)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(b, _consts[2]))
	G = aO + l1
	ad = int64(*(*uint8)(unsafe.Add(b, uint32(G)+640)))
	bV = *(*float64)(unsafe.Add(b, uint32(G)+632))
	*(*float64)(unsafe.Add(b, uint32(a)+736)) = bV
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = l
	bm = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bo
	Fn1728(m, a+720, a+288, a+272, a+256)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+728))
	if bp == 1 {
		H = a + 720
		goto o
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = br
	Fn1125(m, a+624, a+240)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	H = a + 624
o:
	ae = 4680954701221462016
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ae
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = af
	bW = *(*float64)(unsafe.Add(b, uint32(H)))
	bs = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = af
	Fn1266(m, a+624, a+224, a+208, -30831259)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ag
	bu = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bu
	if ag == 1 {
		I = a + 736
		goto p
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bw
	Fn1125(m, a+592, a+192)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	I = a + 592
p:
	h = *(*float64)(unsafe.Add(b, uint32(I)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
r:
	if X == 1 {
		L = l3
		goto s
	}
	bx = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = by
	Fn1125(m, a+576, a+176)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	L = a + 576
s:
	av = base.F64_sub(float64(31), bW)
	i = *(*float64)(unsafe.Add(b, uint32(L)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
u:
	ah = 1
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ah
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = base.F64_convert_i32_s(O | K)
	bz = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ah
	Fn1576(m, a+624, a+160, 90488, a+144, 1141280, 1)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bD
	Fn2673(m, a+624, a+128, 90512, 1141352)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+720)) = av
	bE = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bE
	bX = *(*float64)(unsafe.Add(b, uint32(a)+624))
	*(*float64)(unsafe.Add(b, uint32(a)+736)) = bX
	bF = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bG
	Fn2673(m, a+704, a+112, 90512, 1141424)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+688)) = av
	ai = 1
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ai
	bH = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bJ
	Fn1729(m, a+672, a+96, a+80)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+680))
	if bK == 1 {
		P = a + 672
		goto v
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bM
	Fn1125(m, a+624, a+64)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	P = a + 624
v:
	j = *(*float64)(unsafe.Add(b, uint32(P)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	R = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
x:
	bN = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	if bN == 1 {
		S = l4
		goto y
	}
	bO = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bP
	Fn1125(m, a+624, a+48)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	S = a + 624
y:
	k = *(*float64)(unsafe.Add(b, uint32(S)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto z
	}
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
A:
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = base.F64_convert_i32_s(R | U&261930 | 1073741824)
	aj = 1
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aj
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aj
	bU = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a))) = bU
	Fn1731(m, a+624, a+32, a+16, a)
	b = m.M
	a0 = m.ExcPending
	if a0 == 0 {
		ak = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ak
		*(*int64)(unsafe.Add(b, uint32(l0))) = ak
		m.G0 = a + 2800
		return
	}
a:
	return
c:
	Fn2562(m, 42, 67664)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		w = 0
		goto B
	}
	al = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), al)), d)
	if base.F64_lt(n, float64(0)) != 0 {
		goto C
	}
	am = n
D:
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(am))
B:
	x = w
	goto f
C:
	am = base.F64_add(n, al)
	goto D
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		z = 0
		goto E
	}
	an = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), an)), e)
	if base.F64_lt(o, float64(0)) != 0 {
		goto F
	}
	ao = o
G:
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ao))
E:
	A = z
	goto i
F:
	ao = base.F64_add(o, an)
	goto G
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		C = 0
		goto H
	}
	ap = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), ap)), f)
	if base.F64_lt(p, float64(0)) != 0 {
		goto I
	}
	aq = p
J:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aq))
H:
	D = C
	goto l
I:
	aq = base.F64_add(p, ap)
	goto J
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		E = 0
		goto K
	}
	ar = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), ar)), g)
	if base.F64_lt(q, float64(0)) != 0 {
		goto L
	}
	as = q
M:
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(as))
K:
	F = E
	goto n
L:
	as = base.F64_add(q, ar)
	goto M
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		J = 0
		goto N
	}
	at = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), at)), h)
	if base.F64_lt(r, float64(0)) != 0 {
		goto O
	}
	au = r
P:
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(au))
N:
	K = J
	goto r
O:
	au = base.F64_add(r, at)
	goto P
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		N = 0
		goto Q
	}
	aw = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aw)), i)
	if base.F64_lt(s, float64(0)) != 0 {
		goto R
	}
	ax = s
S:
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ax))
Q:
	O = N
	goto u
R:
	ax = base.F64_add(s, aw)
	goto S
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		Q = 0
		goto T
	}
	ay = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), ay)), j)
	if base.F64_lt(t, float64(0)) != 0 {
		goto U
	}
	az = t
V:
	Q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(az))
T:
	R = Q
	goto x
U:
	az = base.F64_add(t, ay)
	goto V
z:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		T = 0
		goto W
	}
	aA = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), aA)), k)
	if base.F64_lt(u, float64(0)) != 0 {
		goto X
	}
	aB = u
Y:
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aB))
W:
	U = T
	goto A
X:
	aB = base.F64_add(u, aA)
	goto Y
}
func Fn259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, aS, b, L, h, q, aT, aU, aV, e, aW, aX, v, N, i, aY int32
	var aZ, c, O, w, a0, a1, a2, P, a3, a4, Q, R, a5, a6, S, x int32
	var y, n, T, a7, a8, U, a9, V, ba, W, X, z, bb, A, B, bc int32
	var Y, bd, be, Z, C, D, o, aa, bf, bg, ab, bh, ac, bi, ad, ae int32
	var r, af, bj, bk, bl, bm, bn, bo, bp, bq, ag, br, E, bs, bt, bu int32
	var ah, j, bv, bw, bx, by, bz, k, bA, bB, d, ai, F, bC, bD, bE int32
	var aj, bF, bG, ak, al, bH, bI, am, G, H, p, an, bJ, bK, ao, bL int32
	var ap, bM, aq, ar, as, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var at, au, I, av, aw, bY, J, bZ, b0 int32
	var s, b1, b2, ax, b3, b4, ay, b5, b6, az, f, aA, aB, b7, b8, b9 int64
	var ca, cb, t, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, aC, aD, cm int64
	var cn, co, cp, u, cq, aE, aF, cr, cs, ct, cu, cv, cw, aG, g, aH int64
	var aI, cx, cy, cz, cA, cB, aJ, aK, l, aL, cC, cD, cE, cF, cG, cH int64
	var aM, aN, cI, cJ, cK, aO int64
	var aP, cL, cM, cN, aQ, aR, cO, cP, cQ float64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = a4, a6, a7, bc, be, bf, bm, br, bG, bI, bJ, bP, bR
	K = 0
	aS = m.G0
	b = aS - 2800
	m.G0 = b
	L = -1
	h = K
	q = K
s:
	switch L + -1 {
	case 0:
		z = q
		goto h
	case 1:
		r = h
		af = q
		goto i
	case 2:
		as = q
		goto j
	default:
	}
	if 33030144 <= uint32(b+736) {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aT-(b+736)) < 131073 {
		goto k
	}
	aU = h & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+2799)) = uint8(aU)
	Fn946(m, b+736)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
k:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = s
	e = h & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+2799)) = uint8(e)
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b2
	Fn2673(m, b+656, b+392, 68544, 1145384)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ax
	aP = *(*float64)(unsafe.Add(a, uint32(b)+656))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = aP
	*(*uint8)(unsafe.Add(a, uint32(b)+2799)) = uint8(e)
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b4
	Fn2673(m, b+640, b+376, 87768, 1145456)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ay
	cL = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cL
	v = base.I32_wrap_i64(ax)
	if v != 7 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(aP) == 0 {
		goto b
	}
t:
	N = base.I32_wrap_i64(ay)
	if N != 33 {
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2799)) = uint8(e)
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b6
	i = b + 624
	aY = 0
	aZ = m.G0
	c = aZ - 48
	m.G0 = c
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	cM = *(*float64)(unsafe.Add(a, uint32(b+360)))
	w = O + base.I32_trunc_sat_f64_u(cM)
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if a0 == aY {
		goto v
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if a1 != 0 {
		goto w
	}
v:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = az
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = az
c:
	aB = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aB
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b7
	P = base.I32_wrap_i64(aB)
	if P == 33 {
		goto x
	}
	if P != 6 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665131079630323712
l:
	m.G0 = c + 48
	*(*uint8)(unsafe.Add(a, uint32(b)+2799)) = uint8(e)
	ca = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cb
	a3 = Fn2654(m, b+344, 7648, 8)
	a = m.M
	aR = base.F64_convert_i32_s(a3)
z:
	if base.F64_eq(aR, float64(0)) != 0 {
		goto A
	}
	a4 = 0
	Q = *(*int32)(unsafe.Add(a, _consts[33]))
	R = Q + 1
	*(*int32)(unsafe.Add(a, _consts[33])) = R
	a5 = *(*int32)(unsafe.Add(a, _consts[34]))
	if Q < a5 {
		V = R
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2799)) = uint8(e)
	a6 = 0
	S = *(*int32)(unsafe.Add(a, _consts[33]))
	x = *(*int32)(unsafe.Add(a, _consts[34]))
	if S <= x {
		T = x
		goto B
	}
	y = x
C:
	if y != 0 {
		goto D
	}
	n = 8
E:
	if n < S {
		y = n
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = n
	T = n
B:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[35]))
	U = Fn942(m, a8, T*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[35])) = U
	if U != 0 {
		goto F
	}
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	m.G0 = b + 2800
	return
b:
	goto G
a:
	bX = int32(m.ExcTag)
	cK = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bX == 0 {
		goto H
	}
	m.ExcPending = 1
I:
	return
f:
	aM = 7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aM
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+2799)) = uint8(e)
	cI = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aM
	Fn1576(m, b+672, b+200, 69896, b+184, 1150784, 1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
J:
	*(*uint8)(unsafe.Add(a, uint32(b)+2799)) = uint8(e)
	Fn2562(m, 42, 67664)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto d
j:
	if as != 0 {
		goto K
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aK
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	aL = 7
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l
	bN = h & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+2799)) = uint8(bN)
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aL
	Fn1728(m, b+448, b+248, b+232, b+216)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = bQ + -1
	goto b
A:
	switch v {
	case 0:
		goto J
	case 1, 2, 3, 4, 5:
		goto f
	case 6:
		goto L
	default:
	}
	if v != 33 {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2799)) = uint8(e)
	cv = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cw
	k = b + 496
	bA = 0
	bB = m.G0
	d = bB - 48
	m.G0 = d
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	cP = *(*float64)(unsafe.Add(a, uint32(b+328)))
	F = ai + base.I32_trunc_sat_f64_u(cP)
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if bC == bA {
		goto M
	}
	bD = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bD != 0 {
		goto N
	}
M:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aG
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aG
e:
	aI = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aI
	cx = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cx
	aj = base.I32_wrap_i64(aI)
	if aj == 33 {
		goto O
	}
	if aj != 6 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665131079630323712
n:
	m.G0 = d + 48
	*(*uint8)(unsafe.Add(a, uint32(b)+2799)) = uint8(e)
	cA = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cB
	bF = Fn2654(m, b+312, 7648, 8)
	a = m.M
	if bF == 0 {
		goto f
	}
L:
	bG = 0
	ak = *(*int32)(unsafe.Add(a, _consts[33]))
	al = ak + 1
	*(*int32)(unsafe.Add(a, _consts[33])) = al
	bH = *(*int32)(unsafe.Add(a, _consts[34]))
	if ak < bH {
		ap = al
		goto o
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2799)) = uint8(e)
	bI = 0
	am = *(*int32)(unsafe.Add(a, _consts[33]))
	G = *(*int32)(unsafe.Add(a, _consts[34]))
	if am <= G {
		an = G
		goto Q
	}
	H = G
R:
	if H != 0 {
		goto S
	}
	p = 8
T:
	if p < am {
		H = p
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = p
	an = p
Q:
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[35]))
	ao = Fn942(m, bK, an*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[35])) = ao
	if ao != 0 {
		goto U
	}
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bs != 0 {
		goto V
	}
	bt = E & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+2799)) = uint8(bt)
	Fn2562(m, 42, 67664)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto d
W:
	br = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = A + -1
	ck = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ck
	cl = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cl
	E = B
	goto p
i:
	if af != 0 {
		goto X
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = t
	bj = r & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+2799)) = uint8(bj)
	cc = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	Fn1739(m, b+592, b+120, b+104)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, _consts[33]))
	ag = bl + -1
Y:
	*(*int32)(unsafe.Add(a, _consts[33])) = ag + -1
	E = r
	goto p
h:
	bb = 0
	A = *(*int32)(unsafe.Add(a, _consts[33]))
	B = base.B2i32(z == bb)
	if z != 0 {
		goto W
	}
	bc = 0
	Y = A + 1
	*(*int32)(unsafe.Add(a, _consts[33])) = Y
	bd = *(*int32)(unsafe.Add(a, _consts[34]))
	if A < bd {
		ac = Y
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2799)) = uint8(B)
	be = 0
	Z = *(*int32)(unsafe.Add(a, _consts[33]))
	C = *(*int32)(unsafe.Add(a, _consts[34]))
	if Z <= C {
		aa = C
		goto Z
	}
	D = C
aa:
	if D != 0 {
		goto ab
	}
	o = 8
ac:
	if o < Z {
		D = o
		goto aa
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = o
	aa = o
Z:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[35]))
	ab = Fn942(m, bg, aa*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[35])) = ab
	if ab != 0 {
		goto ad
	}
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if N == 6 {
		goto ae
	}
	aQ = float64(0)
af:
	aR = aQ
	goto z
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = *(*int64)(unsafe.Add(a, uint32(O+a2)))
	if f == 0 {
		aA = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = aA
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = aA
		goto c
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto c
	}
	if f&4398046511104 != 0 {
		Fn2543(m, c+32, f)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto c
y:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665148671816368128
	goto l
x:
	b8 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b9
	Fn1236(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	cN = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cN))
	goto l
ae:
	aQ = float64(1)
	goto af
m:
	ba = *(*int32)(unsafe.Add(a, _consts[35]))
	W = ba + V*164 + -164
	X = b + 412
	if X == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	z = 0
	goto h
F:
	a9 = *(*int32)(unsafe.Add(a, _consts[33]))
	V = a9
	goto m
D:
	n = y << 1
	goto E
ag:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bi = *(*int32)(unsafe.Add(a, _consts[35]))
	ad = bi + ac*164 + -164
	ae = b + 412
	if ae == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	r = B
	af = 0
	goto i
ad:
	bh = *(*int32)(unsafe.Add(a, _consts[33]))
	ac = bh
	goto q
ab:
	o = D << 1
	goto ac
ah:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = bn + -1
	bo = r & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+2799)) = uint8(bo)
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	ci = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cg
	cj = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cj
	Fn773(m, b+576, l1, b+168, b+152, b+136)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, _consts[33]))
	ag = bq
	goto Y
V:
	aC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aC
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aD
	ah = 1
	j = E & ah
	*(*uint8)(unsafe.Add(a, uint32(b)+2799)) = uint8(j)
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	Fn1576(m, b+560, b+88, 87768, b+72, 1150568, ah)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2799)) = uint8(j)
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cp
	Fn2673(m, b+672, b+56, 87704, 1150640)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = u
	cq = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cq
	if u == 0 {
		goto g
	}
	if u != 7 {
		goto ai
	}
	cO = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(cO) == 0 {
		goto g
	}
ai:
	if base.I32_wrap_i64(u) != 0 {
		goto aj
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2799)) = uint8(j)
	Fn2562(m, 42, 67664)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto d
g:
	if j != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2799)) = uint8(j)
	ct = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cu
	Fn2560(m, b+8)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto d
aj:
	aE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aE
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aF
	*(*uint8)(unsafe.Add(a, uint32(b)+2799)) = uint8(j)
	cr = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	Fn1576(m, b+528, b+40, 87768, b+24, 1150712, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto g
N:
	bE = *(*int32)(unsafe.Add(a, uint32(F)+4))
	g = *(*int64)(unsafe.Add(a, uint32(ai+bE)))
	if g == 0 {
		aH = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = aH
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aH
		goto e
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
		goto e
	}
	if g&4398046511104 != 0 {
		Fn2543(m, d+32, g)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
P:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665148671816368128
	goto n
O:
	cy = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cz
	Fn1236(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	cQ = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cQ))
	goto n
o:
	bM = *(*int32)(unsafe.Add(a, _consts[35]))
	aq = bM + ap*164 + -164
	ar = b + 412
	if ar == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	as = 0
	goto j
U:
	bL = *(*int32)(unsafe.Add(a, _consts[33]))
	ap = bL
	goto o
S:
	p = H << 1
	goto T
ak:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = bS + -1
	bT = h & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+2799)) = uint8(bT)
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	cG = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cE
	cH = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cH
	Fn773(m, b+432, l1, b+296, b+280, b+264)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto b
H:
	at = int32(cK)
	m.G0 = b
	au = *(*int32)(unsafe.Add(a, uint32(at+4)))
	I = *(*int32)(unsafe.Add(a, uint32(at)))
	av = b + 412
	aw = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if aw == 0 {
		goto r
	}
	if av == 0 {
		goto r
	}
	bY = *(*int32)(unsafe.Add(a, uint32(I)))
	if bY == av {
		goto al
	}
	J = 0
am:
	if J != 0 {
		bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2799)))
		L = J
		h = bZ
		q = au
		goto s
	}
	Fn21(m, I, au)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	J = aw
	goto am
}
func Fn331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bb, b, bc, bd, D, o, be, bf, c, X, E, bg, bh, bi, Y, bj int32
	var bk, Z, p, bl, bm, d, aa, F, bn, bo, bp, ab, bq, br, bs, G int32
	var H, I, bt, bu, q, t, ac, bv, bw, bx, u, ad, by, bz, bA, J int32
	var K, L, ae, af, ag, ah, N, v, bB, bC, bD, s, w, ai, bE, aj int32
	var bF, O, ak, al, bG, bH, am, bI, an, ao, ap, P, x, bJ, bK, bL int32
	var r, y, aq, bM, ar, bN, Q, as, at, bO, bP, au, av, bQ, aw, bR int32
	var R, ax, ay, bS, az, bT, bU, bV int32
	var f, aA, bW, bX, aB, l, aC, aD, bY, bZ, b0, b1, b2, b3, b4, b5 int64
	var b6, aE, n, aF, aG, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int64
	var ci, cj, ck, cl, S, cm, cn, co, cp, cq, cr, cs, aH, ct, cu, cv int64
	var cw, T, cx, cy, cz, cA, cB, z, aI, cC, cD, cE, cF, cG, cH, cI int64
	var cJ, cK, cL, cM, cN, cO, aJ, aK, aL, aM, aN, A, aO, j, aP, cP int64
	var cQ, cR, cS, cT, aQ, aR, aS, aT, aU, aV, aW, B, aX, cU, cV, aY int64
	var aZ, a0, a1, a2, C, a3, k, a4, a5, a6, cW, e, cX, cY, cZ, c0 int64
	var c1, c2, c3, U, c4, c5, a7, a8, c6, V, a9, W, ba, c7, c8, g float64
	var h, i float64
	bb = m.G0
	b = bb - 2944
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bc-(b+880)) < 131073 {
		goto j
	}
	Fn946(m, b+880)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
j:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = f
	aA = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if aA != 7 {
		goto w
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(c1) == 0 {
		goto b
	}
w:
	D = base.I32_wrap_i64(aA)
	if D != 33 {
		goto x
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bX
	o = b + 784
	be = 0
	bf = m.G0
	c = bf - 48
	m.G0 = c
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	c2 = *(*float64)(unsafe.Add(a, uint32(b+544)))
	E = X + base.I32_trunc_sat_f64_u(c2)
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if bg == be {
		goto y
	}
	bh = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if bh != 0 {
		goto z
	}
y:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aB
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aB
e:
	aD = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aD
	bY = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bY
	Y = base.I32_wrap_i64(aD)
	if Y == 33 {
		goto A
	}
	if Y != 6 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(o))) = 4665131079630323712
k:
	m.G0 = c + 48
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b2
	bj = Fn2654(m, b+528, 7664, 6)
	a = m.M
	U = base.F64_convert_i32_s(bj)
C:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = U
	if base.F64_eq(U, float64(0)) != 0 {
		goto b
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b4
	Fn2673(m, b+864, b+512, 31320, 1133864)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if Z != 33 {
		goto D
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b6
	p = b + 768
	bl = 0
	bm = m.G0
	d = bm - 48
	m.G0 = d
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	c4 = *(*float64)(unsafe.Add(a, uint32(b+496)))
	F = aa + base.I32_trunc_sat_f64_u(c4)
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	if bn == bl {
		goto E
	}
	bo = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bo != 0 {
		goto F
	}
E:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aE
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aE
f:
	aG = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aG
	b7 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = b7
	ab = base.I32_wrap_i64(aG)
	if ab == 33 {
		goto G
	}
	if ab != 6 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(p))) = 4665131079630323712
l:
	m.G0 = d + 48
	ca = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cb
	bq = Fn2654(m, b+480, 7648, 8)
	a = m.M
	a8 = base.F64_convert_i32_s(bq)
I:
	if base.F64_eq(a8, float64(0)) != 0 {
		goto J
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cd
	Fn329(m, b+832, l1, b+288)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bs == 0 {
		goto K
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ch
	G = b + 272
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if H < 6 {
		goto m
	}
	if H&2147483519 == 67 {
		goto m
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(G)))
	if base.B2i32(H != 7)|base.B2i32(base.I32_trunc_sat_f64_u(c6) != 0) != 0 {
		I = G
		goto L
	}
m:
	I = b + 256
L:
	ci = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cj
c:
	m.G0 = b + 2944
	return
a:
	return
b:
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	af = 72
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[19]))))
	N = ag * 12
	v = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[20])))
	bB = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[21])))
	if uint32(bB) <= uint32(v) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[20]))) = v + ah
	bC = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(bC+int32(uint32(v)>>4)))) = uint8(af)
	s = v
N:
	w = ae + s
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s + 16
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	cN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cO
	ai = b + 240
	g = *(*float64)(unsafe.Add(a, uint32(ai)))
	aJ = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	aK = aJ + -1
	if 3 < uint64(aK) {
		goto g
	}
	switch base.I32_wrap_i64(aK) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto O
	}
	aL = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aL) {
		goto P
	}
	aM = aL
Q:
	A = aM
n:
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[2]))
	am = bH + s
	*(*int32)(unsafe.Add(a, uint32(am))) = 1
	if A == 0 {
		goto R
	}
	aO = A
S:
	*(*int64)(unsafe.Add(a, uint32(am+bG)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(s)
	aP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	cP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	cR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cP
	Fn1047(m, b+2928, b+224, b+208, b+192, b+176)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cT
	an = 72
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[19]))))
	P = ao * 12
	x = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[20])))
	bJ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[21])))
	if uint32(bJ) <= uint32(x) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[20]))) = x + ap
	bK = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(bK+int32(uint32(x)>>4)))) = uint8(an)
	r = x
U:
	y = ae + r
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	aQ = 4646412993679065088
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aQ
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	aq = b + 160
	h = *(*float64)(unsafe.Add(a, uint32(aq)))
	aS = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	aT = aS + -1
	if 3 < uint64(aT) {
		goto h
	}
	switch base.I32_wrap_i64(aT) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto V
	}
	aU = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aU) {
		goto W
	}
	aV = aU
X:
	B = aV
o:
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[2]))
	au = bP + r
	*(*int32)(unsafe.Add(a, uint32(au))) = 1
	if B == 0 {
		goto Y
	}
	aX = B
Z:
	*(*int64)(unsafe.Add(a, uint32(au+bO)+16)) = aX
	cU = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cV
	av = b + 144
	i = *(*float64)(unsafe.Add(a, uint32(av)))
	aY = *(*int64)(unsafe.Add(a, uint32(av)+8))
	aZ = aY + -1
	if 3 < uint64(aZ) {
		goto i
	}
	switch base.I32_wrap_i64(aZ) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aa
	}
	a0 = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(a0) {
		goto ab
	}
	a1 = a0
ac:
	C = a1
p:
	bS = *(*int32)(unsafe.Add(a, _consts[2]))
	az = bS + r
	*(*int32)(unsafe.Add(a, uint32(az))) = 2
	if C == 0 {
		goto ad
	}
	a3 = C
ae:
	*(*int64)(unsafe.Add(a, uint32(az+8)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(y))) = 2
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = k
	a4 = 4646412993679065088
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = k
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(r)
	a6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a6
	cW = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cW
	Fn840(m, b+848, b+128, b+112, b+96, b+80)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	cX = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cY
	Fn1108(m, b+608, b+64, b+48, b+32, b+16)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b))) = c0
	Fn2560(m, b)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	U = base.F64_convert_i32_u(base.B2i32(2 < uint32(D&-5)) & base.B2i32(D&-129 != 67))
	goto C
z:
	bi = *(*int32)(unsafe.Add(a, uint32(E)+4))
	l = *(*int64)(unsafe.Add(a, uint32(X+bi)))
	if l == 0 {
		aC = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = aC
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = aC
		goto e
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
		goto e
	}
	if l&4398046511104 != 0 {
		Fn2543(m, c+32, l)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto e
B:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(o))) = 4665148671816368128
	goto k
A:
	bZ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b0
	Fn1236(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	c3 = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(c3))
	goto k
D:
	if Z == 6 {
		goto af
	}
	a7 = float64(0)
ag:
	a8 = a7
	goto I
F:
	bp = *(*int32)(unsafe.Add(a, uint32(F)+4))
	n = *(*int64)(unsafe.Add(a, uint32(aa+bp)))
	if n == 0 {
		aF = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = aF
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aF
		goto f
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = n
		goto f
	}
	if n&4398046511104 != 0 {
		Fn2543(m, d+32, n)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto f
H:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(p))) = 4665148671816368128
	goto l
G:
	b8 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = b9
	Fn1236(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 195
	c5 = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(c5))
	goto l
af:
	a7 = float64(1)
	goto ag
d:
	cv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cw
	Fn2673(m, b+2928, b+416, 68344, 1134368)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = T
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cx
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	W = *(*float64)(unsafe.Add(a, uint32(q)+264))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(q)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = base.I64_extend_i32_u(u)
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = W
	ba = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if T != 1 {
		goto ah
	}
	if u != 1 {
		goto b
	}
	if base.F64_ne(ba, W) != 0 {
		goto b
	}
q:
	c7 = *(*float64)(unsafe.Add(a, uint32(q)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = c7
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = z
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(q)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	cC = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cE
	Fn1728(m, b+800, b+368, b+352, b+336)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bA == 0 {
		goto ai
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cI
	J = b + 320
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K < 6 {
		goto r
	}
	if K&2147483519 == 67 {
		goto r
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(J)))
	if base.B2i32(K != 7)|base.B2i32(base.I32_trunc_sat_f64_u(c8) != 0) != 0 {
		L = J
		goto aj
	}
r:
	L = b + 304
aj:
	cJ = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cK
	goto c
K:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cu
	goto c
J:
	ck = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cl
	Fn2673(m, b+2928, b+464, 68344, 1134296)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = S
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cm
	bu = *(*int32)(unsafe.Add(a, _consts[2]))
	q = bu + l1
	V = *(*float64)(unsafe.Add(a, uint32(q)+2968))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2976)))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = base.I64_extend_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = V
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if S != 1 {
		goto ak
	}
	if t != 1 {
		goto d
	}
	if base.F64_ne(a9, V) != 0 {
		goto d
	}
s:
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bw == 0 {
		goto al
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cs
	goto c
ak:
	ac = base.I32_wrap_i64(S)
	if ac&-129 != 67 {
		goto am
	}
	if t&127 == 67 {
		goto an
	}
am:
	if ac != t {
		goto d
	}
	if base.I32_trunc_sat_f64_u(a9) == base.I32_trunc_sat_f64_u(V) {
		goto s
	}
	goto d
an:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cq
	bv = Fn2655(m, b+448, b+432)
	a = m.M
	if bv == 0 {
		goto d
	}
	goto s
al:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	goto c
ah:
	ad = base.I32_wrap_i64(T)
	if ad&-129 != 67 {
		goto ao
	}
	if u&127 == 67 {
		goto ap
	}
ao:
	if ad != u {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ba) == base.I32_trunc_sat_f64_u(W) {
		goto q
	}
	goto b
ap:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cB
	by = Fn2655(m, b+400, b+384)
	a = m.M
	if by == 0 {
		goto b
	}
	goto q
ai:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cM
	goto c
M:
	bD = Fn2564(m, ah, af)
	a = m.M
	s = bD
	goto N
g:
	A = aJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto n
O:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aq
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto g
	}
aq:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto t
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto t
	}
	al = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
ar:
	A = base.I64_extend_i32_u(al) | -2212217395085312
	goto n
P:
	aM = 9221120237041090560
	goto Q
t:
	bE = 0
	aj = Fn2542(m, bE, 4)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, _consts[2]))
	O = aj + bF
	aN = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(O))) = base.F64_lt(g, float64(0))
	if uint64(aN) < 4294967296 {
		goto as
	}
	ak = 2
at:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ak
	al = aj
	goto ar
as:
	ak = 1
	goto at
R:
	aO = -2243003720663040
	goto S
T:
	bL = Fn2564(m, ap, an)
	a = m.M
	r = bL
	goto U
h:
	B = aS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto o
V:
	if base.F64_ge(h, float64(0)) == 0 {
		goto au
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto h
	}
au:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto u
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto u
	}
	at = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
av:
	B = base.I64_extend_i32_u(at) | -2212217395085312
	goto o
W:
	aV = 9221120237041090560
	goto X
u:
	bM = 0
	ar = Fn2542(m, bM, 4)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = ar + bN
	aW = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(Q))) = base.F64_lt(h, float64(0))
	if uint64(aW) < 4294967296 {
		goto aw
	}
	as = 2
ax:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = as
	at = ar
	goto av
aw:
	as = 1
	goto ax
Y:
	aX = -2243003720663040
	goto Z
i:
	C = aY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto p
aa:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ay
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto i
	}
ay:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto v
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto v
	}
	ay = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
az:
	C = base.I64_extend_i32_u(ay) | -2212217395085312
	goto p
ab:
	a1 = 9221120237041090560
	goto ac
v:
	bQ = 0
	aw = Fn2542(m, bQ, 4)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, _consts[2]))
	R = aw + bR
	a2 = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(R))) = base.F64_lt(i, float64(0))
	if uint64(a2) < 4294967296 {
		goto aA
	}
	ax = 2
aB:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ax
	ay = aw
	goto az
aA:
	ax = 1
	goto aB
ad:
	a3 = -2243003720663040
	goto ae
}
func Fn392(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bb, b, bc, bd, be, t, l, bf, bg, bh, bi, bj, S, q, E, bk int32
	var c, T, bl, U, F, bm, bn, bo, bp, bq, br, bs, V, bt, W, r int32
	var G, bu, d, X, bv, Y, H, bw, bx, by, bz, bA, bB, bC, Z, bD int32
	var aa, ab, I, u, bE, bF, bG, bH, v, bI, bJ, w, ac, ad, ae, bK int32
	var bL, bM, bN, bO, bP, af, bQ, ag, ah, J, x, bR, bS, bT, bU, y int32
	var bV, bW, z, ai, aj, ak, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, al, am, an, K, A, b8, b9, ca, n, B, ao, cb, ap, cc, L int32
	var aq, ar, cd, ce, as, at, cf, au, cg, N, av, aw, ch, ax, ci, cj int32
	var ck int32
	var e, cl, cm, ay, cn, co, cp, cq, O, az, cr, cs, ct, aA, j, aB int64
	var aC, aD, aE, cu, cv, P, cw, cx, aF, cy, aG, k, aH, aI, aJ, aK int64
	var cz, cA, cB, cC, cD, cE, cF, cG, aL, aM, cH, cI, cJ, cK, cL, cM int64
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, aN, aO, cW, cX, cY, cZ, c0 int64
	var c1, c2, o, c3, c4, aP, aQ, aR, aS, aT, aU, aV, C, aW, c5, c6 int64
	var aX, aY, aZ, a0, a1, D, a2, i, a3, a4, a5, c7, f, c8, c9, da int64
	var db int64
	var s, Q, dc, dd, de, a6, a7, R, a8, df, dg, dh, a9, ba, di, dj float64
	var p, g, h float64
	_, _ = bf, bg
	bb = m.G0
	b = bb - 2960
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bc-(b+912)) < 131073 {
		goto j
	}
	Fn946(m, b+912)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
j:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cm
	Fn2673(m, b+768, b+560, 87664, 1216808)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+768))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if ay != 1 {
		goto u
	}
	if base.F64_eq(s, float64(31)) != 0 {
		goto b
	}
	if base.F64_eq(s, float64(13)) != 0 {
		goto b
	}
	if base.F64_eq(s, float64(19)) != 0 {
		goto b
	}
	if base.F64_eq(s, float64(22)) != 0 {
		goto k
	}
l:
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c4
	Fn2673(m, b+896, b+544, 87664, 1217384)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[2]))
	al = 72
	am = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[19]))))
	K = am * 12
	A = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[20])))
	b8 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[21])))
	if uint32(b8) <= uint32(A) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[20]))) = A + an
	b9 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(b9+int32(uint32(A)>>4)))) = uint8(al)
	n = A
w:
	B = b7 + n
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	aP = 4646360217120931840
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aP
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aP
	ao = b + 528
	g = *(*float64)(unsafe.Add(a, uint32(ao)))
	aR = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	aS = aR + -1
	if 3 < uint64(aS) {
		goto f
	}
	switch base.I32_wrap_i64(aS) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto x
	}
	aT = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aT) {
		goto y
	}
	aU = aT
z:
	C = aU
m:
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[2]))
	as = ce + n
	*(*int32)(unsafe.Add(a, uint32(as))) = 1
	if C == 0 {
		goto A
	}
	aW = C
B:
	*(*int64)(unsafe.Add(a, uint32(as+cd)+16)) = aW
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c6
	at = b + 512
	h = *(*float64)(unsafe.Add(a, uint32(at)))
	aX = *(*int64)(unsafe.Add(a, uint32(at)+8))
	aY = aX + -1
	if 3 < uint64(aY) {
		goto g
	}
	switch base.I32_wrap_i64(aY) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto C
	}
	aZ = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aZ) {
		goto D
	}
	a0 = aZ
E:
	D = a0
n:
	ch = *(*int32)(unsafe.Add(a, _consts[2]))
	ax = ch + n
	*(*int32)(unsafe.Add(a, uint32(ax))) = 2
	if D == 0 {
		goto F
	}
	a2 = D
G:
	*(*int64)(unsafe.Add(a, uint32(ax+8)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(B))) = 2
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i
	a3 = 4646360217120931840
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = i
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a4
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(n)
	a5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a5
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c7
	Fn840(m, b+880, b+496, b+480, b+464, b+448)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c9
	Fn1108(m, b+624, b+432, b+416, b+400, b+384)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = db
	Fn2560(m, b+368)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	Fn2562(m, 42, 68208)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2562(m, 42, 68208)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn2562(m, 42, 67664)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn2562(m, 42, 67664)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 2960
	return
o:
	af = b + 816
	bQ = 4
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[19]))))
	J = ag * 12
	x = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[20])))
	bR = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[21])))
	if uint32(bR) <= uint32(x) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[20]))) = x + ah
	bS = *(*int32)(unsafe.Add(a, _consts[22]))
	bT = 7
	*(*uint8)(unsafe.Add(a, uint32(bS+int32(uint32(x)>>4)))) = uint8(bT)
	y = x
K:
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_convert_i32_u(y)
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[2]))
	z = bW + y
	*(*uint16)(unsafe.Add(a, uint32(z)+2)) = uint16(bQ)
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(bV)
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = 65536
	ai = y + 16
	aj = 2147483647
	if uint32(ai) < uint32(aj) {
		goto L
	}
	ak = aj
M:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ak
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cR
	Fn2673(m, b+800, b+288, 328, 1217240)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cV
	Fn1275(m, b+768, b+272, b+256)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = -2251799813685248
	aN = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aO
	cW = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	Fn1764(m, b+784, b+240, b+224, b+208, 0, b+720)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if b0 == 0 {
		goto H
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c1
	Fn1576(m, b+768, b+192, 98288, b+176, 1217312, 1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	dj = *(*float64)(unsafe.Add(a, uint32(b)+768))
	p = dj
	o = c2
	goto c
N:
	if aE == 0 {
		goto h
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cP
	bP = Fn2548(m, b+304)
	a = m.M
	if bP == 0 {
		goto h
	}
	goto o
b:
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cv
	Fn2673(m, b+896, b+160, 87736, 1216880)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+896))
	P = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if base.I32_wrap_i64(P) != 7 {
		p = R
		o = P
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 2
	V = base.I32_trunc_sat_f64_u(R)
	if V != 0 {
		goto O
	}
	a8 = float64(1)
P:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = a8
	if V != 0 {
		p = R
		o = P
		goto c
	}
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cx
	bt = *(*int32)(unsafe.Add(a, _consts[2]))
	W = bt + l1
	df = *(*float64)(unsafe.Add(a, uint32(W)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = df
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[40]))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aF
	cy = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cy
	r = b + 752
	G = b + 144
	bu = m.G0
	d = bu - 48
	m.G0 = d
	X = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if X == 6 {
		goto Q
	}
	if X != 33 {
		goto R
	}
	bv = 0
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	dg = *(*float64)(unsafe.Add(a, uint32(G)))
	H = Y + base.I32_trunc_sat_f64_u(dg)
	bw = *(*int32)(unsafe.Add(a, uint32(H)))
	if bw == bv {
		goto S
	}
	bx = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if bx != 0 {
		goto T
	}
S:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aG
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aG
d:
	aI = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aJ
	*(*int64)(unsafe.Add(a, uint32(d))) = aJ
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aI
	Fn1169(m, r, d)
	a = m.M
p:
	m.G0 = d + 48
	aK = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(aK+-1) {
		goto U
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+752))
	ba = float64(0)
	if base.F64_gt(a9, ba)|base.F64_lt(a9, ba) == 1 {
		goto q
	}
	goto i
k:
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = co
	Fn2673(m, b+896, b+352, 87736, 1217096)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cq
	Fn2673(m, b+880, b+336, 98288, 1217168)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+880))
	O = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if base.I32_wrap_i64(O) != 7 {
		p = Q
		o = O
		goto c
	}
	if base.I32_trunc_sat_f64_u(Q) != 0 {
		p = Q
		o = O
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, _consts[2]))
	S = bj + l1
	az = int64(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[40]))))
	dc = *(*float64)(unsafe.Add(a, uint32(S)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = dc
	cr = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = az
	ct = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ct
	q = b + 728
	E = b + 320
	bk = m.G0
	c = bk - 48
	m.G0 = c
	T = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if T == 6 {
		goto V
	}
	if T != 33 {
		goto W
	}
	bl = 0
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	dd = *(*float64)(unsafe.Add(a, uint32(E)))
	F = U + base.I32_trunc_sat_f64_u(dd)
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	if bm == bl {
		goto X
	}
	bn = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bn != 0 {
		goto Y
	}
X:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aA
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aA
e:
	aC = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aD
	*(*int64)(unsafe.Add(a, uint32(c))) = aD
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aC
	Fn1169(m, q, c)
	a = m.M
r:
	m.G0 = c + 48
	aE = *(*int64)(unsafe.Add(a, uint32(b)+736))
	if 1 < uint64(aE+-1) {
		goto N
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+728))
	a7 = float64(0)
	if base.F64_gt(a6, a7)|base.F64_lt(a6, a7) == 1 {
		goto o
	}
	goto h
u:
	t = base.I32_trunc_sat_f64_u(s)
	l = base.I32_wrap_i64(ay)
	bf = base.B2i32(l != 1)
	if l != 1 {
		goto Z
	}
	if t == 31 {
		goto b
	}
Z:
	if l != 1 {
		goto aa
	}
	if t == 13 {
		goto b
	}
aa:
	bg = base.B2i32(l != 1)
	if l != 1 {
		goto ab
	}
	if t == 19 {
		goto b
	}
ab:
	if l != 1 {
		goto l
	}
	if t != 22 {
		goto l
	}
	goto k
V:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	bp = *(*int32)(unsafe.Add(a, _consts[2]))
	de = *(*float64)(unsafe.Add(a, uint32(E)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+base.I32_trunc_sat_f64_u(de))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[41]))))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(int32(uint32(br)>>4) & 1)
	goto r
W:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	goto r
Y:
	bo = *(*int32)(unsafe.Add(a, uint32(F)+4))
	j = *(*int64)(unsafe.Add(a, uint32(U+bo)))
	if j == 0 {
		aB = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = aB
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = aB
		goto e
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
		goto e
	}
	if j&4398046511104 != 0 {
		Fn2543(m, c+32, j)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto e
O:
	a8 = float64(0)
	goto P
Q:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	bz = *(*int32)(unsafe.Add(a, _consts[2]))
	dh = *(*float64)(unsafe.Add(a, uint32(G)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+base.I32_trunc_sat_f64_u(dh))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[41]))))
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(int32(uint32(bB)>>4) & 1)
	goto p
R:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	goto p
T:
	by = *(*int32)(unsafe.Add(a, uint32(H)+4))
	k = *(*int64)(unsafe.Add(a, uint32(Y+by)))
	if k == 0 {
		aH = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = aH
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aH
		goto d
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = k
		goto d
	}
	if k&4398046511104 != 0 {
		Fn2543(m, d+32, k)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto d
q:
	Z = b + 848
	bD = 4
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[19]))))
	I = aa * 12
	u = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[20])))
	bE = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[21])))
	if uint32(bE) <= uint32(u) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[20]))) = u + ab
	bF = *(*int32)(unsafe.Add(a, _consts[22]))
	bG = 7
	*(*uint8)(unsafe.Add(a, uint32(bF+int32(uint32(u)>>4)))) = uint8(bG)
	v = u
ad:
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_convert_i32_u(v)
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[2]))
	w = bJ + v
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(bD)
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(bI)
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = 65536
	ac = v + 16
	ad = 2147483647
	if uint32(ac) < uint32(ad) {
		goto ae
	}
	ae = ad
af:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ae
	cB = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cC
	Fn2673(m, b+832, b+112, 328, 1216952)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cG
	Fn1275(m, b+768, b+96, b+80)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = -2251799813685248
	aL = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	cH = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
	Fn1764(m, b+816, b+64, b+48, b+32, 0, b+744)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if bN == 0 {
		goto I
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b))) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cM
	Fn1576(m, b+800, b+16, 87736, b, 1217024, 1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+808))
	di = *(*float64)(unsafe.Add(a, uint32(b)+800))
	p = di
	o = cN
	goto c
U:
	if aK == 0 {
		goto i
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cA
	bC = Fn2548(m, b+128)
	a = m.M
	if bC == 0 {
		goto i
	}
	goto q
ac:
	bH = Fn2564(m, ab, 7)
	a = m.M
	v = bH
	goto ad
ae:
	ae = ac
	goto af
J:
	bU = Fn2564(m, ah, 7)
	a = m.M
	y = bU
	goto K
L:
	ak = ai
	goto M
v:
	ca = Fn2564(m, an, al)
	a = m.M
	n = ca
	goto w
f:
	C = aR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto m
x:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto f
	}
ag:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto s
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto s
	}
	ar = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
ah:
	C = base.I64_extend_i32_u(ar) | -2212217395085312
	goto m
y:
	aU = 9221120237041090560
	goto z
s:
	cb = 0
	ap = Fn2542(m, cb, 4)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, _consts[2]))
	L = ap + cc
	aV = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(L))) = base.F64_lt(g, float64(0))
	if uint64(aV) < 4294967296 {
		goto ai
	}
	aq = 2
aj:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aq
	ar = ap
	goto ah
ai:
	aq = 1
	goto aj
A:
	aW = -2243003720663040
	goto B
g:
	D = aX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto n
C:
	if base.F64_ge(h, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto g
	}
ak:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto t
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto t
	}
	aw = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
al:
	D = base.I64_extend_i32_u(aw) | -2212217395085312
	goto n
D:
	a0 = 9221120237041090560
	goto E
t:
	cf = 0
	au = Fn2542(m, cf, 4)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, _consts[2]))
	N = au + cg
	a1 = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(N))) = base.F64_lt(h, float64(0))
	if uint64(a1) < 4294967296 {
		goto am
	}
	av = 2
an:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = av
	aw = au
	goto al
am:
	av = 1
	goto an
F:
	a2 = -2243003720663040
	goto G
}
func Fn395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aH, b, aI, aJ, aK, A, B, q, k, aL, aM, aN, aO, c, aP, l int32
	var C, D, aQ, E, aR, F, G, aS, d, aT, H, aU, I, J, aV, aW int32
	var aX, K, aY, L, N, aZ, a0, a1, O, a2, P, Q, a3, a4, a5, R int32
	var a6, S, T, a7, a8, a9, U, V, ba, W, X, Y, bb, Z, i, bc int32
	var bd, be, bf, aa, bg, bh, bi, bj, bk, ab, bl, bm, bn, bo, bp, bq int32
	var br, ac, bs, ad, bt, ae, af, bu, bv, bw, n, bx, by, ag, bz, ah int32
	var bA, bB int32
	var e, ai, aj, bC, bD, o, bE, bF, ak, bG, bH, j, bI, bJ, bK, bL int64
	var bM, bN, r, bO, bP, bQ, al, bR, bS, am, an, s, bT, bU, bV, bW int64
	var bX, bY, bZ, b0, b1, ao, b2, b3, b4, b5, ap, b6, b7, aq, ar, t int64
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, u, cj, ck, cl, as int64
	var cm, cn, at, au, co, cp, cq, cr, cs, ct, cu, av, aw, f, cv, ax int64
	var cw, v, cx, ay, cy, g, az, w, aA, cz, h, aB, x, aC, y, z float64
	var aD, cA, aE, aF, cB, aG, p, cC float64
	_, _ = bb, bc
	aH = m.G0
	b = aH - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aI-(b+448)) < 131073 {
		goto m
	}
	Fn946(m, b+448)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
m:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	A = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[19]))))
	q = A * 12
	k = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[20])))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[21])))
	if uint32(aL) <= uint32(k) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[20]))) = k + B
	aM = *(*int32)(unsafe.Add(a, _consts[22]))
	aN = 37
	*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(k)>>4)))) = uint8(aN)
	c = k
r:
	aP = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aP+c))) = l1
	l = c + 32
	C = 0
s:
	D = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[2]))
	E = aQ + l
	*(*uint8)(unsafe.Add(a, uint32(E+-16))) = uint8(D)
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(E+-24))) = ai
	aR = *(*int32)(unsafe.Add(a, _consts[2]))
	F = aR + l
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(F+-8))) = ai
	G = C + 2
	if 4 != G {
		l = l + 32
		C = G
		goto s
	}
	aS = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aS+c)+4)) = 4
	d = aK + c
	cw = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = cw
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(aj)
	if uint32(base.I32_wrap_i64(aj)) < 3 {
		goto f
	}
	aT = 0
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	if H == aT {
		goto f
	}
	if uint32(c) < uint32(H) {
		goto t
	}
	aU = *(*int32)(unsafe.Add(a, _consts[6]))
	I = int32(uint32(c) >> 5)
	J = aU + I&134217472 + I&224
	bC = *(*int64)(unsafe.Add(a, uint32(J)))
	bD = *(*int64)(unsafe.Add(a, uint32(J)+16))
	if bC&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bD^-1) == 0 {
		goto f
	}
t:
	aV = *(*int32)(unsafe.Add(a, _consts[7]))
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(aV+int32(uint32(c)>>9)))) = uint8(aW)
f:
	v = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = v
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto g
	}
	aX = 0
	K = *(*int32)(unsafe.Add(a, _consts[5]))
	if K == aX {
		goto g
	}
	if uint32(c) < uint32(K) {
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, _consts[6]))
	L = int32(uint32(c) >> 5)
	N = aY + L&134217472 + L&224
	bE = *(*int64)(unsafe.Add(a, uint32(N)))
	bF = *(*int64)(unsafe.Add(a, uint32(N)+16))
	if bE&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bF^-1) == 0 {
		goto g
	}
u:
	aZ = *(*int32)(unsafe.Add(a, _consts[7]))
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(aZ+int32(uint32(c)>>9)))) = uint8(a0)
g:
	cx = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = cx
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(ak)
	if uint32(base.I32_wrap_i64(ak)) < 3 {
		goto h
	}
	a1 = 0
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	if O == a1 {
		goto h
	}
	if uint32(c) < uint32(O) {
		goto v
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[6]))
	P = int32(uint32(c) >> 5)
	Q = a2 + P&134217472 + P&224
	bG = *(*int64)(unsafe.Add(a, uint32(Q)))
	bH = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	if bG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bH^-1) == 0 {
		goto h
	}
v:
	a3 = *(*int32)(unsafe.Add(a, _consts[7]))
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(a3+int32(uint32(c)>>9)))) = uint8(a4)
h:
	j = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(j)
	ay = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = ay
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto i
	}
	a5 = 0
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	if R == a5 {
		goto i
	}
	if uint32(c) < uint32(R) {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[6]))
	S = int32(uint32(c) >> 5)
	T = a6 + S&134217472 + S&224
	bI = *(*int64)(unsafe.Add(a, uint32(T)))
	bJ = *(*int64)(unsafe.Add(a, uint32(T)+16))
	if bI&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bJ^-1) == 0 {
		goto i
	}
w:
	a7 = *(*int32)(unsafe.Add(a, _consts[7]))
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(a7+int32(uint32(c)>>9)))) = uint8(a8)
i:
	if o == 1 {
		g = v
		goto x
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bL
	Fn1125(m, b+368, b+320)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+368))
	g = cy
x:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto y
	}
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
z:
	if V&1 != 0 {
		goto c
	}
	if o == 1 {
		h = v
		goto A
	}
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bN
	Fn1125(m, b+368, b+304)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+368))
	h = cz
A:
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
C:
	if X&2 != 0 {
		goto c
	}
	Y = base.I32_trunc_sat_f64_u(ay)
	bb = base.B2i32(j&4294967295 != 7)
	if j&4294967295 != 7 {
		goto D
	}
	if Y == 0 {
		goto c
	}
D:
	if j&4294967295 != 7 {
		goto E
	}
	if Y == 0 {
		goto d
	}
E:
	y = *(*float64)(unsafe.Add(a, uint32(l6)))
	Z = base.I32_trunc_sat_f64_u(y)
	r = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	i = base.I32_wrap_i64(r)
	bc = base.B2i32(i&-129 == 67)
n:
	bO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bP
	Fn2673(m, b+416, b+288, 87664, 1159208)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bQ
	al = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = al
	if al != 1 {
		goto j
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.F64_ne(z, float64(3))&base.F64_ne(z, float64(4)) != 0 {
		goto j
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bS
	Fn2673(m, b+368, b+272, 87736, 1159280)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	Fn2673(m, b+384, b+256, 71480, 1159352)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	bT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bT
	aD = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if s != 1 {
		goto F
	}
	if r != 1 {
		goto e
	}
	if base.F64_eq(aD, y) != 0 {
		goto c
	}
e:
	if base.F64_ne(z, float64(4)) != 0 {
		goto k
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bZ
	Fn2673(m, b+368, b+208, 4488, 1159424)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b1
G:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ao
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b2
	if base.I32_wrap_i64(ao) != 7 {
		goto H
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.I32_trunc_sat_f64_u(cA) == 0 {
		goto k
	}
H:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b4
	Fn2673(m, b+368, b+192, 87664, 1159496)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b5
	ap = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ap
	if ap != 1 {
		goto b
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_ne(aE, float64(3))&base.F64_ne(aE, float64(4)) != 0 {
		goto b
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b7
	Fn2673(m, b+368, b+176, 87736, 1159568)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	Fn2673(m, b+368, b+160, 71480, 1159640)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b8
	aF = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if t != 1 {
		goto I
	}
	if r != 1 {
		goto b
	}
	if base.F64_ne(aF, y) != 0 {
		goto b
	}
d:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	m.G0 = b + 2496
	return
a:
	return
q:
	aO = Fn2564(m, B, 37)
	a = m.M
	c = aO
	goto r
y:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		U = 0
		goto J
	}
	az = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), az)), g)
	if base.F64_lt(w, float64(0)) != 0 {
		goto K
	}
	aA = w
L:
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aA))
J:
	V = U
	goto z
K:
	aA = base.F64_add(w, az)
	goto L
c:
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = Fn2542(m, bx, 6)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = ag + bz
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ah))) = by + 691
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(ag)
	aw = 6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aw
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	cv = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cv
	Fn23(m, b+368, bA, b+32, b+16, b)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto d
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		W = 0
		goto M
	}
	aB = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aB)), h)
	if base.F64_lt(x, float64(0)) != 0 {
		goto N
	}
	aC = x
O:
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aC))
M:
	X = W
	goto C
N:
	aC = base.F64_add(x, aB)
	goto O
l:
	cu = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = cu
	av = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = av
	if base.I32_wrap_i64(av) != 7 {
		goto n
	}
	cC = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(cC) != 0 {
		goto n
	}
	goto d
j:
	cq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cr
	Fn2673(m, b+368, b+48, 4488, 1159928)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ct
	n = b + 416
	goto l
F:
	aa = base.I32_wrap_i64(s)
	if aa&-129 != 67 {
		goto P
	}
	if i&-129 == 67 {
		goto Q
	}
P:
	if aa != i {
		goto e
	}
	if base.I32_trunc_sat_f64_u(aD) != Z {
		goto e
	}
	goto c
Q:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bX
	bg = Fn2655(m, b+240, b+224)
	a = m.M
	if bg != 0 {
		goto c
	}
	goto e
k:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if bn != 7 {
		goto R
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.I32_trunc_sat_f64_u(cB) == 0 {
		goto j
	}
R:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	ch = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ci
	Fn381(m, b+432, bo, b+96)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+432))
	u = int64(*(*uint32)(unsafe.Add(a, uint32(b)+440)))
	if u != 7 {
		goto S
	}
	if base.I32_trunc_sat_f64_u(aG) == 0 {
		goto d
	}
S:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ck
	Fn2673(m, b+368, b+80, 87664, 1159784)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cl
	as = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = as
	if as != 1 {
		goto T
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_ne(p, float64(5))&base.F64_ne(p, float64(6))&base.F64_ne(p, float64(26))&base.F64_ne(p, float64(27)) == 0 {
		goto o
	}
T:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cn
	Fn2673(m, b+368, b+64, 91632, 1159856)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = at
	goto k
b:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ce
	Fn2673(m, b+368, b+112, 4488, 1159712)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cg
	goto G
I:
	ab = base.I32_wrap_i64(t)
	if ab&-129 != 67 {
		goto U
	}
	if i&-129 == 67 {
		goto V
	}
U:
	if ab != i {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aF) != Z {
		goto b
	}
	goto d
V:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cc
	bl = Fn2655(m, b+144, b+128)
	a = m.M
	if bl != 0 {
		goto d
	}
	goto b
o:
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aG
	ac = b + 432
	if uint32(base.I32_wrap_i64(u)) < 3 {
		n = ac
		goto l
	}
	bs = 0
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	if ad == bs {
		goto p
	}
	if uint32(c) < uint32(ad) {
		goto W
	}
	bt = *(*int32)(unsafe.Add(a, _consts[6]))
	ae = int32(uint32(c) >> 5)
	af = bt + ae&134217472 + ae&224
	co = *(*int64)(unsafe.Add(a, uint32(af)))
	cp = *(*int64)(unsafe.Add(a, uint32(af)+16))
	if co&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(cp^-1) == 0 {
		goto p
	}
W:
	bu = *(*int32)(unsafe.Add(a, _consts[7]))
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(bu+int32(uint32(c)>>9)))) = uint8(bv)
p:
	n = ac
	goto l
	goto o
}
func Fn511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var j, ah, b, E, n, o, t, u, v, w, F, ai, aj, ak, c, p int32
	var k, l, al, am, an, x, y, ao, ap, G, H, aq, ar, I, z, A int32
	var q, J, as, at, K, au, L, av, N, O, d, e, f, h, i, g int32
	var B, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, P, Q int32
	var C, R, S, aJ, D, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var r, T, aS, aT, aU, U, V, W, aV, aW, aX, aY, X, aZ, Y, Z int64
	var aa, ab, ac, a0, a1, a2, a3, s, ad, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, bd, be, ae, bf, bg, bh, bi, bj, bk, af, bl, bm, bn, bo int64
	var bp, bq, br, bs, bt, ag int64
	var bu, bv, bw, bx, by, bz, bA float64
	_, _, _, _, _ = ap, ar, as, az, aB
	j = 0
	ah = m.G0
	b = ah - 2608
	m.G0 = b
	E = -1
	n = j
	o = j
	t = j
	u = j
	v = j
	w = j
	F = j
h:
	if E == 1 {
		d = n
		e = o
		f = t
		h = u
		i = v
		g = w
		B = F
		goto c
	}
	if 33030144 <= uint32(b+528) {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ai-(b+528)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = w
	Fn946(m, b+528)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = r
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	c = ak + l1
	T = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	bu = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	p = b + 504
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = p
	k = c + 2752
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = k
	l = c + 2744
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = T
	aS = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aS
	Fn2673(m, b+480, b+264, 67952, 1180664)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aU
	U = int64(*(*uint8)(unsafe.Add(a, uint32(k))))
	bv = *(*float64)(unsafe.Add(a, uint32(l)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = U
	if U != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = c
	Fn2562(m, 42, 67664)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aR == 0 {
		goto k
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
l:
	m.G0 = b + 2608
	return
a:
	aI = int32(m.ExcTag)
	br = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aI == 0 {
		goto m
	}
	m.ExcPending = 1
n:
	return
c:
	if B != 0 {
		goto o
	}
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*int64)(unsafe.Add(a, uint32(f))) = aa
	bx = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bx
	if aa != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = g
	Fn2562(m, 42, 67664)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
i:
	V = 7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = V
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = c
	aV = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	Fn1576(m, b+416, b+248, 67952, b+232, 1180736, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = c
	X = int64(*(*uint8)(unsafe.Add(a, uint32(c)+672)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = X
	bw = *(*float64)(unsafe.Add(a, uint32(c)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = l
	x = c + 672
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = x
	y = c + 664
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aZ
	Fn2673(m, b+384, b+216, 71208, 1180808)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = 0
	G = *(*int32)(unsafe.Add(a, _consts[33]))
	H = G + 1
	*(*int32)(unsafe.Add(a, _consts[33])) = H
	Y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Y
	aq = *(*int32)(unsafe.Add(a, _consts[34]))
	if G < aq {
		L = H
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = c
	ar = 0
	I = *(*int32)(unsafe.Add(a, _consts[33]))
	z = *(*int32)(unsafe.Add(a, _consts[34]))
	if I <= z {
		J = z
		goto q
	}
	A = z
r:
	if A != 0 {
		goto s
	}
	q = 8
t:
	if q < I {
		A = q
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = q
	J = q
q:
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[35]))
	K = Fn942(m, at, J*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[35])) = K
	if K != 0 {
		goto u
	}
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	av = *(*int32)(unsafe.Add(a, _consts[35]))
	N = av + L*164 + -164
	O = b + 284
	if O == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	d = y
	e = x
	f = p
	h = k
	i = l
	g = c
	B = 0
	goto c
u:
	au = *(*int32)(unsafe.Add(a, _consts[33]))
	L = au
	goto e
s:
	q = A << 1
	goto t
v:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*int64)(unsafe.Add(a, uint32(f))) = ae
	bz = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bz
	if ae != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = g
	Fn2562(m, 42, 67664)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
o:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = aC + -1
	bd = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bd
	be = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = be
	goto f
p:
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ab
	ac = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = g
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	Fn1576(m, b+368, b+200, 71208, b+184, 1180880, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a3
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[43]))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ad
	by = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	Fn2501(m, b+320, b+168, b+152, b+136, b+120, b+104, b+88)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = aA + -1
	goto f
w:
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = g
	bf = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	Fn1576(m, b+304, b+72, 71208, b+56, 1180952, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bk
	af = int64(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = af
	bA = *(*float64)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bA
	if af != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = g
	Fn2562(m, 42, 67664)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = g
	bl = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	Fn1576(m, b+288, b+40, 67952, b+24, 1181024, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if B == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = g
	bp = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bq
	Fn2560(m, b+8)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
m:
	P = int32(br)
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(P+4)))
	C = *(*int32)(unsafe.Add(a, uint32(P)))
	R = b + 284
	S = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if S == 0 {
		goto g
	}
	if R == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if aJ == R {
		goto y
	}
	D = 0
z:
	if D != 0 {
		aK = *(*int32)(unsafe.Add(a, uint32(b)+2604))
		aL = *(*int32)(unsafe.Add(a, uint32(b)+2600))
		aM = *(*int32)(unsafe.Add(a, uint32(b)+2596))
		aN = *(*int32)(unsafe.Add(a, uint32(b)+2592))
		aO = *(*int32)(unsafe.Add(a, uint32(b)+2588))
		aP = *(*int32)(unsafe.Add(a, uint32(b)+2584))
		E = D
		n = aO
		o = aP
		t = aN
		u = aM
		v = aL
		w = aK
		F = Q
		goto h
	}
	Fn21(m, C, Q)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	D = S
	goto z
k:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto l
}
func Fn691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, b, R, S, o, j, k, v, w, T, U, V, W, l, X, Y int32
	var Z, aa, ab, x, f, y, p, ac, ad, ae, z, af, ag, ah, ai, A int32
	var g, aj, ak, al, B, am, an, ao, ap, aq, ar int32
	var d, q, as, at, C, D, au, av, aw, ax, ay, az, E, aA, aB, aC int64
	var aD, aE, aF, h, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, aV, F, G, aW, H, aX, aY, aZ, a0, a1, i, a2, r int64
	var I, a3, a4, s, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	var bh, bi, bj, bk, n, bl, bm, bn, bo, bp, bq, J, br, bs int64
	var bt, c, K, L, bu, bv, bw, bx, by, N, bz, t, u, O, P, e float64
	_ = X
	Q = m.G0
	b = Q - 2640
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(R-(b+560)) < 131073 {
		goto i
	}
	Fn946(m, b+560)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
i:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	bt = *(*float64)(unsafe.Add(a, uint32(l3)))
	o = base.I32_trunc_sat_f64_u(bt)
	q = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if q != 7 {
		goto j
	}
	if o != 0 {
		goto j
	}
	e = float64(0)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 2640
	return
a:
	return
j:
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = j + o
	v = j + l1
	w = base.I32_wrap_i64(q)
	c = float64(0)
q:
	if q != 72 {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	L = base.F64_convert_i32_u(T)
s:
	if base.F64_lt(c, L) == 0 {
		e = float64(1)
		goto b
	}
t:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	X = base.B2i32(l != 72)
	if l != 72 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
	bu = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = *(*int32)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(bu))))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(Y)
v:
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = c
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = E
	aA = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if aA != E {
		goto w
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.F64_lt(c, bv) != 0 {
		goto k
	}
	e = float64(1)
	goto b
x:
	au = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ax
	V = Fn2667(m, b+368, b+352)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == -1 {
		goto t
	}
	e = float64(1)
	goto b
r:
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = at
	Fn1736(m, b+2624, b+384)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	C = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = K
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = D
	if C != D {
		goto x
	}
	L = K
	goto s
u:
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = az
	Fn1736(m, b+544, b+336)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto v
k:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = c
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(v)+1456)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aF
	bw = *(*float64)(unsafe.Add(a, uint32(v)+1448))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bw
	if l != 72 {
		goto y
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto l
	}
	f = base.I32_trunc_sat_f64_u(c)
z:
	if 2147483646 < uint32(f) {
		goto m
	}
	if base.F64_ne(c, base.F64_convert_i32_u(f)) != 0 {
		goto m
	}
	bx = *(*float64)(unsafe.Add(a, uint32(l2)))
	y = base.I32_trunc_sat_f64_u(bx)
	p = j + y
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(ac) <= uint32(f) {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(ad) <= uint32(f) {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = *(*int64)(unsafe.Add(a, uint32(j+ae+f<<3)))
	if h == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(h) {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = h
e:
	G = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = G
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aW
	if base.I32_wrap_i64(G) != 0 {
		goto B
	}
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(y)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	aX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	Fn1554(m, b+496, b+192, f)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
B:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aZ
f:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = c
	if w != 72 {
		goto C
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto n
	}
	g = base.I32_trunc_sat_f64_u(c)
D:
	if 2147483646 < uint32(g) {
		goto o
	}
	if base.F64_ne(c, base.F64_convert_i32_u(g)) != 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(aj) <= uint32(g) {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(ak) <= uint32(g) {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+4))
	i = *(*int64)(unsafe.Add(a, uint32(j+al+g<<3)))
	if i == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(i) {
		goto E
	}
	t = base.F64_reinterpret_i64(i)
	s = 1
p:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = t
g:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = n
	bl = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	bn = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bq
	Fn1735(m, b+416, b+64, b+48, b+32, b+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(J+-1) {
		goto F
	}
	u = float64(0)
	O = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_gt(O, u)|base.F64_lt(O, u) == 1 {
		goto h
	}
	e = u
	goto b
w:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aE
	aa = Fn2667(m, b+320, b+304)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == -1 {
		goto k
	}
	e = float64(1)
	goto b
d:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = F
	goto e
y:
	if l&-129 != 67 {
		goto G
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aN
	Fn1070(m, b+2624, b+256, b+240)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aP
	goto f
l:
	if base.F64_gt(c, float64(0)) != 0 {
		goto H
	}
	x = 0
I:
	f = x
	goto z
H:
	x = -1
	goto I
m:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aJ
	Fn1729(m, b+512, b+224, b+208)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto f
A:
	if h&4398046511104 != 0 {
		z = b + 2624
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto e
G:
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aT
	Fn1729(m, b+2624, b+288, b+272)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aV
	goto f
C:
	if w&-129 != 67 {
		goto J
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bc
	Fn1070(m, b+2624, b+144, b+128)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = be
	goto g
n:
	if base.F64_gt(c, float64(0)) != 0 {
		goto K
	}
	A = 0
L:
	g = A
	goto D
K:
	A = -1
	goto L
o:
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	Fn1729(m, b+464, b+112, b+96)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto g
c:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(o)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	Fn1554(m, b+2624, b+80, g)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	bz = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	t = bz
	s = a4
	goto p
E:
	if i&4398046511104 == 0 {
		goto M
	}
	B = b + 2624
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	by = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	N = by
	r = a2
N:
	if base.I32_wrap_i64(r) != 0 {
		t = N
		s = r
		goto p
	}
	goto c
M:
	N = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	r = int64(uint64(i)>>43) & 255
	goto N
J:
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bi
	Fn1729(m, b+2624, b+176, b+160)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bk
	goto g
h:
	c = base.F64_add(c, float64(1))
	goto q
F:
	P = float64(0)
	if J == 0 {
		e = P
		goto b
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = bs
	ar = Fn2548(m, b)
	a = m.M
	if ar == 0 {
		e = P
		goto b
	}
	goto h
	goto h
}
func Fn726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bf, b, bg, bh, bi, v, k, bj, bk, N, bl, bm, O, bn, w, P int32
	var Q, bo, R, bp, x, S, T, bq, br, U, bs, bt, V, bu, y, W int32
	var X, bv, Y, bw, z, Z, aa, bx, by, ab, ac, ad, A, p, bz, bA int32
	var bB, l, n, ae, bC, af, bD, B, ag, ah, bE, bF, ai, aj, bG, ak int32
	var bH, C, al, am, bI, an, bJ, bK, bL, bM, bN, ao, ap, D, q, bO int32
	var bP, bQ, bR, o, aq, bS, r, ar, as, bT, at, bU, E, au, av, bV int32
	var aw, bW, F, G, H, bX int32
	var c, ax, ay, bY, bZ, az, b0, b1, b2, b3, b4, b5, b6, b7, aA, aB int64
	var aC, aD, aE, I, aF, aG, aH, aI, J, b8, b9, ca, cb, cc, cd, ce int64
	var cf, cg, ch, aJ, aK, aL, aM, aN, K, aO, aP, aQ, aR, L, ci, cj int64
	var ck, cl, cm, cn, co, cp, cq, cr, cs, aS, aT, aU, aV, aW, s, aX int64
	var ct, cu, aY, aZ, a0, a1, a2, t, a3, a4, a5, a6, cv, cw, cx, cy int64
	var cz, cA, cB, cC, cD, cE, cF, a7, a8, a9, ba, bb, u, bc, cG, cH int64
	var cI, cJ, cK, cL, cM, cN int64
	var cO, bd, be, d, e, f, g, cP, h, i, j, cQ float64
	bf = m.G0
	b = bf - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bg-(b+704)) < 131073 {
		goto g
	}
	Fn946(m, b+704)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
g:
	c = 0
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
	ax = 2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	Fn698(m, b+688, l1, b+368)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(l1)
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	k = v + l1
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(k)+3200)))
	cO = *(*float64)(unsafe.Add(a, uint32(k)+3192))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ay
	if ay != 6 {
		goto y
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bZ
	Fn1552(m, b+544, b+272)
	a = m.M
	az = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(az+-1) {
		goto z
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+544))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) == 1 {
		goto h
	}
i:
	co = int64(*(*uint8)(unsafe.Add(a, uint32(k)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = co
	cP = *(*float64)(unsafe.Add(a, uint32(k)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cP
	cp = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cq
	Fn2673(m, b+592, b+160, 88696, 1263752)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	ac = 72
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[19]))))
	A = ab * 12
	p = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[20])))
	bz = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[21])))
	if uint32(bz) <= uint32(p) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[20]))) = p + ad
	bA = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(bA+int32(uint32(p)>>4)))) = uint8(ac)
	l = p
B:
	n = v + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + 16
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	cr = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cs
	ae = b + 144
	h = *(*float64)(unsafe.Add(a, uint32(ae)))
	aS = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	aT = aS + -1
	if 3 < uint64(aT) {
		goto b
	}
	switch base.I32_wrap_i64(aT) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto C
	}
	aU = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aU) {
		goto D
	}
	aV = aU
E:
	s = aV
j:
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = bF + l
	*(*int32)(unsafe.Add(a, uint32(ai))) = 1
	if s == 0 {
		goto F
	}
	aX = s
G:
	*(*int64)(unsafe.Add(a, uint32(ai+bE)+16)) = aX
	ct = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cu
	aj = b + 128
	i = *(*float64)(unsafe.Add(a, uint32(aj)))
	aY = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	aZ = aY + -1
	if 3 < uint64(aZ) {
		goto c
	}
	switch base.I32_wrap_i64(aZ) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto H
	}
	a0 = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(a0) {
		goto I
	}
	a1 = a0
J:
	t = a1
k:
	bI = *(*int32)(unsafe.Add(a, _consts[2]))
	an = bI + l
	*(*int32)(unsafe.Add(a, uint32(an))) = 2
	if t == 0 {
		goto K
	}
	a3 = t
L:
	*(*int64)(unsafe.Add(a, uint32(an+8)+16)) = a3
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = -2234207627640832
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = -2234207627640831
	*(*int32)(unsafe.Add(a, uint32(n))) = 4
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a4
	*(*float64)(unsafe.Add(a, uint32(b)+440)) = base.F64_convert_i32_u(l)
	a5 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a5
	a6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a6
	cv = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a4
	cx = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cx
	Fn1265(m, b+624, b+112, b+96, b+80)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
M:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cz
N:
	Fn692(m, b+672, l1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if bL == 0 {
		goto O
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cD
	Fn1576(m, b+656, b+64, 87816, b+48, 1263824, 1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = 2
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[19]))))
	D = ao * 12
	q = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[20])))
	bO = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[21])))
	if uint32(bO) <= uint32(q) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[20]))) = q + ap
	bP = *(*int32)(unsafe.Add(a, _consts[22]))
	bQ = 72
	*(*uint8)(unsafe.Add(a, uint32(bP+int32(uint32(q)>>4)))) = uint8(bQ)
	o = q
Q:
	aq = 0
	bS = *(*int32)(unsafe.Add(a, _consts[2]))
	r = bS + o
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = o + 16
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	ar = v + o
	*(*int32)(unsafe.Add(a, uint32(ar))) = 1
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = -2234207627640832
	cE = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cF
	as = b + 32
	j = *(*float64)(unsafe.Add(a, uint32(as)))
	a7 = *(*int64)(unsafe.Add(a, uint32(as)+8))
	a8 = a7 + -1
	if 3 < uint64(a8) {
		goto d
	}
	switch base.I32_wrap_i64(a8) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto R
	}
	a9 = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(a9) {
		goto S
	}
	ba = a9
T:
	u = ba
l:
	bV = *(*int32)(unsafe.Add(a, _consts[2]))
	aw = bV + o
	*(*int32)(unsafe.Add(a, uint32(aw))) = 2
	if u == 0 {
		goto U
	}
	bc = u
V:
	*(*int64)(unsafe.Add(a, uint32(aw+8)+16)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(o)
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bW == 0 {
		goto W
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cJ
	F = b + 16
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if G < 6 {
		goto m
	}
	if G&2147483519 == 67 {
		goto m
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(F)))
	if base.B2i32(G != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cQ) != 0) != 0 {
		H = F
		goto X
	}
m:
	H = b
X:
	cK = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cL
Y:
	m.G0 = b + 2752
	return
a:
	return
y:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cf
	Fn2673(m, b+576, b+352, 69440, 1476728)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(k)+2728))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2736)))
	cg = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ch
	Fn2673(m, b+528, b+336, 88696, 1476800)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = -2190227162529792
	aK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	g = *(*float64)(unsafe.Add(a, uint32(b)+528))
	switch U + -1 {
	case 0:
		goto Z
	default:
	case 3:
		goto aa
	}
ab:
	K = base.I64_extend_i32_u(U)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
n:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = K
	aO = aK + -1
	if 3 < uint64(aO) {
		goto e
	}
	switch base.I32_wrap_i64(aO) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto ac
	}
	aP = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aP) {
		goto ad
	}
	aQ = aP
ae:
	L = aQ
o:
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = -2234207627640832
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = -2234207627640831
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = L
	ci = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cn
	Fn1764(m, b+640, b+320, b+304, b+288, 5, b+384)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto N
h:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b3
	Fn2673(m, b+608, b+240, 69440, 1263608)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b5
	d = *(*float64)(unsafe.Add(a, uint32(k)+2728))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2736)))
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b7
	Fn2673(m, b+528, b+224, 88696, 1263680)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = -2190227162529792
	aB = *(*int64)(unsafe.Add(a, uint32(b)+536))
	e = *(*float64)(unsafe.Add(a, uint32(b)+528))
	switch N + -1 {
	case 0:
		goto af
	default:
	case 3:
		goto ag
	}
ah:
	I = base.I64_extend_i32_u(N)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
p:
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = I
	aF = aB + -1
	if 3 < uint64(aF) {
		goto f
	}
	switch base.I32_wrap_i64(aF) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto ai
	}
	aG = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aG) {
		goto aj
	}
	aH = aG
ak:
	J = aH
q:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = -2234207627640832
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = -2234207627640831
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = J
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cd
	Fn1764(m, b+624, b+208, b+192, b+176, 5, b+472)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto M
z:
	if az == 0 {
		goto i
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b1
	bj = Fn2548(m, b+256)
	a = m.M
	if bj == 0 {
		goto i
	}
	goto h
ag:
	if base.F64_ge(d, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto ah
	}
al:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto r
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto r
	}
	Q = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
am:
	I = base.I64_extend_i32_u(Q) | -2212217395085312
	goto p
af:
	aC = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(aC) {
		goto an
	}
	aD = aC
ao:
	I = aD
	goto p
an:
	aD = 9221120237041090560
	goto ao
r:
	bm = 0
	O = Fn2542(m, bm, 4)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, _consts[2]))
	w = O + bn
	aE = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(w))) = base.F64_lt(d, float64(0))
	if uint64(aE) < 4294967296 {
		goto ap
	}
	P = 2
aq:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = P
	Q = O
	goto am
ap:
	P = 1
	goto aq
f:
	J = aB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto q
ai:
	if base.F64_ge(e, float64(0)) == 0 {
		goto ar
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto f
	}
ar:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto s
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto s
	}
	T = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
as:
	J = base.I64_extend_i32_u(T) | -2212217395085312
	goto q
aj:
	aH = 9221120237041090560
	goto ak
s:
	bo = 0
	R = Fn2542(m, bo, 4)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, _consts[2]))
	x = R + bp
	aI = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(x))) = base.F64_lt(e, float64(0))
	if uint64(aI) < 4294967296 {
		goto at
	}
	S = 2
au:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = S
	T = R
	goto as
at:
	S = 1
	goto au
aa:
	if base.F64_ge(f, float64(0)) == 0 {
		goto av
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto ab
	}
av:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto t
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto t
	}
	X = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
aw:
	K = base.I64_extend_i32_u(X) | -2212217395085312
	goto n
Z:
	aL = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aL) {
		goto ax
	}
	aM = aL
ay:
	K = aM
	goto n
ax:
	aM = 9221120237041090560
	goto ay
t:
	bt = 0
	V = Fn2542(m, bt, 4)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, _consts[2]))
	y = V + bu
	aN = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(y))) = base.F64_lt(f, float64(0))
	if uint64(aN) < 4294967296 {
		goto az
	}
	W = 2
aA:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = W
	X = V
	goto aw
az:
	W = 1
	goto aA
e:
	L = aK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto o
ac:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aB
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto e
	}
aB:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto u
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto u
	}
	aa = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
aC:
	L = base.I64_extend_i32_u(aa) | -2212217395085312
	goto o
ad:
	aQ = 9221120237041090560
	goto ae
u:
	bv = 0
	Y = Fn2542(m, bv, 4)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, _consts[2]))
	z = Y + bw
	aR = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(z))) = base.F64_lt(g, float64(0))
	if uint64(aR) < 4294967296 {
		goto aD
	}
	Z = 2
aE:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = Z
	aa = Y
	goto aC
aD:
	Z = 1
	goto aE
A:
	bB = Fn2564(m, ad, ac)
	a = m.M
	l = bB
	goto B
b:
	s = aS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto j
C:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aF
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
aF:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto v
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto v
	}
	ah = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
aG:
	s = base.I64_extend_i32_u(ah) | -2212217395085312
	goto j
D:
	aV = 9221120237041090560
	goto E
v:
	bC = 0
	af = Fn2542(m, bC, 4)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, _consts[2]))
	B = af + bD
	aW = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(B))) = base.F64_lt(h, float64(0))
	if uint64(aW) < 4294967296 {
		goto aH
	}
	ag = 2
aI:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ag
	ah = af
	goto aG
aH:
	ag = 1
	goto aI
F:
	aX = -2243003720663040
	goto G
c:
	t = aY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto k
H:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aJ
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto c
	}
aJ:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto w
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto w
	}
	am = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
aK:
	t = base.I64_extend_i32_u(am) | -2212217395085312
	goto k
I:
	a1 = 9221120237041090560
	goto J
w:
	bG = 0
	ak = Fn2542(m, bG, 4)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, _consts[2]))
	C = ak + bH
	a2 = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(C))) = base.F64_lt(i, float64(0))
	if uint64(a2) < 4294967296 {
		goto aL
	}
	al = 2
aM:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = al
	am = ak
	goto aK
aL:
	al = 1
	goto aM
K:
	a3 = -2243003720663040
	goto L
O:
	Fn2562(m, 42, 67664)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bR = Fn2564(m, ap, 72)
	a = m.M
	o = bR
	goto Q
d:
	u = a7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto l
R:
	if base.F64_ge(j, float64(0)) == 0 {
		goto aN
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto d
	}
aN:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto x
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto x
	}
	av = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
aO:
	u = base.I64_extend_i32_u(av) | -2212217395085312
	goto l
S:
	ba = 9221120237041090560
	goto T
x:
	bT = 0
	at = Fn2542(m, bT, 4)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, _consts[2]))
	E = at + bU
	bb = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(E))) = base.F64_lt(j, float64(0))
	if uint64(bb) < 4294967296 {
		goto aP
	}
	au = 2
aQ:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = au
	av = at
	goto aO
aP:
	au = 1
	goto aQ
U:
	bc = -2243003720663040
	goto V
W:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cN
	goto Y
}
func Fn773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var X, b, Y, Z, aa, ab, n, ac, ad, ae, af, ag, ah, ai, o, h int32
	var aj, ak, c, p, j, al, am, an, q, ao, ap, r, i, aq, ar, d int32
	var s, k, as, at, au, t, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var u, aF, aG, aH, aI, aJ, aK int32
	var e, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var a0, a1, a2, a3, a4, a5, v, w, a6, a7, x, f, y, z, a8, a9 int64
	var ba, bb, bc, bd, be, bf, bg, A, g, B, C, bh, bi, bj, bk, bl int64
	var l, bm, bn, bo, D, bp, bq, br, bs, bt, bu, bv, bw, bx, by, E int64
	var bz, F, G, bA, bB, bC, bD, H, I, bE, bF, bG, bH, bI, bJ, bK int64
	var bL, bM, bN, bO, bP, J, K, bQ, bR, bS, bT, bU, bV, L, bW, bX int64
	var bY, bZ, b0, b1, N int64
	var b2, b3, b4, b5, b6, b7, O, P, b8, b9, Q, R, S, T, U, ca float64
	var V, W float64
	X = m.G0
	b = X - 4880
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Y-(b+736)) < 131073 {
		goto h
	}
	Fn946(m, b+736)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
h:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aM
	Fn2673(m, b+2832, b+560, 87664, 1145528)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if aN != 1 {
		goto m
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	if base.F64_eq(b2, float64(3)) != 0 {
		goto n
	}
m:
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	n = ab + l1
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac != 7 {
		goto g
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(b3) == 0 {
		goto b
	}
g:
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aP
	Fn2673(m, b+2832, b+496, 87664, 1148768)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if aQ != 1 {
		goto i
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	if base.F64_ne(b4, float64(3)) != 0 {
		goto i
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aW
	Fn772(m, b+2832, l1, b+480, b+464, b+448)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	m.G0 = b + 4880
	return
a:
	return
n:
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b1
	Fn772(m, b+2832, l1, b+544, b+528, b+512)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
i:
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aY
	Fn2673(m, b+2832, b+432, 87664, 1148840)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if aZ != 1 {
		goto d
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	if base.F64_ne(b5, float64(1)) != 0 {
		goto d
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a1
	Fn2673(m, b+704, b+416, 87736, 1148912)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a5
	Fn2673(m, b+2832, b+400, 68552, 1148984)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	Fn2673(m, b+688, b+384, 91472, 1149056)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if o != 33 {
		goto o
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a7
	h = b + 640
	aj = 0
	ak = m.G0
	c = ak - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	b6 = *(*float64)(unsafe.Add(a, uint32(b+368)))
	j = p + base.I32_trunc_sat_f64_u(b6)
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if al == aj {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if am != 0 {
		goto q
	}
p:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = x
e:
	z = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = z
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a8
	q = base.I32_wrap_i64(z)
	if q == 33 {
		goto r
	}
	if q != 6 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665131079630323712
j:
	m.G0 = c + 48
	bb = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bc
	ao = Fn2654(m, b+352, 7648, 8)
	a = m.M
	P = base.F64_convert_i32_s(ao)
t:
	if base.F64_ne(P, float64(0)) != 0 {
		goto c
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = be
	Fn2673(m, b+672, b+336, 91504, 1149128)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if r != 33 {
		goto u
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bg
	i = b + 624
	aq = 0
	ar = m.G0
	d = ar - 48
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	b8 = *(*float64)(unsafe.Add(a, uint32(b+320)))
	k = s + base.I32_trunc_sat_f64_u(b8)
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if as == aq {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if at != 0 {
		goto w
	}
v:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = A
f:
	C = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = C
	bh = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bh
	t = base.I32_wrap_i64(C)
	if t == 33 {
		goto x
	}
	if t != 6 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665131079630323712
k:
	m.G0 = d + 48
	bk = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bl
	av = Fn2654(m, b+304, 7648, 8)
	a = m.M
	R = base.F64_convert_i32_s(av)
z:
	if base.F64_eq(R, float64(0)) != 0 {
		goto d
	}
	S = *(*float64)(unsafe.Add(a, uint32(n)+3336))
	l = int64(*(*uint8)(unsafe.Add(a, uint32(n)+3344)))
	if l != 7 {
		goto A
	}
	if base.I32_trunc_sat_f64_u(S) == 0 {
		goto c
	}
A:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	bm = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bo
	Fn1732(m, b+608, b+288, b+272)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(D+-1) {
		goto B
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+608))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) != 1 {
		goto c
	}
d:
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bV
	Fn2673(m, b+2832, b, 4488, 1150496)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	L = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = L
	*(*float64)(unsafe.Add(a, uint32(l3))) = W
	if base.I32_wrap_i64(L) != 7 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(W) != 0 {
		goto g
	}
	goto b
o:
	if o == 6 {
		goto C
	}
	O = float64(0)
D:
	P = O
	goto t
q:
	an = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = *(*int64)(unsafe.Add(a, uint32(p+an)))
	if f == 0 {
		y = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = y
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = y
		goto e
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto e
	}
	if f&4398046511104 != 0 {
		Fn2543(m, c+32, f)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
s:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665148671816368128
	goto j
r:
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ba
	Fn1236(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	b7 = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(b7))
	goto j
C:
	O = float64(1)
	goto D
c:
	br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bu
	Fn248(m, b+2832, l1, b+240, b+224)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = 4611686018427387904
	if 33030144 <= uint32(b+2832) {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(az-(b+2832)) < 131073 {
		goto l
	}
	Fn946(m, b+2832)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
l:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = by
	Fn750(m, b+2816, b+208)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = E
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = bz
	if base.I32_wrap_i64(E) == 0 {
		goto E
	}
	F = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = F
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = G
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	Fn1576(m, b+2816, b+192, 87664, b+176, 1149200, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(l4))) = bD
	H = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = H
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = I
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	Fn751(m, b+720, l1, b+160, b+144, b+128)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if aE == 7 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = 4607182418800017408
G:
	bI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	Fn663(m, b+2832, l1, b+112, b+96, b+80, b+64)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	J = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = J
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	Fn739(m, b+2832, b+48, b+32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	Fn762(m, b+2832, l1, b+16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
u:
	if r == 6 {
		goto H
	}
	Q = float64(0)
I:
	R = Q
	goto z
w:
	au = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = *(*int64)(unsafe.Add(a, uint32(s+au)))
	if g == 0 {
		B = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = B
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = B
		goto f
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
		goto f
	}
	if g&4398046511104 != 0 {
		Fn2543(m, d+32, g)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto f
y:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665148671816368128
	goto k
x:
	bi = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bj
	Fn1236(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	b9 = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(b9))
	goto k
H:
	Q = float64(1)
	goto I
B:
	if D == 0 {
		goto c
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bq
	ax = Fn2548(m, b+256)
	a = m.M
	if ax != 0 {
		goto d
	}
	goto c
E:
	Fn2562(m, 42, 67664)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 2
	ca = *(*float64)(unsafe.Add(a, uint32(b)+720))
	u = base.I32_trunc_sat_f64_u(ca)
	if u != 0 {
		goto J
	}
	V = float64(0)
K:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = V
	if u == 0 {
		goto b
	}
	goto G
J:
	V = float64(1)
	goto K
}
func Fn831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var H, b, I, J, K, L, N, O, P, Q, R, S, c, T, l, U int32
	var h, V, W, X, Y, i, Z, aa, ab, ac, ad, n, o, p, q, ae int32
	var af, ag, ah, ai, aj, ak, al int32
	var r, am, an, s, t, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int64
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, aT, u, aU, aV, aW, aX, v, w, aY, aZ, a0, a1 int64
	var a2, x, a3, a4, a5, a6, d, e, y, z, a7, a8, a9, ba, bb, bc int64
	var bd, be, bf, bg, g, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int64
	var bs, bt, bu, bv, bw, bx int64
	var by, bz, j, A, bA, B, C, D, E, f, F, k, G, bB, bC, bD float64
	var bE float64
	H = m.G0
	b = H - 4864
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+688)) < 131073 {
		goto e
	}
	Fn946(m, b+688)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = r
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = an
	Fn119(m, b+2736, l1, b+608)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L == 0 {
		goto l
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = s
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = t
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = t
	Fn1576(m, b+2736, b+592, 87840, b+576, 1402352, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ax
	Fn134(m, b+2736, l1, b+560, b+544, b+528, b+512)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(l4))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aB
	Fn135(m, b+2736, l1, b+496)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if 33030144 <= uint32(b+2736) {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Q-(b+2736)) < 131073 {
		goto f
	}
	Fn946(m, b+2736)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
f:
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	c = S + l1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2960)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2960)) = uint8(l)
	by = *(*float64)(unsafe.Add(a, uint32(c)+2952))
	*(*int64)(unsafe.Add(a, uint32(c)+2952)) = 0
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_convert_i32_u(base.B2i32(T != l) | base.F64_ne(by, float64(0)))
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if U != 7 {
		goto m
	}
	bz = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bz) == 0 {
		goto g
	}
m:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2928)))
	j = *(*float64)(unsafe.Add(a, uint32(c)+2920))
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = base.I64_extend_i32_u(h) & 255
	if 1 < uint32((h+-1)&255) {
		goto n
	}
	A = float64(0)
	if base.F64_gt(j, A)|base.F64_lt(j, A) != 1 {
		goto b
	}
g:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2048)))
	bA = *(*float64)(unsafe.Add(a, uint32(c)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = base.I64_extend_i32_u(i) & 255
	if 1 < uint32((i+-1)&255) {
		goto o
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+672))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto h
	}
c:
	u = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(u+-1) {
		goto p
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+672))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto i
	}
d:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = v
	w = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = w
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v
	Fn1266(m, b+672, b+320, b+304, -1554927784)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if a0 == 1 {
		n = b + 672
		goto q
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a2
	Fn1125(m, b+4848, b+288)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	n = b + 4848
q:
	f = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto r
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
s:
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = x
	q = 1
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_s(p | q)
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	Fn1576(m, b+2736, b+272, 32888, b+256, 1405376, q)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a6 = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	bB = *(*float64)(unsafe.Add(a, uint32(l2)))
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	if af != 7 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(bB) != 0 {
		goto j
	}
	bC = *(*float64)(unsafe.Add(a, uint32(c)+3400))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bC
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	y = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = y
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3408)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	ba = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	Fn2501(m, b+2736, b+128, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
k:
	if a6 == 0 {
		goto t
	}
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bu
	Fn1576(m, b+4784, b+32, 87720, b+16, 1405520, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	Fn2673(m, b+2736, b, 87720, 1405592)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bx
	*(*float64)(unsafe.Add(a, uint32(l0))) = bE
u:
	m.G0 = b + 4864
	return
a:
	return
t:
	Fn2562(m, 42, 67664)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn2562(m, 42, 67664)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aJ
	Fn212(m, b+2736, b+464, b+448, b+432)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aP
	Fn142(m, l0, l1, b+416, b+400, b+384)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto u
n:
	if h&255 == 0 {
		goto b
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aD
	V = Fn2548(m, b+480)
	a = m.M
	if V != 0 {
		goto g
	}
	goto b
h:
	aS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aT
	goto c
o:
	if i&255 == 0 {
		goto c
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aR
	Z = Fn2548(m, b+368)
	a = m.M
	if Z == 0 {
		goto c
	}
	goto h
i:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aX
	Fn822(m, b+2736, l1, b+336)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto d
p:
	if u == 0 {
		goto d
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aV
	aa = Fn2548(m, b+352)
	a = m.M
	if aa == 0 {
		goto d
	}
	goto i
r:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		o = 0
		goto v
	}
	F = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), F)), f)
	if base.F64_lt(k, float64(0)) != 0 {
		goto w
	}
	G = k
x:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G))
v:
	p = o
	goto s
w:
	G = base.F64_add(k, F)
	goto x
j:
	be = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = be
	bD = *(*float64)(unsafe.Add(a, uint32(c)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bD
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bg
	Fn2673(m, b+4832, b+240, 87720, 1405448)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = g
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bj
	bn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bq
	Fn2501(m, b+2736, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var Z, b, aa, ab, ac, ad, x, y, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, z, ar, as, at, A, au, av, aw, k, l, n int32
	var ax, ay, o, p, q, B, az, aA, aB, r, s, t, aC int32
	var f, aD, aE, C, g, d, aF, aG, aH, aI, D, E, aJ, aK, aL, aM int64
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	var a3, a4, e, a5, a6, a7, a8, a9, ba, bb, bc, F, bd, be, u, G int64
	var bf, bg, bh, H, I, J, K, bi, bj, bk, bl, L, bm, bn, N, O int64
	var bo, bp, bq, br, bs, bt, bu, bv, P, Q, bw, bx, by, bz, v, R int64
	var S, bA, bB, bC, bD, bE, bF, bG, bH, c, bI, bJ, h, T, U, bK int64
	var bL, bM, bN int64
	var bO, bP, bQ, V, i, bR, bS, bT, bU, bV, W, X, w, Y, bW, bX float64
	var bY, j, bZ float64
	Z = m.G0
	b = Z - 2816
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aa-(b+752)) < 131073 {
		goto g
	}
	Fn946(m, b+752)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
g:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
	ac = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if ac != 7 {
		goto p
	}
	bO = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.I32_trunc_sat_f64_u(bO) == 0 {
		goto q
	}
p:
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	bP = *(*float64)(unsafe.Add(a, uint32(l7)))
	aE = int64(*(*uint32)(unsafe.Add(a, uint32(l8)+8)))
	bQ = *(*float64)(unsafe.Add(a, uint32(l5)))
	V = *(*float64)(unsafe.Add(a, uint32(l6)))
	C = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	x = base.I32_wrap_i64(C)
	g = aD
	i = bP
	d = 0
h:
	if g != 1 {
		goto r
	}
	if C != 1 {
		goto c
	}
	if base.F64_ne(i, V) != 0 {
		goto c
	}
i:
	if aE == 0 {
		goto s
	}
	D = 2
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = D
	E = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = E
	aJ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aJ
	Fn1576(m, b+2800, b+512, 103584, b+496, 1295072, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	c = d
b:
	bI = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bJ
	Fn2673(m, b+2800, b+32, 87688, 1295648)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	h = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(l7))) = j
	if base.I32_wrap_i64(h) != 7 {
		g = h
		i = j
		d = c
		goto h
	}
	if base.I32_trunc_sat_f64_u(j) != 0 {
		g = h
		i = j
		d = c
		goto h
	}
q:
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aB == 0 {
		goto t
	}
	T = 2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = T
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	bK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	r = b + 16
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto j
	}
	if s&2147483519 == 67 {
		goto j
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bZ) != 0) != 0 {
		t = r
		goto u
	}
j:
	t = b
u:
	bM = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bN
d:
	m.G0 = b + 2816
	return
a:
	return
v:
	Fn2562(m, 42, 67664)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aL = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aM
	Fn2673(m, b+2800, b+480, 87664, 1295144)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if aN != 1 {
		goto w
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	if base.F64_eq(bR, float64(5)) != 0 {
		goto e
	}
w:
	aO = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aP
	Fn2673(m, b+2800, b+464, 87664, 1295216)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if aQ != 1 {
		goto x
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	if base.F64_eq(bS, float64(27)) != 0 {
		goto e
	}
x:
	aR = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aS
	Fn2673(m, b+2800, b+448, 87664, 1295288)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if aT != 1 {
		goto y
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	if base.F64_eq(bT, float64(6)) != 0 {
		goto e
	}
y:
	aU = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aV
	Fn2673(m, b+2800, b+240, 87664, 1295432)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if aW != 1 {
		goto k
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	if base.F64_ne(bU, float64(22)) != 0 {
		goto k
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aY
	Fn2673(m, b+736, b+224, 87816, 1295504)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if am != 7 {
		c = d
		goto b
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.I32_trunc_sat_f64_u(bV) != 0 {
		c = d
		goto b
	}
k:
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a2
	Fn2673(m, b+720, b+208, 87720, 1295576)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if d != 6 {
		ao = 0
		ap = Fn2542(m, ao, 6)
		a = m.M
		aq = *(*int32)(unsafe.Add(a, _consts[2]))
		z = ap + aq
		*(*int32)(unsafe.Add(a, uint32(z)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(z))) = ad + 137
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a4
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
	Fn846(m, b+624, b+192, l2, b+176, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(F+-1) {
		goto z
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+624))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto l
	}
	c = 6
	goto b
r:
	y = base.I32_wrap_i64(g)
	if y&-129 != 67 {
		goto A
	}
	if x&-129 == 67 {
		goto B
	}
A:
	if y != x {
		goto c
	}
	if base.I32_trunc_sat_f64_u(i) == base.I32_trunc_sat_f64_u(V) {
		goto i
	}
	goto c
B:
	aF = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aI
	ae = Fn2655(m, b+544, b+528)
	a = m.M
	if ae == 0 {
		goto c
	}
	goto i
s:
	Fn2562(m, 42, 67664)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	B = base.I32_wrap_i64(v)
	if B == 72 {
		goto C
	}
	if B == 0 {
		goto v
	}
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = R
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = S
	bA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bA
	bC = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bD
	Fn1253(m, b+2800, b+288, b+272, b+256)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	c = d
	goto b
m:
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay == 0 {
		goto D
	}
	P = 2
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = P
	Q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = P
	bw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bx
	o = b + 336
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p < 6 {
		goto n
	}
	if p&2147483519 == 67 {
		goto n
	}
	bY = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.B2i32(p != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bY) != 0) != 0 {
		q = o
		goto E
	}
n:
	q = b + 320
E:
	by = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bz
	goto d
F:
	Fn2562(m, 42, 67664)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bX = *(*float64)(unsafe.Add(a, uint32(l5)))
	bs = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bt
	Fn2639(m, base.I32_trunc_sat_f64_u(bX), 1, b+400)
	a = m.M
	bu = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bv
	goto m
l:
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw == 0 {
		goto H
	}
	N = 2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = N
	O = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	bo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	k = b + 64
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l < 6 {
		goto o
	}
	if l&2147483519 == 67 {
		goto o
	}
	bW = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bW) != 0) != 0 {
		n = k
		goto I
	}
o:
	n = b + 48
I:
	bq = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
	goto d
z:
	L = 6
	if F == 0 {
		c = L
		goto b
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	av = Fn2548(m, b+80)
	a = m.M
	if av == 0 {
		c = L
		goto b
	}
	goto l
e:
	bd = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = be
	Fn2673(m, b+2800, b+432, 103584, 1295360)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	u = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = w
	if 1 < uint64(u+-1) {
		goto J
	}
	G = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	Y = float64(0)
	if base.F64_gt(w, Y)|base.F64_lt(w, Y) != 1 {
		v = G
		goto f
	}
	I = G
K:
	A = base.I32_wrap_i64(I)
	if A == 72 {
		goto G
	}
	if A == 0 {
		goto F
	}
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = J
	K = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = K
	bi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = J
	bk = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bl
	Fn1253(m, b+736, b+384, b+368, b+352)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto m
J:
	if u == 0 {
		bf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
		v = bf
		goto f
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bh
	at = Fn2548(m, b+416)
	a = m.M
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if at == 0 {
		v = H
		goto f
	}
	I = H
	goto K
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
D:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
C:
	bE = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bF
	Fn2639(m, base.I32_trunc_sat_f64_u(bQ), 0, b+304)
	a = m.M
	bG = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bH
	c = d
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
}
func Fn861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var as, b, at, au, C, d, i, av, j, u, aw, D, E, F, ax, ay int32
	var az, aA, aB, aC, aD, G, k, aE, l, v, aF, H, I, J, aG, aH int32
	var K, aI, aJ, aK, aL, L, aM, n, N, O, w, o, aN, aO, aP, p int32
	var x, P, Q, y, q, aQ, aR, aS, g, h, R, aT, S, aU, z, T int32
	var U, aV, aW, V, aX, aY, aZ, a0, W, a1, a2 int32
	var c, a3, a4, a5, a6, A, X, Y, a7, a8, a9, ba, bb, bc, bd, be int64
	var Z, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, aa, ab, bq, br int64
	var ac, ad, bs, bt, bu, bv, ae, af, bw, e, ag, bx, by, bz, bA, bB int64
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, ah, ai, aj, ak, al, r, am int64
	var B, an, s, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, ao, ap, bV int64
	var bW, bX, bY, bZ, b0, b1, b2, t, b3, b4, b5, b6, aq int64
	var b7, b8, b9, ca, cb, cc, cd, f, ce, ar float64
	as = m.G0
	b = as - 2864
	m.G0 = b
	if 33030144 <= uint32(b+816) {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(at-(b+816)) < 131073 {
		goto d
	}
	Fn946(m, b+816)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
d:
	c = 0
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
	C = 0
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	b7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a3 == 7 {
		goto i
	}
	i = C
j:
	if i == 0 {
		j = C
		goto k
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = av
k:
	if j == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[47])))
	if int32(uint32(u)>>16) != j {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	D = d + aw
	E = u & 65535
	F = E << 3
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a4
	b8 = *(*float64)(unsafe.Add(a, uint32(D+F+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = b8
l:
	A = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = A
	X = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = A
	Y = A & 4294967295
	if Y != 7 {
		goto m
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.I32_trunc_sat_f64_u(b9) == 0 {
		goto b
	}
m:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = be
	Fn857(m, b+704, b, b+528, b+512, b+496, b+480)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = Z
	bf = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l5))) = bf
	if Z != 1 {
		goto n
	}
	ca = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_eq(ca, float64(-1)) != 0 {
		goto b
	}
n:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bj
	Fn1729(m, b+768, b+464, b+448)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bl
	Fn2673(m, b+784, b+432, 91688, 1286000)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(l6))) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bp
	Fn2673(m, b+704, b+416, 103136, 1286072)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aa
	bq = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = br
	Fn2673(m, b+704, b+400, 91784, 1286144)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ac
	Fn858(m, b+768, b+384)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	G = 0
	cb = *(*float64)(unsafe.Add(a, uint32(l3)))
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bs == 7 {
		goto o
	}
	k = G
p:
	if k == 0 {
		l = G
		goto q
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = aE
q:
	if l == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[48])))
	if int32(uint32(v)>>16) != l {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	H = d + aF
	I = v & 65535
	J = I << 3
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bt
	cc = *(*float64)(unsafe.Add(a, uint32(H+J+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cc
r:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	Fn2673(m, b+736, b+352, 87720, 1286288)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	K = d + l1
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[49]))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bw
	cd = *(*float64)(unsafe.Add(a, uint32(K)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cd
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = Fn2542(m, aI, 6)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, _consts[2]))
	L = aK + aL
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(L))) = aJ + 133
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	ag = 2
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	bx = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	bB = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bI
	Fn842(m, b+640, b+336, l1, b+320, b+304, b+288, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if Y != 72 {
		goto s
	}
	n = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	N = 72
	O = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[19]))))
	w = n * 12
	o = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[20])))
	aN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[21])))
	if uint32(aN) <= uint32(o) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[20]))) = o + O
	aO = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(o)>>4)))) = uint8(N)
	p = o
u:
	x = d + p
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = p + 16
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	P = 72
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[19]))))
	y = n * 12
	q = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[20])))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[21])))
	if uint32(aQ) <= uint32(q) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[20]))) = q + Q
	aR = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(q)>>4)))) = uint8(P)
	g = q
w:
	h = d + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bK
	R = b + 112
	f = *(*float64)(unsafe.Add(a, uint32(R)))
	ah = *(*int64)(unsafe.Add(a, uint32(R)+8))
	ai = ah + -1
	if 3 < uint64(ai) {
		goto c
	}
	switch base.I32_wrap_i64(ai) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto x
	}
	aj = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aj) {
		goto y
	}
	ak = aj
z:
	r = ak
g:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[2]))
	V = aW + g
	*(*int32)(unsafe.Add(a, uint32(V))) = 1
	if r == 0 {
		goto A
	}
	am = r
B:
	*(*int64)(unsafe.Add(a, uint32(V+aV)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	B = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = B
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(p)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(g)
	bL = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	bP = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bN
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn1181(m, b+640, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bS
C:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if a0 == 7 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = 4607182418800017408
E:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = t
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b4
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn1739(m, b+640, b+16, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
b:
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a2 == 0 {
		goto F
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b6
G:
	m.G0 = b + 2864
	return
a:
	return
i:
	i = base.I32_trunc_sat_f64_u(b7)
	goto j
e:
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a6
	Fn1570(m, b+704, b+544, 91664, 1285928)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto l
o:
	k = base.I32_trunc_sat_f64_u(cb)
	goto p
f:
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bv
	Fn1570(m, b+704, b+368, 98424, 1286216)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto r
s:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bU
	Fn2673(m, b+720, b+192, 112400, 1478816)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ao
	ap = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ap
	bV = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	b0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bZ
	Fn1735(m, b+640, b+176, b+160, b+144, b+128)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b2
	goto C
t:
	aP = Fn2564(m, O, N)
	a = m.M
	p = aP
	goto u
v:
	aS = Fn2564(m, Q, P)
	a = m.M
	g = aS
	goto w
c:
	r = ah<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
x:
	if base.F64_ge(f, float64(0)) == 0 {
		goto H
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
H:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	U = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
I:
	r = base.I64_extend_i32_u(U) | -2212217395085312
	goto g
y:
	ak = 9221120237041090560
	goto z
h:
	aT = 0
	S = Fn2542(m, aT, 4)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, _consts[2]))
	z = S + aU
	al = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(z))) = base.F64_lt(f, float64(0))
	if uint64(al) < 4294967296 {
		goto J
	}
	T = 2
K:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = T
	U = S
	goto I
J:
	T = 1
	goto K
A:
	am = -2243003720663040
	goto B
D:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 2
	ce = *(*float64)(unsafe.Add(a, uint32(b)+752))
	W = base.I32_trunc_sat_f64_u(ce)
	if W != 0 {
		goto L
	}
	ar = float64(0)
M:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = ar
	if W == 0 {
		goto b
	}
	goto E
L:
	ar = float64(1)
	goto M
F:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	goto G
}
func Fn883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, b, ac, ad, n, t, u, o, h, ae, af, ag, ah, d, ai, i int32
	var v, w, aj, x, ak, y, z, al, j, am, A, an, B, C, ao, ap int32
	var aq, D, ar, E, F, as, at, au, p, q, k, av, aw, ax, ay, az int32
	var aA, G, f, aB, aC, aD, H, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, I, aO, aP, J, aQ, K, aR, aS, aT, aU, aV int32
	var c, L, N, aW, aX, O, aY, aZ, a0, a1, P, a2, a3, Q, R, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, g, bg, bh, bi, bj int64
	var bk, S, r, bl, T, bm, bn, U, V, bo, bp, bq, br, bs, bt, bu int64
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int64
	var bL, bM, bN, bO, bP, bQ, bR, l, W, bS, bT, bU, bV, bW, s, bX int64
	var bY, bZ, b0, b1, b2, b3, X int64
	var b4, b5, Y, e, Z, b6, b7, aa, b8, b9, ca, cb, cc float64
	ab = m.G0
	b = ab - 2688
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ac-(b+608)) < 131073 {
		goto j
	}
	Fn946(m, b+608)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[19]))))
	o = t * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[20])))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[21])))
	if uint32(ae) <= uint32(h) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[20]))) = h + u
	af = *(*int32)(unsafe.Add(a, _consts[22]))
	ag = 37
	*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(h)>>4)))) = uint8(ag)
	d = h
q:
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ai+d))) = l1
	i = d + 32
	v = 0
r:
	w = 0
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	x = aj + i
	*(*uint8)(unsafe.Add(a, uint32(x+-16))) = uint8(w)
	L = 0
	*(*int64)(unsafe.Add(a, uint32(x+-24))) = L
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	y = ak + i
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(y+-8))) = L
	z = v + 2
	if 2 != z {
		i = i + 32
		v = z
		goto r
	}
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(al+d)+4)) = 2
	j = n + d
	b4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = b4
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(j)+32)) = uint8(N)
	if uint32(base.I32_wrap_i64(N)) < 3 {
		goto e
	}
	am = 0
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	if A == am {
		goto e
	}
	if uint32(d) < uint32(A) {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	B = int32(uint32(d) >> 5)
	C = an + B&134217472 + B&224
	aW = *(*int64)(unsafe.Add(a, uint32(C)))
	aX = *(*int64)(unsafe.Add(a, uint32(C)+16))
	if aW&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(aX^-1) == 0 {
		goto e
	}
s:
	ao = *(*int32)(unsafe.Add(a, _consts[7]))
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(d)>>9)))) = uint8(ap)
e:
	b5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = b5
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(O)
	if uint32(base.I32_wrap_i64(O)) < 3 {
		goto f
	}
	aq = 0
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	if D == aq {
		goto f
	}
	if uint32(d) < uint32(D) {
		goto t
	}
	ar = *(*int32)(unsafe.Add(a, _consts[6]))
	E = int32(uint32(d) >> 5)
	F = ar + E&134217472 + E&224
	aY = *(*int64)(unsafe.Add(a, uint32(F)))
	aZ = *(*int64)(unsafe.Add(a, uint32(F)+16))
	if aY&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(aZ^-1) == 0 {
		goto f
	}
t:
	as = *(*int32)(unsafe.Add(a, _consts[7]))
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(d)>>9)))) = uint8(at)
f:
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a1
	Fn2673(m, b+2672, b+448, 91664, 1151792)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = P
	Y = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = Y
	p = base.I32_trunc_sat_f64_u(Y)
	q = base.I32_wrap_i64(P)
	if q != 7 {
		goto u
	}
	if p == 0 {
		goto g
	}
u:
	k = n + p
	e = float64(0)
v:
	if q == 72 {
		goto w
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a3
	Fn1736(m, b+2672, b+432)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = Z
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = R
	if Q != R {
		goto x
	}
	if base.F64_lt(e, Z) != 0 {
		goto k
	}
g:
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bN
	Fn2673(m, b+2672, b+112, 71464, 1152512)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	if bO != 1 {
		goto y
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	if base.F64_eq(ca, float64(3)) != 0 {
		goto b
	}
y:
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bQ
	Fn2673(m, b+560, b+96, 91808, 1152584)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bR
	l = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = l
	if base.I32_wrap_i64(l) != 7 {
		goto z
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+592))
	I = base.I32_trunc_sat_f64_u(cb)
	if I == 0 {
		goto l
	}
	if l != 7 {
		goto c
	}
	if I != 0 {
		goto c
	}
A:
	Fn2562(m, 42, 68480)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
p:
	ah = Fn2564(m, u, 37)
	a = m.M
	d = ah
	goto q
m:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aa
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = br
	Fn2673(m, b+2672, b+272, 82024, 1151864)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bs
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = b8
	bt = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bu
	Fn2673(m, b+2672, b+256, 68552, 1151936)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bv
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = b9
	bw = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bx
	Fn2673(m, b+512, b+240, 91688, 1152008)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bz
	Fn2673(m, b+496, b+224, 91784, 1152440)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bB
	Fn858(m, b+480, b+208)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bE
	bK = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bL
	Fn2500(m, b+2672, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	e = base.F64_add(e, float64(1))
	goto v
d:
	r = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = r
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bl
	if base.I32_wrap_i64(r) != 0 {
		U = r
		goto B
	}
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(p)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	bm = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bm
	Fn1554(m, b+544, b+288, f)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+552))
	U = bn
B:
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	V = U
	aa = b7
	goto m
h:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = S
	goto d
i:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	V = bk
	aa = b6
	goto m
w:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(e, base.F64_convert_i32_u(aA)) == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = e
	if base.F64_gt(e, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto n
	}
	f = base.I32_trunc_sat_f64_u(e)
C:
	if 2147483646 < uint32(f) {
		goto o
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(aB) <= uint32(f) {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(aC) <= uint32(f) {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = *(*int64)(unsafe.Add(a, uint32(n+aD+f<<3)))
	if g == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(g) {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = g
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = e
	if q&-129 != 67 {
		goto E
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bb
	Fn1070(m, b+2672, b+352, b+336)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto i
x:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a7
	aw = Fn2667(m, b+416, b+400)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != -1 {
		goto g
	}
	goto k
E:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bf
	Fn1729(m, b+2672, b+384, b+368)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto i
n:
	if base.F64_gt(e, float64(0)) != 0 {
		goto F
	}
	G = 0
G:
	f = G
	goto C
F:
	G = -1
	goto G
o:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bj
	Fn1729(m, b+2672, b+320, b+304)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto i
D:
	if g&4398046511104 != 0 {
		H = b + 2672
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
b:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	m.G0 = b + 2688
	return
l:
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	Fn2673(m, b+2672, b+48, 91992, 1153160)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = s
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bX
	if s == 0 {
		goto b
	}
	if s != 7 {
		goto H
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(cc) == 0 {
		goto b
	}
H:
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bZ
	Fn2673(m, b+528, b+32, 91992, 1153232)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b3
	Fn1747(m, b+2672, b+16, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
c:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	J = Fn2542(m, aO, 6)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, _consts[2]))
	K = J + aQ
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(K))) = aP + 768
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(J)
	W = 6
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	bS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bU
	Fn1746(m, b+2672, b+80, b+64)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto l
z:
	if l == 0 {
		goto A
	}
	goto c
	goto c
}
func Fn1003(m *base.Module) {
	a := m.M
	var bc, b, X, Y, B, o, bd, be, bf, bg, p, bh, Z, bi, aa, bj int32
	var ab, bk, ac, ad, C, q, bl, bm, bn, bo, r, bp, bq, s, ae, af int32
	var ag, ah, br, ai, aj, D, t, bs, bt, bu, bv, u, bw, bx, v, ak int32
	var al, am, by, E, F, bz, bA, e, bB, l, G, an, H, bC, bD, bE int32
	var I, J, K, bF, bG, ao, ap, bH, bI, bJ, aq, ar, L, w, bK, bL int32
	var bM, bN, i, bO, as, x, at, bP, bQ, N, d, au, O, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, av, cb, aw, ax, P, y, cc, cd, ce, cf, z, cg, ch, A, ay int32
	var az, aA, k, ci, cj, aB, ck, cl, f, cm, n, Q, aC, R, cn, co int32
	var cp, S, T, U, cq, cr, aD, aE, cs, ct int32
	var cu, cv, cw, aF, aG, cx, aH, cy, cz, cA, aI, aJ, aK, aL, cB, cC int64
	var aM, cD, aN, j, aO, aP, cE, aQ, cF, cG, cH, aR, aS, aT, aU, aV int64
	var aW, aX, cI, c, V, cJ, cK, cL, cM, cN, cO, cP, cQ, g, aY, aZ int64
	var cR, cS, a0, a1, a2, a3, a4, a5, cT, cU, cV, cW, cX, cY, W, a6 int64
	var a7, cZ, a8, c0, c1, c2, c3, c4, h, a9, ba, c5, c6 int64
	var c7, c8, bb, c9, da, db float64
	_, _, _, _, _, _ = bX, bY, b0, b1, b6, b7
	bc = m.G0
	b = bc - 640
	m.G0 = b
	X = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[19]))))
	B = X * 12
	o = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[20])))
	bd = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[21])))
	if uint32(bd) <= uint32(o) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[20]))) = o + Y
	be = *(*int32)(unsafe.Add(a, _consts[22]))
	bf = 37
	*(*uint8)(unsafe.Add(a, uint32(be+int32(uint32(o)>>4)))) = uint8(bf)
	p = o
d:
	bh = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(bh+p))) = 0
	Z = 0
	bi = *(*int32)(unsafe.Add(a, _consts[2]))
	aa = bi + p + Z
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aa)+16)) = uint8(Z)
	bj = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(bj+p)+4)) = 1
	ab = b + 624
	bk = 2
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1)+uint32(_consts[19]))))
	C = ac * 12
	q = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[20])))
	bl = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[21])))
	if uint32(bl) <= uint32(q) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[20]))) = q + ad
	bm = *(*int32)(unsafe.Add(a, _consts[22]))
	bn = 7
	*(*uint8)(unsafe.Add(a, uint32(bm+int32(uint32(q)>>4)))) = uint8(bn)
	r = q
f:
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_convert_i32_u(r)
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[2]))
	s = bq + r
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(bk)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(bp)
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 65536
	ae = r + 16
	af = 2147483647
	if uint32(ae) < uint32(af) {
		goto g
	}
	ag = af
h:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ag
	cu = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cv
	ah = b + 592
	br = 2
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[19]))))
	D = ai * 12
	t = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[20])))
	bs = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[21])))
	if uint32(bs) <= uint32(t) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[20]))) = t + aj
	bt = *(*int32)(unsafe.Add(a, _consts[22]))
	bu = 7
	*(*uint8)(unsafe.Add(a, uint32(bt+int32(uint32(t)>>4)))) = uint8(bu)
	u = t
j:
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_convert_i32_u(u)
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[2]))
	v = bx + u
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(br)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(bw)
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = 65536
	ak = u + 16
	al = 2147483647
	if uint32(ak) < uint32(al) {
		goto k
	}
	am = al
l:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = am
	by = 0
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	F = E + base.I32_trunc_sat_f64_u(c7)
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(F)+24)) = c8
	cw = *(*int64)(unsafe.Add(a, uint32(b)+616))
	bz = 1
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(bz)
	*(*uint8)(unsafe.Add(a, uint32(F)+16)) = uint8(cw)
	bA = m.G0
	e = bA - 32
	m.G0 = e
	bB = *(*int32)(unsafe.Add(a, _consts[2]))
	l = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[53])))
	G = Fn2633(m, l, l)
	a = m.M
	an = l << 3
	if an == by {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	bC = *(*int32)(unsafe.Add(a, uint32(H+G)+4))
	base.MemoryCopy(m, H+bC, H+63864, an)
m:
	if l < 1 {
		goto n
	}
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[2]))
	I = 63864
	J = bD
	K = bE
o:
	aF = *(*int64)(unsafe.Add(a, uint32(K+I)))
	if aF&-8796093022208 != -1618481116086272 {
		ao = K
		goto p
	}
	bF = Fn2642(m, base.I32_wrap_i64(aF))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(bF)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aG
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aG
	cx = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = cx
	Fn2639(m, G, J, e)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = bG
p:
	ap = J + 1
	if l != ap {
		I = I + 8
		J = ap
		K = ao
		goto o
	}
n:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(G)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aH
	cy = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cA
	Fn1500(m, b+560, b+336, 1049752, b+320)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, _consts[54])) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, _consts[55])) = aJ
	aK = 4679005816861229056
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aK
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aJ
	Fn1266(m, b+560, b+304, b+288, -1057653075)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[56])) = cB
	bJ = 0
	cC = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[57])) = cC
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[19]))))
	L = aq * 12
	w = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[20])))
	bK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[21])))
	if uint32(bK) <= uint32(w) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[20]))) = w + ar
	bL = *(*int32)(unsafe.Add(a, _consts[22]))
	bM = 72
	*(*uint8)(unsafe.Add(a, uint32(bL+int32(uint32(w)>>4)))) = uint8(bM)
	i = w
r:
	bO = 0
	as = *(*int32)(unsafe.Add(a, _consts[2]))
	x = as + i
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bO
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 4
	at = i + 16
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(x))) = bJ
	base.MemoryFill(m, as+at, int32(0), int32(32))
	bP = Fn1401(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(bP)
	aM = 7
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aM
	cD = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cD
	N = 0
	Fn2639(m, i, N, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E+i))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	bb = base.F64_convert_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bb
	d = b + 560
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	O = au + i
	bR = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(bR) <= uint32(N) {
		goto s
	}
	bS = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(N) < uint32(bS) {
		goto t
	}
s:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(d))) = aN
b:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aP
	cE = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cE
	if base.I32_wrap_i64(aP) != 0 {
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bb
	aQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aQ
	cF = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cF
	Fn1554(m, b+560, b+256, 0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cH
u:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, _consts[58])) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, _consts[59])) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aR
	bV = Fn1401(m)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = 0
	aT = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, _consts[60])) = aT
	bY = 8
	aU = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, _consts[61])) = aU
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(bV)
	aV = 7
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aV
	aW = 4679011314419367936
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aW
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aU
	cI = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cI
	Fn1253(m, b+560, b+240, b+224, b+208)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = 8
	c = 1
	*(*int64)(unsafe.Add(a, _consts[62])) = c
	b1 = 0
	*(*int64)(unsafe.Add(a, _consts[63])) = 4607182418800017408
	*(*int64)(unsafe.Add(a, _consts[64])) = c
	*(*int64)(unsafe.Add(a, _consts[65])) = 4611686018427387904
	*(*int64)(unsafe.Add(a, _consts[66])) = c
	*(*int64)(unsafe.Add(a, _consts[67])) = 4613937818241073152
	*(*int64)(unsafe.Add(a, _consts[68])) = c
	*(*int64)(unsafe.Add(a, _consts[69])) = 4616189618054758400
	*(*int64)(unsafe.Add(a, _consts[70])) = c
	*(*int64)(unsafe.Add(a, _consts[71])) = 4617315517961601024
	*(*int64)(unsafe.Add(a, _consts[72])) = c
	*(*int64)(unsafe.Add(a, _consts[73])) = 4618441417868443648
	*(*int64)(unsafe.Add(a, _consts[74])) = c
	*(*int64)(unsafe.Add(a, _consts[75])) = 4620693217682128896
	*(*int64)(unsafe.Add(a, _consts[76])) = c
	*(*int64)(unsafe.Add(a, _consts[77])) = 4621256167635550208
	*(*int64)(unsafe.Add(a, _consts[78])) = c
	*(*int64)(unsafe.Add(a, _consts[79])) = 4621819117588971520
	*(*int64)(unsafe.Add(a, _consts[80])) = c
	*(*int64)(unsafe.Add(a, _consts[81])) = 4622382067542392832
	*(*int64)(unsafe.Add(a, _consts[82])) = c
	*(*int64)(unsafe.Add(a, _consts[83])) = 4625196817309499392
	*(*int64)(unsafe.Add(a, _consts[84])) = c
	*(*int64)(unsafe.Add(a, _consts[85])) = 4625759767262920704
	V = 6
	*(*int64)(unsafe.Add(a, _consts[86])) = V
	*(*int64)(unsafe.Add(a, _consts[87])) = 4678939846163562496
	*(*int64)(unsafe.Add(a, _consts[88])) = V
	*(*int64)(unsafe.Add(a, _consts[89])) = 4678937647140306944
	*(*int64)(unsafe.Add(a, _consts[90])) = V
	*(*int64)(unsafe.Add(a, _consts[91])) = 4678938746651934720
	Fn945(m, b+560)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[92])) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[93])) = cK
	Fn945(m, b+560)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[94])) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[95])) = cM
	Fn945(m, b+560)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[96])) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[97])) = cO
	Fn945(m, b+560)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = 8
	*(*int64)(unsafe.Add(a, _consts[98])) = 1
	b7 = 0
	*(*int64)(unsafe.Add(a, _consts[99])) = 4611686018427387904
	cP = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[100])) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[101])) = cQ
	c9 = *(*float64)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, _consts[102])) = base.I32_trunc_sat_f64_u(c9)
	da = *(*float64)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[103])) = base.I32_trunc_sat_f64_u(da)
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	aY = 4679015712465879040
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	Fn1413(m, b+560, b+192, b+176, b+160)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[104])) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[105])) = cS
	a0 = 4683014636256100352
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a0
	a1 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a1
	a2 = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a2
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	Fn1266(m, b+608, b+144, b+128, 132808088)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a4
	a5 = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	cT = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cW
	Fn1563(m, b+560, b+112, b+96, b+80, 0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[106])) = 7
	*(*int64)(unsafe.Add(a, _consts[107])) = 0
	av = b + 560
	cb = 3
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[19]))))
	P = aw * 12
	y = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[20])))
	cc = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[21])))
	if uint32(cc) <= uint32(y) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[20]))) = y + ax
	cd = *(*int32)(unsafe.Add(a, _consts[22]))
	ce = 7
	*(*uint8)(unsafe.Add(a, uint32(cd+int32(uint32(y)>>4)))) = uint8(ce)
	z = y
w:
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_convert_i32_u(z)
	cg = 0
	ch = *(*int32)(unsafe.Add(a, _consts[2]))
	A = ch + z
	*(*uint16)(unsafe.Add(a, uint32(A)+2)) = uint16(cb)
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(cg)
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = 65536
	ay = z + 16
	az = 2147483647
	if uint32(ay) < uint32(az) {
		goto x
	}
	aA = az
y:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aA
	cX = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cY
	db = *(*float64)(unsafe.Add(a, uint32(b)+624))
	k = E + base.I32_trunc_sat_f64_u(db)
	W = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = W
	ci = 2
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(ci)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = W
	cj = 514
	*(*uint16)(unsafe.Add(a, uint32(k)+17)) = uint16(cj)
	aB = 3
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aB)
	ck = 0
	cl = m.G0
	f = cl - 32
	m.G0 = f
	cm = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[108])))
	Q = Fn2633(m, n, n)
	a = m.M
	aC = n << (uint(aB) % 32)
	if aC == ck {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	cn = *(*int32)(unsafe.Add(a, uint32(R+Q)+4))
	base.MemoryCopy(m, R+cn, R+63984, aC)
z:
	if n < 1 {
		goto A
	}
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[2]))
	S = 63984
	T = co
	U = cp
B:
	a6 = *(*int64)(unsafe.Add(a, uint32(U+S)))
	if a6&-8796093022208 != -1618481116086272 {
		aD = U
		goto C
	}
	cq = Fn2642(m, base.I32_wrap_i64(a6))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(cq)
	a7 = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a7
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = a7
	cZ = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = cZ
	Fn2639(m, Q, T, f)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, _consts[2]))
	aD = cr
C:
	aE = T + 1
	if n != aE {
		S = S + 8
		T = aE
		U = aD
		goto B
	}
A:
	m.G0 = f + 32
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(Q)
	a8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c2
	Fn1500(m, b+560, b+64, 1049752, b+48)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, _consts[109])) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, _consts[110])) = c4
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h
	a9 = 4679030006117040128
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a9
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
	Fn1413(m, b+560, b+32, b+16, b)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[111])) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[112])) = c6
	m.G0 = b + 640
	return
c:
	bg = Fn2564(m, Y, 37)
	a = m.M
	p = bg
	goto d
e:
	bo = Fn2564(m, ad, 7)
	a = m.M
	r = bo
	goto f
g:
	ag = ae
	goto h
i:
	bv = Fn2564(m, aj, 7)
	a = m.M
	u = bv
	goto j
k:
	am = ak
	goto l
a:
	return
q:
	bN = Fn2564(m, ar, 72)
	a = m.M
	i = bN
	goto r
t:
	bT = *(*int32)(unsafe.Add(a, uint32(O)+4))
	j = *(*int64)(unsafe.Add(a, uint32(au+bT+0)))
	if j == 0 {
		aO = 0
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = aO
		*(*int64)(unsafe.Add(a, uint32(d))) = aO
		goto b
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(d))) = j
		goto b
	}
	if j&4398046511104 != 0 {
		Fn2543(m, d, j)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto b
v:
	cf = Fn2564(m, ax, 7)
	a = m.M
	z = cf
	goto w
x:
	aA = ay
	goto y
}
func Fn1105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, aK, aL, aM, aN, aO, H, I, J, K, L, p, N, O, aP, aQ int64
	var aR, aS, P, Q, aT, aU, R, S, aV, aW, aX, aY, T, aZ, U, V int64
	var W, a0, a1, X, Y, a2, a3, Z, a4, a5, a6, h, a7, a8, i, aa int64
	var ab, a9, ba, bb, ac, j, ad, bc, bd, be, bf, bg, bh, bi, bj, ae int64
	var af, bk, bl, bm, bn, ag, bo, bp, ah, ai, bq, br, bs, bt, bu, bv int64
	var aj, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int64
	var bI, b, bJ, ak, al, am, u, q, bK, bL, bM, v, bN, bO, bP, an int32
	var bQ, w, ao, ap, bR, l, x, aq, bS, bT, bU, bV, ar, as, y, r int32
	var bW, bX, bY, bZ, n, b0, at, s, au, b1, z, b2, b3, av, d, aw int32
	var b4, b5, A, B, C, ax, k, f, ay, b6, b7, az, b8, b9, ca, cb int32
	var aA, cc, cd, ce, c, aB, D, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var E, aC, co, o, aD, aE, t, F, cp int32
	var aF, cq, g, cr, cs, ct, cu, cv, aG, aH, cw, aI, aJ, cx, cy, G float64
	_, _, _ = b2, cd, ci
	e = 0
	bI = m.G0
	b = bI - 656
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	bJ = 1
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	al = 41
	am = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<(uint(bJ)%32))+uint32(_consts[19]))))
	u = ak * 12
	q = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[20])))
	bK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[21])))
	if uint32(bK) <= uint32(q) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[20]))) = q + am
	bL = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(bL+int32(uint32(q)>>4)))) = uint8(al)
	v = q
s:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 41
	aF = base.F64_convert_i32_u(v)
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aF
	bN = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bN != 0 {
		goto m
	}
	cq = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(cq) != 0 {
		goto m
	}
	p = -2251799813685248
e:
	bR = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(l+v))) = p
	x = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if x&-129 == 67 {
		goto c
	}
	if x < 6 {
		goto c
	}
	cr = *(*float64)(unsafe.Add(a, uint32(l5)))
	aq = 0
	if base.B2i32(x != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cr) != aq) == aq {
		goto c
	}
	N = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = N
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = O
	aP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = O
	Fn1215(m, b+640, b+400, b+384)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_eq(cs, float64(0)) != 0 {
		goto c
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aS
	Fn1256(m, l0, b+368)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = P
	Q = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Q
	aT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = P
	Fn1266(m, b+576, b+352, b+336, 1689480292)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = R
	S = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = S
	aV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = R
	aX = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aY
	Fn1353(m, b+640, b+320, b+304, b+288, 10)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
c:
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[19]))))
	y = ar * 12
	r = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[20])))
	bW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[21])))
	if uint32(bW) <= uint32(r) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[20]))) = r + as
	bX = *(*int32)(unsafe.Add(a, _consts[22]))
	bY = 72
	*(*uint8)(unsafe.Add(a, uint32(bX+int32(uint32(r)>>4)))) = uint8(bY)
	n = r
u:
	b0 = 0
	at = *(*int32)(unsafe.Add(a, _consts[2]))
	s = at + n
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 4
	au = n + 16
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	base.MemoryFill(m, at+au, int32(0), int32(32))
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(n)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = V
	W = T & 4294967295
	if W == V {
		A = bR
		goto v
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a1
	Fn1559(m, b+640, b+272)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	z = b + 256
	b2 = 0
	b3 = m.G0
	av = 48
	d = b3 - av
	m.G0 = d
	ct = *(*float64)(unsafe.Add(a, uint32(z)))
	a2 = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a3
	aw = base.I32_trunc_sat_f64_u(ct)
	Fn2639(m, aw, 4, d+16)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, _consts[33]))
	b5 = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_s(b4 - b5)
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Z
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = a4
	Fn2639(m, aw, 5, d)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, _consts[114])) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, _consts[115])) = a6
	m.G0 = d + av
	cu = *(*float64)(unsafe.Add(a, uint32(b)+576))
	A = base.I32_trunc_sat_f64_u(cu)
v:
	B = l + A
	cv = *(*float64)(unsafe.Add(a, uint32(l0)))
	C = l + base.I32_trunc_sat_f64_u(cv)
	ax = 0
	k = ax
	f = ax
n:
	if W != 72 {
		goto w
	}
	ay = *(*int32)(unsafe.Add(a, uint32(C)))
	if ay <= f {
		goto f
	}
	if uint32(ay) <= uint32(f) {
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(b6) <= uint32(f) {
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	h = *(*int64)(unsafe.Add(a, uint32(l+b7+f<<3)))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h
h:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bx
	o = f + 1
i:
	by = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	G = base.F64_convert_i32_s(k)
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = G
	aD = k + 1
	if -1 < k {
		t = k
		goto y
	}
	if base.F64_gt(G, float64(0)) != 0 {
		goto z
	}
	aE = 0
A:
	t = aE
y:
	if aD < k {
		goto B
	}
	F = aD
C:
	if 2147483646 < uint32(t) {
		goto o
	}
	if base.F64_ne(G, base.F64_convert_i32_u(t)) != 0 {
		goto o
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	Fn2639(m, n, t, b)
	a = m.M
	k = F
	f = o
	goto n
r:
	bM = Fn2564(m, am, al)
	a = m.M
	v = bM
	goto s
m:
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aK&4294967167 != 67 {
		goto D
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aM
E:
	g = *(*float64)(unsafe.Add(a, uint32(b)+512))
	H = *(*int64)(unsafe.Add(a, uint32(b)+520))
	I = H + -1
	if 3 < uint64(I) {
		goto j
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto F
	}
	J = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(J) {
		goto G
	}
	K = J
H:
	p = K
	goto e
D:
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aO
	Fn1106(m, b+512, b+416)
	a = m.M
	bO = m.ExcPending
	if bO == 0 {
		goto E
	}
a:
	return
j:
	p = H<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto e
F:
	if base.F64_ge(g, float64(0)) == 0 {
		goto I
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto j
	}
I:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto p
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto p
	}
	ap = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
J:
	p = base.I64_extend_i32_u(ap) | -2212217395085312
	goto e
G:
	K = 9221120237041090560
	goto H
p:
	bP = 0
	an = Fn2542(m, bP, 4)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, _consts[2]))
	w = an + bQ
	L = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(w))) = base.F64_lt(g, float64(0))
	if uint64(L) < 4294967296 {
		goto K
	}
	ao = 2
L:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ao
	ap = an
	goto J
K:
	ao = 1
	goto L
t:
	bZ = Fn2564(m, as, 72)
	a = m.M
	n = bZ
	goto u
g:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aj
	goto h
f:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if bb != 0 {
		goto M
	}
	if A == 0 {
		goto N
	}
M:
	cd = 0
	ce = m.G0
	c = ce - 16
	m.G0 = c
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	cw = *(*float64)(unsafe.Add(a, _consts[115]))
	D = aB + base.I32_trunc_sat_f64_u(cw)
	cf = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(cf) < 5 {
		goto O
	}
	cg = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if 4 < uint32(cg) {
		goto P
	}
O:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(c))) = ac
d:
	ci = 0
	bc = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, _consts[114])) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, _consts[115])) = bd
	m.G0 = c + 16
	be = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bf
	Fn1107(m, b+640, b+208)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
N:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bh
	Fn1256(m, b+640, b+192)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bj
	ae = 4674186657396686848
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = af
	bk = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	bm = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bn
	Fn1353(m, b+640, b+176, b+160, b+144, 10)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 41
	*(*float64)(unsafe.Add(a, uint32(l0))) = aF
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(ag+-1) {
		goto Q
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l1)))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) == 1 {
		goto q
	}
b:
	m.G0 = b + 656
	return
w:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a8
	Fn1072(m, b+528, b+240)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(b9) < 3 {
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(ca) <= 2 {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(B)+4))
	i = *(*int64)(unsafe.Add(a, uint32(l+cb)+16))
	if i == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(i) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i
l:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(ab+-1) {
		goto S
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+448))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) != 1 {
		o = f
		goto i
	}
	goto f
x:
	if h&4398046511104 != 0 {
		az = b + 640
		*(*int64)(unsafe.Add(a, uint32(az)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(az))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
k:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aa
	goto l
R:
	if i&4398046511104 != 0 {
		aA = b + 448
		*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aA))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto l
S:
	if ab == 0 {
		o = f
		goto i
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ba
	cc = Fn2548(m, b+224)
	a = m.M
	if cc == 0 {
		o = f
		goto i
	}
	goto f
P:
	ch = *(*int32)(unsafe.Add(a, uint32(D)+4))
	j = *(*int64)(unsafe.Add(a, uint32(aB+ch)+32))
	if j == 0 {
		ad = 0
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = ad
		*(*int64)(unsafe.Add(a, uint32(c))) = ad
		goto d
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(c))) = j
		goto d
	}
	if j&4398046511104 != 0 {
		Fn2543(m, c, j)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto d
q:
	cx = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cx) == 57600 {
		goto b
	}
	ah = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ai
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	Fn1266(m, b+640, b+112, b+96, 132808088)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if E&-129 == 67 {
		goto b
	}
	if E < 6 {
		goto b
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+640))
	aC = 0
	if base.B2i32(E != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cy) != aC) == aC {
		goto b
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	Fn1275(m, b+608, b+80, b+64)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto b
Q:
	if ag == 0 {
		goto b
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bp
	cm = Fn2548(m, b+128)
	a = m.M
	if cm == 0 {
		goto b
	}
	goto q
z:
	aE = -1
	goto A
B:
	F = 2147483647
	goto C
o:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bH
	Fn1253(m, b+640, b+48, b+32, b+16)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	k = F
	f = o
	goto n
}
func Fn1155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var al, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, am, y, bw, bx, by int64
	var an, z, bz, bA, bB, ao, ap, aq, A, bC, bD, bE, ar, B, bF, bG int64
	var bH, as, at, C, au, D, bI, bJ, bK, av, E, bL, bM, bN, aw, ax int64
	var bO, b, c, F, Q, h, ay, bP, G, H, az, aA, r, R, aB, aC int32
	var S, aD, aE, aF, e, aG, bQ, aH, aI, aJ, s, I, J, T, U, V int32
	var aK, aL, bR, aM, bS, W, aN, aO, bT, aP, f, bU, g, aQ, bV, aR int32
	var aS, i, t, u, bW, aT, bX, aU, X, bY, bZ, aV, aW, j, K, Y int32
	var Z, aa, aX, aY, b0, b1, ab, ac, aZ, b2, a0, a1, a2, b3, b4, a3 int32
	var a4, a5, k, L, ad, ae, af, a6, a7, b5, b6, ag, v, b7, b8, N int32
	var a8, a9, l, O, ah, ai, aj, ba, bb, b9, ca, ak, w int32
	var cb, P, n, d, bc, o, cc, cd, bd, p, q, be, bf, bg, bh, bi float64
	var bj, x, bk, bl, ce float64
	_ = bU
	al = 0
	bO = m.G0
	b = bO - 512
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = al
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	cb = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = base.I32_trunc_sat_f64_u(cb)
	h = F + Q
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if ay != -1 {
		e = ay
		goto f
	}
	P = float64(0)
	bP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(F+(bP-G)+-4)))
	if H < 0 {
		d = P
		goto b
	}
	if 83 <= c {
		goto q
	}
	r = 1
e:
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if -1 < R {
		goto r
	}
	if H < G {
		d = P
		goto b
	}
	n = base.F64_floor(base.F64_div(base.F64_convert_i32_s(H-G), base.F64_convert_i32_u(r)))
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto g
	}
	S = base.I32_trunc_sat_f64_s(n)
s:
	if S < 0 {
		d = P
		goto b
	}
	aD = S
t:
	d = base.F64_convert_i32_u(aD)
b:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto h
	}
	e = base.I32_trunc_sat_f64_s(d)
f:
	if e == 0 {
		goto u
	}
	aG = 0
	bc = *(*float64)(unsafe.Add(a, uint32(l4)))
	if aG < e {
		goto v
	}
	v = aG
	x = base.F64_convert_i32_u(Q)
c:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 0
	bk = base.F64_convert_i32_s(e)
	bl = base.F64_convert_i32_s(v)
	if c != 195 {
		goto w
	}
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bl
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bk
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = au
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = D
	bI = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	Fn1605(m, b+432, b+96, b+80, b+64)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
x:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	N = base.I32_trunc_sat_f64_u(bc)
	Fn2647(m, b+496, N, b+48)
	a = m.M
	ce = *(*float64)(unsafe.Add(a, uint32(b)+496))
	a8 = base.I32_trunc_sat_f64_s(ce)
	a9 = 0
	if a9 < a8 {
		goto y
	}
	l = a9
z:
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = O + N
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(ai) <= uint32(l) {
		ak = O
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(aj) <= uint32(l) {
		ak = O
		goto i
	}
	if uint32(ai) < uint32(aj) {
		goto A
	}
	ba = aj
B:
	bb = (ba - l) << 3
	if bb == 0 {
		goto C
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	base.MemoryFill(m, O+b9+l<<3, int32(0), bb)
C:
	ca = *(*int32)(unsafe.Add(a, _consts[2]))
	ak = ca
i:
	*(*int32)(unsafe.Add(a, uint32(ak+N))) = l
	w = N
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(w)
	m.G0 = b + 512
	return
q:
	if !(85 <= uint32(c)) {
		r = 2
		goto e
	}
	if !(87 <= uint32(c)) {
		r = 4
		goto e
	}
	if c == 90 {
		goto D
	}
	az = 8
E:
	if c == 89 {
		goto F
	}
	aA = az
G:
	r = aA
	goto e
D:
	az = 4
	goto E
F:
	aA = 2
	goto G
g:
	if base.F64_lt(n, float64(0)) != 0 {
		goto H
	}
	aB = 2147483647
I:
	if base.F64_ne(n, n) != 0 {
		goto J
	}
	aC = aB
K:
	S = aC
	goto s
r:
	if R*r+G <= H {
		aD = R
		goto t
	}
	d = P
	goto b
H:
	aB = -2147483648
	goto I
J:
	aC = 0
	goto K
h:
	if base.F64_lt(d, float64(0)) != 0 {
		goto L
	}
	aE = 2147483647
M:
	if base.F64_ne(d, d) != 0 {
		goto N
	}
	aF = aE
O:
	e = aF
	goto f
L:
	aE = -2147483648
	goto M
N:
	aF = 0
	goto O
v:
	cd = *(*float64)(unsafe.Add(a, uint32(l2)))
	aN = F + base.I32_trunc_sat_f64_u(cd)
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+6)))
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+4)))
	aP = 0
	bd = *(*float64)(unsafe.Add(a, uint32(l3)))
	f = base.I32_trunc_sat_f64_u(bc)
	p = base.F64_convert_i32_u(Q)
	bU = base.B2i32(c != 195)
	g = aP
P:
	aQ = g
Q:
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bv
	Fn1138(m, b+496, b+416, b+400, 2, aQ)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto j
	}
	i = base.I32_trunc_sat_f64_s(q)
R:
	if i == -1 {
		v = g
		x = p
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[117]))
	if e <= t {
		v = g
		x = p
		goto c
	}
	if i != g {
		goto S
	}
	u = t + 1
	if base.B2i32(bT&144 == aP)|base.B2i32(c != 67)|base.B2i32(e <= u) != 0 {
		X = u
		goto T
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(h+u<<1)+4)))
	if uint32((bW+8192)&65535) < 64512 {
		goto U
	}
	aT = t + 2
V:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(h+t<<1)+4)))
	if bX&64512 != 55296 {
		goto W
	}
	aU = aT
X:
	X = aU
T:
	if e <= X {
		v = g
		x = p
		goto c
	}
	aQ = X
	goto Q
u:
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	Fn1138(m, b+496, b+32, b+16, 2, 0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto k
	}
	aJ = base.I32_trunc_sat_f64_s(o)
Y:
	cc = *(*float64)(unsafe.Add(a, uint32(l4)))
	s = base.I32_trunc_sat_f64_u(cc)
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	T = J + s
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(U) <= uint32(I) {
		W = J
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(V) <= uint32(I) {
		W = J
		goto l
	}
	if uint32(U) < uint32(V) {
		goto Z
	}
	aK = V
aa:
	aL = (aK - I) << 3
	if aL == 0 {
		goto ab
	}
	bR = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aM = 0
	base.MemoryFill(m, J+bR+aM, aM, aL)
ab:
	bS = *(*int32)(unsafe.Add(a, _consts[2]))
	W = bS
l:
	*(*int32)(unsafe.Add(a, uint32(W+s))) = I
	if aJ != -1 {
		w = s
		goto d
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	Fn2647(m, b+496, s, b)
	a = m.M
	w = s
	goto d
a:
	return
k:
	if base.F64_lt(o, float64(0)) != 0 {
		goto ac
	}
	aH = 2147483647
ad:
	if base.F64_ne(o, o) != 0 {
		goto ae
	}
	aI = aH
af:
	aJ = aI
	goto Y
ac:
	aH = -2147483648
	goto ad
ae:
	aI = 0
	goto af
Z:
	aK = U
	goto aa
ag:
	v = i
	x = p
	goto c
S:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 0
	be = base.F64_convert_i32_s(t)
	bf = base.F64_convert_i32_s(g)
	if c != 195 {
		goto ah
	}
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = be
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = am
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = y
	bw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	bx = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = by
	Fn1605(m, b+432, b+336, b+320, b+304)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
ai:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	Fn2647(m, b+496, f, b+288)
	a = m.M
	bg = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_le(bd, base.F64_trunc(bg)) != 0 {
		goto aj
	}
	if aO == 0 {
		goto m
	}
	ac = F
	aZ = aO
ak:
	b2 = *(*int32)(unsafe.Add(a, _consts[118]))
	a0 = ac + b2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if a1 == -1 {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	if a2 == -1 {
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 0
	bh = base.F64_convert_i32_s(a2)
	bi = base.F64_convert_i32_s(a1)
	if c != 195 {
		goto al
	}
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bi
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bh
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aq
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = A
	bC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	bD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bE
	Fn1605(m, b+432, b+208, b+192, b+176)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
am:
	as = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	Fn2647(m, b+496, f, b+160)
	a = m.M
an:
	bj = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_le(bd, base.F64_trunc(bj)) != 0 {
		goto ao
	}
	a3 = aZ + -1
	if a3 == 0 {
		goto m
	}
	ac = ac + 8
	aZ = a3
	goto ak
j:
	if base.F64_lt(q, float64(0)) != 0 {
		goto ap
	}
	aR = 2147483647
aq:
	if base.F64_ne(q, q) != 0 {
		goto ar
	}
	aS = aR
as:
	i = aS
	goto R
ap:
	aR = -2147483648
	goto aq
ar:
	aS = 0
	goto as
U:
	aT = u
	goto V
W:
	aU = u
	goto X
ah:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = be
	an = 67
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = an
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = z
	bz = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	bA = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bB
	Fn1094(m, b+432, b+384, b+368, b+352)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto ai
m:
	if i < e {
		g = i
		goto P
	}
	goto ag
aj:
	aV = base.I32_trunc_sat_f64_s(bg)
	aW = 0
	if aW < aV {
		goto at
	}
	j = aW
au:
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = K + f
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(Z) <= uint32(j) {
		ab = K
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(aa) <= uint32(j) {
		ab = K
		goto o
	}
	if uint32(Z) < uint32(aa) {
		goto av
	}
	aX = aa
aw:
	aY = (aX - j) << 3
	if aY == 0 {
		goto ax
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	base.MemoryFill(m, K+b0+j<<3, int32(0), aY)
ax:
	b1 = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = b1
o:
	*(*int32)(unsafe.Add(a, uint32(ab+f))) = j
	w = f
	goto d
at:
	j = aV
	goto au
av:
	aX = Z
	goto aw
ao:
	a4 = base.I32_trunc_sat_f64_s(bj)
	a5 = 0
	if a5 < a4 {
		goto ay
	}
	k = a5
az:
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	ad = L + f
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(ae) <= uint32(k) {
		ag = L
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if uint32(af) <= uint32(k) {
		ag = L
		goto p
	}
	if uint32(ae) < uint32(af) {
		goto aA
	}
	a6 = af
aB:
	a7 = (a6 - k) << 3
	if a7 == 0 {
		goto aC
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	base.MemoryFill(m, L+b5+k<<3, int32(0), a7)
aC:
	b6 = *(*int32)(unsafe.Add(a, _consts[2]))
	ag = b6
p:
	*(*int32)(unsafe.Add(a, uint32(ag+f))) = k
	w = f
	goto d
n:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	Fn2647(m, b+496, f, b+272)
	a = m.M
	goto an
al:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bi
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bh
	ar = 67
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ar
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = B
	bF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	bG = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bH
	Fn1094(m, b+432, b+256, b+240, b+224)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto am
ay:
	k = a4
	goto az
aA:
	a6 = ae
	goto aB
w:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bl
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bk
	av = 67
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = av
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = E
	bL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	bM = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bN
	Fn1094(m, b+432, b+144, b+128, b+112)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto x
y:
	l = a8
	goto z
A:
	ba = ai
	goto B
}
func Fn1224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a9, b, ba, X, bb, bc, bd, be, Y, bf, bg, i, Z, aa, bh, c int32
	var ab, ac, ad, bi, bj, s, d, n, E, F, j, ae, t, af, bk, bl int32
	var ag, ah, o, G, bm, ai, bn, aj, H, I, u, ak, al, am, v, J int32
	var w, bo, an, p, ao, ap, bp, aq, ar, bq, as, K, br, bs, at, L int32
	var au, av, q, aw, bt, bu, N, O, P, bv, ax, bw, k, bx, ay, by int32
	var bz, bA, x, Q, bB, bC, az, aA, aB, aC, aD, y, bD, R, S, bE int32
	var aE, aF, bF, z, aG, bG, aH, aI, bH, aJ, aK, T, U, bI, r, aL int32
	var aM, aN, aO, aP, bJ, bK, aQ, aR, bL, aS, aT, aU, bM, bN, aV, bO int32
	var bP, bQ, bR, bS, aW, aX int32
	var bT, bU, aY, bV, bW, bX, bY, bZ, b0, b1, V, aZ, b2, f, a0, A int64
	var b3, b4, b5, b6, a1, b7, b8, a2, b9, ca, a3, cb, cc, a4, cd, ce int64
	var cf, cg, ch, a5, a6, B int64
	var ci, cj, a7, C, ck, a8, g, cl, h, l, cm, W, D, e float64
	a9 = m.G0
	b = a9 - 256
	m.G0 = b
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bU
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aY
	bV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bV
	X = base.I32_wrap_i64(aY)
	if X == 7 {
		goto f
	}
	if X != 33 {
		goto q
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bX
	Fn1258(m, b+224, b+176)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+232))
	ci = *(*float64)(unsafe.Add(a, uint32(b)+224))
	V = bY
	a7 = ci
r:
	if base.I32_wrap_i64(V) == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = a7
s:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aZ
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b2
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = base.I32_trunc_sat_f64_u(C)
	Z = 2147483647
	if uint32(i) < uint32(Z) {
		goto t
	}
	aa = Z
u:
	bh = 0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a0 = f & 4294967295
	ck = *(*float64)(unsafe.Add(a, uint32(b)+208))
	A = aZ
	a8 = ck
	ab = bh
v:
	g = float64(0)
	if A == 0 {
		e = g
		goto c
	}
	ac = base.I32_trunc_sat_f64_u(a8)
	if A != 7 {
		goto w
	}
	if ac == 0 {
		e = g
		goto c
	}
w:
	ad = base.I32_wrap_i64(A)
	if ad == 7 {
		goto x
	}
	if ad == 33 {
		e = g
		goto c
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b4
	Fn1256(m, b+192, b+144)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
y:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bj != 7 {
		e = g
		goto c
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+192))
	s = base.I32_trunc_sat_f64_u(cl)
	if s == 0 {
		goto a
	}
	d = c + s
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if n != 0 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = E * 20
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = F + j
	if a0 != 5 {
		goto A
	}
	if F < 1 {
		goto a
	}
	t = j
B:
	af = c + t
	bk = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if bk != aa {
		goto C
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(af+18))))
	if bl&255 == 5 {
		k = t
		goto d
	}
C:
	ag = t + 20
	if ag < ae {
		t = ag
		goto B
	}
a:
	aV = c + s
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(aV)+5)))
	if a5 == 0 {
		goto D
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	B = a5
	D = base.F64_convert_i32_s(bO)
E:
	aW = base.I32_trunc_sat_f64_u(D)
	if base.B2i32(B != 7)|base.B2i32(aW != 0) != 1 {
		goto F
	}
	if aW == ac {
		e = g
		goto c
	}
F:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = D
	aX = ab + 1
	if aX != 10000 {
		A = B
		a8 = D
		ab = aX
		goto v
	}
	e = g
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 256
	return
g:
	Fn1453(m, b+240, ba)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	goto s
f:
	be = *(*int32)(unsafe.Add(a, _consts[2]))
	cj = *(*float64)(unsafe.Add(a, uint32(b)+240))
	Y = be + base.I32_trunc_sat_f64_u(cj)
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(Y)+5)))
	bf = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	V = b1
	a7 = base.F64_convert_i32_s(bf)
	goto r
q:
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b0
	Fn1256(m, b+240, b+160)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bd != 7 {
		goto g
	}
	goto f
b:
	return
t:
	aa = i
	goto u
x:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b6
	goto y
h:
	aM = aL & 65535
	if aM != 0 {
		goto G
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = r * 20
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c+aN+aO+16))))
	if aP&1 == 0 {
		aR = aP
		goto i
	}
	aS = aO + 8
	aT = aN
H:
	aU = *(*int32)(unsafe.Add(a, uint32(c+aS+aT)+4))
	if aU == 0 {
		goto j
	}
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(aU)
	a4 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a4
	cd = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ch
	Fn1728(m, b+240, b+32, b+16, b)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	e = float64(1)
	goto c
e:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	r = U + -1
	aL = bI
	goto h
k:
	if T == 0 {
		goto a
	}
	U = T
	goto e
l:
	if base.F64_lt(l, float64(0)) != 0 {
		goto I
	}
	aJ = 2147483647
J:
	if base.F64_ne(l, l) != 0 {
		goto K
	}
	aK = aJ
L:
	T = aK
	goto k
z:
	if a0 != 5 {
		goto M
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if ay == 0 {
		goto a
	}
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[119]))
	bA = *(*int32)(unsafe.Add(a, uint32(c+bz+n*24)+8))
	x = c + 17 + bA
	Q = by
N:
	bB = *(*int32)(unsafe.Add(a, uint32(x+-5)))
	if bB != i {
		goto O
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bC&255 == 5 {
		r = Q
		aL = n
		goto h
	}
O:
	az = Q + 1
	if ay != az {
		x = x + 12
		Q = az
		goto N
	}
	goto a
d:
	if k == 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = base.F64_add(base.F64_div(base.F64_convert_i32_s(k-bx), float64(20)), float64(1))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto l
	}
	T = base.I32_trunc_sat_f64_s(l)
	goto k
A:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ah&8 != 0 {
		goto P
	}
	if F < 1 {
		goto a
	}
	o = j
Q:
	G = c + o
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	if bm != l3 {
		goto R
	}
	ai = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if ai == i {
		k = o
		goto d
	}
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(G+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(ai)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a1
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b8
	bn = Fn2655(m, b+64, b+48)
	a = m.M
	if bn != 0 {
		k = o
		goto d
	}
R:
	aj = o + 20
	if aj < ae {
		o = aj
		goto Q
	}
	goto a
P:
	if ah&32 == 0 {
		goto S
	}
	H = c + j
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+19)))
	u = I & 31
	ak = int32(1) << (uint(I) % 32)
	if ak < 16 {
		v = 0
		goto m
	}
	if 15 < uint32(u) {
		goto T
	}
	h = base.F64_convert_i32_u(int32(5) << (uint(u) % 32))
U:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto n
	}
	v = base.I32_trunc_sat_f64_s(h)
m:
	J = int32(int64(H) + int64(int32(20)<<(uint(I)%32)))
	if v == 0 {
		goto V
	}
	base.MemoryFill(m, J, int32(0), v)
V:
	if E < 1 {
		goto W
	}
	w = 0
X:
	bo = *(*int32)(unsafe.Add(a, uint32(H+w*20)))
	an = bo
Y:
	p = an & int32(int64(int32(2)<<(uint(u)%32))+int64(int32(-1)))
	if ak < 32769 {
		goto Z
	}
	ao = 2
	ap = J + int32(uint32(p)>>(uint(ao)%32))*20 + p<<(uint(ao)%32)&12
	bp = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bp != 0 {
		goto o
	}
	aq = w + 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	K = aq
aa:
	if K != E {
		w = K
		goto X
	}
W:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	bs = br & 223
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bs)
S:
	at = c + j
	L = int32(*(*uint8)(unsafe.Add(a, uint32(at)+19)))
	au = int32(int64(at) + int64(int32(20)<<(uint(L)%32)))
	av = l3
ab:
	q = av & int32(int64(int32(2)<<(uint(L)%32))+int64(int32(-1)))
	if int32(1)<<(uint(L)%32) < 32769 {
		goto ac
	}
	aw = 2
	bt = *(*int32)(unsafe.Add(a, uint32(au+int32(uint32(q)>>(uint(aw)%32))*20+q<<(uint(aw)%32)&12)))
	N = bt
ad:
	if N == 0 {
		goto a
	}
	O = j + -20 + N*20
	P = c + O
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	if bv != l3 {
		goto ae
	}
	ax = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ax == i {
		k = O
		goto d
	}
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(P)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(ax)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a2
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ca
	bw = Fn2655(m, b+96, b+80)
	a = m.M
	if bw != 0 {
		k = O
		goto d
	}
ae:
	av = q + 1
	goto ab
n:
	if base.F64_lt(h, float64(0)) != 0 {
		goto af
	}
	al = 2147483647
ag:
	if base.F64_ne(h, h) != 0 {
		goto ah
	}
	am = al
ai:
	v = am
	goto m
T:
	h = base.F64_convert_i32_s(int32(10) << (uint(u) % 32))
	goto U
af:
	al = -2147483648
	goto ag
ah:
	am = 0
	goto ai
aj:
	as = w + 1
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(as)
	K = as
	goto aa
o:
	an = p + 1
	goto Y
Z:
	ar = J + p>>3*20 + p<<1&14
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if bq == 0 {
		goto aj
	}
	goto o
ac:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(au+q>>3*20+q<<1&14))))
	N = bu
	goto ad
M:
	if n == 1 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[119]))
	aB = n * 24
	aC = aA + aB
	aD = c + aC
	y = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+6)))
	if 11 < uint32(y) {
		goto ak
	}
	if y == 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	R = c + bD + 8
	S = 0
al:
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if bE == l3 {
		goto am
	}
	aE = S + 1
	if y != aE {
		R = R + 12
		S = aE
		goto al
	}
	goto a
p:
	bG = *(*int32)(unsafe.Add(a, uint32(c+aG+aB)+8))
	aH = c + bG + z*12
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI == i {
		U = z
		goto e
	}
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(aH+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(aI)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	cb = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cc
	bH = Fn2655(m, b+128, b+112)
	a = m.M
	if bH == 0 {
		goto a
	}
	U = z
	goto e
am:
	z = S + 1
	aG = aA
	goto p
ak:
	aF = Fn1627(m, aC, y, l3)
	a = m.M
	if aF == 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, _consts[119]))
	z = aF
	aG = bF
	goto p
I:
	aJ = -2147483648
	goto J
K:
	aK = 0
	goto L
j:
	cm = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_eq(cm, float64(0)) != 0 {
		e = float64(1)
		goto c
	}
	Fn2562(m, 42, 3320)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = r<<3 + r&-8 + 8
	aT = bL
	goto H
i:
	if aR&8 != 0 {
		e = g
		goto c
	}
	goto j
G:
	bJ = *(*int32)(unsafe.Add(a, _consts[119]))
	bK = *(*int32)(unsafe.Add(a, uint32(c+bJ+aM*24)+8))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+bK+r*12+16))))
	if aQ&1 != 0 {
		goto an
	}
	aR = aQ
	goto i
D:
	bP = Fn1369(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	if bP == s {
		W = float64(0)
		goto ao
	}
	bR = Fn1369(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	W = base.F64_convert_i32_u(bR)
ao:
	a6 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a6
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = W
	B = a6
	D = W
	goto E
}
func Fn1238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, am, an, ao, ap, r, s, aq, ar, t, u, as, at, v, au, av int64
	var w, x, aw, ax, ay, az, y, z, aA, aB, A, aC, aD, B, C, aE int64
	var aF, D, E, aG, aH, F, G, aI, aJ, aK, aL, H, I, aM, aN, J int64
	var aO, aP, K, L, aQ, aR, N, O, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, b, bb, bc, bd, P, Q, R, be, o, bf, bg, S, T, U, bh int32
	var p, bi, V, W, X, bj, Y, Z, aa, bk, bl, ab, ac, ad, bm, q int32
	var bn, bo, ae, bp, af, l, bq, br int32
	var d, bs, e, ag, ah, f, ai, aj, g, h, i, ak, al, n, bt, j float64
	var bu, c float64
	k = 0
	ba = m.G0
	b = ba - 736
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = k
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ap
	Fn1079(m, b+688, b+496, b+480)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	d = float64(0)
	bs = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_eq(bs, d) != 0 {
		c = d
		goto b
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = r
	s = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = s
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = r
	Fn1266(m, b+720, b+464, b+448, 378559351)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = t
	u = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = u
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = u
	Fn1215(m, b+688, b+432, b+416)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto c
	}
	R = base.I32_trunc_sat_f64_s(e)
m:
	v = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(v+-1) {
		goto n
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+720))
	ah = float64(0)
	o = base.F64_gt(ag, ah) | base.F64_lt(ag, ah) ^ 1
d:
	if o == 0 {
		goto o
	}
	if R&1 != 0 {
		c = d
		goto b
	}
o:
	w = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = x
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	Fn1266(m, b+688, b+384, b+368, -2091850227)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = az
	y = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = z
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	Fn1215(m, b+688, b+352, b+336)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto e
	}
	U = base.I32_trunc_sat_f64_s(f)
p:
	A = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(A+-1) {
		goto q
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+720))
	aj = float64(0)
	p = base.F64_gt(ai, aj) | base.F64_lt(ai, aj) ^ 1
f:
	if p == 0 {
		goto r
	}
	if U&1 != 0 {
		c = d
		goto b
	}
r:
	B = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = C
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	Fn1215(m, b+688, b+304, b+288)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto g
	}
	X = base.I32_trunc_sat_f64_s(g)
s:
	D = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = E
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	Fn1215(m, b+592, b+272, b+256)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto h
	}
	aa = base.I32_trunc_sat_f64_s(h)
t:
	if aa|X != 0 {
		c = d
		goto b
	}
	F = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = G
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	Fn1266(m, b+688, b+240, b+224, 1217607948)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aL
	H = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = I
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	Fn1215(m, b+688, b+208, b+192)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto i
	}
	ad = base.I32_trunc_sat_f64_s(i)
u:
	J = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(J+-1) {
		goto v
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+720))
	al = float64(0)
	q = base.F64_gt(ak, al) | base.F64_lt(ak, al) ^ 1
j:
	if q == 0 {
		goto w
	}
	if ad&1 != 0 {
		c = d
		goto b
	}
w:
	K = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = L
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	Fn1215(m, b+688, b+160, b+144)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	n = float64(1)
	bt = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_eq(bt, float64(0)) != 0 {
		c = n
		goto b
	}
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = N
	O = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = O
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aT
	j = *(*float64)(unsafe.Add(a, uint32(l2)))
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	Fn1266(m, b+704, b+128, b+112, 344506837)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if ae == 72 {
		goto x
	}
	if ae != 0 {
		goto y
	}
	Fn2562(m, 42, 42544)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 736
	return
c:
	if base.F64_lt(e, float64(0)) != 0 {
		goto z
	}
	P = 2147483647
A:
	if base.F64_ne(e, e) != 0 {
		goto B
	}
	Q = P
C:
	R = Q
	goto m
z:
	P = -2147483648
	goto A
B:
	Q = 0
	goto C
n:
	if base.B2i32(v == 0) != 0 {
		o = 1
		goto d
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = av
	be = Fn2548(m, b+400)
	a = m.M
	o = base.B2i32(be == 0)
	goto d
e:
	if base.F64_lt(f, float64(0)) != 0 {
		goto D
	}
	S = 2147483647
E:
	if base.F64_ne(f, f) != 0 {
		goto F
	}
	T = S
G:
	U = T
	goto p
D:
	S = -2147483648
	goto E
F:
	T = 0
	goto G
q:
	if base.B2i32(A == 0) != 0 {
		p = 1
		goto f
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aD
	bh = Fn2548(m, b+320)
	a = m.M
	p = base.B2i32(bh == 0)
	goto f
g:
	if base.F64_lt(g, float64(0)) != 0 {
		goto H
	}
	V = 2147483647
I:
	if base.F64_ne(g, g) != 0 {
		goto J
	}
	W = V
K:
	X = W
	goto s
H:
	V = -2147483648
	goto I
J:
	W = 0
	goto K
h:
	if base.F64_lt(h, float64(0)) != 0 {
		goto L
	}
	Y = 2147483647
M:
	if base.F64_ne(h, h) != 0 {
		goto N
	}
	Z = Y
O:
	aa = Z
	goto t
L:
	Y = -2147483648
	goto M
N:
	Z = 0
	goto O
i:
	if base.F64_lt(i, float64(0)) != 0 {
		goto P
	}
	ab = 2147483647
Q:
	if base.F64_ne(i, i) != 0 {
		goto R
	}
	ac = ab
S:
	ad = ac
	goto u
P:
	ab = -2147483648
	goto Q
R:
	ac = 0
	goto S
v:
	if base.B2i32(J == 0) != 0 {
		q = 1
		goto j
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aP
	bm = Fn2548(m, b+176)
	a = m.M
	q = base.B2i32(bm == 0)
	goto j
y:
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b))) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	Fn1253(m, b+688, b+32, b+16, b)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	c = n
	goto b
x:
	bu = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_gt(j, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto k
	}
	l = base.I32_trunc_sat_f64_u(j)
T:
	if 2147483646 < uint32(l) {
		goto l
	}
	if base.F64_ne(j, base.F64_convert_i32_u(l)) != 0 {
		goto l
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aX
	Fn2639(m, base.I32_trunc_sat_f64_u(bu), l, b+48)
	a = m.M
	c = n
	goto b
k:
	if base.F64_gt(j, float64(0)) != 0 {
		goto U
	}
	af = 0
V:
	l = af
	goto T
U:
	af = -1
	goto V
l:
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	Fn1253(m, b+688, b+96, b+80, b+64)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	c = n
	goto b
}
func Fn1291(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var al, bE, bF, f, bG, bH, bI, bJ, bK, am, bL, bM, bN, bO, an, ao int64
	var bP, bQ, ap, bR, bS, bT, bU, bV, bW, l, aq, bX, bY, ar, as, bZ int64
	var b0, b1, b2, b3 int64
	var b4, b, b5, b6, v, K, at, i, w, L, au, av, aw, ax, N, ay int32
	var O, n, az, aA, aB, aC, x, P, o, aD, aE, aF, Q, R, aG, aH int32
	var aI, aJ, aK, b7, S, y, aL, aM, b8, aN, z, T, b9, aO, U, aP int32
	var aQ, p, aR, aS, g, aT, c, d, A, ca, V, q, aU, aV, aW, aX int32
	var B, aY, cb, cc, aZ, a0, r, W, cd, a1, ce, a2, a3, cf, a4, C int32
	var cg, X, Y, D, a5, a6, ch, E, Z, F, ci, a7, s, a8, a9, cj int32
	var ba, bb, ck, bc, aa, cl, cm, bd, ab, be, bf, t, bg, cn, co, ac int32
	var ad, ae, cp, bh, cq, j, cr, bi, cs, ct, cu, G, af, cv, cw, bj int32
	var bk, bl, bm, bn, H, cx, ag, ah, cy, bo, bp, cz, I, bq, cA, br int32
	var bs, cB, bt, bu, ai, cC, J, h, bv, bw, bx, aj, cD, cE, cF, cG int32
	var cH, cI, by, bz, ak, cJ, cK, bA, bB int32
	var cL, e, bC, cM, u, k, bD, cN float64
	al = 0
	b4 = m.G0
	b = b4 - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = al
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b5 != 9 {
		goto g
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bF
	Fn1552(m, b+288, b+224)
	a = m.M
	cL = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.I32_trunc_sat_f64_u(cL) != 0 {
		goto g
	}
	Fn1453(m, b+240, 9)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto e
	}
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	bC = *(*float64)(unsafe.Add(a, uint32(b)+240))
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = base.I32_wrap_i64(f)
	if v == 5 {
		g = 0
		goto h
	}
	K = base.I32_trunc_sat_f64_u(e)
	at = 2147483647
	if uint32(K) < uint32(at) {
		goto p
	}
	i = at
q:
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	L = *(*int32)(unsafe.Add(a, uint32(w+K)))
	if v != 67 {
		goto r
	}
	au = 1
	av = L << (uint(au) % 32)
	if au <= av {
		goto s
	}
	p = 374761393
f:
	aR = (int32(uint32(p)>>15) ^ p) * -2048144777
	aS = (int32(uint32(aR)>>13) ^ aR) * -1028477379
	g = int32(uint32(aS)>>16) ^ aS
h:
	aT = base.I32_trunc_sat_f64_u(bC)
	if aT == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	d = c + aT
	A = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if A != 0 {
		goto t
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bK
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = bC
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	V = ca * 20
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = V + q
	if v != 5 {
		goto u
	}
	if V < 1 {
		goto a
	}
	aV = base.I32_trunc_sat_f64_u(e)
	aW = 2147483647
	if uint32(aV) < uint32(aW) {
		goto v
	}
	aX = aW
w:
	B = q
x:
	aY = c + B
	cb = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	if cb != aX {
		goto y
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aY+18))))
	if cc&255 == 5 {
		j = B
		goto c
	}
y:
	aZ = B + 20
	if aZ < aU {
		B = aZ
		goto x
	}
a:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	Fn1248(m, l0, b+16, b)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto e
	}
b:
	m.G0 = b + 304
	return
r:
	S = L + i
	if L < 4 {
		z = i
		T = 374761393
		goto z
	}
	y = i
	aL = 374761393
A:
	aM = y + 4
	b8 = *(*int32)(unsafe.Add(a, uint32(w+4+y)))
	aN = base.I32_rotl(b8*-1028477379+aL, int32(17)) * 668265263
	if y+8 <= S {
		y = aM
		aL = aN
		goto A
	}
	z = aM
	T = aN
z:
	if S == z {
		U = T
		goto B
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(w+z)+4))
	aO = -1
	U = base.I32_rotl(b9&int32(int64(aO<<(uint((S-z)<<3)%32))^int64(aO))*-1028477379+T, int32(17)) * 668265263
B:
	aP = (int32(uint32(U)>>15) ^ U) * -2048144777
	aQ = (int32(uint32(aP)>>13) ^ aP) * -1028477379
	g = int32(uint32(aQ)>>16) ^ aQ
	goto h
g:
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bJ
	Fn1248(m, l0, b+208, b+192)
	a = m.M
	b7 = m.ExcPending
	if b7 == 0 {
		goto b
	}
e:
	return
p:
	i = K
	goto q
s:
	aw = av + i
	ax = 0
	N = ax
	ay = ax
	O = 374761393
	n = i + 2
C:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(w+n+2))))
	aA = int32(int64(az&255<<(uint(N)%32)) | int64(ay))
	aB = N + 8
	if aB != 32 {
		x = aB
		P = aA
		o = O
		goto D
	}
	aC = 0
	x = aC
	P = aC
	o = base.I32_rotl(aA*-1028477379+O, int32(17)) * 668265263
D:
	aD = int32(uint32(az) >> 8)
	if aD == 0 {
		Q = x
		R = P
		goto E
	}
	aE = int32(int64(aD<<(uint(x)%32)) | int64(P))
	aF = x + 8
	if aF == 32 {
		goto F
	}
	Q = aF
	R = aE
E:
	if aw <= n {
		goto G
	}
	aI = Q
	aJ = R
	aK = o
H:
	N = aI
	ay = aJ
	O = aK
	n = n + 2
	goto C
G:
	if Q == 0 {
		p = o
		goto f
	}
	p = base.I32_rotl(R*-1028477379+o, int32(17)) * 668265263
	goto f
F:
	aG = base.I32_rotl(aE*-1028477379+o, int32(17)) * 668265263
	aH = 0
	if n < aw {
		aI = aH
		aJ = aH
		aK = aG
		goto H
	}
	p = aG
	goto f
d:
	h = J + -1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if bv != 0 {
		goto I
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bx = h * 20
	aj = c + bw + bx
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(aj+16))))
	if cD&1 != 0 {
		goto J
	}
	bD = *(*float64)(unsafe.Add(a, uint32(aj)+8))
	l = int64(*(*uint8)(unsafe.Add(a, uint32(aj)+17)))
	if l != 58 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	aq = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	Fn2652(m, b+288, b+32)
	a = m.M
	bX = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bY
	goto b
L:
	J = af + 1
	goto d
i:
	if ai != 0 {
		J = ai
		goto d
	}
	goto a
j:
	if base.F64_lt(k, float64(0)) != 0 {
		goto M
	}
	bt = 2147483647
N:
	if base.F64_ne(k, k) != 0 {
		goto O
	}
	bu = bt
P:
	ai = bu
	goto i
t:
	if v != 5 {
		goto Q
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if bi == 0 {
		goto a
	}
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[119]))
	cu = *(*int32)(unsafe.Add(a, uint32(c+ct+A*24)+8))
	G = cu + c + 17
	af = cs
R:
	cv = *(*int32)(unsafe.Add(a, uint32(G+-5)))
	if cv != base.I32_trunc_sat_f64_u(e) {
		goto S
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cw&255 == 5 {
		goto L
	}
S:
	bj = af + 1
	if bi != bj {
		G = G + 12
		af = bj
		goto R
	}
	goto a
c:
	if j == 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = base.F64_add(base.F64_div(base.F64_convert_i32_s(j-cr), float64(20)), float64(1))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto j
	}
	ai = base.I32_trunc_sat_f64_s(k)
	goto i
u:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a0&8 != 0 {
		goto T
	}
	if V < 1 {
		goto a
	}
	r = q
U:
	W = c + r
	cd = *(*int32)(unsafe.Add(a, uint32(W)))
	if cd != g {
		goto V
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if a1 == base.I32_trunc_sat_f64_u(e) {
		j = r
		goto c
	}
	am = int64(*(*uint8)(unsafe.Add(a, uint32(W+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(a1)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	bL = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bM
	ce = Fn2655(m, b+96, b+80)
	a = m.M
	if ce != 0 {
		j = r
		goto c
	}
V:
	a2 = r + 20
	if a2 < aU {
		r = a2
		goto U
	}
	goto a
v:
	aX = aV
	goto w
T:
	if a0&32 == 0 {
		goto W
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bO
	a3 = b + 288
	cf = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[2]))
	cM = *(*float64)(unsafe.Add(a, uint32(b+144)))
	C = a4 + base.I32_trunc_sat_f64_u(cM)
	cg = *(*int32)(unsafe.Add(a, uint32(C)+12))
	X = a4 + cg
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+19)))
	D = Y & 31
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	a6 = int32(1) << (uint(Y) % 32)
	if a6 < 16 {
		E = cf
		goto k
	}
	if 15 < uint32(D) {
		goto X
	}
	u = base.F64_convert_i32_u(int32(5) << (uint(D) % 32))
Y:
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto l
	}
	E = base.I32_trunc_sat_f64_s(u)
k:
	Z = int32(int64(X) + int64(int32(20)<<(uint(Y)%32)))
	if E == 0 {
		goto Z
	}
	base.MemoryFill(m, Z, int32(0), E)
Z:
	if a5 < 1 {
		goto aa
	}
	F = 0
ab:
	ci = *(*int32)(unsafe.Add(a, uint32(X+F*20)))
	a7 = ci
ac:
	s = a7 & int32(int64(int32(2)<<(uint(D)%32))+int64(int32(-1)))
	if a6 < 32769 {
		goto ad
	}
	a8 = 2
	a9 = Z + int32(uint32(s)>>(uint(a8)%32))*20 + s<<(uint(a8)%32)&12
	cj = *(*int32)(unsafe.Add(a, uint32(a9)))
	if cj != 0 {
		goto m
	}
	ba = F + 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	aa = ba
ae:
	if aa != a5 {
		F = aa
		goto ab
	}
aa:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(a3))) = an
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = an
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	cm = cl & 223
	*(*uint8)(unsafe.Add(a, uint32(C)+4)) = uint8(cm)
W:
	bd = c + q
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+19)))
	be = int32(int64(bd) + int64(int32(20)<<(uint(ab)%32)))
	bf = g
af:
	t = bf & int32(int64(int32(2)<<(uint(ab)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ab)%32) < 32769 {
		goto ag
	}
	bg = 2
	cn = *(*int32)(unsafe.Add(a, uint32(be+int32(uint32(t)>>(uint(bg)%32))*20+t<<(uint(bg)%32)&12)))
	ac = cn
ah:
	if ac == 0 {
		goto a
	}
	ad = q + -20 + ac*20
	ae = c + ad
	cp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cp != g {
		goto ai
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if bh == base.I32_trunc_sat_f64_u(e) {
		j = ad
		goto c
	}
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(bh)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	bP = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bQ
	cq = Fn2655(m, b+128, b+112)
	a = m.M
	if cq != 0 {
		j = ad
		goto c
	}
ai:
	bf = t + 1
	goto af
l:
	ch = Fn2551(m, u)
	a = m.M
	E = ch
	goto k
X:
	u = base.F64_convert_i32_s(int32(10) << (uint(D) % 32))
	goto Y
aj:
	bc = F + 1
	*(*uint16)(unsafe.Add(a, uint32(bb))) = uint16(bc)
	aa = bc
	goto ae
m:
	a7 = s + 1
	goto ac
ad:
	bb = Z + s>>3*20 + s<<1&14
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	if ck == 0 {
		goto aj
	}
	goto m
ag:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(be+t>>3*20+t<<1&14))))
	ac = co
	goto ah
Q:
	if A == 1 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, _consts[119]))
	bl = A * 24
	bm = bk + bl
	bn = c + bm
	H = int32(*(*uint16)(unsafe.Add(a, uint32(bn)+6)))
	if 11 < uint32(H) {
		goto ak
	}
	if H == 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	ag = c + cx + 8
	ah = 0
al:
	cy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cy == g {
		goto am
	}
	bo = ah + 1
	if H != bo {
		ag = ag + 12
		ah = bo
		goto al
	}
	goto a
n:
	cA = *(*int32)(unsafe.Add(a, uint32(c+bq+bl)+8))
	br = c + cA + I*12
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if bs == base.I32_trunc_sat_f64_u(e) {
		J = I
		goto d
	}
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(br+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(bs)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	bR = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bS
	cB = Fn2655(m, b+176, b+160)
	a = m.M
	if cB == 0 {
		goto a
	}
	J = I
	goto d
am:
	I = ah + 1
	bq = bk
	goto n
ak:
	bp = Fn1627(m, bm, H, g)
	a = m.M
	if bp == 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, _consts[119]))
	I = bp
	bq = cz
	goto n
M:
	bt = -2147483648
	goto N
O:
	bu = 0
	goto P
an:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bA = c + cK
	bB = h << 3
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(bA+h+bB&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b3
	cN = *(*float64)(unsafe.Add(a, uint32(bA+bB+h&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = cN
	goto b
o:
	ak = *(*int32)(unsafe.Add(a, uint32(c+by+bz)))
	if ak != 0 {
		goto ao
	}
	ar = 0
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(ak)
	if ak != 0 {
		goto aq
	}
	as = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto b
I:
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[119]))
	cG = *(*int32)(unsafe.Add(a, uint32(c+cF+bv*24)+8))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c+cG+h*12+16))))
	if cH&1 == cE {
		goto an
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	by = h<<3 + h&-8 + 8
	bz = cI
	goto o
J:
	by = bx + 8
	bz = bw
	goto o
K:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(l0))) = bD
	goto b
ao:
	ar = 6
	goto ap
aq:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b2
	Fn1739(m, l0, b+64, b+48)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn1495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, b4, b5, b6, b7, ak, al, am, an, ao, s, ap, aq, b8, b9, ca int64
	var cb, cc, ar, as, at, au, av, t, aw, ax, cd, ce, cf, ay, cg, ch int64
	var ci, cj, ck, cl, cm, az, cn, co, cp, cq, cr, cs, ct, aA, cu, cv int64
	var aB, cw, cx, cy, cz, cA, cB, aC, aD, aE, aF, aG, u, aH, aI, cC int64
	var cD, cE, cF, cG, aJ, aK, aL, aM, aN, v, aO, aP, cH, cI, cJ, cK int64
	var cL, aQ, aR, aS, aT, aU, w, aV, aW, cM, cN, cO, aX, cP, cQ, cR int64
	var cS, cT, cU, cV, cW, cX, aY, aZ, a0, a1, a2, x, a3, a4, cY, cZ int64
	var c0, y, a5, a6, c1, c2, c3, c4 int64
	var c5, b, c6, z, k, T, a7, a8, a9, U, A, c7, c8, c9, l, B int32
	var ba, da, bb, db, V, bc, bd, dc, dd, be, de, df, bf, bg, bh, W int32
	var C, dg, dh, di, n, D, bi, dj, bj, dk, X, bk, bl, dl, dm, bm int32
	var dn, E, d, F, bn, do, bo, dp, bp, bq, Y, G, dq, dr, ds, dt int32
	var H, du, dv, I, br, bs, bt, J, bu, dw, dx, dy, Z, bv, bw, bx int32
	var aa, K, dz, dA, dB, o, L, by, dC, bz, dD, ab, bA, bB, dE, dF int32
	var bC, dG, dH, bD, bE, bF, ac, N, dI, dJ, dK, p, O, bG, dL, bH int32
	var dM, ad, bI, bJ, dN, dO, bK, dP, bL, bM, bN, ae, P, dQ, dR, dS int32
	var q, Q, bO, dT, bP, dU, af, bQ, bR, dV, dW, bS, dX, dY, bT, bU int32
	var bV, ag, R, dZ, d0, d1, r, S, bW, d2, bX, d3, ah, bY, bZ, d4 int32
	var d5, b0, d6, d7 int32
	var d8, d9, e, f, ai, b1, b2, ea, aj, b3, eb, ec, g, h, i, ed float64
	var j, ee, ef float64
	c = 0
	c5 = m.G0
	b = c5 - 848
	m.G0 = b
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
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b5
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c6 != 0 {
		goto l
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(d8) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	k = z + l1
	d9 = *(*float64)(unsafe.Add(a, uint32(k)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = d9
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = base.I64_extend_i32_u(T)
	switch T + -67 {
	case 0:
		goto B
	case 1, 2, 3, 4:
		goto C
	case 5:
		goto D
	default:
	}
	if T == 195 {
		goto E
	}
C:
	Fn2562(m, 42, 33472)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = b + 848
	return
d:
	ee = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = ee
	ef = *(*float64)(unsafe.Add(a, uint32(k)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = ef
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = y
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a5
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(k)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a6
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b))) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c4
	Fn2507(m, l0, b+48, b+32, b+16, b)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto m
E:
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	bU = 72
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(bT<<1)+uint32(_consts[19]))))
	ag = bT * 12
	R = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[20])))
	dZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[21])))
	if uint32(dZ) <= uint32(R) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[20]))) = R + bV
	d0 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(d0+int32(uint32(R)>>4)))) = uint8(bU)
	r = R
G:
	S = z + r
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	cW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cX
	bW = b + 192
	j = *(*float64)(unsafe.Add(a, uint32(bW)))
	aY = *(*int64)(unsafe.Add(a, uint32(bW)+8))
	aZ = aY + -1
	if 3 < uint64(aZ) {
		goto e
	}
	switch base.I32_wrap_i64(aZ) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto H
	}
	a0 = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(a0) {
		goto I
	}
	a1 = a0
J:
	x = a1
n:
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[2]))
	b0 = d5 + r
	*(*int32)(unsafe.Add(a, uint32(b0))) = 1
	if x == 0 {
		goto K
	}
	a3 = x
L:
	*(*int64)(unsafe.Add(a, uint32(b0+d4)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(S))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(r)
	a4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a4
	cY = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c0
	Fn1293(m, b+768, b+176, b+160)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto d
l:
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	d = E + l1
	ai = *(*float64)(unsafe.Add(a, uint32(d)+56))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = base.I64_extend_i32_u(F)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = ai
	b1 = base.F64_convert_i32_u(l1)
	b2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ay != 1 {
		goto M
	}
	if F != 1 {
		goto b
	}
	if base.F64_ne(b2, ai) != 0 {
		goto b
	}
o:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = b1
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ck
	ea = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ea
N:
	bo = b + 784
	dp = 4
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<1)+uint32(_consts[19]))))
	Y = bp * 12
	G = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[20])))
	dq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[21])))
	if uint32(dq) <= uint32(G) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[20]))) = G + bq
	dr = *(*int32)(unsafe.Add(a, _consts[22]))
	ds = 7
	*(*uint8)(unsafe.Add(a, uint32(dr+int32(uint32(G)>>4)))) = uint8(ds)
	H = G
P:
	*(*int64)(unsafe.Add(a, uint32(bo)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bo))) = base.F64_convert_i32_u(H)
	du = 0
	dv = *(*int32)(unsafe.Add(a, _consts[2]))
	I = dv + H
	*(*uint16)(unsafe.Add(a, uint32(I)+2)) = uint16(dp)
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(du)
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = 65536
	br = H + 16
	bs = 2147483647
	if uint32(br) < uint32(bs) {
		goto Q
	}
	bt = bs
R:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bt
	aj = *(*float64)(unsafe.Add(a, uint32(d)+56))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = base.I64_extend_i32_u(J)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = aj
	b3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if az != 1 {
		goto S
	}
	if J != 1 {
		goto c
	}
	if base.F64_ne(b3, aj) != 0 {
		goto c
	}
p:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = b1
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cr
	eb = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = eb
T:
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aA
	cu = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cv
	aB = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aA
	Fn1266(m, b+752, b+464, b+448, 132808088)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cz
	Fn1275(m, b+832, b+432, b+416)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	ec = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = ec
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = base.I64_extend_i32_u(Z)
	switch Z + -67 {
	case 0:
		goto U
	case 1, 2, 3, 4:
		goto V
	case 5:
		goto W
	default:
	}
	if Z == 195 {
		goto X
	}
V:
	Fn2562(m, 42, 33472)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	bg = 72
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<1)+uint32(_consts[19]))))
	W = bf * 12
	C = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[20])))
	dg = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[21])))
	if uint32(dg) <= uint32(C) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[20]))) = C + bh
	dh = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(dh+int32(uint32(C)>>4)))) = uint8(bg)
	n = C
Z:
	D = z + n
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	cb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cc
	bi = b + 96
	f = *(*float64)(unsafe.Add(a, uint32(bi)))
	ar = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	as = ar + -1
	if 3 < uint64(as) {
		goto f
	}
	switch base.I32_wrap_i64(as) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto aa
	}
	at = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(at) {
		goto ab
	}
	au = at
ac:
	t = au
q:
	dl = 0
	dm = *(*int32)(unsafe.Add(a, _consts[2]))
	bm = dm + n
	*(*int32)(unsafe.Add(a, uint32(bm))) = 1
	if t == 0 {
		goto ad
	}
	aw = t
ae:
	*(*int64)(unsafe.Add(a, uint32(bm+dl)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(n)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	cd = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cf
	Fn1087(m, b+768, b+80, b+64)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto d
D:
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	a8 = 72
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(a7<<1)+uint32(_consts[19]))))
	U = a7 * 12
	A = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[20])))
	c7 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[21])))
	if uint32(c7) <= uint32(A) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[20]))) = A + a9
	c8 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(c8+int32(uint32(A)>>4)))) = uint8(a8)
	l = A
ag:
	B = z + l
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l + 16
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b7
	ba = b + 144
	e = *(*float64)(unsafe.Add(a, uint32(ba)))
	ak = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	al = ak + -1
	if 3 < uint64(al) {
		goto g
	}
	switch base.I32_wrap_i64(al) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto ah
	}
	am = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(am) {
		goto ai
	}
	an = am
aj:
	s = an
r:
	dc = 0
	dd = *(*int32)(unsafe.Add(a, _consts[2]))
	be = dd + l
	*(*int32)(unsafe.Add(a, uint32(be))) = 1
	if s == 0 {
		goto ak
	}
	ap = s
al:
	*(*int64)(unsafe.Add(a, uint32(be+dc)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(l)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ca
	Fn1247(m, b+768, b+128, b+112)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto d
af:
	c9 = Fn2564(m, a9, a8)
	a = m.M
	l = c9
	goto ag
g:
	s = ak<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto r
ah:
	if base.F64_ge(e, float64(0)) == 0 {
		goto am
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto g
	}
am:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto s
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto s
	}
	bd = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
an:
	s = base.I64_extend_i32_u(bd) | -2212217395085312
	goto r
ai:
	an = 9221120237041090560
	goto aj
s:
	da = 0
	bb = Fn2542(m, da, 4)
	a = m.M
	db = *(*int32)(unsafe.Add(a, _consts[2]))
	V = bb + db
	ao = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(V))) = base.F64_lt(e, float64(0))
	if uint64(ao) < 4294967296 {
		goto ao
	}
	bc = 2
ap:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bc
	bd = bb
	goto an
ao:
	bc = 1
	goto ap
ak:
	ap = -2243003720663040
	goto al
a:
	return
Y:
	di = Fn2564(m, bh, bg)
	a = m.M
	n = di
	goto Z
f:
	t = ar<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto q
aa:
	if base.F64_ge(f, float64(0)) == 0 {
		goto aq
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto f
	}
aq:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto t
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto t
	}
	bl = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ar:
	t = base.I64_extend_i32_u(bl) | -2212217395085312
	goto q
ab:
	au = 9221120237041090560
	goto ac
t:
	dj = 0
	bj = Fn2542(m, dj, 4)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, _consts[2]))
	X = bj + dk
	av = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(X))) = base.F64_lt(f, float64(0))
	if uint64(av) < 4294967296 {
		goto as
	}
	bk = 2
at:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bk
	bl = bj
	goto ar
as:
	bk = 1
	goto at
ad:
	aw = -2243003720663040
	goto ae
b:
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cm
	goto N
M:
	bn = base.I32_wrap_i64(ay)
	if bn&-129 != 67 {
		goto au
	}
	if F&127 == 67 {
		goto av
	}
au:
	if bn != F {
		goto b
	}
	if base.I32_trunc_sat_f64_u(b2) == base.I32_trunc_sat_f64_u(ai) {
		goto o
	}
	goto b
av:
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cj
	do = Fn2655(m, b+528, b+512)
	a = m.M
	if do == 0 {
		goto b
	}
	goto o
O:
	dt = Fn2564(m, bq, 7)
	a = m.M
	H = dt
	goto P
Q:
	bt = br
	goto R
c:
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ct
	goto T
S:
	bu = base.I32_wrap_i64(az)
	if bu&-129 != 67 {
		goto aw
	}
	if J&127 == 67 {
		goto ax
	}
aw:
	if bu != J {
		goto c
	}
	if base.I32_trunc_sat_f64_u(b3) == base.I32_trunc_sat_f64_u(aj) {
		goto p
	}
	goto c
ax:
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cq
	dw = Fn2655(m, b+496, b+480)
	a = m.M
	if dw == 0 {
		goto c
	}
	goto p
h:
	ed = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ed
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aX
	cP = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cV
	Fn2507(m, l0, b+256, b+240, b+224, b+208)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto m
X:
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	bM = 72
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(bL<<1)+uint32(_consts[19]))))
	ae = bL * 12
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[20])))
	dQ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[21])))
	if uint32(dQ) <= uint32(P) {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[20]))) = P + bN
	dR = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(dR+int32(uint32(P)>>4)))) = uint8(bM)
	q = P
az:
	Q = E + q
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	cK = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cL
	bO = b + 400
	i = *(*float64)(unsafe.Add(a, uint32(bO)))
	aQ = *(*int64)(unsafe.Add(a, uint32(bO)+8))
	aR = aQ + -1
	if 3 < uint64(aR) {
		goto i
	}
	switch base.I32_wrap_i64(aR) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aA
	}
	aS = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(aS) {
		goto aB
	}
	aT = aS
aC:
	w = aT
u:
	dV = 0
	dW = *(*int32)(unsafe.Add(a, _consts[2]))
	bS = dW + q
	*(*int32)(unsafe.Add(a, uint32(bS))) = 1
	if w == 0 {
		goto aD
	}
	aV = w
aE:
	*(*int64)(unsafe.Add(a, uint32(bS+dV)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(q)
	aW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aW
	cM = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cO
	Fn1293(m, b+720, b+384, b+368)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto h
U:
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	bE = 72
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(bD<<1)+uint32(_consts[19]))))
	ac = bD * 12
	N = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[20])))
	dI = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[21])))
	if uint32(dI) <= uint32(N) {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[20]))) = N + bF
	dJ = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(dJ+int32(uint32(N)>>4)))) = uint8(bE)
	p = N
aG:
	O = E + p
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = p + 16
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	cF = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cG
	bG = b + 304
	h = *(*float64)(unsafe.Add(a, uint32(bG)))
	aJ = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	aK = aJ + -1
	if 3 < uint64(aK) {
		goto j
	}
	switch base.I32_wrap_i64(aK) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aH
	}
	aL = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aL) {
		goto aI
	}
	aM = aL
aJ:
	v = aM
v:
	dN = 0
	dO = *(*int32)(unsafe.Add(a, _consts[2]))
	bK = dO + p
	*(*int32)(unsafe.Add(a, uint32(bK))) = 1
	if v == 0 {
		goto aK
	}
	aO = v
aL:
	*(*int64)(unsafe.Add(a, uint32(bK+dN)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(p)
	aP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aP
	cH = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cJ
	Fn1087(m, b+720, b+288, b+272)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto h
W:
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	bw = 72
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(bv<<1)+uint32(_consts[19]))))
	aa = bv * 12
	K = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[20])))
	dz = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[21])))
	if uint32(dz) <= uint32(K) {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[20]))) = K + bx
	dA = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(dA+int32(uint32(K)>>4)))) = uint8(bw)
	o = K
aN:
	L = E + o
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = o + 16
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	cA = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cB
	by = b + 352
	g = *(*float64)(unsafe.Add(a, uint32(by)))
	aC = *(*int64)(unsafe.Add(a, uint32(by)+8))
	aD = aC + -1
	if 3 < uint64(aD) {
		goto k
	}
	switch base.I32_wrap_i64(aD) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aO
	}
	aE = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aE) {
		goto aP
	}
	aF = aE
aQ:
	u = aF
w:
	dE = 0
	dF = *(*int32)(unsafe.Add(a, _consts[2]))
	bC = dF + o
	*(*int32)(unsafe.Add(a, uint32(bC))) = 1
	if u == 0 {
		goto aR
	}
	aH = u
aS:
	*(*int64)(unsafe.Add(a, uint32(bC+dE)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(o)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aI
	cC = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cE
	Fn1247(m, b+720, b+336, b+320)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto h
aM:
	dB = Fn2564(m, bx, bw)
	a = m.M
	o = dB
	goto aN
k:
	u = aC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto w
aO:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aT
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto k
	}
aT:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto x
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto x
	}
	bB = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
aU:
	u = base.I64_extend_i32_u(bB) | -2212217395085312
	goto w
aP:
	aF = 9221120237041090560
	goto aQ
x:
	dC = 0
	bz = Fn2542(m, dC, 4)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = bz + dD
	aG = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(ab))) = base.F64_lt(g, float64(0))
	if uint64(aG) < 4294967296 {
		goto aV
	}
	bA = 2
aW:
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bA
	bB = bz
	goto aU
aV:
	bA = 1
	goto aW
aR:
	aH = -2243003720663040
	goto aS
aF:
	dK = Fn2564(m, bF, bE)
	a = m.M
	p = dK
	goto aG
j:
	v = aJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto v
aH:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aX
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto j
	}
aX:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto y
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto y
	}
	bJ = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
aY:
	v = base.I64_extend_i32_u(bJ) | -2212217395085312
	goto v
aI:
	aM = 9221120237041090560
	goto aJ
y:
	dL = 0
	bH = Fn2542(m, dL, 4)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, _consts[2]))
	ad = bH + dM
	aN = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(ad))) = base.F64_lt(h, float64(0))
	if uint64(aN) < 4294967296 {
		goto aZ
	}
	bI = 2
a0:
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bI
	bJ = bH
	goto aY
aZ:
	bI = 1
	goto a0
aK:
	aO = -2243003720663040
	goto aL
ay:
	dS = Fn2564(m, bN, bM)
	a = m.M
	q = dS
	goto az
i:
	w = aQ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto u
aA:
	if base.F64_ge(i, float64(0)) == 0 {
		goto a1
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto i
	}
a1:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto z
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto z
	}
	bR = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
a2:
	w = base.I64_extend_i32_u(bR) | -2212217395085312
	goto u
aB:
	aT = 9221120237041090560
	goto aC
z:
	dT = 0
	bP = Fn2542(m, dT, 4)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, _consts[2]))
	af = bP + dU
	aU = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(af))) = base.F64_lt(i, float64(0))
	if uint64(aU) < 4294967296 {
		goto a3
	}
	bQ = 2
a4:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bQ
	bR = bP
	goto a2
a3:
	bQ = 1
	goto a4
aD:
	aV = -2243003720663040
	goto aE
F:
	d1 = Fn2564(m, bV, bU)
	a = m.M
	r = d1
	goto G
e:
	x = aY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto n
H:
	if base.F64_ge(j, float64(0)) == 0 {
		goto a5
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto e
	}
a5:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto A
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto A
	}
	bZ = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
a6:
	x = base.I64_extend_i32_u(bZ) | -2212217395085312
	goto n
I:
	a1 = 9221120237041090560
	goto J
A:
	d2 = 0
	bX = Fn2542(m, d2, 4)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = bX + d3
	a2 = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(ah))) = base.F64_lt(j, float64(0))
	if uint64(a2) < 4294967296 {
		goto a7
	}
	bY = 2
a8:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bY
	bZ = bX
	goto a6
a7:
	bY = 1
	goto a8
K:
	a3 = -2243003720663040
	goto L
}
func Fn1547(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, x, y, ap, aq, z, A, ar, as, B, at, au, av, aw, ax, ay int64
	var az, C, D, aA, aB, E, F, aC, aD, k, aE, aF, aG, G, H, aH int64
	var aI, I, J, aJ, aK, l, aL, aM, aN, K, L, aO, aP, N, O, aQ int64
	var aR, P, Q, aS, aT, R, S, aU, aV, n, aW, aX, aY, T, aZ, a0 int64
	var a1, a2, a3, a4, a5, U int64
	var a6, b, a7, a8, a9, ba, bb, bc, i, o, bd, be, bf, bg, bh, bi int32
	var bj, V, W, X, bk, Y, Z, aa, p, bl, bm, bn, q, r, bo, ab int32
	var e, j, s, t, u, ac, ad, bp, bq, v, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE int32
	var ae, af, bF, ag, d, c, bG, ah, ai, bH, aj, ak, f, g, bI, al float64
	var am, an, h, bJ, ao, bK float64
	w = 0
	a6 = m.G0
	b = a6 - 688
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = w
	x = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = y
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	Fn1215(m, b+672, b+464, b+448)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ae = float64(0)
	af = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_eq(af, ae) != 0 {
		c = ae
		goto m
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = z
	A = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = A
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = z
	Fn1266(m, b+656, b+432, b+416, 344506837)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	B = int64(*(*uint32)(unsafe.Add(a, uint32(b)+664)))
	if B != 1 {
		goto n
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = at
	bF = *(*float64)(unsafe.Add(a, uint32(b)+672))
	d = bF
g:
	if base.F64_gt(d, float64(4.294967295e+09)) != 0 {
		goto e
	}
	if base.F64_lt(d, float64(0)) != 0 {
		goto e
	}
	if base.F64_ne(base.F64_trunc(d), d) != 0 {
		goto e
	}
	c = d
m:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = az
	bb = Fn1548(m, b+368)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = C
	D = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = D
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(bb+i)+16)))
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = D
	Fn1215(m, b+672, b+352, b+336)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_eq(bG, float64(0)) != 0 {
		goto b
	}
	E = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = F
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = F
	Fn1266(m, b+672, b+320, b+304, 378559351)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = k
	aE = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aE
	if 1 < uint64(k+-1) {
		goto o
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) != 1 {
		goto b
	}
p:
	Fn2562(m, 42, 6464)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	Fn2562(m, 42, 6464)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if base.F64_ne(h, float64(0)) != 0 {
		goto q
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	bA = Fn1548(m, b)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = o & 7
	*(*uint8)(unsafe.Add(a, uint32(i+bA)+16)) = uint8(bC)
q:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	m.G0 = b + 688
	return
r:
	Fn2562(m, 42, 6464)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2562(m, 42, 6464)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn2562(m, 42, 6464)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2562(m, 45, 3064)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	au = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = av
	Fn1113(m, b+672, b+400)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if B != 7 {
		d = ag
		goto g
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	Fn1113(m, b+672, b+384)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	d = ag
	goto g
b:
	G = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = H
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	Fn1215(m, b+672, b+272, b+256)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_eq(bH, float64(0)) != 0 {
		goto d
	}
	I = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = I
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = J
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	Fn1266(m, b+672, b+240, b+224, -2091850227)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = l
	aL = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aL
	if 1 < uint64(l+-1) {
		goto u
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) != 1 {
		goto d
	}
	goto h
o:
	if k == 0 {
		goto b
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aG
	bf = Fn2548(m, b+288)
	a = m.M
	if bf != 0 {
		goto p
	}
	goto b
d:
	K = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = L
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	Fn1215(m, b+672, b+192, b+176)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto i
	}
	X = base.I32_trunc_sat_f64_s(f)
v:
	N = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = N
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = O
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	Fn1215(m, b+528, b+160, b+144)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto j
	}
	aa = base.I32_trunc_sat_f64_s(g)
w:
	if aa|X != 0 {
		goto t
	}
	p = int32(uint32(o)>>3) & 1
	P = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = P
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Q
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	Fn1215(m, b+672, b+128, b+112)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_ne(bI, float64(0)) != 0 {
		goto x
	}
	h = base.F64_convert_i32_u(p)
f:
	if base.F64_eq(af, float64(0)) != 0 {
		goto c
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = base.I32_trunc_sat_f64_u(bJ)
	bo = *(*int32)(unsafe.Add(a, uint32(i+r)))
	ao = base.F64_convert_i32_u(bo)
	if base.F64_eq(c, ao) != 0 {
		goto c
	}
	if p == 0 {
		goto r
	}
	if base.F64_gt(c, ao) == 0 {
		goto y
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto k
	}
	e = base.I32_trunc_sat_f64_u(c)
z:
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	s = j + r
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(t) <= uint32(e) {
		v = j
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(u) <= uint32(e) {
		v = j
		goto l
	}
	if uint32(t) < uint32(u) {
		goto A
	}
	ac = u
B:
	ad = (ac - e) << 3
	if ad == 0 {
		goto C
	}
	bp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	base.MemoryFill(m, j+bp+e<<3, int32(0), ad)
C:
	bq = *(*int32)(unsafe.Add(a, _consts[2]))
	v = bq
l:
	*(*int32)(unsafe.Add(a, uint32(v+r))) = e
	goto c
u:
	if l == 0 {
		goto d
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	bi = Fn2548(m, b+208)
	a = m.M
	if bi != 0 {
		goto h
	}
	goto d
i:
	if base.F64_lt(f, float64(0)) != 0 {
		goto D
	}
	V = 2147483647
E:
	if base.F64_ne(f, f) != 0 {
		goto F
	}
	W = V
G:
	X = W
	goto v
D:
	V = -2147483648
	goto E
F:
	W = 0
	goto G
j:
	if base.F64_lt(g, float64(0)) != 0 {
		goto H
	}
	Y = 2147483647
I:
	if base.F64_ne(g, g) != 0 {
		goto J
	}
	Z = Y
K:
	aa = Z
	goto w
H:
	Y = -2147483648
	goto I
J:
	Z = 0
	goto K
x:
	R = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = S
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	Fn1266(m, b+672, b+96, b+80, 1217607948)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = n
	aW = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aW
	if 1 < uint64(n+-1) {
		goto L
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+656))
	am = float64(0)
	q = base.F64_gt(al, am) | base.F64_lt(al, am)
M:
	an = base.F64_convert_i32_s(q)
	if p != 0 {
		h = an
		goto f
	}
	if q&1 != 0 {
		goto s
	}
	h = an
	goto f
L:
	if base.B2i32(n == 0) != 0 {
		h = float64(0)
		goto f
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	bn = Fn2548(m, b+64)
	a = m.M
	q = bn
	goto M
y:
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = c
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn1284(m, b+672, b+48, b+32)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_eq(bK, c) != 0 {
		goto c
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto N
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	bs = Fn1548(m, b+16)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = o & 7
	*(*uint8)(unsafe.Add(a, uint32(i+bs)+16)) = uint8(bu)
N:
	Fn2562(m, 42, 6504)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if base.F64_gt(c, float64(0)) != 0 {
		goto O
	}
	ab = 0
P:
	e = ab
	goto z
O:
	ab = -1
	goto P
A:
	ac = t
	goto B
}
func Fn1568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1256(m, b+208, b+160)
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
	c = *(*int32)(unsafe.Add(a, _consts[2]))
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
	cf = Fn1561(m, b+16, b, g, 14)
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
	bu = *(*int32)(unsafe.Add(a, _consts[5]))
	if bu == cq {
		goto b
	}
	bv = int32(uint32(d) >> 4)
	if uint32(d) < uint32(bu) {
		goto C
	}
	cr = *(*int32)(unsafe.Add(a, _consts[6]))
	bw = int32(uint32(d) >> 5)
	bx = cr + bw&134217472 + bw&224
	cX = *(*int64)(unsafe.Add(a, uint32(bx)))
	cY = *(*int64)(unsafe.Add(a, uint32(bx)+16))
	if cX&(int64(1)<<(uint(base.I64_extend_i32_u(bv))%64))&(cY^-1) == 0 {
		goto D
	}
C:
	cs = *(*int32)(unsafe.Add(a, _consts[7]))
	ct = 1
	*(*uint8)(unsafe.Add(a, uint32(cs+int32(uint32(d)>>9)))) = uint8(ct)
D:
	cu = *(*int32)(unsafe.Add(a, _consts[22]))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(cu+bv))))
	if by == 7 {
		goto b
	}
	if by == 246 {
		goto b
	}
	cv = 7
	cw = *(*int32)(unsafe.Add(a, _consts[120]))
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
	ch = *(*int32)(unsafe.Add(a, _consts[119]))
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
	Fn1549(m, b+208, b+32)
	a = m.M
P:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ck&16 == 0 {
		goto Q
	}
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = cm + 1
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
	b6 = *(*int32)(unsafe.Add(a, _consts[119]))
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
	bR = Fn2655(m, b+64, b+48)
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
	aX = *(*int32)(unsafe.Add(a, _consts[2]))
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
	b3 = Fn2655(m, b+96, b+80)
	a = m.M
	if b3 != 0 {
		j = ad
		goto c
	}
ao:
	a8 = t + 1
	goto al
l:
	bU = Fn2551(m, u)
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
	bd = *(*int32)(unsafe.Add(a, _consts[119]))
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
	ce = Fn2655(m, b+144, b+128)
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
	bi = Fn1627(m, bf, G, g)
	a = m.M
	if bi == 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, _consts[119]))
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
	cE = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(cE+int32(uint32(d)>>4)))) = uint8(cv)
	goto b
F:
	if d&8191 != 0 {
		goto b
	}
	goto o
E:
	cy = 0
	cz = *(*int32)(unsafe.Add(a, _consts[122]))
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
func Fn1642(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, fn, c, d, al, b, am, bR, an, ao, bS, ap, bT, bU, bV, bW int32
	var N, bX, aq, ar, bY, O, bZ, as, fo, fp, fq, b0, at, fr, b1, f int32
	var fs, b2, P, au, p, ft, fu, fv, fw, fx, fy, fz, y, b3, av, fA int32
	var fB, b4, b5, fC, fD, fE, b6, b7, b8, b9, fF, fG, ca, fH, cb, aw int32
	var cc, cd, ce, g, Q, e, ax, cf, ay, h, cg, az, ch, ci, cj, aA int32
	var aB, ck, cl, aC, aD, cm, cn, co, cp, aE, aF, cq, R, cr, q, cs int32
	var ct, cu, cv, cw, cx, aG, cy, aH, aI, cz, aJ, cA, cB, cC, aK, aL int32
	var cD, aM, cE, aN, cF, cG, aO, cH, cI, cJ, fI, fJ, fK, cK, aP, fL int32
	var cL, i, fM, cM, S, aQ, r, fN, fO, fP, fQ, fR, fS, fT, z, cN int32
	var aR, fU, fV, cO, cP, fW, fX, fY, cQ, cR, cS, cT, cU, cV, fZ, f0 int32
	var aS, T, cW, f1, aT, U, aU, cX, cY, cZ, f2, f3, c0, aV, f4, c1 int32
	var j, f5, c2, V, aW, s, f6, f7, f8, f9, ga, gb, gc, A, c3, aX int32
	var gd, ge, c4, c5, gf, gg, gh, c6, c7, c8, c9, da, gi, gj, db, dc int32
	var aY, aZ, dd, de, df, gk, gl, dg, a0, gm, dh, k, gn, di, W, a1 int32
	var t, gp, gq, gr, gs, gt, gu, gv, B, dj, a2, gw, gx, dk, dl, gy int32
	var gz, gA, dm, dn, do, dp, gB, gC, dq, a3, l, dr, ds, a4, a5, dt int32
	var du, dv, dw, dx, dy, dz, a6, X, Y, gD, a7, gE, gF, dA, a8, gG int32
	var dB, n, gH, dC, Z, a9, u, gI, gJ, gK, gL, gM, gN, gO, C, dD int32
	var ba, gP, gQ, dE, dF, gR, gS, gT, dG, dH, dI, dJ, gU, gV, dK, aa int32
	var dL, dM, ab, dN, dO, dP, dQ, gW, bb, dR, dS, bc, bd, be, dT, bf int32
	var bg, bh, dU, dV, bi, dW, dX, dY, bj, dZ, bk, bl, d0, bm, d1, d2 int32
	var d3, bn, bo, d4, d5, d6, bp, d7, bq, d8, d9, ea, eb, ec, br, bs int32
	var ed, ee, bt, bu, ef, eg, bv, eh, bw, bx, ei, by, ej, ek, bz, el int32
	var em, bA, gX, en, gY, gZ, eo, bB, g0, ep, o, g1, eq, ac, bC, v int32
	var g2, g3, g4, g5, g6, g7, g8, D, er, bD, g9, ha, es, et, hb, hc int32
	var hd, eu, ev, ew, ex, he, hf, ey, ad, ez, bE, eA, bF, eB, hg, bG int32
	var bH, eC, w, bI, eD, hh, eE, E, eF, eG, eH, eI, eJ, eK, eL, hi int32
	var eM, eN, bJ, eO, eP, eQ, eR, eS, bK, hj, ae, af, eT, ag, x, eU int32
	var bL, bM, eV, eW, eX, hk, eY, eZ, e0, e1, e2, e3, e4, e5, ah, e6 int32
	var bN, e7 int32
	var F, e8, hl, hm, G, e9, hn, ho, bO, H, fa, fb, bP, I, fc, fd float64
	var ai, bQ, J, fe, ff, aj, ak, K, fg, hp, hq, hr float64
	var fh, fi, fj, fk, fl, fm int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fp, fC, fD, fF, fJ, fW, fX, fZ, f2, gf, gg, gi, gk, gy, gz, gB
	_, _, _, _, _, _, _, _, _, _, _ = gE, gR, gS, gU, gW, gY, hb, hc, he, hg, hj
	L = 0
	fn = m.G0
	c = fn - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, _consts[123])) = L
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	al = d + 51580
	b = *(*int32)(unsafe.Add(a, _consts[124]))
	am = L
	bR = L
	an = L
y:
	ao = am + 1
	bS = int32(*(*int8)(unsafe.Add(a, uint32(al+am))))
	ap = int32(int64(bS&127<<(uint(an)%32)) | int64(bR))
	if bS < 0 {
		am = ao
		bR = ap
		an = an + 7
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = ao
	if ap < 1 {
		g = b
		goto z
	}
	bT = 0
	bU = ao
	bV = b
	bW = bT
	N = bT
A:
	bX = 0
	aq = bU
	ar = bX
	bY = bX
B:
	O = aq + 1
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(al+aq))))
	as = int32(int64(bZ&127<<(uint(ar)%32)) | int64(bY))
	if bZ < 0 {
		aq = O
		ar = ar + 7
		bY = as
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = O
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(al+O))))
	if l0 != fo {
		cb = O
		aw = bV
		goto C
	}
	fp = 0
	fq = *(*int32)(unsafe.Add(a, _consts[124]))
	b0 = (fq + 1) << 3
	at = *(*int32)(unsafe.Add(a, _consts[125]))
	if b0 <= at {
		goto D
	}
	if at != 0 {
		goto E
	}
	F = float64(4096)
F:
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto i
	}
	b1 = base.I32_trunc_sat_f64_s(F)
G:
	f = b1
H:
	if f < b0 {
		f = f << 1
		goto H
	}
	if uint32(f) < 8193 {
		goto I
	}
	fs = Fn2564(m, f, 0)
	a = m.M
	y = fs
a:
	b3 = 2147483647
	if uint32(y) < uint32(b3) {
		goto J
	}
	av = b3
K:
	e8 = *(*float64)(unsafe.Add(a, _consts[126]))
	if base.F64_eq(e8, float64(0)) != 0 {
		goto j
	}
	fA = 0
	fB = *(*int32)(unsafe.Add(a, _consts[124]))
	b4 = fB << 3
	if b4 == fA {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryCopy(m, b5+av, b5+base.I32_trunc_sat_f64_u(e8), b4)
j:
	*(*int64)(unsafe.Add(a, _consts[127])) = 195
	fC = 0
	*(*float64)(unsafe.Add(a, _consts[126])) = base.F64_convert_i32_u(av)
	*(*int32)(unsafe.Add(a, _consts[125])) = f
D:
	fh = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fh
	*(*int64)(unsafe.Add(a, uint32(c))) = fh
	fD = 0
	fE = *(*int32)(unsafe.Add(a, _consts[124]))
	hl = *(*float64)(unsafe.Add(a, _consts[126]))
	b6 = fE<<3 + base.I32_trunc_sat_f64_u(hl)
	b7 = 2147483647
	if uint32(b6) < uint32(b7) {
		goto L
	}
	b8 = b7
M:
	b9 = d + b8
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = N + as + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = N
	fF = 0
	fG = *(*int32)(unsafe.Add(a, _consts[124]))
	ca = fG + 1
	*(*int32)(unsafe.Add(a, _consts[124])) = ca
	fH = *(*int32)(unsafe.Add(a, _consts[123]))
	cb = fH
	aw = ca
C:
	cc = 1
	cd = cb + cc
	*(*int32)(unsafe.Add(a, _consts[123])) = cd
	ce = bW + cc
	if ce != ap {
		bU = cd
		bV = aw
		bW = ce
		N = as + N
		goto A
	}
	g = aw
z:
	hm = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ne(hm, float64(0)) != 0 {
		goto N
	}
	e7 = g - b
O:
	m.G0 = c + 16
	return e7
i:
	fr = Fn2551(m, F)
	a = m.M
	b1 = fr
	goto G
E:
	F = base.F64_convert_i32_s(at)
	goto F
I:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[128]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(b2<<1)+uint32(_consts[19]))))
	au = b2 * 12
	p = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[20])))
	ft = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[21])))
	if uint32(ft) <= uint32(p) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[20]))) = p + P
	fu = 0
	fv = *(*int32)(unsafe.Add(a, _consts[22]))
	fw = 254
	*(*uint8)(unsafe.Add(a, uint32(fv+int32(uint32(p)>>4)))) = uint8(fw)
	if P == fu {
		y = p
		goto a
	}
	fx = 0
	fy = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryFill(m, fy+p, fx, P)
	y = p
	goto a
P:
	fz = Fn2564(m, P, 0)
	a = m.M
	y = fz
	goto a
J:
	av = y
	goto K
L:
	b8 = b6
	goto M
N:
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = Q
	e = d + 55116
	ax = Q
	cf = Q
	ay = Q
Q:
	h = ay + 1
	cg = int32(*(*int8)(unsafe.Add(a, uint32(e+ay))))
	az = int32(int64(cg&127<<(uint(ax)%32)) | int64(cf))
	if cg < 0 {
		ax = ax + 7
		cf = az
		ay = h
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = h
	if az < 1 {
		co = h
		goto R
	}
	ch = h
	ci = 0
S:
	cj = 0
	aA = cj
	aB = ch
	ck = cj
T:
	cl = int32(*(*int8)(unsafe.Add(a, uint32(e+aB))))
	aC = int32(int64(cl&127<<(uint(aA)%32)) | int64(ck))
	aD = aB + 1
	if cl < 0 {
		aA = aA + 7
		aB = aD
		ck = aC
		goto T
	}
	cm = aC + aD
	*(*int32)(unsafe.Add(a, _consts[123])) = cm
	cn = ci + 1
	if cn != az {
		ch = cm
		ci = cn
		goto S
	}
	co = aC + aD
R:
	cp = 0
	aE = cp
	aF = co
	cq = cp
U:
	R = aF + 1
	cr = int32(*(*int8)(unsafe.Add(a, uint32(e+aF))))
	q = int32(int64(cr&127<<(uint(aE)%32)) | int64(cq))
	if cr < 0 {
		aE = aE + 7
		aF = R
		cq = q
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = R
	cs = g - b
	if 1 <= q {
		goto V
	}
	de = 0
	df = g
W:
	gk = 0
	gl = *(*int32)(unsafe.Add(a, _consts[124]))
	dg = (gl + 1) << 3
	a0 = *(*int32)(unsafe.Add(a, _consts[125]))
	if dg <= a0 {
		goto X
	}
	if a0 != 0 {
		goto Y
	}
	I = float64(4096)
Z:
	if base.F64_gt(I, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(I, float64(2.147483648e+09)) == 0 {
		goto k
	}
	dh = base.I32_trunc_sat_f64_s(I)
aa:
	k = dh
ab:
	if k < dg {
		k = k << 1
		goto ab
	}
	if uint32(k) < 8193 {
		goto ac
	}
	gn = Fn2564(m, k, 0)
	a = m.M
	B = gn
b:
	dj = 2147483647
	if uint32(B) < uint32(dj) {
		goto ad
	}
	a2 = dj
ae:
	fc = *(*float64)(unsafe.Add(a, _consts[126]))
	if base.F64_eq(fc, float64(0)) != 0 {
		goto l
	}
	gw = 0
	gx = *(*int32)(unsafe.Add(a, _consts[124]))
	dk = gx << 3
	if dk == gw {
		goto l
	}
	dl = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryCopy(m, dl+a2, dl+base.I32_trunc_sat_f64_u(fc), dk)
l:
	*(*int64)(unsafe.Add(a, _consts[127])) = 195
	gy = 0
	*(*float64)(unsafe.Add(a, _consts[126])) = base.F64_convert_i32_u(a2)
	*(*int32)(unsafe.Add(a, _consts[125])) = k
X:
	fk = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fk
	*(*int64)(unsafe.Add(a, uint32(c))) = fk
	gz = 0
	gA = *(*int32)(unsafe.Add(a, _consts[124]))
	fd = *(*float64)(unsafe.Add(a, _consts[126]))
	dm = gA<<3 + base.I32_trunc_sat_f64_u(fd)
	dn = 2147483647
	if uint32(dm) < uint32(dn) {
		goto af
	}
	do = dn
ag:
	dp = d + do
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(dp))) = de
	gB = 0
	gC = *(*int32)(unsafe.Add(a, _consts[124]))
	dq = gC + 1
	*(*int32)(unsafe.Add(a, _consts[124])) = dq
	a3 = df
	l = dq
	ai = fd
ah:
	if 1 <= cs {
		goto ai
	}
	ab = l
	ak = ai
c:
	dN = ab - l
	dO = dN << 3
	if dO == 0 {
		goto aj
	}
	dP = d + base.I32_trunc_sat_f64_u(ak)
	dQ = 3
	base.MemoryCopy(m, dP+b<<(uint(dQ)%32), dP+l<<(uint(dQ)%32), dO)
aj:
	gW = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = R
	bb = dN + b
	*(*int32)(unsafe.Add(a, _consts[124])) = bb
	if q < 1 {
		eA = bb
		goto m
	}
	dR = 0
	dS = dR
	bc = R
	bd = dR
	be = bb
ak:
	dT = 0
	bf = d + 55118 + bc
	bg = dT
	bh = bc
	dU = dT
al:
	dV = 1
	bi = bh + dV
	dW = int32(*(*int8)(unsafe.Add(a, uint32(e+bh))))
	dX = int32(int64(dW&127<<(uint(bg)%32)) | int64(dU))
	if dW < 0 {
		bf = bf + dV
		bg = bg + 7
		bh = bi
		dU = dX
		goto al
	}
	dY = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = bi
	bj = dY
	dZ = dY
	bk = bf
	bl = bi
am:
	d0 = 1
	bm = bl + d0
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(e+bl))))
	d2 = int32(int64(d1&127<<(uint(bj)%32)) | int64(dZ))
	if d1 < 0 {
		bj = bj + 7
		dZ = d2
		bk = bk + d0
		bl = bm
		goto am
	}
	d3 = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = bm
	bn = d3
	bo = bk
	d4 = d3
	d5 = bm
an:
	d6 = 1
	bp = d5 + d6
	d7 = int32(*(*int8)(unsafe.Add(a, uint32(bo))))
	bq = int32(int64(d7&127<<(uint(bn)%32)) | int64(d4))
	if d7 < 0 {
		bn = bn + 7
		bo = bo + d6
		d4 = bq
		d5 = bp
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = h
	d8 = dX + dS
	d9 = d2 + d8
	if bq < 1 {
		bv = h
		goto ao
	}
	ea = 0
	eb = h
ap:
	ec = 0
	br = ec
	bs = eb
	ed = ec
aq:
	ee = int32(*(*int8)(unsafe.Add(a, uint32(e+bs))))
	bt = int32(int64(ee&127<<(uint(br)%32)) | int64(ed))
	bu = bs + 1
	if ee < 0 {
		br = br + 7
		bs = bu
		ed = bt
		goto aq
	}
	ef = bt + bu
	*(*int32)(unsafe.Add(a, _consts[123])) = ef
	eg = ea + 1
	if eg != bq {
		ea = eg
		eb = ef
		goto ap
	}
	bv = bt + bu
ao:
	eh = 0
	bw = eh
	bx = bv
	ei = eh
	by = d + 55117 + bv
ar:
	ej = 1
	ek = int32(*(*int8)(unsafe.Add(a, uint32(e+bx))))
	bz = int32(int64(ek&127<<(uint(bw)%32)) | int64(ei))
	el = bx + ej
	if ek < 0 {
		bw = bw + 7
		bx = el
		ei = bz
		by = by + ej
		goto ar
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = el
	if bz < 1 {
		ad = be
		goto d
	}
	em = bz
	bA = by
as:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if l0 == gX {
		goto at
	}
	en = em + -1
	if en == 0 {
		ad = be
		goto d
	}
	em = en
	bA = bA + 1
	goto as
V:
	ct = 0
	cu = ct
	cv = ct
au:
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[123]))
	aG = cw
	cy = cw
	aH = cx
	aI = d + 55118 + cx
av:
	cz = 1
	aJ = aH + cz
	cA = int32(*(*int8)(unsafe.Add(a, uint32(e+aH))))
	cB = int32(int64(cA&127<<(uint(aG)%32)) | int64(cy))
	if cA < 0 {
		aG = aG + 7
		cy = cB
		aH = aJ
		aI = aI + cz
		goto av
	}
	cC = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = aJ
	aK = aJ
	aL = cC
	cD = cC
	aM = aI
aw:
	cE = 1
	aN = aK + cE
	cF = int32(*(*int8)(unsafe.Add(a, uint32(e+aK))))
	cG = int32(int64(cF&127<<(uint(aL)%32)) | int64(cD))
	if cF < 0 {
		aK = aN
		aL = aL + 7
		cD = cG
		aM = aM + cE
		goto aw
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = aN
	aO = aM
	cH = aN
ax:
	cI = 1
	cJ = cH + cI
	fI = int32(*(*int8)(unsafe.Add(a, uint32(aO))))
	if fI < 0 {
		aO = aO + cI
		cH = cJ
		goto ax
	}
	fJ = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = cJ
	fK = *(*int32)(unsafe.Add(a, _consts[124]))
	cK = (fK + 1) << 3
	aP = *(*int32)(unsafe.Add(a, _consts[125]))
	if cK <= aP {
		goto ay
	}
	if aP != 0 {
		goto az
	}
	G = float64(4096)
aA:
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto n
	}
	cL = base.I32_trunc_sat_f64_s(G)
aB:
	i = cL
aC:
	if i < cK {
		i = i << 1
		goto aC
	}
	if uint32(i) < 8193 {
		goto aD
	}
	fM = Fn2564(m, i, 0)
	a = m.M
	z = fM
e:
	cN = 2147483647
	if uint32(z) < uint32(cN) {
		goto aE
	}
	aR = cN
aF:
	e9 = *(*float64)(unsafe.Add(a, _consts[126]))
	if base.F64_eq(e9, float64(0)) != 0 {
		goto o
	}
	fU = 0
	fV = *(*int32)(unsafe.Add(a, _consts[124]))
	cO = fV << 3
	if cO == fU {
		goto o
	}
	cP = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryCopy(m, cP+aR, cP+base.I32_trunc_sat_f64_u(e9), cO)
o:
	*(*int64)(unsafe.Add(a, _consts[127])) = 195
	fW = 0
	*(*float64)(unsafe.Add(a, _consts[126])) = base.F64_convert_i32_u(aR)
	*(*int32)(unsafe.Add(a, _consts[125])) = i
ay:
	fi = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fi
	*(*int64)(unsafe.Add(a, uint32(c))) = fi
	fX = 0
	fY = *(*int32)(unsafe.Add(a, _consts[124]))
	hn = *(*float64)(unsafe.Add(a, _consts[126]))
	cQ = fY<<3 + base.I32_trunc_sat_f64_u(hn)
	cR = 2147483647
	if uint32(cQ) < uint32(cR) {
		goto aG
	}
	cS = cR
aH:
	cT = d + cS
	cU = cB + cv
	cV = cG + cU
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	fZ = 0
	f0 = *(*int32)(unsafe.Add(a, _consts[124]))
	aS = 1
	T = f0 + aS
	*(*int32)(unsafe.Add(a, _consts[124])) = T
	cW = cu + aS
	if cW != q {
		cu = cW
		cv = cV + aS
		goto au
	}
	f1 = 0
	ho = *(*float64)(unsafe.Add(a, _consts[126]))
	aT = g + 1
	U = d + g<<3
	aU = f1
	cX = T
	bO = ho
aI:
	cY = base.I32_trunc_sat_f64_u(bO)
	cZ = *(*int32)(unsafe.Add(a, uint32(U+cY)))
	if cZ <= aU {
		dc = cY
		aY = cX
		bP = bO
		goto aJ
	}
	f2 = 0
	f3 = *(*int32)(unsafe.Add(a, _consts[124]))
	c0 = (f3 + 1) << 3
	aV = *(*int32)(unsafe.Add(a, _consts[125]))
	if c0 <= aV {
		goto aK
	}
	if aV != 0 {
		goto aL
	}
	H = float64(4096)
aM:
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto p
	}
	c1 = base.I32_trunc_sat_f64_s(H)
aN:
	j = c1
aO:
	if j < c0 {
		j = j << 1
		goto aO
	}
	if uint32(j) < 8193 {
		goto aP
	}
	f5 = Fn2564(m, j, 0)
	a = m.M
	A = f5
f:
	c3 = 2147483647
	if uint32(A) < uint32(c3) {
		goto aQ
	}
	aX = c3
aR:
	fa = *(*float64)(unsafe.Add(a, _consts[126]))
	if base.F64_eq(fa, float64(0)) != 0 {
		goto q
	}
	gd = 0
	ge = *(*int32)(unsafe.Add(a, _consts[124]))
	c4 = ge << 3
	if c4 == gd {
		goto q
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryCopy(m, c5+aX, c5+base.I32_trunc_sat_f64_u(fa), c4)
q:
	*(*int64)(unsafe.Add(a, _consts[127])) = 195
	gf = 0
	*(*float64)(unsafe.Add(a, _consts[126])) = base.F64_convert_i32_u(aX)
	*(*int32)(unsafe.Add(a, _consts[125])) = j
aK:
	fj = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fj
	*(*int64)(unsafe.Add(a, uint32(c))) = fj
	gg = 0
	gh = *(*int32)(unsafe.Add(a, _consts[124]))
	fb = *(*float64)(unsafe.Add(a, _consts[126]))
	c6 = base.I32_trunc_sat_f64_u(fb)
	c7 = gh<<3 + c6
	c8 = 2147483647
	if uint32(c7) < uint32(c8) {
		goto aS
	}
	c9 = c8
aT:
	da = d + c9
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = aU
	gi = 0
	gj = *(*int32)(unsafe.Add(a, _consts[124]))
	db = gj + 1
	*(*int32)(unsafe.Add(a, _consts[124])) = db
	dc = c6
	aY = db
	bP = fb
aJ:
	aZ = *(*int32)(unsafe.Add(a, uint32(U+dc+4)))
	dd = aZ + 1
	if 1114110 < aZ {
		goto aU
	}
	if aT < g+q {
		aT = aT + 1
		U = U + 8
		aU = dd
		cX = aY
		bO = bP
		goto aI
	}
aU:
	if 1114110 < aZ {
		a3 = T
		l = aY
		ai = bP
		goto ah
	}
	de = dd
	df = T
	goto W
n:
	fL = Fn2551(m, G)
	a = m.M
	cL = fL
	goto aB
az:
	G = base.F64_convert_i32_s(aP)
	goto aA
aD:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[128]))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(cM<<1)+uint32(_consts[19]))))
	aQ = cM * 12
	r = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[20])))
	fN = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[21])))
	if uint32(fN) <= uint32(r) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[20]))) = r + S
	fO = 0
	fP = *(*int32)(unsafe.Add(a, _consts[22]))
	fQ = 254
	*(*uint8)(unsafe.Add(a, uint32(fP+int32(uint32(r)>>4)))) = uint8(fQ)
	if S == fO {
		z = r
		goto e
	}
	fR = 0
	fS = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryFill(m, fS+r, fR, S)
	z = r
	goto e
aV:
	fT = Fn2564(m, S, 0)
	a = m.M
	z = fT
	goto e
aE:
	aR = z
	goto aF
aG:
	cS = cQ
	goto aH
p:
	f4 = Fn2551(m, H)
	a = m.M
	c1 = f4
	goto aN
aL:
	H = base.F64_convert_i32_s(aV)
	goto aM
aP:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[128]))))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c2<<1)+uint32(_consts[19]))))
	aW = c2 * 12
	s = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[20])))
	f6 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[21])))
	if uint32(f6) <= uint32(s) {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[20]))) = s + V
	f7 = 0
	f8 = *(*int32)(unsafe.Add(a, _consts[22]))
	f9 = 254
	*(*uint8)(unsafe.Add(a, uint32(f8+int32(uint32(s)>>4)))) = uint8(f9)
	if V == f7 {
		A = s
		goto f
	}
	ga = 0
	gb = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryFill(m, gb+s, ga, V)
	A = s
	goto f
aW:
	gc = Fn2564(m, V, 0)
	a = m.M
	A = gc
	goto f
aQ:
	aX = A
	goto aR
aS:
	c9 = c7
	goto aT
k:
	gm = Fn2551(m, I)
	a = m.M
	dh = gm
	goto aa
Y:
	I = base.F64_convert_i32_s(a0)
	goto Z
ac:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[128]))))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(di<<1)+uint32(_consts[19]))))
	a1 = di * 12
	t = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[20])))
	gp = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[21])))
	if uint32(gp) <= uint32(t) {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[20]))) = t + W
	gq = 0
	gr = *(*int32)(unsafe.Add(a, _consts[22]))
	gs = 254
	*(*uint8)(unsafe.Add(a, uint32(gr+int32(uint32(t)>>4)))) = uint8(gs)
	if W == gq {
		B = t
		goto b
	}
	gt = 0
	gu = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryFill(m, gu+t, gt, W)
	B = t
	goto b
aX:
	gv = Fn2564(m, W, 0)
	a = m.M
	B = gv
	goto b
ad:
	a2 = B
	goto ae
af:
	do = dm
	goto ag
ai:
	dr = l - a3
	if !(1 <= dr) {
		ab = l
		ak = ai
		goto c
	}
	ds = 0
	a4 = ds
	a5 = ds
	dt = l
	bQ = ai
aY:
	du = d + base.I32_trunc_sat_f64_u(bQ)
	dv = 3
	dw = du + (a5+b)<<(uint(dv)%32)
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = du + (a4+a3)<<(uint(dv)%32)
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	if dz < dx {
		goto aZ
	}
	a6 = dz
a0:
	X = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	gD = base.B2i32(X < Y)
	if X < Y {
		goto a1
	}
	a7 = Y
a2:
	if a7 < a6 {
		aa = dt
		aj = bQ
		goto a3
	}
	gE = 0
	gF = *(*int32)(unsafe.Add(a, _consts[124]))
	dA = (gF + 1) << 3
	a8 = *(*int32)(unsafe.Add(a, _consts[125]))
	if dA <= a8 {
		goto a4
	}
	if a8 != 0 {
		goto a5
	}
	J = float64(4096)
a6:
	if base.F64_gt(J, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(J, float64(2.147483648e+09)) == 0 {
		goto r
	}
	dB = base.I32_trunc_sat_f64_s(J)
a7:
	n = dB
a8:
	if n < dA {
		n = n << 1
		goto a8
	}
	if uint32(n) < 8193 {
		goto a9
	}
	gH = Fn2564(m, n, 0)
	a = m.M
	C = gH
g:
	dD = 2147483647
	if uint32(C) < uint32(dD) {
		goto ba
	}
	ba = dD
bb:
	fe = *(*float64)(unsafe.Add(a, _consts[126]))
	if base.F64_eq(fe, float64(0)) != 0 {
		goto s
	}
	gP = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[124]))
	dE = gQ << 3
	if dE == gP {
		goto s
	}
	dF = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryCopy(m, dF+ba, dF+base.I32_trunc_sat_f64_u(fe), dE)
s:
	*(*int64)(unsafe.Add(a, _consts[127])) = 195
	gR = 0
	*(*float64)(unsafe.Add(a, _consts[126])) = base.F64_convert_i32_u(ba)
	*(*int32)(unsafe.Add(a, _consts[125])) = n
a4:
	fl = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fl
	*(*int64)(unsafe.Add(a, uint32(c))) = fl
	gS = 0
	gT = *(*int32)(unsafe.Add(a, _consts[124]))
	ff = *(*float64)(unsafe.Add(a, _consts[126]))
	dG = gT<<3 + base.I32_trunc_sat_f64_u(ff)
	dH = 2147483647
	if uint32(dG) < uint32(dH) {
		goto bc
	}
	dI = dH
bd:
	dJ = d + dI
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(dJ))) = a6
	gU = 0
	gV = *(*int32)(unsafe.Add(a, _consts[124]))
	dK = gV + 1
	*(*int32)(unsafe.Add(a, _consts[124])) = dK
	aa = dK
	aj = ff
a3:
	dL = a5 + gD
	if cs <= dL {
		ab = aa
		ak = aj
		goto c
	}
	dM = a4 + base.B2i32(Y <= X)
	if dM < dr {
		a4 = dM
		a5 = dL
		dt = aa
		bQ = aj
		goto aY
	}
	ab = aa
	ak = aj
	goto c
aZ:
	a6 = dx
	goto a0
a1:
	a7 = X
	goto a2
r:
	gG = Fn2551(m, J)
	a = m.M
	dB = gG
	goto a7
a5:
	J = base.F64_convert_i32_s(a8)
	goto a6
a9:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[128]))))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(dC<<1)+uint32(_consts[19]))))
	a9 = dC * 12
	u = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[20])))
	gI = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[21])))
	if uint32(gI) <= uint32(u) {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[20]))) = u + Z
	gJ = 0
	gK = *(*int32)(unsafe.Add(a, _consts[22]))
	gL = 254
	*(*uint8)(unsafe.Add(a, uint32(gK+int32(uint32(u)>>4)))) = uint8(gL)
	if Z == gJ {
		C = u
		goto g
	}
	gM = 0
	gN = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryFill(m, gN+u, gM, Z)
	C = u
	goto g
be:
	gO = Fn2564(m, Z, 0)
	a = m.M
	C = gO
	goto g
ba:
	ba = C
	goto bb
bc:
	dI = dG
	goto bd
m:
	bF = eA - b
	eB = bF + b
	if bF < 2 {
		goto bf
	}
	hg = 0
	bG = *(*int32)(unsafe.Add(a, _consts[2]))
	hq = *(*float64)(unsafe.Add(a, _consts[126]))
	bH = base.I32_trunc_sat_f64_u(hq)
	eC = bG + bH
	w = b + 1
bg:
	bI = w << 3
	eD = eC + bI
	hh = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	if w <= b {
		bJ = bI
		goto t
	}
	E = bI
	eF = w + -1
bh:
	eG = eC + E
	eH = *(*int32)(unsafe.Add(a, uint32(eG+-8)))
	if eH <= eE {
		bJ = E
		goto t
	}
	eI = bH + E
	eJ = 2147483647
	if uint32(eI) < uint32(eJ) {
		goto bi
	}
	eK = eJ
bj:
	eL = bG + eK
	hi = *(*int32)(unsafe.Add(a, uint32(eG+-4)))
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = hi
	*(*int32)(unsafe.Add(a, uint32(eL))) = eH
	eM = E + -8
	eN = eF + -1
	if b <= eN {
		E = eM
		eF = eN
		goto bh
	}
	bJ = eM
t:
	eO = bJ + bH
	eP = 2147483647
	if uint32(eO) < uint32(eP) {
		goto bk
	}
	eQ = eP
bl:
	eR = bG + eQ
	*(*int32)(unsafe.Add(a, uint32(eR)+4)) = hh
	*(*int32)(unsafe.Add(a, uint32(eR))) = eE
	eS = w + 1
	if eS < w {
		goto bm
	}
	bK = eS
bn:
	if bK < eB {
		w = bK
		goto bg
	}
bf:
	if bF < 1 {
		bN = b
		goto bo
	}
	hj = 0
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	hr = *(*float64)(unsafe.Add(a, _consts[126]))
	af = base.I32_trunc_sat_f64_u(hr)
	eT = ae + af
	ag = ae + (af + b<<3)
	x = b
	eU = b
bp:
	bL = x << 3
	bM = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	eV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if x <= b {
		goto u
	}
	eW = *(*int32)(unsafe.Add(a, uint32(eT+bL+-4)))
	if eW+1 < eV {
		goto u
	}
	if bM <= eW {
		ah = x
		goto v
	}
	eX = bL + -8
	hk = *(*int32)(unsafe.Add(a, uint32(eT+eX)))
	eY = eX + af
	eZ = 2147483647
	if uint32(eY) < uint32(eZ) {
		goto bq
	}
	e0 = eZ
br:
	e1 = ae + e0
	*(*int32)(unsafe.Add(a, uint32(e1)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(e1))) = hk
	ah = x
v:
	e6 = eU + 1
	if e6 < eB {
		ag = ag + 8
		x = ah
		eU = e6
		goto bp
	}
	bN = ah
bo:
	*(*int32)(unsafe.Add(a, _consts[124])) = bN
	e7 = bN - b
	goto O
bs:
	eA = ad
	goto m
d:
	*(*int32)(unsafe.Add(a, _consts[123])) = bp
	ez = bd + 1
	if ez < bd {
		goto bt
	}
	bE = ez
bu:
	if bE < q {
		dS = d9 + 1
		bc = bp
		bd = bE
		be = ad
		goto ak
	}
	goto bs
at:
	gY = 0
	gZ = *(*int32)(unsafe.Add(a, _consts[124]))
	eo = (gZ + 1) << 3
	bB = *(*int32)(unsafe.Add(a, _consts[125]))
	if eo <= bB {
		goto bv
	}
	if bB != 0 {
		goto bw
	}
	K = float64(4096)
bx:
	if base.F64_gt(K, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(K, float64(2.147483648e+09)) == 0 {
		goto w
	}
	ep = base.I32_trunc_sat_f64_s(K)
by:
	o = ep
bz:
	if o < eo {
		o = o << 1
		goto bz
	}
	if uint32(o) < 8193 {
		goto bA
	}
	g1 = Fn2564(m, o, 0)
	a = m.M
	D = g1
h:
	er = 2147483647
	if uint32(D) < uint32(er) {
		goto bB
	}
	bD = er
bC:
	fg = *(*float64)(unsafe.Add(a, _consts[126]))
	if base.F64_eq(fg, float64(0)) != 0 {
		goto x
	}
	g9 = 0
	ha = *(*int32)(unsafe.Add(a, _consts[124]))
	es = ha << 3
	if es == g9 {
		goto x
	}
	et = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryCopy(m, et+bD, et+base.I32_trunc_sat_f64_u(fg), es)
x:
	*(*int64)(unsafe.Add(a, _consts[127])) = 195
	hb = 0
	*(*float64)(unsafe.Add(a, _consts[126])) = base.F64_convert_i32_u(bD)
	*(*int32)(unsafe.Add(a, _consts[125])) = o
bv:
	fm = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fm
	*(*int64)(unsafe.Add(a, uint32(c))) = fm
	hc = 0
	hd = *(*int32)(unsafe.Add(a, _consts[124]))
	hp = *(*float64)(unsafe.Add(a, _consts[126]))
	eu = hd<<3 + base.I32_trunc_sat_f64_u(hp)
	ev = 2147483647
	if uint32(eu) < uint32(ev) {
		goto bD
	}
	ew = ev
bE:
	ex = d + ew
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = d9
	*(*int32)(unsafe.Add(a, uint32(ex))) = d8
	he = 0
	hf = *(*int32)(unsafe.Add(a, _consts[124]))
	ey = hf + 1
	*(*int32)(unsafe.Add(a, _consts[124])) = ey
	ad = ey
	goto d
w:
	g0 = Fn2551(m, K)
	a = m.M
	ep = g0
	goto by
bw:
	K = base.F64_convert_i32_s(bB)
	goto bx
bA:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[128]))))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(eq<<1)+uint32(_consts[19]))))
	bC = eq * 12
	v = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[20])))
	g2 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[21])))
	if uint32(g2) <= uint32(v) {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[20]))) = v + ac
	g3 = 0
	g4 = *(*int32)(unsafe.Add(a, _consts[22]))
	g5 = 254
	*(*uint8)(unsafe.Add(a, uint32(g4+int32(uint32(v)>>4)))) = uint8(g5)
	if ac == g3 {
		D = v
		goto h
	}
	g6 = 0
	g7 = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryFill(m, g7+v, g6, ac)
	D = v
	goto h
bF:
	g8 = Fn2564(m, ac, 0)
	a = m.M
	D = g8
	goto h
bB:
	bD = D
	goto bC
bD:
	ew = eu
	goto bE
bt:
	bE = 2147483647
	goto bu
bi:
	eK = eI
	goto bj
bk:
	eQ = eO
	goto bl
bm:
	bK = 2147483647
	goto bn
u:
	e2 = bL + af
	e3 = 2147483647
	if uint32(e2) < uint32(e3) {
		goto bG
	}
	e4 = e3
bH:
	e5 = ae + e4
	*(*int32)(unsafe.Add(a, uint32(e5)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(e5))) = eV
	ah = x + 1
	goto v
bq:
	e0 = eY
	goto br
bG:
	e4 = e2
	goto bH
}
func Fn2713(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var dW, b, bq, br, bs, bt, bu, bv, u, ap, bw, v, aq, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, R, bI, bJ, w, bK, bL int32
	var bM, x, y, h, bN, S, bO, o, bP, bQ, bR, bS, ar, as, dX, dY int64
	var at, au, bT, bU, av, aw, dZ, d0, bV, z, e, p, ax, i, bW, d int64
	var bX, A, B, bY, bZ, T, b0, b1, b2, b3, b4, ay, d1, az, C, b5 int64
	var b6, U, b7, b8, b9, ca, cb, d2, d3, D, cc, E, cd, ce, V, cf int64
	var cg, ch, ci, cj, aA, d4, aB, F, ck, cl, W, cm, cn, co, cp, cq int64
	var d5, d6, G, cr, H, cs, ct, X, cu, cv, cw, cx, cy, aC, d7, aD int64
	var I, cz, cA, Y, cB, cC, cD, cE, cF, d8, d9, J, cG, K, cH, cI int64
	var Z, cJ, cK, cL, cM, cN, aE, ea, aF, L, cO, cP, aa, cQ, cR, cS int64
	var cT, cU, eb, ec, N, cV, O, cW, cX, ab, cY, cZ, c0, c1, c2, aG int64
	var ed, aH, P, c3, c4, ac, c5, c6, c7, c8, c9, da, db, c, ad, aI int64
	var ee, ef, dc, dd, j, de, df, dg, q, k, dh, aJ, di, dj, aK, aL int64
	var dk, dl, aM, aN, dm, aO, dn, do, dp, dq, dr, aP, ds, dt, aQ, aR int64
	var du, dv, aS, aT, dw, aU, aV, dx, ae, dy, af, dz, ag, aW, ah, ai int64
	var aX, aY, dA, aZ, a0, a1, a2, dB, a3, a4, dC, a5, a6, a7, a8, dD int64
	var dE, a9, Q, l, n, ba, aj, bb, dF, bc, bd, be, dG, bf, dH, dI int64
	var ak, r, bg, al, bh, dJ, bi, bj, bk, dK, bl, bm, dL, s, t, am int64
	var an, dM, dN, dO, dP, dQ, dR, bn, ao, dS, bo, bp, eg, eh, dT, dU int64
	var dV, f, g int64
	dW = m.G0
	b = dW - 208
	m.G0 = b
	bM = 281474976710655
	x = l4 & bM
	y = l2 & bM
	h = (l4 ^ l2) & int64(-9223372036854775807-1)
	bN = 48
	bq = 32767
	br = base.I32_wrap_i64(int64(uint64(l4)>>(uint(bN)%64))) & bq
	bs = base.I32_wrap_i64(int64(uint64(l2)>>(uint(bN)%64))) & bq
	if uint32(bs+-32767) < 4294934530 {
		goto g
	}
	if 4294934530 <= uint32(br+-32767) {
		z = l1
		e = l3
		p = x
		ax = y
		aq = 0
		goto b
	}
g:
	S = l2 & 9223372036854775807
	bO = 9223090561878065152
	if S == bO {
		goto h
	}
	bt = base.B2i32(uint64(S) < uint64(bO))
i:
	if bt != 0 {
		goto j
	}
	f = l1
	g = l2 | 140737488355328
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	m.G0 = b + 208
	return
b:
	bx = b + 160
	i = p | 281474976710656
	bW = i << 15
	d = int64(uint64(e)>>49) | bW
	bX = 0
	A = 8432131806905394308 - d
	B = 32
	bY = int64(uint64(A) >> (uint(B) % 64))
	bZ = int64(uint64(d) >> (uint(B) % 64))
	T = 4294967295
	b0 = A & T
	b1 = d & T
	b2 = b0 * b1
	b3 = int64(uint64(b2)>>(uint(B)%64)) + b0*bZ
	b4 = b3&T + bY*b1
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = bX*d + bX*A + bY*bZ + int64(uint64(b3)>>(uint(B)%64)) + int64(uint64(b4)>>(uint(B)%64))
	*(*int64)(unsafe.Add(a, uint32(bx))) = b4<<(uint(B)%64) | b2&T
	by = b + 144
	ay = 0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	az = ay - d1
	C = 32
	b5 = int64(uint64(A) >> (uint(C) % 64))
	b6 = int64(uint64(az) >> (uint(C) % 64))
	U = 4294967295
	b7 = A & U
	b8 = az & U
	b9 = b7 * b8
	ca = int64(uint64(b9)>>(uint(C)%64)) + b7*b6
	cb = ca&U + b5*b8
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = ay*az + ay*A + b5*b6 + int64(uint64(ca)>>(uint(C)%64)) + int64(uint64(cb)>>(uint(C)%64))
	*(*int64)(unsafe.Add(a, uint32(by))) = cb<<(uint(C)%64) | b9&U
	bz = b + 128
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	D = int64(uint64(d2)>>63) | d3<<1
	cc = 0
	E = 32
	cd = int64(uint64(d) >> (uint(E) % 64))
	ce = int64(uint64(D) >> (uint(E) % 64))
	V = 4294967295
	cf = d & V
	cg = D & V
	ch = cf * cg
	ci = int64(uint64(ch)>>(uint(E)%64)) + cf*ce
	cj = ci&V + cd*cg
	*(*int64)(unsafe.Add(a, uint32(bz)+8)) = cc*D + cc*d + cd*ce + int64(uint64(ci)>>(uint(E)%64)) + int64(uint64(cj)>>(uint(E)%64))
	*(*int64)(unsafe.Add(a, uint32(bz))) = cj<<(uint(E)%64) | ch&V
	bA = b + 112
	aA = 0
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	aB = aA - d4
	F = 32
	ck = int64(uint64(aB) >> (uint(F) % 64))
	cl = int64(uint64(D) >> (uint(F) % 64))
	W = 4294967295
	cm = aB & W
	cn = D & W
	co = cm * cn
	cp = int64(uint64(co)>>(uint(F)%64)) + cm*cl
	cq = cp&W + ck*cn
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = aA*D + aA*aB + ck*cl + int64(uint64(cp)>>(uint(F)%64)) + int64(uint64(cq)>>(uint(F)%64))
	*(*int64)(unsafe.Add(a, uint32(bA))) = cq<<(uint(F)%64) | co&W
	bB = b + 96
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	G = int64(uint64(d5)>>63) | d6<<1
	cr = 0
	H = 32
	cs = int64(uint64(d) >> (uint(H) % 64))
	ct = int64(uint64(G) >> (uint(H) % 64))
	X = 4294967295
	cu = d & X
	cv = G & X
	cw = cu * cv
	cx = int64(uint64(cw)>>(uint(H)%64)) + cu*ct
	cy = cx&X + cs*cv
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = cr*G + cr*d + cs*ct + int64(uint64(cx)>>(uint(H)%64)) + int64(uint64(cy)>>(uint(H)%64))
	*(*int64)(unsafe.Add(a, uint32(bB))) = cy<<(uint(H)%64) | cw&X
	bC = b + 80
	aC = 0
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	aD = aC - d7
	I = 32
	cz = int64(uint64(aD) >> (uint(I) % 64))
	cA = int64(uint64(G) >> (uint(I) % 64))
	Y = 4294967295
	cB = aD & Y
	cC = G & Y
	cD = cB * cC
	cE = int64(uint64(cD)>>(uint(I)%64)) + cB*cA
	cF = cE&Y + cz*cC
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = aC*G + aC*aD + cz*cA + int64(uint64(cE)>>(uint(I)%64)) + int64(uint64(cF)>>(uint(I)%64))
	*(*int64)(unsafe.Add(a, uint32(bC))) = cF<<(uint(I)%64) | cD&Y
	bD = b + 64
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	J = int64(uint64(d8)>>63) | d9<<1
	cG = 0
	K = 32
	cH = int64(uint64(d) >> (uint(K) % 64))
	cI = int64(uint64(J) >> (uint(K) % 64))
	Z = 4294967295
	cJ = d & Z
	cK = J & Z
	cL = cJ * cK
	cM = int64(uint64(cL)>>(uint(K)%64)) + cJ*cI
	cN = cM&Z + cH*cK
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = cG*J + cG*d + cH*cI + int64(uint64(cM)>>(uint(K)%64)) + int64(uint64(cN)>>(uint(K)%64))
	*(*int64)(unsafe.Add(a, uint32(bD))) = cN<<(uint(K)%64) | cL&Z
	bE = b + 48
	aE = 0
	ea = *(*int64)(unsafe.Add(a, uint32(b)+72))
	aF = aE - ea
	L = 32
	cO = int64(uint64(aF) >> (uint(L) % 64))
	cP = int64(uint64(J) >> (uint(L) % 64))
	aa = 4294967295
	cQ = aF & aa
	cR = J & aa
	cS = cQ * cR
	cT = int64(uint64(cS)>>(uint(L)%64)) + cQ*cP
	cU = cT&aa + cO*cR
	*(*int64)(unsafe.Add(a, uint32(bE)+8)) = aE*J + aE*aF + cO*cP + int64(uint64(cT)>>(uint(L)%64)) + int64(uint64(cU)>>(uint(L)%64))
	*(*int64)(unsafe.Add(a, uint32(bE))) = cU<<(uint(L)%64) | cS&aa
	bF = b + 32
	eb = *(*int64)(unsafe.Add(a, uint32(b)+48))
	ec = *(*int64)(unsafe.Add(a, uint32(b)+56))
	N = int64(uint64(eb)>>63) | ec<<1
	cV = 0
	O = 32
	cW = int64(uint64(d) >> (uint(O) % 64))
	cX = int64(uint64(N) >> (uint(O) % 64))
	ab = 4294967295
	cY = d & ab
	cZ = N & ab
	c0 = cY * cZ
	c1 = int64(uint64(c0)>>(uint(O)%64)) + cY*cX
	c2 = c1&ab + cW*cZ
	*(*int64)(unsafe.Add(a, uint32(bF)+8)) = cV*N + cV*d + cW*cX + int64(uint64(c1)>>(uint(O)%64)) + int64(uint64(c2)>>(uint(O)%64))
	*(*int64)(unsafe.Add(a, uint32(bF))) = c2<<(uint(O)%64) | c0&ab
	bG = b + 16
	aG = 0
	ed = *(*int64)(unsafe.Add(a, uint32(b)+40))
	aH = aG - ed
	P = 32
	c3 = int64(uint64(aH) >> (uint(P) % 64))
	c4 = int64(uint64(N) >> (uint(P) % 64))
	ac = 4294967295
	c5 = aH & ac
	c6 = N & ac
	c7 = c5 * c6
	c8 = int64(uint64(c7)>>(uint(P)%64)) + c5*c4
	c9 = c8&ac + c3*c6
	*(*int64)(unsafe.Add(a, uint32(bG)+8)) = aG*N + aG*aH + c3*c4 + int64(uint64(c8)>>(uint(P)%64)) + int64(uint64(c9)>>(uint(P)%64))
	*(*int64)(unsafe.Add(a, uint32(bG))) = c9<<(uint(P)%64) | c7&ac
	bH = aq + (bs - br)
	da = 2
	db = z << (uint(da) % 64)
	c = 32
	ad = int64(uint64(db) >> (uint(c) % 64))
	aI = 0
	ee = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ef = *(*int64)(unsafe.Add(a, uint32(b)+24))
	dc = -1
	dd = int64(uint64(ee)>>63) | ef<<1 + dc
	j = int64(uint64(dd) >> (uint(c) % 64))
	de = e << 15
	df = int64(uint64(de) >> (uint(c) % 64))
	dg = j * df
	q = 4294967295
	k = dd & q
	dh = d & q
	aJ = dg + k*dh
	di = de & 4294934528
	dj = j * di
	aK = dj + k*df
	aL = aJ + (int64(uint64(aK)>>(uint(c)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(aK) < uint64(dj)))<<(uint(c)%64))
	dk = j * dh
	dl = int64(uint64(bW) >> (uint(c) % 64))
	aM = dk + k*dl
	aN = aL + aM<<(uint(c)%64)
	dm = aK << (uint(c) % 64)
	aO = aN + base.I64_extend_i32_u(base.B2i32(uint64(dm+k*di) < uint64(dm)))
	dn = aI - aO
	do = int64(uint64(dn) >> (uint(c) % 64))
	dp = do * j
	dq = aI - (int64(uint64(aM)>>(uint(c)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(aM) < uint64(dk)))<<(uint(c)%64) + j*dl + (base.I64_extend_i32_u(base.B2i32(uint64(aJ) < uint64(dg))) + base.I64_extend_i32_u(base.B2i32(uint64(aL) < uint64(aJ))) + base.I64_extend_i32_u(base.B2i32(uint64(aN) < uint64(aL))) + base.I64_extend_i32_u(base.B2i32(uint64(aO) < uint64(aN)))) + base.I64_extend_i32_u(base.B2i32(aO != aI)))
	dr = dq & q
	aP = dp + dr*k
	ds = dn & q
	dt = ds * j
	aQ = dt + do*k
	aR = aP + (int64(uint64(aQ)>>(uint(c)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(aQ) < uint64(dt)))<<(uint(c)%64))
	du = dr * j
	dv = int64(uint64(dq) >> (uint(c) % 64))
	aS = du + dv*k
	aT = aR + aS<<(uint(c)%64)
	dw = aQ << (uint(c) % 64)
	aU = aT + base.I64_extend_i32_u(base.B2i32(uint64(dw+ds*k) < uint64(dw)))
	aV = aU + -2
	dx = base.I64_extend_i32_u(base.B2i32(uint64(aP) < uint64(dp))) + base.I64_extend_i32_u(base.B2i32(uint64(aR) < uint64(aP))) + base.I64_extend_i32_u(base.B2i32(uint64(aT) < uint64(aR))) + (int64(uint64(aS)>>(uint(c)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(aS) < uint64(du)))<<(uint(c)%64) + dv*j) + base.I64_extend_i32_u(base.B2i32(uint64(aU) < uint64(aT))) + base.I64_extend_i32_u(base.B2i32(uint64(aV) < uint64(aU))) + dc
	ae = int64(uint64(dx) >> (uint(c) % 64))
	dy = ad * ae
	af = int64(uint64(aV) >> (uint(c) % 64))
	dz = ax << (uint(da) % 64)
	ag = int64(uint64(dz)>>(uint(c)%64)) | 262144
	aW = dy + af*ag
	ah = dx & q
	ai = (int64(uint64(z)>>62) | dz) & q
	aX = aW + ah*ai
	aY = aV & q
	dA = aY * ai
	aZ = dA + af*ad
	a0 = db & 4294967292
	a1 = aZ + ah*a0
	a2 = aX + (base.I64_extend_i32_u(base.B2i32(uint64(aZ) < uint64(dA))) + base.I64_extend_i32_u(base.B2i32(uint64(a1) < uint64(aZ))))
	dB = ah * ag
	a3 = dB + ai*ae
	a4 = a2 + a3<<(uint(c)%64)
	dC = aY * ag
	a5 = dC + af*ai
	a6 = a5 + a0*ae
	a7 = a6 + ah*ad
	a8 = a4 + (int64(uint64(a7)>>(uint(c)%64)) | (base.I64_extend_i32_u(base.B2i32(uint64(a5) < uint64(dC)))+base.I64_extend_i32_u(base.B2i32(uint64(a6) < uint64(a5)))+base.I64_extend_i32_u(base.B2i32(uint64(a7) < uint64(a6))))<<(uint(c)%64))
	dD = aY * ad
	dE = dD + af*a0
	a9 = a1 + (int64(uint64(dE)>>(uint(c)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(dE) < uint64(dD)))<<(uint(c)%64))
	Q = a8 + (base.I64_extend_i32_u(base.B2i32(uint64(a9) < uint64(a1))) + base.I64_extend_i32_u(base.B2i32(uint64(a9+a7<<(uint(c)%64)) < uint64(a9))))
	l = base.I64_extend_i32_u(base.B2i32(uint64(aW) < uint64(dy))) + base.I64_extend_i32_u(base.B2i32(uint64(aX) < uint64(aW))) + ag*ae + base.I64_extend_i32_u(base.B2i32(uint64(a2) < uint64(aX))) + (base.I64_extend_i32_u(base.B2i32(uint64(a3) < uint64(dB)))<<(uint(c)%64) | int64(uint64(a3)>>(uint(c)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(a4) < uint64(a2))) + base.I64_extend_i32_u(base.B2i32(uint64(a8) < uint64(a4))) + base.I64_extend_i32_u(base.B2i32(uint64(Q) < uint64(a8)))
	if 562949953421312 <= uint64(l) {
		goto k
	}
	n = 32
	ba = int64(uint64(Q) >> (uint(n) % 64))
	aj = 4294967295
	bb = e & aj
	dF = ba * bb
	bc = Q & aj
	bd = int64(uint64(e) >> (uint(n) % 64))
	be = dF + bc*bd
	dG = be << (uint(n) % 64)
	bf = dG + bc*bb
	dH = 0
	s = dH - bf
	t = Q
	am = l
	R = bH + -1
	an = z<<49 - (base.I64_extend_i32_u(base.B2i32(uint64(bf) < uint64(dG))) + (int64(uint64(be)>>(uint(n)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(be) < uint64(dF)))<<(uint(n)%64) + (bc*(p&aj) + ba*bd + l&aj*bb)) + (e*int64(uint64(l)>>(uint(n)%64))+Q*int64(uint64(i)>>(uint(n)%64))+ba*p+bd*l)<<(uint(n)%64)) - base.I64_extend_i32_u(base.B2i32(bf != dH))
l:
	if R <= 16383 {
		goto m
	}
	f = 0
	g = h | 9223090561878065152
	goto a
j:
	o = l4 & 9223372036854775807
	bP = 9223090561878065152
	if o == bP {
		goto n
	}
	bu = base.B2i32(uint64(o) < uint64(bP))
o:
	if bu != 0 {
		goto p
	}
	f = l3
	g = l4 | 140737488355328
	goto a
h:
	bt = base.B2i32(l1 == 0)
	goto i
p:
	if l1|(S^9223090561878065152) != 0 {
		goto q
	}
	if base.B2i32(l3|(o^9223090561878065152) == 0) == 0 {
		goto r
	}
	f = 0
	g = 9223231299366420480
	goto a
n:
	bu = base.B2i32(l3 == 0)
	goto o
c:
	f = 0
	g = bV
	goto a
q:
	if l3|(o^9223090561878065152) == 0 {
		bV = h
		goto c
	}
	if l1|S != 0 {
		goto s
	}
	if l3|o == 0 {
		goto t
	}
	bQ = h
u:
	f = 0
	g = bQ
	goto a
r:
	bV = h | 9223090561878065152
	goto c
s:
	if l3|o != 0 {
		goto v
	}
	f = 0
	g = h | 9223090561878065152
	goto a
t:
	bQ = 9223231299366420480
	goto u
v:
	if 281474976710656 <= uint64(S) {
		at = l1
		au = y
		ap = 0
		goto w
	}
	bv = b + 192
	if y != 0 {
		goto x
	}
	bR = base.I64_clz(l1) + 64
y:
	u = (base.I32_wrap_i64(bR) + -15) & 255
	if u <= 63 {
		goto z
	}
	ar = 0
	as = l1 << (uint(base.I64_extend_i32_u(u)) % 64)
d:
	*(*int64)(unsafe.Add(a, uint32(bv))) = ar
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = as
	dX = *(*int64)(unsafe.Add(a, uint32(b)+200))
	dY = *(*int64)(unsafe.Add(a, uint32(b)+192))
	at = dY
	au = dX
	ap = 1 - u
w:
	if 281474976710656 <= uint64(o) {
		z = at
		e = l3
		p = x
		ax = au
		aq = ap
		goto b
	}
	bw = b + 176
	if x != 0 {
		goto A
	}
	bT = base.I64_clz(l3) + 64
B:
	v = (base.I32_wrap_i64(bT) + -15) & 255
	if v <= 63 {
		goto C
	}
	av = 0
	aw = l3 << (uint(base.I64_extend_i32_u(v)) % 64)
e:
	*(*int64)(unsafe.Add(a, uint32(bw))) = av
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = aw
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+184))
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	z = at
	e = d0
	p = dZ
	ax = au
	aq = v + ap + -1
	goto b
x:
	bR = base.I64_clz(y)
	goto y
z:
	if u == 0 {
		ar = l1
		as = y
		goto d
	}
	bS = base.I64_extend_i32_u(u)
	ar = l1 << (uint(bS) % 64)
	as = int64(uint64(l1)>>(uint(base.I64_extend_i32_u(0-u))%64)) | y<<(uint(bS)%64)
	goto d
A:
	bT = base.I64_clz(x)
	goto B
C:
	if v == 0 {
		av = l3
		aw = x
		goto e
	}
	bU = base.I64_extend_i32_u(v)
	av = l3 << (uint(bU) % 64)
	aw = int64(uint64(l3)>>(uint(base.I64_extend_i32_u(0-v))%64)) | x<<(uint(bU)%64)
	goto e
k:
	dI = 1
	ak = int64(uint64(Q)>>(uint(dI)%64)) | l<<63
	r = 32
	bg = int64(uint64(ak) >> (uint(r) % 64))
	al = 4294967295
	bh = e & al
	dJ = bg * bh
	bi = ak & al
	bj = int64(uint64(e) >> (uint(r) % 64))
	bk = dJ + bi*bj
	dK = bk << (uint(r) % 64)
	bl = dK + bi*bh
	bm = int64(uint64(l) >> (uint(dI) % 64))
	dL = 0
	s = dL - bl
	t = ak
	am = bm
	R = bH
	an = z<<48 - (base.I64_extend_i32_u(base.B2i32(uint64(bl) < uint64(dK))) | (ak*int64(uint64(i)>>(uint(r)%64))+e*int64(uint64(l)>>33)+bj*bm+bg*p)<<(uint(r)%64) + (int64(uint64(bk)>>(uint(r)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(bk) < uint64(dJ)))<<(uint(r)%64) + (bm&al*bh + bg*bj + bi*(p&al)))) - base.I64_extend_i32_u(base.B2i32(bl != dL))
	goto l
m:
	bI = R + 16383
	if -16383 < R {
		goto D
	}
	if bI != 0 {
		goto E
	}
	dM = 1
	dN = an<<(uint(dM)%64) | int64(uint64(s)>>63)
	if dN == i {
		goto F
	}
	bJ = base.B2i32(uint64(i) < uint64(dN))
G:
	dO = t + base.I64_extend_i32_u(bJ)
	dP = am&281474976710655 + base.I64_extend_i32_u(base.B2i32(uint64(dO) < uint64(t)))
	if uint64(dP) < 281474976710656 {
		goto H
	}
	f = 0
	g = h | 281474976710656
	goto a
I:
	f = 0
	g = h
	goto a
D:
	dT = 1
	dU = an<<(uint(dT)%64) | int64(uint64(s)>>63)
	if dU == i {
		goto J
	}
	bL = base.B2i32(uint64(i) <= uint64(dU))
K:
	dV = t + base.I64_extend_i32_u(bL)
	f = dV
	g = am&281474976710655 | h + base.I64_extend_i32_u(base.B2i32(uint64(dV) < uint64(t))) + base.I64_extend_i32_u(bI)<<48
	goto a
E:
	w = (2 - R) & 127
	if 112 < uint32(w) {
		goto I
	}
	dQ = 1
	dR = an<<(uint(dQ)%64) | int64(uint64(s)>>63)
	if dR == i {
		goto L
	}
	bK = base.B2i32(uint64(i) < uint64(dR))
M:
	bn = t + base.I64_extend_i32_u(bK)
	ao = am + base.I64_extend_i32_u(base.B2i32(uint64(bn) < uint64(t)))
	if w <= 63 {
		goto N
	}
	bo = int64(uint64(ao) >> (uint(base.I64_extend_i32_u(w)) % 64))
	bp = 0
f:
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	eg = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eh = *(*int64)(unsafe.Add(a, uint32(b)))
	f = eh
	g = eg&281474976710655 | h
	goto a
H:
	f = dO
	g = dP | h
	goto a
F:
	bJ = base.B2i32(uint64(e) < uint64(s<<(uint(dM)%64)))
	goto G
L:
	bK = base.B2i32(uint64(e) < uint64(s<<(uint(dQ)%64)))
	goto M
N:
	if w == 0 {
		bo = bn
		bp = ao
		goto f
	}
	dS = base.I64_extend_i32_u(w)
	bo = ao<<(uint(base.I64_extend_i32_u(0-w))%64) | int64(uint64(bn)>>(uint(dS)%64))
	bp = int64(uint64(ao) >> (uint(dS) % 64))
	goto f
J:
	bL = base.B2i32(uint64(e) <= uint64(s<<(uint(dT)%64)))
	goto K
}
