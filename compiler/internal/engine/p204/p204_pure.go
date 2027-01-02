package p204

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p203"
	"unsafe"
)

func Fn954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aD, b, aE, aF, aG, e, n, o, aH, aI, G, t, d, H, aJ, aK int32
	var I, aL, aM, u, aN, aO, aP, J, aQ, f, aR, aS, aT, aU, aV, aW int32
	var aX, aY, K, aZ, a0, L, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, p, bc, N, v, w, x, bd, be, bf, y, q, O, P, bg, z int32
	var A, Q, R, bh, bi, bj, bk, bl int32
	var c, S, T, k, U, V, W, X, Y, bm, Z, bn, bo, bp, bq, g int64
	var br, B, aa, bs, bt, C, bu, bv, D, h, ab, ac, bw, bx, i, by int64
	var bz, bA, bB, bC, ad, bD, bE, ae, af, ag, ah, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, l, bU, bV, ai, aj, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, ak int64
	var cc, cd, al, am, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int64
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, an, cE int64
	var cF, cG, j, ao, ap, aq, cH, cI, cJ, cK, ar, cL, cM, cN, cO, cP int64
	var cQ, cR, cS, cT, cU, cV int64
	var cW, cX, cY, cZ, as, c0, E, F, c1, at, au, r, av, aw, ax, ay float64
	var c2, az, s, aA, aB, aC, c3, c4 float64
	aD = m.G0
	b = aD - 3184
	m.G0 = b
	if 33030144 <= uint32(b+1136) {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aE-(b+1136)) < 131073 {
		goto j
	}
	Fn8678(m, b+1136)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
j:
	c = 0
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
	aG = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	n = Fn10114(m, aG, 2)
	a = m.M
	o = e + n
	cW = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = cW
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(o)+32)) = uint8(S)
	if uint32(base.I32_wrap_i64(S)) < 3 {
		goto q
	}
	Fn10056(m, n)
	a = m.M
q:
	T = 6
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = T
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = k
	U = 7
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = k
	V = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = k
	Fn8869(m, b+1120, b+816, b+800, b+784)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	*(*float64)(unsafe.Add(a, uint32(o)+8)) = cX
	W = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(W)
	if uint32(base.I32_wrap_i64(W)) < 3 {
		goto r
	}
	Fn10056(m, n)
	a = m.M
r:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Y
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bm
	Z = Y & 4294967295
	if Z == 72 {
		goto s
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bo
	Fn9115(m, b+1088, b+768)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bq
	Fn10116(m, b+752)
	a = m.M
s:
	cY = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	G = base.I32_trunc_sat_f64_u(cY)
	t = e + G
	d = 0
b:
	if Z != 72 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if H <= d {
		goto e
	}
	if uint32(H) <= uint32(d) {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(aJ) <= uint32(d) {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = *(*int64)(unsafe.Add(a, uint32(e+aK+d<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto u
	}
	C = 1
	E = base.F64_reinterpret_i64(g)
k:
	f = d + 1
	i = C
	r = E
f:
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = i
	by = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = by
	if 1 < uint64(i+-1) {
		goto v
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	aw = float64(0)
	if base.F64_gt(av, aw)|base.F64_lt(av, aw) != 1 {
		d = f
		goto b
	}
w:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bC
	Fn8778(m, b+880, b+128)
	a = m.M
	ad = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(ad+-1) {
		goto x
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+880))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) == 1 {
		goto l
	}
m:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b))) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bO
	Fn8871(m, b+928, b+16, b)
	a = m.M
	aV = m.ExcPending
	if aV == 0 {
		d = f
		goto b
	}
a:
	return
e:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if bP != 0 {
		goto y
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if base.I32_trunc_sat_f64_u(c2) == 0 {
		goto z
	}
y:
	Fn10117(m)
	a = m.M
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bR
	Fn9116(m, b+928, b+704)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
z:
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bT
	Fn10157(m, b+1104, b+688, 443848, 3883704)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	l = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	aY = base.B2i32(l == 0)
	if aY == 0 {
		goto A
	}
	s = float64(1)
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = s
	aA = float64(0)
	if base.F64_gt(s, aA)|base.F64_lt(s, aA) != 0 {
		goto c
	}
	if l == 0 {
		goto n
	}
	K = base.I32_trunc_sat_f64_u(az)
	if l != 7 {
		goto C
	}
	if K == 0 {
		goto n
	}
C:
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bV
	aZ = *(*int32)(unsafe.Add(a, _consts[2]))
	a0 = Fn10113(m, aZ+3134, n)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(a0)
	L = base.I32_wrap_i64(l)
	if L == 81 {
		goto D
	}
	if L != 72 {
		goto E
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e+K)+12))
	if a1 == 0 {
		goto F
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ai
	Fn10157(m, b+1008, b+512, 296120, 3884208)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b0
	Fn9876(m, b+1040, b+496, b+480, b+464, b+448)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
c:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cD
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	p = e + base.I32_trunc_sat_f64_u(c3)
	bc = *(*int32)(unsafe.Add(a, uint32(p)+20))
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	v = N
	w = N
	x = bc
G:
	if w != v {
		goto H
	}
	y = w
	q = x
I:
	O = e + y
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P <= q {
		goto J
	}
	bg = *(*int32)(unsafe.Add(a, uint32(O)+4))
	z = e + (bg + q<<3)
	A = q
K:
	j = *(*int64)(unsafe.Add(a, uint32(z)))
	if j != -1 {
		goto L
	}
	Q = A + 1
	if P != Q {
		z = z + 8
		A = Q
		goto K
	}
J:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	m.G0 = b + 3184
	return
t:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bv
	Fn9207(m, b+928, b+736)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+936))
	F = *(*float64)(unsafe.Add(a, uint32(b)+928))
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	u = e + base.I32_trunc_sat_f64_u(c1)
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(aN) < 3 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(aO) <= 2 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = *(*int64)(unsafe.Add(a, uint32(e+aP)+16))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = h
h:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if 1 < uint64(ac+-1) {
		goto N
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+896))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) != 1 {
		f = d
		i = D
		r = F
		goto f
	}
	goto e
d:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(G)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	bs = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bs
	Fn9424(m, b+928, b+160, d)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+936))
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+928))
	C = bt
	E = c0
	goto k
u:
	if g&4398046511104 == 0 {
		goto O
	}
	I = b + 928
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	br = *(*int64)(unsafe.Add(a, uint32(b)+936))
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+928))
	B = br
	as = cZ
P:
	if base.I32_wrap_i64(B) != 0 {
		C = B
		E = as
		goto k
	}
	goto d
O:
	B = int64(uint64(g)>>43) & 255
	as = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto P
g:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ab
	goto h
M:
	if h&4398046511104 != 0 {
		J = b + 896
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
N:
	if ac == 0 {
		f = d
		i = D
		r = F
		goto f
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bx
	aQ = Fn10003(m, b+720)
	a = m.M
	if aQ != 0 {
		goto e
	}
	f = d
	i = D
	r = F
	goto f
v:
	if i == 0 {
		d = f
		goto b
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bA
	aR = Fn10003(m, b+144)
	a = m.M
	if aR == 0 {
		d = f
		goto b
	}
	goto w
l:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = af
	ag = 4676515423024316416
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ag
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	Fn9303(m, b+1024, b+96, b+80, -130334799)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bK
	Fn9870(m, b+928, b+64, b+48, b+32)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	d = f
	goto b
x:
	if ad == 0 {
		goto m
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bE
	aS = Fn10003(m, b+112)
	a = m.M
	if aS == 0 {
		goto m
	}
	goto l
A:
	s = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(az) == 0))
	goto B
i:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cy
	Fn9626(m, b+1040, b+560, b+544, b+528)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto c
n:
	Fn10017(m, 42, 97192)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cn
	Fn10157(m, b+992, b+384, 296120, 6221760)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cs
	Fn9876(m, b+928, b+368, b+352, b+336, b+320)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto c
D:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cb
	Fn8778(m, b+848, b+672)
	a = m.M
	ak = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(ak+-1) {
		goto Q
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+848))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) == 1 {
		goto o
	}
	goto i
F:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b6
	Fn8725(m, b+1040, b+432, b+416, b+400)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto c
o:
	al = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = al
	Fn10157(m, b+1008, b+640, 296120, 3884280)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ci
	Fn9876(m, b+1040, b+624, b+608, b+592, b+576)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto c
Q:
	if ak == 0 {
		goto i
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cd
	a5 = Fn10003(m, b+656)
	a = m.M
	if a5 == 0 {
		goto i
	}
	goto o
H:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(v)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = an
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = an
	cG = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cG
	bd = Fn8894(m, b+304, b+288, x)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	y = bf
	q = bd
	goto I
L:
	if 18444492273895866367 < uint64(j) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = j
p:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ap
	cH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cK
	Fn10157(m, b+928, b+272, 444072, 3884352)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = c4
	ar = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cN = *(*int64)(unsafe.Add(a, uint32(l1)))
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cM
	Fn9870(m, b+928, b+256, b+240, b+224)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cR
	Fn10157(m, b+1056, b+208, 444040, 3884424)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cV
	Fn9881(m, b+928, b+192, b+176)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	v = y
	w = bl
	x = A + 1
	goto G
R:
	if j&4398046511104 != 0 {
		R = b + 928
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto p
}
func Fn1351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ay, b, az, aA, aB, d, e, aC, g, c, h, aD, aE, aF, aG, l int32
	var i, aH, n, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, o, p int32
	var aT, q, r, aU, aV, aW, s, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs int32
	var f, t, bt, bu, bv, u, v, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, w, bH, bI, bJ, bK, bL, x, bM, bN, bO, y, bP, bQ, bR int64
	var bS, bT, z, bU, bV, bW, A, j, bX, B, C, k, bY, D, E, bZ int64
	var F, G, H, I, b0, b1, J, K, L, b2, b3, b4, N, O, P, b5 int64
	var b6, b7, Q, R, S, b8, b9, ca, T, U, V, cb, cc, cd, W, X int64
	var Y, ce, cf, cg, Z, aa, ab, ch, ci, cj, ac, ad, ae, ck, cl, cm int64
	var af, ag, ah, cn, co, cp, ai, aj, ak, cq, cr, cs, al, am, an, ct int64
	var cu, ao, ap, aq, ar, cv, cw, as, at, au, cx, cy, cz, av int64
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, aw, cJ, ax float64
	ay = m.G0
	b = ay - 3488
	m.G0 = b
	if 33030144 <= uint32(b+1440) {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(az-(b+1440)) < 131073 {
		goto b
	}
	Fn8678(m, b+1440)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = f
	aB = 0
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	e = Fn10114(m, l1, 10)
	a = m.M
	aC = Fn10113(m, d+4147, e)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	c = e + g
	h = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_convert_i32_u(aC)
	Fn10056(m, e)
	a = m.M
	aD = Fn10113(m, d+4150, aB)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = base.F64_convert_i32_u(aD)
	Fn10056(m, e)
	a = m.M
	aE = Fn10113(m, d+4151, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(aE)
	Fn10056(m, e)
	a = m.M
	aF = Fn10113(m, d+4153, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(aF)
	Fn10056(m, e)
	a = m.M
	aG = Fn10113(m, d+4183, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = base.F64_convert_i32_u(aG)
	Fn10056(m, e)
	a = m.M
	l = 2
	Fn9120(m, b+1408, l)
	a = m.M
	cA = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	i = g + base.I32_trunc_sat_f64_u(cA)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4607182418800017408
	aH = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aH)
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3])))
	if n != 0 {
		goto c
	}
	aI = Fn10115(m, 485408)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(aI)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = t
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bv
	Fn9394(m, b+1424, b+896, 2297112, b+880)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
d:
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = u
	v = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = v
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = u
	by = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bz
	Fn9304(m, b+1424, b+864, b+848, b+832)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bA
	cB = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = cB
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aL == 0 {
		goto e
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bE
	Fn9166(m, b+1296, b+816, 485432, b+800, 4341192, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bG
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = w
	cC = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = cC
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = w
	Fn9166(m, b+1296, b+784, 485832, b+768, 4343136, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bL
	aO = Fn10113(m, d+4154, e)
	a = m.M
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(aO)
	bM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = x
	Fn9166(m, b+1424, b+752, 486232, b+736, 4343208, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = y
	cD = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = cD
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = y
	Fn9166(m, b+1296, b+720, 486256, b+704, 4343280, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bT
	aR = Fn10113(m, d+4152, e)
	a = m.M
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(aR)
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = z
	Fn9166(m, b+1296, b+688, 486280, b+672, 4343352, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 37
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(o)
	p = g + o
	A = int64(*(*uint8)(unsafe.Add(a, uint32(p)+2992)))
	cE = *(*float64)(unsafe.Add(a, uint32(p)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = A
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bX
	Fn9881(m, b+1296, b+656, b+640)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	B = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = cF
	if uint32(base.I32_wrap_i64(B)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 37
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(q)
	r = g + q
	C = int64(*(*uint8)(unsafe.Add(a, uint32(r)+3008)))
	cG = *(*float64)(unsafe.Add(a, uint32(r)+3000))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = C
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = k
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bY
	Fn9881(m, b+1296, b+624, b+608)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	D = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = cH
	if uint32(base.I32_wrap_i64(D)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	aV = Fn10113(m, d+4149, e)
	a = m.M
	aW = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(aW)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(aV)
	Fn10056(m, e)
	a = m.M
	s = d + 4162
	aX = Fn10113(m, s, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(aX)
	E = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = E
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bZ
	Fn10157(m, b+1296, b+592, 376, 4344072)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = G
	H = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = I
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = F
	Fn9136(m, b+1296, b+576, b+560, b+544, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = Fn10113(m, d+4163, e)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(a0)
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = J
	K = 4692100175714320384
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = K
	L = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = L
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b4
	Fn9430(m, b+1296, b+528, b+512, b+496)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = Fn10113(m, d+4164, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(a2)
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = N
	O = 4692093853522460672
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = O
	P = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = P
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b7
	Fn9430(m, b+1296, b+480, b+464, b+448)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn10113(m, d+4165, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(a4)
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = Q
	R = 4692093303766646784
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = R
	S = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = S
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ca
	Fn9430(m, b+1296, b+432, b+416, b+400)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = Fn10113(m, d+4166, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(a6)
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = T
	U = 4689017694865850368
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = U
	V = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = V
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cd
	Fn9430(m, b+1296, b+384, b+368, b+352)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn10113(m, d+4167, e)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(a8)
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = W
	X = 4684172422000148480
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = X
	Y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cg
	Fn9430(m, b+1296, b+336, b+320, b+304)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = Fn10113(m, d+4169, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(ba)
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = Z
	aa = 4692093990961414144
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aa
	ab = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cj
	Fn9430(m, b+1296, b+288, b+272, b+256)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = Fn10113(m, d+4170, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(bc)
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ac
	ad = 4692094815595134976
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ad
	ae = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cm
	Fn9430(m, b+1296, b+240, b+224, b+208)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = Fn10113(m, d+4172, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(be)
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = af
	ag = 4692093578644553728
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ag
	ah = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cp
	Fn9430(m, b+1296, b+192, b+176, b+160)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = Fn10113(m, d+4173, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(bg)
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ai
	aj = 4692093028888739840
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aj
	ak = 6
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cs
	Fn9430(m, b+1296, b+144, b+128, b+112)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	if bi != 6 {
		goto h
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	aw = cI
i:
	bk = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(bk)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = aw
	Fn10056(m, e)
	a = m.M
	al = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1352)))
	if al == 6 {
		an = al
		goto j
	}
	bl = Fn10113(m, d+4184, 0)
	a = m.M
	am = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(bl)
	an = am
j:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cu
	Fn10157(m, b+1296, b+96, 376, 4346952)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ap
	aq = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aq
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	Fn9136(m, b+1296, b+80, b+64, b+48, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = Fn10113(m, d+4186, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(bo)
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = as
	at = 4692096739740483584
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = at
	au = 6
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b))) = cz
	Fn9430(m, b+1296, b+32, b+16, b)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if base.I32_wrap_i64(an) != 6 {
		goto k
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	ax = cJ
l:
	br = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(br)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = ax
	Fn10056(m, e)
	a = m.M
	av = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	m.G0 = b + 3488
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(n)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bj = Fn10113(m, s, 0)
	a = m.M
	aw = base.F64_convert_i32_u(bj)
	goto i
k:
	bq = Fn10113(m, d+4184, 0)
	a = m.M
	ax = base.F64_convert_i32_u(bq)
	goto l
}
func Fn1527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aj, b, ak, al, d, f, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, q, g, aA, h, n, aB, r, s, t, aC, aD, aE int32
	var u, i, aF, j, o, aG, v, w, x, aH, aI, aJ, aK, aL, y, z int32
	var e, A, aM, aN, aO, aP, B, k, aQ, l, p, aR, C, D, E, aS int32
	var aT, aU, aV, aW int32
	var c, F, aX, aY, aZ, G, a0, a1, H, I, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, J, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var K, bn, bo, L, bp, bq, N, O, P, Q, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, R, bB, bC, bD, bE, bF, bG, bH, bI, bJ, S, T int64
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, U, V int64
	var bY, bZ, W, b0, b1, b2, b3, b4, b5, b6, b7, b8, X, Y, b9, ca int64
	var cb, cc, cd, ce, cf, cg, Z, ch, ci, cj, ck, cl, cm, cn, co, cp int64
	var cq, cr, cs, ct, aa, ab, cu, cv, cw, cx, cy, cz, ac, ad, cA, cB int64
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL int64
	var cM, ae, af, cN, cO, ag, ah, cP, cQ, cR, cS, cT, cU, cV, cW, cX float64
	var ai, cY, cZ, c0, c1, c2, c3 float64
	aj = m.G0
	b = aj - 3136
	m.G0 = b
	if 33030144 <= uint32(b+1088) {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ak-(b+1088)) < 131073 {
		goto b
	}
	Fn8678(m, b+1088)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	f = d + l1
	F = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	cM = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = F
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aX
	Fn10157(m, b+1040, b+768, 454760, 4078392)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if an != 6 {
		goto j
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aZ
	Fn8778(m, b+832, b+688)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(G+-1) {
		goto k
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+832))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto c
	}
d:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bi
	Fn9881(m, b+816, b+592, b+576)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bk
l:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bm
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(l1)
	K = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	cO = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = K
	if K != 6 {
		goto n
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bo
	Fn8778(m, b+800, b+480)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(L+-1) {
		goto o
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+800))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto e
	}
f:
	S = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = S
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bN
	Fn9870(m, b+816, b+368, b+352, b+336)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bP
p:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bR
q:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bT
	q = 0
	cQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bU == 7 {
		goto r
	}
	g = q
s:
	if g == 0 {
		h = q
		goto t
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = aA
t:
	if h == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[4])))
	if int32(uint32(n)>>16) != h {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	r = d + aB
	s = n & 65535
	t = s << 3
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bV
	cR = *(*float64)(unsafe.Add(a, uint32(r+t+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cR
u:
	U = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = U
	bY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bZ
	Fn9878(m, b+944, b+304, b+288)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	W = int64(*(*uint8)(unsafe.Add(a, uint32(f)+416)))
	cS = *(*float64)(unsafe.Add(a, uint32(f)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b0
	Fn10157(m, b+816, b+272, 6328, 4078680)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b4
	u = 0
	cT = *(*float64)(unsafe.Add(a, uint32(l3)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if b5 == 7 {
		goto v
	}
	i = u
w:
	if i == 0 {
		j = u
		goto x
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = aF
x:
	if j == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[5])))
	if int32(uint32(o)>>16) != j {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	v = d + aG
	w = o & 65535
	x = w << 3
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b6
	cU = *(*float64)(unsafe.Add(a, uint32(v+x+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cU
y:
	X = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = X
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cV = *(*float64)(unsafe.Add(a, uint32(l4)))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if aI != 72 {
		goto z
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aJ = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(cW))))
	y = 1
	ai = base.F64_convert_i32_u(aJ)
A:
	z = 5
	Fn9120(m, b+896, z)
	a = m.M
	cY = *(*float64)(unsafe.Add(a, uint32(b)+896))
	e = d + base.I32_trunc_sat_f64_u(cY)
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = cZ
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ce)
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = c0
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(cf)
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = c1
	cg = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(cb)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(cg)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = cV
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = ai
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	if A != 0 {
		goto B
	}
	aM = Fn10115(m, 456328)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(aM)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	ch = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cj
	Fn9394(m, b+816, b+224, 2270256, b+208)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
C:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cn
	Fn9900(m, b+880, b+192, b+176)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cp
	Fn10157(m, b+864, b+160, 289144, 4078824)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	B = 0
	c2 = *(*float64)(unsafe.Add(a, uint32(l3)))
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cq == 7 {
		goto D
	}
	k = B
E:
	if k == 0 {
		l = B
		goto F
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = aQ
F:
	if l == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[7])))
	if int32(uint32(p)>>16) != l {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	C = d + aR
	D = p & 65535
	E = D << 3
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cr
	c3 = *(*float64)(unsafe.Add(a, uint32(C+E+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = c3
G:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ab
	cu = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	Fn9870(m, b+928, b+128, b+112, b+96)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cz
	Fn10157(m, b+1056, b+80, 456384, 4078968)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	cA = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cD
	Fn9870(m, b+816, b+64, b+48, b+32)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cF
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aW == 0 {
		goto H
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cJ
	Fn10004(m, l0, b+16, b)
	a = m.M
I:
	m.G0 = b + 3136
	return
a:
	return
j:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a9
	Fn10157(m, b+816, b+752, 96720, 6231480)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+816))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cN
	J = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = J
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = be
	Fn9870(m, b+1024, b+736, b+720, b+704)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto m
c:
	H = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = H
	Fn10157(m, b+976, b+656, 96720, 4078464)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a7
	Fn9870(m, b+1008, b+640, b+624, b+608)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto l
k:
	if G == 0 {
		goto d
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a1
	ao = Fn10003(m, b+672)
	a = m.M
	if ao == 0 {
		goto d
	}
	goto c
n:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bA
	Fn10157(m, b+816, b+560, 96720, 6231552)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+816))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cP
	R = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = R
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = R
	bD = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bH
	Fn9876(m, b+816, b+544, b+528, b+512, b+496)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bJ
	goto q
e:
	N = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = N
	Fn10157(m, b+992, b+448, 96720, 4078536)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = P
	br = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bw
	Fn9876(m, b+816, b+432, b+416, b+400, b+384)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = by
	goto p
o:
	if L == 0 {
		goto f
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bq
	au = Fn10003(m, b+464)
	a = m.M
	if au == 0 {
		goto f
	}
	goto e
r:
	g = base.I32_trunc_sat_f64_u(cQ)
	goto s
g:
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bX
	Fn9162(m, b+816, b+320, 214592, 4078608)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto u
v:
	i = base.I32_trunc_sat_f64_u(cT)
	goto w
h:
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b8
	Fn9162(m, b+816, b+256, 214592, 4078752)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto y
z:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cd
	Fn9872(m, b+816, b+240)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+824)))
	cX = *(*float64)(unsafe.Add(a, uint32(b)+816))
	y = aL
	ai = cX
	goto A
B:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(A)
	goto C
D:
	k = base.I32_trunc_sat_f64_u(c2)
	goto E
i:
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ct
	Fn9162(m, b+816, b+144, 263232, 4078896)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto G
H:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cL
	goto I
}
func Fn2125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var al, b, am, an, ao, ap, aq, ar, as, at, d, f, k, au, w, av int32
	var aw, ax, ay, az, x, y, aA, z, g, aB, A, aC, aD, B, C, aE int32
	var D, h, aF, E, aG, aH, F, e, G, aI, aJ, aK, l, aL, H, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, n, o, I, aX, aY int32
	var c, J, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, bf, K, L, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, N int64
	var bq, br, bs, p, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, r, s int64
	var bD, bE, bF, bG, O, i, P, Q, bH, bI, bJ, bK, bL, R, bM, bN int64
	var bO, bP, bQ, S, j, T, U, bR, V, bS, bT, bU, bV, bW, bX, bY int64
	var W, bZ, b0, b1, X, Y, Z, aa, ab, q, b2, b3, b4, b5, b6, b7 int64
	var b8, b9, ca, ac, cb, cc, cd, ce, cf, cg, ch, ad, ae, af, ci, cj int64
	var ck, t, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, ag, cx int64
	var cy, cz, cA, cB, cC, cD, cE, cF int64
	var cG, cH, cI, cJ, u, cK, cL, cM, ah, cN, cO, ai, cP, cQ, cR, cS float64
	var cT, cU, cV, cW, cX, cY, aj, v, ak float64
	al = m.G0
	b = al - 3232
	m.G0 = b
	if 33030144 <= uint32(b+1168) {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(am-(b+1168)) < 131073 {
		goto b
	}
	Fn8678(m, b+1168)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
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
	J = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if J == c {
		goto c
	}
	if J != 7 {
		goto f
	}
	cG = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(cG) == 0 {
		goto c
	}
f:
	aZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a0
	Fn10157(m, b+1152, b+752, 221344, 3660432)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	cH = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	Fn10157(m, b+1136, b+736, 221368, 3660504)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	cI = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	Fn10157(m, b+1104, b+720, 211232, 3660576)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ba
	Fn10157(m, b+1088, b+704, 221392, 3660648)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	be = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bf
	Fn10157(m, b+3216, b+688, 221424, 3661296)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = L
	bg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = K
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bj
	Fn2126(m, b+1072, l1, b+672, b+656, b+640)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 37
	u = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = u
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	f = d + l1
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bk
	cK = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = cK
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bo
	Fn9120(m, b+1056, 2)
	a = m.M
	cL = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	k = d + base.I32_trunc_sat_f64_u(cL)
	cM = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = cM
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(bp)
	au = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(au)
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	if w != 0 {
		goto g
	}
	av = Fn10115(m, 316688)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(av)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = N
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bs
	Fn9394(m, b+3216, b+624, 2227344, b+608)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = p
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = p
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = by
	Fn9876(m, b+3216, b+592, b+576, b+560, b+544)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bC
	Fn10157(m, b+3216, b+528, 129600, 3661368)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = r
	bD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bG
	Fn9870(m, b+3216, b+512, b+496, b+480)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	x = 0
	y = Fn10106(m, x, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+y))) = x
	O = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = O
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 72
	ah = base.F64_convert_i32_u(y)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = ah
	P = 6
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = P
	Q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	Fn8869(m, b+3216, b+464, b+448, b+432)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bI
	z = 2
	Fn9120(m, b+3216, z)
	a = m.M
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bK
	cN = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	g = d + base.I32_trunc_sat_f64_u(cN)
	aB = 72
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = ah
	cO = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = cO
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bL)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	if A != 0 {
		goto i
	}
	aC = Fn10115(m, 316736)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(aC)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = R
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bO
	Fn9394(m, b+3216, b+416, 2227416, b+400)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
j:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bQ
	B = 0
	C = Fn10106(m, B, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+C))) = B
	S = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = S
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 72
	ai = base.F64_convert_i32_u(C)
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = ai
	T = 6
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = T
	U = 7
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	Fn8869(m, b+3216, b+384, b+368, b+352)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	bR = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	D = 2
	Fn9120(m, b+1024, D)
	a = m.M
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	h = d + base.I32_trunc_sat_f64_u(cQ)
	aF = 72
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(bR)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = cP
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = ai
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(D)
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	if E != 0 {
		goto k
	}
	aG = Fn10115(m, 316768)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(aG)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bU
	Fn9394(m, b+3216, b+336, 2227488, b+320)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
l:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bW
	F = 5
	Fn9120(m, b+992, F)
	a = m.M
	cR = *(*float64)(unsafe.Add(a, uint32(b)+992))
	e = d + base.I32_trunc_sat_f64_u(cR)
	cS = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = cS
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bX)
	cT = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = cT
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(bY)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(bd)
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = cH
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = cI
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = cJ
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	if G != 0 {
		goto m
	}
	aI = Fn10115(m, 316832)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(aI)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b1
	Fn9394(m, b+3216, b+304, 2227560, b+288)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
n:
	X = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = u
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = X
	cU = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = cU
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = u
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aa
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	cV = *(*float64)(unsafe.Add(a, uint32(f)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ab
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = q
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	Fn9933(m, b+3216, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = b7
	Fn9120(m, b+3216, 2)
	a = m.M
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = b9
	cW = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	l = d + base.I32_trunc_sat_f64_u(cW)
	cX = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = cX
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(ca)
	aL = 1
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aL)
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	if H != 0 {
		goto o
	}
	aM = Fn10115(m, 317160)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(aM)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cd
	Fn9394(m, b+3216, b+192, 2227848, b+176)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
p:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ch
	Fn10157(m, b+3216, b+160, 316800, 2227920)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	Fn10157(m, b+3216, b+144, 310128, 3663240)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = af
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ci
	if base.I32_wrap_i64(af) != 72 {
		goto q
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	aQ = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(cY))))
	v = base.F64_convert_i32_u(aQ)
r:
	ak = float64(0)
	if base.F64_gt(v, ak)|base.F64_lt(v, ak) == 1 {
		goto d
	}
e:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cs
	Fn10157(m, b+3216, b+80, 316816, 2228064)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cu
s:
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	n = Fn10049(m, aW, 72)
	a = m.M
	o = d + n
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n + 16
	I = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = I
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	Fn10109(m, n, I, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(n)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cz
	Fn9309(m, b+1008, b+48, b+32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aY == 0 {
		goto t
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cD
	Fn10004(m, l0, b+16, b)
	a = m.M
u:
	m.G0 = b + 3232
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(w)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(A)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(E)
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(G)
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(H)
	goto p
d:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = co
	Fn10157(m, b+3216, b+96, 316800, 2227992)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cq
	goto s
v:
	if t == 0 {
		goto e
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cm
	aS = Fn10003(m, b+112)
	a = m.M
	if aS == 0 {
		goto e
	}
	goto d
q:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ck
	Fn9872(m, b+3216, b+128)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	t = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = aj
	if 1 < uint64(t+-1) {
		goto v
	}
	v = aj
	goto r
t:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cF
	goto u
}
func Fn3196(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aL, b, aM, aN, R, e, f, A, q, S, v, aO, aP, aQ, aR, aS int32
	var aT, w, aU, T, aV, aW, aX, aY, aZ, a0, U, B, V, x, C, a1 int32
	var D, W, n, g, E, a2, a3, a4, X, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, y, bg, bh, o, bi, d, Y, Z, bj, F, bk, aa int32
	var ab, ac, h, ad, G, bl, bm, bn, ae, bo, bp, bq, br, bs, bt, af int32
	var ag, i, ah, H, bu, bv, bw, ai, bx, by, bz, bA, bB, bC, bD, aj int32
	var bE, ak, bF int32
	var c, bG, bH, bI, bJ, bK, j, al, am, bL, bM, bN, bO, bP, bQ, an int64
	var bR, bS, ao, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, ap int64
	var aq, ar, as, p, at, au, b5, b6, b7, b8, I, b9, ca, r, av, cb int64
	var cc, cd, ce, k, cf, J, aw, cg, ch, K, ci, cj, ck, cl, cm, cn int64
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, ax, cB, cC int64
	var ay, cD, cE, cF, cG, l, cH, L, az, cI, cJ, N, cK, cL, cM, cN int64
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int64
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, aA, z, aB, aC, df int64
	var dg, dh, di, dj int64
	var dk, aD, dl, O, aE, aF, dm, dn, s, do, aG, dp, t, dq, aH, dr float64
	var P, aI, aJ, ds, u, dt, du, aK, dv, Q, dw float64
	_, _ = aQ, aX
	aL = m.G0
	b = aL - 3072
	m.G0 = b
	if 33030144 <= uint32(b+1024) {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aM-(b+1024)) < 131073 {
		goto n
	}
	Fn8678(m, b+1024)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
n:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	Fn9120(m, b+1008, 2)
	a = m.M
	dk = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bG
	*(*float64)(unsafe.Add(a, uint32(l0))) = dk
	R = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	aD = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = aD
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = base.I64_extend_i32_u(A)
	if A != 7 {
		w = R
		goto h
	}
	q = base.I32_trunc_sat_f64_u(aD)
	S = e + q
	v = int32(*(*uint16)(unsafe.Add(a, uint32(S)+6)))
	if v == 0 {
		w = q
		goto h
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bI
	aO = Fn9094(m, b+656)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		w = q
		goto h
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = *(*int32)(unsafe.Add(a, _consts[14]))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aR+aS+v*24)+22)))
	if aT == 0 {
		goto w
	}
	w = q
h:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bK
	Fn8826(m, b+992, b+640)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+992))
	T = base.I32_trunc_sat_f64_u(dl)
	aV = *(*int32)(unsafe.Add(a, uint32(e+T)))
	U = R
	B = w
	V = T
	x = 65536
	C = aV
x:
	a1 = *(*int32)(unsafe.Add(a, _consts[15]))
	if C == 0 {
		goto y
	}
	O = base.F64_convert_i32_u(l1)
	D = e + V
	W = e + B
	n = U + e + 9
	g = 0
	E = e
z:
	if x != 65536 {
		goto A
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(a2) <= uint32(g) {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(a3) <= uint32(g) {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	j = *(*int64)(unsafe.Add(a, uint32(E+a4)))
	if j == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(j) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = j
j:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bM
C:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(W)+6)))
	if x == a7 {
		goto c
	}
	if A != 7 {
		goto D
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[15]))
	if a8 == a1 {
		goto c
	}
D:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bQ
	Fn9434(m, b+848, b+624, b+608)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(an+-1) {
		goto E
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+848))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) == 1 {
		goto c
	}
b:
	aj = g + 1
	if C != aj {
		n = n + 12
		g = aj
		E = E + 8
		goto z
	}
y:
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = e + bE
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[16]))))
	dw = *(*float64)(unsafe.Add(a, uint32(ak)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = dw
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = z
	aB = 4694346684128296960
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aB
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	df = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dg
	di = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dj
	Fn9933(m, b+864, b+64, b+48, b+32, b+16, b)
	a = m.M
	bF = m.ExcPending
	if bF == 0 {
		m.G0 = b + 3072
		return
	}
a:
	return
w:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = *(*int32)(unsafe.Add(a, _consts[14]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aY+aZ+v*24)+8))
	U = a0 + 8
	B = q
	V = 0
	x = v
	C = aW
	goto x
i:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = am
	goto j
A:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(n+-1))))
	if a5&4 == 0 {
		goto b
	}
	al = int64(*(*uint8)(unsafe.Add(a, uint32(n))))
	if al == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = al
	a6 = *(*int32)(unsafe.Add(a, uint32(n+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(a6)
	goto C
B:
	if j&4398046511104 != 0 {
		X = b + 864
		*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto j
c:
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	dm = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dm
	bT = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ao
	bV = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bV
	Fn10157(m, b+912, b+576, 710072, 5515512)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bZ
	Fn8774(m, b+864, b+560, b+544)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	dn = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.F64_ne(dn, float64(0)) != 0 {
		goto F
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if b0&4294967167 != 67 {
		goto G
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b2
H:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aq
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = 4694607337103556608
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = 4683926956029247488
	Fn10143(m, b+880, 3, b+800)
	a = m.M
	as = 6
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = as
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = p
	at = 7
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = p
	au = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b6
	Fn9118(m, b+784, b+144, b+128, b+112, b+96)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b8
	Fn10015(m, b+80)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if an == 0 {
		goto b
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bS
	ba = Fn10003(m, b+592)
	a = m.M
	if ba == 0 {
		goto b
	}
	goto c
F:
	s = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = s
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	I = base.I64_extend_i32_u(y)
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = I
	if y != 7 {
		goto I
	}
	if B != base.I32_trunc_sat_f64_u(s) {
		goto k
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(W)+6)))
	if x != bg {
		goto k
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(n+-1))))
	if bh&1 != 0 {
		goto k
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ca
	o = b + 928
	bi = m.G0
	d = bi - 48
	m.G0 = d
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	do = *(*float64)(unsafe.Add(a, uint32(b+416)))
	Z = Y + base.I32_trunc_sat_f64_u(do)
	bj = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	F = Y + bj
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+6)))
	if bk != 0 {
		goto J
	}
	aa = F + g*20
	aG = *(*float64)(unsafe.Add(a, uint32(aa)+8))
	r = int64(*(*uint8)(unsafe.Add(a, uint32(aa)+17)))
	if r != 58 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = r
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = aG
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = r
	av = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = av
	*(*int64)(unsafe.Add(a, uint32(d))) = av
	Fn10127(m, d+32, d)
	a = m.M
	cb = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(o))) = cc
o:
	m.G0 = d + 48
L:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if 1 < uint64(ax+-1) {
		goto M
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+928))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) == 1 {
		goto p
	}
	goto b
G:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b4
	Fn9072(m, b+864, b+160)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto H
d:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cA
	goto L
e:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cw
	Fn9878(m, b+864, b+448, b+432)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cy
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = s
	goto e
I:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = s
	if y != 72 {
		goto N
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if ce != 1 {
		goto e
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+960))
	if base.F64_gt(t, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto q
	}
	h = base.I32_trunc_sat_f64_u(t)
O:
	if 2147483646 < uint32(h) {
		goto r
	}
	if base.F64_ne(t, base.F64_convert_i32_u(h)) != 0 {
		goto r
	}
	ad = base.I32_trunc_sat_f64_u(s)
	G = e + ad
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(bl) <= uint32(h) {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(bm) <= uint32(h) {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(G)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+bn+h<<3)))
	if k == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(k) {
		goto P
	}
	P = base.F64_reinterpret_i64(k)
	K = 1
s:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = P
	goto d
J:
	ab = g << 3
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(F+g+ab&-64))))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = cd
	dp = *(*float64)(unsafe.Add(a, uint32(F+ab+g&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(o))) = dp
	goto o
K:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(o))) = aG
	goto o
N:
	if y&127 != 67 {
		goto e
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if cm != 1 {
		goto e
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cq
	Fn9060(m, b+864, b+528, b+512)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cs
	goto d
q:
	if base.F64_gt(t, float64(0)) != 0 {
		goto Q
	}
	ac = 0
R:
	h = ac
	goto O
Q:
	ac = -1
	goto R
r:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cl
	Fn9878(m, b+880, b+496, b+480)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto d
f:
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(ad)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aw
	cg = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cg
	Fn9424(m, b+864, b+464, h)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+872))
	dr = *(*float64)(unsafe.Add(a, uint32(b)+864))
	P = dr
	K = ch
	goto s
P:
	if k&4398046511104 == 0 {
		goto S
	}
	ae = b + 864
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	cf = *(*int64)(unsafe.Add(a, uint32(b)+872))
	dq = *(*float64)(unsafe.Add(a, uint32(b)+864))
	aH = dq
	J = cf
T:
	if base.I32_wrap_i64(J) != 0 {
		P = aH
		K = J
		goto s
	}
	goto f
S:
	aH = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	J = int64(uint64(k)>>43) & 255
	goto T
p:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = O
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	ds = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ds
	cD = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ay
	cF = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cF
	Fn10157(m, b+896, b+384, 710072, 5515584)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if af != 72 {
		goto U
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if cG != 1 {
		goto l
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+960))
	if base.F64_gt(u, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(u, float64(4.294967296e+09)) == 0 {
		goto t
	}
	i = base.I32_trunc_sat_f64_u(u)
V:
	if 2147483646 < uint32(i) {
		goto u
	}
	if base.F64_ne(u, base.F64_convert_i32_u(i)) != 0 {
		goto u
	}
	dt = *(*float64)(unsafe.Add(a, uint32(b)+896))
	ah = base.I32_trunc_sat_f64_u(dt)
	H = e + ah
	bu = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(bu) <= uint32(i) {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(bv) <= uint32(i) {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(H)+4))
	l = *(*int64)(unsafe.Add(a, uint32(e+bw+i<<3)))
	if l == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(l) {
		goto W
	}
	Q = base.F64_reinterpret_i64(l)
	N = 1
v:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = Q
m:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if bB != 1 {
		goto X
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c8
	Fn9292(m, b+864, b+208, b+192, b+176)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
M:
	if ax == 0 {
		goto b
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cC
	bs = Fn10003(m, b+400)
	a = m.M
	if bs == 0 {
		goto b
	}
	goto p
l:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c0
	Fn9878(m, b+864, b+336, b+320)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c2
	goto m
U:
	if af&-129 != 67 {
		goto l
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if cQ != 1 {
		goto l
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cU
	Fn9060(m, b+864, b+368, b+352)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cW
	goto m
t:
	if base.F64_gt(u, float64(0)) != 0 {
		goto Y
	}
	ag = 0
Z:
	i = ag
	goto V
Y:
	ag = -1
	goto Z
u:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cN
	Fn9878(m, b+864, b+304, b+288)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cP
	goto m
g:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(ah)
	az = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = az
	cI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cI
	Fn9424(m, b+864, b+272, i)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	dv = *(*float64)(unsafe.Add(a, uint32(b)+864))
	Q = dv
	N = cJ
	goto v
W:
	if l&4398046511104 == 0 {
		goto aa
	}
	ai = b + 864
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	cH = *(*int64)(unsafe.Add(a, uint32(b)+872))
	du = *(*float64)(unsafe.Add(a, uint32(b)+864))
	aK = du
	L = cH
ab:
	if base.I32_wrap_i64(L) != 0 {
		Q = aK
		N = L
		goto v
	}
	goto g
aa:
	aK = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	L = int64(uint64(l)>>43) & 255
	goto ab
X:
	c9 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = de
	Fn9292(m, b+864, b+256, b+240, b+224)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3514(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var az, b, aA, aB, aC, d, c, aD, aE, w, x, D, y, h, E, aF int32
	var aG, F, aH, aI, aJ, aK, G, aL, aM, aN, H, aO, aP, aQ, I, i int32
	var aR, aS, J, aT, aU, aV, aW, aX, aY, p, q, K, aZ, a0, a1, a2 int32
	var L, N, a3, O, l, a4, P, a5, a6, a7, Q, f, a8, a9, R, ba int32
	var bb, bc, bd, be, bf, bg, bh, S, g, T, U, bi, bj, bk, r, bl int32
	var bm int32
	var e, V, W, X, bn, Y, Z, bo, bp, bq, br, z, j, bs, bt, bu int64
	var bv, k, aa, ab, bw, bx, by, bz, bA, ac, bB, n, ad, ae, bC, af int64
	var ag, s, t, ah, bD, bE, bF, bG, bH, ai, bI, bJ, bK, bL, bM, bN int64
	var bO, aj, bP, bQ, bR, ak, al, bS, bT, bU, bV, bW, bX, bY, am, bZ int64
	var b0, b1, b2, u, b3, b4, b5, b6, b7, b8, b9, an, ca, cb, cc, cd int64
	var ao, ce, cf, cg, ch, ci, cj, ck, ap, aq, ar, cl, cm, cn, as, co int64
	var cp, cq, at, au, cr, av, cs, A, ct, cu, cv, cw, cx, cy int64
	var cz, cA, o, cB, B, aw, ax, cC, cD, cE, C, v, cF, cG, cH, cI float64
	var cJ, cK, ay, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU float64
	az = m.G0
	b = az - 3008
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aA-(b+960)) < 131073 {
		goto i
	}
	Fn8678(m, b+960)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
i:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e
	aC = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + l1
	V = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	cz = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = V
	W = 4683471483337441280
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = W
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = W
	bn = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bn
	Fn9900(m, b+928, b+624, b+608)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = Y
	Z = int64(*(*uint32)(unsafe.Add(a, uint32(b)+936)))
	if Z == 72 {
		w = 0
		goto m
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bp
	Fn9115(m, b+912, b+592)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = br
	Fn10116(m, b+576)
	a = m.M
	cA = *(*float64)(unsafe.Add(a, uint32(b)+912))
	w = base.I32_trunc_sat_f64_u(cA)
m:
	o = base.F64_convert_i32_u(l1)
	x = d + w
	cB = *(*float64)(unsafe.Add(a, uint32(b)+928))
	D = base.I32_trunc_sat_f64_u(cB)
	y = d + D
	h = aC
	z = 7
	B = float64(0)
n:
	if Z != 72 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	if E <= h {
		goto c
	}
	if uint32(E) <= uint32(h) {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(aF) <= uint32(h) {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+aG+h<<3)))
	if j == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(j) {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = j
e:
	au = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = au
	cr = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cr
	if base.I32_wrap_i64(au) != 0 {
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(D)
	av = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	cs = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cs
	Fn9424(m, b+880, b+32, h)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
q:
	r = h + 1
f:
	A = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 37
	ct = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = o
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	cS = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(l0))) = cS
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = A
	cT = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cT
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	cv = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b))) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn3501(m, b+784, bl, b+16, b)
	a = m.M
	bm = m.ExcPending
	if bm == 0 {
		cy = int64(*(*uint32)(unsafe.Add(a, uint32(b)+792)))
		cU = *(*float64)(unsafe.Add(a, uint32(b)+784))
		h = r
		z = cy
		B = cU
		goto n
	}
a:
	return
d:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = at
	goto e
c:
	by = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if by != 0 {
		goto r
	}
	if w == 0 {
		goto s
	}
r:
	Fn10117(m)
	a = m.M
	bz = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bA
	Fn9116(m, b+784, b+528)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
s:
	if base.I32_wrap_i64(z) != 7 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(B) != 0 {
		goto j
	}
	cC = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = cC
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ac
	bB = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bB
	Fn10157(m, b+784, b+352, 262976, 4567848)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = n
	ad = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ad
	if n == 0 {
		goto t
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+912))
	H = base.I32_trunc_sat_f64_u(cD)
	if n != 7 {
		goto k
	}
	if H != 0 {
		goto k
	}
t:
	Fn10017(m, 42, 97192)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bt
	Fn9207(m, b+784, b+560)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bv
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(aI) < 3 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(aJ) <= 2 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+aK)+16))
	if k == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(k) {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = k
h:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(ab+-1) {
		goto v
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+752))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) != 1 {
		r = h
		goto f
	}
	goto c
p:
	if j&4398046511104 != 0 {
		F = b + 784
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto e
g:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aa
	goto h
u:
	if k&4398046511104 != 0 {
		G = b + 752
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto h
v:
	if ab == 0 {
		r = h
		goto f
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bx
	aL = Fn10003(m, b+544)
	a = m.M
	if aL == 0 {
		r = h
		goto f
	}
	goto c
b:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ap
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aq
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	Fn3499(m, b+944, be, b+96)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = o
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	cN = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	cl = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cl
	Fn10157(m, b+784, b+80, 111736, 4568136)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 37
	cO = *(*float64)(unsafe.Add(a, uint32(b)+784))
	cm = *(*int64)(unsafe.Add(a, uint32(b)+792))
	cP = *(*float64)(unsafe.Add(a, uint32(c)+56))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	S = 5
	Fn9120(m, l0, S)
	a = m.M
	cQ = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = d + base.I32_trunc_sat_f64_u(cQ)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(bh)
	T = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(T)
	cn = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(cn)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(cm)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4686656218767294464
	cR = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = cR
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = cO
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = cP
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = 4693384474015039488
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(S)
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	if U != 0 {
		goto w
	}
	bi = Fn10115(m, 601112)
	a = m.M
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(bi)
	co = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	Fn9394(m, b+784, b+64, 2355720, b+48)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
x:
	m.G0 = b + 3008
	return
j:
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	cH = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = cH
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bY
	am = 37
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = o
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	L = d + a2
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(L)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bZ
	cI = *(*float64)(unsafe.Add(a, uint32(L)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = cI
	N = b + 784
	Fn9120(m, N, 2)
	a = m.M
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b1
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b2
	cJ = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(l0))) = cJ
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = u
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b8
	Fn9876(m, N, b+512, b+496, b+480, b+464)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+784))
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	O = 2
	Fn9120(m, b+848, O)
	a = m.M
	ay = *(*float64)(unsafe.Add(a, uint32(b)+848))
	l = d + base.I32_trunc_sat_f64_u(ay)
	a4 = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(b9)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = cK
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4693357261102252032
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(O)
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	if P != 0 {
		goto y
	}
	a5 = Fn10115(m, 601024)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(a5)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = an
	ca = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cc
	Fn9394(m, b+784, b+448, 2355576, b+432)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
z:
	cL = *(*float64)(unsafe.Add(a, uint32(c)+56))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	cd = *(*int64)(unsafe.Add(a, uint32(b)+856))
	Q = 5
	Fn9120(m, b+832, Q)
	a = m.M
	cM = *(*float64)(unsafe.Add(a, uint32(b)+832))
	f = d + base.I32_trunc_sat_f64_u(cM)
	a8 = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(a8)
	a9 = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(cd)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(a7)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = ay
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4693360284759228416
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = cL
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	if R != 0 {
		goto A
	}
	ba = Fn10115(m, 601056)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(ba)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ao
	ce = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cg
	Fn9394(m, b+784, b+416, 2355648, b+400)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
B:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	ch = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ck
	Fn6915(m, b+784, bc, b+384, b+368)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
k:
	cE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = cE
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ae
	bC = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bC
	Fn10157(m, b+784, b+336, 214592, 4567920)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = af
	Fn10157(m, b+784, b+320, 128032, 4567992)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if s == 0 {
		goto C
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if s != 7 {
		v = C
		t = s
		goto l
	}
	if base.I32_trunc_sat_f64_u(C) != 0 {
		v = C
		t = s
		goto l
	}
C:
	v = float64(0)
	t = 7
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(l0))) = v
	I = 4
	Fn9120(m, b+848, I)
	a = m.M
	cF = *(*float64)(unsafe.Add(a, uint32(b)+848))
	i = d + base.I32_trunc_sat_f64_u(cF)
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(t)
	aR = 50115
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(aR)
	aS = 7
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(aS)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4693351213788299264
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4693409006868234240
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	if J != 0 {
		goto D
	}
	aT = Fn10115(m, 600976)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(aT)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ah
	bD = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bF
	Fn9394(m, b+784, b+304, 2355504, b+288)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
E:
	if base.I32_wrap_i64(n) != 72 {
		goto F
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d+H)+12))
	if aV == 0 {
		goto G
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bH
	Fn10157(m, b+784, b+208, 111680, 4568064)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+784))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cG
	ai = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ai
	bI = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bM
	Fn9870(m, b+784, b+192, b+176, b+160)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
D:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(J)
	goto E
F:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ak
	Fn10157(m, b+816, b+272, 111680, 6261432)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bX
	Fn9870(m, b+784, b+256, b+240, b+224)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
G:
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	p = Fn10049(m, aY, 72)
	a = m.M
	q = d + p
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = p + 16
	K = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	bN = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bO
	Fn10109(m, p, K, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(p)
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	bP = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bR
	Fn9301(m, b+784, b+128, b+112)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
y:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(P)
	goto z
A:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(R)
	goto B
w:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(U)
	goto x
}
func Fn4801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ah, b, ai, aj, f, c, ak, al, am, an, ao, ap, aq, ar, as, r int32
	var at, s, n, au, av, i, o, t, g, aw, ax, u, ay, az, v, h int32
	var w, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU int32
	var d, x, y, z, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, A, bh, bi, bj, bk, bl int64
	var B, bm, bn, bo, p, bp, C, bq, br, bs, bt, bu, bv, bw, bx, by int64
	var bz, bA, bB, D, E, bC, bD, bE, bF, bG, F, G, bH, bI, bJ, bK int64
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, H, I, J int64
	var j, bY, bZ, b0, b1, b2, b3, b4, b5, K, L, b6, b7, b8, b9, N int64
	var O, P, Q, R, k, ca, cb, cc, cd, ce, cf, cg, ch, S, T, ci int64
	var cj, ck, cl, q, cm, cn, co, cp, cq, U, cr, V, W, X, l, cs int64
	var ct, cu, cv, cw, cx, cy, cz, Y, Z, cA, cB, aa int64
	var e, cC, cD, cE, cF, cG, ab, ac, ad, cH, ae, cI, cJ, cK, cL, cM float64
	var cN, af, ag, cO, cP, cQ float64
	ah = m.G0
	b = ah - 3216
	m.G0 = b
	if 33030144 <= uint32(b+1168) {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ai-(b+1168)) < 131073 {
		goto e
	}
	Fn8678(m, b+1168)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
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
	e = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = e
	x = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = x
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	c = f + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	cC = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cC
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = x
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))))
	cD = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = y
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aW
	Fn9876(m, b+1072, b+864, b+848, b+832, b+816)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if al != 72 {
		goto g
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	am = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(cE))+12))
	if am == 0 {
		goto h
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a0
	Fn10157(m, b+1024, b+752, 212544, 5998848)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a4
	Fn9881(m, b+1040, b+736, b+720)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
i:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ba
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = e
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1120)))
	cF = *(*float64)(unsafe.Add(a, uint32(c)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cF
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = A
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bj
	Fn10157(m, b+1104, b+688, 487464, 5998920)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bl
	B = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = B
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bm
	if base.I32_wrap_i64(B) == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = 4607182418800017408
l:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bo
	Fn10157(m, b+960, b+672, 111736, 5998992)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = p
	bp = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bp
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ac = *(*float64)(unsafe.Add(a, uint32(l3)))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if p != 1 {
		goto m
	}
	i = base.B2i32(C == 1) & base.F64_eq(ad, ac)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_s(i)
n:
	by = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bz
	o = Fn10106(m, 0, 2)
	a = m.M
	t = 3
	Fn9120(m, b+960, t)
	a = m.M
	bA = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bB
	cH = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	g = f + base.I32_trunc_sat_f64_u(cH)
	aw = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aw)
	ax = 1799
	*(*uint16)(unsafe.Add(a, uint32(g)+17)) = uint16(ax)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4688354277037441024
	D = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = D
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[24])))
	if u != 0 {
		goto o
	}
	ay = Fn10115(m, 882616)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(ay)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = E
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bE
	Fn9394(m, b+960, b+592, 2596848, b+576)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
p:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bG
	Fn10112(m, o, 0, b+560)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+o))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 72
	ae = base.F64_convert_i32_u(o)
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = ae
	v = 4
	Fn9120(m, b+992, v)
	a = m.M
	cI = *(*float64)(unsafe.Add(a, uint32(b)+992))
	h = f + base.I32_trunc_sat_f64_u(cI)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 122161091
	F = 0
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4695828482205155328
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = ae
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = F
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	if w != 0 {
		goto q
	}
	aA = Fn10115(m, 882656)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(aA)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = G
	bH = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bJ
	Fn9394(m, b+960, b+544, 2596920, b+528)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
r:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bR
	Fn9876(m, b+960, b+512, b+496, b+480, b+464)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bT
	Fn10157(m, b+1136, b+448, 97528, 5999064)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bV
	aE = Fn10129(m, b+432, 615224, 4)
	a = m.M
	if aE == 0 {
		goto f
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bX
	Fn10157(m, b+1120, b+416, 882368, 5999136)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	if aG != 7 {
		goto f
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.I32_trunc_sat_f64_u(cJ) == 0 {
		goto s
	}
f:
	H = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = e
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = I
	cK = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = e
	J = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))))
	cL = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = I
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = j
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b1
	Fn9876(m, b+960, b+400, b+384, b+368, b+352)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b5
	Fn10157(m, b+960, b+336, 142488, 5999208)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = L
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = K
	Fn9905(m, b+960, b+320, b+304)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
s:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b9
	Fn10157(m, b+960, b+288, 97528, 5999280)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	aL = Fn10129(m, b+272, 615224, 4)
	a = m.M
	if aL == 0 {
		goto b
	}
	P = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = e
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Q
	cM = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = e
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))))
	cN = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Q
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cd
	Fn9876(m, b+960, b+256, b+240, b+224, b+208)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ch
	Fn10157(m, b+960, b+192, 842824, 5999352)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = T
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	Fn9905(m, b+960, b+176, b+160)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cl
	Fn10157(m, b+960, b+144, 882400, 5999424)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = q
	cm = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cm
	if 1 < uint64(q+-1) {
		goto t
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) == 1 {
		goto d
	}
b:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	m.G0 = b + 3216
	return
a:
	return
g:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bc
	Fn10157(m, b+1008, b+800, 212544, 6320760)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bg
	Fn9881(m, b+1056, b+784, b+768)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto j
h:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a6
	Fn8734(m, b+960, b+704)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a8
	goto i
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 2
	cG = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	r = base.I32_trunc_sat_f64_u(cG)
	if r != 0 {
		goto u
	}
	ab = float64(0)
v:
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = ab
	if r == 0 {
		goto n
	}
	goto l
u:
	ab = float64(1)
	goto v
m:
	s = base.I32_wrap_i64(C)
	n = base.I32_wrap_i64(p)
	if n&-129 != 67 {
		goto w
	}
	if s&-129 == 67 {
		bq = *(*int64)(unsafe.Add(a, uint32(b)+1048))
		*(*int64)(unsafe.Add(a, uint32(b)+632)) = bq
		br = *(*int64)(unsafe.Add(a, uint32(b)+1040))
		*(*int64)(unsafe.Add(a, uint32(b)+624)) = br
		bs = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+608)) = bs
		bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+616)) = bt
		au = Fn10130(m, b+624, b+608)
		a = m.M
		i = au
		goto c
	}
w:
	if n != s {
		i = 0
		goto c
	}
	if n == 4 {
		bu = *(*int64)(unsafe.Add(a, uint32(b)+1048))
		*(*int64)(unsafe.Add(a, uint32(b)+664)) = bu
		bv = *(*int64)(unsafe.Add(a, uint32(b)+1040))
		*(*int64)(unsafe.Add(a, uint32(b)+656)) = bv
		bw = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+640)) = bw
		bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+648)) = bx
		av = Fn10146(m, b+656, b+640)
		a = m.M
		i = base.B2i32(av == 0)
		goto c
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(ad) == base.I32_trunc_sat_f64_u(ac))
	goto c
o:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(u)
	goto p
q:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(w)
	goto r
d:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cq
	Fn10157(m, b+960, b+112, 882384, 5999496)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = U
	cr = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cr
	if base.I32_wrap_i64(U) != 7 {
		goto x
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.I32_trunc_sat_f64_u(cO) == 0 {
		goto b
	}
x:
	V = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = e
	W = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = V
	cP = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = W
	X = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))))
	cQ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = l
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cv
	Fn9876(m, b+960, b+96, b+80, b+64, b+48)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cz
	Fn10157(m, b+960, b+32, 882384, 5999568)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = Z
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cB
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn9905(m, b+960, b+16, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
t:
	if q == 0 {
		goto b
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = co
	aQ = Fn10003(m, b+128)
	a = m.M
	if aQ == 0 {
		goto b
	}
	goto d
	goto d
}
func Fn5561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ad, b, ae, af, ag, ah, ai, aj, o, p, ak, al, am, an, ao, ap int32
	var i, q, aq, ar, as, at, au, k, r, d, av, aw, s, ax, ay, az int32
	var g, t, aA, aB, aC, aD, aE, aF, u, l, aG, aH, aI, n, f, aJ int32
	var v, aK, aL, w, e, aM, aN, x, aO, aP, aQ, aR, aS, y, z, h int32
	var A, aT, aU, aV int32
	var c, aW, aX, aY, aZ, a0, a1, a2, a3, B, a4, a5, a6, C, D, a7 int64
	var a8, a9, ba, E, F, bb, bc, G, bd, be, bf, bg, bh, bi, bj, bk int64
	var bl, bm, bn, H, I, bo, bp, bq, J, K, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, L, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int64
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, N, bV, bW, bX, bY, bZ, O int64
	var P, j, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int64
	var ce, Q, R, S, cf, T, cg, ch, ci, cj, ck, U, cl, cm, cn, V int64
	var W, co, cp, cq, cr, cs, ct, cu, cv, X, Y, cw, cx, cy, cz, cA int64
	var cB, cC, cD, cE, cF, Z, cG, cH, cI, cJ, cK, cL, cM, cN, cO, aa int64
	var cP, cQ, ab, cR, cS, ac, cT, cU, cV, cW, cX, cY, cZ, c0, c1 float64
	ad = m.G0
	b = ad - 3264
	m.G0 = b
	if 33030144 <= uint32(b+1216) {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+1216)) < 131073 {
		goto b
	}
	Fn8678(m, b+1216)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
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
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aX
	Fn10157(m, b+1184, b+704, 183536, 4721856)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aZ
	Fn10157(m, b+1168, b+688, 111736, 4721928)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a3
	Fn9900(m, b+1200, b+672, b+656)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = B
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = a4
	if base.I32_wrap_i64(B) != 0 {
		goto e
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	if base.I32_trunc_sat_f64_u(cP) == 0 {
		goto c
	}
e:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a6
	Fn10157(m, b+960, b+640, 139696, 4722000)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = C
	o = 263232
	p = 7
	ak = Fn10129(m, b+624, o, p)
	a = m.M
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a8
	al = Fn10129(m, b+608, o, p)
	a = m.M
	if ak == al {
		goto c
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ba
	Fn10157(m, b+960, b+592, 139696, 4722072)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = E
	an = Fn10129(m, b+576, 629824, 11)
	a = m.M
	if an != 0 {
		goto d
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bc
	ao = Fn10129(m, b+560, 629824, 11)
	a = m.M
	if ao != 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	g = ap
	ac = base.F64_convert_i32_u(l1)
f:
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 37
	t = g + l1
	cT = *(*float64)(unsafe.Add(a, uint32(t)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = cT
	L = int64(*(*uint8)(unsafe.Add(a, uint32(t)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = L
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bA
	Fn10157(m, b+1136, b+384, 487464, 4722432)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bE
	Fn1984(m, b+1104, l1, b+368)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if bF&4294967167 != 67 {
		goto g
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bH
h:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bM&4294967167 != 67 {
		goto i
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bO
j:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bU
	Fn10157(m, b+960, b+320, 139696, 4722504)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = N
	bV = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bV
	if N&4294967167 != 67 {
		goto k
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bX
l:
	O = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = P
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = 4693659077044076544
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = 4693659214483030016
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = 4693659420641460224
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = 4693659901677797376
	u = b + 960
	Fn10143(m, u, 7, b+832)
	a = m.M
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	cU = *(*float64)(unsafe.Add(a, uint32(b)+960))
	l = Fn10106(m, 0, 2)
	a = m.M
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b6
	Fn10157(m, u, b+288, 128032, 4722576)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	cV = *(*float64)(unsafe.Add(a, uint32(b)+960))
	Fn10157(m, b+1024, b+272, 139696, 4722648)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if ca&4294967167 != 67 {
		goto m
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cc
n:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = 4693660039116750848
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = 0
	n = 3
	Fn10143(m, b+960, n, b+784)
	a = m.M
	cW = *(*float64)(unsafe.Add(a, uint32(b)+960))
	cf = *(*int64)(unsafe.Add(a, uint32(b)+968))
	Fn9120(m, b+992, n)
	a = m.M
	cX = *(*float64)(unsafe.Add(a, uint32(b)+992))
	f = g + base.I32_trunc_sat_f64_u(cX)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(b9)
	aJ = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(cf)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = cV
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = cW
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(n)
	v = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	if v != 0 {
		goto o
	}
	aK = Fn10115(m, 630152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(aK)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	cg = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ci
	Fn9394(m, b+960, b+240, 2382504, b+224)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
p:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ck
	Fn10112(m, l, 0, b+208)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+l))) = 1
	w = 4
	Fn9120(m, b+976, w)
	a = m.M
	cY = *(*float64)(unsafe.Add(a, uint32(b)+976))
	e = g + base.I32_trunc_sat_f64_u(cY)
	aM = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(b4)
	aN = 18439
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(aN)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = cU
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4693658321129832448
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = base.F64_convert_i32_u(l)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	if x != 0 {
		goto q
	}
	aO = Fn10115(m, 630192)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(aO)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	cl = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cn
	Fn9394(m, b+960, b+192, 2382576, b+176)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
r:
	V = 2
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = V
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = W
	co = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	cs = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ct
	Fn9876(m, b+960, b+160, b+144, b+128, b+112)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
c:
	cu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cv
	Fn10157(m, b+960, b+96, 183536, 4722720)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Fn10157(m, b+960, b+80, 111736, 4722792)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cB
	y = 2
	Fn9120(m, b+960, y)
	a = m.M
	cC = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cD
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	h = z + base.I32_trunc_sat_f64_u(cZ)
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = c0
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(cE)
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = c1
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(cF)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(y)
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[30])))
	if A != 0 {
		goto s
	}
	aT = Fn10115(m, 630240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(aT)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cI
	Fn9394(m, b+960, b+64, 2382648, b+48)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
t:
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b))) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cO
	Fn9901(m, b+960, b+32, b+16, b)
	a = m.M
	aV = m.ExcPending
	if aV == 0 {
		aa = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
		*(*int64)(unsafe.Add(a, uint32(l0))) = aa
		m.G0 = b + 3264
		return
	}
a:
	return
d:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	q = i + l1
	G = int64(*(*uint8)(unsafe.Add(a, uint32(q)+1120)))
	cQ = *(*float64)(unsafe.Add(a, uint32(q)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 37
	ab = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = G
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bd
	Fn10157(m, b+1120, b+544, 592584, 4722144)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bh
	ar = Fn10129(m, b+528, 629824, 11)
	a = m.M
	if ar == 0 {
		goto u
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bj
	Fn10157(m, b+1072, b+512, 128032, 4722216)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	k = b + 1072
v:
	H = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = H
	I = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = H
	r = 4
	Fn9120(m, b+960, r)
	a = m.M
	bo = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bp
	cR = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	d = i + base.I32_trunc_sat_f64_u(cR)
	av = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4693657496496111616
	cS = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = cS
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(bq)
	aw = 1799
	*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(aw)
	J = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = J
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	if s != 0 {
		goto w
	}
	ax = Fn10115(m, 629888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(ax)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = K
	br = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bt
	Fn9394(m, b+960, b+464, 2382432, b+448)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
x:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bz
	Fn9870(m, b+960, b+432, b+416, b+400)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	g = i
	ac = ab
	goto f
u:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bl
	Fn10157(m, b+1072, b+496, 594416, 4722288)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bn
	Fn10157(m, b+1056, b+480, 128032, 4722360)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	k = b + 1056
	goto v
w:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(s)
	goto x
g:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bJ
	Fn9072(m, b+960, b+352)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto h
i:
	bP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bQ
	Fn9072(m, b+960, b+336)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
k:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bZ
	Fn9072(m, b+960, b+304)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto l
m:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ce
	Fn9072(m, b+960, b+256)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(v)
	goto p
q:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(x)
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(A)
	goto t
}
func Fn6093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var am, b, an, ao, ap, d, aq, ar, as, at, e, au, av, aw, ax, f int32
	var ay, az, aA, aB, g, aC, aD, k, l, aE, aF, aG, aH, aI, aJ, aK int32
	var h, aL, aM, aN, i, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var c, n, o, aW, aX, aY, aZ, p, a0, a1, q, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, r, ba, bb, s, bc, bd, be, bf, t, u, bg, bh, v int64
	var bi, bj, w, x, bk, bl, bm, bn, y, bo, bp, z, bq, br, bs, bt int64
	var bu, bv, bw, bx, A, by, bz, B, bA, bB, C, bC, bD, D, E, bE int64
	var bF, F, bG, bH, G, H, I, J, bI, bJ, bK, bL, K, L, bM, bN int64
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, N, b0, b1, O int64
	var P, b2, b3, b4, b5, b6, b7, Q, b8, b9, R, ca, cb, cc, cd, ce int64
	var cf, S, cg, T, ch, ci, U, cj, ck, V, cl, cm, W, cn, co, X int64
	var Y, cp, cq, cr, Z, cs, ct, cu, cv, cw, cx, cy, cz, aa, cA, cB int64
	var ab int64
	var cC, cD, cE, cF, ac, ad, cG, cH, cI, cJ, cK, ae, af, ag, ah, cL float64
	var cM, cN, cO, cP, ai, aj, ak, al, j, cQ, cR float64
	am = m.G0
	b = am - 3296
	m.G0 = b
	if 33030144 <= uint32(b+1248) {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(an-(b+1248)) < 131073 {
		goto k
	}
	Fn8678(m, b+1248)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
k:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	switch ap + -1 {
	case 0:
		goto v
	default:
	case 4:
		goto w
	}
x:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = t
	u = 4683926956029247488
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = u
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = t
	Fn9889(m, b+1024, b+656, b+640)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if 1 < uint64(v+-1) {
		goto y
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(l1)
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = k + l1
	E = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[32]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = E
	cK = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = cK
	if E != 9 {
		goto z
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bF
	Fn8778(m, b+928, b+368)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if 1 < uint64(F+-1) {
		goto A
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+928))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto n
	}
o:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bV
	Fn8800(m, b+1040, b+272, b+256)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bX
B:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bZ
C:
	N = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if 1 < uint64(N+-1) {
		goto D
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) != 1 {
		goto d
	}
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aQ != 72 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 1
	cP = *(*float64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int32)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(cP))))
	ai = base.F64_convert_i32_u(aR)
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = ai
	ak = ai
G:
	al = float64(0)
	if base.F64_ne(ak, al) != 0 {
		goto e
	}
	j = al
p:
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = j
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	Fn9558(m, b+1040, b+208, b+192)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = Z
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cs
	if Z != 1 {
		goto q
	}
	ct = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ct != 1 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	cR = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(cQ, cR)
b:
	m.G0 = b + 3296
	return
a:
	return
r:
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aa
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cB
	ab = 4672774884466622464
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aa
	Fn9233(m, l0, b+688, b+672)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
c:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cz
	goto r
w:
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bd
	Fn6090(m, b+1040, b+848)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bf
	goto x
v:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d < 6 {
		goto f
	}
	cC = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cC) == 0) != 0 {
		goto f
	}
	if d|128 == 195 {
		goto f
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = n
	o = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = o
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = n
	Fn9293(m, b+1232, b+832, b+816)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
H:
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = p
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a1
	q = 4672772685443366912
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = p
	Fn9233(m, b+1216, b+800, b+784)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a3
	Fn9896(m, b+1200, b+768)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if a4 != 1 {
		goto s
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if a5 != 1 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 1
	cD = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	cE = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_add(cD, cE)
	goto c
f:
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aZ
	goto H
s:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a9
	Fn9558(m, b+1184, b+752, b+736)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+1192))
	if e < 6 {
		goto c
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cF) == 0) != 0 {
		goto c
	}
	if e|128 == 195 {
		goto c
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = r
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bb
	s = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = r
	Fn9293(m, b+1168, b+720, b+704)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto r
l:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f < 6 {
		goto g
	}
	cG = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cG) == 0) != 0 {
		goto g
	}
	if f|128 == 195 {
		goto g
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = w
	x = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = x
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = w
	Fn9293(m, b+1232, b+608, b+592)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
I:
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = y
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bp
	z = 4691970158464335872
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = y
	Fn9233(m, b+1216, b+576, b+560)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = br
	Fn6094(m, b+1200, b+544)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if bs != 1 {
		goto t
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if bt != 1 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 1
	cH = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	cI = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_add(cH, cI)
h:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bB
J:
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = C
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bD
	D = 4692461777600905216
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = C
	Fn9233(m, l0, b+464, b+448)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
y:
	if v == 0 {
		goto m
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bj
	ax = Fn10003(m, b+624)
	a = m.M
	if ax == 0 {
		goto m
	}
	goto l
g:
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bn
	goto I
t:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bx
	Fn9558(m, b+1184, b+528, b+512)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+1192))
	if g < 6 {
		goto h
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cJ) == 0) != 0 {
		goto h
	}
	if g|128 == 195 {
		goto h
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = A
	by = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bz
	B = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = A
	Fn9293(m, b+1168, b+496, b+480)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto J
z:
	K = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = K
	Fn10157(m, b+1120, b+432, 97168, 6289800)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bR
	Fn9870(m, b+1200, b+416, b+400, b+384)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto C
n:
	G = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = G
	Fn10157(m, b+1152, b+336, 97168, 5436744)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = J
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bL
	Fn9870(m, b+1184, b+320, b+304, b+288)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto B
A:
	if F == 0 {
		goto o
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bH
	aE = Fn10003(m, b+352)
	a = m.M
	if aE == 0 {
		goto o
	}
	goto n
d:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h < 6 {
		goto i
	}
	cL = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cL) == 0) != 0 {
		goto i
	}
	if h|128 == 195 {
		goto i
	}
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = O
	P = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = P
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b2
	Fn9293(m, b+1040, b+144, b+128)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = b5
K:
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = Q
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b9
	R = 4691970158464335872
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	Fn9233(m, b+1168, b+112, b+96)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if ca != 1 {
		goto u
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cb != 1 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	cM = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	cN = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_add(cM, cN)
j:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ck
L:
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = V
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cm
	W = 4692461777600905216
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = W
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	Fn9233(m, l0, b+16, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
D:
	if N == 0 {
		goto d
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b1
	aK = Fn10003(m, b+240)
	a = m.M
	if aK != 0 {
		goto E
	}
	goto d
i:
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = b7
	goto K
u:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cf
	Fn9558(m, b+1040, b+80, b+64)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = S
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cg
	i = base.I32_wrap_i64(S)
	if i < 6 {
		goto j
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cO) == 0) != 0 {
		goto j
	}
	if i|128 == 195 {
		goto j
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = T
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ci
	U = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9293(m, b+1136, b+48, b+32)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto L
e:
	j = float64(111648)
	goto p
M:
	if base.I32_wrap_i64(X) != 1 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(aj) == 0 {
		j = float64(0)
		goto p
	}
	goto e
F:
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = co
	Fn9872(m, b+1232, b+224)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	X = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if X != 1 {
		goto M
	}
	ak = aj
	goto G
q:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cx
	Fn9558(m, l0, b+176, b+160)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var ao, a, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc int32
	var c, bd, be, bf, bg, bh, bi, i, bj, bk, bl, bm, bn, bo, bp, bq int64
	var br, bs, d, e, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	var j, bF, bG, bH, bI, k, l, n, o, bJ, bK, p, bL, bM, bN, bO int64
	var q, r, f, g, s, t, u, v, bP, bQ, w, x, bR, bS, bT, bU int64
	var bV, bW, bX, bY, y, z, bZ, b0, b1, b2, A, B, b3, b4, C, b5 int64
	var b6, b7, b8, D, E, h, b9, ca, cb, F, G, cc, cd, H, I, ce int64
	var cf, cg, ch, J, K, ci, cj, L, ck, cl, cm, cn, N, O, co, cp int64
	var cq, cr, P, Q, cs, ct, R, cu, cv, cw, cx, S, T, U, V, W int64
	var X, cy, cz, Y, Z, cA, cB int64
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an float64
	ao = m.G0
	a = ao - 3376
	m.G0 = a
	if 33030144 <= uint32(a+1328) {
		goto f
	}
	ap = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(ap-(a+1328)) < 131073 {
		goto f
	}
	Fn8678(m, a+1328)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = c
	bd = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = be
	Fn10157(m, a+1312, a+960, 104176, 5457696)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bi
	Fn9881(m, a+1136, a+944, a+928)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	if 1 < uint64(i+-1) {
		goto k
	}
	aa = *(*float64)(unsafe.Add(b, uint32(a)+1136))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto g
	}
e:
	b1 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = b2
	Fn10157(m, a+1120, a+448, 105616, 5458776)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = A
	b3 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = b4
	Fn9881(m, a+1072, a+432, a+416)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	if 1 < uint64(C+-1) {
		goto l
	}
	ag = *(*float64)(unsafe.Add(b, uint32(a)+1072))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto h
	}
b:
	bc = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if bc == 0 {
		goto m
	}
	Y = 2
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = Y
	Z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = Y
	cA = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cB
	Fn10004(m, l0, a+16, a)
	b = m.M
c:
	m.G0 = a + 3376
	return
a:
	return
g:
	bl = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bm
	Fn10157(m, a+1296, a+896, 214592, 5457768)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bo
	Fn10157(m, a+1280, a+880, 368, 5457840)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bq
	aw = Fn10129(m, a+864, 712992, 8)
	b = m.M
	if aw == 0 {
		goto e
	}
	br = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bs
	Fn10157(m, a+1120, a+848, 268120, 5457912)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = d
	e = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = d
	Fn10157(m, a+1248, a+832, 433120, 5457984)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bw
	Fn10157(m, a+1216, a+816, 214592, 5458056)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = by
	Fn10157(m, a+1200, a+800, 368, 5458128)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bE
	Fn9870(m, a+1264, a+784, a+768, a+752)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	if 1 < uint64(j+-1) {
		goto n
	}
	ac = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto i
	}
d:
	aQ = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if aQ == 0 {
		goto o
	}
	y = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = y
	z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = y
	bZ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = b0
	Fn10004(m, l0, a+480, a+464)
	b = m.M
	goto c
k:
	if i == 0 {
		goto e
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bk
	at = Fn10003(m, a+912)
	b = m.M
	if at == 0 {
		goto e
	}
	goto g
i:
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bI
	Fn10157(m, a+1120, a+720, 430584, 5458200)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = k
	Fn10157(m, a+1120, a+704, 104688, 5458272)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = n
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bK
	Fn9881(m, a+1104, a+688, a+672)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	if 1 < uint64(p+-1) {
		goto p
	}
	ae = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) != 1 {
		goto d
	}
q:
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bO
	Fn10157(m, a+1120, a+640, 430584, 5458344)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = q
	Fn10157(m, a+1120, a+624, 214592, 5458416)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = f
	Fn10157(m, a+1120, a+608, 136616, 5458488)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = s
	Fn10157(m, a+1120, a+592, 97528, 5458560)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = u
	aL = Fn10129(m, a+576, 102208, 10)
	b = m.M
	if aL == 0 {
		goto d
	}
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bQ
	Fn10157(m, a+1120, a+560, 136616, 5458632)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = w
	Fn10157(m, a+1232, a+544, 368, 5458704)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bS
	aO = Fn10129(m, a+528, 712992, 8)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+1216)) = base.F64_convert_i32_s(aO)
	aP = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if aP == 0 {
		goto r
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bW
	Fn10004(m, l0, a+512, a+496)
	b = m.M
	goto c
n:
	if j == 0 {
		goto d
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bG
	aC = Fn10003(m, a+736)
	b = m.M
	if aC == 0 {
		goto d
	}
	goto i
p:
	if p == 0 {
		goto d
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bM
	aG = Fn10003(m, a+656)
	b = m.M
	if aG == 0 {
		goto d
	}
	goto q
r:
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bY
	goto c
o:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto c
h:
	b7 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = b8
	Fn10157(m, a+1120, a+384, 214592, 5458848)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = D
	Fn10157(m, a+1120, a+368, 130528, 5458920)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = h
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = b9
	if 1 < uint64(h+-1) {
		goto s
	}
	ai = *(*float64)(unsafe.Add(b, uint32(a)+1280))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto b
	}
j:
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = F
	G = 4682409355105009664
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = G
	cc = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = F
	Fn9900(m, a+1168, a+336, a+320)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = H
	I = 4682411554128265216
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = I
	ce = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = H
	Fn9900(m, a+1152, a+304, a+288)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ch
	Fn10157(m, a+1120, a+272, 104176, 5458992)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = J
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cj
	Fn9881(m, a+1024, a+256, a+240)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	if 1 < uint64(L+-1) {
		goto t
	}
	ak = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) != 1 {
		goto b
	}
u:
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cn
	Fn10157(m, a+1120, a+208, 214592, 5459064)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = N
	Fn10157(m, a+1248, a+192, 368, 5459136)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cp
	a4 = Fn10129(m, a+176, 630440, 5)
	b = m.M
	if a4 == 0 {
		goto b
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cr
	Fn10157(m, a+1120, a+160, 104176, 5459208)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = P
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ct
	Fn9881(m, a+1008, a+144, a+128)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	if 1 < uint64(R+-1) {
		goto v
	}
	am = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) != 1 {
		goto b
	}
w:
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cx
	Fn10157(m, a+1120, a+96, 214592, 5459280)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = S
	Fn10157(m, a+1120, a+80, 368, 5459352)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = U
	ba = Fn10129(m, a+64, 712992, 8)
	b = m.M
	if ba == 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if bb == 0 {
		goto x
	}
	W = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = W
	X = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = W
	cy = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cz
	Fn10004(m, l0, a+48, a+32)
	b = m.M
	goto c
l:
	if C == 0 {
		goto b
	}
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = b6
	aT = Fn10003(m, a+400)
	b = m.M
	if aT == 0 {
		goto b
	}
	goto h
s:
	if h == 0 {
		goto j
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cb
	aW = Fn10003(m, a+352)
	b = m.M
	if aW != 0 {
		goto b
	}
	goto j
t:
	if L == 0 {
		goto b
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cl
	a1 = Fn10003(m, a+224)
	b = m.M
	if a1 == 0 {
		goto b
	}
	goto u
v:
	if R == 0 {
		goto b
	}
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cv
	a7 = Fn10003(m, a+112)
	b = m.M
	if a7 == 0 {
		goto b
	}
	goto w
x:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4607182418800017408
	goto c
m:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto c
}
func Fn7912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aK, b, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, G, aV, aW, aX int32
	var aY, aZ, a0, a1, H, f, I, u, v, J, a2, d, K, a3, a4, L int32
	var a5, w, a6, a7, a8, N, a9, ba, bb, o, bc, p, x, bd, O, P int32
	var Q, be, q, bf, R, bg, bh, bi, bj, bk, S, g, T, y, z, U int32
	var bl, e, V, bm, bn, W, bo, A, bp, bq, br, X, Y, bs, bt, bu int32
	var n, r, bv, s, B, bw, Z, aa, ab, bx, t, by, ac, bz, bA, bB int32
	var l int32
	var c, ad, bC, bD, ae, af, bE, bF, ag, bG, bH, ah, bI, bJ, bK, C int64
	var bL, bM, bN, D, bO, bP, bQ, bR, ai, aj, bS, bT, bU, bV, bW, h int64
	var bX, bY, bZ, b0, i, ak, al, b1, b2, b3, b4, b5, am, an, b6, ao int64
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ap, ch, ci, cj, ck, cl int64
	var cm, cn, co, cp, cq, cr, aq, ar, cs, ct, as, at, cu, j, cv, cw int64
	var k, au, av, cx, cy, cz, cA, cB, aw, ax, cC, ay, cD, cE, cF, cG int64
	var cH, cI, cJ, cK, cL, cM, az, aA, cN, cO, aB, cP, cQ, cR, cS, cT int64
	var cU, cV, cW, cX, cY, cZ, c0, c1 int64
	var c2, aC, c3, aD, aE, aF, c4, c5, E, c6, c7, F, c8, c9, da, aG float64
	var aH, db, dc, dd, de, df, dg, aI, aJ, dh, di, dj float64
	aK = m.G0
	b = aK - 2800
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto r
	}
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aL-(b+720)) < 131073 {
		goto r
	}
	Fn8678(m, b+720)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
r:
	c = 0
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
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ad == c {
		goto s
	}
	if ad != 7 {
		goto z
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(c2) == 0 {
		goto s
	}
z:
	bC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bD
	Fn10157(m, b+2784, b+512, 271072, 3238872)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	aC = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	af = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if af != 72 {
		goto A
	}
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	c3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+base.I32_trunc_sat_f64_u(c3))))
	aE = base.F64_convert_i32_u(aP)
B:
	if base.F64_ne(aE, float64(0)) != 0 {
		goto d
	}
	l = l3
c:
	c0 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c1
	m.G0 = b + 2800
	return
a:
	return
b:
	l = l2
	goto c
t:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aq
	de = *(*float64)(unsafe.Add(a, uint32(l3)))
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if ar == 72 {
		goto C
	}
	cs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ct
	Fn9115(m, b+2784, b+400)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = as
	Fn10116(m, b+384)
	a = m.M
C:
	S = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	T = base.I32_trunc_sat_f64_u(de)
	y = g + T
	df = *(*float64)(unsafe.Add(a, uint32(l1)))
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cu == 7 {
		goto D
	}
	z = S
E:
	U = g + z
	bl = base.I32_wrap_i64(ae)
	e = S
F:
	if ar != 72 {
		goto G
	}
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	if V <= e {
		goto e
	}
	if uint32(V) <= uint32(e) {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(bm) <= uint32(e) {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	j = *(*int64)(unsafe.Add(a, uint32(g+bn+e<<3)))
	if j == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(j) {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = j
g:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ax
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cC
	if base.I32_wrap_i64(ax) != 0 {
		goto I
	}
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(T)
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ay
	cD = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cD
	Fn9424(m, b+2784, b+320, e)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cF
I:
	n = b + 672
	r = e + 1
h:
	cG = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cJ
	if z != 0 {
		goto J
	}
	s = 0
K:
	if s == 0 {
		goto u
	}
	B = *(*int32)(unsafe.Add(a, uint32(g+3239016+s<<2&28)))
	if int32(uint32(B)>>16) != s {
		goto u
	}
	bw = *(*int32)(unsafe.Add(a, uint32(U)+12))
	Z = g + bw
	aa = B & 65535
	ab = aa << 3
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cK
	di = *(*float64)(unsafe.Add(a, uint32(Z+ab+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = di
L:
	az = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = az
	Fn9120(m, b+2784, 2)
	a = m.M
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cO
	dj = *(*float64)(unsafe.Add(a, uint32(b)+624))
	t = g + base.I32_trunc_sat_f64_u(dj)
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(bl)
	*(*float64)(unsafe.Add(a, uint32(t)+24)) = aC
	by = 1
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(by)
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	if ac != 0 {
		goto M
	}
	bz = Fn10115(m, 282488)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(bz)
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aB
	cP = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cR
	Fn9394(m, b+2784, b+288, 2217912, b+272)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
N:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cV = *(*int64)(unsafe.Add(a, uint32(l1)))
	cW = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cU
	Fn9876(m, b+2784, b+256, b+240, b+224, b+208)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	e = r
	goto F
s:
	Fn10017(m, 42, 96968)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR == 72 {
		goto O
	}
	bG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bH
	Fn9872(m, b+2784, b+480)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if ah == 1 {
		goto P
	}
	if base.I32_wrap_i64(ah) != 1 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(aF) != 0 {
		goto i
	}
	goto b
Q:
	if base.I32_wrap_i64(ag) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(aD) == 0 {
		l = l3
		goto c
	}
	goto d
A:
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bF
	Fn9872(m, b+2784, b+496)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if ag != 1 {
		goto Q
	}
	aE = aD
	goto B
v:
	if af != 72 {
		goto R
	}
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	c6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+base.I32_trunc_sat_f64_u(c6))))
	D = 1
	F = base.F64_convert_i32_u(aX)
S:
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = C
	if C != 1 {
		goto w
	}
	if D != 1 {
		goto w
	}
	if base.F64_gt(E, F) != 0 {
		goto x
	}
	goto t
i:
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bJ
	Fn9872(m, b+2784, b+464)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	E = c5
	C = bK
	goto v
P:
	if base.F64_eq(aF, float64(0)) != 0 {
		goto b
	}
	goto i
O:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	c4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	G = *(*int32)(unsafe.Add(a, uint32(aU+base.I32_trunc_sat_f64_u(c4))))
	if G == aT {
		goto b
	}
	E = base.F64_convert_i32_u(G)
	C = 1
	goto v
R:
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bM
	Fn9872(m, b+2784, b+448)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	D = bN
	F = c7
	goto S
x:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ai
	c8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aj = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aj == 72 {
		goto T
	}
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bT
	Fn9115(m, b+704, b+192)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bV
	Fn10116(m, b+176)
	a = m.M
T:
	H = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	I = base.I32_trunc_sat_f64_u(c8)
	u = f + I
	c9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bW == 7 {
		goto U
	}
	v = H
V:
	J = f + v
	a2 = base.I32_wrap_i64(ae)
	d = H
W:
	if aj != 72 {
		goto X
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if K <= d {
		goto j
	}
	if uint32(K) <= uint32(d) {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(a3) <= uint32(d) {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = *(*int64)(unsafe.Add(a, uint32(f+a4+d<<3)))
	if h == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(h) {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = h
l:
	an = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = an
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b6
	if base.I32_wrap_i64(an) != 0 {
		goto Z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(I)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b7
	Fn9424(m, b+672, b+112, d)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
Z:
	o = d + 1
m:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cb
	if v != 0 {
		goto aa
	}
	p = 0
ab:
	if p == 0 {
		goto y
	}
	x = *(*int32)(unsafe.Add(a, uint32(f+3238944+p<<2&28)))
	if int32(uint32(x)>>16) != p {
		goto y
	}
	bd = *(*int32)(unsafe.Add(a, uint32(J)+12))
	O = f + bd
	P = x & 65535
	Q = P << 3
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cc
	dc = *(*float64)(unsafe.Add(a, uint32(O+Q+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = dc
ac:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cg
	Fn9120(m, b+624, 2)
	a = m.M
	dd = *(*float64)(unsafe.Add(a, uint32(b)+624))
	q = f + base.I32_trunc_sat_f64_u(dd)
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(a2)
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = aC
	bf = 1
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(bf)
	R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	if R != 0 {
		goto ad
	}
	bg = Fn10115(m, 282464)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(bg)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	ch = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cj
	Fn9394(m, b+2784, b+80, 2217840, b+64)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
ae:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int64)(unsafe.Add(a, uint32(l1)))
	co = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b))) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cm
	Fn9876(m, b+2784, b+48, b+32, b+16, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	d = o
	goto W
w:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bR
	aZ = Fn10149(m, b+432, b+416)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 1 {
		goto t
	}
	goto x
U:
	v = base.I32_trunc_sat_f64_u(c9)
	goto V
k:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = am
	goto l
j:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if b3 != 0 {
		goto af
	}
	db = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.I32_trunc_sat_f64_u(db) == 0 {
		l = l3
		goto c
	}
af:
	Fn10117(m)
	a = m.M
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b5
	Fn9116(m, b+2784, b+128)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	l = l3
	goto c
X:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bY
	Fn9207(m, b+2784, b+160)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b0
	da = *(*float64)(unsafe.Add(a, uint32(b)+704))
	w = f + base.I32_trunc_sat_f64_u(da)
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(a6) < 3 {
		goto n
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(a7) <= 2 {
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	i = *(*int64)(unsafe.Add(a, uint32(f+a8)+16))
	if i == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(i) {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = i
o:
	al = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(al+-1) {
		goto ah
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) != 1 {
		o = d
		goto m
	}
	goto j
Y:
	if h&4398046511104 != 0 {
		L = b + 2784
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto l
n:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ak
	goto o
ag:
	if i&4398046511104 != 0 {
		N = b + 592
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto o
ah:
	if al == 0 {
		o = d
		goto m
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b2
	a9 = Fn10003(m, b+144)
	a = m.M
	if a9 == 0 {
		o = d
		goto m
	}
	goto j
aa:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(J)+6)))
	p = bc
	goto ab
y:
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ce
	Fn9162(m, b+2784, b+96, 281640, 3238944)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto ac
ad:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(R)
	goto ae
D:
	z = base.I32_trunc_sat_f64_u(df)
	goto E
f:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = aw
	goto g
e:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if cz != 0 {
		goto ai
	}
	dh = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.I32_trunc_sat_f64_u(dh) == 0 {
		goto b
	}
ai:
	Fn10117(m)
	a = m.M
	cA = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cB
	Fn9116(m, b+2784, b+336)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
G:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cw
	Fn9207(m, b+640, b+368)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	dg = *(*float64)(unsafe.Add(a, uint32(b)+704))
	A = g + base.I32_trunc_sat_f64_u(dg)
	bp = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(bp) < 3 {
		goto p
	}
	bq = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(bq) <= 2 {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(A)+4))
	k = *(*int64)(unsafe.Add(a, uint32(g+br)+16))
	if k == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(k) {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = k
q:
	av = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(av+-1) {
		goto ak
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+544))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) != 1 {
		n = b + 640
		r = e
		goto h
	}
	goto e
H:
	if j&4398046511104 != 0 {
		W = b + 2784
		*(*int64)(unsafe.Add(a, uint32(W)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto g
p:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = au
	goto q
aj:
	if k&4398046511104 != 0 {
		X = b + 544
		*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto q
ak:
	Y = b + 640
	if av == 0 {
		n = Y
		r = e
		goto h
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cy
	bs = Fn10003(m, b+352)
	a = m.M
	if bs == 0 {
		n = Y
		r = e
		goto h
	}
	goto e
J:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(U)+6)))
	s = bv
	goto K
u:
	cL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cM
	Fn9162(m, b+2784, b+304, 281640, 3239016)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto L
M:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(ac)
	goto N
}
func Fn8022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aI, b, aJ, aK, aL, aM, aN, B, e, f, aO, g, s, aP, C, D int32
	var E, aQ, aR, aS, aT, F, h, aU, i, t, aV, G, H, I, aW, J int32
	var aX, aY, aZ, K, d, j, a0, k, u, a1, L, N, O, a2, a3, a4 int32
	var a5, a6, a7, a8, l, n, P, a9, ba, bb, bc, Q, o, bd, p, v int32
	var be, R, S, T, bf, bg, U, q, bh, r, w, bi, V, W, X, bj int32
	var bk, bl, bm, bn, bo, bp int32
	var c, Y, bq, br, bs, bt, Z, bu, bv, bw, bx, by, bz, bA, bB, aa int64
	var ab, bC, bD, bE, bF, bG, bH, bI, bJ, ac, bK, bL, bM, bN, bO, bP int64
	var bQ, bR, ad, ae, af, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int64
	var b3, b4, b5, b6, b7, b8, x, y, b9, ca, cb, cc, cd, ce, ag, cf int64
	var ah, ai, aj, ak, cg, ch, ci, cj, ck, cl, al, cm, cn, co, cp, cq int64
	var am, an, ao, ap, cr, cs, ct, cu, aq, cv, cw, cx, cy, cz, cA, z int64
	var A, ar, as, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, at, au, cL int64
	var cM, cN, cO, cP, cQ, av, aw, cR, cS, ax, ay, cT, cU, cV, cW, cX int64
	var cY, cZ, c0, az int64
	var aA, aB, aC, aD, c1, c2, aE, aF, c3, c4, c5, c6, c7, c8, aG, aH float64
	var c9, da, db, dc float64
	aI = m.G0
	b = aI - 3072
	m.G0 = b
	if 33030144 <= uint32(b+1024) {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aJ-(b+1024)) < 131073 {
		goto f
	}
	Fn8678(m, b+1024)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
f:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	Y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(Y+-1) {
		goto o
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l5)))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) != 1 {
		goto c
	}
b:
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = b4
	K = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	c6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b5 == 7 {
		goto p
	}
	j = K
q:
	if j == 0 {
		k = K
		goto r
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = a0
r:
	if k == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[36])))
	if int32(uint32(u)>>16) != k {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	L = d + a1
	N = u & 65535
	O = N << 3
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b6
	c7 = *(*float64)(unsafe.Add(a, uint32(L+O+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = c7
s:
	x = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = y
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cc
	Fn9870(m, b+896, b+480, b+464, b+448)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ce
	Fn10157(m, b+816, b+432, 127048, 3442848)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ag
	cf = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cf
	if base.I32_wrap_i64(ag) != 72 {
		goto t
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	a5 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(c8))+12))
	if a5 == 0 {
		goto u
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ah
	Fn10157(m, b+944, b+352, 111680, 3442920)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aj
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cj
	Fn9870(m, b+976, b+336, b+320, b+304)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
v:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cq
w:
	aq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(aq+-1) {
		goto x
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l5)))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) == 1 {
		goto h
	}
d:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	m.G0 = b + 3072
	return
a:
	return
c:
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bt
	Fn10157(m, b+1008, b+736, 130528, 3442344)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(Z+-1) {
		goto y
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) != 1 {
		goto e
	}
	goto b
o:
	if Y == 0 {
		goto c
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = br
	aL = Fn10003(m, b+752)
	a = m.M
	if aL != 0 {
		goto b
	}
	goto c
e:
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bx
	B = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if by == 7 {
		goto z
	}
	f = B
A:
	if f == 0 {
		g = B
		goto B
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = aO
B:
	if g == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[37])))
	if int32(uint32(s)>>16) != g {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	C = e + aP
	D = s & 65535
	E = D << 3
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bz
	c2 = *(*float64)(unsafe.Add(a, uint32(C+E+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = c2
C:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aa
	bC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bD
	Fn10157(m, b+960, b+688, 130592, 3442488)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	bI = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bG
	Fn9870(m, b+800, b+672, b+656, b+640)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(ac+-1) {
		goto D
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) == 1 {
		goto j
	}
	goto b
y:
	if Z == 0 {
		goto e
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bv
	aN = Fn10003(m, b+720)
	a = m.M
	if aN != 0 {
		goto b
	}
	goto e
z:
	f = base.I32_trunc_sat_f64_u(c1)
	goto A
i:
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bB
	Fn9162(m, b+816, b+704, 245048, 3442416)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto C
j:
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bN
	F = 0
	c3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bO == 7 {
		goto E
	}
	h = F
F:
	if h == 0 {
		i = F
		goto G
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(e+h)+6)))
	i = aU
G:
	if i == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+i<<2&28)+uint32(_consts[38])))
	if int32(uint32(t)>>16) != i {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e+h)+12))
	G = e + aV
	H = t & 65535
	I = H << 3
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bP
	c4 = *(*float64)(unsafe.Add(a, uint32(G+I+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = c4
H:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(l1)
	J = e + l1
	af = int64(*(*uint8)(unsafe.Add(a, uint32(J)+144)))
	c5 = *(*float64)(unsafe.Add(a, uint32(J)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = af
	bS = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bS
	Fn10157(m, b+928, b+592, 234216, 3442632)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bU
	Fn10157(m, b+912, b+576, 130592, 3442704)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bX
	Fn9876(m, b+816, b+560, b+544, b+528, b+512)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
D:
	if ac == 0 {
		goto b
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bL
	aT = Fn10003(m, b+624)
	a = m.M
	if aT == 0 {
		goto b
	}
	goto j
E:
	h = base.I32_trunc_sat_f64_u(c3)
	goto F
k:
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bR
	Fn9162(m, b+816, b+608, 245448, 3442560)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto H
p:
	j = base.I32_trunc_sat_f64_u(c6)
	goto q
g:
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b8
	Fn9162(m, b+816, b+496, 245152, 3442776)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto s
t:
	am = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = am
	Fn10157(m, b+864, b+416, 111680, 6205992)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ao
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cu
	Fn9870(m, b+992, b+400, b+384, b+368)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto w
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	l = Fn10049(m, a8, 72)
	a = m.M
	n = d + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + 16
	P = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	ck = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cl
	Fn10109(m, l, P, b+288)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(l)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = co
	Fn9301(m, b+976, b+272, b+256)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto v
h:
	Q = 0
	c9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cx == 7 {
		goto I
	}
	o = Q
J:
	if o == 0 {
		p = Q
		goto K
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(d+o)+6)))
	p = bd
K:
	if p == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+p<<2&28)+uint32(_consts[39])))
	if int32(uint32(v)>>16) != p {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(d+o)+12))
	R = d + be
	S = v & 65535
	T = S << 3
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cy
	da = *(*float64)(unsafe.Add(a, uint32(R+T+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = da
L:
	z = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	Fn10157(m, b+816, b+208, 266896, 3443064)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ar
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cC
	U = 0
	db = *(*float64)(unsafe.Add(a, uint32(l2)))
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cD == 7 {
		goto M
	}
	q = U
N:
	if q == 0 {
		r = U
		goto O
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(d+q)+6)))
	r = bh
O:
	if r == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+r<<2&28)+uint32(_consts[40])))
	if int32(uint32(w)>>16) != r {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d+q)+12))
	V = d + bi
	W = w & 65535
	X = W << 3
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cE
	dc = *(*float64)(unsafe.Add(a, uint32(V+X+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = dc
n:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cK
	Fn10157(m, b+816, b+176, 130592, 3443208)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = au
	cL = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cN
	Fn9870(m, b+880, b+160, b+144, b+128)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cQ
	Fn10157(m, b+816, b+112, 130592, 3443280)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	Fn10157(m, b+848, b+96, 128032, 3443352)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cS
	Fn10157(m, b+832, b+80, 128016, 3443424)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ax
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	cT = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = c0
	Fn9933(m, b+816, b+64, b+48, b+32, b+16, b)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto d
x:
	if aq == 0 {
		goto d
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cw
	bc = Fn10003(m, b+240)
	a = m.M
	if bc == 0 {
		goto d
	}
	goto h
I:
	o = base.I32_trunc_sat_f64_u(c9)
	goto J
l:
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cA
	Fn9162(m, b+816, b+224, 245368, 3442992)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto L
M:
	q = base.I32_trunc_sat_f64_u(db)
	goto N
m:
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cG
	Fn9162(m, b+816, b+192, 244872, 3443136)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn8077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var au, b, av, aw, ax, e, h, ay, az, aA, y, aB, aC, aD, aE, t int32
	var aF, z, u, d, A, aG, aH, B, aI, aJ, v, aK, aL, aM, C, aN int32
	var n, D, E, aO, aP, aQ, aR, F, aS, aT, G, aU, aV, aW, aX, aY int32
	var aZ, H, a0, a1, a2, a3, a4, a5 int32
	var c, I, J, a6, a7, w, K, a8, a9, ba, L, bb, bc, N, bd, o int64
	var O, be, bf, bg, bh, bi, bj, bk, bl, bm, P, bn, bo, Q, bp, bq int64
	var br, bs, i, bt, x, R, bu, bv, p, bw, bx, j, S, T, by, bz int64
	var bA, U, V, W, bB, q, bC, bD, X, Y, bE, bF, Z, bG, bH, aa int64
	var bI, r, bJ, bK, bL, bM, bN, bO, bP, bQ, ab, bR, bS, bT, bU, bV int64
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, ac, b8, b9, ca int64
	var cb, cc, cd, ce, ad, f, cf, ae, cg, ch, ci, cj, ck, cl, g, cm int64
	var cn, co, cp, cq, cr, cs, af, ag, l, ct, cu, cv, cw, k, ah, ai int64
	var aj, cx, cy, cz, cA int64
	var cB, ak, cC, al, am, cD, cE, an, cF, ao, cG, s, cH, ap, aq, cI float64
	var ar, cJ, as, at, cK, cL, cM, cN, cO float64
	au = m.G0
	b = au - 3408
	m.G0 = b
	if 33030144 <= uint32(b+1344) {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(av-(b+1344)) < 131073 {
		goto i
	}
	Fn8678(m, b+1344)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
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
	I = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if I == c {
		goto p
	}
	if I != 7 {
		goto j
	}
	cB = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(cB) != 0 {
		goto j
	}
p:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = J
b:
	b0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if b0&4294967167 != 67 {
		goto q
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = b2
r:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	cM = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b7
	Fn10157(m, b+3392, b+224, 97528, 2701320)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ac
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = b8
	if ac&4294967167 != 67 {
		goto s
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = ca
t:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ce
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	H = aZ + l1
	cN = *(*float64)(unsafe.Add(a, uint32(H)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = cN
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(H)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ad
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	Fn8818(m, b+3392, b+192, b+176, b+160)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = cO
	if ae&4294967167 != 67 {
		goto u
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ch
v:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cl
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	Fn8818(m, b+1216, b+128, b+112, b+96)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if co&4294967167 != 67 {
		goto w
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = cq
k:
	af = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ag
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = 4683594078883938304
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b5
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = 4683580334988591104
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = 4683594628639752192
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = 4683597377418821632
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = l
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = k
	Fn10143(m, b+1184, 9, b+816)
	a = m.M
	ah = 6
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = k
	ai = 7
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = k
	aj = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cy
	Fn9125(m, b+800, b+64, b+48, b+32, b+16)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b))) = cA
	Fn10015(m, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	a6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a7
	Fn10157(m, b+1312, b+736, 97528, 2701032)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = w
	ak = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = ak
	if w == 0 {
		goto b
	}
	if w != 7 {
		goto x
	}
	if base.I32_trunc_sat_f64_u(ak) == 0 {
		goto b
	}
x:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	h = e + l1
	K = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	cC = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = K
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ba
	Fn9886(m, b+1136, b+720, b+704)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if 1 < uint64(L+-1) {
		goto y
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) == 1 {
		goto l
	}
m:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bo
	aE = Fn10129(m, b+576, 98296, 11)
	a = m.M
	if aE == 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	an = *(*float64)(unsafe.Add(a, uint32(h)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = an
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = base.I64_extend_i32_u(t)
	if t == 72 {
		goto z
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bq
	Fn9115(m, b+1296, b+560)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bs
	Fn10116(m, b+544)
	a = m.M
z:
	z = base.I32_trunc_sat_f64_u(an)
	u = e + z
	d = 0
d:
	if t != 72 {
		goto A
	}
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if A <= d {
		goto e
	}
	if uint32(A) <= uint32(d) {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(aG) <= uint32(d) {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+aH+d<<3)))
	if i == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(i) {
		goto B
	}
	s = base.F64_reinterpret_i64(i)
	p = 1
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = s
	ar = s
	n = d + 1
	V = p
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(D)
	E = e + D
	W = int64(*(*uint8)(unsafe.Add(a, uint32(E)+160)))
	cJ = *(*float64)(unsafe.Add(a, uint32(E)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = W
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bB
	Fn10157(m, b+1200, b+480, 6328, 2701176)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bD
	X = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = X
	bE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bF
	Fn9876(m, b+1072, b+464, b+448, b+432, b+416)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(Z+-1) {
		goto D
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) != 1 {
		d = n
		goto d
	}
E:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	F = e + aR
	cK = *(*float64)(unsafe.Add(a, uint32(F)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = cK
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(F)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aa
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bI
	Fn10157(m, b+1152, b+384, 128752, 2701248)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = r
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bQ
	Fn9933(m, b+3392, b+368, b+352, b+336, b+320, b+304)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ab
	G = 1
F:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if bR != 0 {
		goto G
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.I32_trunc_sat_f64_u(cL) == 0 {
		goto H
	}
G:
	Fn10117(m)
	a = m.M
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bT
	Fn9116(m, b+3392, b+288)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
H:
	if G == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aV == 0 {
		goto I
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bX
	Fn10004(m, l0, b+272, b+256)
	a = m.M
f:
	m.G0 = b + 3408
	return
l:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	y = e + aA
	cD = *(*float64)(unsafe.Add(a, uint32(y)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = cD
	N = int64(*(*uint8)(unsafe.Add(a, uint32(y)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = N
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bd
	Fn10157(m, b+3392, b+672, 128752, 2701104)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = cE
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = O
	be = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bk
	Fn9933(m, b+3392, b+656, b+640, b+624, b+608, b+592)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aD == 0 {
		goto J
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bm
	goto f
y:
	if L == 0 {
		goto m
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bc
	az = Fn10003(m, b+688)
	a = m.M
	if az == 0 {
		goto m
	}
	goto l
J:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto f
e:
	G = 0
	goto F
A:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bx
	Fn9207(m, b+1264, b+528)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	v = e + base.I32_trunc_sat_f64_u(cH)
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(aK) < 3 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(aL) <= 2 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+aM)+16))
	if j == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(j) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = j
h:
	T = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(T+-1) {
		goto L
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto e
	}
o:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bA
	U = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = U
	cI = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	ar = cI
	n = d
	V = U
	goto C
c:
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(z)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = R
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bu
	Fn9424(m, b+3392, b+496, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	cG = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	s = cG
	p = bv
	goto n
B:
	if i&4398046511104 == 0 {
		goto M
	}
	B = b + 3392
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	cF = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	ao = cF
	x = bt
N:
	if base.I32_wrap_i64(x) != 0 {
		s = ao
		p = x
		goto n
	}
	goto c
M:
	ao = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	x = int64(uint64(i)>>43) & 255
	goto N
g:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = S
	goto h
K:
	if j&4398046511104 != 0 {
		C = b + 1088
		*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto h
L:
	if T == 0 {
		goto o
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bz
	aN = Fn10003(m, b+512)
	a = m.M
	if aN != 0 {
		goto e
	}
	goto o
D:
	if Z == 0 {
		d = n
		goto d
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bH
	aQ = Fn10003(m, b+400)
	a = m.M
	if aQ == 0 {
		d = n
		goto d
	}
	goto E
I:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bZ
	goto f
q:
	b3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b4
	Fn9072(m, b+3392, b+240)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto r
s:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cc
	Fn9072(m, b+3392, b+208)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto t
u:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cj
	Fn9072(m, b+992, b+144)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto v
w:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cs
	Fn9072(m, b+3392, b+80)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn8231(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ao, b, ap, aq, o, e, z, A, B, ar, f, as, at, au, av, aw int32
	var ax, ay, az, C, D, v, p, aA, aB, aC, aD, n, E, aE, q, F int32
	var g, G, w, aF, aG, aH, H, aI, aJ, aK, aL, r, aM, aN, I, h int32
	var J, x, aO, aP, aQ, K, aR, aS, aT, L, i, N, y, aU, aV, aW int32
	var O, aX, aY, aZ, a0, a1, a2, a3, s, t, P, a4, a5, a6 int32
	var d, Q, a7, a8, R, S, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, j, bx int64
	var by, bz, bA, T, U, bB, V, bC, bD, bE, W, u, bF, bG, bH, bI int64
	var bJ, bK, bL, X, bM, bN, Y, bO, Z, aa, bP, bQ, k, bR, bS, bT int64
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, l, b7, b8 int64
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co int64
	var ab, ac, ad, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, ae, af int64
	var cA, ag, cB, cC, cD, cE, cF, ah, cG, cH, cI, ai, aj, cJ, ak, cK int64
	var cL, cM, cN, cO, cP, cQ, cR, cS int64
	var c, al, cT, cU, am, an, cV, cW, cX float64
	_ = as
	ao = m.G0
	b = ao - 3120
	m.G0 = b
	if 33030144 <= uint32(b+1040) {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ap-(b+1040)) < 131073 {
		goto l
	}
	Fn8678(m, b+1040)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
l:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	o = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	z = 2
	A = Fn10106(m, o, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+A))) = o
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(A)
	B = Fn10106(m, o, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+B))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(B)
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = base.B2i32(f&-129 != 67)
	c = float64(0)
w:
	if f == 72 {
		goto x
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a8
	Fn9872(m, b+3104, b+704)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	R = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = al
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = S
	if R != S {
		goto y
	}
	if base.F64_lt(c, al) != 0 {
		goto m
	}
n:
	az = 2
	C = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[41]))))
	v = C * 12
	p = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[42])))
	aA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[43])))
	if uint32(aA) <= uint32(p) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[42]))) = p + D
	aB = *(*int32)(unsafe.Add(a, _consts[44]))
	aC = 72
	*(*uint8)(unsafe.Add(a, uint32(aB+int32(uint32(p)>>4)))) = uint8(aC)
	n = p
A:
	E = 0
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	q = aE + n
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	br = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bs
	Fn10109(m, n, 0, b+16)
	a = m.M
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b))) = bu
	Fn10109(m, n, 1, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(n)
	m.G0 = b + 3120
	return
a:
	return
b:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = c
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = W
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = u
	bF = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = u
	bH = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bL
	Fn9933(m, b+784, b+544, b+528, b+512, b+496, b+480)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(X+-1) {
		goto B
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+784))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) != 1 {
		goto e
	}
	r = b + 1024
o:
	Y = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Y
	bO = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bO
	if base.I32_wrap_i64(Y) != 72 {
		goto C
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+928))
	aM = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(cV))+12))
	if aM == 0 {
		goto D
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Z
	Fn10157(m, b+896, b+352, 111680, 3189696)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = c
	bP = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bQ
	if f != 72 {
		goto E
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto p
	}
	h = base.I32_trunc_sat_f64_u(c)
F:
	if 2147483646 < uint32(h) {
		goto q
	}
	if base.F64_ne(c, base.F64_convert_i32_u(h)) != 0 {
		goto q
	}
	cW = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = base.I32_trunc_sat_f64_u(cW)
	x = e + J
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(aO) <= uint32(h) {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(aP) <= uint32(h) {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+aQ+h<<3)))
	if k == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(k) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = k
g:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aj
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cJ
	if base.I32_wrap_i64(aj) != 0 {
		goto H
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(J)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ak
	cK = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cK
	Fn9424(m, b+832, b+240, h)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
H:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cM
h:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cS
	Fn9870(m, b+3104, b+224, b+208, b+192)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
r:
	c = base.F64_add(c, float64(1))
	goto w
I:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 1
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto s
	}
	g = base.I32_trunc_sat_f64_u(c)
J:
	if 2147483646 < uint32(g) {
		goto t
	}
	if base.F64_ne(c, base.F64_convert_i32_u(g)) != 0 {
		goto t
	}
	cU = *(*float64)(unsafe.Add(a, uint32(l1)))
	G = base.I32_trunc_sat_f64_u(cU)
	w = e + G
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(aF) <= uint32(g) {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(aG) <= uint32(g) {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+aH+g<<3)))
	if j == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(j) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = j
j:
	U = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = U
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bB
	if base.I32_wrap_i64(U) != 0 {
		goto L
	}
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(G)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = V
	bC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bC
	Fn9424(m, b+944, b+560, g)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
L:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bE
	goto b
x:
	cT = *(*float64)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(cT))))
	if base.F64_lt(c, base.F64_convert_i32_u(ay)) != 0 {
		goto I
	}
	goto n
m:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = c
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = be
	if f&-129 != 67 {
		goto M
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bi
	Fn9060(m, b+3104, b+624, b+608)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bk
	goto b
y:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bc
	au = Fn10149(m, b+688, b+672)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != -1 {
		goto n
	}
	goto m
M:
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bo
	Fn9878(m, b+3104, b+656, b+640)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bq
	goto b
z:
	aD = Fn10019(m, D, 72)
	a = m.M
	n = aD
	goto A
s:
	if base.F64_gt(c, float64(0)) != 0 {
		goto N
	}
	F = 0
O:
	g = F
	goto J
N:
	F = -1
	goto O
i:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = T
	goto j
t:
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bA
	Fn9878(m, b+960, b+592, b+576)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
K:
	if j&4398046511104 != 0 {
		H = b + 3104
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto j
e:
	r = b + 1008
	goto o
B:
	if X == 0 {
		goto e
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bN
	aL = Fn10003(m, b+464)
	a = m.M
	if aL == 0 {
		goto e
	}
	r = b + 1024
	goto o
f:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ai
	goto g
c:
	s = Fn10049(m, ar, 72)
	a = m.M
	t = e + s
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s + 16
	P = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = P
	cE = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cF
	Fn10109(m, s, P, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(s)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	cG = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cI
	Fn9301(m, b+3104, b+48, b+32)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto r
d:
	af = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = af
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cA
	if base.I32_wrap_i64(af) != 0 {
		goto P
	}
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(N)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	cB = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cB
	Fn9424(m, b+880, b+80, i)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
P:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cD
	goto c
k:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ae
	goto d
C:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ab
	Fn10157(m, b+864, b+448, 111680, 6202248)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = c
	cp = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cs = *(*int64)(unsafe.Add(a, uint32(l1)))
	ct = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cr
	Fn9878(m, b+816, b+432, b+416)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cz
	Fn9870(m, b+3104, b+400, b+384, b+368)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto r
D:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = c
	if f != 72 {
		goto Q
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto u
	}
	i = base.I32_trunc_sat_f64_u(c)
R:
	if 2147483646 < uint32(i) {
		goto v
	}
	if base.F64_ne(c, base.F64_convert_i32_u(i)) != 0 {
		goto v
	}
	cX = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = base.I32_trunc_sat_f64_u(cX)
	y = e + N
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(aU) <= uint32(i) {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(aV) <= uint32(i) {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	l = *(*int64)(unsafe.Add(a, uint32(e+aW+i<<3)))
	if l == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(l) {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = l
	goto d
E:
	if f&-129 != 67 {
		goto T
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bY
	Fn9060(m, b+3104, b+304, b+288)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b0
	goto h
p:
	if base.F64_gt(c, float64(0)) != 0 {
		goto U
	}
	I = 0
V:
	h = I
	goto F
U:
	I = -1
	goto V
q:
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bU
	Fn9878(m, b+848, b+272, b+256)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto h
G:
	if k&4398046511104 != 0 {
		K = b + 3104
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto g
T:
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b4
	Fn9878(m, b+3104, b+336, b+320)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b6
	goto h
Q:
	if f&-129 != 67 {
		goto W
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cg
	Fn9060(m, b+3104, b+144, b+128)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ci
	goto c
u:
	if base.F64_gt(c, float64(0)) != 0 {
		goto X
	}
	L = 0
Y:
	i = L
	goto R
X:
	L = -1
	goto Y
v:
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ca
	Fn9878(m, b+3104, b+112, b+96)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cc
	goto c
S:
	if l&4398046511104 != 0 {
		O = b + 3104
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto d
W:
	cj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cm
	Fn9878(m, b+3104, b+176, b+160)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = co
	goto c
}
func Fn8289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aY, b, aZ, a0, c, K, a1, a2, L, e, a3, f, x, a4, N, O int32
	var P, a5, a6, Q, g, a7, h, y, a8, R, S, T, a9, ba, U, i int32
	var bb, j, z, bc, V, W, X, bd, be, Y, k, bf, l, A, bg, Z int32
	var aa, ab, bh, bi, ac, n, bj, o, B, bk, ad, ae, af, bl, bm, bn int32
	var ag, p, bo, q, C, bp, ah, ai, aj, bq, br, bs, bt, bu, bv, bw int32
	var ak, r, bx, s, D, by, al, am, an, bz, bA, ao, t, bB, u, E int32
	var bC, ap, aq, ar, bD, bE, bF, as, v, bG, w, F, bH, at, au, av int32
	var bI, bJ, bK int32
	var d, aw, bL, bM, bN, ax, bO, bP, bQ, bR, bS, bT, bU, bV, G, H int64
	var ay, az, bW, bX, bY, bZ, b0, b1, aA, aB, b2, b3, b4, b5, b6, b7 int64
	var b8, b9, I, J, aC, aD, ca, cb, cc, cd, ce, cf, aE, aF, cg, ch int64
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int64
	var cy, cz, cA, cB, aG, aH, cC, cD, aI, aJ, cE, cF, cG, cH, cI, cJ int64
	var cK, cL, cM, cN, aK, cO, cP, cQ, cR, cS, cT, aL, aM, cU, cV, cW int64
	var cX, cY, cZ, aN, aO, c0, c1, aP, aQ, c2, c3, c4, c5, c6, c7, c8 int64
	var c9, aR, aS, da, db, dc, dd, aT int64
	var de, aU, aV, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, aW float64
	var aX, dr, ds, dt, du, dv, dw float64
	aY = m.G0
	b = aY - 2912
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aZ-(b+864)) < 131073 {
		goto d
	}
	Fn8678(m, b+864)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	K = c + l1
	de = *(*float64)(unsafe.Add(a, uint32(K)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = de
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(K)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	bL = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	bM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bN
	Fn9870(m, b+752, b+672, b+656, b+640)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(ax+-1) {
		goto p
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aV = float64(0)
	if base.F64_gt(aU, aV)|base.F64_lt(aU, aV) != 1 {
		goto b
	}
e:
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b5
	U = 0
	dj = *(*float64)(unsafe.Add(a, uint32(l3)))
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if b6 == 7 {
		goto q
	}
	i = U
r:
	if i == 0 {
		j = U
		goto s
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bb
s:
	if j == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[45])))
	if int32(uint32(z)>>16) != j {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	V = c + bc
	W = z & 65535
	X = W << 3
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b7
	dk = *(*float64)(unsafe.Add(a, uint32(V+X+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = dk
t:
	I = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = I
	aC = 4681374714663272448
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aC
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = J
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aC
	Fn9870(m, b+720, b+480, b+464, b+448)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Y = 0
	dl = *(*float64)(unsafe.Add(a, uint32(l3)))
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cc == 7 {
		goto u
	}
	k = Y
v:
	if k == 0 {
		l = Y
		goto w
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bf
w:
	if l == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[46])))
	if int32(uint32(A)>>16) != l {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	Z = c + bg
	aa = A & 65535
	ab = aa << 3
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cd
	dm = *(*float64)(unsafe.Add(a, uint32(Z+ab+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = dm
x:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ch
	Fn9881(m, b+720, b+416, b+400)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ac = 0
	dn = *(*float64)(unsafe.Add(a, uint32(l3)))
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ci == 7 {
		goto y
	}
	n = ac
z:
	if n == 0 {
		o = ac
		goto A
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bj
A:
	if o == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[47])))
	if int32(uint32(B)>>16) != o {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ad = c + bk
	ae = B & 65535
	af = ae << 3
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cj
	do = *(*float64)(unsafe.Add(a, uint32(ad+af+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = do
B:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cp
	Fn10157(m, b+800, b+368, 111736, 3923808)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	cu = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cs
	Fn9870(m, b+720, b+352, b+336, b+320)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cx
	ag = 0
	dp = *(*float64)(unsafe.Add(a, uint32(l3)))
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cy == 7 {
		goto C
	}
	p = ag
D:
	if p == 0 {
		q = ag
		goto E
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bo
E:
	if q == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[48])))
	if int32(uint32(C)>>16) != q {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ah = c + bp
	ai = C & 65535
	aj = ai << 3
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cz
	dq = *(*float64)(unsafe.Add(a, uint32(ah+aj+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = dq
F:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aG
	cC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cD
	Fn10157(m, b+720, b+288, 111736, 3923952)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aI
	Fn10157(m, b+784, b+272, 127912, 3924024)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cF
	Fn10157(m, b+768, b+256, 127912, 3924096)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	cK = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cI
	Fn9870(m, b+720, b+240, b+224, b+208)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cN
	Fn10157(m, b+848, b+192, 135528, 3924168)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(aK+-1) {
		goto G
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+848))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) == 1 {
		goto j
	}
c:
	as = 0
	dv = *(*float64)(unsafe.Add(a, uint32(l3)))
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if c6 == 7 {
		goto H
	}
	v = as
I:
	if v == 0 {
		w = as
		goto J
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = bG
J:
	if w == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[49])))
	if int32(uint32(F)>>16) != w {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	at = c + bH
	au = F & 65535
	av = au << 3
	c7 = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c7
	dw = *(*float64)(unsafe.Add(a, uint32(at+av+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = dw
K:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	da = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = da
	db = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = db
	Fn9881(m, b+720, b+16, b)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bK == 0 {
		goto L
	}
	dc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dd
M:
	m.G0 = b + 2912
	return
a:
	return
b:
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bR
	L = 0
	df = *(*float64)(unsafe.Add(a, uint32(l3)))
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bS == 7 {
		goto N
	}
	e = L
O:
	if e == 0 {
		f = L
		goto P
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = a3
P:
	if f == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[50])))
	if int32(uint32(x)>>16) != f {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	N = c + a4
	O = x & 65535
	P = O << 3
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bT
	dg = *(*float64)(unsafe.Add(a, uint32(N+P+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = dg
Q:
	G = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = G
	ay = 4683893146046693376
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ay
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = H
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ay
	Fn9870(m, b+720, b+592, b+576, b+560)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Q = 0
	dh = *(*float64)(unsafe.Add(a, uint32(l3)))
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bY == 7 {
		goto R
	}
	g = Q
S:
	if g == 0 {
		h = Q
		goto T
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = a7
T:
	if h == 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[51])))
	if int32(uint32(y)>>16) != h {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	R = c + a8
	S = y & 65535
	T = S << 3
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bZ
	di = *(*float64)(unsafe.Add(a, uint32(R+T+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = di
U:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aA
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b3
	Fn9881(m, b+720, b+528, b+512)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto e
p:
	if ax == 0 {
		goto b
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bP
	a2 = Fn10003(m, b+624)
	a = m.M
	if a2 != 0 {
		goto e
	}
	goto b
N:
	e = base.I32_trunc_sat_f64_u(df)
	goto O
l:
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bV
	Fn9162(m, b+720, b+608, 444072, 3923448)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto Q
R:
	g = base.I32_trunc_sat_f64_u(dh)
	goto S
m:
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b1
	Fn9162(m, b+720, b+544, 444040, 3923520)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto U
q:
	i = base.I32_trunc_sat_f64_u(dj)
	goto r
f:
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b9
	Fn9162(m, b+720, b+496, 444072, 3923592)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto t
u:
	k = base.I32_trunc_sat_f64_u(dl)
	goto v
g:
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cf
	Fn9162(m, b+720, b+432, 444040, 3923664)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto x
y:
	n = base.I32_trunc_sat_f64_u(dn)
	goto z
h:
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cl
	Fn9162(m, b+720, b+384, 443768, 3923736)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto B
C:
	p = base.I32_trunc_sat_f64_u(dp)
	goto D
i:
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cB
	Fn9162(m, b+720, b+304, 443768, 3923880)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto F
j:
	ak = 0
	dr = *(*float64)(unsafe.Add(a, uint32(l3)))
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cQ == 7 {
		goto V
	}
	r = ak
W:
	if r == 0 {
		s = ak
		goto X
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bx
X:
	if s == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[52])))
	if int32(uint32(D)>>16) != s {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	al = c + by
	am = D & 65535
	an = am << 3
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cR
	ds = *(*float64)(unsafe.Add(a, uint32(al+an+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = ds
Y:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cV
	Fn9881(m, b+720, b+144, b+128)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ao = 0
	dt = *(*float64)(unsafe.Add(a, uint32(l3)))
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cW == 7 {
		goto Z
	}
	t = ao
aa:
	if t == 0 {
		u = ao
		goto ab
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bB
ab:
	if u == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[53])))
	if int32(uint32(E)>>16) != u {
		goto o
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ap = c + bC
	aq = E & 65535
	ar = aq << 3
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cX
	du = *(*float64)(unsafe.Add(a, uint32(ap+ar+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = du
ac:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aN
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c1
	Fn10157(m, b+720, b+96, 135528, 3924384)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aQ
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c4
	Fn9870(m, b+720, b+80, b+64, b+48)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto c
G:
	if aK == 0 {
		goto c
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cP
	bw = Fn10003(m, b+176)
	a = m.M
	if bw == 0 {
		goto c
	}
	goto j
V:
	r = base.I32_trunc_sat_f64_u(dr)
	goto W
n:
	cS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cT
	Fn9162(m, b+720, b+160, 444040, 3924240)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto Y
Z:
	t = base.I32_trunc_sat_f64_u(dt)
	goto aa
o:
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cZ
	Fn9162(m, b+720, b+112, 443768, 3924312)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto ac
H:
	v = base.I32_trunc_sat_f64_u(dv)
	goto I
k:
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c9
	Fn9162(m, b+720, b+32, 268064, 3924456)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto K
L:
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
	goto M
}
func Fn8311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var am, b, an, ao, ap, aq, ar, as, d, f, y, t, e, z, at, au int32
	var A, av, u, aw, ax, ay, B, az, aA, C, g, aB, D, aC, aD, aE int32
	var aF, aG, aH, j, E, k, aI, l, v, aJ, F, G, H, aK, aL, aM int32
	var aN, aO, n, aP, I, aQ, aR, aS, aT, aU, o, aV, J, aW, aX, aY int32
	var aZ int32
	var c, K, L, N, a0, a1, O, P, a2, a3, a4, a5, h, a6, a7, a8 int64
	var a9, i, Q, R, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, S int64
	var bl, bm, bn, bo, bp, bq, T, br, bs, bt, bu, bv, bw, bx, U, V int64
	var by, W, bz, bA, bB, bC, bD, bE, bF, bG, bH, X, Y, bI, bJ, bK int64
	var bL, bM, bN, Z, aa, w, ab, bO, bP, bQ, bR, bS, bT, ac, bU, p int64
	var bV, bW, bX, bY, bZ, b0, ad, b1, b2, b3, q, b4, b5, b6, b7, b8 int64
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, r, ck, cl, cm, cn int64
	var co, cp, cq, cr, ae, cs, ct, cu, s, cv, cw, cx, cy, cz, cA, af int64
	var ag, cB, cC, cD, cE, cF, cG int64
	var cH, ah, cI, ai, aj, cJ, cK, cL, cM, cN, cO, x, ak, al, cP, cQ float64
	var cR, cS, cT, cU, cV float64
	am = m.G0
	b = am - 3312
	m.G0 = b
	if 33030144 <= uint32(b+1264) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(an-(b+1264)) < 131073 {
		goto h
	}
	Fn8678(m, b+1264)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
h:
	c = 0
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
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = K
	L = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = L
	N = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	Fn9121(m, b+1248, b+800, b+784, b+768)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a1
	Fn10157(m, l0, b+752, 622760, 5913600)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = O
	cH = *(*float64)(unsafe.Add(a, uint32(l0)))
	P = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if P == 72 {
		goto m
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a3
	Fn9115(m, b+1232, b+736)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a5
	Fn10116(m, b+720)
	a = m.M
m:
	as = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	f = d + l1
	y = base.I32_trunc_sat_f64_u(cH)
	t = d + y
	ah = base.F64_convert_i32_u(l1)
	e = as
i:
	if P != 72 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	if z <= e {
		goto b
	}
	if uint32(z) <= uint32(e) {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(at) <= uint32(e) {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+au+e<<3)))
	if h == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(h) {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = h
d:
	V = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = V
	by = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = by
	if base.I32_wrap_i64(V) != 0 {
		goto p
	}
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(y)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = W
	bz = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bz
	Fn9424(m, b+1200, b+560, e)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
p:
	j = e + 1
e:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bD
	E = 0
	cN = *(*float64)(unsafe.Add(a, uint32(l2)))
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bE == 7 {
		goto q
	}
	k = E
r:
	if k == 0 {
		l = E
		goto s
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = aI
s:
	if l == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+5913672+l<<2&28)))
	if int32(uint32(v)>>16) != l {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	F = d + aJ
	G = v & 65535
	H = G << 3
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bF
	cO = *(*float64)(unsafe.Add(a, uint32(F+H+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = cO
t:
	X = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Y
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bN
	Fn9876(m, b+976, b+528, b+512, b+496, b+480)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aa
	w = *(*int64)(unsafe.Add(a, uint32(b)+984))
	x = *(*float64)(unsafe.Add(a, uint32(b)+976))
	Fn8778(m, b+928, b+464)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if 1 < uint64(ab+-1) {
		goto u
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+928))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto k
	}
l:
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ci
	cT = *(*float64)(unsafe.Add(a, uint32(f)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = cT
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cj
	cU = *(*float64)(unsafe.Add(a, uint32(f)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = cU
	Fn9120(m, b+1136, 2)
	a = m.M
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cp
	Fn9876(m, b+1120, b+192, b+176, b+160, b+144)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = x
	Fn9120(m, b+976, 2)
	a = m.M
	cq = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cr
	cV = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	o = d + base.I32_trunc_sat_f64_u(cV)
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = x
	aV = 1
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aV)
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	if J != 0 {
		goto v
	}
	aW = Fn10115(m, 871672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(aW)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cu
	Fn9394(m, b+976, b+128, 2584320, b+112)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
w:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = s
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cA
	Fn9876(m, b+976, b+96, b+80, b+64, b+48)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ag
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cE
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn8759(m, b+976, b+32, b+16, b)
	a = m.M
	aZ = m.ExcPending
	if aZ == 0 {
		cF = *(*int64)(unsafe.Add(a, uint32(b)+984))
		*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cF
		cG = *(*int64)(unsafe.Add(a, uint32(b)+976))
		*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cG
		e = j
		goto i
	}
a:
	return
c:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = U
	goto d
b:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if bc != 0 {
		goto x
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	if base.I32_trunc_sat_f64_u(cJ) == 0 {
		goto y
	}
x:
	Fn10117(m)
	a = m.M
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = be
	Fn9116(m, b+976, b+672)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
y:
	bf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
	cK = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	C = 3
	Fn9120(m, b+976, C)
	a = m.M
	bi = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bj
	cL = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	g = d + base.I32_trunc_sat_f64_u(cL)
	aB = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aB)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4688649221031591936
	cM = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = cM
	bk = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bk)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(bh)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = cK
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	if D != 0 {
		goto z
	}
	aC = Fn10115(m, 871696)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(aC)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = S
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bn
	Fn9394(m, b+976, b+656, 2584392, b+640)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
A:
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bp
	Fn10157(m, b+976, b+624, 623648, 5913816)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	T = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = T
	br = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bt
	Fn9887(m, b+976, b+608, b+592)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bv
	Fn10157(m, b+976, b+576, 183536, 5913888)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
	m.G0 = b + 3312
	return
n:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a7
	Fn9207(m, b+976, b+704)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = a9
	cI = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	u = d + base.I32_trunc_sat_f64_u(cI)
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(aw) < 3 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(ax) <= 2 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+ay)+16))
	if i == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(i) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = i
g:
	R = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(R+-1) {
		goto C
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) != 1 {
		j = e
		goto e
	}
	goto b
o:
	if h&4398046511104 != 0 {
		A = b + 976
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
f:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = Q
	goto g
B:
	if i&4398046511104 != 0 {
		B = b + 944
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto g
C:
	if R == 0 {
		j = e
		goto e
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bb
	az = Fn10003(m, b+688)
	a = m.M
	if az == 0 {
		j = e
		goto e
	}
	goto b
z:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(D)
	goto A
q:
	k = base.I32_trunc_sat_f64_u(cN)
	goto r
j:
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bH
	Fn9162(m, b+976, b+544, 871456, 5913672)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto t
k:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bR
	Fn10157(m, b+976, b+432, 3128, 5913744)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+976))
	bS = *(*int64)(unsafe.Add(a, uint32(b)+984))
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1600)))
	cQ = *(*float64)(unsafe.Add(a, uint32(f)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = cQ
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = ah
	ac = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bS
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = cP
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bU
	cR = *(*float64)(unsafe.Add(a, uint32(f)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cR
	Fn9120(m, b+1088, 2)
	a = m.M
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b0
	Fn9876(m, b+1072, b+416, b+400, b+384, b+368)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn9120(m, b+1056, 2)
	a = m.M
	cS = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	n = d + base.I32_trunc_sat_f64_u(cS)
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = x
	aP = 1
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aP)
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	if I != 0 {
		goto D
	}
	aQ = Fn10115(m, 871648)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(aQ)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ad
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b3
	Fn9394(m, b+976, b+352, 2584248, b+336)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
E:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = q
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b9
	Fn9876(m, b+1040, b+320, b+304, b+288, b+272)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ch
	Fn9876(m, b+1184, b+256, b+240, b+224, b+208)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	e = j
	goto i
u:
	if ab == 0 {
		goto l
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bP
	aM = Fn10003(m, b+448)
	a = m.M
	if aM == 0 {
		goto l
	}
	goto k
D:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(I)
	goto E
v:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(J)
	goto w
}
func Fn9054(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, bu, bv, aq, bw, bx, by, n, ar, bz, bA, bB, as, X, bC, bD int64
	var bE, at, bF, bG, bH, bI, bJ, bK, bL, bM, bN, au, bO, bP, bQ, av int64
	var bR, bS, bT, bU, bV, aw, Y, ax, bW, bX, bY, bZ, b0, b1, Z, o int64
	var ay, b2, b3, b4, b5, s, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int64
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, az, ct, cu int64
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, aA, cJ int64
	var cK, cL, cM, cN, cO, cP, cQ, cR int64
	var cS, b, aB, cT, aC, aa, cU, c, d, cV, cW, cX, cY, aD, h, e int32
	var aE, t, ab, cZ, c0, c1, c2, aF, c3, aG, C, w, aH, c4, D, E int32
	var ac, aI, aJ, aK, aL, ad, c5, c6, aM, aN, c7, aO, x, c8, c9, aP int32
	var aQ, F, y, aR, da, G, H, ae, aS, aT, aU, aV, af, db, dc, aW int32
	var aX, aY, aZ, u, ag, dd, de, df, a0, dg, z, ah, dh, a1, I, di int32
	var dj, dk, a2, J, A, a3, dl, K, a4, dm, L, ai, a5, a6, a7, a8 int32
	var N, dn, a9, ba, do, dp, bb, O, dq, dr, ds, bc, P, B, bd, dt int32
	var Q, be, du, R, aj, bf, bg, bh, bi, S, dv, bj, bk, dw, bl, ak int32
	var g, f, dx, bm, dy, T, i, al, bn, dz, U, j, am, an, dA, dB float64
	var v, dC, dD, dE, p, dF, V, k, bo, ao, bp, dG, dH, dI, q, dJ float64
	var W, l, bq, ap, br, bs, bt float64
	_, _, _ = cV, cW, cY
	r = 0
	cS = m.G0
	b = cS - 672
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = r
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bv
	aB = Fn9099(m, b+448)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	aC = aB + -1
	if aB == -2147483648 {
		goto L
	}
	aa = aC
M:
	if aa < 1 {
		goto m
	}
	cU = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cV = base.B2i32(80 < d)
	cW = base.B2i32(d == 67)
	cX = base.B2i32(d == 72)
	cY = base.B2i32(d == 81)
	aD = base.B2i32(d == 195)
	h = aC
	g = base.F64_convert_i32_u(aa)
	f = float64(0)
	e = cU
N:
	if 80 < d {
		goto O
	}
	if d == 67 {
		goto n
	}
	if cX == 0 {
		goto o
	}
	if -1 < e {
		t = e
		goto P
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto Q
	}
	aE = 0
R:
	t = aE
P:
	if 2147483646 < uint32(t) {
		goto p
	}
	if base.F64_ne(f, base.F64_convert_i32_u(t)) != 0 {
		goto p
	}
	dx = *(*float64)(unsafe.Add(a, uint32(l1)))
	ab = c + base.I32_trunc_sat_f64_u(dx)
	cZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(cZ) <= uint32(t) {
		goto q
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if uint32(t) < uint32(c0) {
		goto S
	}
q:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ax
h:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bX
T:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = f
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b1
	aW = e + 1
	if aW < e {
		goto U
	}
	aX = aW
V:
	aY = aX
W:
	if -1 < h {
		u = h
		goto X
	}
	if base.F64_gt(g, float64(0)) != 0 {
		goto Y
	}
	aZ = 0
Z:
	u = aZ
X:
	if 2147483646 < uint32(u) {
		goto r
	}
	if base.F64_ne(g, base.F64_convert_i32_u(u)) != 0 {
		goto r
	}
	an = float64(0)
	Z = 0
	dA = *(*float64)(unsafe.Add(a, uint32(l1)))
	ag = c + base.I32_trunc_sat_f64_u(dA)
	dd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(dd) <= uint32(u) {
		s = Z
		v = an
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(de) <= uint32(u) {
		s = Z
		v = an
		goto c
	}
	df = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	o = *(*int64)(unsafe.Add(a, uint32(c+df+u<<3)))
	if o == 0 {
		s = Z
		v = an
		goto c
	}
	if 18444492273895866367 < uint64(o) {
		goto aa
	}
	s = 1
	v = base.F64_reinterpret_i64(o)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = v
	z = aY
i:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if ah == 72 {
		goto ab
	}
	if ah == 81 {
		goto ac
	}
	if ah != 0 {
		goto ad
	}
	Fn10017(m, 42, 66888)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cR
	m.G0 = b + 672
	return
a:
	return
L:
	aa = -2147483648
	goto M
s:
	if -1 < h {
		F = h
		goto ae
	}
	if base.F64_gt(g, float64(0)) != 0 {
		goto af
	}
	aQ = 0
ag:
	F = aQ
ae:
	bn = float64(0)
	aw = 0
	if base.F64_ne(g, base.F64_convert_i32_u(F)) != 0 {
		Y = aw
		am = bn
		goto t
	}
	dz = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = c + base.I32_trunc_sat_f64_u(dz)
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if aR != -1 {
		af = aR
		goto u
	}
	U = float64(0)
	da = *(*int32)(unsafe.Add(a, uint32(y)+4))
	G = *(*int32)(unsafe.Add(a, uint32(y)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c+(da-G)+-4)))
	if H < 0 {
		j = U
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if -1 < ae {
		goto ah
	}
	if H < G {
		j = U
		goto d
	}
	aS = H - G
	if 0 <= aS {
		aT = aS
		goto v
	}
	j = U
d:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto w
	}
	af = base.I32_trunc_sat_f64_s(j)
u:
	if uint32(af) <= uint32(F) {
		Y = aw
		am = bn
		goto t
	}
	db = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(c+db+F)+4)))
	Y = 1
	am = base.F64_convert_i32_u(dc)
t:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = am
	z = aP
	goto i
x:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = f
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bN
	aO = e + 1
	if aO < e {
		goto ai
	}
	x = aO
aj:
	if 80 < d {
		goto ak
	}
	if d == 67 {
		goto y
	}
	if d == 72 {
		aY = x
		goto W
	}
al:
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = av
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = g
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	bT = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bR
	Fn9290(m, b+592, b+272, b+256)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bV
	z = x
	goto i
o:
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = at
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = f
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	bH = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bF
	Fn9290(m, b+592, b+368, b+352)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bJ
	goto x
am:
	if -1 < e {
		C = e
		goto an
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto ao
	}
	aG = 0
ap:
	C = aG
an:
	as = 0
	bm = float64(0)
	if base.F64_ne(f, base.F64_convert_i32_u(C)) != 0 {
		X = as
		al = bm
		goto z
	}
	dy = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = c + base.I32_trunc_sat_f64_u(dy)
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if aH != -1 {
		ad = aH
		goto A
	}
	T = float64(0)
	c4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	D = *(*int32)(unsafe.Add(a, uint32(w)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c+(c4-D)+-4)))
	if E < 0 {
		i = T
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if -1 < ac {
		goto aq
	}
	if E < D {
		i = T
		goto e
	}
	aI = E - D
	if 0 <= aI {
		aJ = aI
		goto B
	}
	i = T
e:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto C
	}
	ad = base.I32_trunc_sat_f64_s(i)
A:
	if uint32(ad) <= uint32(C) {
		X = as
		al = bm
		goto z
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+c5+C)+4)))
	X = 1
	al = base.F64_convert_i32_u(c6)
z:
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = X
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bE
	aM = e + 1
	if aM < e {
		goto ar
	}
	aN = aM
as:
	aP = aN
	goto s
p:
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = f
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ar
	Fn9290(m, b+624, b+400, b+384)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto T
S:
	c2 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	n = *(*int64)(unsafe.Add(a, uint32(c+c2+t<<3)))
	if n == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(n) {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = n
	goto h
n:
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = f
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aq
	Fn9060(m, b+640, b+432, b+416)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto x
O:
	if d == 81 {
		goto am
	}
	if aD == 0 {
		goto o
	}
	goto n
Q:
	aE = -1
	goto R
at:
	if n&4398046511104 != 0 {
		aF = b + 592
		*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto h
ao:
	aG = -1
	goto ap
B:
	i = base.F64_convert_i32_u(aJ)
	goto e
aq:
	if E < ac+D {
		i = T
		goto e
	}
	aJ = ac
	goto B
C:
	if base.F64_lt(i, float64(0)) != 0 {
		goto au
	}
	aK = 2147483647
av:
	if base.F64_ne(i, i) != 0 {
		goto aw
	}
	aL = aK
ax:
	ad = aL
	goto A
au:
	aK = -2147483648
	goto av
aw:
	aL = 0
	goto ax
ar:
	aN = 2147483647
	goto as
ai:
	x = 2147483647
	goto aj
y:
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = g
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = au
	Fn9060(m, b+608, b+336, b+320)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	z = x
	goto i
ak:
	if d == 81 {
		aP = x
		goto s
	}
	if aD == 0 {
		goto al
	}
	goto y
af:
	aQ = -1
	goto ag
v:
	j = base.F64_convert_i32_u(aT)
	goto d
ah:
	if H < ae+G {
		j = U
		goto d
	}
	aT = ae
	goto v
w:
	if base.F64_lt(j, float64(0)) != 0 {
		goto ay
	}
	aU = 2147483647
az:
	if base.F64_ne(j, j) != 0 {
		goto aA
	}
	aV = aU
aB:
	af = aV
	goto u
ay:
	aU = -2147483648
	goto az
aA:
	aV = 0
	goto aB
U:
	aX = 2147483647
	goto V
Y:
	aZ = -1
	goto Z
D:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	dB = *(*float64)(unsafe.Add(a, uint32(b)+592))
	s = b5
	v = dB
	goto c
r:
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = g
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b2
	Fn9290(m, b+592, b+304, b+288)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto D
aa:
	if o&4398046511104 != 0 {
		a0 = b + 592
		*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto D
	}
	s = int64(uint64(o)>>43) & 255
	v = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto c
b:
	if d == 72 {
		goto aC
	}
	if d == 81 {
		goto aD
	}
	if d != 0 {
		goto aE
	}
	Fn10017(m, 42, 66888)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = co
	Fn9292(m, b+592, b+160, b+144, b+128)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto b
ac:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if ce != 1 {
		goto aF
	}
	dD = *(*float64)(unsafe.Add(a, uint32(b)+608))
	p = dD
aG:
	if -1 < e {
		J = e
		goto aH
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto aI
	}
	a2 = 0
aJ:
	J = a2
aH:
	if base.F64_ne(f, base.F64_convert_i32_u(J)) != 0 {
		goto b
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+640))
	A = c + base.I32_trunc_sat_f64_u(dF)
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if a3 != -1 {
		N = a3
		goto j
	}
	dl = *(*int32)(unsafe.Add(a, uint32(A)+4))
	K = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a4 = dl - K + c
	dm = *(*int32)(unsafe.Add(a, uint32(a4)))
	if dm&2147483647 == 2147483646 {
		N = 0
		goto j
	}
	V = float64(0)
	L = *(*int32)(unsafe.Add(a, uint32(a4+-4)))
	if L < 0 {
		k = V
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if -1 < ai {
		goto aK
	}
	if L < K {
		k = V
		goto f
	}
	a5 = L - K
	if 0 <= a5 {
		a6 = a5
		goto E
	}
	k = V
f:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto F
	}
	N = base.I32_trunc_sat_f64_s(k)
j:
	if uint32(N) <= uint32(J) {
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto aL
	}
	ba = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
aM:
	*(*uint8)(unsafe.Add(a, uint32(c+dn+J)+4)) = uint8(ba)
	goto b
ab:
	dC = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if -1 < e {
		I = e
		goto aN
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto aO
	}
	a1 = 0
aP:
	I = a1
aN:
	if 2147483646 < uint32(I) {
		goto G
	}
	if base.F64_ne(f, base.F64_convert_i32_u(I)) != 0 {
		goto G
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b7
	Fn10112(m, base.I32_trunc_sat_f64_u(dC), I, b+176)
	a = m.M
	goto b
aO:
	a1 = -1
	goto aP
G:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cd
	Fn9292(m, b+592, b+224, b+208, b+192)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto b
aF:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if dj != 1 {
		goto aQ
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cg
aR:
	dE = *(*float64)(unsafe.Add(a, uint32(b)+592))
	p = dE
	goto aG
aQ:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ci
	Fn9062(m, b+592, b+240)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto aR
aI:
	a2 = -1
	goto aJ
E:
	k = base.F64_convert_i32_u(a6)
	goto f
aK:
	if L < ai+K {
		k = V
		goto f
	}
	a6 = ai
	goto E
F:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aS
	}
	a7 = 2147483647
aT:
	if base.F64_ne(k, k) != 0 {
		goto aU
	}
	a8 = a7
aV:
	N = a8
	goto j
aS:
	a7 = -2147483648
	goto aT
aU:
	a8 = 0
	goto aV
aL:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		a9 = 0
		goto aW
	}
	bo = float64(4.294967296e+09)
	ao = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), bo)), p)
	if base.F64_lt(ao, float64(0)) != 0 {
		goto aX
	}
	bp = ao
aY:
	a9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bp))
aW:
	ba = a9
	goto aM
aX:
	bp = base.F64_add(ao, bo)
	goto aY
k:
	bl = -2147483648
	if h == bl {
		goto aZ
	}
	ak = h + -1
a0:
	bs = base.F64_convert_i32_s(ak)
	bt = base.F64_convert_i32_s(z)
	if base.F64_gt(bs, bt) != 0 {
		h = ak
		g = bs
		f = bt
		e = z
		goto N
	}
	goto m
aE:
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = g
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cK = *(*int64)(unsafe.Add(a, uint32(l1)))
	cL = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	cM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cJ
	Fn9292(m, b+592, b+32, b+16, b)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cP
	goto k
aD:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if cC != 1 {
		goto a1
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+656))
	q = dH
a2:
	if -1 < h {
		P = h
		goto a3
	}
	if base.F64_gt(g, float64(0)) != 0 {
		goto a4
	}
	bc = 0
a5:
	P = bc
a3:
	if base.F64_ne(g, base.F64_convert_i32_u(P)) != 0 {
		goto H
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	B = c + base.I32_trunc_sat_f64_u(dJ)
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if bd != -1 {
		S = bd
		goto l
	}
	dt = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)+8))
	be = dt - Q + c
	du = *(*int32)(unsafe.Add(a, uint32(be)))
	if du&2147483647 == 2147483646 {
		S = 0
		goto l
	}
	W = float64(0)
	R = *(*int32)(unsafe.Add(a, uint32(be+-4)))
	if R < 0 {
		l = W
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if -1 < aj {
		goto a6
	}
	if R < Q {
		l = W
		goto g
	}
	bf = R - Q
	if 0 <= bf {
		bg = bf
		goto I
	}
	l = W
g:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto J
	}
	S = base.I32_trunc_sat_f64_s(l)
l:
	if uint32(S) <= uint32(P) {
		goto H
	}
	dv = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto a7
	}
	bk = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
a8:
	*(*uint8)(unsafe.Add(a, uint32(c+dv+P)+4)) = uint8(bk)
H:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cI
	goto k
aC:
	dG = *(*float64)(unsafe.Add(a, uint32(l1)))
	if -1 < h {
		O = h
		goto a9
	}
	if base.F64_gt(g, float64(0)) != 0 {
		goto ba
	}
	bb = 0
bb:
	O = bb
a9:
	if 2147483646 < uint32(O) {
		goto K
	}
	if base.F64_ne(g, base.F64_convert_i32_u(O)) != 0 {
		goto K
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cq
	Fn10112(m, base.I32_trunc_sat_f64_u(dG), O, b+48)
	a = m.M
	cr = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cs
bc:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cB
	goto k
ba:
	bb = -1
	goto bb
K:
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = g
	ct = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cu = *(*int64)(unsafe.Add(a, uint32(l1)))
	cv = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	cw = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ct
	Fn9292(m, b+592, b+96, b+80, b+64)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cz
	goto bc
a1:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if dr != 1 {
		goto bd
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cE
be:
	dI = *(*float64)(unsafe.Add(a, uint32(b)+592))
	q = dI
	goto a2
bd:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cG
	Fn9062(m, b+592, b+112)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto be
a4:
	bc = -1
	goto a5
I:
	l = base.F64_convert_i32_u(bg)
	goto g
a6:
	if R < aj+Q {
		l = W
		goto g
	}
	bg = aj
	goto I
J:
	if base.F64_lt(l, float64(0)) != 0 {
		goto bf
	}
	bh = 2147483647
bg:
	if base.F64_ne(l, l) != 0 {
		goto bh
	}
	bi = bh
bi:
	S = bi
	goto l
bf:
	bh = -2147483648
	goto bg
bh:
	bi = 0
	goto bi
a7:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		bj = 0
		goto bj
	}
	bq = float64(4.294967296e+09)
	ap = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), bq)), q)
	if base.F64_lt(ap, float64(0)) != 0 {
		goto bk
	}
	br = ap
bl:
	bj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(br))
bj:
	bk = bj
	goto a8
bk:
	br = base.F64_add(ap, bq)
	goto bl
aZ:
	ak = bl
	goto a0
}
