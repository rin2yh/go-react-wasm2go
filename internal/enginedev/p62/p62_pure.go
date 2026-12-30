package p62

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p61"
	"math"
	"unsafe"
)

func Fn234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var al, b, am, an, ao, ap, aq, i, ar, as, j, d, at, au, av, f int32
	var aw, ax, ay, az, g, aA, aB, r, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ int32
	var c, s, aR, aS, t, u, v, w, aT, aU, x, aV, aW, y, z, aX int64
	var aY, aZ, a0, A, B, a1, a2, C, a3, a4, a5, D, a6, a7, E, F int64
	var G, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, H, I, bj, bk int64
	var bl, bm, bn, bo, bp, J, bq, br, bs, bt, bu, bv, bw, bx, by, bz int64
	var bA, bB, bC, K, h, L, N, O, P, bD, bE, Q, R, S, T, bF int64
	var bG, bH, bI, bJ, bK, bL, bM, U, bN, bO, bP, bQ, k, l, V, W int64
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, n, o, X, Y, b1, b2 int64
	var b3, b4, b5, b6, b7, b8 int64
	var Z, aa, ab, ac, b9, p, ca, q, ad, cb, ae, af, ag, cc, cd, ah float64
	var ai, aj, ak, e float64
	al = m.G0
	b = al - 3216
	m.G0 = b
	if 33030144 <= uint32(b+1168) {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(am-(b+1168)) < 131073 {
		goto i
	}
	Fn1427(m, b+1168)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
i:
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
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(s+-1) {
		goto p
	}
	Z = *(*float64)(unsafe.Add(a, uint32(l4)))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) != 1 {
		goto c
	}
	e = float64(1)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 3216
	return
a:
	return
c:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = t
	u = 4684393973593145344
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = u
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = v
	w = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = t
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aT
	Fn997(m, b+1040, l1, b+784, b+768, b+752)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(x+-1) {
		goto q
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) != 1 {
		goto d
	}
	e = float64(1)
	goto b
p:
	if s == 0 {
		goto c
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aS
	ao = Fn3680(m, b+800)
	a = m.M
	if ao == 0 {
		goto c
	}
	e = float64(1)
	goto b
d:
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 6 {
		goto e
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(b9) == 0) != 0 {
		goto e
	}
	if i|128 == 195 {
		goto e
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = y
	z = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = z
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = y
	Fn1765(m, b+1152, b+720, b+704)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
r:
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = A
	B = 4684394523348959232
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = A
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a2
	Fn1710(m, l4, b+688, b+672)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 37
	p = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = p
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	d = j + l1
	C = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1824)))
	ca = *(*float64)(unsafe.Add(a, uint32(d)+1816))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = C
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a5
	Fn2471(m, b+960, b+656, b+640)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(D+-1) {
		goto s
	}
	q = float64(0)
	ad = *(*float64)(unsafe.Add(a, uint32(b)+960))
	if base.F64_gt(ad, q)|base.F64_lt(ad, q) != 1 {
		goto f
	}
	e = q
	goto b
q:
	if x == 0 {
		goto d
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aW
	aq = Fn3680(m, b+736)
	a = m.M
	if aq == 0 {
		goto d
	}
	e = float64(1)
	goto b
e:
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = a0
	goto r
g:
	e = float64(0)
	goto b
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = p
	E = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1824)))
	cb = *(*float64)(unsafe.Add(a, uint32(d)+1816))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = cb
	F = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = F
	G = 2
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = E
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ba = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a9
	Fn2466(m, b+928, b+608, b+592, b+576)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = p
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+928)))
	ae = *(*float64)(unsafe.Add(a, uint32(d)+920))
	*(*float64)(unsafe.Add(a, uint32(l4))) = ae
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = base.I64_extend_i32_u(f) & 255
	if 1 < uint32((f+-1)&255) {
		goto t
	}
	af = *(*float64)(unsafe.Add(a, uint32(l4)))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) == 1 {
		goto j
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = 0
u:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bi
	if f&255 != 7 {
		goto v
	}
	if base.I32_trunc_sat_f64_u(ae) == 0 {
		goto l
	}
v:
	H = 7
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = H
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = H
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bk
	ay = Fn3804(m, b+512, b+496)
	a = m.M
	if ay != 0 {
		goto l
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bo
	Fn3806(m, b+1104, b+480, 86328, 1180736)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if bp != 1 {
		goto w
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.F64_eq(cc, float64(6)) != 0 {
		goto x
	}
w:
	Fn1511(m, b+1072, 2)
	a = m.M
	cd = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	g = j + base.I32_trunc_sat_f64_u(cd)
	aA = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aA)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 0
	aB = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aB)
	r = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	if r != 0 {
		goto y
	}
	aC = Fn3774(m, 150480)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(aC)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = J
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bs
	Fn2020(m, b+928, b+464, 1065248, b+448)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
z:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bu
A:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	by = *(*int64)(unsafe.Add(a, uint32(l4)))
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bx
	Fn231(m, b+1152, l1, b+432, b+416, b+400)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
B:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(l4))) = bC
	K = 4684411290901282816
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = K
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = h
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	Fn1801(m, b+928, b+384, b+368)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = N
	Fn1927(m, b+848, b+352)
	a = m.M
	P = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(P+-1) {
		goto C
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+848))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto m
	}
n:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bM
	Fn1999(m, b+1136, b+256, b+240)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
D:
	U = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if 1 < uint64(U+-1) {
		goto E
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto h
	}
o:
	bZ = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bZ
	b0 = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b0
	Fn3806(m, b+928, b+96, 84560, 1181024)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	Fn3806(m, b+1056, b+80, 84576, 1181096)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = 4684414589436166144
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = Y
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b8
	Fn3633(m, b+928, b+64, b+48, b+32, b+16, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto g
s:
	if D == 0 {
		goto f
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a7
	au = Fn3680(m, b+624)
	a = m.M
	if au != 0 {
		goto g
	}
	goto f
j:
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bg
	Fn232(m, b+1136, b+544, b+528)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto u
t:
	if f&255 == 0 {
		goto k
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bc
	aw = Fn3680(m, b+560)
	a = m.M
	if aw == 0 {
		goto k
	}
	goto j
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = 0
	goto B
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = 0
	goto A
y:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(r)
	goto z
m:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Q
	Fn3806(m, b+1088, b+320, 135328, 1180808)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = T
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bI
	Fn2464(m, b+1136, b+304, b+288, b+272)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto D
C:
	if P == 0 {
		goto n
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bE
	aG = Fn3680(m, b+336)
	a = m.M
	if aG == 0 {
		goto n
	}
	goto m
h:
	bP = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bP
	bQ = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bQ
	Fn3806(m, b+928, b+208, 84560, 1180880)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	Fn3806(m, b+1056, b+192, 84576, 1180952)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	W = 4684411565779189760
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = W
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bY
	Fn3633(m, b+928, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto g
E:
	if U == 0 {
		goto o
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bO
	aK = Fn3680(m, b+224)
	a = m.M
	if aK == 0 {
		goto o
	}
	goto h
	goto h
}
func Fn265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var au, b, av, aw, ax, ay, s, j, n, az, c, t, aA, u, o, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, v int32
	var aR, aS, aT, aU, w, g, aV, aW, aX, aY, aZ, a0, a1, a2, x, y int32
	var z, p, k, a3, a4, a5, e, l, A, a6, q, a7, a8, a9, ba, bb int32
	var bc, bd int32
	var d, be, bf, B, bg, bh, bi, C, bj, D, f, E, F, G, H, bk int64
	var bl, bm, bn, bo, bp, bq, br, I, J, bs, bt, bu, bv, bw, bx, K int64
	var h, L, N, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, O, P, i int64
	var Q, R, S, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, r, bS, bT int64
	var bU, bV, bW, bX, bY, T, bZ, b0, U, b1, b2, V, W, X, Y, b3 int64
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, Z, aa, ch int64
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int64
	var cy, ab, ac, ad, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int64
	var cL, cM, cN, ae, af, cO, cP, ag, ah, cQ, cR, ai, aj, ak int64
	var cS, cT, cU, cV, al, am, cW, an, ao, ap, cX, aq, ar, cY, as, at float64
	au = m.G0
	b = au - 3440
	m.G0 = b
	if 33030144 <= uint32(b+1392) {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(av-(b+1392)) < 131073 {
		goto h
	}
	Fn1427(m, b+1392)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
h:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = d
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bf
	Fn3806(m, b+1360, b+1000, 204336, 1524392)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = B
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bg
	if base.I32_wrap_i64(B) != 7 {
		goto i
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	if base.I32_trunc_sat_f64_u(cS) != 0 {
		goto i
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bi
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	s = ay + l1
	cT = *(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = cT
	C = int64(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[6]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = C
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bj
	j = b + 1216
	n = b + 856
	az = m.G0
	c = az - 48
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if t == 6 {
		goto q
	}
	if t != 33 {
		goto r
	}
	aA = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	cU = *(*float64)(unsafe.Add(a, uint32(n)))
	o = u + base.I32_trunc_sat_f64_u(cU)
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if aB == aA {
		goto s
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aC != 0 {
		goto t
	}
s:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
c:
	F = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(c))) = G
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = F
	Fn1891(m, j, c)
	a = m.M
j:
	m.G0 = c + 48
	H = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(H+-1) {
		goto u
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) == 1 {
		goto k
	}
l:
	Fn3694(m, 42, 86776)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	m.G0 = b + 3440
	return
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(l1)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1120)))
	cY = *(*float64)(unsafe.Add(a, uint32(g)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = base.I64_extend_i32_u(q) & 255
	if 1 < uint32((q+-1)&255) {
		goto v
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) == 1 {
		goto n
	}
e:
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 != 32 {
		goto w
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cN
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	Fn1899(m, b+1200, b+40, b+24, b+8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
o:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cF
	goto m
f:
	x = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	y = 72
	z = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[8]))))
	p = x * 12
	k = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9])))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	if uint32(a3) <= uint32(k) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9]))) = k + z
	a4 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(a4+int32(uint32(k)>>4)))) = uint8(y)
	e = k
y:
	l = w + e
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e + 16
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cu
	Fn3768(m, e, A, b+264)
	a = m.M
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cw
	Fn3768(m, e, 1, b+248)
	a = m.M
	cx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cy
	Fn3768(m, e, 2, b+232)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 3
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+1032)) = base.F64_convert_i32_u(e)
	ac = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ac
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cB
	Fn1776(m, b+1200, b+216, b+200, b+184)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cD
	goto o
z:
	Fn3694(m, 42, 85048)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bR
	Fn2483(m, b+1200, b+600, b+584)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = r
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bS
	if 1 < uint64(r+-1) {
		goto A
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) != 1 {
		goto g
	}
	goto b
i:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bH
	Fn2481(m, b+1264, b+984, b+968)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if aQ == 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 0
	goto d
q:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	cV = *(*float64)(unsafe.Add(a, uint32(n)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+base.I32_trunc_sat_f64_u(cV))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[12]))))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(int32(uint32(aG)>>4) & 1)
	goto j
r:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto j
t:
	aD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = *(*int64)(unsafe.Add(a, uint32(u+aD)))
	if f == 0 {
		E = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = E
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = E
		goto c
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto c
	}
	if f&4398046511104 != 0 {
		Fn3675(m, c+32, f)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto c
k:
	Fn1511(m, b+1328, 4)
	a = m.M
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bn
	Fn3806(m, b+1312, b+824, 376, 1524464)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = br
	Fn1786(m, b+1200, b+808, b+792)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = -2251799813685248
	I = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = J
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = J
	Fn2513(m, b+1296, b+776, b+760, b+744, 0, b+1192)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	if aL == 0 {
		goto z
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bx
	Fn1559(m, b+1280, b+728, 204336, b+712, 1524536, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = K
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = h
	L = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = h
	N = 4679808460349505536
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h
	Fn2095(m, b+1264, b+696, b+680, b+664)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bA
	Fn2484(m, b+1200, b+648, b+632, b+616)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto d
u:
	if H == 0 {
		goto l
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bl
	aH = Fn3680(m, b+840)
	a = m.M
	if aH == 0 {
		goto l
	}
	goto k
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 2
	cW = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	v = base.I32_trunc_sat_f64_u(cW)
	if v != 0 {
		goto C
	}
	an = float64(1)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = an
	if v != 0 {
		goto d
	}
	O = 4679808460349505536
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = O
	P = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = P
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = i
	Q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = i
	Fn2095(m, b+1200, b+952, b+936, b+920)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = S
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bK
	Fn2484(m, b+1200, b+904, b+888, b+872)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bN
	goto d
C:
	an = float64(0)
	goto D
g:
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	g = w + l1
	aV = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[13]))) = uint8(aV)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[14]))) = 4607182418800017408
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bY
	Fn2492(m, b+1200, b+552, b+536)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	T = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = T
	cX = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = cX
	if T != 6 {
		goto E
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b0
	Fn1927(m, b+1080, b+408)
	a = m.M
	U = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	if 1 < uint64(U+-1) {
		goto F
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+1080))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) == 1 {
		goto p
	}
	goto f
A:
	if r == 0 {
		goto g
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bU
	aU = Fn3680(m, b+568)
	a = m.M
	if aU != 0 {
		goto b
	}
	goto g
E:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cg
	Fn3806(m, b+1232, b+520, 86128, 1696400)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Z
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aa
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cq
	Fn2507(m, b+1200, b+504, b+488, b+472, b+456, b+440, b+424)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cs
	goto m
p:
	V = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = V
	Fn3806(m, b+1248, b+376, 86128, 1525040)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	X = 7
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = X
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = Y
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cc
	Fn2507(m, b+1200, b+360, b+344, b+328, b+312, b+296, b+280)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ce
	goto o
F:
	if U == 0 {
		goto f
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b2
	aX = Fn3680(m, b+392)
	a = m.M
	if aX == 0 {
		goto f
	}
	goto p
x:
	a5 = Fn3696(m, z, y)
	a = m.M
	e = a5
	goto y
n:
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cL
	Fn251(m, b+1280, l1, b+152, b+136)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto e
v:
	if q&255 == 0 {
		goto e
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cH
	a7 = Fn3680(m, b+168)
	a = m.M
	if a7 == 0 {
		goto e
	}
	goto n
w:
	cO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cP
	Fn3806(m, b+1200, b+120, 47120, 1696472)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	Fn2469(m, b+1200, b+104, b+88, b+72, b+56)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn356(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ay, b, az, aA, p, d, u, v, h, i, w, aB, B, C, S, T int32
	var g, aC, aD, aE, aF, aG, aH, U, n, V, D, aI, aJ, aK, W, aL int32
	var aM, aN, aO, e, aP, aQ, E, aR, aS, x, aT, aU, aV, aW, X, aX int32
	var aY, aZ, a0, y, F, a1, a2, a3, G, a4, a5, a6, a7, z, H, a8 int32
	var a9, ba, bb, I, bc, J, j, k int32
	var q, l, bd, be, Y, Z, bf, bg, bh, bi, aa, ab, bj, bk, bl, bm int64
	var o, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, ac, K int64
	var bA, ad, bB, bC, ae, L, bD, bE, bF, bG, af, A, bH, bI, bJ, ag int64
	var bK, bL, r, bM, bN, bO, bP, ah, ai, bQ, bR, N, aj, bS, ak, al int64
	var bT, bU, bV, am, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, an, b6 int64
	var ao, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int64
	var cm, cn, s int64
	var f, c, co, ap, aq, ar, cp, cq, cr, O, P, cs, as, at, ct, Q float64
	var cu, au, av, aw, cv, R, cw, ax, cx, t float64
	_, _, _, _ = aB, aP, a2, a9
	ay = m.G0
	b = ay - 2848
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(az-(b+768)) < 131073 {
		goto m
	}
	Fn1427(m, b+768)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
m:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = q
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	d = p + l1
	u = d + 2880
	v = d + 2872
	h = d + 2848
	i = d + 2840
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aB = base.B2i32(w != 72)
	B = d + 2816
	C = d + 2808
	S = B
	T = C
	f = float64(0)
w:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	l = base.I64_extend_i32_u(g) & 255
	c = *(*float64)(unsafe.Add(a, uint32(T)))
	if w != 72 {
		goto x
	}
	co = *(*float64)(unsafe.Add(a, uint32(l2)))
	aC = *(*int32)(unsafe.Add(a, uint32(p+base.I32_trunc_sat_f64_u(co))))
	aq = base.F64_convert_i32_u(aC)
y:
	if base.F64_lt(f, aq) != 0 {
		goto n
	}
	s = l
	t = c
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*float64)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 2848
	return
b:
	return
z:
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2864)))
	cx = *(*float64)(unsafe.Add(a, uint32(d)+2856))
	s = cn
	t = cx
	goto d
n:
	ar = *(*float64)(unsafe.Add(a, uint32(d)+2824))
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2832)))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = ar
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ab
	if aa != ab {
		goto A
	}
	if base.F64_lt(f, ar) != 0 {
		goto o
	}
	s = l
	t = c
	goto d
B:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bi
	aE = Fn3800(m, b+560, b+544)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE != -1 {
		s = l
		t = c
		goto d
	}
	goto n
x:
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = be
	Fn2465(m, b+2832, b+576)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = ap
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = Z
	if Y != Z {
		goto B
	}
	aq = ap
	goto y
o:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = f
	if w != 72 {
		goto C
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto p
	}
	n = base.I32_trunc_sat_f64_u(f)
D:
	if 2147483646 < uint32(n) {
		goto q
	}
	if base.F64_ne(f, base.F64_convert_i32_u(n)) != 0 {
		goto q
	}
	cp = *(*float64)(unsafe.Add(a, uint32(l2)))
	V = base.I32_trunc_sat_f64_u(cp)
	D = p + V
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(aI) <= uint32(n) {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(aJ) <= uint32(n) {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(D)+4))
	o = *(*int64)(unsafe.Add(a, uint32(p+aK+n<<3)))
	if o == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(o) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = o
f:
	K = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = K
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bA
	if base.I32_wrap_i64(K) != 0 {
		ae = K
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(V)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ad
	bB = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bB
	Fn2157(m, b+720, b+400, n)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+728))
	ae = bC
F:
	cr = *(*float64)(unsafe.Add(a, uint32(b)+720))
	L = ae
	O = cr
G:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = L
	e = base.I32_wrap_i64(L)
	aP = base.B2i32(e != 33)
	if e != 33 {
		goto H
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bE
	Fn1896(m, b+688, b+384)
	a = m.M
	bF = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bG
	aQ = Fn3786(m, b+368, 26712, 6)
	a = m.M
	P = base.F64_convert_i32_s(aQ)
I:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = P
	if base.F64_eq(P, float64(0)) != 0 {
		goto r
	}
	E = base.I32_trunc_sat_f64_u(O)
	if e != 7 {
		goto J
	}
	if E == 0 {
		goto r
	}
J:
	af = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	cs = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cs
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	bH = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bJ
	Fn2464(m, b+672, b+352, b+336, b+320)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(ag+-1) {
		goto K
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+672))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) == 1 {
		goto s
	}
a:
	goto z
A:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bm
	aG = Fn3800(m, b+528, b+512)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if aG != -1 {
		s = l
		t = c
		goto d
	}
	goto o
e:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = ac
	goto f
g:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	cq = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	L = bz
	O = cq
	goto G
C:
	if w&-129 != 67 {
		goto L
	}
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bu
	Fn1679(m, b+2832, b+464, b+448)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	goto g
p:
	if base.F64_gt(f, float64(0)) != 0 {
		goto M
	}
	U = 0
N:
	n = U
	goto D
M:
	U = -1
	goto N
q:
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bq
	Fn2471(m, b+2832, b+432, b+416)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	goto g
E:
	if o&4398046511104 != 0 {
		W = b + 2832
		*(*int64)(unsafe.Add(a, uint32(W)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto f
L:
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = by
	Fn2471(m, b+2832, b+496, b+480)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	goto g
H:
	P = base.F64_convert_i32_u(base.B2i32(2 < uint32(e&-5)) & base.B2i32(e&-129 != 67))
	goto I
c:
	S = j
	T = k
	f = base.F64_add(f, float64(1))
	goto w
h:
	if e == 4 {
		goto a
	}
	if J != 0 {
		goto a
	}
	j = u
	k = v
	goto c
i:
	ax = *(*float64)(unsafe.Add(a, uint32(v)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = base.I64_extend_i32_u(I)
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = ax
	if g&127 != 67 {
		goto t
	}
	if I&127 != 67 {
		goto t
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b))) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cm
	bc = Fn3787(m, b+16, b)
	a = m.M
	J = base.B2i32(bc == 0)
	goto h
O:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ci
	bb = Fn3787(m, b+160, b+144)
	a = m.M
	if bb != 0 {
		j = h
		k = i
		goto c
	}
	goto a
r:
	if e != 33 {
		goto P
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b1
	Fn1896(m, b+592, b+128)
	a = m.M
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b3
	a4 = Fn3786(m, b+112, 26696, 8)
	a = m.M
	aw = base.F64_convert_i32_s(a4)
Q:
	if base.F64_ne(aw, float64(0)) != 0 {
		goto a
	}
	if e&-129 != 67 {
		goto j
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b5
	Fn2465(m, b+2832, b+96)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = an
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = 4632233691727265792
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ao
	if an != ao {
		goto R
	}
	cv = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_gt(cv, float64(50)) == 0 {
		goto j
	}
	goto a
s:
	if e != 72 {
		goto S
	}
	x = p + E
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if aT != 2 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if aU == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aV == 0 {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)+4))
	r = *(*int64)(unsafe.Add(a, uint32(p+aW)))
	if r == 0 {
		goto k
	}
	if uint64(r) <= 18444492273895866367 {
		goto a
	}
	if r&4398046511104 == 0 {
		goto T
	}
	X = b + 2832
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
	bM = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2840)))
	N = bM
U:
	if base.I32_wrap_i64(N) != 0 {
		am = N
		goto V
	}
k:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(E)
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	bS = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bS
	Fn2157(m, b+2832, b+208, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
u:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	am = bV
V:
	if am&4294967167 != 67 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(C)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = base.I64_extend_i32_u(y) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = Q
	F = g & 255
	if F != 1 {
		goto W
	}
	if y&255 != 1 {
		goto X
	}
	if base.F64_eq(c, Q) != 0 {
		j = h
		k = i
		goto c
	}
X:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if a1 != 1 {
		goto a
	}
	cu = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.F64_eq(c, cu) != 0 {
		j = h
		k = i
		goto c
	}
	goto a
K:
	if ag == 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bL
	aS = Fn3680(m, b+304)
	a = m.M
	if aS == 0 {
		goto a
	}
	goto s
Y:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ak
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = al
	bT = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	Fn2471(m, b+2832, b+272, b+256)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	goto u
T:
	N = int64(uint64(r)>>43) & 255
	goto U
S:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bO
	Fn2465(m, b+2832, b+288)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if bP != 1 {
		goto a
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	if base.F64_ne(ct, float64(2)) != 0 {
		goto a
	}
	if e&-129 != 67 {
		goto Y
	}
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ah
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ai
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	Fn1679(m, b+2832, b+240, b+224)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	goto u
W:
	a2 = base.B2i32(g&127 != 67)
	if g&127 != 67 {
		goto Z
	}
	if y&127 == 67 {
		goto aa
	}
Z:
	if F != y&255 {
		goto v
	}
	if base.I32_trunc_sat_f64_u(c) == base.I32_trunc_sat_f64_u(Q) {
		j = h
		k = i
		goto c
	}
v:
	au = *(*float64)(unsafe.Add(a, uint32(i)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = base.I64_extend_i32_u(G)
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = au
	if g&127 != 67 {
		goto ab
	}
	if G&127 == 67 {
		goto O
	}
ab:
	if F != G {
		goto a
	}
	if base.I32_trunc_sat_f64_u(c) == base.I32_trunc_sat_f64_u(au) {
		j = h
		k = i
		goto c
	}
	goto a
aa:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bZ
	a3 = Fn3787(m, b+192, b+176)
	a = m.M
	if a3 != 0 {
		j = h
		k = i
		goto c
	}
	goto v
P:
	if e == 6 {
		goto ac
	}
	av = float64(0)
ad:
	aw = av
	goto Q
ac:
	av = float64(1)
	goto ad
j:
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 37
	R = *(*float64)(unsafe.Add(a, uint32(C)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = base.I64_extend_i32_u(z) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = R
	H = g & 255
	if H != 1 {
		goto ae
	}
	if z&255 != 1 {
		goto af
	}
	if base.F64_eq(c, R) != 0 {
		goto l
	}
af:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	cw = *(*float64)(unsafe.Add(a, uint32(v)))
	J = base.B2i32(a8 != 1) | base.F64_ne(c, cw)
	goto h
R:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ca
	a6 = Fn3800(m, b+80, b+64)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	if a6 == -1 {
		goto a
	}
	goto j
l:
	if e == 4 {
		goto a
	}
	j = u
	k = v
	goto c
ae:
	a9 = base.B2i32(g&127 != 67)
	if g&127 != 67 {
		goto ag
	}
	if z&127 == 67 {
		goto ah
	}
ag:
	if H != z&255 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(c) == base.I32_trunc_sat_f64_u(R) {
		goto l
	}
	goto i
ah:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ce
	ba = Fn3787(m, b+48, b+32)
	a = m.M
	if ba == 0 {
		goto i
	}
	goto l
t:
	if H != I {
		goto a
	}
	J = base.B2i32(base.I32_trunc_sat_f64_u(c) != base.I32_trunc_sat_f64_u(ax))
	goto h
}
func Fn408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cl, b, cm, cn, co, cp, c, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var u, ao, cz, cA, ap, cB, aq, ar, as, at, cC, v, cD, cE, au, cF int32
	var av, w, L, aw, ax, ay, x, az, aA, aB, aC, N, y, z, aD, aE int32
	var O, aF, aG, A, aH, aI, aJ, aK, aL, cG, aM, aN, aO, aP, cH, cI int32
	var aQ, aR, aS, h, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, cY, cZ, aT, aU, aV, aW, aX, aY, aZ, c0, c1, c2, a0 int32
	var a1, i, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg int32
	var dh, di, dj, a2, a3, a4, a5, a6, a7, dk int32
	var g, dl, a8, dm, dn, do, dp, a9, ba, dq, dr, ds, dt, du, bb, dv int64
	var dw, dx, dy, bc, bd, dz, dA, dB, dC, dD, be, dE, dF, dG, dH, bf int64
	var bg, dI, dJ, dK, dL, bh, bi, bj, B, bk, dM, dN, dO, dP, dQ, dR int64
	var dS, dT, bl, bm, dU, dV, dW, dX, bn, C, dY, dZ, d0, bo, d1, d2 int64
	var d3, r, P, p, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, Q int64
	var R, S, T, bA, bB, U, V, D, W, bC, X, bD, E, bE, d4, bF int64
	var F, d5, d6, d7, d8, d9, ea, G, eb, ec, ed, ee, ef, eg, eh, bG int64
	var H, ei, ej, bH int64
	var ek, el, Y, bI, em, en, eo, bJ, ep, eq, er, bK, es, et, Z, bL float64
	var eu, ev, ew, k, d, bM, aa, bN, bO, bP, ab, bQ, ex, ey, e, ez float64
	var j, I, bR, bS, s, bT, f, bU, bV, ac, bW, bX, bY, ad, bZ, b0 float64
	var ae, b1, b2, af, b3, eA, l, eB, q, b4, ag, b5, J, eC, n, b6 float64
	var ah, b7, t, b8, ai, b9, ca, aj, cb, eD, eE, cc, ak, cd, K, eF float64
	var o, ce, al, cf, cg, am, ch, ci, an, cj, ck float64
	cl = m.G0
	b = cl - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto e
	}
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cm-(b+736)) < 131073 {
		goto e
	}
	Fn1427(m, b+736)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g
	Fn407(m, b+720, l1)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, _consts[1]))
	c = cp + l1
	dl = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3536)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dl
	ek = *(*float64)(unsafe.Add(a, uint32(c)+3528))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = ek
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3520)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a8
	el = *(*float64)(unsafe.Add(a, uint32(c)+3512))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = el
	Y = base.F64_convert_i32_u(l1)
	if a8 != 1 {
		goto m
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dn
n:
	bI = *(*float64)(unsafe.Add(a, uint32(b)+608))
	cr = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3520)) = uint8(cr)
	*(*float64)(unsafe.Add(a, uint32(c)+3512)) = base.F64_add(bI, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bI
	a9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a9
	em = *(*float64)(unsafe.Add(a, uint32(c)+3544))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = Y
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3552)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ba
	dq = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ba
	dt = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dt
	Fn2466(m, b+608, b+496, b+480, b+464)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	du = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3536)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = du
	en = *(*float64)(unsafe.Add(a, uint32(c)+3528))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = en
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3520)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bb
	eo = *(*float64)(unsafe.Add(a, uint32(c)+3512))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = eo
	if bb != 1 {
		goto o
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dw
p:
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+608))
	cu = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3520)) = uint8(cu)
	*(*float64)(unsafe.Add(a, uint32(c)+3512)) = base.F64_add(bJ, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bJ
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bc
	ep = *(*float64)(unsafe.Add(a, uint32(c)+3560))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = ep
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3568)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bd
	dz = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bd
	dC = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dC
	Fn2466(m, b+608, b+432, b+416, b+400)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	dD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3536)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dD
	eq = *(*float64)(unsafe.Add(a, uint32(c)+3528))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = eq
	be = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3520)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = be
	er = *(*float64)(unsafe.Add(a, uint32(c)+3512))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = er
	if be != 1 {
		goto q
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dF
r:
	bK = *(*float64)(unsafe.Add(a, uint32(b)+608))
	cx = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3520)) = uint8(cx)
	*(*float64)(unsafe.Add(a, uint32(c)+3512)) = base.F64_add(bK, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bK
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bf
	es = *(*float64)(unsafe.Add(a, uint32(c)+3576))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = Y
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3584)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bg
	dI = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bg
	dL = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dL
	Fn2466(m, b+608, b+368, b+352, b+336)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	et = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+3576)) = et
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+3584)) = uint8(bh)
	if uint32(base.I32_wrap_i64(bh)) < 3 {
		goto s
	}
	Fn3723(m, l1)
	a = m.M
s:
	Z = *(*float64)(unsafe.Add(a, uint32(c)+3560))
	*(*float64)(unsafe.Add(a, uint32(l2))) = Z
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3568)))
	bi = 255
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = base.I64_extend_i32_u(u) & bi
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3552)))
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1088)))
	bL = *(*float64)(unsafe.Add(a, uint32(c)+3544))
	eu = *(*float64)(unsafe.Add(a, uint32(c)+1080))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = eu
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bL
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bj
	bk = base.I64_extend_i32_u(ao) & bi
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bj
	dM = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dN
	Fn2464(m, b+704, b+320, b+304, b+288)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if dO == 1 {
		ap = b + 704
		goto t
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dQ
	Fn1523(m, b+608, b+272)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	ap = b + 608
t:
	ev = *(*float64)(unsafe.Add(a, uint32(ap)))
	if ao&255 == 1 {
		k = bL
		goto u
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dS
	Fn1523(m, b+608, b+256)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	ew = *(*float64)(unsafe.Add(a, uint32(b)+608))
	k = ew
u:
	d = base.F64_add(base.F64_sub(float64(32), ev), float64(-1))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
w:
	bO = base.F64_abs(d)
	if base.F64_lt(bO, float64(9.223372036854776e+18)) == 0 {
		goto x
	}
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
y:
	dT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if dT != 1 {
		goto z
	}
	ex = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_add(ex, float64(1))
A:
	v = ar & base.I32_rotl(int32(-2), at)
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1088)))
	ey = *(*float64)(unsafe.Add(a, uint32(c)+1080))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bn
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	dY = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d0
	Fn2464(m, b+608, b+208, b+192, b+176)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bo
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d1
	if bo == 1 {
		au = b + 704
		goto B
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d3
	Fn1523(m, b+608, b+160)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	au = b + 608
B:
	e = base.F64_convert_i32_s(v)
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	ez = *(*float64)(unsafe.Add(a, uint32(au)))
	j = base.F64_add(d, base.F64_sub(float64(32), ez))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = j
	if base.F64_gt(j, float64(30)) == 0 {
		goto C
	}
	if base.F64_gt(d, float64(0)) == 0 {
		goto c
	}
	if base.F64_le(d, float64(2.147483647e+09)) == 0 {
		goto c
	}
	if base.F64_ne(d, base.F64_trunc(d)) != 0 {
		goto c
	}
	cF = base.I32_rem_s(base.I32_trunc_sat_f64_s(d), int32(5))
	bT = base.F64_convert_i32_s(cF)
D:
	f = base.F64_sub(d, bT)
	bU = base.F64_abs(e)
	if base.F64_lt(bU, float64(9.223372036854776e+18)) != 0 {
		aI = v
		goto E
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		aH = 0
		goto F
	}
	bV = float64(4.294967296e+09)
	ac = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), bV)), e)
	if base.F64_lt(ac, float64(0)) != 0 {
		goto G
	}
	bW = ac
H:
	aH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bW))
F:
	aI = aH
E:
	bX = base.F64_abs(f)
	if base.F64_lt(bX, float64(9.223372036854776e+18)) == 0 {
		goto I
	}
	aK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
J:
	aL = -1
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(aI & int32(int64(aL<<(uint(aK)%32))^int64(aL)))
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = E
	bE = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d4
	Fn1867(m, b+624, b+128, b+112)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if base.F64_lt(bU, float64(9.223372036854776e+18)) != 0 {
		aN = v
		goto K
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		aM = 0
		goto L
	}
	b0 = float64(4.294967296e+09)
	ae = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), b0)), e)
	if base.F64_lt(ae, float64(0)) != 0 {
		goto M
	}
	b1 = ae
N:
	aM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b1))
L:
	aN = aM
K:
	if base.F64_lt(bX, float64(9.223372036854776e+18)) == 0 {
		goto O
	}
	aP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
P:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = Y
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1088)))
	eA = *(*float64)(unsafe.Add(a, uint32(c)+1080))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = eA
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d7
	l = base.F64_sub(d, f)
	Fn2464(m, b+688, b+96, b+80, b+64)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if d8 == 1 {
		aQ = b + 688
		goto Q
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ea
	Fn1523(m, b+608, b+48)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	aQ = b + 608
Q:
	eB = *(*float64)(unsafe.Add(a, uint32(aQ)))
	q = base.F64_add(l, base.F64_sub(float64(32), eB))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto R
	}
	aS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
S:
	J = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if G&-129 != 67 {
		goto T
	}
	h = base.I32_trunc_sat_f64_u(J)
	cJ = *(*int32)(unsafe.Add(a, _consts[17]))
	if cJ != h {
		goto U
	}
	cK = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = cK
U:
	cL = *(*int32)(unsafe.Add(a, _consts[19]))
	if cL != h {
		goto V
	}
	cM = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = cM
V:
	cN = *(*int32)(unsafe.Add(a, _consts[21]))
	if cN != h {
		goto W
	}
	cO = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = cO
W:
	cP = *(*int32)(unsafe.Add(a, _consts[23]))
	if cP != h {
		goto X
	}
	cQ = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = cQ
X:
	cR = *(*int32)(unsafe.Add(a, _consts[25]))
	if cR != h {
		goto Y
	}
	cS = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = cS
Y:
	cT = *(*int32)(unsafe.Add(a, _consts[27]))
	if cT != h {
		goto Z
	}
	cU = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = cU
Z:
	cV = *(*int32)(unsafe.Add(a, _consts[29]))
	if cV != h {
		goto aa
	}
	cW = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = cW
aa:
	cX = *(*int32)(unsafe.Add(a, _consts[31]))
	if cX != h {
		goto ab
	}
	cY = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = cY
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = J
ac:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ec
	Fn1523(m, b+608, b+32)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	eC = *(*float64)(unsafe.Add(a, uint32(b)+608))
	n = eC
ad:
	aT = aN >> (uint(aP) % 32)
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto ae
	}
	aV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
af:
	t = base.F64_convert_i32_s(aT)
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto ag
	}
	aX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
ah:
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) != 0 {
		aZ = aT
		goto ai
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		aY = 0
		goto aj
	}
	ca = float64(4.294967296e+09)
	aj = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), ca)), t)
	if base.F64_lt(aj, float64(0)) != 0 {
		goto ak
	}
	cb = aj
al:
	aY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cb))
aj:
	aZ = aY
ai:
	c0 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3552)) = uint8(c0)
	*(*float64)(unsafe.Add(a, uint32(c)+3544)) = base.F64_convert_i32_s(int32(int64(aV<<(uint(aX)%32))|int64(int32(1)<<(uint(aS)%32))) | aZ)
	ed = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if ed != 1 {
		goto f
	}
	if u&255 != 1 {
		goto f
	}
	eD = *(*float64)(unsafe.Add(a, uint32(b)+624))
	c1 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3568)) = uint8(c1)
	*(*float64)(unsafe.Add(a, uint32(c)+3560)) = base.F64_add(eD, Z)
d:
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(l0))) = bH
	m.G0 = b + 2784
	return
a:
	return
m:
	do = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dp
	Fn1514(m, b+608, b+512)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto n
o:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dy
	Fn1514(m, b+608, b+448)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto p
q:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dH
	Fn1514(m, b+608, b+384)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto r
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		aq = 0
		goto am
	}
	bM = float64(4.294967296e+09)
	aa = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), bM)), k)
	if base.F64_lt(aa, float64(0)) != 0 {
		goto an
	}
	bN = aa
ao:
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bN))
am:
	ar = aq
	goto w
an:
	bN = base.F64_add(aa, bM)
	goto ao
x:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		as = 0
		goto ap
	}
	bP = float64(4.294967296e+09)
	ab = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), bP)), d)
	if base.F64_lt(ab, float64(0)) != 0 {
		goto aq
	}
	bQ = ab
ar:
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bQ))
ap:
	at = as
	goto y
aq:
	bQ = base.F64_add(ab, bP)
	goto ar
z:
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bl
	bm = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bm
	dU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dU
	Fn1593(m, b+608, b+240, b+224)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l4))) = dX
	goto A
g:
	Fn3723(m, l1)
	a = m.M
	goto d
C:
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto as
	}
	a1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
at:
	K = *(*float64)(unsafe.Add(a, uint32(l4)))
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if H&-129 != 67 {
		goto au
	}
	i = base.I32_trunc_sat_f64_u(K)
	c3 = *(*int32)(unsafe.Add(a, _consts[17]))
	if c3 != i {
		goto av
	}
	c4 = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = c4
av:
	c5 = *(*int32)(unsafe.Add(a, _consts[19]))
	if c5 != i {
		goto aw
	}
	c6 = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = c6
aw:
	c7 = *(*int32)(unsafe.Add(a, _consts[21]))
	if c7 != i {
		goto ax
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = c8
ax:
	c9 = *(*int32)(unsafe.Add(a, _consts[23]))
	if c9 != i {
		goto ay
	}
	da = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = da
ay:
	db = *(*int32)(unsafe.Add(a, _consts[25]))
	if db != i {
		goto az
	}
	dc = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = dc
az:
	dd = *(*int32)(unsafe.Add(a, _consts[27]))
	if dd != i {
		goto aA
	}
	de = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = de
aA:
	df = *(*int32)(unsafe.Add(a, _consts[29]))
	if df != i {
		goto aB
	}
	dg = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = dg
aB:
	dh = *(*int32)(unsafe.Add(a, _consts[31]))
	if dh != i {
		goto aC
	}
	di = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = di
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = K
aD:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ej
	Fn1523(m, b+608, b+144)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	eF = *(*float64)(unsafe.Add(a, uint32(b)+608))
	o = eF
aE:
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto aF
	}
	a3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
aG:
	if base.F64_lt(bO, float64(9.223372036854776e+18)) == 0 {
		goto aH
	}
	a5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
aI:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) != 0 {
		a7 = v
		goto aJ
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		a6 = 0
		goto aK
	}
	ci = float64(4.294967296e+09)
	an = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), ci)), e)
	if base.F64_lt(an, float64(0)) != 0 {
		goto aL
	}
	cj = an
aM:
	a6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cj))
aK:
	a7 = a6
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	ck = base.F64_convert_i32_s(int32(int64(a3<<(uint(a5)%32))|int64(int32(1)<<(uint(a1)%32))) | a7)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ck
	*(*uint8)(unsafe.Add(a, uint32(c)+3568)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(c)+3560)) = Z
	dk = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3552)) = uint8(dk)
	*(*float64)(unsafe.Add(a, uint32(c)+3544)) = ck
	if uint32(u&255) < 3 {
		goto d
	}
	goto g
c:
	I = float64(5)
	r = base.I64_reinterpret_f64(I)
	P = r << 1
	if P == 0 {
		goto h
	}
	if base.F64_ne(I, I) != 0 {
		goto h
	}
	p = base.I64_reinterpret_f64(d)
	av = 2047
	w = base.I32_wrap_i64(int64(uint64(p)>>52)) & av
	if w != av {
		goto aN
	}
h:
	bR = base.F64_mul(d, I)
	s = base.F64_div(bR, bR)
b:
	bT = s
	goto D
aN:
	bp = p << 1
	if uint64(P) < uint64(bp) {
		goto aO
	}
	if bp == P {
		goto aP
	}
	bS = d
aQ:
	s = bS
	goto b
aO:
	L = base.I32_wrap_i64(int64(uint64(r)>>52)) & 2047
	if w != 0 {
		goto aR
	}
	aw = 0
	bq = p << 12
	if bq < 0 {
		x = aw
		goto aS
	}
	br = bq
	ax = aw
aT:
	ay = ax + -1
	bs = br << 1
	if -1 < bs {
		br = bs
		ax = ay
		goto aT
	}
	x = ay
aS:
	bt = p << (uint(base.I64_extend_i32_u(1-x)) % 64)
	if L != 0 {
		bv = bt
		az = x
		goto i
	}
	bw = bt
	aA = x
aU:
	bx = r << 12
	if 0 <= bx {
		goto aV
	}
	N = 0
aW:
	Q = r << (uint(base.I64_extend_i32_u(1-N)) % 64)
	R = bw
	y = aA
	z = N
aX:
	if y <= z {
		U = R
		O = y
		goto j
	}
	S = R
	aD = y
aY:
	T = S - Q
	if T <= -1 {
		bA = S
		goto k
	}
	if T != 0 {
		bA = T
		goto k
	}
	s = base.F64_mul(d, float64(0))
	goto b
aP:
	bS = base.F64_mul(d, float64(0))
	goto aQ
i:
	Q = r&4503599627370495 | 4503599627370496
	R = bv
	y = az
	z = L
	goto aX
aR:
	bu = p&4503599627370495 | 4503599627370496
	if L == 0 {
		bw = bu
		aA = w
		goto aU
	}
	bv = bu
	az = w
	goto i
aV:
	by = bx
	aB = 0
aZ:
	aC = aB + -1
	bz = by << 1
	if -1 < bz {
		by = bz
		aB = aC
		goto aZ
	}
	N = aC
	goto aW
j:
	V = U - Q
	if V <= -1 {
		D = U
		goto l
	}
	if V != 0 {
		D = V
		goto l
	}
	s = base.F64_mul(d, float64(0))
	goto b
a0:
	U = bB
	O = z
	goto j
k:
	bB = bA << 1
	aE = aD + -1
	if z < aE {
		S = bB
		aD = aE
		goto aY
	}
	goto a0
l:
	if 4503599627370495 < uint64(D) {
		X = D
		A = O
		goto a1
	}
	W = D
	aF = O
a2:
	aG = aF + -1
	bC = W << 1
	if uint64(W) < 2251799813685248 {
		W = bC
		aF = aG
		goto a2
	}
	X = bC
	A = aG
a1:
	if A <= 0 {
		goto a3
	}
	bD = X + -4503599627370496 | base.I64_extend_i32_u(A)<<52
a4:
	s = base.F64_reinterpret_i64(bD | p&int64(-9223372036854775807-1))
	goto b
a3:
	bD = int64(uint64(X) >> (uint(base.I64_extend_i32_u(1-A)) % 64))
	goto a4
G:
	bW = base.F64_add(ac, bV)
	goto H
I:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		aJ = 0
		goto a5
	}
	bY = float64(4.294967296e+09)
	ad = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), bY)), f)
	if base.F64_lt(ad, float64(0)) != 0 {
		goto a6
	}
	bZ = ad
a7:
	aJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bZ))
a5:
	aK = aJ
	goto J
a6:
	bZ = base.F64_add(ad, bY)
	goto a7
M:
	b1 = base.F64_add(ae, b0)
	goto N
O:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		aO = 0
		goto a8
	}
	b2 = float64(4.294967296e+09)
	af = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), b2)), f)
	if base.F64_lt(af, float64(0)) != 0 {
		goto a9
	}
	b3 = af
ba:
	aO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b3))
a8:
	aP = aO
	goto P
a9:
	b3 = base.F64_add(af, b2)
	goto ba
R:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		aR = 0
		goto bb
	}
	b4 = float64(4.294967296e+09)
	ag = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), b4)), q)
	if base.F64_lt(ag, float64(0)) != 0 {
		goto bc
	}
	b5 = ag
bd:
	aR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b5))
bb:
	aS = aR
	goto S
bc:
	b5 = base.F64_add(ag, b4)
	goto bd
T:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = G
	if G == 1 {
		n = J
		goto ad
	}
	goto ac
ae:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		aU = 0
		goto be
	}
	b6 = float64(4.294967296e+09)
	ah = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), b6)), n)
	if base.F64_lt(ah, float64(0)) != 0 {
		goto bf
	}
	b7 = ah
bg:
	aU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b7))
be:
	aV = aU
	goto af
bf:
	b7 = base.F64_add(ah, b6)
	goto bg
ag:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		aW = 0
		goto bh
	}
	b8 = float64(4.294967296e+09)
	ai = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), b8)), l)
	if base.F64_lt(ai, float64(0)) != 0 {
		goto bi
	}
	b9 = ai
bj:
	aW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b9))
bh:
	aX = aW
	goto ah
bi:
	b9 = base.F64_add(ai, b8)
	goto bj
ak:
	cb = base.F64_add(aj, ca)
	goto al
f:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eh
	Fn1974(m, b+720, b+16, b)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	eE = *(*float64)(unsafe.Add(a, uint32(b)+720))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(c)+3568)) = uint8(bG)
	*(*float64)(unsafe.Add(a, uint32(c)+3560)) = eE
	if 3 <= uint32(base.I32_wrap_i64(bG)) {
		goto g
	}
	goto d
as:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		a0 = 0
		goto bk
	}
	cc = float64(4.294967296e+09)
	ak = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), cc)), j)
	if base.F64_lt(ak, float64(0)) != 0 {
		goto bl
	}
	cd = ak
bm:
	a0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cd))
bk:
	a1 = a0
	goto at
bl:
	cd = base.F64_add(ak, cc)
	goto bm
au:
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = H
	if H == 1 {
		o = K
		goto aE
	}
	goto aD
aF:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		a2 = 0
		goto bn
	}
	ce = float64(4.294967296e+09)
	al = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), ce)), o)
	if base.F64_lt(al, float64(0)) != 0 {
		goto bo
	}
	cf = al
bp:
	a2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cf))
bn:
	a3 = a2
	goto aG
bo:
	cf = base.F64_add(al, ce)
	goto bp
aH:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		a4 = 0
		goto bq
	}
	cg = float64(4.294967296e+09)
	am = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), cg)), d)
	if base.F64_lt(am, float64(0)) != 0 {
		goto br
	}
	ch = am
bs:
	a4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ch))
bq:
	a5 = a4
	goto aI
br:
	ch = base.F64_add(am, cg)
	goto bs
aL:
	cj = base.F64_add(an, ci)
	goto aM
}
func Fn536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, aH, b, W, E, h, F, G, H, X, aI, aJ, aK, s, k, I int32
	var t, u, aL, aM, aN, aO, Y, Z, aP, aQ, aa, J, K, v, ab, aR int32
	var aS, ac, aT, ad, aU, ae, af, e, f, c, d, ag, aV, aW, aX, aY int32
	var ah, aZ, a0, a1, a2, L, a3, ai, a4, a5, aj, A, ak, i, a6, a7 int32
	var a8, a9, ba, N, n, q, bb, bc, bd, al, be, bf, bg, w, bh, l int32
	var bi, bj, bk, am, an, O, ao, ap, bl, P, bm, bn, bo, bp, bq, br int32
	var bs int32
	var Q, R, B, aq, g, bt, bu, x, ar, bv, as, y, at, bw, j, au float64
	var bx, av, by, S, bz, aw, bA float64
	var r, bB, bC, C, bD, bE, bF, bG, bH, bI, D, bJ, bK, bL, bM, ax int64
	var ay, az, aA, T, bN, bO, bP, aB, aC, bQ, bR, z, bS, bT, bU, bV int64
	var aD, aE, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, o, b6, U, aF int64
	var b7, b8, V, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int64
	var cm, cn, co, cp, cq, cr, aG int64
	_, _, _ = aQ, aR, aX
	p = 0
	aH = m.G0
	b = aH - 2800
	m.G0 = b
	W = -1
	E = p
	h = p
	F = p
	G = p
	H = p
	Q = float64(0)
	X = p
t:
	if W == 1 {
		e = E
		f = F
		c = G
		d = H
		g = Q
		ag = X
		goto g
	}
	if 33030144 <= uint32(b+640) {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aI-(b+640)) < 131073 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = Q
	Fn1427(m, b+640)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
h:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = aK
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = r
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	k = s + l1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2192)))
	R = *(*float64)(unsafe.Add(a, uint32(k)+2184))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = base.I64_extend_i32_u(I) & 255
	t = k + 2192
	u = k + 2184
	B = base.F64_convert_i32_u(l1)
	if 1 < uint32((I+-1)&255) {
		goto u
	}
	aq = float64(0)
	if base.F64_gt(R, aq)|base.F64_lt(R, aq) == 1 {
		goto i
	}
j:
	aN = 2
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aN)
	*(*int64)(unsafe.Add(a, uint32(u))) = 4607182418800017408
	aO = 0
	Y = *(*int32)(unsafe.Add(a, _consts[33]))
	Z = Y + 1
	*(*int32)(unsafe.Add(a, _consts[33])) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = aO
	aP = *(*int32)(unsafe.Add(a, _consts[34]))
	if Y < aP {
		ad = Z
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = B
	aQ = 0
	aa = *(*int32)(unsafe.Add(a, _consts[33]))
	J = *(*int32)(unsafe.Add(a, _consts[34]))
	if aa <= J {
		ab = J
		goto v
	}
	K = J
w:
	if K != 0 {
		goto x
	}
	v = 8
y:
	if v < aa {
		K = v
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = v
	ab = v
v:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[35]))
	ac = Fn1423(m, aS, ab*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[35])) = ac
	if ac != 0 {
		goto z
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 2800
	return
B:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+636))
	if bs != 2 {
		goto C
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cr
	goto d
a:
	bk = int32(m.ExcTag)
	cp = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bk == 0 {
		goto D
	}
	m.ExcPending = 1
E:
	return
g:
	if ag != 0 {
		goto F
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = g
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bM
	Fn2464(m, b+552, b+272, b+256, b+240)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = 2
	aW = *(*int32)(unsafe.Add(a, _consts[33]))
	ah = aW
G:
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = ah + -1
	aZ = 2
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aZ)
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2208)))
	if a0 != 7 {
		goto e
	}
	bt = *(*float64)(unsafe.Add(a, uint32(c)+2200))
	if base.I32_trunc_sat_f64_u(bt) != 0 {
		goto e
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2224)))
	if a1 != 7 {
		goto e
	}
	bu = *(*float64)(unsafe.Add(a, uint32(c)+2216))
	if base.I32_trunc_sat_f64_u(bu) == 0 {
		l = h
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = g
	Fn526(m, b+504, l1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2208)))
	x = *(*float64)(unsafe.Add(a, uint32(c)+2200))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = x
	T = base.I64_extend_i32_u(L) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = T
	if 1 < uint32((L+-1)&255) {
		goto H
	}
	ar = float64(0)
	if base.F64_gt(x, ar)|base.F64_lt(x, ar) == 1 {
		goto l
	}
	y = x
	z = T
m:
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = z
	if 1 < uint64(z+-1) {
		goto I
	}
	at = float64(0)
	if base.F64_gt(y, at)|base.F64_lt(y, at) == 1 {
		goto n
	}
	l = h
b:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+636))
	if bi != 1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = g
	cn = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b))) = co
	Fn3692(m, b)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto A
i:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = B
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bD
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bI
	Fn2469(m, l0, b+336, b+320, b+304, b+288)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto d
u:
	if I&255 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = B
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bC
	aL = Fn3680(m, b+352)
	a = m.M
	if aL == 0 {
		goto j
	}
	goto i
k:
	aU = *(*int32)(unsafe.Add(a, _consts[35]))
	ae = aU + ad*164 + -164
	af = b + 372
	if af == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	e = t
	f = u
	c = k
	d = s
	g = B
	ag = 0
	goto g
z:
	aT = *(*int32)(unsafe.Add(a, _consts[33]))
	ad = aT
	goto k
x:
	v = K << 1
	goto y
J:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[33]))
	az = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = 1
	ah = aY
	goto G
l:
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2208)))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bP
	bv = *(*float64)(unsafe.Add(a, uint32(c)+2200))
	*(*float64)(unsafe.Add(a, uint32(l3))) = bv
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2224)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aB
	as = *(*float64)(unsafe.Add(a, uint32(c)+2216))
	*(*float64)(unsafe.Add(a, uint32(l2))) = as
	ai = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2208)) = uint8(ai)
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(c)+2200)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = g
	Fn3723(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+2224)) = uint8(ai)
	*(*int64)(unsafe.Add(a, uint32(c)+2216)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = g
	Fn3723(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = g
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bR
	Fn331(m, b+488, l1, b+208)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	y = as
	z = aB
	goto m
H:
	if L&255 == 0 {
		l = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = g
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bO
	a3 = Fn3680(m, b+224)
	a = m.M
	if a3 == 0 {
		y = x
		z = T
		goto m
	}
	goto l
n:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	bw = *(*float64)(unsafe.Add(a, uint32(l2)))
	aj = base.I32_trunc_sat_f64_u(bw)
	A = d + aj
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = h
	j = float64(0)
K:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	if ak == 72 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = g
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bV
	Fn2465(m, b+472, b+176)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+472))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = au
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = aE
	if aD != aE {
		goto M
	}
	if base.F64_lt(j, au) == 0 {
		l = i
		goto b
	}
N:
	if ak&-129 != 67 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = g
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b3
	Fn1679(m, b+408, b+96, b+80)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b5
	w = i
f:
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = g
	cj = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ck
	Fn331(m, b+376, l1, b+16)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cl
	bz = *(*float64)(unsafe.Add(a, uint32(b)+584))
	aw = base.F64_add(bz, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l3))) = aw
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cm
	i = w
	j = aw
	goto K
I:
	if z == 0 {
		l = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = g
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bT
	a5 = Fn3680(m, b+192)
	a = m.M
	if a5 == 0 {
		l = h
		goto b
	}
	goto n
O:
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = g
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cg
	Fn2471(m, b+392, b+128, b+112)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ci
	w = i
	goto f
o:
	if 2147483646 < uint32(n) {
		goto p
	}
	if base.F64_ne(j, base.F64_convert_i32_u(n)) != 0 {
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(bb) <= uint32(n) {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(bc) <= uint32(n) {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+bd+n<<3)))
	if o == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(o) {
		goto P
	}
	S = base.F64_reinterpret_i64(o)
	V = 1
q:
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+584)) = S
	w = q
	goto f
r:
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = g
	if base.F64_gt(j, float64(0)) != 0 {
		goto Q
	}
	N = 0
R:
	n = N
	q = N
	goto o
M:
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = g
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bZ
	a8 = Fn3800(m, b+160, b+144)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != -1 {
		l = i
		goto b
	}
	goto N
L:
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if base.F64_lt(j, base.F64_convert_i32_u(a7)) == 0 {
		l = i
		goto b
	}
	if base.F64_gt(j, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto r
	}
	n = base.I32_trunc_sat_f64_u(j)
	q = i
	goto o
Q:
	N = -1
	goto R
p:
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = g
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cc
	Fn2471(m, b+584, b+64, b+48)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	w = q
	goto f
c:
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+424)) = base.F64_convert_i32_u(aj)
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b7
	Fn2157(m, b+440, b+32, n)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	by = *(*float64)(unsafe.Add(a, uint32(b)+440))
	S = by
	V = b8
	goto q
P:
	if o&4398046511104 == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = g
	al = b + 456
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	bx = *(*float64)(unsafe.Add(a, uint32(b)+456))
	av = bx
	U = b6
T:
	if base.I32_wrap_i64(U) != 0 {
		S = av
		V = U
		goto q
	}
	goto c
S:
	av = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	U = int64(uint64(o)>>43) & 255
	goto T
D:
	am = int32(cp)
	m.G0 = b
	an = *(*int32)(unsafe.Add(a, uint32(am+4)))
	O = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = b + 372
	ap = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if ap == 0 {
		goto s
	}
	if ao == 0 {
		goto s
	}
	bl = *(*int32)(unsafe.Add(a, uint32(O)))
	if bl == ao {
		goto U
	}
	P = 0
V:
	if P != 0 {
		bA = *(*float64)(unsafe.Add(a, uint32(b)+2792))
		bm = *(*int32)(unsafe.Add(a, uint32(b)+2788))
		bn = *(*int32)(unsafe.Add(a, uint32(b)+2784))
		bo = *(*int32)(unsafe.Add(a, uint32(b)+2780))
		bp = *(*int32)(unsafe.Add(a, uint32(b)+2776))
		bq = *(*int32)(unsafe.Add(a, uint32(b)+2772))
		W = P
		E = bp
		h = bq
		F = bo
		G = bn
		H = bm
		Q = bA
		X = an
		goto t
	}
	Fn21(m, O, an)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	P = ap
	goto V
C:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto d
}
func Fn570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) {
	b := m.M
	var ag, a, ah, ai, j, p, aj, ak, al, am, an, ao, ap, aq, f, ar int32
	var as, at, au, av, k, aw, ax, l, ay, az, aA, aB, n, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, o, aK, aL, e, g int32
	var c, q, aM, aN, r, aO, aP, s, t, u, v, aQ, aR, aS, aT, w int64
	var x, y, z, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, A int64
	var a6, a7, d, a8, a9, ba, bb, bc, bd, B, be, C, bf, bg, bh, bi int64
	var h, D, bj, bk, bl, E, bm, bn, F, bo, bp, G, H, bq, br, I int64
	var bs, bt, J, bu, bv, K, L, bw, bx, by, bz, bA, bB, N, O, bC int64
	var bD, bE, bF, bG, bH, P, Q, bI, bJ, R, bK, bL, S, bM, bN, T int64
	var bO, bP, U, bQ, bR, V, bS, bT, bU, bV, bW, i, W, bX, bY, bZ int64
	var X, b0, b1, Y, b2, b3, Z, b4, b5, aa, b6, b7, b8, b9 int64
	var ca, ab, ac, ad, ae, cb, af, cc, cd, ce, cf, cg, ch, ci, cj float64
	ag = m.G0
	a = ag - 3248
	m.G0 = a
	if 33030144 <= uint32(a+1184) {
		goto h
	}
	ah = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(ah-(a+1184)) < 131073 {
		goto h
	}
	Fn1427(m, a+1184)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = c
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
	j = *(*int32)(unsafe.Add(b, _consts[1]))
	p = j + l1
	ca = *(*float64)(unsafe.Add(b, uint32(p)+1656))
	q = int64(*(*uint8)(unsafe.Add(b, uint32(p)+1664)))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = q
	*(*float64)(unsafe.Add(b, uint32(a)+1168)) = ca
	if q != 9 {
		goto p
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aN
	Fn1927(m, a+992, a+688)
	b = m.M
	r = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	if 1 < uint64(r+-1) {
		goto q
	}
	ab = *(*float64)(unsafe.Add(b, uint32(a)+992))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) == 1 {
		goto i
	}
j:
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = a1
	Fn1999(m, a+3232, a+592, a+576)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(l0))) = a3
r:
	a4 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = a5
s:
	A = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	if 1 < uint64(A+-1) {
		goto t
	}
	ad = *(*float64)(unsafe.Add(b, uint32(a)+1152))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto k
	}
l:
	aE = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if aE != 72 {
		goto u
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = 1
	ch = *(*float64)(unsafe.Add(b, uint32(l2)))
	aF = *(*int32)(unsafe.Add(b, uint32(j+base.I32_trunc_sat_f64_u(ch))))
	*(*float64)(unsafe.Add(b, uint32(a)+1136)) = base.F64_convert_i32_u(aF)
v:
	*(*float64)(unsafe.Add(b, uint32(a)+3232)) = l3
	V = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = V
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	if bS != V {
		goto w
	}
	ci = *(*float64)(unsafe.Add(b, uint32(a)+1136))
	if base.F64_gt(ci, l3) != 0 {
		goto m
	}
	e = l2
b:
	b6 = *(*int64)(unsafe.Add(b, uint32(e)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(e)))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = b7
	g = a + 1120
n:
	b8 = *(*int64)(unsafe.Add(b, uint32(g)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(g)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = b9
	m.G0 = a + 3248
	return
a:
	return
p:
	w = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = w
	Fn3806(m, a+1088, a+752, 135328, 1673432)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = z
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aX
	Fn2464(m, a+1152, a+736, a+720, a+704)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto s
i:
	s = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = s
	Fn3806(m, a+1120, a+656, 135328, 1177640)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = v
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aT
	Fn2464(m, l0, a+640, a+624, a+608)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto r
q:
	if r == 0 {
		goto j
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aP
	aj = Fn3680(m, a+672)
	b = m.M
	if aj == 0 {
		goto j
	}
	goto i
k:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = d
	a8 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = d
	Fn1586(m, a+3232, a+544, a+528, a+512)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(l2)+8)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(l2))) = bb
	f = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if f != 72 {
		goto x
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = 1
	cb = *(*float64)(unsafe.Add(b, uint32(l2)))
	ar = *(*int32)(unsafe.Add(b, uint32(j+base.I32_trunc_sat_f64_u(cb))))
	*(*float64)(unsafe.Add(b, uint32(a)+1136)) = base.F64_convert_i32_u(ar)
y:
	B = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = B
	be = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = be
	af = base.F64_add(l3, float64(-2))
	*(*float64)(unsafe.Add(b, uint32(a)+3232)) = af
	C = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = C
	if B != C {
		goto z
	}
	cc = *(*float64)(unsafe.Add(b, uint32(a)+1136))
	if base.F64_gt(cc, af) != 0 {
		goto o
	}
A:
	if f < 6 {
		goto c
	}
	cf = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cf) == 0) != 0 {
		goto c
	}
	if f|128 == 195 {
		goto c
	}
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = N
	O = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = O
	bC = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	bD = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bC
	Fn1765(m, a+3232, a+448, a+432)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bF
B:
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = P
	Q = 4681235076686544896
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = P
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bJ
	Fn1710(m, a+1072, a+416, a+400)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(a)+1080))
	if n < 6 {
		goto d
	}
	cg = *(*float64)(unsafe.Add(b, uint32(a)+1072))
	if base.B2i32(n == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cg) == 0) != 0 {
		goto d
	}
	if n|128 == 195 {
		goto d
	}
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = R
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bL
	S = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = R
	Fn1765(m, a+1056, a+384, a+368)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
C:
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = T
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bP
	U = 4680844750058684416
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = T
	Fn1710(m, a+1104, a+352, a+336)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	g = a + 1104
	goto n
t:
	if A == 0 {
		goto l
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = a7
	ap = Fn3680(m, a+560)
	b = m.M
	if ap == 0 {
		goto l
	}
	goto k
x:
	bc = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bd
	Fn2465(m, a+1136, a+496)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto y
o:
	if base.F64_lt(l3, float64(8)) == 0 {
		goto D
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = 4684401395296632832
E:
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bB
	g = a + 1104
	goto n
z:
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bi
	at = Fn3800(m, a+480, a+464)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 1 {
		goto A
	}
	goto o
D:
	h = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = h
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = h
	*(*float64)(unsafe.Add(b, uint32(a)+1072)) = base.F64_add(l3, float64(-7))
	bj = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = h
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = h
	Fn2467(m, a+1056, a+320, a+304, a+288)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(a)+1064))
	if k < 6 {
		goto e
	}
	cd = *(*float64)(unsafe.Add(b, uint32(a)+1056))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cd) == 0) != 0 {
		goto e
	}
	if k|128 == 195 {
		goto e
	}
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = E
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bn
	F = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = E
	Fn1765(m, a+1040, a+272, a+256)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
F:
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = G
	H = 4681235076686544896
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = G
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = br
	Fn1710(m, a+1024, a+240, a+224)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(a)+1032))
	if l < 6 {
		goto f
	}
	ce = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	if base.B2i32(l == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ce) == 0) != 0 {
		goto f
	}
	if l|128 == 195 {
		goto f
	}
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = I
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bt
	J = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = I
	Fn1765(m, a+1008, a+208, a+192)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
G:
	K = 4684401945052446720
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = L
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = L
	Fn1710(m, a+3232, a+176, a+160)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bz
	goto E
e:
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bp
	goto F
f:
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bv
	goto G
c:
	bG = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bH
	goto B
d:
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bN
	goto C
u:
	bQ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bR
	Fn2465(m, a+1136, a+144)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto v
m:
	if base.F64_lt(l3, float64(5)) == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = 4684401395296632832
	e = a + 1104
	goto b
w:
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bW
	aH = Fn3800(m, a+128, a+112)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 1 {
		e = l2
		goto b
	}
	goto m
H:
	i = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = i
	W = 0
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = i
	*(*float64)(unsafe.Add(b, uint32(a)+1088)) = base.F64_add(l3, float64(-3))
	bX = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = i
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	Fn2467(m, a+1072, a+96, a+80, a+64)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(a)+1080))
	if o < 6 {
		goto g
	}
	cj = *(*float64)(unsafe.Add(b, uint32(a)+1072))
	if base.B2i32(o == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cj) == 0) != 0 {
		goto g
	}
	if o|128 == 195 {
		goto g
	}
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = X
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = b1
	Y = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = X
	Fn1765(m, a+1056, a+48, a+32)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
I:
	Z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = Z
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = b5
	aa = 4684402494808260608
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aa
	*(*int64)(unsafe.Add(b, uint32(a))) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = Z
	Fn1710(m, a+1104, a+16, a)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	e = a + 1104
	goto b
g:
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = b3
	goto I
}
func Fn590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var Z, b, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, r, s int32
	var t, am, an, ao, ap, aq, u, ar, as, at, au, av, aw, ax, ay, az int32
	var v, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, w, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, x, aU, aV, aW, aX, aY, aZ, y, a0, a1 int32
	var c, a2, a3, a4, a5, a6, a7, a8, a9, ba, n, o, bb, bc, bd, be int64
	var bf, bg, bh, bi, z, bj, bk, bl, bm, bn, bo, A, bp, bq, br, bs int64
	var bt, B, bu, e, bv, bw, bx, by, bz, bA, bB, bC, C, D, f, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, E, F, g, bL, bM, bN, bO, bP, bQ int64
	var G, H, bR, bS, bT, bU, I, k, J, bV, bW, bX, bY, bZ, b0, K int64
	var b1, b2, h, b3, b4, b5, b6, b7, b8, l, L, b9, ca, cb, cc, p int64
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, i, cm, cn, co, cp, cq, cr int64
	var cs, ct, d, N, cu, cv, cw, cx, cy, cz, O int64
	var cA, P, Q, j, R, q, S, cB, cC, T, U, V, W, X, Y float64
	Z = m.G0
	b = Z - 3408
	m.G0 = b
	if 33030144 <= uint32(b+1344) {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aa-(b+1344)) < 131073 {
		goto e
	}
	Fn1427(m, b+1344)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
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
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a3
	Fn3806(m, b+3392, b+912, 86328, 1497536)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if a4 != 1 {
		goto f
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	if base.F64_ne(cA, float64(30)) != 0 {
		goto f
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a6
	Fn3806(m, b+1312, b+896, 147208, 1497608)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ba
	Fn3806(m, b+3392, b+880, 159616, 1497680)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = n
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bc
	Fn582(m, b+1280, l2, b+864, b+848)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = be
	Fn3806(m, b+3392, b+832, 6328, 1497752)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bi
	Fn3806(m, b+1232, b+816, 177320, 1497824)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if 1 < uint64(z+-1) {
		goto l
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto g
	}
h:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bQ
	Fn3806(m, b+1200, b+768, 157000, 1497968)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
m:
	G = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = H
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = G
	Fn584(m, b+1264, l2, b+752, b+736)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bU
	aD = Fn3786(m, b+720, 172576, 4)
	a = m.M
	if aD != 0 {
		goto n
	}
	I = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = I
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = k
	J = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = k
	bV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = J
	Fn586(m, b+3392, l2, b+640, b+624, b+608, b+592, b+576)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if 1 < uint64(K+-1) {
		goto o
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto i
	}
j:
	cq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cr
	Fn3806(m, b+3392, b+384, 146088, 1499336)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ct
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[38]))
	aY = Fn3674(m, aW, 6)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	y = aY + aZ
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(y))) = aX + 784
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	N = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	Fn587(m, b+1248, b+368, l2, b+352, b+336, b+320, b+304)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a1 == 0 {
		goto p
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cz
q:
	m.G0 = b + 3408
	return
a:
	return
f:
	bn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bo
	Fn3806(m, b+3392, b+288, 148856, 1499408)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = A
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bp
	if A == 1 {
		r = b + 1312
		goto r
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = br
	Fn1523(m, b+3392, b+272)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	r = b + 3392
r:
	j = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
t:
	if t&33554432 == 0 {
		goto u
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bt
	Fn3806(m, b+1248, b+256, 146088, 1499480)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = B
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(l5))) = bu
	if base.I32_wrap_i64(B) != 7 {
		goto v
	}
	cB = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(cB) == 0 {
		goto b
	}
v:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[38]))
	ap = Fn3674(m, an, 6)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	u = ap + aq
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(u))) = ao + 786
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bA
	Fn590(m, b+3392, b+240, l2, b+224, b+208, b+192, b+176)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bC
	Fn3806(m, b+3392, b+160, 149136, 1499552)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = D
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l5))) = D
w:
	at = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if at != 7 {
		goto x
	}
	cC = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(cC) == 0 {
		goto b
	}
x:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = f
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	bF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bI
	Fn590(m, b+3392, b+144, l2, b+128, b+112, b+96, b+80)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bK
	Fn3806(m, b+3392, b+64, 149136, 1499552)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = F
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l5))) = F
	goto w
g:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bm
	Fn3806(m, b+1200, b+784, 206440, 1497896)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto m
l:
	if z == 0 {
		goto h
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bk
	ai = Fn3680(m, b+800)
	a = m.M
	if ai == 0 {
		goto h
	}
	goto g
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		s = 0
		goto y
	}
	R = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), R)), j)
	if base.F64_lt(q, float64(0)) != 0 {
		goto z
	}
	S = q
A:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(S))
y:
	t = s
	goto t
z:
	S = base.F64_add(q, R)
	goto A
u:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[38]))
	ay = Fn3674(m, aw, 6)
	a = m.M
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	v = ay + az
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(v))) = ax + 785
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bO
	Fn589(m, b+3392, b+48, l2, b+32, b+16, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
n:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[38]))
	aS = Fn3674(m, aQ, 6)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	x = aS + aT
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(x))) = aR + 785
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = i
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cp
	Fn589(m, b+1312, b+704, l2, b+688, b+672, b+656)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
i:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[38]))
	aI = Fn3674(m, aG, 6)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	w = aI + aJ
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(w))) = aH + 785
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b6
	Fn589(m, b+3392, b+544, l2, b+528, b+512, b+496)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b8
	Fn3806(m, b+3392, b+480, 177320, 1499192)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = l
	L = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = l
	if 1 < uint64(l+-1) {
		goto B
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) != 1 {
		goto c
	}
k:
	p = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = p
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cd
	if 1 < uint64(p+-1) {
		goto C
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) != 1 {
		goto d
	}
	goto b
o:
	if K == 0 {
		goto j
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b2
	aF = Fn3680(m, b+560)
	a = m.M
	if aF == 0 {
		goto j
	}
	goto i
c:
	cb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cc
	goto k
B:
	if l == 0 {
		goto c
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ca
	aM = Fn3680(m, b+464)
	a = m.M
	if aM != 0 {
		goto k
	}
	goto c
d:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ch
	Fn3806(m, b+1168, b+432, 209008, 1499264)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cl
	Fn591(m, b+1200, l2, b+416, b+400)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
C:
	if p == 0 {
		goto d
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cf
	aN = Fn3680(m, b+448)
	a = m.M
	if aN != 0 {
		goto b
	}
	goto d
p:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto q
}
func Fn609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aH, b, aI, aJ, O, e, p, P, s, aK, aL, aM, aN, aO, aP, t int32
	var aQ, Q, aR, aS, aT, aU, aV, aW, R, y, S, u, z, aX, T, U int32
	var A, aY, aZ, i, j, B, a0, a1, a2, V, a3, a4, a5, a6, a7, a8 int32
	var C, a9, ba, bb, bc, bd, o, be, d, W, X, bf, D, bg, Y, Z int32
	var aa, k, ab, E, bh, bi, bj, ac, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, ad, bt, ae, bu, af, bv, bw, bx, by, ag, v, ah, bz, w, bA int32
	var bB, bC, bD, bE, bF int32
	var c, bG, bH, ai, bI, bJ, bK, bL, f, l, aj, ak, bM, bN, bO, bP int64
	var bQ, bR, al, bS, bT, bU, bV, bW, bX, q, am, bY, bZ, b0, b1, n int64
	var b2, F, an, b3, b4, G, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int64
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, ao int64
	var cu, cv, cw, cx, cy, x, ap, cz, cA, aq, H, cB, cC, cD, g, ar int64
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, h, cQ, cR, as int64
	var at, au, cS, cT, cU, cV, I, cW, cX, cY, cZ, c0, av, aw, c1, c2 int64
	var c3, c4, c5, c6, c7, c8, ax int64
	var c9, da, ay, az, db, dc, dd, aA, de, r, df, dg, aB, dh, J, di float64
	var aC, aD, dj, K, aE, L, aF, dk, dl, N, aG float64
	_, _ = aM, aT
	aH = m.G0
	b = aH - 2912
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aI-(b+848)) < 131073 {
		goto j
	}
	Fn1427(m, b+848)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
j:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	bG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bH
	O = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = int64(*(*uint32)(unsafe.Add(a, uint32(b)+840)))
	if ai != 7 {
		t = O
		goto g
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	p = base.I32_trunc_sat_f64_u(c9)
	P = e + p
	s = int32(*(*uint16)(unsafe.Add(a, uint32(P)+6)))
	if s == 0 {
		t = p
		goto g
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bJ
	aK = Fn1796(m, b+576)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		t = p
		goto g
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = *(*int32)(unsafe.Add(a, _consts[39]))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aN+aO+s*24)+22)))
	if aP == 0 {
		goto v
	}
	t = p
g:
	bK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bL
	Fn1594(m, b+2896, b+560)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	da = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	Q = base.I32_trunc_sat_f64_u(da)
	aR = *(*int32)(unsafe.Add(a, uint32(e+Q)))
	R = O
	y = t
	S = Q
	u = 65536
	z = aR
w:
	aX = *(*int32)(unsafe.Add(a, _consts[40]))
	if z == 0 {
		goto x
	}
	T = e + l1
	U = e + y
	A = e + S
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[38]))
	i = R + e + 9
	j = aY
	B = e
	f = 0
y:
	if u != 65536 {
		goto z
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(a0) <= uint32(j) {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(a1) <= uint32(j) {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	l = *(*int64)(unsafe.Add(a, uint32(B+a2)))
	if l == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(l) {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = l
i:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bN
B:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(U)+6)))
	if u == a5 {
		goto d
	}
	if ai != 7 {
		goto C
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[40]))
	if a6 == aX {
		goto d
	}
C:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bR
	Fn1877(m, b+688, b+544, b+528)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(al+-1) {
		goto D
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+688))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) == 1 {
		goto d
	}
	h = f
b:
	af = j + 1
	if z != af {
		i = i + 12
		j = af
		B = B + 8
		f = h
		goto y
	}
x:
	cQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cR
	Fn3806(m, b+832, b+128, 120688, 1232864)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if as == 0 {
		goto k
	}
	if as != 7 {
		goto E
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.I32_trunc_sat_f64_u(dl) == 0 {
		goto k
	}
E:
	bw = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bw == 0 {
		goto F
	}
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = at
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = au
	cS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	Fn1559(m, b+816, b+112, 149608, b+96, 1232936, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
k:
	cU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cV
	Fn3806(m, b+2896, b+80, 154288, 1233008)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = I
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cW
	ag = e + l1
	N = *(*float64)(unsafe.Add(a, uint32(ag)+3688))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+3696)))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = base.I64_extend_i32_u(v)
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = N
	aG = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if I != 1 {
		goto G
	}
	w = base.B2i32(v == 1) & base.F64_eq(aG, N)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_s(w)
	if w == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bA == 0 {
		goto H
	}
	av = 7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = av
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aw
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c1
	Fn1559(m, b+2896, b+32, 154288, b+16, 1233080, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c4
m:
	c5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c6
	Fn581(m, b+2896, l1, b)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bD == 0 {
		goto I
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c8
J:
	m.G0 = b + 2912
	return
a:
	return
v:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = *(*int32)(unsafe.Add(a, _consts[39]))
	aW = *(*int32)(unsafe.Add(a, uint32(aU+aV+s*24)+8))
	R = aW + 8
	y = p
	S = 0
	u = s
	z = aS
	goto w
h:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ak
	goto i
z:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i+-1))))
	if a3&4 == 0 {
		h = f
		goto b
	}
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aj == 5 {
		h = f
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aj
	a4 = *(*int32)(unsafe.Add(a, uint32(i+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(a4)
	goto B
A:
	if l&4398046511104 != 0 {
		V = b + 2896
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto i
d:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bV
	C = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if C == 72 {
		goto K
	}
	if C != 7 {
		goto L
	}
	db = *(*float64)(unsafe.Add(a, uint32(l6)))
	if y != base.I32_trunc_sat_f64_u(db) {
		goto c
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(U)+6)))
	if u != a9 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i+-5)))
	dc = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if ba != base.I32_trunc_sat_f64_u(dc) {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+808))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bb != bc {
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(i+-1))))
	if bd&1 != 0 {
		goto c
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bX
	o = b + 768
	be = m.G0
	d = be - 48
	m.G0 = d
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	dd = *(*float64)(unsafe.Add(a, uint32(b+448)))
	X = W + base.I32_trunc_sat_f64_u(dd)
	bf = *(*int32)(unsafe.Add(a, uint32(X)+12))
	D = W + bf
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(X)+6)))
	if bg != 0 {
		goto M
	}
	Y = D + j*20
	aA = *(*float64)(unsafe.Add(a, uint32(Y)+8))
	q = int64(*(*uint8)(unsafe.Add(a, uint32(Y)+17)))
	if q != 58 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = q
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = aA
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = q
	am = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = am
	*(*int64)(unsafe.Add(a, uint32(d))) = am
	Fn3784(m, d+32, d)
	a = m.M
	bY = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(o))) = bZ
n:
	m.G0 = d + 48
O:
	co = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ct
	Fn3806(m, b+2896, b+368, 84000, 1673360)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	di = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = di
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ao
	cu = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	cw = *(*int64)(unsafe.Add(a, uint32(l6)))
	cx = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cv
	Fn2464(m, b+2896, b+352, b+336, b+320)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = x
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = x
	if 1 < uint64(x+-1) {
		goto P
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto o
	}
p:
	aE = *(*float64)(unsafe.Add(a, uint32(b)+752))
	H = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = aE
	if uint64(H+-1) < 2 {
		L = aE
		goto q
	}
	if H == 0 {
		h = f
		goto b
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cC
	br = Fn3680(m, b+288)
	a = m.M
	if br != 0 {
		goto r
	}
	h = f
	goto b
D:
	if al == 0 {
		h = f
		goto b
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bT
	a8 = Fn3680(m, b+512)
	a = m.M
	if a8 == 0 {
		h = f
		goto b
	}
	goto d
e:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cn
	goto O
c:
	cg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cj
	Fn2471(m, b+2896, b+432, b+416)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cl
	goto e
L:
	if C&-129 != 67 {
		goto c
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if b9 != 1 {
		goto c
	}
	ca = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cd
	Fn1679(m, b+2896, b+400, b+384)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cf
	goto e
K:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if b1 != 1 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_gt(r, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto s
	}
	k = base.I32_trunc_sat_f64_u(r)
Q:
	if 2147483646 < uint32(k) {
		goto t
	}
	if base.F64_ne(r, base.F64_convert_i32_u(k)) != 0 {
		goto t
	}
	df = *(*float64)(unsafe.Add(a, uint32(l6)))
	ab = base.I32_trunc_sat_f64_u(df)
	E = e + ab
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(bh) <= uint32(k) {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(bi) <= uint32(k) {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	n = *(*int64)(unsafe.Add(a, uint32(e+bj+k<<3)))
	if n == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(n) {
		goto R
	}
	G = 1
	J = base.F64_reinterpret_i64(n)
u:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = J
	goto e
M:
	Z = j << 3
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(D+j+Z&-64))))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = b0
	de = *(*float64)(unsafe.Add(a, uint32(D+Z+j&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(o))) = de
	goto n
N:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = q
	*(*float64)(unsafe.Add(a, uint32(o))) = aA
	goto n
s:
	if base.F64_gt(r, float64(0)) != 0 {
		goto S
	}
	aa = 0
T:
	k = aa
	goto Q
S:
	aa = -1
	goto T
t:
	b5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b8
	Fn2471(m, b+752, b+496, b+480)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto e
f:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(ab)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = an
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b3
	Fn2157(m, b+2896, b+464, k)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	dh = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	G = b4
	J = dh
	goto u
R:
	if n&4398046511104 == 0 {
		goto U
	}
	ac = b + 2896
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	dg = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	F = b2
	aB = dg
V:
	if base.I32_wrap_i64(F) != 0 {
		G = F
		J = aB
		goto u
	}
	goto f
U:
	F = int64(uint64(n)>>43) & 255
	aB = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto V
r:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(l1)
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[41]))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cD
	dk = *(*float64)(unsafe.Add(a, uint32(T)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = dk
	if f == 6 {
		goto W
	}
	bs = 0
	ad = Fn3674(m, bs, 6)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = ad + bt
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(ae))) = aZ + 942
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(ad)
W:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g
	ar = 7
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g
	cE = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	cG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	cM = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cP
	Fn1323(m, b+2896, b+272, l1, b+256, b+240, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	h = 6
	goto b
q:
	aF = float64(0)
	if base.F64_gt(L, aF)|base.F64_lt(L, aF) != 1 {
		h = f
		goto b
	}
	goto r
o:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if base.B2i32(aq == 0) == 0 {
		goto X
	}
	K = float64(0)
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = K
	L = K
	goto q
P:
	if x == 0 {
		goto p
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cA
	bq = Fn3680(m, b+304)
	a = m.M
	if bq == 0 {
		goto p
	}
	goto o
X:
	dj = *(*float64)(unsafe.Add(a, uint32(b)+784))
	K = base.F64_convert_i32_u(base.B2i32(aq != 7) | base.B2i32(base.I32_trunc_sat_f64_u(dj) != 0))
	goto Y
H:
	Fn3694(m, 42, 85048)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn3694(m, 42, 85048)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ah = base.I32_wrap_i64(I)
	if ah&-129 != 67 {
		goto Z
	}
	if v&127 == 67 {
		cX = *(*int64)(unsafe.Add(a, uint32(b)+840))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = cX
		cY = *(*int64)(unsafe.Add(a, uint32(b)+832))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = cY
		cZ = *(*int64)(unsafe.Add(a, uint32(b)+2896))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = cZ
		c0 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = c0
		bz = Fn3787(m, b+64, b+48)
		a = m.M
		w = bz
		goto l
	}
Z:
	if ah != v {
		*(*int64)(unsafe.Add(a, uint32(b)+824)) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+816)) = 0
		goto m
	}
	w = base.B2i32(base.I32_trunc_sat_f64_u(aG) == base.I32_trunc_sat_f64_u(N))
	goto l
I:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	goto J
}
func Fn994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aA, b, aB, aC, e, D, E, t, n, aD, aE, aF, aG, f, aH, o int32
	var F, G, aI, H, aJ, I, J, aK, p, g, K, aL, aM, L, q, N int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, O, aV, aW, aX, aY, aZ, a0, a1 int32
	var P, a2, a3, a4, a5, a6, a7, a8, Q, a9, R, k, S, ba, bb, bc int32
	var T, U, bd, V, be, W, bf, X, Y, i, Z, bg, bh, bi, bj, u int32
	var v, w int32
	var c, aa, l, bk, bl, x, bm, bn, bo, bp, bq, br, ab, bs, ac, ad int64
	var ae, af, bt, bu, bv, bw, bx, by, bz, bA, ag, ah, bB, bC, j, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, bL, y, bM, bN, bO, bP, bQ, bR, bS int64
	var bT, bU, bV, bW, r, ai, bX, bY, bZ, b0, b1, b2, b3, b4, b5, d int64
	var aj, ak, b6, b7, b8, b9, ca, cb, cc, al, cd, ce, z, A, am, an int64
	var ao, ap, cf, cg, ch, ci, cj, ck, cl, aq, cm, cn, co, cp, cq, ar int64
	var cr, cs, ct, as, at, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int64
	var cF int64
	var s, B, C, cG, cH, cI, cJ, au, av, cK, cL, aw, ax, ay, az, h float64
	var cM, cN, cO, cP, cQ, cR float64
	aA = m.G0
	b = aA - 3008
	m.G0 = b
	if 33030144 <= uint32(b+928) {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aB-(b+928)) < 131073 {
		goto g
	}
	Fn1427(m, b+928)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
g:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[8]))))
	t = D * 12
	n = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[9])))
	aD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[10])))
	if uint32(aD) <= uint32(n) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[9]))) = n + E
	aE = *(*int32)(unsafe.Add(a, _consts[11]))
	aF = 37
	*(*uint8)(unsafe.Add(a, uint32(aE+int32(uint32(n)>>4)))) = uint8(aF)
	f = n
p:
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aH+f))) = l1
	o = f + 32
	F = 0
q:
	G = 0
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	H = aI + o
	*(*uint8)(unsafe.Add(a, uint32(H+-16))) = uint8(G)
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(H+-24))) = aa
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	I = aJ + o
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(G)
	*(*int64)(unsafe.Add(a, uint32(I+-8))) = aa
	J = F + 2
	if 2 != J {
		o = o + 32
		F = J
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aK+f)+4)) = 2
	p = e + f
	s = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = s
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(p)+32)) = uint8(l)
	g = base.I32_wrap_i64(l)
	if uint32(g) < 3 {
		goto r
	}
	Fn3723(m, f)
	a = m.M
s:
	K = base.I32_trunc_sat_f64_u(s)
	if l != 7 {
		goto t
	}
	if K == 0 {
		goto d
	}
t:
	bk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bl
	Fn3806(m, b+2992, b+656, 86176, 1108592)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	L = e + aM
	C = *(*float64)(unsafe.Add(a, uint32(L)+296))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(L)+304)))
	x = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = base.I64_extend_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = C
	if x != 1 {
		goto u
	}
	if q != 1 {
		goto c
	}
	if base.F64_ne(B, C) != 0 {
		goto c
	}
h:
	bq = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bq
	br = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = br
	Fn3806(m, b+2992, b+608, 84560, 1108664)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cG
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ab
	bs = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bs
	Fn3806(m, b+896, b+592, 84576, 1108736)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ad
	ae = 4681032216791220224
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ac
	bt = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bu
	Fn2464(m, b+2992, b+576, b+560, b+544)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
i:
	if l != 7 {
		goto v
	}
	if base.I32_trunc_sat_f64_u(s) == 0 {
		goto e
	}
v:
	cb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cc
	Fn3806(m, b+2992, b+224, 91216, 1109096)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	if al == 0 {
		goto e
	}
	if al != 7 {
		goto w
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	if base.I32_trunc_sat_f64_u(cM) == 0 {
		goto e
	}
w:
	cd = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cd
	ce = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ce
	Fn3806(m, b+2992, b+208, 84560, 1109168)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	Fn3806(m, b+880, b+192, 84576, 1109240)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	am = 4681058055314472960
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = am
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	cf = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cg
	Fn2464(m, b+2992, b+176, b+160, b+144)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	Q = e + a8
	cN = *(*float64)(unsafe.Add(a, uint32(Q)+264))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+272)))
	ch = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ci
	R = 2
	Fn1511(m, b+2992, R)
	a = m.M
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ck
	cO = *(*float64)(unsafe.Add(a, uint32(b)+896))
	k = e + base.I32_trunc_sat_f64_u(cO)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(a9)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = cN
	cP = *(*float64)(unsafe.Add(a, uint32(b)+912))
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = cP
	cl = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(cl)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(R)
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	if S != 0 {
		goto x
	}
	ba = Fn3774(m, 92104)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(ba)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	cm = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = co
	Fn2020(m, b+2992, b+128, 1055600, b+112)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
y:
	bc = 0
	T = *(*int32)(unsafe.Add(a, _consts[38]))
	U = Fn3674(m, bc, 6)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	V = U + bd
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(V))) = T + 93
	be = 0
	W = Fn3674(m, be, 6)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	X = W + bf
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(X))) = T + 94
	Y = 4
	Fn1511(m, b+2992, Y)
	a = m.M
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cq
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+912))
	i = e + base.I32_trunc_sat_f64_u(cQ)
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 101057026
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 0
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = base.F64_convert_i32_u(U)
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = base.F64_convert_i32_u(W)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	if Z != 0 {
		goto z
	}
	bg = Fn3774(m, 92160)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(bg)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	cr = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ct
	Fn2020(m, b+2992, b+96, 1055744, b+80)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
A:
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = as
	at = 4680544583384301568
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = at
	cu = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	cw = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cx
	Fn1778(m, b+2992, b+64, b+48, b+32)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bj == 0 {
		goto B
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cB
	u = b + 16
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v < 6 {
		goto j
	}
	if v&2147483519 == 67 {
		goto j
	}
	cR = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.B2i32(v != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cR) != 0) != 0 {
		w = u
		goto C
	}
j:
	w = b
C:
	cC = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cD
D:
	m.G0 = b + 3008
	return
a:
	return
o:
	aG = Fn3696(m, E, 37)
	a = m.M
	f = aG
	goto p
b:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	aj = 4681041562640056320
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aj
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ak
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	ca = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ca
	Fn2469(m, b+912, b+288, b+272, b+256, b+240)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	goto i
E:
	h = float64(84128)
	d = j
	goto b
k:
	bG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bH
	Fn2465(m, b+896, b+496)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 2
	bI = *(*int64)(unsafe.Add(a, uint32(b)+904))
	cI = *(*float64)(unsafe.Add(a, uint32(b)+896))
	O = base.B2i32(bI != 1) | base.F64_ne(cI, float64(0))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(O)
	if O != 1 {
		goto F
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bK
	Fn2465(m, b+864, b+480)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 2
	bL = *(*int64)(unsafe.Add(a, uint32(b)+872))
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.B2i32(bL != 1) | base.F64_ne(cJ, float64(2)))
F:
	y = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = y
	bM = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bM
	if 1 < uint64(y+-1) {
		goto G
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+880))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto l
	}
f:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b5
	goto i
d:
	bz = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bz
	bA = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bA
	Fn3806(m, b+896, b+336, 84560, 1108808)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	Fn3806(m, b+864, b+320, 84576, 1108880)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bC
	j = 195
	if g != 7 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(s) != 0 {
		goto m
	}
	h = float64(552)
	d = j
	goto b
r:
	if l == 0 {
		goto d
	}
	goto s
c:
	if g == 6 {
		goto k
	}
	if g != 33 {
		goto d
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bw
	Fn1896(m, b+768, b+528)
	a = m.M
	bx = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = by
	aR = Fn3786(m, b+512, 26696, 8)
	a = m.M
	if aR != 0 {
		goto k
	}
	goto d
u:
	N = base.I32_wrap_i64(x)
	if N&-129 != 67 {
		goto H
	}
	if q&127 == 67 {
		goto I
	}
H:
	if N != q {
		goto c
	}
	if base.I32_trunc_sat_f64_u(B) == base.I32_trunc_sat_f64_u(C) {
		goto h
	}
	goto c
I:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bp
	aN = Fn3787(m, b+640, b+624)
	a = m.M
	if aN == 0 {
		goto c
	}
	goto h
m:
	switch g {
	case 0:
		goto J
	case 1:
		h = float64(216)
		d = j
		goto b
	case 2:
		goto E
	case 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32:
		goto n
	case 5:
		goto K
	case 33:
		goto L
	default:
	}
	if g == 67 {
		goto M
	}
	if g != 195 {
		goto n
	}
M:
	h = float64(2856)
	d = j
	goto b
n:
	h = float64(26712)
	d = j
	goto b
L:
	bD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bE
	Fn1896(m, b+2992, b+304)
	a = m.M
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	cH = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	h = cH
	d = bF
	goto b
K:
	h = float64(84144)
	d = j
	goto b
J:
	h = float64(536)
	d = j
	goto b
l:
	bP = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bP
	aX = 0
	bQ = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bQ
	Fn3806(m, b+848, b+448, 84560, 1108952)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bS
	Fn3806(m, b+2992, b+432, 84576, 1109024)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bT
	cK = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cK
	if g != 72 {
		goto N
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e+K)))
	aw = base.F64_convert_i32_u(a0)
	P = aX
O:
	ax = float64(91944)
	if base.F64_ne(aw, float64(1)) != 0 {
		goto P
	}
	ay = float64(91896)
Q:
	if P != 0 {
		goto R
	}
	az = ay
S:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = az
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = r
	ai = 4681045960686567424
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = r
	bX = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b1
	Fn2469(m, b+2992, b+400, b+384, b+368, b+352)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b3
	goto f
G:
	if y == 0 {
		goto f
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bO
	aW = Fn3680(m, b+464)
	a = m.M
	if aW == 0 {
		goto f
	}
	goto l
N:
	bU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bV
	Fn2465(m, b+2992, b+416)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	cL = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	aw = cL
	P = base.B2i32(bW != 1)
	goto O
P:
	ay = ax
	goto Q
R:
	az = ax
	goto S
x:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(S)
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(Z)
	goto A
B:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cF
	goto D
}
func Fn1060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, q, d, h, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var r, s, t, i, f, aA, aB, aC, e, g, u, aD, aE, aF, aG, aH int32
	var aI, aJ, aK int32
	var c, aL, aM, v, aN, aO, aP, aQ, w, aR, aS, aT, aU, x, y, z int64
	var aV, aW, A, aX, aY, aZ, a0, B, C, D, a1, a2, a3, a4, j, a5 int64
	var a6, a7, E, F, a8, a9, ba, bb, bc, bd, be, bf, G, bg, bh, H int64
	var I, bi, bj, bk, J, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int64
	var bw, bx, K, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int64
	var bL, bM, bN, L, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int64
	var b0, b1, b2, N, O, P, Q, R, b3, b4, b5, b6, b7, b8, b9, k int64
	var l, n, o, ca, cb, cc, cd, S int64
	var p, T, ce, cf, cg, ch, ci, U, V, W, X, cj, ck, cl, cm, cn float64
	Y = m.G0
	b = Y - 3264
	m.G0 = b
	if 33030144 <= uint32(b+1200) {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Z-(b+1200)) < 131073 {
		goto d
	}
	Fn1427(m, b+1200)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	c = 0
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
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	d = q + l1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3008)))
	p = *(*float64)(unsafe.Add(a, uint32(d)+3000))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = base.I64_extend_i32_u(h) & 255
	if 1 < uint32((h+-1)&255) {
		goto k
	}
	T = float64(0)
	if base.F64_gt(p, T)|base.F64_lt(p, T) == 1 {
		goto e
	}
b:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	m.G0 = b + 3264
	return
a:
	return
e:
	v = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3024)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = v
	ce = *(*float64)(unsafe.Add(a, uint32(d)+3016))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = ce
	if v == 0 {
		goto l
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aQ
	Fn1559(m, b+3248, b+800, 92320, b+784, 1245752, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	w = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3024)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = w
	cf = *(*float64)(unsafe.Add(a, uint32(d)+3016))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = cf
	if w == 0 {
		goto m
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aU
	Fn1559(m, b+3248, b+768, 92336, b+752, 1245824, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3040)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = x
	cg = *(*float64)(unsafe.Add(a, uint32(d)+3032))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = cg
	if x == 0 {
		goto n
	}
	y = 4684705960017526784
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = z
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = z
	Fn1559(m, b+3248, b+736, 122360, b+720, 1245896, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	A = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3040)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = A
	ch = *(*float64)(unsafe.Add(a, uint32(d)+3032))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ch
	if A == 0 {
		goto o
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a0
	Fn1559(m, b+3248, b+704, 140880, b+688, 1245968, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3040)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = B
	ci = *(*float64)(unsafe.Add(a, uint32(d)+3032))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = ci
	if B == 0 {
		goto p
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = C
	D = 7
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = D
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = D
	Fn1559(m, b+3248, b+672, 140864, b+656, 1246040, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a4
	Fn3806(m, b+1104, b+640, 88496, 1246112)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = j
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(l2))) = a5
	if 1 < uint64(j+-1) {
		goto q
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto f
	}
g:
	b1 = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b1
	b2 = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b2
	Fn3806(m, b+1088, b+160, 92344, 1246616)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	Fn3806(m, b+1056, b+144, 140752, 1246688)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(l1)
	P = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = Q
	R = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3024)))
	cn = *(*float64)(unsafe.Add(a, uint32(d)+3016))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn2469(m, b+3248, b+128, b+112, b+96, b+80)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
r:
	b8 = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b8
	b9 = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b9
	Fn3806(m, b+3248, b+64, 92344, 1246760)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	Fn3806(m, b+3248, b+48, 159408, 1246832)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = n
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	cc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cd
	Fn2464(m, b+3248, b+32, b+16, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
k:
	if h&255 == 0 {
		goto b
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aM
	ab = Fn3680(m, b+816)
	a = m.M
	if ab == 0 {
		goto b
	}
	goto e
h:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b0
	Fn2464(m, b+3248, b+208, b+192, b+176)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto r
i:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bU
	goto h
c:
	bH = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bH
	bI = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bI
	Fn3806(m, b+976, b+304, 92344, 1246544)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3024)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bJ
	cm = *(*float64)(unsafe.Add(a, uint32(d)+3016))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = cm
	r = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	s = 72
	t = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[8]))))
	i = r * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	if uint32(aA) <= uint32(f) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9]))) = f + t
	aB = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(aB+int32(uint32(f)>>4)))) = uint8(s)
	e = f
t:
	g = q + e
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e + 16
	u = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	bK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bL
	Fn3768(m, e, u, b+288)
	a = m.M
	bM = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bN
	Fn3768(m, e, 1, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(e)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bS
	Fn1776(m, b+992, b+256, b+240, b+224)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto i
p:
	Fn3694(m, 42, 85048)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn3694(m, 42, 85048)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn3694(m, 42, 85048)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn3694(m, 42, 85048)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn3694(m, 42, 85048)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	E = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = E
	Fn3806(m, b+1072, b+608, 145608, 1246184)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = a9
	ba = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ba
	bb = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bb
	Fn3806(m, b+1040, b+592, 92344, 1246256)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bd
	Fn3806(m, b+1024, b+576, 140752, 1246328)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if am != 6 {
		goto u
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bf
	Fn1927(m, b+848, b+448)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(G+-1) {
		goto v
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+848))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto j
	}
	goto c
q:
	if j == 0 {
		goto g
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a7
	ai = Fn3680(m, b+624)
	a = m.M
	if ai == 0 {
		goto g
	}
	goto f
u:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bv
	Fn3806(m, b+928, b+560, 86128, 1680056)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bw
	bx = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bx
	Fn3806(m, b+912, b+544, 92344, 1680128)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	cl = *(*float64)(unsafe.Add(a, uint32(d)+3016))
	K = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3024)))
	by = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = cl
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = K
	Fn3633(m, b+1008, b+528, b+512, b+496, b+480, b+464)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto h
j:
	H = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = H
	Fn3806(m, b+3248, b+416, 86128, 1246400)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bi
	cj = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = cj
	bj = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bj
	bk = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bk
	Fn3806(m, b+944, b+400, 92344, 1246472)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	ck = *(*float64)(unsafe.Add(a, uint32(d)+3016))
	J = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3024)))
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ck
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = J
	Fn3633(m, b+992, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto i
v:
	if G == 0 {
		goto c
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bh
	an = Fn3680(m, b+432)
	a = m.M
	if an == 0 {
		goto c
	}
	goto j
s:
	aC = Fn3696(m, t, s)
	a = m.M
	e = aC
	goto t
}
func Fn1102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bh, b, bi, bj, bk, bl, bm, D, E, F, bn, bo, G, H, I, bp int32
	var bq, J, K, L, br, N, O, bs, P, bt, bu, Q, R, S, bv, T int32
	var U, bw, V, bx, by, W, X, Y, Z, aa, bz, bA, bB, ab, ac, ad int32
	var ae, af, bC, ag, ah, bD, bE, bF, bG, bH, ai, aj, ak, bI, al, bJ int32
	var bK, bL int32
	var d, am, bM, bN, bO, bP, bQ, bR, an, bS, bT, bU, n, bV, bW, ao int64
	var ap, bX, bY, bZ, b0, b1, b2, b3, aq, b4, b5, b6, ar, as, b7, b8 int64
	var at, b9, ca, cb, cc, cd, au, ce, cf, cg, ch, ci, av, cj, ck, aw int64
	var cl, cm, cn, q, co, cp, cq, ax, ay, cr, cs, az, ct, cu, cv, aA int64
	var cw, cx, cy, aB, aC, cz, cA, aD, aE, cB, cC, cD, cE, cF, cG, aF int64
	var aG, aH, aI, cH, cI, cJ, cK, cL, cM, aJ, aK, r, s, aL, aM, cN int64
	var cO, aN int64
	var cP, g, aO, t, aP, h, aQ, u, aR, c, i, aS, v, aT, cQ, e float64
	var aU, w, aV, cR, aW, j, aX, x, aY, cS, f, aZ, y, a0, cT, a1 float64
	var k, a2, z, a3, a4, A, a5, a6, a7, a8, l, a9, B, ba, bb, C float64
	var bc, bd, be, o, p, bf, bg float64
	_, _ = bn, bI
	bh = m.G0
	b = bh - 2848
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bi-(b+800)) < 131073 {
		goto g
	}
	Fn1427(m, b+800)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
j:
	am = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if am != 7 {
		goto k
	}
	cP = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cP) == 0 {
		goto c
	}
k:
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bN
	Fn3806(m, b+768, b+528, 147936, 1521296)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bR
	Fn3806(m, b+672, b+512, 148232, 1521368)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = an
	bS = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bS
	if an == 1 {
		D = b + 768
		goto l
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bU
	Fn1523(m, b+672, b+496)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	D = b + 672
l:
	g = *(*float64)(unsafe.Add(a, uint32(D)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
n:
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bn = base.B2i32(n == 1)
	if n == 1 {
		G = l2
		goto o
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bW
	Fn1523(m, b+656, b+480)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	G = b + 656
o:
	h = *(*float64)(unsafe.Add(a, uint32(G)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
q:
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	if n != 1 {
		goto r
	}
	if base.F64_eq(c, base.F64_convert_i32_s(I&F)) != 0 {
		goto s
	}
r:
	if am == 0 {
		goto t
	}
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ao
	ap = 4684333225575710720
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ap
	bX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ao
	Fn1777(m, b+720, b+336, b+320, 652843861)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if bZ == 1 {
		J = b + 720
		goto u
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b1
	Fn1523(m, b+672, b+304)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	J = b + 672
u:
	i = *(*float64)(unsafe.Add(a, uint32(J)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
w:
	if n == 1 {
		e = c
		goto x
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b3
	Fn1523(m, b+656, b+288)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+656))
	e = cQ
x:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto y
	}
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
z:
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_s(O | L)
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	Fn1559(m, b+736, b+272, 148232, b+256, 1521440, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(b)+792)))
	if ar != 7 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 2
	cR = *(*float64)(unsafe.Add(a, uint32(b)+784))
	P = base.I32_trunc_sat_f64_u(cR)
	if P != 0 {
		goto B
	}
	aW = float64(0)
C:
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = aW
	if P != 0 {
		goto h
	}
b:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cA
	bd = *(*float64)(unsafe.Add(a, uint32(l1)))
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	be = *(*float64)(unsafe.Add(a, uint32(l3)))
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aE != 1 {
		goto D
	}
	if aD != 1 {
		goto d
	}
	if base.F64_eq(bd, be) != 0 {
		goto c
	}
d:
	cF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cG
	Fn3806(m, b+672, b+112, 5712, 1521728)
	a = m.M
	bE = m.ExcPending
	if bE == 0 {
		aF = *(*int64)(unsafe.Add(a, uint32(b)+680))
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = aF
		aG = *(*int64)(unsafe.Add(a, uint32(b)+672))
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = aG
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aF
		*(*int64)(unsafe.Add(a, uint32(l1))) = aG
		goto j
	}
a:
	return
c:
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	p = *(*float64)(unsafe.Add(a, uint32(l3)))
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aI != 1 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
	ai = base.B2i32(aH != 1) | base.F64_ne(o, p)
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(ai)
	if ai != 0 {
		goto e
	}
f:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	m.G0 = b + 2848
	return
F:
	Fn3694(m, 42, 85048)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn3694(m, 42, 85048)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn3694(m, 42, 85048)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		E = 0
		goto H
	}
	aO = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), aO)), g)
	if base.F64_lt(t, float64(0)) != 0 {
		goto I
	}
	aP = t
J:
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aP))
H:
	F = E
	goto n
I:
	aP = base.F64_add(t, aO)
	goto J
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		H = 0
		goto K
	}
	aQ = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aQ)), h)
	if base.F64_lt(u, float64(0)) != 0 {
		goto L
	}
	aR = u
M:
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aR))
K:
	I = H
	goto q
L:
	aR = base.F64_add(u, aQ)
	goto M
s:
	av = int64(*(*uint32)(unsafe.Add(a, uint32(b)+792)))
	if av == 7 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = 4607182418800017408
O:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ck
	Fn3806(m, b+672, b+464, 148232, 1521584)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aw
	cl = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cl
	if aw == 1 {
		W = b + 720
		goto P
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cn
	Fn1523(m, b+672, b+448)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	W = b + 672
P:
	k = *(*float64)(unsafe.Add(a, uint32(W)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto Q
	}
	Y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
R:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto S
	}
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
T:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 2
	if base.F64_ne(c, base.F64_convert_i32_s(aa&Y)) != 0 {
		goto U
	}
	a6 = float64(0)
V:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = a6
W:
	q = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = q
	co = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = co
	if 1 < uint64(q+-1) {
		goto X
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) == 1 {
		goto i
	}
	goto b
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		K = 0
		goto Y
	}
	aS = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aS)), i)
	if base.F64_lt(v, float64(0)) != 0 {
		goto Z
	}
	aT = v
aa:
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aT))
Y:
	L = K
	goto w
Z:
	aT = base.F64_add(v, aS)
	goto aa
y:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		N = 0
		goto ab
	}
	aU = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), aU)), e)
	if base.F64_lt(w, float64(0)) != 0 {
		goto ac
	}
	aV = w
ad:
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aV))
ab:
	O = N
	goto z
ac:
	aV = base.F64_add(w, aU)
	goto ad
h:
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = as
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b8
	at = 4684333225575710720
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	Fn1777(m, b+688, b+240, b+224, 652843861)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if b9 == 1 {
		Q = b + 688
		goto ae
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cb
	Fn1523(m, b+672, b+208)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Q = b + 672
ae:
	j = *(*float64)(unsafe.Add(a, uint32(Q)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto af
	}
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
ag:
	if n == 1 {
		f = c
		goto ah
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cd
	Fn1523(m, b+656, b+192)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+656))
	f = cS
ah:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto ai
	}
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_s(U | S)
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = au
	ce = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = au
	cg = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cg
	Fn1559(m, b+704, b+176, 148232, b+160, 1521512, 1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ci
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4607182418800017408
	if ar == 0 {
		goto G
	}
	goto h
B:
	aW = float64(1)
	goto C
af:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		R = 0
		goto ak
	}
	aX = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), aX)), j)
	if base.F64_lt(x, float64(0)) != 0 {
		goto al
	}
	aY = x
am:
	R = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aY))
ak:
	S = R
	goto ag
al:
	aY = base.F64_add(x, aX)
	goto am
ai:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		T = 0
		goto an
	}
	aZ = float64(4.294967296e+09)
	y = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), aZ)), f)
	if base.F64_lt(y, float64(0)) != 0 {
		goto ao
	}
	a0 = y
ap:
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a0))
an:
	U = T
	goto aj
ao:
	a0 = base.F64_add(y, aZ)
	goto ap
N:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 2
	cT = *(*float64)(unsafe.Add(a, uint32(b)+784))
	V = base.I32_trunc_sat_f64_u(cT)
	if V != 0 {
		goto aq
	}
	a1 = float64(0)
ar:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = a1
	if V == 0 {
		goto W
	}
	goto O
aq:
	a1 = float64(1)
	goto ar
Q:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		X = 0
		goto as
	}
	a2 = float64(4.294967296e+09)
	z = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), a2)), k)
	if base.F64_lt(z, float64(0)) != 0 {
		goto at
	}
	a3 = z
au:
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a3))
as:
	Y = X
	goto R
at:
	a3 = base.F64_add(z, a2)
	goto au
S:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		Z = 0
		goto av
	}
	a4 = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), a4)), c)
	if base.F64_lt(A, float64(0)) != 0 {
		goto aw
	}
	a5 = A
ax:
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a5))
av:
	aa = Z
	goto T
aw:
	a5 = base.F64_add(A, a4)
	goto ax
U:
	a6 = float64(1)
	goto V
i:
	if av == 0 {
		goto F
	}
	ax = 4684333225575710720
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ax
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ay
	cr = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ay
	Fn1777(m, b+672, b+416, b+400, 652843861)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = az
	ct = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ct
	if az == 1 {
		ab = b + 688
		goto ay
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cv
	Fn1523(m, b+656, b+384)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ab = b + 656
ay:
	l = *(*float64)(unsafe.Add(a, uint32(ab)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto az
	}
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
aA:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto aB
	}
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
aC:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_s(af | ad)
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aA
	cw = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aA
	cy = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cy
	Fn1559(m, b+672, b+368, 148232, b+352, 1521656, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aB
	goto b
X:
	if q == 0 {
		goto b
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cq
	bz = Fn3680(m, b+432)
	a = m.M
	if bz == 0 {
		goto b
	}
	goto i
az:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		ac = 0
		goto aD
	}
	a9 = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), a9)), l)
	if base.F64_lt(B, float64(0)) != 0 {
		goto aE
	}
	ba = B
aF:
	ac = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ba))
aD:
	ad = ac
	goto aA
aE:
	ba = base.F64_add(B, a9)
	goto aF
aB:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		ae = 0
		goto aG
	}
	bb = float64(4.294967296e+09)
	C = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), bb)), c)
	if base.F64_lt(C, float64(0)) != 0 {
		goto aH
	}
	bc = C
aI:
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bc))
aG:
	af = ae
	goto aC
aH:
	bc = base.F64_add(C, bb)
	goto aI
D:
	ag = base.I32_wrap_i64(aD)
	ah = base.I32_wrap_i64(aE)
	if ah&-129 != 67 {
		goto aJ
	}
	if ag&-129 == 67 {
		goto aK
	}
aJ:
	if ah != ag {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bd) != base.I32_trunc_sat_f64_u(be) {
		goto d
	}
	goto c
aK:
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cE
	bD = Fn3787(m, b+144, b+128)
	a = m.M
	if bD != 0 {
		goto c
	}
	goto d
e:
	cL = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cL
	cM = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cM
	Fn3806(m, b+752, b+64, 84560, 1521800)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	Fn3806(m, b+672, b+48, 84576, 1521872)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = s
	aL = 4686462154964992000
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aL
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	cN = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cO
	Fn2464(m, b+672, b+32, b+16, b)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto f
E:
	aj = base.I32_wrap_i64(aH)
	ak = base.I32_wrap_i64(aI)
	if ak&-129 != 67 {
		goto aL
	}
	if aj&-129 == 67 {
		goto aM
	}
aL:
	if ak == aj {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = 4607182418800017408
	goto e
aM:
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cK
	al = Fn3787(m, b+96, b+80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
	if al != 0 {
		goto aO
	}
	bg = float64(1)
aP:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bg
	if al != 0 {
		goto f
	}
	goto e
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
	bI = base.B2i32(base.I32_trunc_sat_f64_u(o) != base.I32_trunc_sat_f64_u(p))
	if base.I32_trunc_sat_f64_u(o) != base.I32_trunc_sat_f64_u(p) {
		goto aQ
	}
	bf = float64(0)
aR:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bf
	if base.I32_trunc_sat_f64_u(o) != base.I32_trunc_sat_f64_u(p) {
		goto e
	}
	goto f
aQ:
	bf = float64(1)
	goto aR
aO:
	bg = float64(0)
	goto aP
}
func Fn1435(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bS, b, bT, bU, S, h, ap, u, aq, ar, bV, k, o, bW, bX, bY int32
	var T, bZ, as, U, v, b0, b1, at, b2, b3, b4, b5, au, av, V, w int32
	var b6, b7, b8, aw, b9, l, p, ca, cb, cc, W, cd, ax, X, x, ce int32
	var cf, ay, cg, ch, ci, cj, y, ck, cl, az, z, aA, A, Y, aB, aC int32
	var cm, aD, aE, aF, cn, B, aG, co, aH, aI, Z, C, cp, cq, cr, cs int32
	var D, ct, cu, aJ, aK, E, aa, aL, aM, cv, aN, aO, aP, cw, cx, cy int32
	var cz, aQ, cA, aR, cB, cC, cD, cE, cF, aS, cG, aT, cH, F, aU, aV int32
	var ab, G, cI, cJ, cK, cL, q, cM, aW, H, aX, aY, cN, n, cO, cP int32
	var cQ, cR, aZ, a0, ac, I, cS, cT, cU, r, J, a1, cV, cW, cX, a2 int32
	var a3, ad, K, cY, cZ, c0, s, L, a4, c1, c2, a5, a6, ae, N, c3 int32
	var c4, c5, t, O, a7, c6, c7, a8, c8, c9, da, db, dc, dd, de int32
	var c, df, dg, a9, af, dh, di, ba, bb, ag, bc, ah, bd, be, P, bf int64
	var bg, bh, dj, dk, dl, bi, ai, dm, dn, bj, bk, aj, bl, ak, bm, bn int64
	var Q, bo, bp, bq, do, br, dp, bs, bt, bu, bv, i, dq, dr, bw, bx int64
	var by, ds, dt, du, j, dv, R, bz, al, bA, bB, bC, dw, dx, bD, dy int64
	var dz, dA, dB, bE, bF, bG, dC, dD, dE, dF, e, bH, dG, dH, dI, dJ int64
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, bI, dT, dU, f, bJ, dV, dW int64
	var dX, dY, dZ, d0, d1, d2, d3, bK, d4, d5, d6, d7, d8, bL, bM, d9 int64
	var ea int64
	var eb, d, ec, bN, bO, bP, ed, am, an, ao, bQ, ee, g, bR, ef float64
	_, _, _, _, _, _, _ = bX, b2, b5, cb, cg, cj, dc
	bS = m.G0
	b = bS - 6944
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bT-(b+800)) < 131073 {
		goto d
	}
	Fn1427(m, b+800)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
d:
	c = 0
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
	eb = *(*float64)(unsafe.Add(a, uint32(l1)))
	S = base.I32_trunc_sat_f64_u(eb) << 4
	d = *(*float64)(unsafe.Add(a, uint32(S)+uint32(_consts[46])))
	h = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[47])))
	ap = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[48])))
	switch ap {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	case 5:
		goto E
	default:
	case 8:
		goto F
	case 9:
		goto G
	case 10:
		goto H
	}
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = d
	if ap == 7 {
		goto I
	}
	bR = float64(0)
J:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bR
	bL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bL
	bM = 2
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b))) = ea
	Fn1436(m, l0, b+16, b)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
b:
	m.G0 = b + 6944
	return
a:
	return
e:
	a8 = 33030144
	if uint32(a8) <= uint32(b+2848) {
		goto f
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(c8-(b+2848)) < 131073 {
		goto f
	}
	Fn1427(m, b+2848)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
f:
	if uint32(a8) <= uint32(b+4896) {
		goto g
	}
	da = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(da-(b+4896)) < 131073 {
		goto g
	}
	Fn1427(m, b+4896)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
g:
	*(*float64)(unsafe.Add(a, _consts[46])) = d
	dc = 0
	*(*int64)(unsafe.Add(a, _consts[48])) = 6
	ef = *(*float64)(unsafe.Add(a, _consts[49]))
	if 33030144 <= uint32(b+4896) {
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dd-(b+4896)) < 131073 {
		goto h
	}
	Fn1427(m, b+4896)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
h:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(ef), int32(1))
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = bQ
	goto b
H:
	if 33030144 <= uint32(b+4896) {
		goto i
	}
	cD = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cD-(b+4896)) < 131073 {
		goto i
	}
	Fn1427(m, b+4896)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
i:
	cF = *(*int32)(unsafe.Add(a, _consts[50]))
	aS = base.I32_trunc_sat_f64_u(d)
	if uint32(cF) <= uint32(aS) {
		goto j
	}
	cG = *(*int32)(unsafe.Add(a, _consts[51]))
	j = *(*int64)(unsafe.Add(a, uint32(cG+aS<<3)))
	if j == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(j) {
		goto K
	}
	ao = base.F64_reinterpret_i64(j)
	al = 1
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*float64)(unsafe.Add(a, uint32(l0))) = ao
	goto b
G:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = d
	bw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bw
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bx
	by = 2
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	ds = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ds
	Fn1436(m, b+624, b+64, b+48)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = du
	Fn3692(m, b+32)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if 33030144 <= uint32(b+4896) {
		goto l
	}
	cx = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cx-(b+4896)) < 131073 {
		goto l
	}
	Fn1427(m, b+4896)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
l:
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(l0))) = bv
	cz = *(*int32)(unsafe.Add(a, _consts[52]))
	aQ = base.I32_trunc_sat_f64_u(d)
	if uint32(cz) <= uint32(aQ) {
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, _consts[53]))
	i = *(*int64)(unsafe.Add(a, uint32(cA+aQ<<3)))
	if i == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(i) {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = i
m:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dr
	goto b
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	bO = float64(0)
	if base.F64_ne(d, bO) != 0 {
		goto M
	}
	bP = bO
N:
	*(*float64)(unsafe.Add(a, uint32(l0))) = bP
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
z:
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(l0))) = bu
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
	*(*float64)(unsafe.Add(a, uint32(l0))) = bN
	goto b
D:
	B = base.I32_trunc_sat_f64_u(d)
	aG = h + 4
	if uint32(aG) < 8193 {
		goto O
	}
	co = Fn3696(m, aG, 195)
	a = m.M
	D = co
o:
	ct = 0
	cu = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = cu + D
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h
	if h == ct {
		goto P
	}
	base.MemoryCopy(m, aJ+4, B, h)
P:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = base.F64_convert_i32_u(D)
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	ec = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	if B == 0 {
		goto p
	}
	bs = *(*int64)(unsafe.Add(a, uint32(B+-8)))
	aK = int32(1) << (uint(base.I32_wrap_i64(bs)) % 32)
	E = B - aK
	aa = int32(int64(base.I32_wrap_i64(int64(uint64(bs)>>5))) + int64(aK))
	if 32768 < uint32(aa+4) {
		goto Q
	}
	aL = 32 - base.I32_clz(aa+3)
	aM = aL & 65535 << 2
	cv = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(E+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aL)&65535)%64))+-4))) = cv
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[56]))) = E
R:
	bN = ec
	bt = dp
	goto n
C:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	goto b
E:
	u = h << 1
	aq = u + 4
	if uint32(aq) < 8193 {
		goto S
	}
	ar = 67
	bV = m.G0
	k = bV - 32
	m.G0 = k
	o = aq
q:
	bW = *(*int32)(unsafe.Add(a, _consts[57]))
	if bW != 0 {
		goto T
	}
	Fn3698(m)
	a = m.M
	goto q
c:
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[1]))
	az = cl + y
	*(*int32)(unsafe.Add(a, uint32(az))) = h
	z = base.I32_trunc_sat_f64_u(d)
	if u == ck {
		goto U
	}
	base.MemoryCopy(m, az+4, z, u)
U:
	if z == 0 {
		goto r
	}
	br = *(*int64)(unsafe.Add(a, uint32(z+-8)))
	aA = int32(1) << (uint(base.I32_wrap_i64(br)) % 32)
	A = z - aA
	Y = int32(int64(base.I32_wrap_i64(int64(uint64(br)>>5))) + int64(aA))
	if 32768 < uint32(Y+4) {
		goto V
	}
	aB = 32 - base.I32_clz(Y+3)
	aC = aB & 65535 << 2
	cm = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(A+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aB)&65535)%64))+-4))) = cm
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[56]))) = A
W:
	bN = base.F64_convert_i32_u(y)
	bt = 67
	goto n
S:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u+11)>>3))+uint32(_consts[58]))))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[8]))))
	V = au * 12
	w = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[9])))
	b6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[10])))
	if uint32(b6) <= uint32(w) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[9]))) = w + av
	b7 = *(*int32)(unsafe.Add(a, _consts[11]))
	b8 = 67
	*(*uint8)(unsafe.Add(a, uint32(b7+int32(uint32(w)>>4)))) = uint8(b8)
	y = w
	goto c
Y:
	y = at
	goto c
Z:
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = b3
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	dj = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(dj) >> 20)
	b4 = *(*int32)(unsafe.Add(a, _consts[61]))
	b5 = Fn3668(m, b4, 33562026, k)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.G0 = k + 32
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[9]))) = v + as
	b1 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(v)>>4)))) = uint8(ar)
	at = v
	goto s
T:
	bX = 0
	df = *(*int64)(unsafe.Add(a, _consts[62]))
	dg = *(*int64)(unsafe.Add(a, _consts[63]))
	a9 = df + dg
	af = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	dh = *(*int64)(unsafe.Add(a, _consts[65]))
	if dh < 51 {
		ah = af
		goto ab
	}
	di = *(*int64)(unsafe.Add(a, _consts[66]))
	ba = di << 1
	bb = 134217728
	if ba < bb {
		goto ac
	}
	ag = bb
ad:
	if af < ag {
		goto ae
	}
	bc = af
af:
	ah = bc
ab:
	bd = 134217728
	be = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
	if uint64(be) < uint64(bd) {
		goto ag
	}
	P = 0
ah:
	bf = 1048576
	if uint64(bf) < uint64(P) {
		goto ai
	}
	bg = bf
aj:
	if uint64(P) < uint64(ah) {
		goto ak
	}
	bh = ah
al:
	if a9 < bh {
		goto am
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn3717(m, a9)
	a = m.M
am:
	if uint32(o) < 8193 {
		goto an
	}
	bY = Fn3718(m, o, ar)
	a = m.M
	at = bY
	goto s
ac:
	ag = ba
	goto ad
ae:
	bc = ag
	goto af
ag:
	P = int64(uint64(bd-be) >> 2)
	goto ah
ai:
	bg = P
	goto aj
ak:
	bh = bg
	goto al
an:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[58]))))
	bZ = Fn3716(m, T)
	a = m.M
	if bZ == 0 {
		goto Z
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[8]))))
	U = T * 12
	v = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[9])))
	b0 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[10])))
	if uint32(b0) <= uint32(v) {
		o = as
		goto q
	}
	goto aa
X:
	aw = 67
	b9 = m.G0
	l = b9 - 32
	m.G0 = l
	p = av
t:
	ca = *(*int32)(unsafe.Add(a, _consts[57]))
	if ca != 0 {
		goto ao
	}
	Fn3698(m)
	a = m.M
	goto t
ap:
	y = ay
	goto c
aq:
	cg = 0
	ch = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = ch
	*(*int32)(unsafe.Add(a, uint32(l))) = p
	do = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(do) >> 20)
	ci = *(*int32)(unsafe.Add(a, _consts[61]))
	cj = Fn3668(m, ci, 33562026, l)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.G0 = l + 32
	goto ap
ar:
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[9]))) = x + ax
	cf = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(cf+int32(uint32(x)>>4)))) = uint8(aw)
	ay = x
	goto u
ao:
	cb = 0
	dk = *(*int64)(unsafe.Add(a, _consts[62]))
	dl = *(*int64)(unsafe.Add(a, _consts[63]))
	bi = dk + dl
	ai = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	dm = *(*int64)(unsafe.Add(a, _consts[65]))
	if dm < 51 {
		ak = ai
		goto as
	}
	dn = *(*int64)(unsafe.Add(a, _consts[66]))
	bj = dn << 1
	bk = 134217728
	if bj < bk {
		goto at
	}
	aj = bk
au:
	if ai < aj {
		goto av
	}
	bl = ai
aw:
	ak = bl
as:
	bm = 134217728
	bn = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
	if uint64(bn) < uint64(bm) {
		goto ax
	}
	Q = 0
ay:
	bo = 1048576
	if uint64(bo) < uint64(Q) {
		goto az
	}
	bp = bo
aA:
	if uint64(Q) < uint64(ak) {
		goto aB
	}
	bq = ak
aC:
	if bi < bq {
		goto aD
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn3717(m, bi)
	a = m.M
aD:
	if uint32(p) < 8193 {
		goto aE
	}
	cc = Fn3718(m, p, aw)
	a = m.M
	ay = cc
	goto u
at:
	aj = bj
	goto au
av:
	bl = aj
	goto aw
ax:
	Q = int64(uint64(bm-bn) >> 2)
	goto ay
az:
	bp = Q
	goto aA
aB:
	bq = bp
	goto aC
aE:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[58]))))
	cd = Fn3716(m, W)
	a = m.M
	if cd == 0 {
		goto aq
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[8]))))
	X = W * 12
	x = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[9])))
	ce = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[10])))
	if uint32(ce) <= uint32(x) {
		p = ax
		goto t
	}
	goto ar
r:
	goto W
V:
	aD = 16
	aE = 32 - base.I32_clz(int32(uint32(Y+65543)>>(uint(aD)%32))+-1)
	aF = aE & 65535 << 2
	cn = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(A+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aE)&65535)%64))<<(uint(aD)%32)+-4))) = cn
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[67]))) = A
	goto r
O:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+11)>>3))+uint32(_consts[58]))))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1)+uint32(_consts[8]))))
	Z = aH * 12
	C = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[9])))
	cp = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[10])))
	if !(uint32(cp) <= uint32(C)) {
		*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[9]))) = C + aI
		cq = *(*int32)(unsafe.Add(a, _consts[11]))
		cr = 195
		*(*uint8)(unsafe.Add(a, uint32(cq+int32(uint32(C)>>4)))) = uint8(cr)
		D = C
		goto o
	}
	cs = Fn3696(m, aI, 195)
	a = m.M
	D = cs
	goto o
p:
	goto R
Q:
	aN = 16
	aO = 32 - base.I32_clz(int32(uint32(aa+65543)>>(uint(aN)%32))+-1)
	aP = aO & 65535 << 2
	cw = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(E+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aO)&65535)%64))<<(uint(aN)%32)+-4))) = cw
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[67]))) = E
	goto p
M:
	bP = float64(1)
	goto N
L:
	if i&4398046511104 != 0 {
		aR = b + 2848
		*(*int64)(unsafe.Add(a, uint32(aR)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aR))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto m
aF:
	cH = 0
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<1)+uint32(_consts[8]))))
	ab = aU * 12
	G = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[9])))
	cI = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[10])))
	if uint32(cI) <= uint32(G) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[9]))) = G + aV
	cJ = *(*int32)(unsafe.Add(a, _consts[11]))
	cK = 72
	*(*uint8)(unsafe.Add(a, uint32(cJ+int32(uint32(G)>>4)))) = uint8(cK)
	q = G
aH:
	cM = 0
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	H = aW + q
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 4
	aX = q + 16
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(H))) = cH
	base.MemoryFill(m, aW+aX, int32(0), int32(32))
	aY = F + q
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = d
	bA = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bA
	bB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bB
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bC
	dw = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bA
	bQ = base.F64_convert_i32_u(q)
	Fn1437(m, b+768, b+464, b+448)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	dx = *(*int64)(unsafe.Add(a, uint32(b)+776))
	ee = *(*float64)(unsafe.Add(a, uint32(b)+768))
	g = float64(0)
v:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = g
	bD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = bD
	if dx != bD {
		goto aI
	}
	if base.F64_lt(g, ee) != 0 {
		goto w
	}
	goto e
x:
	if base.I32_trunc_sat_f64_u(an) == 0 {
		goto aF
	}
	ao = an
	al = bz
	goto k
y:
	if base.I32_wrap_i64(R) != 0 {
		ao = am
		al = R
		goto k
	}
	an = am
	bz = R
	goto x
aJ:
	am = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	R = int64(uint64(j)>>43) & 255
	goto y
j:
	an = float64(0)
	bz = 0
	goto x
K:
	if j&4398046511104 == 0 {
		goto aJ
	}
	aT = b + 2848
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	ed = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	am = ed
	R = dv
	goto y
aG:
	cL = Fn3696(m, aV, 72)
	a = m.M
	q = cL
	goto aH
w:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bQ
	cQ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if cQ == 0 {
		goto aK
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bE
	Fn3806(m, b+720, b+400, 81024, 1050480)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	bG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bG
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bG
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = g
	dC = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dD
	aZ = 72
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[8]))))
	ac = n * 12
	I = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[9])))
	cS = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[10])))
	if uint32(cS) <= uint32(I) {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[9]))) = I + a0
	cT = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(cT+int32(uint32(I)>>4)))) = uint8(aZ)
	r = I
aM:
	J = F + r
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = r + 16
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = a1
	dE = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dF
	Fn3768(m, r, a1, b+384)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(r)
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	bH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	dG = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dI
	Fn1657(m, b+656, b+368, b+352, b+336, b+320)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dM
	Fn1437(m, b+640, b+304, b+288)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dS
	Fn2464(m, b+752, b+272, b+256, b+240)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	g = base.F64_add(g, float64(1))
	goto v
aI:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dB
	cO = Fn3800(m, b+432, b+416)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO != -1 {
		goto e
	}
	goto w
aK:
	bI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = g
	a2 = 72
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[8]))))
	ad = n * 12
	K = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[9])))
	cY = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[10])))
	if uint32(cY) <= uint32(K) {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[9]))) = K + a3
	cZ = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(cZ+int32(uint32(K)>>4)))) = uint8(a2)
	s = K
aO:
	L = F + s
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = s + 16
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = a4
	dT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dU
	Fn3768(m, s, a4, b+224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(s)
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	bJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	dV = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dX
	Fn1657(m, b+704, b+208, b+192, b+176, b+160)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d1
	Fn1437(m, b+688, b+144, b+128)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	a5 = 72
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[8]))))
	ae = n * 12
	N = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[9])))
	c3 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[10])))
	if uint32(c3) <= uint32(N) {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[9]))) = N + a6
	c4 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(c4+int32(uint32(N)>>4)))) = uint8(a5)
	t = N
aQ:
	O = F + t
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = t + 16
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = a7
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d3
	Fn3768(m, t, a7, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(t)
	bK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bK
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d6
	Fn1774(m, b+4896, b+96, b+80)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d8
	g = base.F64_add(g, float64(1))
	goto v
aL:
	cU = Fn3696(m, a0, aZ)
	a = m.M
	r = cU
	goto aM
aN:
	c0 = Fn3696(m, a3, a2)
	a = m.M
	s = c0
	goto aO
aP:
	c5 = Fn3696(m, a6, a5)
	a = m.M
	t = c5
	goto aQ
I:
	bR = float64(1)
	goto J
}
func Fn1437(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, i, j, k, l, n, o, p, q, d, r, e, s, t int32
	var u int32
	var v, w, x float64
	var y, f, g int64
	_ = n
	h = m.G0
	b = h - 4128
	m.G0 = b
	c = 33030144
	if uint32(c) <= uint32(b+32) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+32)) < 131073 {
		goto b
	}
	Fn1427(m, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	if uint32(c) <= uint32(b+2080) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+2080)) < 131073 {
		goto c
	}
	Fn1427(m, b+2080)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*float64)(unsafe.Add(a, _consts[46])) = v
	*(*int64)(unsafe.Add(a, _consts[48])) = 6
	y = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	w = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = base.B2i32(33030144 <= uint32(b+2080))
	if 33030144 <= uint32(b+2080) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+2080)) < 131073 {
		goto d
	}
	Fn1427(m, b+2080)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	d = q + base.I32_trunc_sat_f64_u(w)
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[69])) = r
	if y == 195 {
		goto f
	}
	e = 5
g:
	*(*int32)(unsafe.Add(a, _consts[70])) = e
	*(*float64)(unsafe.Add(a, _consts[71])) = base.F64_convert_i32_u(d + 4)
	x = *(*float64)(unsafe.Add(a, _consts[72]))
	if 33030144 <= uint32(b+2080) {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+2080)) < 131073 {
		goto e
	}
	Fn1427(m, b+2080)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(x), int32(2))
	a = m.M
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn1435(m, l0, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 4128
		return
	}
a:
	return
f:
	e = 4
	goto g
}
func Fn1655(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, y, bE, bF, bG, p, bH, bI, af, bJ, bK, ag, bL, bM, bN, bO int64
	var bP, bQ, bR, bS, aB, bT, aC, bU int64
	var bV, b, ah, aD, C, bW, e, bX, aE, aF, c, h, P, ai, aG, aH int32
	var aI, aJ, aK, aL, D, t, aM, aN, aO, aj, f, bY, aP, aQ, Q, R int32
	var aR, aS, aT, bZ, aU, aV, aW, aX, i, aY, b0, aZ, a0, ak, z, al int32
	var a1, b1, E, a2, a3, b2, F, a4, a5, b3, am, S, a6, a7, an, g int32
	var G, ao, b4, a8, H, a9, ba, bb, ap, I, bc, bd, T, be, l, bf int32
	var U, b5, b6, bg, b7, b8, bh, b9, ca, bi, cb, cc int32
	var cd, A, u, V, j, J, bj, q, v, aq, K, ar, W, L, N, w float64
	var bk, X, as, r, at, n, bl, bm, au, B, av, aw, bn, ax, o, s float64
	var bo, ay, O, bp, az, bq, k, br, bs, bt, Y, Z, aa, ab, ac, ad float64
	var ae, ce, cf, bu, bv, bw, cg, ch, bx, by, bz, bA, aA, bB, x, bC float64
	var ci, bD float64
	d = 0
	bV = m.G0
	b = bV - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	cd = *(*float64)(unsafe.Add(a, uint32(l1)))
	ah = base.I32_trunc_sat_f64_u(cd)
	aD = 2147483647
	if uint32(ah) < uint32(aD) {
		goto x
	}
	C = aD
y:
	bW = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	bX = *(*int32)(unsafe.Add(a, uint32(e+ah)))
	A = base.F64_add(base.F64_convert_i32_u(C), base.F64_convert_i32_s(bX))
	if base.F64_gt(A, float64(-2.147483649e+09)) == bW {
		goto p
	}
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto p
	}
	c = base.I32_trunc_sat_f64_s(A)
z:
	h = e + C
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	switch P + -43 {
	case 0, 2:
		goto A
	default:
	}
	J = math.Float64frombits(uint64(0x7ff8000000000000))
	t = C + 4
	if c < t {
		f = t
		q = J
		goto b
	}
	if uint32((P+-58)&255) < 246 {
		f = t
		q = J
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if uint32((aM+-58)&255) < 246 {
		f = t
		q = J
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if uint32((aN+-58)&255) < 246 {
		f = t
		q = J
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+7)))
	if uint32((aO+-58)&255) < 246 {
		f = t
		q = J
		goto b
	}
	aj = -48
	bj = float64(10)
	f = t
	q = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_convert_i32_u(P*10+-480), base.F64_convert_i32_u(aM+aj)), bj), base.F64_convert_i32_u(aN+aj)), bj), base.F64_convert_i32_u(aO+aj))
b:
	if c <= f {
		v = float64(0)
		goto B
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(e+f)+4)))
	v = base.F64_convert_i32_u(bY)
B:
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto q
	}
	Q = base.I32_trunc_sat_f64_s(v)
C:
	switch Q + -45 {
	case 0, 2:
		goto D
	default:
		i = f
		L = float64(0)
		N = float64(1)
	}
r:
	aY = i + 1
	if c <= aY {
		w = float64(0)
		goto E
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(e+i)+4)))
	w = base.F64_convert_i32_u(b0)
E:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto s
	}
	ak = base.I32_trunc_sat_f64_s(w)
F:
	z = e + i
	al = int32(*(*uint8)(unsafe.Add(a, uint32(z)+5)))
	if ak&-33 == 84 {
		goto t
	}
	if base.B2i32(ak == 32)&base.B2i32(uint32((al+-48)&255) < 10) != 0 {
		goto t
	}
	if Q == 47 {
		goto G
	}
	bk = float64(0)
H:
	X = float64(0)
	U = i
	Y = X
	Z = bk
	aa = X
	ab = X
	ac = X
h:
	if base.F64_gt(N, float64(31)) != 0 {
		goto f
	}
	if base.F64_lt(N, float64(1)) != 0 {
		goto f
	}
	if base.F64_gt(L, float64(11)) != 0 {
		goto f
	}
	if base.F64_lt(L, float64(0)) != 0 {
		goto f
	}
	if U == c {
		goto I
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
c:
	m.G0 = b + 368
	return
p:
	if base.F64_lt(A, float64(0)) != 0 {
		goto J
	}
	aE = 2147483647
K:
	if base.F64_ne(A, A) != 0 {
		goto L
	}
	aF = aE
M:
	c = aF
	goto z
x:
	C = ah
	goto y
J:
	aE = -2147483648
	goto K
L:
	aF = 0
	goto M
A:
	u = math.Float64frombits(uint64(0x7ff8000000000000))
	ai = C + 7
	if c < ai {
		j = u
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if uint32((aG+-58)&255) < 246 {
		j = u
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if uint32((aH+-58)&255) < 246 {
		j = u
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+7)))
	if uint32((aI+-58)&255) < 246 {
		j = u
		goto d
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if uint32((aJ+-58)&255) < 246 {
		j = u
		goto d
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if uint32((aK+-58)&255) < 246 {
		j = u
		goto d
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	if uint32((aL+-58)&255) < 246 {
		j = u
		goto d
	}
	D = -48
	V = float64(10)
	j = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_convert_i32_u(aG*10+-480), base.F64_convert_i32_u(aH+D)), V), base.F64_convert_i32_u(aI+D)), V), base.F64_convert_i32_u(aJ+D)), V), base.F64_convert_i32_u(aK+D)), V), base.F64_convert_i32_u(aL+D))
d:
	if P != 45 {
		f = ai
		q = j
		goto b
	}
	if base.F64_ne(j, float64(0)) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
		goto c
	}
	f = ai
	q = base.F64_neg(j)
	goto b
q:
	if base.F64_lt(v, float64(0)) != 0 {
		goto N
	}
	aP = 2147483647
O:
	if base.F64_ne(v, v) != 0 {
		goto P
	}
	aQ = aP
Q:
	Q = aQ
	goto C
N:
	aP = -2147483648
	goto O
P:
	aQ = 0
	goto Q
D:
	aq = math.Float64frombits(uint64(0x7ff8000000000000))
	R = f + 3
	if c < R {
		K = aq
		goto i
	}
	aR = e + f
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR+5))))
	if uint32((aS+-58)&255) < 246 {
		K = aq
		goto i
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aR+6))))
	if uint32((aT+-58)&255) < 246 {
		K = aq
		goto i
	}
	K = base.F64_add(base.F64_add(base.F64_convert_i32_u(aS*10+-480), base.F64_convert_i32_u(aT+-48)), float64(-1))
i:
	if c <= R {
		goto u
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(e+R)+4)))
	if Q != bZ {
		goto u
	}
	ar = math.Float64frombits(uint64(0x7ff8000000000000))
	aU = f + 6
	if uint32(c) < uint32(aU) {
		W = ar
		goto j
	}
	aV = e + f
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+8))))
	if uint32((aW+-58)&255) < 246 {
		W = ar
		goto j
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aV+9))))
	if uint32((aX+-58)&255) < 246 {
		W = ar
		goto j
	}
	W = base.F64_add(base.F64_convert_i32_u(aW*10+-480), base.F64_convert_i32_u(aX+-48))
j:
	i = aU
	L = K
	N = W
	goto r
u:
	i = R
	L = K
	N = float64(1)
	goto r
s:
	if base.F64_lt(w, float64(0)) != 0 {
		goto R
	}
	aZ = 2147483647
S:
	if base.F64_ne(w, w) != 0 {
		goto T
	}
	a0 = aZ
U:
	ak = a0
	goto F
R:
	aZ = -2147483648
	goto S
T:
	a0 = 0
	goto U
t:
	as = math.Float64frombits(uint64(0x7ff8000000000000))
	if c < i+3 {
		r = as
		goto k
	}
	if uint32((al+-58)&255) < 246 {
		r = as
		goto k
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(e+aY)+5)))
	if uint32((a1+-58)&255) < 246 {
		r = as
		goto k
	}
	r = base.F64_add(base.F64_convert_i32_u(al*10+-480), base.F64_convert_i32_u(a1+-48))
k:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+7)))
	if b1 == 58 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto c
G:
	bk = float64(1)
	goto H
V:
	at = math.Float64frombits(uint64(0x7ff8000000000000))
	E = i + 6
	if c < E {
		n = at
		goto l
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(z+8))))
	if uint32((a2+-58)&255) < 246 {
		n = at
		goto l
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(z+9))))
	if uint32((a3+-58)&255) < 246 {
		n = at
		goto l
	}
	n = base.F64_add(base.F64_convert_i32_u(a2*10+-480), base.F64_convert_i32_u(a3+-48))
l:
	if E < c {
		goto W
	}
	bl = float64(0)
	g = E
	o = bl
	s = bl
g:
	if base.F64_gt(r, float64(24)) != 0 {
		goto m
	}
	if base.F64_gt(n, float64(59)) != 0 {
		goto m
	}
	if base.F64_gt(o, float64(59)) != 0 {
		goto m
	}
	if base.F64_eq(r, float64(24))&base.F64_gt(base.F64_add(base.F64_add(n, o), s), float64(0)) == 0 {
		goto X
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto c
W:
	bm = float64(0)
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(e+E)+4)))
	if b2&255 != 58 {
		g = E
		o = bm
		s = bm
		goto g
	}
	au = math.Float64frombits(uint64(0x7ff8000000000000))
	F = i + 9
	if uint32(c) < uint32(F) {
		B = au
		goto n
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(z+11))))
	if uint32((a4+-58)&255) < 246 {
		B = au
		goto n
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(z+12))))
	if uint32((a5+-58)&255) < 246 {
		B = au
		goto n
	}
	B = base.F64_add(base.F64_convert_i32_u(a4*10+-480), base.F64_convert_i32_u(a5+-48))
n:
	if !(uint32(F) < uint32(c)) {
		g = F
		o = B
		s = float64(0)
		goto g
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(e+F)+4)))
	if b3&255 != 46 {
		g = F
		o = B
		s = float64(0)
		goto g
	}
	am = i + 10
	if uint32(c) <= uint32(am) {
		goto Y
	}
	S = am
	av = float64(0)
	aw = float64(100)
Z:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e+S+4))))
	if uint32((a6+-58)&255) < 246 {
		an = S
		ax = av
		goto aa
	}
	bn = base.F64_add(base.F64_mul(base.F64_convert_i32_u(a6+-48), aw), av)
	a7 = S + 1
	if c != a7 {
		S = a7
		av = bn
		aw = base.F64_div(aw, float64(10))
		goto Z
	}
	an = c
	ax = bn
aa:
	if an != am {
		goto ab
	}
Y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto c
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ax
	g = an
	o = B
	s = base.F64_floor(ax)
	goto g
X:
	G = e + g
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	b4 = base.B2i32(c <= g)
	if c <= g {
		goto v
	}
	if ao&-33&255 != 90 {
		goto v
	}
	bf = g + 1
	bt = n
ac:
	U = bf
	Y = r
	Z = float64(0)
	aa = bt
	ab = o
	ac = s
	goto h
v:
	bo = float64(1)
	if b4 != 0 {
		U = g
		Y = r
		Z = bo
		aa = n
		ab = o
		ac = s
		goto h
	}
	a8 = ao & 255
	if base.B2i32(a8 == 43)|base.B2i32(a8 == 45) == 0 {
		U = g
		Y = r
		Z = bo
		aa = n
		ab = o
		ac = s
		goto h
	}
	ay = math.Float64frombits(uint64(0x7ff8000000000000))
	H = g + 3
	if c < H {
		O = ay
		goto o
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(G+5))))
	if uint32((a9+-58)&255) < 246 {
		O = ay
		goto o
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(G+6))))
	if uint32((ba+-58)&255) < 246 {
		O = ay
		goto o
	}
	O = base.F64_add(base.F64_convert_i32_u(a9*10+-480), base.F64_convert_i32_u(ba+-48))
o:
	bp = float64(0)
	if c <= H {
		l = H
		k = bp
		goto a
	}
	bb = e + H
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+4)))
	if ap != 58 {
		goto ad
	}
	az = math.Float64frombits(uint64(0x7ff8000000000000))
	I = g + 6
	if c < I {
		l = I
		k = az
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(G+8))))
	if uint32((bc+-58)&255) < 246 {
		l = I
		k = az
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(G+9))))
	if uint32((bd+-58)&255) < 246 {
		l = I
		k = az
		goto a
	}
	l = I
	k = base.F64_add(base.F64_convert_i32_u(bc*10+-480), base.F64_convert_i32_u(bd+-48))
a:
	if base.F64_gt(O, float64(23)) != 0 {
		goto ae
	}
	if base.F64_gt(k, float64(59)) == 0 {
		goto af
	}
ae:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto c
ad:
	if 9 < uint32((ap+-48)&255) {
		l = H
		k = bp
		goto a
	}
	bq = math.Float64frombits(uint64(0x7ff8000000000000))
	T = g + 5
	if c < T {
		l = T
		k = bq
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+5)))
	if uint32((be+-58)&255) < 246 {
		l = T
		k = bq
		goto a
	}
	l = T
	k = base.F64_add(base.F64_convert_i32_u(ap*10+-480), base.F64_convert_i32_u(be+-48))
	goto a
af:
	br = base.F64_add(base.F64_mul(O, float64(60)), k)
	if ao&255 == 43 {
		goto ag
	}
	bs = br
ah:
	bf = l
	bt = base.F64_add(n, bs)
	goto ac
ag:
	bs = base.F64_neg(br)
	goto ah
I:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = N
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	bE = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bG
	Fn1651(m, b+352, b+192, b+176, b+160)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aa
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	bH = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bI
	ad = *(*float64)(unsafe.Add(a, uint32(b)+352))
	af = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	bK = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bK
	Fn2232(m, b+352, b+144, b+128, b+112, b+96)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto e
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+360))
	ae = *(*float64)(unsafe.Add(a, uint32(b)+352))
	bg = 1
	if base.I32_wrap_i64(af) != bg {
		bh = bg
		goto ai
	}
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = af
	if af != 1 {
		goto aj
	}
	bu = ad
	bv = ad
ak:
	bw = base.F64_sub(bv, bu)
	bh = base.F64_ne(bw, bw)
ai:
	if base.I32_wrap_i64(ag) != 1 {
		bi = 1
		goto al
	}
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	if ag != 1 {
		goto am
	}
	bx = ae
	by = ae
an:
	bz = base.F64_sub(by, bx)
	bi = base.F64_ne(bz, bz)
al:
	bA = math.Float64frombits(uint64(0x7ff8000000000000))
	if bi|bh != 0 {
		x = bA
		goto w
	}
	aA = base.F64_add(base.F64_mul(ad, float64(8.64e+07)), ae)
	bB = base.F64_sub(aA, aA)
	if base.F64_ne(bB, bB) != 0 {
		x = bA
		goto w
	}
	x = aA
w:
	if base.F64_eq(Z, float64(0)) != 0 {
		goto ao
	}
	bC = base.F64_sub(x, x)
	if base.F64_eq(bC, bC) != 0 {
		goto ap
	}
	bD = math.Float64frombits(uint64(0x7ff8000000000000))
aq:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = bD
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	bT = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = bT
	Fn1631(m, l0, b)
	a = m.M
	cb = m.ExcPending
	if cb == 0 {
		goto c
	}
e:
	return
aj:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bM
	Fn1523(m, b+352, b+80)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto e
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	ce = *(*float64)(unsafe.Add(a, uint32(b)+352))
	Fn1523(m, b+336, b+64)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto e
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+336))
	bu = cf
	bv = ce
	goto ak
am:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bQ
	Fn1523(m, b+352, b+48)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto e
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bS
	cg = *(*float64)(unsafe.Add(a, uint32(b)+352))
	Fn1523(m, b+336, b+32)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto e
	}
	ch = *(*float64)(unsafe.Add(a, uint32(b)+336))
	bx = ch
	by = cg
	goto an
ao:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = x
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	bU = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bU
	Fn1631(m, l0, b+16)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto e
	}
	goto c
ap:
	ci = Fn3689(m, x, 0)
	a = m.M
	bD = base.F64_sub(x, ci)
	goto aq
}
func Fn1678(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, ai, aj, bf, bg, bh, j, ak, bi, bj, bk, al, bl, k, am, bm int64
	var bn, bo, bp, bq, an, br, bs, bt, bu, bv, bw, bx, by, l, ao, bz int64
	var bA, bB, bC, bD, ap, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, aq int64
	var bO, bP, bQ, bR, bS, ar, bT, bU, bV, bW, bX, bY, as, bZ, b0, b1 int64
	var b2, b3, b4, b5, at, au, av, aw, b6, b7, b8, b9, ca, n, ax, cb int64
	var cc, cd, ce, cf, ay, cg, ch, ci, cj, ck, az, cl, cm, cn, co, cp int64
	var aA, cq, cr, cs, ct, cu, cv, cw, cx, aB, cy, cz, cA, cB, cC, cD int64
	var cE, cF, cG, aC, aD, aE, aF, cH, cI int64
	var cJ, b, d, x, y, p, aG, aH, aI, g, aJ, O, cK, aK, e, c int32
	var aL, q, cL, cM, cN, aM, cO, aN, aO, P, z, cP, cQ, cR, cS, A int32
	var cT, aP, B, aQ, cU, aR, r, cV, cW, cX, aS, cY, aT, s, cZ, c0 int32
	var c1, aU, c2, aV, C, c3, aW, D, c4, aX, aY, c5, Q, R, aZ, S int32
	var a0, c6, c7, c8, E, a1, a2, c9, a3, F, da, G, H, a4, v, a5 int32
	var a6, w, T, db, U, V, dc, a7, I, W, X, t, J, Y, Z, aa int32
	var a8, a9, dd, de, ab, h, ba, u, df, dg, dh, bb, di, dj, dk, ac int32
	var bc, K, dl, bd, ad, dm, dn, do int32
	var dp, dq, f, dr, ds, ae, af, dt, be, du, L, dv, N, i, dw, ag float64
	var ah float64
	_ = cU
	o = 0
	cJ = m.G0
	b = cJ - 816
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = o
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	dp = *(*float64)(unsafe.Add(a, uint32(l1)))
	x = base.I32_trunc_sat_f64_u(dp)
	y = *(*int32)(unsafe.Add(a, uint32(d+x)))
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	p = base.I32_wrap_i64(ai)
	if uint32(p+-11) < 2 {
		goto C
	}
	switch p + -67 {
	case 0:
		goto D
	case 1, 2, 3, 4:
		goto E
	case 5:
		goto d
	default:
	}
	if p == 195 {
		goto d
	}
E:
	if 4294967283 < uint32(p+-92) {
		goto d
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b5
	Fn1507(m, b+800, b+48)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	Fn1592(m, b+800, b+32)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aw
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b7
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	Fn1678(m, l0, b+16, b)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
e:
	m.G0 = b + 816
	return
D:
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cG
	Fn1507(m, b+800, b+544)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aC
	Fn1592(m, b+800, b+528)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aF
	cH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aE
	Fn1678(m, l0, b+512, b+496)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto e
d:
	du = *(*float64)(unsafe.Add(a, uint32(l2)))
	E = d + base.I32_trunc_sat_f64_u(du)
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a1 != -1 {
		I = a1
		goto F
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b9
	a2 = b + 224
	L = float64(0)
	c9 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	dv = *(*float64)(unsafe.Add(a, uint32(a2)))
	F = a3 + base.I32_trunc_sat_f64_u(dv)
	da = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	H = *(*int32)(unsafe.Add(a, uint32(a3+(da-G)+-4)))
	if H < c9 {
		i = L
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if -1 < a4 {
		V = a4
		goto o
	}
	ca = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	v = base.I32_wrap_i64(ca)
	if 83 <= v {
		goto G
	}
	w = 1
f:
	T = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if -1 < T {
		goto H
	}
	if H < G {
		i = L
		goto b
	}
	N = base.F64_floor(base.F64_div(base.F64_convert_i32_s(H-G), base.F64_convert_i32_u(w)))
	if base.F64_gt(N, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(N, float64(2.147483648e+09)) == 0 {
		goto p
	}
	U = base.I32_trunc_sat_f64_s(N)
I:
	if U < 0 {
		i = L
		goto b
	}
	V = U
o:
	i = base.F64_convert_i32_u(V)
b:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto q
	}
	a7 = base.I32_trunc_sat_f64_s(i)
J:
	I = a7
F:
	W = 0
	X = I + y
	if W < X {
		goto K
	}
	t = W
L:
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = J + x
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(Z) <= uint32(t) {
		ab = J
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(aa) <= uint32(t) {
		ab = J
		goto r
	}
	if uint32(Z) < uint32(aa) {
		goto M
	}
	a8 = aa
N:
	a9 = (a8 - t) << 3
	if a9 == 0 {
		goto O
	}
	dd = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	base.MemoryFill(m, J+dd+t<<3, int32(0), a9)
O:
	de = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = de
r:
	*(*int32)(unsafe.Add(a, uint32(ab+x))) = t
	if I < 1 {
		goto P
	}
	dw = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = W
Q:
	switch p + -67 {
	case 0:
		goto s
	case 1, 2, 3, 4:
		goto R
	case 5:
		goto S
	default:
	}
	if p == 195 {
		goto s
	}
R:
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_s(h)
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	ci = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cg
	Fn1759(m, b+800, b+144, b+128)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ck
t:
	ac = h + y
	ah = base.F64_convert_i32_s(ac)
	if -1 < ac {
		K = ac
		goto T
	}
	if base.F64_gt(ah, float64(0)) != 0 {
		goto U
	}
	bc = 0
V:
	K = bc
T:
	if 2147483646 < uint32(K) {
		goto u
	}
	if base.F64_ne(ah, base.F64_convert_i32_u(K)) != 0 {
		goto u
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cv
	Fn3771(m, base.I32_trunc_sat_f64_u(dw), K, b+64)
	a = m.M
	cw = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cx
W:
	bd = h + 1
	if bd < h {
		goto X
	}
	ad = bd
Y:
	if ad < I {
		h = ad
		goto Q
	}
P:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(X)
	goto e
C:
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aj
	dq = *(*float64)(unsafe.Add(a, uint32(l2)))
	aG = d + base.I32_trunc_sat_f64_u(dq)
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(aI)
	g = d + aH
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aJ == 0 {
		a0 = y
		goto Z
	}
	O = d + aI
	cK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = aJ
	e = y
	c = 0
	f = float64(0)
aa:
	bf = *(*int64)(unsafe.Add(a, uint32(d+cK+c<<3)))
	if bf == -1 {
		Q = aK
		R = e
		goto ab
	}
	if ai&4294967295 != 11 {
		goto ac
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bh
	if -1 < c {
		q = c
		goto ad
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto ae
	}
	aL = 0
af:
	q = aL
ad:
	if 2147483646 < uint32(q) {
		goto v
	}
	if base.F64_ne(f, base.F64_convert_i32_u(q)) != 0 {
		goto v
	}
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(cL) <= uint32(q) {
		goto g
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(cM) <= uint32(q) {
		goto g
	}
	cN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+cN+q<<3)))
	if j == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(j) {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = j
h:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bU
ah:
	af = base.F64_convert_i32_s(e)
	dt = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if -1 < e {
		D = e
		goto ai
	}
	if base.F64_gt(af, float64(0)) != 0 {
		goto aj
	}
	aW = 0
ak:
	D = aW
ai:
	if 2147483646 < uint32(D) {
		goto w
	}
	if base.F64_ne(af, base.F64_convert_i32_u(D)) != 0 {
		goto w
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bW
	Fn3771(m, base.I32_trunc_sat_f64_u(dt), D, b+240)
	a = m.M
	bX = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bY
i:
	aX = e + 1
	if aX < e {
		goto al
	}
	aY = aX
am:
	c5 = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = c5
	R = aY
ab:
	aZ = c + 1
	if aZ < c {
		goto an
	}
	S = aZ
ao:
	be = base.F64_convert_i32_s(S)
	if base.F64_lt(be, base.F64_convert_i32_u(Q)) != 0 {
		aK = Q
		e = R
		c = S
		f = be
		goto aa
	}
	a0 = R
Z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(a0)
	goto e
g:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ar
	goto h
ac:
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[8]))))
	P = aN * 12
	z = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[9])))
	cP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[10])))
	if uint32(cP) <= uint32(z) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[9]))) = z + aO
	cQ = *(*int32)(unsafe.Add(a, _consts[11]))
	cR = 72
	*(*uint8)(unsafe.Add(a, uint32(cQ+int32(uint32(z)>>4)))) = uint8(cR)
	A = z
aq:
	cT = 0
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	B = aP + A
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cT
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 4
	aQ = A + 16
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	base.MemoryFill(m, aP+aQ, int32(0), int32(32))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(A)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = al
	bl = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bl
	cU = base.B2i32(-1 < c)
	if -1 < c {
		r = c
		goto ar
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto as
	}
	aR = 0
at:
	r = aR
ar:
	if 2147483646 < uint32(r) {
		goto x
	}
	if base.F64_ne(f, base.F64_convert_i32_u(r)) != 0 {
		goto x
	}
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(cV) <= uint32(r) {
		goto j
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(cW) <= uint32(r) {
		goto j
	}
	cX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+cX+r<<3)))
	if k == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(k) {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = k
k:
	br = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bs
av:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bu
	dr = *(*float64)(unsafe.Add(a, uint32(b)+768))
	Fn3771(m, base.I32_trunc_sat_f64_u(dr), 0, b+448)
	a = m.M
	bv = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = by
	if -1 < c {
		s = c
		goto aw
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto ax
	}
	aT = 0
ay:
	s = aT
aw:
	if 2147483646 < uint32(s) {
		goto y
	}
	if base.F64_ne(f, base.F64_convert_i32_u(s)) != 0 {
		goto y
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(cZ) <= uint32(s) {
		goto l
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(c0) <= uint32(s) {
		goto l
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+c1+s<<3)))
	if l == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(l) {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = l
m:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bF
aA:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bH
	ds = *(*float64)(unsafe.Add(a, uint32(b)+768))
	Fn3771(m, base.I32_trunc_sat_f64_u(ds), 1, b+400)
	a = m.M
	bI = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bJ
	ae = base.F64_convert_i32_s(e)
	if -1 < e {
		C = e
		goto aB
	}
	if base.F64_gt(ae, float64(0)) != 0 {
		goto aC
	}
	aV = 0
aD:
	C = aV
aB:
	if 2147483646 < uint32(C) {
		goto z
	}
	if base.F64_ne(ae, base.F64_convert_i32_u(C)) != 0 {
		goto z
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bL
	Fn3771(m, x, C, b+336)
	a = m.M
	bM = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bN
	goto i
ae:
	aL = -1
	goto af
v:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = f
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ak
	bi = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ak
	bk = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bk
	Fn1759(m, b+752, b+320, b+304)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto ah
ag:
	if j&4398046511104 != 0 {
		aM = b + 704
		*(*int64)(unsafe.Add(a, uint32(aM)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto h
a:
	return
ap:
	cS = Fn3696(m, aO, 72)
	a = m.M
	A = cS
	goto aq
as:
	aR = -1
	goto at
j:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = an
	goto k
x:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = f
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = am
	bm = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = am
	bo = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bo
	Fn1759(m, b+704, b+480, b+464)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bq
	goto av
au:
	if k&4398046511104 != 0 {
		aS = b + 704
		*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto k
ax:
	aT = -1
	goto ay
l:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ap
	goto m
y:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = f
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ao
	bz = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ao
	bB = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bB
	Fn1759(m, b+704, b+432, b+416)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bD
	goto aA
az:
	if l&4398046511104 != 0 {
		aU = b + 704
		*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aU))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto m
aC:
	aV = -1
	goto aD
z:
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = ae
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aq
	bR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bS
	Fn1764(m, b+768, b+384, b+368, b+352)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto i
aj:
	aW = -1
	goto ak
w:
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = af
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = as
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b3
	Fn1764(m, b+736, b+288, b+272, b+256)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto i
al:
	aY = 2147483647
	goto am
an:
	S = 2147483647
	goto ao
G:
	if !(85 <= uint32(v)) {
		w = 2
		goto f
	}
	if !(87 <= uint32(v)) {
		w = 4
		goto f
	}
	if v == 90 {
		goto aE
	}
	a5 = 8
aF:
	if v == 89 {
		goto aG
	}
	a6 = a5
aH:
	w = a6
	goto f
aE:
	a5 = 4
	goto aF
aG:
	a6 = 2
	goto aH
p:
	db = Fn3683(m, N)
	a = m.M
	U = db
	goto I
H:
	if T*w+G <= H {
		V = T
		goto o
	}
	i = L
	goto b
q:
	dc = Fn3683(m, i)
	a = m.M
	a7 = dc
	goto J
K:
	t = X
	goto L
M:
	a8 = Z
	goto N
A:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ct
	goto t
c:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cr
	goto A
n:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aA
	goto c
s:
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_s(h)
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	cn = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cl
	Fn1679(m, b+800, b+208, b+192)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cp
	goto t
S:
	ag = base.F64_convert_i32_s(h)
	if -1 < h {
		u = h
		goto aI
	}
	if base.F64_gt(ag, float64(0)) != 0 {
		goto aJ
	}
	ba = 0
aK:
	u = ba
aI:
	if 2147483646 < uint32(u) {
		goto B
	}
	if base.F64_ne(ag, base.F64_convert_i32_u(u)) != 0 {
		goto B
	}
	df = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(df) <= uint32(u) {
		goto n
	}
	dg = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(dg) <= uint32(u) {
		goto n
	}
	dh = *(*int32)(unsafe.Add(a, uint32(E)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+dh+u<<3)))
	if n == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(n) {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = n
	goto c
aJ:
	ba = -1
	goto aK
B:
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = ag
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	cd = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cb
	Fn1759(m, b+800, b+176, b+160)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cf
	goto A
aL:
	if n&4398046511104 != 0 {
		bb = b + 800
		*(*int64)(unsafe.Add(a, uint32(bb)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bb))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto c
U:
	bc = -1
	goto V
u:
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = ah
	cy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cz = *(*int64)(unsafe.Add(a, uint32(l1)))
	cA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	cB = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cy
	Fn1764(m, b+800, b+112, b+96, b+80)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cE
	goto W
X:
	ad = 2147483647
	goto Y
}
func Fn1767(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, D, cI, cJ, cK, cL, aN, X, cM, cN, aO, aP, Y, aQ, Z, aR int64
	var aS, E, aT, aU, aV, cO, t, cP, cQ, aW, aa, cR, cS, aX, aY, ab int64
	var aZ, ac, a0, a1, F, a2, a3, a4, cT, cU, cV, a5, ad, cW, cX, a6 int64
	var a7, ae, a8, af, a9, ba, G, bb, bc, bd, cY, be, bf, bg, bh, ag int64
	var bi, bj, bk, cZ, c0, c1, H, bl, c2, c3, c4, c5, c6, bm, i, bn int64
	var bo, bp, bq, br, bs, c7, c8, c9, bt, bu, da, db, dc, dd, k, bv int64
	var de, bw, bx, df, dg, dh, di, by, bz, bA, dj, dk, dl, bB, bC, bD int64
	var dm, dn, do, bE, bF, bG, dp, dq, dr, u, ds, dt, du, dv int64
	var dw, b, e, dx, dy, bH, dz, bI, dA, dB, dC, l, v, dD, dE, dF int32
	var ah, dG, I, ai, n, dH, dI, dJ, dK, dL, J, dM, dN, dO, dP, dQ int32
	var aj, dR, dS, c, bJ, ak, bK, dT, K, dU, bL, al, bM, am, bN, dV int32
	var dW, bO, bP, bQ, bR, L, an, bS, dX, N, dY, dZ, d0, d1, d2, bT int32
	var bU, ao, ap, aq, d3, o, w, d4, d5, d6, ar, d7, O, as, p, d8 int32
	var d9, ea, eb, ec, at, ed, ee, ef, eg, bV, P, au, q, eh, ei, ej int32
	var ek, el, r, x, em, en, eo, av, ep, Q, aw, s, eq, er, es, et int32
	var eu, ax, ev, ew, ex, ey, y, bW, z, ez, bX, eA, bY, bZ, j, b0 int32
	var R, eB, eC, eD, b1, eE, eF, b2, eG, eH, b3, eI, eJ, b4, b5, ay int32
	var S, eK, eL, b6, eM, b7, eN, b8, b9, ca, az, T, eO, eP, eQ, h int32
	var A, cb, cc, cd, eR, eS, ce, aA, cf, eT, eU, cg, eV, aB, ch, ci int32
	var B, cj, ck, cl, cm, eW, cn, eX, eY, eZ, e0, co, e1, e2, C, aC int32
	var e3, d, cp, e4, cq, aD, e5, e6, e7, e8, e9, fa, cr, cs, ct, aE int32
	var U, fb, fc, fd, V, aF, cu, cv, cw, fe, ff, cx, fg, cy, fh, fi int32
	var fj, fk, fl, fm, fn, fo, fp, fq, cz, cA, fr, aG, aH, cB, fs, ft int32
	var fu, aI, aJ, cC, cD, aK, cE, fv, cF, cG, cH, fw int32
	var fx, fy, fz, aL, f, W, fA, fB, fC, fD, fE, aM float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = dE, dM, dP, d0, d5, ed, eg, en, ev, ey, eB, eR, fm, fs
	g = 0
	dw = m.G0
	b = dw - 656
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e = base.I32_wrap_i64(D)
	if e != 7 {
		goto y
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cJ
c:
	m.G0 = b + 656
	return
y:
	if e < 6 {
		goto z
	}
	if e != 72 {
		goto j
	}
	dx = 0
	dy = *(*int32)(unsafe.Add(a, _consts[1]))
	fx = *(*float64)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(dy+base.I32_trunc_sat_f64_u(fx))+12))
	if bH == dx {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(bH)
	goto c
z:
	du = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dv
	goto c
j:
	dz = 0
	bI = *(*int32)(unsafe.Add(a, _consts[73]))
	if bI == dz {
		goto A
	}
	dA = *(*int32)(unsafe.Add(a, _consts[1]))
	c = dA
	bJ = bI
B:
	ak = *(*int32)(unsafe.Add(a, _consts[74]))
	bK = *(*int32)(unsafe.Add(a, uint32(c+bJ)))
	if bK < 1 {
		K = ak
		goto k
	}
	if ak != 0 {
		K = ak
		goto k
	}
	Fn1918(m, b+640)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, _consts[74]))
	K = dT
k:
	if K != 0 {
		goto C
	}
	dU = *(*int32)(unsafe.Add(a, _consts[73]))
	ao = dU
l:
	ap = *(*int32)(unsafe.Add(a, uint32(c+ao)+4))
	if bK < ap {
		goto m
	}
	aq = ap << 5
	if uint32(aq) < 8192 {
		goto D
	}
	d3 = m.G0
	o = d3 - 32
	m.G0 = o
	w = aq | 8
n:
	d4 = *(*int32)(unsafe.Add(a, _consts[57]))
	if d4 != 0 {
		goto E
	}
	Fn3698(m)
	a = m.M
	goto n
A:
	dB = 0
	dC = m.G0
	l = dC - 32
	m.G0 = l
	v = 16384
o:
	dD = *(*int32)(unsafe.Add(a, _consts[57]))
	if dD != 0 {
		goto F
	}
	Fn3698(m)
	a = m.M
	goto o
G:
	*(*int32)(unsafe.Add(a, _consts[73])) = J
	dQ = 0
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(J+aj))) = dQ
	dR = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(aj+dR)+4)) = 1023
	dS = *(*int32)(unsafe.Add(a, _consts[73]))
	c = aj
	bJ = dS
	goto B
H:
	dM = 0
	dN = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = dN
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	cO = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(cO) >> 20)
	dO = *(*int32)(unsafe.Add(a, _consts[61]))
	dP = Fn3668(m, dO, 33562026, l)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = l + 32
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[9]))) = n + I
	dI = *(*int32)(unsafe.Add(a, _consts[11]))
	dJ = -2
	*(*uint8)(unsafe.Add(a, uint32(dI+int32(uint32(n)>>4)))) = uint8(dJ)
	if I == 0 {
		J = n
		goto f
	}
	dK = 0
	dL = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, dL+n, dK, I)
	J = n
	goto f
F:
	dE = 0
	cK = *(*int64)(unsafe.Add(a, _consts[62]))
	cL = *(*int64)(unsafe.Add(a, _consts[63]))
	aN = cK + cL
	X = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	cM = *(*int64)(unsafe.Add(a, _consts[65]))
	if cM < 51 {
		Z = X
		goto J
	}
	cN = *(*int64)(unsafe.Add(a, _consts[66]))
	aO = cN << 1
	aP = 134217728
	if aO < aP {
		goto K
	}
	Y = aP
L:
	if X < Y {
		goto M
	}
	aQ = X
N:
	Z = aQ
J:
	aR = 134217728
	aS = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
	if uint64(aS) < uint64(aR) {
		goto O
	}
	E = 0
P:
	aT = 1048576
	if uint64(aT) < uint64(E) {
		goto Q
	}
	aU = aT
R:
	if uint64(E) < uint64(Z) {
		goto S
	}
	aV = Z
T:
	if aN < aV {
		goto U
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn3717(m, aN)
	a = m.M
U:
	if uint32(v) < 8193 {
		goto V
	}
	dF = Fn3718(m, v, dB)
	a = m.M
	J = dF
	goto f
K:
	Y = aO
	goto L
M:
	aQ = Y
	goto N
O:
	E = int64(uint64(aR-aS) >> 2)
	goto P
Q:
	aU = E
	goto R
S:
	aV = aU
	goto T
V:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v+7)>>3))+uint32(_consts[58]))))
	dG = Fn3716(m, ah)
	a = m.M
	if dG == 0 {
		goto H
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[8]))))
	ai = ah * 12
	n = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[9])))
	dH = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[10])))
	if uint32(dH) <= uint32(n) {
		v = I
		goto o
	}
	goto I
C:
	bL = *(*int32)(unsafe.Add(a, _consts[73]))
	fy = *(*float64)(unsafe.Add(a, uint32(l1)))
	al = base.I32_trunc_sat_f64_u(fy)
	bM = 2147483647
	if uint32(al) < uint32(bM) {
		goto W
	}
	am = bM
X:
	bN = (int32(uint32(am)>>16) ^ am) * 2146121005
	dV = 0
	dW = *(*int32)(unsafe.Add(a, _consts[75]))
	bO = (int32(uint32(bN)>>15) ^ e ^ bN) & (dW + -1)
	bP = *(*int32)(unsafe.Add(a, uint32(c+K+bO<<2)))
	if bP == dV {
		ao = bL
		goto l
	}
	bQ = bO
	bR = bP
	L = bL
Y:
	an = c + L + bR<<4
	t = *(*int64)(unsafe.Add(a, uint32(an+-8)))
	if 18444492273895866367 < uint64(t) {
		goto Z
	}
	N = L
	aL = base.F64_reinterpret_i64(t)
p:
	if base.I32_trunc_sat_f64_u(aL) != al {
		goto q
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(an+4))))
	if e != dY {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	dZ = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(dZ)
	goto c
W:
	am = al
	goto X
aa:
	ao = N
	goto l
Z:
	if t&4398046511104 != 0 {
		bS = b + 640
		*(*int64)(unsafe.Add(a, uint32(bS)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		dX = *(*int32)(unsafe.Add(a, _consts[73]))
		fz = *(*float64)(unsafe.Add(a, uint32(b)+640))
		N = dX
		aL = fz
		goto p
	}
	N = L
	aL = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto p
q:
	d0 = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[74]))
	d2 = *(*int32)(unsafe.Add(a, _consts[75]))
	bT = (d2 + -1) & (bQ + 1)
	bU = *(*int32)(unsafe.Add(a, uint32(c+d1+bT<<2)))
	if bU != 0 {
		bQ = bT
		bR = bU
		L = N
		goto Y
	}
	goto aa
m:
	f = *(*float64)(unsafe.Add(a, uint32(l1)))
	b8 = 7
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(b9<<1)+uint32(_consts[8]))))
	az = b9 * 12
	T = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[9])))
	eO = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[10])))
	if uint32(eO) <= uint32(T) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[9]))) = T + ca
	eP = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(eP+int32(uint32(T)>>4)))) = uint8(b8)
	h = T
ac:
	A = c + h
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 281474976972800
	cb = h + 16
	cc = 2147483647
	if uint32(cb) < uint32(cc) {
		goto ad
	}
	cd = cc
ae:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = cd
	eR = 0
	eS = *(*int32)(unsafe.Add(a, _consts[73]))
	ce = c + eS
	aA = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = aA + 1
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 7
	W = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = W
	eT = *(*int32)(unsafe.Add(a, _consts[73]))
	be = D + -1
	if 3 < uint64(be) {
		goto g
	}
	switch base.I32_wrap_i64(be) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto af
	}
	bf = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bf) {
		goto ag
	}
	bg = bf
ah:
	ag = bg
r:
	B = c + eT + aA<<4 + 8
	*(*int64)(unsafe.Add(a, uint32(B))) = ag
	if -1 < h {
		cl = h
		goto ai
	}
	if base.F64_lt(W, float64(0)) != 0 {
		goto aj
	}
	cj = 2147483647
ak:
	if base.F64_ne(W, W) != 0 {
		goto al
	}
	ck = cj
am:
	cl = ck
ai:
	*(*uint8)(unsafe.Add(a, uint32(B)+12)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = cl
	cm = int32(uint32(e)>>3) & 28
	eW = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[77]))) = int32(int64(eW) | int64(int32(1)<<(uint(e)%32)))
	if e != 6 {
		goto an
	}
	cn = c + base.I32_trunc_sat_f64_u(f)
	eX = *(*int32)(unsafe.Add(a, uint32(cn)))
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(eX<<1)+uint32(_consts[78]))))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(eY)
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bi
	bj = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bj
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bk
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bi
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c1
	Fn1811(m, b+640, b+240, b+224, b+208, 2)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = 2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0<<(uint(co)%32))+uint32(_consts[79])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(e1)
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = H
	bl = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = H
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c4
	Fn1811(m, b+640, b+192, b+176, b+160, co)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c6
	C = b + 640
	aC = b + 144
	e3 = m.G0
	d = e3 - 48
	m.G0 = d
	cp = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if cp == 6 {
		goto ao
	}
	if cp != 33 {
		goto ap
	}
	e4 = 0
	cq = *(*int32)(unsafe.Add(a, _consts[1]))
	fA = *(*float64)(unsafe.Add(a, uint32(aC)))
	aD = cq + base.I32_trunc_sat_f64_u(fA)
	e5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if e5 == e4 {
		goto aq
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if e6 != 0 {
		goto ar
	}
aq:
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bm
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bm
d:
	bo = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bp
	*(*int64)(unsafe.Add(a, uint32(d))) = bp
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bo
	Fn1891(m, C, d)
	a = m.M
s:
	m.G0 = d + 48
	fC = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_eq(fC, float64(0)) != 0 {
		goto b
	}
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	cs = 7
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(cr<<1)+uint32(_consts[8]))))
	aE = cr * 12
	U = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[9])))
	fb = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[10])))
	if uint32(fb) <= uint32(U) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[9]))) = U + ct
	fc = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(fc+int32(uint32(U)>>4)))) = uint8(cs)
	V = U
at:
	aF = c + V
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aF))) = 281474976776192
	cu = V + 16
	cv = 2147483647
	if uint32(cu) < uint32(cv) {
		goto au
	}
	cw = cv
av:
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = cw
	bq = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bq
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(V)
	br = 7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = br
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = br
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bq
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c9
	Fn1811(m, b+640, b+128, b+112, b+96, 8)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	bt = 4635329916471083008
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bt
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	da = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dd
	Fn1811(m, b+640, b+80, b+64, b+48, 10)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
b:
	fm = base.B2i32(e == 36)
	if e == 36 {
		goto aw
	}
	if e&2147483519 != 67 {
		goto ax
	}
aw:
	fn = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(f))))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_s(fn)
	bE = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bE
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bF
	bG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bG
	dp = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bG
	dr = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = dr
	Fn1811(m, b+640, b+32, b+16, b, 0)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	if e == 36 {
		goto t
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	fq = fp | 1
	*(*uint8)(unsafe.Add(a, uint32(A)+4)) = uint8(fq)
ax:
	if e != 72 {
		goto t
	}
	cz = 2147483647
	if uint32(h) < uint32(cz) {
		goto ay
	}
	cA = cz
az:
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(f))+12)) = cA
t:
	fr = 0
	aG = *(*int32)(unsafe.Add(a, _consts[74]))
	if aG == fr {
		goto aA
	}
	aH = *(*int32)(unsafe.Add(a, _consts[75]))
	if aA<<2+8 <= aH*3 {
		goto aB
	}
aA:
	Fn1918(m, b+640)
	a = m.M
aC:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dt
	goto c
e:
	bW = 2147483647
	if uint32(y) < uint32(bW) {
		goto aD
	}
	z = bW
aE:
	ez = 0
	bX = *(*int32)(unsafe.Add(a, _consts[73]))
	eA = *(*int32)(unsafe.Add(a, uint32(c+bX)))
	bY = eA << 4
	if bY < ez {
		b7 = bX
		goto aF
	}
	bZ = int32(uint32(bY) >> 2)
	if uint32(bZ|1) < 3 {
		ay = 0
		goto aG
	}
	j = 0
	b0 = bZ
aH:
	R = c + z + j
	eB = 0
	eC = *(*int32)(unsafe.Add(a, _consts[73]))
	eD = *(*int32)(unsafe.Add(a, uint32(c+(j+eC))))
	*(*int32)(unsafe.Add(a, uint32(R))) = eD
	b1 = 4
	eE = *(*int32)(unsafe.Add(a, _consts[73]))
	eF = *(*int32)(unsafe.Add(a, uint32(c+(j+eE)+b1)))
	*(*int32)(unsafe.Add(a, uint32(R+b1))) = eF
	b2 = 8
	eG = *(*int32)(unsafe.Add(a, _consts[73]))
	eH = *(*int32)(unsafe.Add(a, uint32(c+(j+eG)+b2)))
	*(*int32)(unsafe.Add(a, uint32(R+b2))) = eH
	b3 = 12
	eI = *(*int32)(unsafe.Add(a, _consts[73]))
	eJ = *(*int32)(unsafe.Add(a, uint32(c+(j+eI)+b3)))
	*(*int32)(unsafe.Add(a, uint32(R+b3))) = eJ
	b4 = j + 16
	b5 = b0 + -4
	if b5 != 0 {
		j = b4
		b0 = b5
		goto aH
	}
	ay = b4
aG:
	S = 0
aI:
	eK = *(*int32)(unsafe.Add(a, _consts[73]))
	eL = *(*int32)(unsafe.Add(a, uint32(c+ay+(S+eK))))
	*(*int32)(unsafe.Add(a, uint32(c+(ay+z)+S))) = eL
	b6 = S + 4
	if b6 != 8 {
		S = b6
		goto aI
	}
	eM = *(*int32)(unsafe.Add(a, _consts[73]))
	b7 = eM
aF:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(c+b7))) = eN
	*(*int32)(unsafe.Add(a, _consts[73])) = z
	*(*int32)(unsafe.Add(a, uint32(c+z)+4)) = ap << 1
	goto m
D:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aq)>>3))+uint32(_consts[80]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(bV<<1)+uint32(_consts[8]))))
	au = bV * 12
	q = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[9])))
	eh = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[10])))
	if uint32(eh) <= uint32(q) {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[9]))) = q + P
	ei = 0
	ej = *(*int32)(unsafe.Add(a, _consts[11]))
	ek = 254
	*(*uint8)(unsafe.Add(a, uint32(ej+int32(uint32(q)>>4)))) = uint8(ek)
	if P == ei {
		y = q
		goto e
	}
	base.MemoryFill(m, c+q, int32(0), P)
	y = q
	goto e
aK:
	y = at
	goto e
aL:
	ed = 0
	ee = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = ee
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	cT = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(cT) >> 20)
	ef = *(*int32)(unsafe.Add(a, _consts[61]))
	eg = Fn3668(m, ef, 33562026, o)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = o + 32
	goto aK
aM:
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[9]))) = p + O
	d9 = *(*int32)(unsafe.Add(a, _consts[11]))
	ea = -2
	*(*uint8)(unsafe.Add(a, uint32(d9+int32(uint32(p)>>4)))) = uint8(ea)
	if O == 0 {
		at = p
		goto h
	}
	eb = 0
	ec = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, ec+p, eb, O)
	at = p
	goto h
E:
	d5 = 0
	cP = *(*int64)(unsafe.Add(a, _consts[62]))
	cQ = *(*int64)(unsafe.Add(a, _consts[63]))
	aW = cP + cQ
	aa = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	cR = *(*int64)(unsafe.Add(a, _consts[65]))
	if cR < 51 {
		ac = aa
		goto aN
	}
	cS = *(*int64)(unsafe.Add(a, _consts[66]))
	aX = cS << 1
	aY = 134217728
	if aX < aY {
		goto aO
	}
	ab = aY
aP:
	if aa < ab {
		goto aQ
	}
	aZ = aa
aR:
	ac = aZ
aN:
	a0 = 134217728
	a1 = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
	if uint64(a1) < uint64(a0) {
		goto aS
	}
	F = 0
aT:
	a2 = 1048576
	if uint64(a2) < uint64(F) {
		goto aU
	}
	a3 = a2
aV:
	if uint64(F) < uint64(ac) {
		goto aW
	}
	a4 = ac
aX:
	if aW < a4 {
		goto aY
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn3717(m, aW)
	a = m.M
aY:
	if uint32(w) < 8193 {
		goto aZ
	}
	d6 = Fn3718(m, w, 0)
	a = m.M
	at = d6
	goto h
aO:
	ab = aX
	goto aP
aQ:
	aZ = ab
	goto aR
aS:
	F = int64(uint64(a0-a1) >> 2)
	goto aT
aU:
	a3 = F
	goto aV
aW:
	a4 = a3
	goto aX
aZ:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+7)>>3))+uint32(_consts[58]))))
	d7 = Fn3716(m, ar)
	a = m.M
	if d7 == 0 {
		goto aL
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[8]))))
	as = ar * 12
	p = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[9])))
	d8 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[10])))
	if uint32(d8) <= uint32(p) {
		w = O
		goto n
	}
	goto aM
aJ:
	el = m.G0
	r = el - 32
	m.G0 = r
	x = P
u:
	em = *(*int32)(unsafe.Add(a, _consts[57]))
	if em != 0 {
		goto a0
	}
	Fn3698(m)
	a = m.M
	goto u
a1:
	y = ax
	goto e
a2:
	ev = 0
	ew = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(r+16))) = ew
	*(*int32)(unsafe.Add(a, uint32(r))) = x
	cY = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = int64(uint64(cY) >> 20)
	ex = *(*int32)(unsafe.Add(a, _consts[61]))
	ey = Fn3668(m, ex, 33562026, r)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = r + 32
	goto a1
a3:
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[9]))) = s + Q
	er = *(*int32)(unsafe.Add(a, _consts[11]))
	es = -2
	*(*uint8)(unsafe.Add(a, uint32(er+int32(uint32(s)>>4)))) = uint8(es)
	if Q == 0 {
		ax = s
		goto i
	}
	et = 0
	eu = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, eu+s, et, Q)
	ax = s
	goto i
a0:
	en = 0
	cU = *(*int64)(unsafe.Add(a, _consts[62]))
	cV = *(*int64)(unsafe.Add(a, _consts[63]))
	a5 = cU + cV
	ad = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	cW = *(*int64)(unsafe.Add(a, _consts[65]))
	if cW < 51 {
		af = ad
		goto a4
	}
	cX = *(*int64)(unsafe.Add(a, _consts[66]))
	a6 = cX << 1
	a7 = 134217728
	if a6 < a7 {
		goto a5
	}
	ae = a7
a6:
	if ad < ae {
		goto a7
	}
	a8 = ad
a8:
	af = a8
a4:
	a9 = 134217728
	ba = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
	if uint64(ba) < uint64(a9) {
		goto a9
	}
	G = 0
ba:
	bb = 1048576
	if uint64(bb) < uint64(G) {
		goto bb
	}
	bc = bb
bc:
	if uint64(G) < uint64(af) {
		goto bd
	}
	bd = af
be:
	if a5 < bd {
		goto bf
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn3717(m, a5)
	a = m.M
bf:
	if uint32(x) < 8193 {
		goto bg
	}
	eo = Fn3718(m, x, 0)
	a = m.M
	ax = eo
	goto i
a5:
	ae = a6
	goto a6
a7:
	a8 = ae
	goto a8
a9:
	G = int64(uint64(a9-ba) >> 2)
	goto ba
bb:
	bc = G
	goto bc
bd:
	bd = bc
	goto be
bg:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+7)>>3))+uint32(_consts[58]))))
	ep = Fn3716(m, av)
	a = m.M
	if ep == 0 {
		goto a2
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[8]))))
	aw = av * 12
	s = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[9])))
	eq = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[10])))
	if uint32(eq) <= uint32(s) {
		x = Q
		goto u
	}
	goto a3
aD:
	z = y
	goto aE
ab:
	eQ = Fn3696(m, ca, b8)
	a = m.M
	h = eQ
	goto ac
ad:
	cd = cb
	goto ae
g:
	ag = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto r
af:
	if base.F64_ge(f, float64(0)) == 0 {
		goto bh
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto g
	}
bh:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto v
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto v
	}
	ci = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
bi:
	ag = base.I64_extend_i32_u(ci) | -2212217395085312
	goto r
ag:
	bg = 9221120237041090560
	goto ah
v:
	eU = 0
	cg = Fn3674(m, eU, 4)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = cg + eV
	bh = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(aB))) = base.F64_lt(f, float64(0))
	if uint64(bh) < 4294967296 {
		goto bj
	}
	ch = 2
bk:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ch
	ci = cg
	goto bi
bj:
	ch = 1
	goto bk
aj:
	cj = -2147483648
	goto ak
al:
	ck = 0
	goto am
an:
	if 8 < uint32(e+-40) {
		goto bl
	}
	k = *(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(f))))
	if 18444492273895866367 < uint64(k) {
		goto bm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = k
w:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bv
	de = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = de
	if base.I32_wrap_i64(bv) != 0 {
		goto bn
	}
	fD = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if base.I32_trunc_sat_f64_u(fD) == 0 {
		goto b
	}
bn:
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bw
	bx = 4645603753121021952
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bx
	df = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bw
	dh = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = di
	Fn1811(m, b+640, b+288, b+272, b+256, 10)
	a = m.M
	fg = m.ExcPending
	if fg == 0 {
		goto b
	}
a:
	return
ao:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	e8 = *(*int32)(unsafe.Add(a, _consts[1]))
	fB = *(*float64)(unsafe.Add(a, uint32(aC)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8+base.I32_trunc_sat_f64_u(fB))))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e9)+uint32(_consts[12]))))
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_convert_i32_u(int32(uint32(fa)>>4) & 1)
	goto s
ap:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(C))) = 0
	goto s
ar:
	e7 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	i = *(*int64)(unsafe.Add(a, uint32(cq+e7)))
	if i == 0 {
		bn = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = bn
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = bn
		goto d
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
		goto d
	}
	if i&4398046511104 != 0 {
		Fn3675(m, d+32, i)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto d
as:
	fd = Fn3696(m, ct, cs)
	a = m.M
	V = fd
	goto at
au:
	cw = cu
	goto av
bl:
	if e != 9 {
		goto bo
	}
	cy = c + base.I32_trunc_sat_f64_u(f)
	fh = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_s(fh)
	by = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = by
	bz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bz
	bA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bA
	dj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bA
	dl = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dl
	Fn1811(m, b+640, b+336, b+320, b+304, 8)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = 1
	*(*uint8)(unsafe.Add(a, uint32(cy)+20)) = uint8(fj)
	goto b
bm:
	if k&4398046511104 != 0 {
		cx = b + 640
		*(*int64)(unsafe.Add(a, uint32(cx)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cx))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto w
bo:
	if e != 72 {
		goto b
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(f))))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(fk)
	bB = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bB
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bC
	bD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bD
	dm = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bD
	do = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = do
	Fn1811(m, b+640, b+384, b+368, b+352, 8)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	goto b
ay:
	cA = h
	goto az
aB:
	u = *(*int64)(unsafe.Add(a, uint32(B)))
	if 18444492273895866367 < uint64(u) {
		goto bp
	}
	aI = aG
	aJ = aH
	aM = base.F64_reinterpret_i64(u)
x:
	cC = base.I32_trunc_sat_f64_u(aM)
	cD = 2147483647
	if uint32(cC) < uint32(cD) {
		goto bq
	}
	aK = cD
br:
	cE = (int32(uint32(aK)>>16) ^ aK) * 2146121005
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(B)+12)))
	cF = int32(uint32(cE)>>15) ^ fv ^ cE
bs:
	cG = cF & (aJ + -1)
	cH = c + aI + cG<<2
	fw = *(*int32)(unsafe.Add(a, uint32(cH)))
	if fw != 0 {
		cF = cG + 1
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = cf
	goto aC
bp:
	if u&4398046511104 != 0 {
		cB = b + 640
		*(*int64)(unsafe.Add(a, uint32(cB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		fs = 0
		ft = *(*int32)(unsafe.Add(a, _consts[74]))
		fu = *(*int32)(unsafe.Add(a, _consts[75]))
		fE = *(*float64)(unsafe.Add(a, uint32(b)+640))
		aI = ft
		aJ = fu
		aM = fE
		goto x
	}
	aI = aG
	aJ = aH
	aM = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto x
bq:
	aK = cC
	goto br
}
func Fn1814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, cm, b, aA, cn, co, cp, aB, D, V, aC, n, E, W, aD, aE int32
	var aF, aG, X, aH, Y, u, aI, aJ, aK, aL, F, Z, v, aM, aN, aO int32
	var aa, ab, aP, aQ, aR, aS, aT, cq, ac, G, aU, aV, cr, aW, H, ad int32
	var cs, aX, ae, aY, aZ, w, a0, a1, i, c, e, o, I, ct, af, x int32
	var a2, a3, a4, a5, J, a6, cu, cv, a7, a8, y, ag, cw, a9, cx, ba int32
	var bb, cy, bc, K, cz, ah, ai, L, bd, be, cA, N, aj, O, cB, bf int32
	var z, bg, bh, cC, bi, bj, cD, bk, ak, cE, cF, bl, al, bm, bn, A int32
	var bo, cG, cH, am, an, ao, cI, bp, cJ, p, cK, bq, br, bs, cL, cM int32
	var cN, P, ap, cO, cP, bt, bu, bv, bw, bx, by, Q, cQ, aq, ar, cR int32
	var bz, bA, cS, R, bB, cT, bC, bD, cU, bE, d, bF, bG, S, bH, bI int32
	var T, bJ, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, f, c5, B, q int32
	var bK, c6, j, bL, as, bM, bN, bO, c7, c8, c9, da, db, dc, dd, de int32
	var df, g, k, r, dg, dh, di, bP, dj, bQ, bR, bS, bT, dk, dl, bU int32
	var dm, dn, do, bV, bW, bX, bY, bZ, dp, dq, dr, b0, b1, ds, b2, b3 int32
	var dt, du, dv, b4, dw, dx, at, dy, dz, dA, au, dB, dC, b5, dD, dE int32
	var dF, dG, dH, b6, b7, dI, b8, b9, dJ, dK, dL, ca, dM, dN, av, dO int32
	var dP, dQ, aw, dR, dS, cb, dT, dU, dV, dW, dX int32
	var cc, dY, dZ, d0, d1, d2, d3, ax, d4, ay, l, cd, d5, d6, d7, d8 int64
	var ce, cf, d9, ea, cg, eb, ec, ch, ed, ee, ef, ci, eg, eh, ei, ej int64
	var ek, el, em, en, eo, ep, eq, er, es, et, cj int64
	var eu, h, az, ev, C, s, ew, ex, ck, cl, ey, U float64
	_, _, _ = c4, dd, dh
	t = l5
	cm = m.G0
	b = cm - 320
	m.G0 = b
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aA = base.I32_wrap_i64(cc)
	if aA == 7 {
		ay = cc
		goto u
	}
	if aA != 36 {
		goto v
	}
	dY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d1
	Fn1816(m, b+256, b+240, b+224)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if co != 0 {
		goto j
	}
	eu = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.I32_trunc_sat_f64_u(eu) != 0 {
		goto j
	}
v:
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d3
	Fn1767(m, b+304, b+208)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto c
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ax
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l1))) = d4
	if base.I32_wrap_i64(ax) != 7 {
		goto b
	}
	ay = ax
u:
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	aB = 0
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	D = base.I32_wrap_i64(l)
	if D == 5 {
		i = aB
		goto k
	}
	V = base.I32_trunc_sat_f64_u(h)
	aC = 2147483647
	if uint32(V) < uint32(aC) {
		goto w
	}
	n = aC
x:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*int32)(unsafe.Add(a, uint32(E+V)))
	if D != 67 {
		goto y
	}
	aD = 1
	aE = W << (uint(aD) % 32)
	if aD <= aE {
		goto z
	}
	w = 374761393
h:
	a0 = (int32(uint32(w)>>15) ^ w) * -2048144777
	a1 = (int32(uint32(a0)>>13) ^ a0) * -1028477379
	i = int32(uint32(a1)>>16) ^ a1
k:
	az = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(az)
	if c == 0 {
		d = aB
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	o = e + c
	I = int32(*(*uint16)(unsafe.Add(a, uint32(o)+6)))
	if I != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = az
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	af = ct * 20
	x = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a2 = af + x
	if D != 5 {
		goto B
	}
	if af < 1 {
		goto f
	}
	a3 = base.I32_trunc_sat_f64_u(h)
	a4 = 2147483647
	if uint32(a3) < uint32(a4) {
		goto C
	}
	a5 = a4
D:
	J = x
E:
	a6 = e + J
	cu = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	if cu != a5 {
		goto F
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(a6+18))))
	if cv&255 == 5 {
		p = J
		goto e
	}
F:
	a7 = J + 20
	if a7 < a2 {
		J = a7
		goto E
	}
f:
	d = 0
a:
	ew = *(*float64)(unsafe.Add(a, uint32(l4)))
	bF = base.I32_trunc_sat_f64_u(ew)
	bG = 2147483647
	if uint32(bF) < uint32(bG) {
		goto G
	}
	S = bG
H:
	ex = *(*float64)(unsafe.Add(a, uint32(l3)))
	bH = base.I32_trunc_sat_f64_u(ex)
	bI = 2147483647
	if uint32(bH) < uint32(bI) {
		goto I
	}
	T = bI
J:
	if d != 0 {
		goto K
	}
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ch
	ed = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ed
	bJ = base.I32_wrap_i64(ch)
	if bJ == 7 {
		goto l
	}
	if bJ != 33 {
		goto L
	}
	ee = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ef
	Fn1817(m, b+304, b+64)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto c
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(ci+-1) {
		goto M
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+304))
	cl = float64(0)
	U = base.F64_convert_i32_u(base.F64_gt(ck, cl) | base.F64_lt(ck, cl) ^ 1)
i:
	if base.F64_ne(U, float64(0)) != 0 {
		goto N
	}
O:
	ek = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = en
	c1 = *(*int32)(unsafe.Add(a, _consts[1]))
	c2 = Fn1532(m, b+16, b, i, t)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto c
	}
	g = c1
	k = c2
m:
	r = g + c
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if dg&16 == 0 {
		goto P
	}
	dh = 0
	di = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = di + 1
P:
	bP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	if dj != 0 {
		goto Q
	}
	bQ = g + k*20 + bP
	*(*int32)(unsafe.Add(a, uint32(bQ+12))) = S
	*(*int32)(unsafe.Add(a, uint32(bQ+8))) = T
R:
	dm = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bV = g + dm
	bW = 20
S:
	bX = *(*int32)(unsafe.Add(a, uint32(bV+bW*k)))
	bY = 3
	bZ = int32(uint32(bX)>>(uint(bY)%32)) & 252
	dp = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[82]))) = int32(int64(int32(1)<<(uint(bX)%32)) | int64(dp))
	dq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(dq) < uint32(bY) {
		goto d
	}
	if c == 0 {
		goto d
	}
	dr = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[57]))
	if b0 == dr {
		goto d
	}
	b1 = int32(uint32(c) >> 4)
	if uint32(c) < uint32(b0) {
		goto T
	}
	ds = *(*int32)(unsafe.Add(a, _consts[83]))
	b2 = int32(uint32(c) >> 5)
	b3 = ds + b2&134217472 + b2&224
	eq = *(*int64)(unsafe.Add(a, uint32(b3)))
	er = *(*int64)(unsafe.Add(a, uint32(b3)+16))
	if eq&(int64(1)<<(uint(base.I64_extend_i32_u(b1))%64))&(er^-1) == 0 {
		goto U
	}
T:
	dt = *(*int32)(unsafe.Add(a, _consts[84]))
	du = 1
	*(*uint8)(unsafe.Add(a, uint32(dt+int32(uint32(c)>>9)))) = uint8(du)
U:
	dv = *(*int32)(unsafe.Add(a, _consts[11]))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(dv+b1))))
	if b4 == 7 {
		goto d
	}
	if b4 == 246 {
		goto d
	}
	dw = 7
	dx = *(*int32)(unsafe.Add(a, _consts[85]))
	at = int32(uint32(c) >> 13)
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dx+at))))
	switch dy + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
d:
	dG = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if uint32(dG) < 3 {
		goto b
	}
	if c == 0 {
		goto b
	}
	dH = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[57]))
	if b6 == dH {
		goto b
	}
	b7 = int32(uint32(c) >> 4)
	if uint32(c) < uint32(b6) {
		goto X
	}
	dI = *(*int32)(unsafe.Add(a, _consts[83]))
	b8 = int32(uint32(c) >> 5)
	b9 = dI + b8&134217472 + b8&224
	es = *(*int64)(unsafe.Add(a, uint32(b9)))
	et = *(*int64)(unsafe.Add(a, uint32(b9)+16))
	if es&(int64(1)<<(uint(base.I64_extend_i32_u(b7))%64))&(et^-1) == 0 {
		goto Y
	}
X:
	dJ = *(*int32)(unsafe.Add(a, _consts[84]))
	dK = 1
	*(*uint8)(unsafe.Add(a, uint32(dJ+int32(uint32(c)>>9)))) = uint8(dK)
Y:
	dL = *(*int32)(unsafe.Add(a, _consts[11]))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(dL+b7))))
	if ca == 7 {
		goto b
	}
	if ca == 246 {
		goto b
	}
	dM = 7
	dN = *(*int32)(unsafe.Add(a, _consts[85]))
	av = int32(uint32(c) >> 13)
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN+av))))
	switch dO + -1 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
b:
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cj
	*(*int64)(unsafe.Add(a, uint32(l0))) = cj
	m.G0 = b + 320
	return
g:
	Fn3694(m, 42, 4560)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn3694(m, 42, 4592)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ac = W + n
	if W < 4 {
		H = n
		ad = 374761393
		goto ab
	}
	G = n
	aU = 374761393
ac:
	aV = G + 4
	cr = *(*int32)(unsafe.Add(a, uint32(E+4+G)))
	aW = base.I32_rotl(cr*-1028477379+aU, int32(17)) * 668265263
	if G+8 <= ac {
		G = aV
		aU = aW
		goto ac
	}
	H = aV
	ad = aW
ab:
	if ac == H {
		ae = ad
		goto ad
	}
	cs = *(*int32)(unsafe.Add(a, uint32(E+H)+4))
	aX = -1
	ae = base.I32_rotl(cs&int32(int64(aX<<(uint((ac-H)<<3)%32))^int64(aX))*-1028477379+ad, int32(17)) * 668265263
ad:
	aY = (int32(uint32(ae)>>15) ^ ae) * -2048144777
	aZ = (int32(uint32(aY)>>13) ^ aY) * -1028477379
	i = int32(uint32(aZ)>>16) ^ aZ
	goto k
j:
	Fn3694(m, 42, 4560)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
w:
	n = V
	goto x
z:
	aF = aE + n
	aG = 0
	X = aG
	aH = aG
	Y = 374761393
	u = n + 2
ae:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(E+u+2))))
	aJ = int32(int64(aI&255<<(uint(X)%32)) | int64(aH))
	aK = X + 8
	if aK != 32 {
		F = aK
		Z = aJ
		v = Y
		goto af
	}
	aL = 0
	F = aL
	Z = aL
	v = base.I32_rotl(aJ*-1028477379+Y, int32(17)) * 668265263
af:
	aM = int32(uint32(aI) >> 8)
	if aM == 0 {
		aa = F
		ab = Z
		goto ag
	}
	aN = int32(int64(aM<<(uint(F)%32)) | int64(Z))
	aO = F + 8
	if aO == 32 {
		goto ah
	}
	aa = aO
	ab = aN
ag:
	if aF <= u {
		goto ai
	}
	aR = aa
	aS = ab
	aT = v
aj:
	X = aR
	aH = aS
	Y = aT
	u = u + 2
	goto ae
ai:
	if aa == 0 {
		w = v
		goto h
	}
	w = base.I32_rotl(ab*-1028477379+v, int32(17)) * 668265263
	goto h
ah:
	aP = base.I32_rotl(aN*-1028477379+v, int32(17)) * 668265263
	aQ = 0
	if u < aF {
		aR = aQ
		aS = aQ
		aT = aP
		goto aj
	}
	w = aP
	goto h
A:
	if D != 5 {
		goto ak
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if bs != 0 {
		goto al
	}
	d = 0
	goto a
e:
	if p != 0 {
		goto am
	}
	d = 0
	goto a
B:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if a8&8 != 0 {
		goto an
	}
	if af < 1 {
		goto f
	}
	y = x
ao:
	ag = e + y
	cw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cw != i {
		goto ap
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if a9 == base.I32_trunc_sat_f64_u(h) {
		p = y
		goto e
	}
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(ag+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_s(a9)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cd
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d6
	cx = Fn3787(m, b+112, b+96)
	a = m.M
	if cx != 0 {
		p = y
		goto e
	}
ap:
	ba = y + 20
	if ba < a2 {
		y = ba
		goto ao
	}
	goto f
C:
	a5 = a3
	goto D
an:
	if a8&32 == 0 {
		goto aq
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d8
	bb = b + 304
	cy = 0
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	ev = *(*float64)(unsafe.Add(a, uint32(b+160)))
	K = bc + base.I32_trunc_sat_f64_u(ev)
	cz = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ah = bc + cz
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+19)))
	L = ai & 31
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	be = int32(1) << (uint(ai) % 32)
	if be < 16 {
		N = cy
		goto n
	}
	if 15 < uint32(L) {
		goto ar
	}
	C = base.F64_convert_i32_u(int32(5) << (uint(L) % 32))
as:
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto o
	}
	N = base.I32_trunc_sat_f64_s(C)
n:
	aj = int32(int64(ah) + int64(int32(20)<<(uint(ai)%32)))
	if N == 0 {
		goto at
	}
	base.MemoryFill(m, aj, int32(0), N)
at:
	if bd < 1 {
		goto au
	}
	O = 0
av:
	cB = *(*int32)(unsafe.Add(a, uint32(ah+O*20)))
	bf = cB
aw:
	z = bf & int32(int64(int32(2)<<(uint(L)%32))+int64(int32(-1)))
	if be < 32769 {
		goto ax
	}
	bg = 2
	bh = aj + int32(uint32(z)>>(uint(bg)%32))*20 + z<<(uint(bg)%32)&12
	cC = *(*int32)(unsafe.Add(a, uint32(bh)))
	if cC != 0 {
		goto p
	}
	bi = O + 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	ak = bi
ay:
	if ak != bd {
		O = ak
		goto av
	}
au:
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(bb))) = ce
	*(*int64)(unsafe.Add(a, uint32(bb)+8)) = ce
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	cF = cE & 223
	*(*uint8)(unsafe.Add(a, uint32(K)+4)) = uint8(cF)
aq:
	bl = e + x
	al = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+19)))
	bm = int32(int64(bl) + int64(int32(20)<<(uint(al)%32)))
	bn = i
az:
	A = bn & int32(int64(int32(2)<<(uint(al)%32))+int64(int32(-1)))
	if int32(1)<<(uint(al)%32) < 32769 {
		goto aA
	}
	bo = 2
	cG = *(*int32)(unsafe.Add(a, uint32(bm+int32(uint32(A)>>(uint(bo)%32))*20+A<<(uint(bo)%32)&12)))
	am = cG
aB:
	if am == 0 {
		goto f
	}
	an = x + -20 + am*20
	ao = e + an
	cI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cI != i {
		goto aC
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if bp == base.I32_trunc_sat_f64_u(h) {
		p = an
		goto e
	}
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(ao)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_s(bp)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cf
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ea
	cJ = Fn3787(m, b+144, b+128)
	a = m.M
	if cJ != 0 {
		p = an
		goto e
	}
aC:
	bn = A + 1
	goto az
o:
	cA = Fn3683(m, C)
	a = m.M
	N = cA
	goto n
ar:
	C = base.F64_convert_i32_s(int32(10) << (uint(L) % 32))
	goto as
aD:
	bk = O + 1
	*(*uint16)(unsafe.Add(a, uint32(bj))) = uint16(bk)
	ak = bk
	goto ay
p:
	bf = z + 1
	goto aw
ax:
	bj = aj + z>>3*20 + z<<1&14
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	if cD == 0 {
		goto aD
	}
	goto p
aA:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(bm+A>>3*20+A<<1&14))))
	am = cH
	goto aB
am:
	cK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	s = base.F64_add(base.F64_div(base.F64_convert_i32_s(p-cK), float64(20)), float64(1))
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto aE
	}
	if base.F64_lt(s, float64(2.147483648e+09)) != 0 {
		d = base.I32_trunc_sat_f64_s(s)
		goto a
	}
aE:
	if base.F64_lt(s, float64(0)) != 0 {
		goto aF
	}
	bq = 2147483647
aG:
	if base.F64_ne(s, s) != 0 {
		goto aH
	}
	br = bq
aI:
	d = br
	goto a
aF:
	bq = -2147483648
	goto aG
aH:
	br = 0
	goto aI
aJ:
	d = ap + 1
	goto a
ak:
	if I != 1 {
		goto aK
	}
	d = 0
	goto a
al:
	cL = 0
	cM = *(*int32)(unsafe.Add(a, _consts[39]))
	cN = *(*int32)(unsafe.Add(a, uint32(e+cM+I*24)+8))
	P = cN + e + 17
	ap = cL
aL:
	cO = *(*int32)(unsafe.Add(a, uint32(P+-5)))
	if cO != base.I32_trunc_sat_f64_u(h) {
		goto aM
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cP&255 == 5 {
		goto aJ
	}
aM:
	bt = ap + 1
	if bs != bt {
		P = P + 12
		ap = bt
		goto aL
	}
	d = 0
	goto a
aK:
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[39]))
	bw = I * 24
	bx = bv + bw
	by = e + bx
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(by)+6)))
	if 11 < uint32(Q) {
		goto aN
	}
	if Q == 0 {
		d = bu
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(by)+8))
	aq = e + cQ + 8
	ar = 0
aO:
	cR = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cR == i {
		goto aP
	}
	bz = ar + 1
	if Q != bz {
		aq = aq + 12
		ar = bz
		goto aO
	}
	d = 0
	goto a
q:
	cT = *(*int32)(unsafe.Add(a, uint32(e+bB+bw)+8))
	bC = e + cT + R*12
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if bD != base.I32_trunc_sat_f64_u(h) {
		goto aQ
	}
	d = R
	goto a
aP:
	R = ar + 1
	bB = bv
	goto q
aN:
	bA = Fn2050(m, bx, Q, i)
	a = m.M
	if bA == 0 {
		d = bu
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, _consts[39]))
	R = bA
	bB = cS
	goto q
aQ:
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(bC+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_s(bD)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cg
	eb = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ec
	cU = Fn3787(m, b+192, b+176)
	a = m.M
	if cU != 0 {
		goto aR
	}
	bE = 0
aS:
	d = bE
	goto a
aR:
	bE = R
	goto aS
G:
	S = bF
	goto H
I:
	T = bH
	goto J
K:
	c4 = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	c5 = *(*int32)(unsafe.Add(a, _consts[39]))
	B = f + c
	q = int32(*(*uint16)(unsafe.Add(a, uint32(B)+6)))
	if q != 0 {
		goto aT
	}
	bK = B + 12
aU:
	c6 = *(*int32)(unsafe.Add(a, uint32(bK)))
	j = d + -1
	if q != 0 {
		goto aV
	}
	bL = 20
aW:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f+c6+j*bL+16))))
	if as&2 != 0 {
		goto r
	}
	if as&5 != t&7 {
		goto g
	}
	if as&8 != 0 {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if q != 0 {
		goto aX
	}
	bN = j*20 + 8
aY:
	bO = bN + f
	c7 = *(*int32)(unsafe.Add(a, uint32(bO+bM)+4))
	if c7 != S {
		goto g
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bO+bM)))
	if c8 != T {
		goto g
	}
	if t&8 != 0 {
		goto g
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = az
	if q == 0 {
		goto aZ
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[39]))
	da = *(*int32)(unsafe.Add(a, uint32(f+c9+q*24)+8))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(f+da+j*12+16))))
	if t == db {
		g = f
		k = j
		goto m
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ep
	Fn1533(m, b+304, b+80)
	a = m.M
aZ:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if dc&16 == 0 {
		goto a0
	}
	dd = 0
	de = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = de + 1
a0:
	df = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*uint8)(unsafe.Add(a, uint32(f+df+j*20)+16)) = uint8(t)
	g = f
	k = j
	goto m
l:
	cZ = *(*int32)(unsafe.Add(a, _consts[1]))
	ey = *(*float64)(unsafe.Add(a, uint32(b)+288))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+base.I32_trunc_sat_f64_u(ey))+4)))
	U = base.F64_convert_i32_u(c0 & 1)
	goto i
L:
	ei = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ej
	Fn1767(m, b+288, b+32)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cY != 7 {
		goto O
	}
	goto l
M:
	if base.B2i32(ci == 0) != 0 {
		U = base.F64_convert_i32_u(int32(1))
		goto i
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eh
	cW = Fn3680(m, b+48)
	a = m.M
	U = base.F64_convert_i32_u(base.B2i32(cW == 0))
	goto i
aT:
	bK = f + c5 + q*24 + 8
	goto aU
aV:
	bL = 12
	goto aW
aX:
	bN = j<<3 + j&-8 + 8
	goto aY
a1:
	dn = *(*int32)(unsafe.Add(a, _consts[39]))
	do = *(*int32)(unsafe.Add(a, uint32(g+dn+bU*24)+8))
	bV = g + do + 8
	bW = bR
	goto S
Q:
	bR = 12
	bS = k << 3
	bT = g + bS + k&-8 + bP
	*(*int32)(unsafe.Add(a, uint32(bT+bR))) = S
	*(*int32)(unsafe.Add(a, uint32(bT+8))) = T
	dk = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dl = 255
	*(*uint8)(unsafe.Add(a, uint32(g+dk+k+bS&-64))) = uint8(dl)
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	if bU != 0 {
		goto a1
	}
	goto R
s:
	dF = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(dF+int32(uint32(c)>>4)))) = uint8(dw)
	goto d
W:
	if c&8191 != 0 {
		goto d
	}
	goto s
V:
	dz = 0
	dA = *(*int32)(unsafe.Add(a, _consts[86]))
	au = dA + at*12
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(au)+2)))
	if dB&8 == dz {
		b5 = at
		goto a2
	}
	dC = *(*int32)(unsafe.Add(a, uint32(au)+8))
	b5 = dC
a2:
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	dE = base.I32_rem_u_s(c-b5<<13, dD)
	if dE == 0 {
		goto s
	}
	goto d
t:
	dV = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(dV+int32(uint32(c)>>4)))) = uint8(dM)
	goto b
aa:
	if c&8191 != 0 {
		goto b
	}
	goto t
Z:
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[86]))
	aw = dQ + av*12
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+2)))
	if dR&8 == dP {
		cb = av
		goto a3
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	cb = dS
a3:
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	dU = base.I32_rem_u_s(c-cb<<13, dT)
	if dU == 0 {
		goto t
	}
	goto b
	goto b
}
func Fn1860(m *base.Module) int32 {
	b := m.M
	var aP, a, r, aQ, s, t, u, p, d, aR, aS, aT, c, q, v, w int32
	var x, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, y int32
	var z, A, B, C, D, e, bh, E, F, G, H, bi, bj, I, J, K int64
	var L, f, bk, bl, N, O, P, Q, g, bm, bn, R, S, T, U, h int64
	var bo, bp, V, W, X, Y, i, bq, br, Z, aa, ab, ac, j, bs, bt int64
	var ad, ae, af, ag, k, bu, bv, ah, ai, aj, ak, l, bw, bx, al, am int64
	var an, ao, n, by, bz, ap, aq, ar, as, o, bA, bB, at, au, av, aw int64
	var bC, bD, ax, ay, az, aA, bE, bF, aB, aC, aD, aE, bG, bH, aF, aG int64
	var bI, bJ, bK, bL, aH, aI, bM, bN, bO, bP, aJ, aK, bQ, bR, bS, bT int64
	var aL, aM, bU, bV, bW, bX, aN, bY, bZ, b0, b1, b2 int64
	var aO float64
	aP = m.G0
	a = aP - 1808
	m.G0 = a
	r = *(*int32)(unsafe.Add(b, _consts[87]))
	if r != 0 {
		y = r
		goto b
	}
	aQ = *(*int32)(unsafe.Add(b, _consts[1]))
	s = int32(*(*uint8)(unsafe.Add(b, _consts[88])))
	t = 7
	u = int32(*(*uint16)(unsafe.Add(b, uint32(s<<1)+uint32(_consts[8]))))
	p = s * 12
	d = *(*int32)(unsafe.Add(b, uint32(p)+uint32(_consts[9])))
	aR = *(*int32)(unsafe.Add(b, uint32(p)+uint32(_consts[10])))
	if uint32(aR) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(p)+uint32(_consts[9]))) = d + u
	aS = *(*int32)(unsafe.Add(b, _consts[11]))
	*(*uint8)(unsafe.Add(b, uint32(aS+int32(uint32(d)>>4)))) = uint8(t)
	c = d
d:
	q = aQ + c
	*(*int32)(unsafe.Add(b, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(q))) = 281474978283520
	v = c + 16
	w = 2147483647
	if uint32(v) < uint32(w) {
		goto e
	}
	x = w
f:
	*(*int32)(unsafe.Add(b, uint32(q)+12)) = x
	*(*int32)(unsafe.Add(b, _consts[87])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+1792)) = base.F64_convert_i32_u(c)
	z = 4676898053070782464
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = z
	A = 4680213080628527104
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = A
	B = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = B
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = C
	D = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = D
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = D
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = e
	Fn1814(m, a+1728, a+1056, a+1040, a+1024, a+1008, 3)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	E = 4678072331489247232
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = E
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = F
	G = 4680211981116899328
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = G
	H = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = H
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bj
	Fn1811(m, a+1728, a+992, a+976, a+960, 10)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	I = 4676900252094038016
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = I
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = J
	K = 4680209782093643776
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = K
	L = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = L
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = f
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bl
	Fn1814(m, a+1728, a+944, a+928, a+912, a+896, 3)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	N = 4677393932814909440
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = O
	P = 4680210331849457664
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = P
	Q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = Q
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = g
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bn
	Fn1814(m, a+1728, a+880, a+864, a+848, a+832, 3)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	R = 4677396131838164992
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = R
	S = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = S
	T = 4680211431361085440
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = T
	U = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = U
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = h
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bp
	Fn1814(m, a+1728, a+816, a+800, a+784, a+768, 3)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	V = 4677398330861420544
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = V
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = W
	X = 4680212530872713216
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = X
	Y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = Y
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = i
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = br
	Fn1814(m, a+1728, a+752, a+736, a+720, a+704, 3)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Z = 4677400529884676096
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = Z
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = aa
	ab = 4680208682582016000
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = ab
	ac = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = ac
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = j
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bt
	Fn1814(m, a+1728, a+688, a+672, a+656, a+640, 3)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ad = 4677402728907931648
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = ad
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ae
	af = 4680215279651782656
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = af
	ag = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ag
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = k
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bv
	Fn1814(m, a+1728, a+624, a+608, a+592, a+576, 3)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ah = 4677407126954442752
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = ah
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = ai
	aj = 4680213630384340992
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = aj
	ak = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ak
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = l
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bx
	Fn1814(m, a+1728, a+560, a+544, a+528, a+512, 3)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	al = 4677391733791653888
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = al
	am = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = am
	an = 4680210881605271552
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = an
	ao = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = ao
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = n
	by = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bz
	Fn1814(m, a+1728, a+496, a+480, a+464, a+448, 3)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ap = 4677404927931187200
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = ap
	aq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aq
	ar = 4680215829407596544
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = ar
	as = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = as
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = o
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bB
	Fn1814(m, a+1728, a+432, a+416, a+400, a+384, 3)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	at = 4658604378607845376
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = at
	au = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = au
	av = 4680214729895968768
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = av
	aw = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aw
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bD
	Fn1811(m, a+1728, a+368, a+352, a+336, 10)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ax = 4676641866861510656
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = ax
	ay = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = ay
	az = 4680209232337829888
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = az
	aA = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aA
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bF
	Fn1811(m, a+1728, a+320, a+304, a+288, 10)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	aB = 4678075630024130560
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = aB
	aC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = aC
	aD = 4680214180140154880
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aD
	aE = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aE
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bH
	Fn1811(m, a+1728, a+272, a+256, a+240, 10)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aF = 4680206483558760448
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = aF
	aG = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aG
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bJ
	bK = *(*int64)(unsafe.Add(b, _consts[89]))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bK
	bL = *(*int64)(unsafe.Add(b, _consts[90]))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bL
	Fn1811(m, a+1728, a+224, a+208, a+192, 10)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aH = 4680207583070388224
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = aH
	aI = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aI
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bN
	bO = *(*int64)(unsafe.Add(b, _consts[91]))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bO
	bP = *(*int64)(unsafe.Add(b, _consts[92]))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bP
	Fn1811(m, a+1728, a+176, a+160, a+144, 10)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	aJ = 4680207033314574336
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = aJ
	aK = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aK
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bR
	bS = *(*int64)(unsafe.Add(b, _consts[93]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bS
	bT = *(*int64)(unsafe.Add(b, _consts[94]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bT
	Fn1811(m, a+1728, a+128, a+112, a+96, 10)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aL = 4680208132826202112
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = aL
	aM = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aM
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bV
	bW = *(*int64)(unsafe.Add(b, _consts[95]))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bW
	bX = *(*int64)(unsafe.Add(b, _consts[96]))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bX
	Fn1811(m, a+1728, a+80, a+64, a+48, 10)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = 4635329916471083008
	bc = *(*int32)(unsafe.Add(b, _consts[97]))
	if bc != 0 {
		aO = float64(73800)
		goto g
	}
	bd = Fn2094(m)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aO = base.F64_convert_i32_u(bd)
g:
	*(*float64)(unsafe.Add(b, uint32(a)+1072)) = aO
	aN = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = aN
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aN
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a))) = b2
	Fn1811(m, a+1728, a+32, a+16, a, 10)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(b, _consts[87]))
	y = bg
b:
	m.G0 = a + 1808
	return y
c:
	aT = Fn3696(m, u, t)
	b = m.M
	c = aT
	goto d
e:
	x = v
	goto f
a:
	return 0
}
func Fn1919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, r, n, j, J, K, L, N, O, P, s, t, u, Q, R, S int64
	var T, U, V, W, X, Y, Z, aa, ab, ac, v, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, am, f, w, an, ao, ap, x, aq, ar, as, k, at int64
	var y, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var z, aJ, aK, A, aL, aM, aN, aO, aP, aQ, aR, aS, aT, B int64
	var aU, b, aV, o, aW, aX, aY, C, aZ, a0, a1, a2, a3, a4, D, a5 int32
	var p, g, d, a6, a7, a8, E, h, a9, ba, bb, F, bc, bd, be, bf int32
	var bg, bh, bi, G, q int32
	var bj, l, i, bk, H, bl, e, bm, bn, I float64
	c = 0
	aU = m.G0
	b = aU - 736
	m.G0 = b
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
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV != 0 {
		goto k
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l3))) = r
k:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if n == 0 {
		goto f
	}
	if n != 7 {
		goto l
	}
	bj = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bj) == 0 {
		goto f
	}
l:
	o = base.I32_wrap_i64(n)
	if uint32(o+-1) < 2 {
		goto g
	}
	if o == 195 {
		goto g
	}
	if o != 67 {
		goto m
	}
g:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j
	J = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = N
	Fn1909(m, b+560, b+480, b+464, b+448)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
n:
	s = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	Fn1760(m, b+720, b+432)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aY != 6 {
		goto o
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+720))
	C = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if C == 72 {
		goto p
	}
	if base.F64_gt(l, float64(0)) == 0 {
		goto b
	}
	i = float64(0)
q:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = i
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = u
	Q = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	S = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = S
	Fn1761(m, b+720, b+416, b+400)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_eq(bk, float64(0)) != 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = i
	if base.B2i32(C|128 == 195) == 0 {
		goto s
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = W
	Fn1679(m, b+592, b+384, b+368)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
t:
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = i
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	ak = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	Fn3633(m, b+640, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
r:
	H = base.F64_add(i, float64(1))
	if base.F64_lt(H, l) != 0 {
		i = H
		goto q
	}
b:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 736
	return
p:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 72
	bl = *(*float64)(unsafe.Add(a, uint32(b)+688))
	D = base.I32_trunc_sat_f64_u(bl)
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(D)
	if base.F64_gt(l, float64(0)) == 0 {
		goto b
	}
	a5 = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	g = p + D
	d = a5
	e = float64(0)
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(a6) <= uint32(d) {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(a7) <= uint32(d) {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	am = *(*int64)(unsafe.Add(a, uint32(p+a8+d<<3)))
	if am == 0 {
		goto c
	}
	if -1 < d {
		h = d
		goto v
	}
	if base.F64_gt(e, float64(0)) != 0 {
		goto w
	}
	E = 0
x:
	h = E
v:
	if 2147483646 < uint32(h) {
		goto h
	}
	if base.F64_ne(e, base.F64_convert_i32_u(h)) != 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(a9) <= uint32(h) {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(ba) <= uint32(h) {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = *(*int64)(unsafe.Add(a, uint32(p+bb+h<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = f
e:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aK
z:
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = e
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	aS = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aT
	Fn3633(m, b+656, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
i:
	G = d + 1
	if G < d {
		goto A
	}
	q = G
B:
	I = base.F64_convert_i32_s(q)
	if base.F64_gt(l, I) != 0 {
		d = q
		e = I
		goto u
	}
	goto b
o:
	Fn3694(m, 42, 50552)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn3694(m, 42, 4816)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = P
	goto n
a:
	return
s:
	X = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aa
	Fn1759(m, b+720, b+352, b+336)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ac
	goto t
d:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = z
	goto e
c:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = e
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = x
	aq = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	as = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	Fn1761(m, b+720, b+128, b+112)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_eq(bm, float64(0)) != 0 {
		goto i
	}
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = k
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = at
	if k == 0 {
		goto j
	}
	if k != 7 {
		goto C
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.I32_trunc_sat_f64_u(bn) == 0 {
		goto j
	}
C:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = e
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	au = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	Fn1759(m, b+720, b+96, b+80)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = e
	if base.I32_wrap_i64(k) != 6 {
		goto D
	}
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	Fn3633(m, b+592, b+64, b+48, b+32, b+16, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto i
w:
	E = -1
	goto x
h:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = e
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = w
	an = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	ap = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	Fn1759(m, b+624, b+240, b+224)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto z
y:
	if f&4398046511104 != 0 {
		F = b + 720
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
D:
	Fn3694(m, 42, 50584)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn3694(m, 42, 50656)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	q = 2147483647
	goto B
}
func Fn2325(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, b, aa, ab, q, e, ac, ad, ae, af, ag, ah, ai, A, r, aj int32
	var B, g, ak, al, am, C, an, ao, D, n, ap, E, h, aq, ar, as int32
	var F, at, au, av, aw, ax, ay, G, i, az, aA, aB, H, aC, aD, aE int32
	var aF, I, aG, J, s, aH, aI, aJ, K, t, aK, aL int32
	var f, aM, aN, L, N, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, j, a6, a7, a8, a9, O, P, ba, Q int64
	var bb, bc, bd, be, bf, bg, k, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var bq, br, bs, bt, bu, bv, bw, bx, by, R, S, bz, T, bA, bB, bC int64
	var bD, bE, bF, bG, bH, bI, bJ, U, bK, bL, l, bM, v, V, bN, bO int64
	var w, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int64
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int64
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int64
	var cA, cB, cC, cD, cE int64
	var d, W, cF, x, cG, X, cH, c, cI, o, cJ, Y, cK, y, cL, z float64
	var u, p, cM float64
	_, _, _ = ac, ad, ap
	Z = m.G0
	b = Z - 2848
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aa-(b+768)) < 131073 {
		goto l
	}
	Fn1427(m, b+768)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
l:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = base.B2i32(e == 72)
	ad = base.B2i32(e&-129 != 67)
	d = float64(1)
m:
	if e == 72 {
		goto C
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aN
	Fn2465(m, b+2832, b+624)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	L = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = W
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = N
	if L != N {
		goto D
	}
	if base.F64_lt(d, W) != 0 {
		goto n
	}
o:
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 2848
	return
a:
	return
b:
	be = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bf
	x = base.F64_add(d, float64(-1))
	if base.F64_ge(x, float64(0)) == 0 {
		u = x
		goto d
	}
	cG = *(*float64)(unsafe.Add(a, uint32(l1)))
	D = base.I32_trunc_sat_f64_u(cG)
	n = q + D
	X = base.F64_convert_i32_u(D)
	cH = *(*float64)(unsafe.Add(a, uint32(b)+752))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+760))
	c = x
E:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = c
	ap = base.B2i32(e != 72)
	if e != 72 {
		goto F
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto p
	}
	h = base.I32_trunc_sat_f64_u(c)
G:
	if 2147483646 < uint32(h) {
		goto q
	}
	if base.F64_ne(c, base.F64_convert_i32_u(h)) != 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aq) <= uint32(h) {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(ar) <= uint32(h) {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)+4))
	k = *(*int64)(unsafe.Add(a, uint32(q+as+h<<3)))
	if k == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(k) {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = k
f:
	S = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = S
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bz
	if base.I32_wrap_i64(S) != 0 {
		goto I
	}
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = X
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = T
	bA = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bA
	Fn2157(m, b+2832, b+368, h)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bC
I:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bE
g:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if bF != 1 {
		goto r
	}
	if bg != 1 {
		goto r
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_gt(cI, cH) != 0 {
		goto s
	}
	u = c
d:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	p = base.F64_add(u, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = p
	if e == 72 {
		goto J
	}
	if e != 0 {
		goto K
	}
	Fn3694(m, 42, 363568)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = d
	if base.F64_gt(d, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto t
	}
	g = base.I32_trunc_sat_f64_u(d)
M:
	if 2147483646 < uint32(g) {
		goto u
	}
	if base.F64_ne(d, base.F64_convert_i32_u(g)) != 0 {
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(ak) <= uint32(g) {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(al) <= uint32(g) {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j = *(*int64)(unsafe.Add(a, uint32(q+am+g<<3)))
	if j == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(j) {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = j
i:
	P = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = P
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ba
	if base.I32_wrap_i64(P) != 0 {
		goto O
	}
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(A)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Q
	bb = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bb
	Fn2157(m, b+704, b+480, g)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
O:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bd
	goto b
C:
	cF = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = base.I32_trunc_sat_f64_u(cF)
	r = q + A
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if base.F64_lt(d, base.F64_convert_i32_u(aj)) != 0 {
		goto L
	}
	goto o
n:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = d
	if e&-129 != 67 {
		goto P
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aV
	Fn1679(m, b+2832, b+544, b+528)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aX
	goto b
D:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aR
	af = Fn3800(m, b+608, b+592)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != -1 {
		goto o
	}
	goto n
P:
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a1
	Fn2471(m, b+2832, b+576, b+560)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a3
	goto b
t:
	if base.F64_gt(d, float64(0)) != 0 {
		goto Q
	}
	B = 0
R:
	g = B
	goto M
Q:
	B = -1
	goto R
h:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = O
	goto i
u:
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a9
	Fn2471(m, b+720, b+512, b+496)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
N:
	if j&4398046511104 != 0 {
		C = b + 2832
		*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto i
S:
	u = z
	goto d
e:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = R
	goto f
F:
	if e&-129 != 67 {
		goto T
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bq
	Fn1679(m, b+2832, b+432, b+416)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bs
	goto g
p:
	if base.F64_gt(c, float64(0)) != 0 {
		goto U
	}
	E = 0
V:
	h = E
	goto G
U:
	E = -1
	goto V
q:
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bk
	Fn2471(m, b+2832, b+400, b+384)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bm
	goto g
H:
	if k&4398046511104 != 0 {
		F = b + 2832
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto f
T:
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bw
	Fn2471(m, b+2832, b+464, b+448)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = by
	goto g
s:
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = U
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bL
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = c
	o = base.F64_add(c, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = o
	if e != 72 {
		goto W
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto v
	}
	i = base.I32_trunc_sat_f64_u(c)
X:
	if 2147483646 < uint32(i) {
		goto w
	}
	if base.F64_ne(c, base.F64_convert_i32_u(i)) != 0 {
		goto w
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(az) <= uint32(i) {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(aA) <= uint32(i) {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	l = *(*int64)(unsafe.Add(a, uint32(q+aB+i<<3)))
	if l == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(l) {
		goto Y
	}
	w = 1
	y = base.F64_reinterpret_i64(l)
x:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = y
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if I == 72 {
		goto Z
	}
	if I != 0 {
		goto aa
	}
	Fn3694(m, 42, 363568)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bJ
	ax = Fn3800(m, b+352, b+336)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 1 {
		u = c
		goto d
	}
	goto s
W:
	if e&-129 != 67 {
		goto ab
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bW
	Fn1679(m, b+2832, b+288, b+272)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bY
	goto j
v:
	if base.F64_gt(c, float64(0)) != 0 {
		goto ac
	}
	G = 0
ad:
	i = G
	goto X
ac:
	G = -1
	goto ad
w:
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bS
	Fn2471(m, b+688, b+256, b+240)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
c:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = X
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	bN = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bN
	Fn2157(m, b+2832, b+224, i)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	cK = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	w = bO
	y = cK
	goto x
Y:
	if l&4398046511104 == 0 {
		goto ae
	}
	H = b + 2832
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	v = bM
	Y = cJ
af:
	if base.I32_wrap_i64(v) != 0 {
		w = v
		y = Y
		goto x
	}
	goto c
ae:
	v = int64(uint64(l)>>43) & 255
	Y = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto af
ab:
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b2
	Fn2471(m, b+2832, b+320, b+304)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b4
	goto j
k:
	z = base.F64_add(c, float64(-1))
	if base.F64_ge(z, float64(0)) != 0 {
		c = z
		goto E
	}
	goto S
aa:
	cd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ci
	Fn1764(m, b+2832, b+144, b+128, b+112)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto k
Z:
	cL = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.F64_gt(o, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto y
	}
	s = base.I32_trunc_sat_f64_u(o)
ag:
	if 2147483646 < uint32(s) {
		goto z
	}
	if base.F64_ne(o, base.F64_convert_i32_u(s)) != 0 {
		goto z
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b6
	Fn3771(m, base.I32_trunc_sat_f64_u(cL), s, b+160)
	a = m.M
	goto k
y:
	if base.F64_gt(o, float64(0)) != 0 {
		goto ah
	}
	J = 0
ai:
	s = J
	goto ag
ah:
	J = -1
	goto ai
z:
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cc
	Fn1764(m, b+2832, b+208, b+192, b+176)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto k
K:
	cx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b))) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cC
	Fn1764(m, b+2832, b+32, b+16, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cE
	d = base.F64_add(d, float64(1))
	goto m
J:
	cM = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_gt(p, float64(-1)) == 0 {
		goto A
	}
	if base.F64_lt(p, float64(4.294967296e+09)) == 0 {
		goto A
	}
	t = base.I32_trunc_sat_f64_u(p)
aj:
	if 2147483646 < uint32(t) {
		goto B
	}
	if base.F64_ne(p, base.F64_convert_i32_u(t)) != 0 {
		goto B
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ck
	Fn3771(m, base.I32_trunc_sat_f64_u(cM), t, b+48)
	a = m.M
	cl = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cm
ak:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cw
	d = base.F64_add(d, float64(1))
	goto m
A:
	if base.F64_gt(p, float64(0)) != 0 {
		goto al
	}
	K = 0
am:
	t = K
	goto aj
al:
	K = -1
	goto am
B:
	cn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cs
	Fn1764(m, b+2832, b+96, b+80, b+64)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cu
	goto ak
}
