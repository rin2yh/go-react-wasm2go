package p60

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p59"
	"unsafe"
)

func Fn51(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aB, b, aC, aD, aE, g, d, j, D, aF, k, E, aG, q, r, aH int32
	var aI, aJ, aK, aL, F, G, H, s, l, aM, aN, aO, e, n, I, aP int32
	var t, J, K, L, aQ, aR, u, v, w, aS, aT, x, h, N, aU, aV int32
	var aW, aX, aY, aZ, o, a0, O, a1, a2, a3, a4, a5 int32
	var c, a6, a7, P, a8, a9, ba, bb, Q, bc, bd, be, bf, R, bg, bh int64
	var S, bi, bj, T, U, V, W, X, bk, bl, bm, bn, bo, bp, bq, br int64
	var bs, Y, Z, aa, ab, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, bG, bH, bI, ac, ad, ae, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	var bR, bS, bT, bU, af, bV, bW, bX, bY, bZ, b0, b1, ag, b2, b3, b4 int64
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ah, ai, aj, ch int64
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ak, ct, cu, cv, cw int64
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, al, am, an, cI, cJ int64
	var cK, cL, cM, cN, cO, ao int64
	var y, ap, z, aq, cP, ar, as, cQ, cR, A, at, au, av, aw, B, p float64
	var ax, ay, f, C, i, az, aA, cS, cT, cU, cV, cW, cX float64
	aB = m.G0
	b = aB - 3264
	m.G0 = b
	if 33030144 <= uint32(b+1200) {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aC-(b+1200)) < 131073 {
		goto f
	}
	Fn1427(m, b+1200)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
f:
	c = 0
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
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = a7
	Fn52(m, b+1184, l1, b+944)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = g + l1
	y = *(*float64)(unsafe.Add(a, uint32(d)+1128))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = base.I64_extend_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = y
	ap = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	P = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if P != 1 {
		goto p
	}
	if j != 1 {
		goto b
	}
	if base.F64_ne(ap, y) != 0 {
		goto b
	}
g:
	q = 10464
	r = 10456
h:
	R = int64(*(*uint8)(unsafe.Add(a, uint32(d+q))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = R
	cP = *(*float64)(unsafe.Add(a, uint32(d+r)))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = cP
	if R != 6 {
		goto q
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bh
	Fn1927(m, b+1088, b+752)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(S+-1) {
		goto r
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) == 1 {
		goto i
	}
j:
	F = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	G = 72
	H = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[3]))))
	s = F * 12
	l = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	aM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	if uint32(aM) <= uint32(l) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4]))) = l + H
	aN = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aN+int32(uint32(l)>>4)))) = uint8(G)
	e = l
t:
	n = g + e
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = e + 16
	I = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = I
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bE
	Fn3768(m, e, I, b+608)
	a = m.M
	bF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bG
	Fn3768(m, e, 1, b+592)
	a = m.M
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bI
	Fn3768(m, e, 2, b+576)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 3
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(e)
	ad = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ad
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ae
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ac
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bL
	Fn1776(m, b+3248, b+560, b+544, b+528)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
k:
	cR = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bM
	*(*float64)(unsafe.Add(a, uint32(l4))) = cR
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[7]))))
	A = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = base.I64_extend_i32_u(t) & 255
	if 1 < uint32((t+-1)&255) {
		goto u
	}
	at = float64(0)
	J = base.F64_gt(A, at) | base.F64_lt(A, at)
	if J != 0 {
		goto l
	}
	if J != 0 {
		goto v
	}
	au = float64(1)
w:
	f = au
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = f
	C = float64(0)
	u = base.F64_gt(f, C) | base.F64_lt(f, C)
	if u != 0 {
		goto x
	}
	i = float64(1)
y:
	if u != 0 {
		goto z
	}
	v = 2
A:
	if u != 0 {
		goto B
	}
	w = 0
C:
	af = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(af+-1) {
		goto D
	}
	az = *(*float64)(unsafe.Add(a, uint32(l5)))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) == 1 {
		goto m
	}
n:
	if w&base.B2i32(base.I32_trunc_sat_f64_u(i) == 0) != 0 {
		goto E
	}
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cp
	Fn3806(m, b+3248, b+208, 135304, 1230056)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cq
	cV = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = cV
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cs
	Fn1511(m, b+1104, 2)
	a = m.M
	cW = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	o = g + base.I32_trunc_sat_f64_u(cW)
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = i
	a0 = 1
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(a0)
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	if O != 0 {
		goto F
	}
	a1 = Fn3774(m, 160824)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(a1)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cv
	Fn2020(m, b+3248, b+192, 1068488, b+176)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
G:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cF
	Fn3633(m, b+3248, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
e:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	m.G0 = b + 3264
	return
a:
	return
b:
	z = *(*float64)(unsafe.Add(a, uint32(d)+1144))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1152)))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = base.I64_extend_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = z
	aq = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if Q != 1 {
		goto H
	}
	if k != 1 {
		goto c
	}
	if base.F64_ne(aq, z) != 0 {
		goto c
	}
o:
	q = 10480
	r = 10472
	goto h
p:
	D = base.I32_wrap_i64(P)
	if D&-129 != 67 {
		goto I
	}
	if j&127 == 67 {
		goto J
	}
I:
	if D != j {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ap) == base.I32_trunc_sat_f64_u(y) {
		goto g
	}
	goto b
J:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bb
	aF = Fn3787(m, b+928, b+912)
	a = m.M
	if aF != 0 {
		goto g
	}
	goto b
c:
	q = 10496
	r = 10488
	goto h
H:
	E = base.I32_wrap_i64(Q)
	if E&-129 != 67 {
		goto K
	}
	if k&127 == 67 {
		goto L
	}
K:
	if E != k {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aq) == base.I32_trunc_sat_f64_u(z) {
		goto o
	}
	goto c
L:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bf
	aG = Fn3787(m, b+896, b+880)
	a = m.M
	if aG != 0 {
		goto o
	}
	goto c
q:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = Y
	Fn3806(m, b+1120, b+864, 86128, 1678328)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aa = 7
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aa
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ab
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bC
	Fn2507(m, b+3248, b+848, b+832, b+816, b+800, b+784, b+768)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto k
i:
	T = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = T
	Fn3806(m, b+3248, b+720, 86128, 1229840)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = cQ
	V = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = V
	W = 7
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = W
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = V
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bs
	Fn2507(m, b+3248, b+704, b+688, b+672, b+656, b+640, b+624)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto k
r:
	if S == 0 {
		goto j
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bj
	aH = Fn3680(m, b+736)
	a = m.M
	if aH == 0 {
		goto j
	}
	goto i
s:
	aO = Fn3696(m, H, G)
	a = m.M
	e = aO
	goto t
l:
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bQ
	L = Fn3786(m, b+496, 155192, 10)
	a = m.M
	if L == 0 {
		goto M
	}
	if L != 0 {
		goto N
	}
	aw = float64(1)
O:
	p = aw
P:
	ax = float64(0)
	if base.F64_gt(p, ax)|base.F64_lt(p, ax) != 1 {
		f = p
		goto d
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bU
	aR = Fn3786(m, b+464, 154672, 5)
	a = m.M
	if aR != 0 {
		goto Q
	}
	ay = float64(1)
R:
	f = ay
	goto d
u:
	if t&255 != 0 {
		goto S
	}
	f = float64(1)
	goto d
v:
	au = float64(0)
	goto w
S:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bO
	K = Fn3680(m, b+512)
	a = m.M
	if K != 0 {
		goto l
	}
	if K != 0 {
		goto T
	}
	av = float64(1)
U:
	f = av
	goto d
T:
	av = float64(0)
	goto U
M:
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bS
	aQ = Fn3786(m, b+480, 155136, 9)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 2
	if aQ != 0 {
		goto V
	}
	B = float64(1)
W:
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = B
	p = B
	goto P
N:
	aw = float64(0)
	goto O
V:
	B = float64(0)
	goto W
Q:
	ay = float64(0)
	goto R
x:
	i = C
	goto y
z:
	v = 0
	goto A
B:
	w = -1
	goto C
m:
	if w&base.B2i32(base.I32_trunc_sat_f64_u(i) == 0) != 0 {
		goto X
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bY
	Fn3806(m, b+3248, b+432, 135304, 1229912)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bZ
	cS = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = cS
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b1
	x = 2
	Fn1511(m, b+1104, x)
	a = m.M
	cT = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	h = g + base.I32_trunc_sat_f64_u(cT)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(x)
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if N != 0 {
		goto Y
	}
	aU = Fn3774(m, 160792)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(aU)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ag
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b4
	Fn2020(m, b+3248, b+416, 1068416, b+400)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
Z:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ce
	Fn3633(m, b+3248, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto e
D:
	if af == 0 {
		goto n
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bW
	aS = Fn3680(m, b+448)
	a = m.M
	if aS == 0 {
		goto n
	}
	goto m
X:
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cg
	Fn3806(m, b+3248, b+304, 135304, 1229984)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = cU
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ah
	ai = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ai
	aj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ah
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	Fn3633(m, b+3248, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto e
Y:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(N)
	goto Z
E:
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cH
	Fn3806(m, b+3248, b+80, 135304, 1230128)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = cX
	al = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = al
	am = 2
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = am
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	Fn3633(m, b+3248, b+64, b+48, b+32, b+16, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto e
F:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(O)
	goto G
}
func Fn545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bE, b, bF, bG, bH, c, bI, P, Q, bJ, R, S, T, bK, U, V int32
	var bL, W, X, bM, bN, bO, Y, Z, aa, bP, ab, ac, bQ, ad, ae, bR int32
	var bS, bT, bU, bV, af, ag, ah, bW, ai, aj, bX, ak, al, bY, bZ, b0 int32
	var b1, b2, am, an, ao, b3, ap, aq, b4, ar, as, b5, b6, b7, b8, b9 int32
	var d, at, ca, cb, t, cc, cd, ce, au, cf, cg, ch, ci, cj, ck, av int64
	var cl, cm, aw, cn, co, A, cp, cq, cr, ax, ay, u, cs, az, ct, cu int64
	var cv, cw, cx, cy, cz, cA, cB, aA, cC, cD, aB, cE, cF, aC, cG, cH int64
	var aD, aE, cI, aF, v, cJ, aG, aH, cK, cL, cM, cN, cO, cP, aI, cQ int64
	var cR, aJ, cS, cT, aK, cU, cV, aL, aM, cW, aN, w, cX, aO, aP, cY int64
	var cZ, c0, c1, c2, c3, aQ int64
	var aR, c4, e, aS, B, aT, o, aU, C, aV, c5, aW, c6, f, aX, D float64
	var aY, p, aZ, E, a0, q, a1, F, a2, g, a3, c7, h, a4, G, a5 float64
	var a6, x, a7, a8, c8, i, a9, H, ba, bb, bc, bd, c9, da, r, be float64
	var I, bf, bg, db, j, bh, J, bi, bj, y, bk, bl, dc, k, bm, K float64
	var bn, bo, bp, bq, dd, de, s, br, L, bs, bt, df, l, bu, N, bv float64
	var bw, z, bx, by, dg, n, bz, O, bA, bB, bC, bD, dh, di float64
	bE = m.G0
	b = bE - 2848
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bF-(b+800)) < 131073 {
		goto e
	}
	Fn1427(m, b+800)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
e:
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
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	c = bH + l1
	aR = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	at = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = at
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aR
	if at == 1 {
		e = aR
		goto i
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cb
	Fn1523(m, b+656, b+528)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	e = c4
i:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto j
	}
	Q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
k:
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if t == 1 {
		R = l4
		goto l
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cd
	Fn1523(m, b+640, b+512)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	R = b + 640
l:
	o = *(*float64)(unsafe.Add(a, uint32(R)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
n:
	if T&Q == 0 {
		goto b
	}
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ce
	c5 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = c5
	au = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = au
	aW = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = aW
	if au == 1 {
		f = aW
		goto o
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cg
	Fn1523(m, b+656, b+496)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	f = c6
o:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
q:
	ch = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ci
	Fn1523(m, b+640, b+480)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto r
	}
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
s:
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = uint8(bM)
	bN = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = uint8(bN)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = 0
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))) = base.F64_convert_i32_s(V & (X ^ -1))
	Fn3723(m, l1)
	a = m.M
	if t == 1 {
		Y = l4
		goto t
	}
	cj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ck
	Fn1523(m, b+656, b+464)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Y = b + 656
t:
	q = *(*float64)(unsafe.Add(a, uint32(Y)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
v:
	g = base.F64_convert_i32_u(l1)
	if aa&4194048 == 0 {
		x = float64(0)
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = g
	av = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = av
	a3 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = a3
	if av == 1 {
		h = a3
		goto x
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cm
	Fn1523(m, b+656, b+448)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	h = c7
x:
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto y
	}
	ac = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
z:
	if ac&4194048 != 0 {
		goto A
	}
	a6 = float64(1)
B:
	x = a6
w:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = x
	a7 = float64(0)
	if base.F64_gt(x, a7)|base.F64_lt(x, a7) != 1 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = g
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aw
	a8 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = a8
	if aw == 1 {
		i = a8
		goto D
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = co
	Fn1523(m, b+656, b+432)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	i = c8
D:
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto E
	}
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
F:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 2
	if ae&4194048 != 0 {
		goto G
	}
	bb = float64(1)
H:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bb
C:
	A = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = A
	cp = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cp
	if 1 < uint64(A+-1) {
		goto I
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+752))
	bd = float64(0)
	if base.F64_gt(bc, bd)|base.F64_lt(bc, bd) == 1 {
		goto f
	}
c:
	if t == 1 {
		af = l4
		goto J
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cB
	Fn1523(m, b+656, b+304)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	af = b + 656
J:
	r = *(*float64)(unsafe.Add(a, uint32(af)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto K
	}
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
L:
	if ah&62914560 == 0 {
		y = float64(0)
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = g
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aA
	bg = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bg
	if aA == 1 {
		j = bg
		goto N
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cD
	Fn1523(m, b+656, b+288)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	db = *(*float64)(unsafe.Add(a, uint32(b)+656))
	j = db
N:
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto O
	}
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
P:
	if aj&62914560 != 0 {
		goto Q
	}
	bj = float64(1)
R:
	y = bj
M:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = y
	bk = float64(0)
	if base.F64_gt(y, bk)|base.F64_lt(y, bk) != 1 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = g
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aB
	bl = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bl
	if aB == 1 {
		k = bl
		goto T
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cF
	Fn1523(m, b+656, b+272)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dc = *(*float64)(unsafe.Add(a, uint32(b)+656))
	k = dc
T:
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto U
	}
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
V:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 2
	if al&62914560 != 0 {
		goto W
	}
	bo = float64(1)
X:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bo
S:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(aC+-1) {
		goto Y
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+752))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) == 1 {
		goto g
	}
d:
	if t == 1 {
		am = l4
		goto Z
	}
	cO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cP
	Fn1523(m, b+656, b+144)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	am = b + 656
Z:
	s = *(*float64)(unsafe.Add(a, uint32(am)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto aa
	}
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
ab:
	if ao&2080374784 == 0 {
		z = float64(0)
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = g
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aI
	bt = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bt
	if aI == 1 {
		l = bt
		goto ad
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cR
	Fn1523(m, b+656, b+128)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	df = *(*float64)(unsafe.Add(a, uint32(b)+656))
	l = df
ad:
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto ae
	}
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
af:
	if aq&2080374784 != 0 {
		goto ag
	}
	bw = float64(1)
ah:
	z = bw
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = z
	bx = float64(0)
	if base.F64_gt(z, bx)|base.F64_lt(z, bx) != 1 {
		goto ai
	}
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aJ
	by = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = by
	if aJ == 1 {
		n = by
		goto aj
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cT
	Fn1523(m, b+656, b+112)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	dg = *(*float64)(unsafe.Add(a, uint32(b)+656))
	n = dg
aj:
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto ak
	}
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
al:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 2
	if as&2080374784 != 0 {
		goto am
	}
	bB = float64(1)
an:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bB
ai:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(aK+-1) {
		goto ao
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+752))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) == 1 {
		goto h
	}
b:
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b9 == 0 {
		goto ap
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c3
aq:
	m.G0 = b + 2848
	return
a:
	return
j:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		P = 0
		goto ar
	}
	aS = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), aS)), e)
	if base.F64_lt(B, float64(0)) != 0 {
		goto as
	}
	aT = B
at:
	P = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aT))
ar:
	Q = P
	goto k
as:
	aT = base.F64_add(B, aS)
	goto at
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		S = 0
		goto au
	}
	aU = float64(4.294967296e+09)
	C = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), aU)), o)
	if base.F64_lt(C, float64(0)) != 0 {
		goto av
	}
	aV = C
aw:
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aV))
au:
	T = S
	goto n
av:
	aV = base.F64_add(C, aU)
	goto aw
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		U = 0
		goto ax
	}
	aX = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), aX)), f)
	if base.F64_lt(D, float64(0)) != 0 {
		goto ay
	}
	aY = D
az:
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aY))
ax:
	V = U
	goto q
ay:
	aY = base.F64_add(D, aX)
	goto az
r:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		W = 0
		goto aA
	}
	aZ = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), aZ)), p)
	if base.F64_lt(E, float64(0)) != 0 {
		goto aB
	}
	a0 = E
aC:
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a0))
aA:
	X = W
	goto s
aB:
	a0 = base.F64_add(E, aZ)
	goto aC
u:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		Z = 0
		goto aD
	}
	a1 = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), a1)), q)
	if base.F64_lt(F, float64(0)) != 0 {
		goto aE
	}
	a2 = F
aF:
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a2))
aD:
	aa = Z
	goto v
aE:
	a2 = base.F64_add(F, a1)
	goto aF
y:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		ab = 0
		goto aG
	}
	a4 = float64(4.294967296e+09)
	G = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), a4)), h)
	if base.F64_lt(G, float64(0)) != 0 {
		goto aH
	}
	a5 = G
aI:
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a5))
aG:
	ac = ab
	goto z
aH:
	a5 = base.F64_add(G, a4)
	goto aI
A:
	a6 = float64(0)
	goto B
E:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		ad = 0
		goto aJ
	}
	a9 = float64(4.294967296e+09)
	H = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), a9)), i)
	if base.F64_lt(H, float64(0)) != 0 {
		goto aK
	}
	ba = H
aL:
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ba))
aJ:
	ae = ad
	goto F
aK:
	ba = base.F64_add(H, a9)
	goto aL
G:
	bb = float64(0)
	goto H
f:
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ax
	ay = 4643211215818981376
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ax
	Fn537(m, b+656, l1, b+400)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = g
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = u
	da = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))))
	az = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cs
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = az
	ct = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ct
	Fn2475(m, b+672, b+384, b+368)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cz
	Fn539(m, b+656, l1, b+352, b+336, b+320)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto c
I:
	if A == 0 {
		goto c
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cr
	bR = Fn3680(m, b+416)
	a = m.M
	if bR == 0 {
		goto c
	}
	goto f
K:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		ag = 0
		goto aM
	}
	be = float64(4.294967296e+09)
	I = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), be)), r)
	if base.F64_lt(I, float64(0)) != 0 {
		goto aN
	}
	bf = I
aO:
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bf))
aM:
	ah = ag
	goto L
aN:
	bf = base.F64_add(I, be)
	goto aO
O:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		ai = 0
		goto aP
	}
	bh = float64(4.294967296e+09)
	J = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), bh)), j)
	if base.F64_lt(J, float64(0)) != 0 {
		goto aQ
	}
	bi = J
aR:
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bi))
aP:
	aj = ai
	goto P
aQ:
	bi = base.F64_add(J, bh)
	goto aR
Q:
	bj = float64(0)
	goto R
U:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		ak = 0
		goto aS
	}
	bm = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), bm)), k)
	if base.F64_lt(K, float64(0)) != 0 {
		goto aT
	}
	bn = K
aU:
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bn))
aS:
	al = ak
	goto V
aT:
	bn = base.F64_add(K, bm)
	goto aU
W:
	bo = float64(0)
	goto X
g:
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aD
	aE = 4706261610602168320
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aD
	Fn537(m, b+656, l1, b+240)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dd = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = g
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cI
	de = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = de
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aF
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aF
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	Fn2475(m, b+656, b+224, b+208)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aH
	cK = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aG
	cM = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cN
	Fn539(m, b+656, l1, b+192, b+176, b+160)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto d
Y:
	if aC == 0 {
		goto d
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cH
	bY = Fn3680(m, b+256)
	a = m.M
	if bY == 0 {
		goto d
	}
	goto g
aa:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		an = 0
		goto aV
	}
	br = float64(4.294967296e+09)
	L = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), br)), s)
	if base.F64_lt(L, float64(0)) != 0 {
		goto aW
	}
	bs = L
aX:
	an = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bs))
aV:
	ao = an
	goto ab
aW:
	bs = base.F64_add(L, br)
	goto aX
ae:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		ap = 0
		goto aY
	}
	bu = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), bu)), l)
	if base.F64_lt(N, float64(0)) != 0 {
		goto aZ
	}
	bv = N
a0:
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bv))
aY:
	aq = ap
	goto af
aZ:
	bv = base.F64_add(N, bu)
	goto a0
ag:
	bw = float64(0)
	goto ah
ak:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		ar = 0
		goto a1
	}
	bz = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), bz)), n)
	if base.F64_lt(O, float64(0)) != 0 {
		goto a2
	}
	bA = O
a3:
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bA))
a1:
	as = ar
	goto al
a2:
	bA = base.F64_add(O, bz)
	goto a3
am:
	bB = float64(0)
	goto an
h:
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aL
	aM = 4733283208366391296
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	Fn537(m, b+656, l1, b+80)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	dh = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = dh
	cW = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cW
	di = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = di
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aN
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	cX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cX
	Fn2475(m, b+656, b+64, b+48)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aP
	cY = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aO
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b))) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c1
	Fn539(m, b+656, l1, b+32, b+16, b)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
ao:
	if aK == 0 {
		goto b
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cV
	b5 = Fn3680(m, b+96)
	a = m.M
	if b5 == 0 {
		goto b
	}
	goto h
ap:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	goto aq
}
func Fn574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var ao, a, ap, aq, ar, k, as, at, au, av, aw, ax, ay, az, l, aA int32
	var aB, aC, aD, n, aE, f, aF, aG, g, aH, aI, aJ, aK, o, aL, aM int32
	var aN, aO, aP, p, aQ, h, aR, aS, i, aT, aU, q, aV, aW, j, aX int32
	var aY int32
	var c, r, s, aZ, a0, t, a1, a2, u, v, w, x, a3, a4, a5, a6 int64
	var y, z, A, B, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int64
	var C, bj, bk, bl, bm, bn, bo, bp, d, bq, br, bs, bt, bu, bv, D int64
	var bw, E, bx, by, F, bz, bA, G, H, bB, bC, I, bD, J, bE, bF int64
	var K, bG, bH, L, bI, bJ, N, bK, bL, bM, bN, O, bO, bP, P, bQ int64
	var bR, bS, bT, bU, Q, bV, bW, bX, bY, bZ, b0, b1, e, R, b2, b3 int64
	var b4, S, T, b5, b6, b7, b8, b9, ca, U, V, cb, cc, W, cd, ce int64
	var X, cf, cg, Y, ch, ci, Z, cj, ck, aa, ab, cl, cm, cn, co, ac int64
	var ad, cp, cq, ae, cr, af, cs, ct, ag, cu, cv, ah, ai, cw, cx, cy int64
	var cz, cA, cB int64
	var cC, aj, ak, al, am, cD, cE, cF, cG, an, cH, cI, cJ, cK, cL, cM float64
	ao = m.G0
	a = ao - 3344
	m.G0 = a
	if 33030144 <= uint32(a+1280) {
		goto h
	}
	ap = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(ap-(a+1280)) < 131073 {
		goto h
	}
	Fn1427(m, a+1280)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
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
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = c
	r = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if r&4294967167 != 67 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 37
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_u(l1)
	ar = *(*int32)(unsafe.Add(b, _consts[0]))
	k = ar + l1
	s = int64(*(*uint8)(unsafe.Add(b, uint32(k)+1664)))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = s
	cC = *(*float64)(unsafe.Add(b, uint32(k)+1656))
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = cC
	if s != 9 {
		goto o
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = a0
	Fn1927(m, a+1104, a+768)
	b = m.M
	t = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	if 1 < uint64(t+-1) {
		goto p
	}
	aj = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto i
	}
j:
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = be
	Fn1999(m, a+3328, a+672, a+656)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = bg
q:
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = bi
r:
	C = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	if 1 < uint64(C+-1) {
		goto s
	}
	al = *(*float64)(unsafe.Add(b, uint32(a)+1248))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) == 1 {
		goto b
	}
k:
	bK = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bL
	Fn2465(m, a+1264, a+400)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = bN
	O = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if O == 1 {
		o = l3
		goto t
	}
	bO = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bP
	Fn1523(m, a+992, a+384)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	o = a + 992
t:
	cG = *(*float64)(unsafe.Add(b, uint32(o)))
	an = base.F64_add(cG, float64(-2))
	*(*float64)(unsafe.Add(b, uint32(a)+3328)) = an
	P = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = P
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	if bQ != P {
		goto u
	}
	cH = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	if base.F64_gt(cH, an) != 0 {
		goto l
	}
v:
	q = base.I32_wrap_i64(r)
	if q < 6 {
		goto m
	}
	if (q|128)&255 == 195 {
		goto m
	}
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = aa
	ab = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ab
	cl = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aa
	Fn1765(m, a+1216, a+336, a+320)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
w:
	ac = 4681442884384194560
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ac
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ad
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cq
	Fn1710(m, a+3328, a+304, a+288)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ae
	cr = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cr
	j = base.I32_wrap_i64(ae)
	if j < 6 {
		goto c
	}
	cM = *(*float64)(unsafe.Add(b, uint32(a)+1200))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cM) == 0) != 0 {
		goto c
	}
	if j|128 == 195 {
		goto c
	}
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = af
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ct
	ag = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = af
	Fn1765(m, a+1184, a+272, a+256)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
x:
	ah = 4681442884384194560
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ah
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ai
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ai
	Fn1710(m, a+3328, a+240, a+224)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cz
y:
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(l0))) = cB
z:
	m.G0 = a + 3344
	return
a:
	return
b:
	bl = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if bn == 1 {
		l = l3
		goto A
	}
	bo = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bp
	Fn1523(m, a+3328, a+624)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	l = a + 3328
A:
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = 1
	cD = *(*float64)(unsafe.Add(b, uint32(l)))
	*(*float64)(unsafe.Add(b, uint32(a)+1248)) = base.F64_add(cD, float64(-2))
	aA = 0
	aB = *(*int32)(unsafe.Add(b, _consts[27]))
	aC = Fn3674(m, aA, 6)
	b = m.M
	aD = *(*int32)(unsafe.Add(b, _consts[0]))
	n = aC + aD
	*(*int32)(unsafe.Add(b, uint32(n)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(n))) = aB + 338
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = d
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bv
	Fn573(m, a+3328, a+608, l1, a+592, a+576, a+560, a+544)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = D
	bw = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = bw
	f = base.I32_wrap_i64(D)
	if f < 6 {
		goto d
	}
	cE = *(*float64)(unsafe.Add(b, uint32(a)+1232))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cE) == 0) != 0 {
		goto d
	}
	if f|128 == 195 {
		goto d
	}
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = E
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = by
	F = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = E
	Fn1765(m, a+1216, a+528, a+512)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
B:
	G = 4681235076686544896
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = H
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bC
	Fn1710(m, a+3328, a+496, a+480)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = I
	bD = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = bD
	g = base.I32_wrap_i64(I)
	if g < 6 {
		goto e
	}
	cF = *(*float64)(unsafe.Add(b, uint32(a)+1200))
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cF) == 0) != 0 {
		goto e
	}
	if g|128 == 195 {
		goto e
	}
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = J
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bF
	K = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = J
	Fn1765(m, a+1184, a+464, a+448)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
C:
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = L
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bJ
	N = 4680844750058684416
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = L
	Fn1710(m, l0, a+432, a+416)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto z
o:
	y = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = y
	Fn3806(m, a+1152, a+832, 135328, 1673576)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = B
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ba
	Fn2464(m, a+1248, a+816, a+800, a+784)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto r
i:
	u = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = u
	Fn3806(m, a+1200, a+736, 135328, 1178792)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = x
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = a6
	Fn2464(m, a+1232, a+720, a+704, a+688)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto q
p:
	if t == 0 {
		goto j
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = a2
	as = Fn3680(m, a+752)
	b = m.M
	if as == 0 {
		goto j
	}
	goto i
s:
	if C == 0 {
		goto k
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bk
	ay = Fn3680(m, a+640)
	b = m.M
	if ay == 0 {
		goto k
	}
	goto b
d:
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = bA
	goto B
e:
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = bH
	goto C
l:
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = 4617315517961601024
	Q = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = Q
	bV = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if bV != Q {
		goto D
	}
	cI = *(*float64)(unsafe.Add(b, uint32(l3)))
	if base.F64_lt(cI, float64(5)) != 0 {
		goto n
	}
E:
	if O == 1 {
		p = l3
		goto F
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = b1
	Fn1523(m, a+3328, a+176)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	p = a + 3328
F:
	e = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = e
	cJ = *(*float64)(unsafe.Add(b, uint32(p)))
	*(*float64)(unsafe.Add(b, uint32(a)+1200)) = base.F64_add(cJ, float64(-5))
	R = 0
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = e
	b2 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e
	Fn2467(m, a+1184, a+160, a+144, a+128)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)+1192))
	if h < 6 {
		goto f
	}
	cK = *(*float64)(unsafe.Add(b, uint32(a)+1184))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cK) == 0) != 0 {
		goto f
	}
	if h|128 == 195 {
		goto f
	}
	S = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = S
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = T
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = T
	Fn1765(m, a+3328, a+112, a+96)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = b8
G:
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = U
	V = 4681442884384194560
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = U
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cc
	Fn1710(m, a+1136, a+80, a+64)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(a)+1144))
	if i < 6 {
		goto g
	}
	cL = *(*float64)(unsafe.Add(b, uint32(a)+1136))
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cL) == 0) != 0 {
		goto g
	}
	if i|128 == 195 {
		goto g
	}
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = W
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ce
	X = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = W
	Fn1765(m, a+1120, a+48, a+32)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
H:
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = Y
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ci
	Z = 4684403594319888384
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = Z
	*(*int64)(unsafe.Add(b, uint32(a))) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = Y
	Fn1710(m, a+1216, a+16, a)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
I:
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ck
	goto y
u:
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bU
	aL = Fn3800(m, a+368, a+352)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 1 {
		goto v
	}
	goto l
n:
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = 4684403044564074496
	goto I
D:
	bW = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bZ
	aN = Fn3800(m, a+208, a+192)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 1 {
		goto E
	}
	goto n
f:
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ca
	goto G
g:
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = cg
	goto H
m:
	cn = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = co
	goto w
c:
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = cv
	goto x
}
func Fn593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aj, b, ak, al, am, j, p, an, ao, ap, x, aq, ar, y, z, A int32
	var as, B, at, au, av, aw, ax, ay, az, C, D, E, aA, aB, aC, aD int32
	var aE, aF, aG, aH, F, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, G, aW, aX, aY, aZ, a0, a1, a2, a3, H, a4, a5, a6 int32
	var c, I, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int64
	var bl, bm, J, k, d, K, bn, bo, L, bp, bq, br, bs, bt, bu, bv int64
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, q, r, l, N, bG, bH int64
	var bI, bJ, bK, bL, O, bM, bN, P, Q, bO, bP, bQ, bR, bS, bT, bU int64
	var bV, R, n, S, bW, bX, bY, bZ, b0, b1, T, b2, b3, b4, b5, U int64
	var V, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int64
	var cl, cm, cn, W, e, X, co, cp, cq, cr, o, cs, ct, cu, cv, cw int64
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, f, g, cJ, cK int64
	var cL, cM, s, t, cN, cO, Y, Z, cP, cQ, aa int64
	var u, ab, cR, cS, h, ac, v, ad, cT, cU, cV, cW, i, ae, w, af float64
	var cX, cY, ag, ah, ai, cZ float64
	aj = m.G0
	b = aj - 3216
	m.G0 = b
	if 33030144 <= uint32(b+1152) {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ak-(b+1152)) < 131073 {
		goto d
	}
	Fn1427(m, b+1152)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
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
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	j = am + l2
	u = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[29]))))
	I = base.I64_extend_i32_u(p)
	ab = base.F64_convert_i32_u(l2)
	if p != 7 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(u) == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = u
m:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bc
	Fn3806(m, b+3200, b+784, 90144, 1485872)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	cR = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	if bd != 1 {
		goto n
	}
	if base.F64_eq(cR, float64(0)) != 0 {
		goto c
	}
n:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	cS = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cS
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = base.I64_extend_i32_u(x)
	be = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bf
	Fn3806(m, b+1136, b+768, 148856, 1485944)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if bg == 1 {
		y = b + 1136
		goto o
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bi
	Fn1523(m, b+3200, b+752)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	y = b + 3200
o:
	h = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
q:
	if A&18874368 == 0 {
		goto c
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bk
	Fn3806(m, b+1120, b+736, 146088, 1486016)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(l5))) = bm
	B = *(*int32)(unsafe.Add(a, _consts[27]))
	J = 0
	k = J
	d = J
r:
	K = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if K != 7 {
		goto s
	}
	cT = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(cT) == 0 {
		goto c
	}
s:
	bn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bo
	Fn3806(m, b+3200, b+720, 86328, 1486088)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = L
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bp
	if L != 1 {
		goto f
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.F64_ne(cU, float64(22)) != 0 {
		goto f
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = br
	Fn3806(m, b+3200, b+704, 149152, 1486160)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+3208))
	if av != 7 {
		s = k
		t = d
		goto g
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	if base.I32_trunc_sat_f64_u(cV) != 0 {
		s = k
		t = d
		goto g
	}
f:
	bs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bt
	Fn3806(m, b+3200, b+688, 86328, 1486232)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	if bu != 1 {
		f = d
		goto b
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	if base.F64_ne(cW, float64(30)) != 0 {
		f = d
		goto b
	}
	if K != 9 {
		goto t
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bw
	Fn1996(m, b+1088, b+656)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
u:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if bB == 1 {
		C = b + 1088
		goto v
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bD
	Fn1523(m, b+3200, b+640)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	C = b + 3200
v:
	i = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
x:
	if E&18874368 == 0 {
		f = d
		goto b
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bF
	Fn3806(m, b+3200, b+624, 159616, 1486376)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = q
	Fn3806(m, b+3200, b+608, 368, 1486448)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = l
	N = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = N
	if l == 0 {
		f = d
		goto b
	}
	if l != 7 {
		goto y
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if base.I32_trunc_sat_f64_u(cX) == 0 {
		f = d
		goto b
	}
y:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bH
	aC = Fn3786(m, b+592, 162216, 4)
	a = m.M
	if aC != 0 {
		f = d
		goto b
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bL
	Fn2481(m, b+1040, b+576, b+560)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	O = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1048)))
	aE = base.B2i32(O != 0)
	if O != 0 {
		goto z
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.I32_trunc_sat_f64_u(cY) == 0 {
		f = d
		goto b
	}
z:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bN
	Fn3806(m, b+3200, b+544, 6328, 1486520)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = P
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bP
	Fn3806(m, b+992, b+528, 206440, 1486592)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bT
	Fn584(m, b+1024, l2, b+512, b+496)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bV
	F = Fn3786(m, b+480, 172576, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 2
	if F != 0 {
		goto A
	}
	ag = float64(1)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = ag
	if F != 0 {
		o = d
		goto h
	}
	R = 7
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = R
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = n
	S = 2
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = n
	bW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = S
	Fn586(m, b+3200, l2, b+464, b+448, b+432, b+416, b+400)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	if 1 < uint64(T+-1) {
		goto C
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto i
	}
j:
	ck = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cl
	Fn3806(m, b+3200, b+240, 146088, 1486952)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cn
	if base.I32_wrap_i64(d) == 6 {
		W = d
		goto D
	}
	aT = 0
	aU = Fn3674(m, aT, 6)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	G = aU + aV
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(G))) = B + 784
	W = 6
D:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e
	X = 2
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = X
	co = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	cq = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	Fn587(m, b+1008, b+224, l2, b+208, b+192, b+176, b+160)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	o = W
h:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cv
	Fn2498(m, b+3200, b+144, b+128)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	switch x + -11 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cF
	Fn3806(m, b+3200, b+80, 90144, 1487024)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cH
k:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if cI != 1 {
		f = o
		goto b
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if base.F64_eq(cZ, float64(0)) != 0 {
		goto c
	}
	f = o
b:
	if k != 6 {
		a1 = 0
		a2 = Fn3674(m, a1, 6)
		a = m.M
		a3 = *(*int32)(unsafe.Add(a, _consts[0]))
		H = a2 + a3
		*(*int32)(unsafe.Add(a, uint32(H)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(H))) = B + 787
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	cL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cM
	Fn593(m, b+3200, b+64, l2, b+48, b+32, b+16)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	s = 6
	t = f
g:
	cN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cO
	Fn3806(m, b+3200, b, 149136, 1487096)
	a = m.M
	a5 = m.ExcPending
	if a5 == 0 {
		Y = *(*int64)(unsafe.Add(a, uint32(b)+3208))
		*(*int64)(unsafe.Add(a, uint32(b)+1128)) = Y
		Z = *(*int64)(unsafe.Add(a, uint32(b)+3200))
		*(*int64)(unsafe.Add(a, uint32(b)+1120)) = Z
		*(*int64)(unsafe.Add(a, uint32(l5)+8)) = Y
		*(*int64)(unsafe.Add(a, uint32(l5))) = Z
		k = s
		d = t
		goto r
	}
a:
	return
c:
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a6 == 0 {
		goto G
	}
	cP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cQ
H:
	m.G0 = b + 3216
	return
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	switch p + -11 {
	case 0:
	case 1:
		goto I
	default:
		goto m
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ba
	Fn2205(m, b+3200, b+816)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto e
I:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a8
	Fn2129(m, b+3200, b+800)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		z = 0
		goto J
	}
	ac = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), ac)), h)
	if base.F64_lt(v, float64(0)) != 0 {
		goto K
	}
	ad = v
L:
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ad))
J:
	A = z
	goto q
K:
	ad = base.F64_add(v, ac)
	goto L
t:
	bx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = by
	Fn3806(m, b+3200, b+672, 48512, 1486304)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bA
	goto u
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		D = 0
		goto M
	}
	ae = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), ae)), i)
	if base.F64_lt(w, float64(0)) != 0 {
		goto N
	}
	af = w
O:
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(af))
M:
	E = D
	goto x
N:
	af = base.F64_add(w, ae)
	goto O
A:
	ag = float64(0)
	goto B
i:
	b4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b5
	Fn3806(m, b+3200, b+368, 147208, 1486664)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = U
	if aE == 0 {
		goto P
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b9
	Fn1559(m, b+3200, b+352, 177320, b+336, 1486736, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if aM == 0 {
		goto Q
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cd
	Fn1559(m, b+3200, b+320, 177320, b+304, 1486808, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cf
	Fn3806(m, b+976, b+288, 206984, 1486880)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cj
	Fn591(m, b+1008, l2, b+272, b+256)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	o = d
	goto h
C:
	if T == 0 {
		goto j
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b3
	aJ = Fn3680(m, b+384)
	a = m.M
	if aJ == 0 {
		goto j
	}
	goto i
Q:
	Fn3694(m, 42, 85048)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn3694(m, 42, 85048)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cB
	Fn2205(m, b+3200, b+112)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cD
	goto k
F:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cx
	Fn2129(m, b+3200, b+96)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cz
	goto k
G:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto H
}
func Fn594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var af, b, ag, ah, ai, aj, ak, al, am, i, an, ao, r, ap, aq, ar int32
	var s, as, at, au, av, aw, ax, ay, az, aA, aB, l, aC, aD, aE, t int32
	var u, v, aF, aG, aH, aI, aJ, w, aK, aL, aM, aN, aO, aP, x, aQ int32
	var aR, aS, aT, aU, y, aV, aW, aX, aY, aZ, a0, a1, a2, z, a3, a4 int32
	var A, a5, a6, a7, a8, B, a9, ba int32
	var c, bb, bc, bd, be, bf, bg, bh, bi, bj, C, D, bk, bl, n, bm int64
	var bn, bo, E, bp, bq, br, bs, F, G, o, bt, bu, bv, bw, H, I int64
	var bx, by, bz, bA, J, k, K, bB, bC, bD, bE, bF, bG, L, bH, bI int64
	var bJ, bK, N, O, bL, bM, bN, bO, bP, bQ, bR, bS, P, bT, bU, bV int64
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, Q, ca int64
	var cb, cc, cd, ce, R, cf, e, cg, ch, ci, cj, ck, cl, S, T, f int64
	var cm, cn, co, cp, cq, cr, U, V, g, cs, ct, cu, cv, cw, cx, d int64
	var W, cy, cz, cA, cB, h, cC, cD, cE, cF, cG, cH, X int64
	var cI, p, Y, cJ, Z, aa, ab, cK, j, ac, q, ad, cL, cM, cN, cO float64
	var ae float64
	af = m.G0
	b = af - 3376
	m.G0 = b
	if 33030144 <= uint32(b+1312) {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ag-(b+1312)) < 131073 {
		goto c
	}
	Fn1427(m, b+1312)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	bb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bc
	Fn3806(m, b+3360, b+896, 86328, 1480256)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if bd != 1 {
		goto d
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	if base.F64_ne(cI, float64(30)) != 0 {
		goto d
	}
	be = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bf
	Fn3806(m, b+1280, b+880, 159616, 1480328)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bj
	Fn3806(m, b+3360, b+864, 147208, 1480400)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = D
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = C
	Fn582(m, b+1264, l2, b+848, b+832)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 37
	p = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = p
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	i = am + l2
	Y = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	n = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[29]))))
	if n != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(Y) == 0 {
		goto i
	}
h:
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = n
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bo
	Fn2481(m, b+1232, b+816, b+800)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
j:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bs
	Fn3806(m, b+3360, b+784, 6328, 1480472)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = F
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	r = base.I32_trunc_sat_f64_u(cJ)
	o = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1256)))
	if o != 0 {
		goto k
	}
	if r == 0 {
		goto l
	}
k:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bu
	Fn3806(m, b+1200, b+768, 206440, 1480544)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
m:
	H = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = I
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = H
	Fn584(m, b+1184, l2, b+736, b+720)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bA
	s = Fn3786(m, b+704, 172576, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 2
	if s != 0 {
		goto n
	}
	Z = float64(1)
o:
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = Z
	if s != 0 {
		goto e
	}
	J = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = J
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = k
	K = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = k
	bB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = K
	Fn586(m, b+3360, l2, b+688, b+672, b+656, b+640, b+624)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if 1 < uint64(L+-1) {
		goto p
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto f
	}
g:
	cw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cx
	Fn3806(m, b+1216, b+416, 146088, 1485800)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[27]))
	a1 = Fn3674(m, aZ, 6)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	z = a1 + a2
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(z))) = a0 + 784
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	W = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	Fn587(m, b+1232, b+400, l2, b+384, b+368, b+352, b+336)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = p
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[29]))))
	if a4 == 7 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = 4607182418800017408
r:
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[27]))
	a7 = Fn3674(m, a5, 6)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	B = a7 + a8
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(B))) = a6 + 787
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cF
	Fn593(m, b+3360, b+320, l2, b+304, b+288, b+272)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
b:
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ba == 0 {
		goto s
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cH
t:
	m.G0 = b + 3376
	return
a:
	return
u:
	Fn3694(m, 42, 85048)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn3694(m, 42, 85048)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b9
	Fn3806(m, b+3360, b+256, 148856, 1487168)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = Q
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ca
	if Q == 1 {
		t = b + 1280
		goto w
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cc
	Fn1523(m, b+3360, b+240)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	t = b + 3360
w:
	j = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto x
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
y:
	if v&33554432 == 0 {
		goto z
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ce
	Fn3806(m, b+1232, b+224, 146088, 1487240)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = R
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(l5))) = cf
	if base.I32_wrap_i64(R) != 7 {
		goto A
	}
	cL = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(cL) == 0 {
		goto b
	}
A:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[27]))
	aI = Fn3674(m, aG, 6)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	w = aI + aJ
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(w))) = aH + 788
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cj
	Fn594(m, b+3360, b+208, l2, b+192, b+176, b+160)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cl
	Fn3806(m, b+3360, b+144, 149136, 1487312)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = T
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l5))) = T
B:
	aM = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aM != 7 {
		goto C
	}
	cM = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(cM) == 0 {
		goto b
	}
C:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = f
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	co = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cp
	Fn594(m, b+3360, b+128, l2, b+112, b+96, b+80)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cr
	Fn3806(m, b+3360, b+64, 149136, 1487312)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = V
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l5))) = V
	goto B
i:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = E
	goto j
l:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bw
	Fn3806(m, b+1200, b+752, 206456, 1480616)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto m
n:
	Z = float64(0)
	goto o
f:
	au = base.B2i32(o != 0)
	if o != 0 {
		goto D
	}
	if r == 0 {
		goto E
	}
D:
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bK
	Fn3806(m, b+3360, b+592, 147208, 1485008)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = N
	if au == 0 {
		goto v
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bO
	Fn1559(m, b+1168, b+576, 177320, b+560, 1485080, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+1192))
	if ax == 0 {
		goto u
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bS
	Fn1559(m, b+3360, b+544, 177320, b+528, 1485152, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	cK = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = cK
	P = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = P
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bV
	Fn2498(m, b+3360, b+512, b+496)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bX
	Fn3806(m, b+1136, b+480, 206984, 1485656)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	l = b + 1136
F:
	b2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b5
	Fn591(m, b+1216, l2, b+448, b+432)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = b7
	goto e
p:
	if L == 0 {
		goto g
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bI
	at = Fn3680(m, b+608)
	a = m.M
	if at == 0 {
		goto g
	}
	goto f
E:
	bY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b1
	Fn3806(m, b+1168, b+464, 207000, 1485728)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	l = b + 1168
	goto F
x:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		u = 0
		goto G
	}
	ac = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), ac)), j)
	if base.F64_lt(q, float64(0)) != 0 {
		goto H
	}
	ad = q
I:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ad))
G:
	v = u
	goto y
H:
	ad = base.F64_add(q, ac)
	goto I
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(l2)
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	x = aP + l2
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[29]))))
	if aQ != 7 {
		goto J
	}
	cN = *(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[28])))
	if base.I32_trunc_sat_f64_u(cN) == 0 {
		goto b
	}
J:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[27]))
	aT = Fn3674(m, aR, 6)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	y = aT + aU
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(y))) = aS + 787
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cv
	Fn593(m, b+3360, b+48, l2, b+32, b+16, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 2
	cO = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	A = base.I32_trunc_sat_f64_u(cO)
	if A != 0 {
		goto K
	}
	ae = float64(0)
L:
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = ae
	if A == 0 {
		goto b
	}
	goto r
K:
	ae = float64(1)
	goto L
s:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	goto t
}
func Fn615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a6, b, a7, a8, a9, E, F, G, ba, c, bb, bc, bd, be, bf, bg int32
	var H, bh, I, bi, J, K, bj, L, N, bk, O, P, bl, Q, R, bm int32
	var bn, S, bo, bp, n, T, bq, o, U, br, bs, bt, V, W, X, bu int32
	var d, bv, bw, bx, by, bz, bA, Y, bB, Z, bC, bD, bE, bF, bG, p int32
	var aa, bH, q, ab, bI, bJ, bK, ac int32
	var e, ad, bL, bM, ae, af, bN, bO, bP, bQ, ag, r, bR, ah, ai, s int64
	var bS, bT, bU, aj, ak, al, f, am, bV, bW, bX, an, ao, ap, bY, bZ int64
	var b0, b1, b2, b3, aq, b4, b5, b6, b7, ar, b8, b9, ca, cb, cc, cd int64
	var as, at, ce, cf, cg, ch, au, t, ci, av, aw, u, cj, ck, cl, ax int64
	var ay, az, aA, g, cm, cn, co, aB, aC, aD, cp, cq, cr, cs, aE, ct int64
	var cu, cv, cw, aF, cx, cy, cz, cA, aG, aH, aI, aJ, aK int64
	var k, aL, v, aM, aN, cB, aO, cC, cD, cE, cF, cG, cH, aP, aQ, aR float64
	var cI, h, aS, w, aT, cJ, i, aU, x, aV, cK, j, aW, y, aX, cL float64
	var cM, z, aY, A, aZ, l, a0, B, a1, a2, cN, cO, cP, cQ, cR, cS float64
	var cT, a3, C, a4, D, a5, cU, cV, cW, cX, cY, cZ float64
	a6 = m.G0
	b = a6 - 2944
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a7-(b+864)) < 131073 {
		goto l
	}
	Fn1427(m, b+864)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
l:
	e = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ad == 1 {
		E = l2
		goto r
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bM
	Fn1523(m, b+2928, b+576)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	E = b + 2928
r:
	k = *(*float64)(unsafe.Add(a, uint32(E)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
t:
	if G&127 == 0 {
		goto u
	}
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	c = ba + l1
	aN = *(*float64)(unsafe.Add(a, uint32(c)+3960))
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3968)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = aN
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = af
	if ae != af {
		goto v
	}
	if base.F64_lt(aN, float64(0)) != 0 {
		goto m
	}
c:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	m.G0 = b + 2944
	return
a:
	return
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		F = 0
		goto w
	}
	aL = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), aL)), k)
	if base.F64_lt(v, float64(0)) != 0 {
		goto x
	}
	aM = v
y:
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aM))
w:
	G = F
	goto t
x:
	aM = base.F64_add(v, aL)
	goto y
n:
	Fn3723(m, l1)
	a = m.M
	goto c
e:
	cY = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = cY
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = uint8(aI)
	if uint32(base.I32_wrap_i64(aI)) < 3 {
		goto z
	}
	Fn3723(m, l1)
	a = m.M
z:
	cZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = cZ
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = uint8(aJ)
	if uint32(base.I32_wrap_i64(aJ)) <= 2 {
		goto c
	}
	goto n
f:
	bK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bK != 7 {
		goto A
	}
	cW = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(cW) == 0 {
		goto e
	}
A:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = uint8(ac)
	cX = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = cX
	if uint32(ac) < 3 {
		goto e
	}
	Fn3723(m, l1)
	a = m.M
	goto e
u:
	if ad == 1 {
		V = l2
		goto B
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cd
	Fn1523(m, b+2928, b+272)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	V = b + 2928
B:
	l = *(*float64)(unsafe.Add(a, uint32(V)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto C
	}
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
D:
	if X&4194048 == 0 {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	d = bu + l1
	a2 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	as = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = a2
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = at
	if as != at {
		goto E
	}
	if base.F64_lt(a2, float64(0)) != 0 {
		goto o
	}
	goto c
m:
	cB = *(*float64)(unsafe.Add(a, uint32(c)+3976))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	aO = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = aO
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3984)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ag
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = r
	bR = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bR
	Fn2475(m, b+2928, b+528, b+512)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*uint8)(unsafe.Add(a, uint32(c)+3968)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(c)+3960)) = cC
	if uint32(base.I32_wrap_i64(ah)) < 3 {
		goto F
	}
	Fn3723(m, l1)
	a = m.M
F:
	cD = *(*float64)(unsafe.Add(a, uint32(c)+4008))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = aO
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4016)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ai
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	bS = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bU
	Fn2464(m, b+2928, b+496, b+480, b+464)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*uint8)(unsafe.Add(a, uint32(c)+4000)) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(c)+3992)) = cE
	if uint32(base.I32_wrap_i64(aj)) < 3 {
		goto G
	}
	Fn3723(m, l1)
	a = m.M
G:
	cF = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+4024)) = cF
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+4032)) = uint8(ak)
	if uint32(base.I32_wrap_i64(ak)) < 3 {
		goto H
	}
	Fn3723(m, l1)
	a = m.M
H:
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if al == 0 {
		goto g
	}
	if al != 7 {
		goto I
	}
	cG = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(cG) == 0 {
		goto g
	}
I:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[27]))
	H = Fn3674(m, bf, 6)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	I = H + bh
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(I))) = bg + 233
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(H)
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	am = 6
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	bV = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bX
	Fn36(m, b+768, b+448, l1, b+432, b+416, b+400)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(c)+4040)) = cH
	an = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*uint8)(unsafe.Add(a, uint32(c)+4048)) = uint8(an)
	if uint32(base.I32_wrap_i64(an)) < 3 {
		goto g
	}
	Fn3723(m, l1)
	a = m.M
g:
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4064)))
	aP = *(*float64)(unsafe.Add(a, uint32(c)+4056))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ao
	aQ = *(*float64)(unsafe.Add(a, uint32(c)+4072))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = aQ
	aR = *(*float64)(unsafe.Add(a, uint32(c)+4088))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = aR
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4080)))
	ap = 255
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = base.I64_extend_i32_u(J) & ap
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = base.I64_extend_i32_u(K) & ap
	if ao == 1 {
		h = aP
		goto J
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bZ
	Fn1523(m, b+2928, b+384)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	h = cI
J:
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto K
	}
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
L:
	if J&255 == 1 {
		i = aQ
		goto M
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b1
	Fn1523(m, b+2912, b+368)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	i = cJ
M:
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto N
	}
	P = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
O:
	if K&255 == 1 {
		j = aR
		goto P
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b3
	Fn1523(m, b+656, b+352)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+656))
	j = cK
P:
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto Q
	}
	R = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
R:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))))
	if bm != 1 {
		goto S
	}
	cL = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	if base.F64_eq(cL, base.F64_convert_i32_s((R|P)&N)) != 0 {
		goto p
	}
S:
	bn = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = uint8(bn)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = 4607182418800017408
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = uint8(S)
	cM = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = cM
	if uint32(S) < 3 {
		goto p
	}
	Fn3723(m, l1)
	a = m.M
p:
	Fn616(m, l2, l1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn617(m, l3, l1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = base.I64_extend_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = z
	aY = *(*float64)(unsafe.Add(a, uint32(l2)))
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aq != 1 {
		goto T
	}
	if n != 1 {
		goto d
	}
	if base.F64_eq(aY, z) != 0 {
		goto h
	}
d:
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = uint8(bs)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = -4615739258092021350
	goto e
v:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bQ
	bb = Fn3800(m, b+560, b+544)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 1 {
		goto c
	}
	goto m
K:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		L = 0
		goto U
	}
	aS = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aS)), h)
	if base.F64_lt(w, float64(0)) != 0 {
		goto V
	}
	aT = w
W:
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aT))
U:
	N = L
	goto L
V:
	aT = base.F64_add(w, aS)
	goto W
N:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		O = 0
		goto X
	}
	aU = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aU)), i)
	if base.F64_lt(x, float64(0)) != 0 {
		goto Y
	}
	aV = x
Z:
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aV))
X:
	P = O
	goto O
Y:
	aV = base.F64_add(x, aU)
	goto Z
Q:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		Q = 0
		goto aa
	}
	aW = float64(4.294967296e+09)
	y = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), aW)), j)
	if base.F64_lt(y, float64(0)) != 0 {
		goto ab
	}
	aX = y
ac:
	Q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aX))
aa:
	R = Q
	goto R
ab:
	aX = base.F64_add(y, aW)
	goto ac
h:
	A = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = base.I64_extend_i32_u(o)
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = A
	aZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ar != 1 {
		goto ad
	}
	if o != 1 {
		goto d
	}
	if base.F64_eq(aZ, A) != 0 {
		goto f
	}
	goto d
T:
	T = base.I32_wrap_i64(aq)
	if T&-129 != 67 {
		goto ae
	}
	if n&127 == 67 {
		goto af
	}
ae:
	if T != n {
		goto d
	}
	if base.I32_trunc_sat_f64_u(aY) == base.I32_trunc_sat_f64_u(z) {
		goto h
	}
	goto d
af:
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b7
	bq = Fn3787(m, b+336, b+320)
	a = m.M
	if bq == 0 {
		goto d
	}
	goto h
ad:
	U = base.I32_wrap_i64(ar)
	if U&-129 != 67 {
		goto ag
	}
	if o&127 == 67 {
		goto ah
	}
ag:
	if U != o {
		goto d
	}
	if base.I32_trunc_sat_f64_u(aZ) != base.I32_trunc_sat_f64_u(A) {
		goto d
	}
	goto f
ah:
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cb
	br = Fn3787(m, b+304, b+288)
	a = m.M
	if br != 0 {
		goto f
	}
	goto d
C:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		W = 0
		goto ai
	}
	a0 = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), a0)), l)
	if base.F64_lt(B, float64(0)) != 0 {
		goto aj
	}
	a1 = B
ak:
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a1))
ai:
	X = W
	goto D
aj:
	a1 = base.F64_add(B, a0)
	goto ak
o:
	cN = *(*float64)(unsafe.Add(a, uint32(d)+3976))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cN
	au = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3984)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = au
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	ci = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ci
	Fn2475(m, b+2928, b+224, b+208)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	av = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))) = uint8(av)
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[30]))) = cO
	if uint32(base.I32_wrap_i64(av)) < 3 {
		goto al
	}
	Fn3723(m, l1)
	a = m.M
al:
	cP = *(*float64)(unsafe.Add(a, uint32(d)+4008))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cP
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(d)+4016)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aw
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	cj = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cl
	Fn2464(m, b+2928, b+192, b+176, b+160)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[47]))) = uint8(ax)
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[48]))) = cQ
	if uint32(base.I32_wrap_i64(ax)) < 3 {
		goto am
	}
	Fn3723(m, l1)
	a = m.M
am:
	cR = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[49]))) = cR
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[50]))) = uint8(ay)
	if uint32(base.I32_wrap_i64(ay)) < 3 {
		goto an
	}
	Fn3723(m, l1)
	a = m.M
an:
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if az == 0 {
		goto i
	}
	if az != 7 {
		goto ao
	}
	cS = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(cS) == 0 {
		goto i
	}
ao:
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[27]))
	Y = Fn3674(m, bz, 6)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = Y + bB
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bA + 233
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(Y)
	aA = 6
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aA
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	cm = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = co
	Fn36(m, b+2928, b+144, l1, b+128, b+112, b+96)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[51]))) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[52]))) = cT
	if uint32(base.I32_wrap_i64(aB)) < 3 {
		goto i
	}
	Fn3723(m, l1)
	a = m.M
i:
	a3 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[54]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = a3
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = aD
	if aC != aD {
		goto ap
	}
	if base.F64_lt(a3, float64(0)) != 0 {
		goto q
	}
	goto c
E:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ch
	bv = Fn3800(m, b+256, b+240)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 1 {
		goto c
	}
	goto o
q:
	Fn616(m, l2, l1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Fn617(m, l3, l1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[56]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = base.I64_extend_i32_u(p)
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = C
	a4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aE != 1 {
		goto aq
	}
	if p != 1 {
		goto b
	}
	if base.F64_eq(a4, C) != 0 {
		goto j
	}
b:
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[56]))) = uint8(bJ)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))) = -4615739258092021350
k:
	cU = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[57]))) = cU
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[58]))) = uint8(aG)
	if uint32(base.I32_wrap_i64(aG)) < 3 {
		goto ar
	}
	Fn3723(m, l1)
	a = m.M
ar:
	cV = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[59]))) = cV
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[60]))) = uint8(aH)
	if uint32(base.I32_wrap_i64(aH)) < 3 {
		goto c
	}
	goto n
ap:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cs
	bD = Fn3800(m, b+80, b+64)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 1 {
		goto c
	}
	goto q
j:
	D = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[60]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = base.I64_extend_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = D
	a5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aF != 1 {
		goto as
	}
	if q != 1 {
		goto b
	}
	if base.F64_ne(a5, D) != 0 {
		goto b
	}
	goto k
aq:
	aa = base.I32_wrap_i64(aE)
	if aa&-129 != 67 {
		goto at
	}
	if p&127 == 67 {
		goto au
	}
at:
	if aa != p {
		goto b
	}
	if base.I32_trunc_sat_f64_u(a4) == base.I32_trunc_sat_f64_u(C) {
		goto j
	}
	goto b
au:
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cw
	bH = Fn3787(m, b+48, b+32)
	a = m.M
	if bH == 0 {
		goto b
	}
	goto j
as:
	ab = base.I32_wrap_i64(aF)
	if ab&-129 != 67 {
		goto av
	}
	if q&127 == 67 {
		goto aw
	}
av:
	if ab != q {
		goto b
	}
	if base.I32_trunc_sat_f64_u(a5) != base.I32_trunc_sat_f64_u(D) {
		goto b
	}
	goto k
aw:
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b))) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cA
	bI = Fn3787(m, b+16, b)
	a = m.M
	if bI != 0 {
		goto k
	}
	goto b
	goto b
}
func Fn682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, aQ, b, P, z, A, B, C, Q, aR, aS, n, i, t, o, aT int32
	var aU, R, S, aV, aW, T, D, E, p, U, aX, aY, V, aZ, W, a0 int32
	var X, Y, f, g, c, d, Z, a1, a2, a3, F, a4, a5, a6, aa, ab int32
	var G, a7, a8, ac, a9, ba, bb, bc, ad, bd, be, bf, ae, bg, bh, bi int32
	var bj, af, bk, ag, bl, bm, ah, bn, bo, bp, bq, j, k, q, r, br int32
	var bs, H, I, J, bt, ai, aj, K, ak, al, bu, L, bv, bw, bx, by int32
	var bz int32
	var N, u, bA, e, bB, bC, am, an, bD, ao, ap, bE, bF, bG, bH, aq float64
	var bI, bJ, ar, bK, s, bL, bM, bN float64
	var h, bO, bP, bQ, bR, bS, bT, bU, bV, as, at, bW, bX, bY, bZ, au int64
	var av, b0, b1, v, aw, ax, b2, b3, O, w, b4, b5, ay, b6, b7, b8 int64
	var az, b9, x, ca, cb, aA, cc, cd, ce, cf, aB, aC, aD, aE, cg, ch int64
	var ci, cj, ck, cl, cm, aF, aG, aH, cn, co, cp, cq, cr, cs, ct, aI int64
	var aJ, aK, aL, aM, cu, cv, aN, cw, cx, aO, aP, y, cy, cz, cA, cB int64
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL int64
	_, _, _, _ = aU, aW, aX, bp
	l = 0
	aQ = m.G0
	b = aQ - 3088
	m.G0 = b
	P = -1
	z = l
	A = l
	B = l
	C = l
	N = float64(0)
	Q = l
n:
	if P == 1 {
		f = z
		g = A
		c = B
		d = C
		e = N
		Z = Q
		goto e
	}
	if 33030144 <= uint32(b+1008) {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aR-(b+1008)) < 131073 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3064)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3072)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3076)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+3080)) = N
	Fn1427(m, b+1008)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
f:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	i = n + l1
	t = i + 592
	o = i + 584
	u = base.F64_convert_i32_u(l1)
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+592)))
	if aT != 7 {
		j = o
		k = t
		q = i
		r = n
		s = u
		goto b
	}
	bA = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.I32_trunc_sat_f64_u(bA) != 0 {
		j = o
		k = t
		q = i
		r = n
		s = u
		goto b
	}
	aU = 0
	R = *(*int32)(unsafe.Add(a, _consts[61]))
	S = R + 1
	*(*int32)(unsafe.Add(a, _consts[61])) = S
	aV = *(*int32)(unsafe.Add(a, _consts[62]))
	if R < aV {
		W = S
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3064)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3072)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3076)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+3080)) = u
	aW = 0
	T = *(*int32)(unsafe.Add(a, _consts[61]))
	D = *(*int32)(unsafe.Add(a, _consts[62]))
	if T <= D {
		U = D
		goto o
	}
	E = D
p:
	if E != 0 {
		goto q
	}
	p = 8
r:
	if p < T {
		E = p
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = p
	U = p
o:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[63]))
	V = Fn1423(m, aY, U*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[63])) = V
	if V != 0 {
		goto s
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = b + 3088
	return
t:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cL
	goto h
a:
	bt = int32(m.ExcTag)
	cJ = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bt == 0 {
		goto u
	}
	m.ExcPending = 1
v:
	return
b:
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = j
	bL = *(*float64)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+3064)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3072)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3076)) = r
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+3080)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	cy = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	cz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cA
	Fn2464(m, b+592, b+72, b+56, b+40)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cC
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bs == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3064)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3072)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3076)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+3080)) = s
	cD = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cG
	H = b + 24
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if I < 6 {
		goto i
	}
	if I&2147483519 == 67 {
		goto i
	}
	bM = *(*float64)(unsafe.Add(a, uint32(H)))
	if base.B2i32(I != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bM) != 0) != 0 {
		J = H
		goto w
	}
i:
	J = b + 8
w:
	cH = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cI
	goto h
e:
	if Z != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3072)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3076)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3080)) = e
	bO = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bO
	bP = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bP
	Fn3806(m, b+976, b+552, 46280, 1091888)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3072)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3076)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3080)) = e
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bR
	Fn3806(m, b+960, b+536, 46160, 1091960)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3072)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3076)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3080)) = e
	bS = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bV
	Fn2475(m, b+944, b+520, b+504)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if F < 6 {
		goto c
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if base.B2i32(F == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bB) == 0) != 0 {
		goto c
	}
	if F|128 == 195 {
		goto c
	}
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = as
	at = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+3064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3072)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3076)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3080)) = e
	bW = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = as
	Fn1765(m, b+928, b+488, b+472)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
y:
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = au
	av = 4680708410616840192
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+3064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3072)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3076)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3080)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = av
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b1
	Fn1710(m, b+912, b+456, b+440)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = v
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = v
	ax = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+3064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3072)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3076)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3080)) = e
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = v
	Fn2467(m, b+992, b+424, b+408, b+392)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	O = 37
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = O
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(aa)
	ab = d + aa
	G = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+16)))
	bC = *(*float64)(unsafe.Add(a, uint32(ab)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bC
	w = base.I64_extend_i32_u(G) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = w
	if 1 < uint32((G+-1)&255) {
		goto z
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+928))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto j
	}
	x = w
d:
	if base.I32_wrap_i64(x) != 6 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3072)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3076)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3080)) = e
	ca = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cb
	Fn1927(m, b+736, b+248)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(aA+-1) {
		goto B
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+736))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto k
	}
l:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = d + bm
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(ah)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aI
	bI = *(*float64)(unsafe.Add(a, uint32(ah)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = bI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aK
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aL
	aM = 4680709510128467968
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+3064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3072)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3076)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3080)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	cu = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aL
	Fn2464(m, b+672, b+136, b+120, b+104)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+680))
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+672))
	aN = cv
	ar = bJ
C:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aN
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ar
D:
	*(*int32)(unsafe.Add(a, uint32(b)+3064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3072)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3076)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3080)) = e
	cw = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cx
	Fn3806(m, b+608, b+88, 86936, 1092104)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+616))
	bK = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(f))) = bK
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aO)
	if uint32(base.I32_wrap_i64(aO)) < 3 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3072)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3076)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3080)) = e
	Fn3723(m, l1)
	a = m.M
E:
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = bq + -1
	j = f
	k = g
	q = c
	r = d
	s = e
	goto b
g:
	a0 = *(*int32)(unsafe.Add(a, _consts[63]))
	X = a0 + W*164 + -164
	Y = b + 572
	if Y == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	f = o
	g = t
	c = i
	d = n
	e = u
	Z = 0
	goto e
s:
	aZ = *(*int32)(unsafe.Add(a, _consts[61]))
	W = aZ
	goto g
q:
	p = E << 1
	goto r
F:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = bi + -1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3072)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3076)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3080)) = e
	bj = *(*int32)(unsafe.Add(a, _consts[27]))
	af = Fn3674(m, bh, 6)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = af + bk
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bj + 50
	aq = base.F64_convert_i32_u(af)
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = aq
	*(*float64)(unsafe.Add(a, uint32(f))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 6
	bl = 6
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3072)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3076)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3080)) = e
	Fn3723(m, l1)
	a = m.M
	j = f
	k = g
	q = c
	r = d
	s = e
	goto b
c:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bZ
	goto y
j:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = e
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = d + a8
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+16)))
	bD = *(*float64)(unsafe.Add(a, uint32(ac)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+3064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3072)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3076)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3080)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ay
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b8
	Fn2471(m, b+752, b+360, b+344)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = az
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b9
	x = az & 4294967295
	goto d
z:
	if G&255 == 0 {
		x = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3072)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3076)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3080)) = e
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b5
	a7 = Fn3680(m, b+376)
	a = m.M
	if a7 == 0 {
		x = w
		goto d
	}
	goto j
A:
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3072)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3076)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3080)) = e
	cl = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cm
	Fn3806(m, b+864, b+328, 84024, 1668896)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = d + bf
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aF
	bH = *(*float64)(unsafe.Add(a, uint32(ae)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bH
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aG
	aH = 4680709510128467968
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+3064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3072)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3076)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3080)) = e
	cn = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aG
	Fn2469(m, b+640, b+312, b+296, b+280, b+264)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ct
	goto D
k:
	*(*int32)(unsafe.Add(a, uint32(b)+3064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3072)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3076)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3080)) = e
	ce = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cf
	Fn3806(m, b+720, b+216, 84024, 1092032)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 37
	aB = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aB
	bE = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = bE
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = e
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = d + bc
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+16)))
	bF = *(*float64)(unsafe.Add(a, uint32(ad)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aC
	aD = 4680709510128467968
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+3064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3072)) = c
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+3080)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3076)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	cg = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	Fn2469(m, b+704, b+200, b+184, b+168, b+152)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+712))
	bG = *(*float64)(unsafe.Add(a, uint32(b)+704))
	aN = ck
	ar = bG
	goto C
B:
	if aA == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3072)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3076)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3080)) = e
	cc = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cd
	ba = Fn3680(m, b+232)
	a = m.M
	if ba == 0 {
		goto l
	}
	goto k
u:
	ai = int32(cJ)
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	K = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = b + 572
	al = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if al == 0 {
		goto m
	}
	if ak == 0 {
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(K)))
	if bu == ak {
		goto G
	}
	L = 0
H:
	if L != 0 {
		bN = *(*float64)(unsafe.Add(a, uint32(b)+3080))
		bv = *(*int32)(unsafe.Add(a, uint32(b)+3076))
		bw = *(*int32)(unsafe.Add(a, uint32(b)+3072))
		bx = *(*int32)(unsafe.Add(a, uint32(b)+3068))
		by = *(*int32)(unsafe.Add(a, uint32(b)+3064))
		P = L
		z = bx
		A = by
		B = bw
		C = bv
		N = bN
		Q = aj
		goto n
	}
	Fn21(m, K, aj)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	L = al
	goto H
}
func Fn779(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, aK, b, S, D, E, F, T, aL, aM, aN, i, s, t, U, aO int32
	var V, W, aP, aQ, X, G, H, p, Y, aR, aS, Z, aT, aa, aU, ab int32
	var ac, d, e, c, ad, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, u, j, k, l int32
	var ae, bi, v, w, x, y, z, n, bj, bk, af, ag, bl, bm, ah, ai int32
	var I, aj, ak, bn, J, bo, bp, bq, br int32
	var K, L, A, f, al, am, an, ao, bs, bt, bu, N, bv, bw, o, O float64
	var B, q, bx, by, ap, bz, bA float64
	var g, h, bB, bC, bD, bE, bF, bG, bH, bI, C, aq, ar, bJ, bK, bL int64
	var bM, bN, P, bO, bP, as, at, bQ, bR, bS, bT, Q, bU, bV, bW, au int64
	var av, bX, bY, aw, ax, ay, az, aA, bZ, b0, b1, b2, b3, aB, b4, b5 int64
	var aC, aD, b6, b7, aE, b8, b9, ca, cb, cc, R, cd, aF, aG, ce, cf int64
	var cg, ch, ci, cj, aH, aI, ck, cl, aJ, cm, cn, co, cp, cq, cr, cs int64
	var ct, cu, cv, cw, cx int64
	_, _, _, _, _ = aO, aQ, aR, aX, aZ
	r = 0
	aK = m.G0
	b = aK - 3072
	m.G0 = b
	S = -1
	D = r
	E = r
	F = r
	K = float64(0)
	T = r
p:
	if S == 1 {
		d = D
		e = E
		c = F
		f = K
		ad = T
		goto e
	}
	if 33030144 <= uint32(b+960) {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aL-(b+960)) < 131073 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = K
	Fn1427(m, b+960)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
f:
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
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	i = aN + l1
	s = i + 848
	t = i + 840
	L = *(*float64)(unsafe.Add(a, uint32(i)+840))
	A = base.F64_convert_i32_u(l1)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i)+848)))
	if U != 0 {
		u = U
		j = t
		k = s
		l = i
		o = A
		O = L
		goto g
	}
	if base.I32_trunc_sat_f64_u(L) == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = L
	v = t
	w = s
	x = i
	B = A
b:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cj
	y = v
	z = w
	n = x
	q = B
r:
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aH
	aI = 4684238942453628928
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	ck = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cl
	Fn1710(m, b+560, b+168, b+152)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aJ
	cm = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = q
	if aJ != 1 {
		goto h
	}
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cn != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	bx = *(*float64)(unsafe.Add(a, uint32(b)+880))
	by = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_add(bx, by)
	af = 1
s:
	ap = *(*float64)(unsafe.Add(a, uint32(n)+856))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = ap
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n)+864)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = base.I64_extend_i32_u(ag) & 255
	if af == 0 {
		goto i
	}
	if ag&255 != 1 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	bz = *(*float64)(unsafe.Add(a, uint32(b)+848))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(ap, bz)
t:
	m.G0 = b + 3072
	return
a:
	bm = int32(m.ExcTag)
	cx = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bm == 0 {
		goto u
	}
	m.ExcPending = 1
v:
	return
g:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = base.I64_extend_i32_u(u) & 255
	ae = u & 255
	if uint32(ae) < 6 {
		v = j
		w = k
		x = l
		B = o
		goto b
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(O) == 0)&base.B2i32(ae == 7) != 0 {
		v = j
		w = k
		x = l
		B = o
		goto b
	}
	if (u|128)&255 == 195 {
		v = j
		w = k
		x = l
		B = o
		goto b
	}
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aF
	aG = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = o
	ce = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aF
	Fn1765(m, b+592, b+200, b+184)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ch
	y = j
	z = k
	n = l
	q = o
	goto r
e:
	if ad != 0 {
		goto w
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
	Fn1509(m, b+816, b+72, b+56, b+40, b+24)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	bB = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bC
	Fn3692(m, b+8)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aO = 0
	V = *(*int32)(unsafe.Add(a, _consts[61]))
	W = V + 1
	*(*int32)(unsafe.Add(a, _consts[61])) = W
	aP = *(*int32)(unsafe.Add(a, _consts[62]))
	if V < aP {
		aa = W
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = A
	aQ = 0
	X = *(*int32)(unsafe.Add(a, _consts[61]))
	G = *(*int32)(unsafe.Add(a, _consts[62]))
	if X <= G {
		Y = G
		goto x
	}
	H = G
y:
	if H != 0 {
		goto z
	}
	p = 8
A:
	if p < X {
		H = p
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = p
	Y = p
x:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[63]))
	Z = Fn1423(m, aS, Y*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[63])) = Z
	if Z != 0 {
		goto B
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aU = *(*int32)(unsafe.Add(a, _consts[63]))
	ab = aU + aa*164 + -164
	ac = b + 540
	if ac == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	d = t
	e = s
	c = i
	f = A
	ad = 0
	goto e
B:
	aT = *(*int32)(unsafe.Add(a, _consts[61]))
	aa = aT
	goto j
z:
	p = H << 1
	goto A
C:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = aY + -1
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	bD = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bD
	aZ = 8
	bE = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bE
	bF = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bF
	bG = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bG
	Fn3806(m, b+912, b+520, 145392, 1157552)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	bH = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bI
	Fn2493(m, b+896, b+504)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = C
	aq = 4684236193674559488
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = C
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = C
	Fn1801(m, b+880, b+488, b+472)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bM
	Fn2494(m, b+928, b+456, b+440)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = f
	bN = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bN
	P = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = P
	if 1 < uint64(P+-1) {
		goto D
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+928))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) == 1 {
		goto k
	}
c:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Q
	bU = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bU
	if 1 < uint64(Q+-1) {
		goto E
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+896))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) != 1 {
		goto d
	}
F:
	av = *(*int64)(unsafe.Add(a, uint32(b)+888))
	bs = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(d))) = bs
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(av)
	if uint32(base.I32_wrap_i64(av)) < 3 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	Fn3723(m, l1)
	a = m.M
G:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	bX = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bY
	Fn3806(m, b+672, b+360, 145392, 1157624)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ax
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ay
	az = 4684236743430373376
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ay
	Fn2472(m, b+656, b+344, b+328)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = -4616189618054758400
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = aA
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if bZ != aA {
		goto I
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.F64_gt(bt, float64(-1)) != 0 {
		goto l
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b5
	Fn3806(m, b+864, b+280, 145392, 1157696)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aC
	aD = 4684238117819908096
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aC
	Fn2472(m, b+624, b+264, b+248)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = -4616189618054758400
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = aE
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if b8 != aE {
		goto K
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.F64_gt(bu, float64(-1)) == 0 {
		goto m
	}
	N = float64(145472)
n:
	R = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+864)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = N
	cd = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cd
	bv = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(c)+856)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = R
L:
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	Fn3723(m, l1)
	a = m.M
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bw = *(*float64)(unsafe.Add(a, uint32(d)))
	u = bh
	j = d
	k = e
	l = c
	o = f
	O = bw
	goto g
k:
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = as
	at = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = as
	Fn2471(m, b+704, b+408, b+392)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bT
	goto c
D:
	if P == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	bO = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bP
	a4 = Fn3680(m, b+424)
	a = m.M
	if a4 == 0 {
		goto c
	}
	goto k
d:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = au
	*(*int64)(unsafe.Add(a, uint32(d))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 195
	a7 = 195
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(a7)
	goto H
E:
	if Q == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	bV = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bW
	a6 = Fn3680(m, b+376)
	a = m.M
	if a6 != 0 {
		goto F
	}
	goto d
l:
	bc = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+864)) = uint8(bc)
	aB = 4684237293186187264
	*(*int64)(unsafe.Add(a, uint32(c)+856)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aB
	goto L
I:
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b3
	ba = Fn3800(m, b+312, b+296)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != -1 {
		goto J
	}
	goto l
m:
	N = float64(0)
	goto n
K:
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cc
	bf = Fn3800(m, b+232, b+216)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != -1 {
		goto m
	}
	N = float64(145472)
	goto n
h:
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = q
	co = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cr
	Fn1974(m, b+848, b+136, b+120)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+856))
	af = base.B2i32(cs == 1)
	goto s
i:
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = q
	ct = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cw
	Fn1974(m, l0, b+104, b+88)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto t
u:
	ah = int32(cx)
	m.G0 = b
	ai = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	I = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = b + 540
	ak = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if ak == 0 {
		goto o
	}
	if aj == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(I)))
	if bn == aj {
		goto M
	}
	J = 0
N:
	if J != 0 {
		bA = *(*float64)(unsafe.Add(a, uint32(b)+3064))
		bo = *(*int32)(unsafe.Add(a, uint32(b)+3060))
		bp = *(*int32)(unsafe.Add(a, uint32(b)+3056))
		bq = *(*int32)(unsafe.Add(a, uint32(b)+3052))
		S = J
		D = bp
		E = bq
		F = bo
		K = bA
		T = ai
		goto p
	}
	Fn21(m, I, ai)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	J = ak
	goto N
}
func Fn884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a3, b, a4, a5, e, f, x, a6, y, a7, a8, a9, ba, L, N, O int32
	var z, r, bb, bc, bd, o, s, P, be, bf, bg, Q, R, A, t, bh int32
	var bi, bj, bk, j, bl, S, u, T, bm, bn, bo, bp, bq, br, p, B int32
	var bs, c, U, bt, V, C, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var W, bE, D, X, Y, bF, Z, bG, E, aa, ab, bH, bI, bJ, bK, ac int32
	var k, ad, bL, bM, bN, ae, l, af, bO, bP, ag, ah, ai, F, v, bQ int32
	var bR, bS, q, w, aj, bT, bU, ak, n, al, bV, bW, bX, bY int32
	var d, bZ, b0, b1, b2, am, b3, b4, an, b5, b6, b7, b8, b9, ca, cb int64
	var ao, cc, cd, ce, cf, cg, ch, ci, ap, aq, ar, cj, ck, cl, cm, cn int64
	var co, cp, cq, cr, cs, ct, as, at, au, cu, cv, cw, cx, G, cy, cz int64
	var av, aw, cA, cB, cC, cD, ax, cE, ay, i, az, aA, aB, aC, cF, cG int64
	var cH, cI, cJ, cK, cL, cM, aD, aE, aF, aG, aH, H, aI, aJ, aK, aL int64
	var aM, I, aN, aO, cN, cO, cP, cQ, cR, cS, cT, cU, cV, aP, cW, cX int64
	var cY, cZ, c0, c1, c2, c3, c4, c5, aQ, c6, c7, c8, c9, da, aR, db int64
	var dc, dd, de, df, dg, dh, di, dj, aS, dk, dl, dm, dn, do, dp, dq int64
	var dr, ds, aT int64
	var J, aU, aV, K, aW, aX, dt, du, aY, dv, dw, aZ, a0, dx, dy, dz float64
	var a1, a2, g, h, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL float64
	a3 = m.G0
	b = a3 - 3088
	m.G0 = b
	if 33030144 <= uint32(b+1008) {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a4-(b+1008)) < 131073 {
		goto h
	}
	Fn1427(m, b+1008)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
h:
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + l1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2208)))
	J = *(*float64)(unsafe.Add(a, uint32(f)+2200))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = base.I64_extend_i32_u(x) & 255
	if 1 < uint32((x+-1)&255) {
		goto t
	}
	aU = float64(0)
	if base.F64_gt(J, aU)|base.F64_lt(J, aU) == 1 {
		goto i
	}
j:
	dv = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(f)+2200)) = dv
	as = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+2208)) = uint8(as)
	if uint32(base.I32_wrap_i64(as)) < 3 {
		goto d
	}
	Fn3723(m, l1)
	a = m.M
d:
	at = 4684638889808232448
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = at
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = au
	cu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = au
	Fn387(m, b+3072, l1, b+472, b+456)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(l3))) = cx
	G = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if G != 72 {
		goto u
	}
	dw = *(*float64)(unsafe.Add(a, uint32(l3)))
	bo = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(dw))))
	a0 = base.F64_convert_i32_u(bo)
v:
	if base.F64_gt(a0, float64(0)) != 0 {
		goto k
	}
b:
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
	m.G0 = b + 3088
	return
a:
	return
i:
	aV = base.F64_convert_i32_u(l1)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2224)))
	K = *(*float64)(unsafe.Add(a, uint32(f)+2216))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = base.I64_extend_i32_u(y) & 255
	if 1 < uint32((y+-1)&255) {
		goto w
	}
	aW = float64(0)
	if base.F64_gt(K, aW)|base.F64_lt(K, aW) == 1 {
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = aV
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[3]))))
	A = Q * 12
	t = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	bh = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	if uint32(bh) <= uint32(t) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4]))) = t + R
	bi = *(*int32)(unsafe.Add(a, _consts[6]))
	bj = 72
	*(*uint8)(unsafe.Add(a, uint32(bi+int32(uint32(t)>>4)))) = uint8(bj)
	j = t
y:
	bl = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	u = S + j
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 4
	T = j + 16
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	base.MemoryFill(m, S+T, int32(0), int32(32))
	cq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cr
	Fn3768(m, j, 0, b+488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+j))) = 1
	aY = base.F64_convert_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = aY
	*(*float64)(unsafe.Add(a, uint32(f)+2216)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 72
	bm = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+2224)) = uint8(bm)
	Fn3723(m, l1)
	a = m.M
	cs = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ct
	goto d
t:
	if x&255 == 0 {
		goto j
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b0
	a6 = Fn3680(m, b+696)
	a = m.M
	if a6 == 0 {
		goto j
	}
	goto i
l:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = aV
	am = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2224)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = am
	aX = *(*float64)(unsafe.Add(a, uint32(f)+2216))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = aX
	if am != 72 {
		goto z
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(aX))+12))
	if a8 == 0 {
		goto A
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b4
	Fn3806(m, b+3072, b+600, 88560, 1203920)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	dt = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = dt
	an = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = an
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b9
	Fn2464(m, b+928, b+584, b+568, b+552)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
B:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ci
C:
	co = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cp
	goto d
w:
	if y&255 == 0 {
		goto m
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b2
	a7 = Fn3680(m, b+680)
	a = m.M
	if a7 == 0 {
		goto m
	}
	goto l
z:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ap
	Fn3806(m, b+3072, b+664, 88560, 1676240)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	du = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = du
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ar
	cj = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cn
	Fn2464(m, b+944, b+648, b+632, b+616)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto C
A:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	N = 72
	O = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[3]))))
	z = L * 12
	r = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
	bb = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	if uint32(bb) <= uint32(r) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4]))) = r + O
	bc = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bc+int32(uint32(r)>>4)))) = uint8(N)
	o = r
E:
	s = e + o
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o + 16
	P = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	ca = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cb
	Fn3768(m, o, P, b+536)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(o)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ao
	cc = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ce
	Fn1774(m, b+3072, b+520, b+504)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cg
	goto B
D:
	bd = Fn3696(m, O, N)
	a = m.M
	o = bd
	goto E
x:
	bk = Fn3696(m, R, 72)
	a = m.M
	j = bk
	goto y
e:
	Fn3694(m, 42, 86776)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dx = *(*float64)(unsafe.Add(a, uint32(f)+2504))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = dx
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2512)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ax
	cE = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cE
	p = b + 816
	B = b + 392
	bs = m.G0
	c = bs - 48
	m.G0 = c
	U = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if U == 6 {
		goto F
	}
	if U != 33 {
		goto G
	}
	bt = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	dy = *(*float64)(unsafe.Add(a, uint32(B)))
	C = V + base.I32_trunc_sat_f64_u(dy)
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if bu == bt {
		goto H
	}
	bv = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if bv != 0 {
		goto I
	}
H:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ay
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ay
c:
	aA = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aB
	*(*int64)(unsafe.Add(a, uint32(c))) = aB
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aA
	Fn1891(m, p, c)
	a = m.M
n:
	m.G0 = c + 48
	aC = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(aC+-1) {
		goto J
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+816))
	a2 = float64(0)
	if base.F64_gt(a1, a2)|base.F64_lt(a1, a2) == 1 {
		goto o
	}
	goto e
K:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cD
	bq = Fn3800(m, b+424, b+408)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != -1 {
		goto b
	}
	goto k
u:
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cz
	Fn2465(m, b+3072, b+440)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	av = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = av
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = aZ
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aw
	if av != aw {
		goto K
	}
	a0 = aZ
	goto v
F:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	dz = *(*float64)(unsafe.Add(a, uint32(B)))
	by = *(*int32)(unsafe.Add(a, uint32(bx+base.I32_trunc_sat_f64_u(dz))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[70]))))
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(int32(uint32(bz)>>4) & 1)
	goto n
G:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	goto n
I:
	bw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i = *(*int64)(unsafe.Add(a, uint32(V+bw)))
	if i == 0 {
		az = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = az
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = az
		goto c
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
		goto c
	}
	if i&4398046511104 != 0 {
		Fn3675(m, c+32, i)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto c
o:
	Fn1511(m, b+976, 4)
	a = m.M
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cI
	Fn3806(m, b+960, b+360, 376, 1203992)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cM
	Fn1786(m, b+3072, b+344, b+328)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = -2190227162529792
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = -536561674200144
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = -536561674197560
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aE = aD + -1
	if 3 < uint64(aE) {
		goto f
	}
	switch base.I32_wrap_i64(aE) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto L
	}
	aF = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aF) {
		goto M
	}
	aG = aF
N:
	H = aG
p:
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = H
	h = *(*float64)(unsafe.Add(a, uint32(l5)))
	aI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aJ = aI + -1
	if 3 < uint64(aJ) {
		goto g
	}
	switch base.I32_wrap_i64(aJ) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto O
	}
	aK = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aK) {
		goto P
	}
	aL = aK
Q:
	I = aL
q:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = I
	aN = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aO
	cN = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aO
	Fn2513(m, l4, b+312, b+296, b+280, 5, b+776)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bI != 72 {
		goto R
	}
	dA = *(*float64)(unsafe.Add(a, uint32(l2)))
	bJ = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(dA))+12))
	if bJ == 0 {
		goto S
	}
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cQ
	Fn3806(m, b+3072, b+168, 88560, 1204064)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cR
	dB = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = dB
	cS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cT
	dC = *(*float64)(unsafe.Add(a, uint32(l4)))
	cU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ac = 2
	Fn1511(m, b+880, ac)
	a = m.M
	dD = *(*float64)(unsafe.Add(a, uint32(b)+880))
	k = e + base.I32_trunc_sat_f64_u(dD)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(cU)
	cV = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(cV)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = dC
	dE = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = dE
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	if ad != 0 {
		goto T
	}
	bL = Fn3774(m, 157144)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+760)) = base.F64_convert_i32_u(bL)
	aP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aP
	cW = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cY
	Fn2020(m, b+3072, b+152, 1065680, b+136)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
U:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c1
	Fn2464(m, b+3072, b+120, b+104, b+88)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
J:
	if aC == 0 {
		goto e
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cG
	bA = Fn3680(m, b+376)
	a = m.M
	if bA == 0 {
		goto e
	}
	goto o
f:
	H = aD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto p
L:
	if base.F64_ge(g, float64(0)) == 0 {
		goto V
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto f
	}
V:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto r
	}
	Y = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
W:
	H = base.I64_extend_i32_u(Y) | -2212217395085312
	goto p
M:
	aG = 9221120237041090560
	goto N
r:
	bD = 0
	W = Fn3674(m, bD, 4)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	D = W + bE
	aH = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(D))) = base.F64_lt(g, float64(0))
	if uint64(aH) < 4294967296 {
		goto X
	}
	X = 2
Y:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = X
	Y = W
	goto W
X:
	X = 1
	goto Y
g:
	I = aI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto q
O:
	if base.F64_ge(h, float64(0)) == 0 {
		goto Z
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto g
	}
Z:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto s
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto s
	}
	ab = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
aa:
	I = base.I64_extend_i32_u(ab) | -2212217395085312
	goto q
P:
	aL = 9221120237041090560
	goto Q
s:
	bF = 0
	Z = Fn3674(m, bF, 4)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	E = Z + bG
	aM = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(E))) = base.F64_lt(h, float64(0))
	if uint64(aM) < 4294967296 {
		goto ab
	}
	aa = 2
ac:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aa
	ab = Z
	goto aa
ab:
	aa = 1
	goto ac
R:
	de = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = df
	Fn3806(m, b+3072, b+264, 88560, 1676312)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dg
	dI = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = dI
	dh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = di
	dJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	ak = 2
	Fn1511(m, b+864, ak)
	a = m.M
	dK = *(*float64)(unsafe.Add(a, uint32(b)+864))
	n = e + base.I32_trunc_sat_f64_u(dK)
	dL = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = dL
	dj = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(dj)
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = dJ
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(ak)
	al = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	if al != 0 {
		goto ad
	}
	bV = Fn3774(m, 229304)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+712)) = base.F64_convert_i32_u(bV)
	aS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aS
	dk = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dm
	Fn2020(m, b+3072, b+248, 1204136, b+232)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
ae:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	dr = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dp
	Fn2464(m, b+3072, b+216, b+200, b+184)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto b
S:
	dF = *(*float64)(unsafe.Add(a, uint32(l4)))
	dG = *(*float64)(unsafe.Add(a, uint32(l3)))
	c5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ae = 2
	Fn1511(m, b+912, ae)
	a = m.M
	dH = *(*float64)(unsafe.Add(a, uint32(b)+912))
	l = e + base.I32_trunc_sat_f64_u(dH)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(c5)
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = dG
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = dF
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(ae)
	af = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	if af != 0 {
		goto af
	}
	bO = Fn3774(m, 157176)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+744)) = base.F64_convert_i32_u(bO)
	aQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c8
	Fn2020(m, b+3072, b+72, 1065752, b+56)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
ag:
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	ah = 72
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[3]))))
	F = ag * 12
	v = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
	bQ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[5])))
	if uint32(bQ) <= uint32(v) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4]))) = v + ai
	bR = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bR+int32(uint32(v)>>4)))) = uint8(ah)
	q = v
ai:
	w = e + q
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = q + 16
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = aj
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = da
	Fn3768(m, q, aj, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = base.F64_convert_i32_u(q)
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	dd = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = db
	Fn1774(m, b+3072, b+24, b+8)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
T:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(ad)
	goto U
af:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(af)
	goto ag
ah:
	bS = Fn3696(m, ai, ah)
	a = m.M
	q = bS
	goto ai
ad:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(al)
	goto ae
}
func Fn1180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) {
	a := m.M
	var cc, b, cd, ce, A, d, w, B, cf, c, ag, cg, ah, C, ch, ci int32
	var cj, ck, cl, cm, cn, co, cp, cq, ai, cr, D, aj, ak, cs, al, ct int32
	var E, am, an, cu, ao, cv, F, ap, aq, cw, ar, cx, G, as, at, cy int32
	var au, cz, H, av, aw, cA, ax, cB, I, ay, az, cC, aA, cD, J, aB int32
	var aC, cE, aD, cF, K, aE, aF, cG, aG, cH, L, aH, aI, cI, cJ, aJ int32
	var aK, cK, aL, aM, aN, cL, aO, aP, cM, aQ, aR, aS, cN, aT, aU, cO int32
	var aV, aW, cP, cQ, cR, cS, cT, cU, cV, cW, cX, aX, o, aY, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, c6 int32
	var p, aZ, c7, a0, q, a1, a2, a3, a4, c8, c9, da, db, dc, dd, de int64
	var df, a5, a6, a7, a8, a9, N, ba, bb, bc, bd, be, O, bf, bg, bh int64
	var bi, bj, P, bk, bl, bm, bn, bo, Q, bp, bq, br, bs, bt, R, bu int64
	var bv, bw, bx, by, S, bz, bA, bB, bC, bD, T, bE, bF, bG, bH, bI int64
	var U, bJ, bK, bL, bM, bN, V, bO, bP, dg, dh, W, bQ, bR, bS, di int64
	var dj, dk, dl, dm, dn, do, bT, X, dp, dq, dr, ds, Y, x, y, bU int64
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI int64
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int64
	var dZ, bV, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea int64
	var z, eb, ec, ed, bW, bX, e, f, g, h, i, j, k, l, n, Z float64
	var ee, bY, bZ, v, b0, aa, b1, ef, r, b2, ab, b3, eg, s, b4, ac float64
	var b5, b6, ad, b7, eh, t, b8, ae, b9, ei, u, ca, af, cb, ej, ek float64
	var el, em float64
	cc = m.G0
	b = cc - 2832
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto l
	}
	cd = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cd-(b+784)) < 131073 {
		goto l
	}
	Fn1427(m, b+784)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
l:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	z = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = p
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	d = A + l1
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[74]))))
	eb = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aZ
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c7
	w = b + 672
	B = b + 472
	cf = m.G0
	c = cf - 48
	m.G0 = c
	ag = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if ag == 6 {
		goto I
	}
	if ag != 33 {
		goto J
	}
	cg = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	ec = *(*float64)(unsafe.Add(a, uint32(B)))
	C = ah + base.I32_trunc_sat_f64_u(ec)
	ch = *(*int32)(unsafe.Add(a, uint32(C)))
	if ch == cg {
		goto K
	}
	ci = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if ci != 0 {
		goto L
	}
K:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a0
b:
	a2 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a3
	*(*int64)(unsafe.Add(a, uint32(c))) = a3
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a2
	Fn1891(m, w, c)
	a = m.M
m:
	m.G0 = c + 48
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(a4+-1) {
		goto M
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+672))
	bX = float64(0)
	if base.F64_gt(bW, bX)|base.F64_lt(bW, bX) == 1 {
		goto n
	}
o:
	Fn3694(m, 42, 86776)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
I:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	ck = *(*int32)(unsafe.Add(a, _consts[0]))
	ed = *(*float64)(unsafe.Add(a, uint32(B)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+base.I32_trunc_sat_f64_u(ed))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+uint32(_consts[70]))))
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_u(int32(uint32(cm)>>4) & 1)
	goto m
J:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	goto m
L:
	cj = *(*int32)(unsafe.Add(a, uint32(C)+4))
	q = *(*int64)(unsafe.Add(a, uint32(ah+cj)))
	if q == 0 {
		a1 = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = a1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = a1
		goto b
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
		goto b
	}
	if q&4398046511104 != 0 {
		Fn3675(m, c+32, q)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto b
n:
	Fn1511(m, b+736, 32)
	a = m.M
	da = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = db
	Fn3806(m, b+720, b+440, 376, 1465784)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = df
	Fn1786(m, b+656, b+424, b+408)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a6 = a5 + -1
	if 3 < uint64(a6) {
		goto c
	}
	switch base.I32_wrap_i64(a6) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto N
	}
	a7 = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(a7) {
		goto O
	}
	a8 = a7
P:
	N = a8
p:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = N
	f = *(*float64)(unsafe.Add(a, uint32(l3)))
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bb = ba + -1
	if 3 < uint64(bb) {
		goto d
	}
	switch base.I32_wrap_i64(bb) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto Q
	}
	bc = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bc) {
		goto R
	}
	bd = bc
S:
	O = bd
q:
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = O
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bg = bf + -1
	if 3 < uint64(bg) {
		goto e
	}
	switch base.I32_wrap_i64(bg) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto T
	}
	bh = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bh) {
		goto U
	}
	bi = bh
V:
	P = bi
r:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = P
	h = *(*float64)(unsafe.Add(a, uint32(l8)))
	bk = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	bl = bk + -1
	if 3 < uint64(bl) {
		goto f
	}
	switch base.I32_wrap_i64(bl) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto W
	}
	bm = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(bm) {
		goto X
	}
	bn = bm
Y:
	Q = bn
s:
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = Q
	i = *(*float64)(unsafe.Add(a, uint32(l10)))
	bp = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	bq = bp + -1
	if 3 < uint64(bq) {
		goto g
	}
	switch base.I32_wrap_i64(bq) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto Z
	}
	br = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(br) {
		goto aa
	}
	bs = br
ab:
	R = bs
t:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = R
	j = *(*float64)(unsafe.Add(a, uint32(l11)))
	bu = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	bv = bu + -1
	if 3 < uint64(bv) {
		goto h
	}
	switch base.I32_wrap_i64(bv) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto ac
	}
	bw = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(bw) {
		goto ad
	}
	bx = bw
ae:
	S = bx
u:
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = S
	k = *(*float64)(unsafe.Add(a, uint32(l12)))
	bz = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	bA = bz + -1
	if 3 < uint64(bA) {
		goto i
	}
	switch base.I32_wrap_i64(bA) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto af
	}
	bB = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(bB) {
		goto ag
	}
	bC = bB
ah:
	T = bC
v:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = T
	l = *(*float64)(unsafe.Add(a, uint32(l13)))
	bE = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	bF = bE + -1
	if 3 < uint64(bF) {
		goto j
	}
	switch base.I32_wrap_i64(bF) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto ai
	}
	bG = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(bG) {
		goto aj
	}
	bH = bG
ak:
	U = bH
w:
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = U
	n = *(*float64)(unsafe.Add(a, uint32(l9)))
	bJ = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	bK = bJ + -1
	if 3 < uint64(bK) {
		goto k
	}
	switch base.I32_wrap_i64(bK) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto al
	}
	bL = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(bL) {
		goto am
	}
	bM = bL
an:
	V = bM
x:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = V
	bO = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bP
	dg = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bP
	Fn2513(m, l2, b+392, b+376, b+360, 9, b+584)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	W = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[76]))))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = W
	Z = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*float64)(unsafe.Add(a, uint32(l3))) = Z
	cJ = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if cJ != 2 {
		X = W
		ad = Z
		goto y
	}
	ee = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.I32_trunc_sat_f64_u(ee) != 1 {
		X = W
		ad = Z
		goto y
	}
	bQ = 37
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bQ
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = z
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3344)))
	bY = *(*float64)(unsafe.Add(a, uint32(d)+3336))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bY
	bR = 255
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = base.I64_extend_i32_u(aJ) & bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bS
	di = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = di
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3360)))
	bZ = *(*float64)(unsafe.Add(a, uint32(d)+3352))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = base.I64_extend_i32_u(aK) & bR
	if bS == 1 {
		aL = b + 752
		goto ao
	}
	dj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dk
	Fn1523(m, b+656, b+344)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aL = b + 656
ao:
	v = *(*float64)(unsafe.Add(a, uint32(aL)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto ap
	}
	aN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
aq:
	if aJ&255 == 1 {
		r = bY
		goto ar
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dm
	Fn1523(m, b+568, b+328)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ef = *(*float64)(unsafe.Add(a, uint32(b)+568))
	r = ef
ar:
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto as
	}
	aP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
at:
	if aK&255 == 1 {
		s = bZ
		goto au
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = do
	Fn1523(m, b+552, b+312)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	eg = *(*float64)(unsafe.Add(a, uint32(b)+552))
	s = eg
au:
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto av
	}
	aR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
aw:
	bT = 1
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bT
	b6 = base.F64_convert_i32_s(aP | aN | aR)
	*(*float64)(unsafe.Add(a, uint32(l3))) = b6
	X = bT
	ad = b6
y:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	b7 = *(*float64)(unsafe.Add(a, uint32(d)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = b7
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3376)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = base.I64_extend_i32_u(aS) & 255
	if X == 1 {
		t = ad
		goto ax
	}
	dp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dq
	Fn1523(m, b+656, b+296)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	eh = *(*float64)(unsafe.Add(a, uint32(b)+656))
	t = eh
ax:
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto ay
	}
	aU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
az:
	if aS&255 == 1 {
		u = b7
		goto aA
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ds
	Fn1523(m, b+568, b+280)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	ei = *(*float64)(unsafe.Add(a, uint32(b)+568))
	u = ei
aA:
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto aB
	}
	aW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
aC:
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = Y
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(aW | aU)
	x = 7
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = x
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Y
	bU = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	dt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = du
	Fn1151(m, l7, l1, b+264, b+248, b+232, b+216)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cQ == 0 {
		goto aD
	}
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dy
	Fn1559(m, b+768, b+200, 91560, b+184, 1465856, 1)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if cS == 0 {
		goto aE
	}
	dz = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dC
	Fn1559(m, b+656, b+168, 147208, b+152, 1465928, 1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dE
	Fn290(m, l3, l1)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dG
	Fn1158(m, b+656, b+136)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dK
	Fn1559(m, b+656, b+120, 176192, b+104, 1466000, 1)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dO
	Fn1158(m, b+656, b+88)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dW
	aX = 3
	Fn1511(m, b+704, aX)
	a = m.M
	ej = *(*float64)(unsafe.Add(a, uint32(b)+704))
	o = A + base.I32_trunc_sat_f64_u(ej)
	ek = *(*float64)(unsafe.Add(a, uint32(b)+752))
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = ek
	dX = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(dX)
	el = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = el
	dY = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*uint8)(unsafe.Add(a, uint32(o)+17)) = uint8(dY)
	em = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(o)+40)) = em
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(o)+18)) = uint8(dZ)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[78])))
	if aY != 0 {
		goto aF
	}
	cY = Fn3774(m, 204448)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+488)) = base.F64_convert_i32_u(cY)
	bV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bV
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d2
	Fn2020(m, b+656, b+72, 1079216, b+56)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
aG:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if c0 == 0 {
		goto aH
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d6
	Fn1559(m, b+688, b+40, 149152, b+24, 1466072, 1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d8
	Fn792(m, b+656, b+8)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ea
	m.G0 = b + 2832
	return
M:
	if a4 == 0 {
		goto o
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c9
	cn = Fn3680(m, b+456)
	a = m.M
	if cn == 0 {
		goto o
	}
	goto n
c:
	N = a5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto p
N:
	if base.F64_ge(e, float64(0)) == 0 {
		goto aI
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
aI:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto z
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto z
	}
	ak = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
aJ:
	N = base.I64_extend_i32_u(ak) | -2212217395085312
	goto p
O:
	a8 = 9221120237041090560
	goto P
z:
	cq = 0
	ai = Fn3674(m, cq, 4)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, _consts[0]))
	D = ai + cr
	a9 = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(D))) = base.F64_lt(e, float64(0))
	if uint64(a9) < 4294967296 {
		goto aK
	}
	aj = 2
aL:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aj
	ak = ai
	goto aJ
aK:
	aj = 1
	goto aL
d:
	O = ba<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto q
Q:
	if base.F64_ge(f, float64(0)) == 0 {
		goto aM
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
aM:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto A
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto A
	}
	an = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
aN:
	O = base.I64_extend_i32_u(an) | -2212217395085312
	goto q
R:
	bd = 9221120237041090560
	goto S
A:
	cs = 0
	al = Fn3674(m, cs, 4)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	E = al + ct
	be = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(E))) = base.F64_lt(f, float64(0))
	if uint64(be) < 4294967296 {
		goto aO
	}
	am = 2
aP:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = am
	an = al
	goto aN
aO:
	am = 1
	goto aP
e:
	P = bf<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto r
T:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aQ
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto e
	}
aQ:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto B
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto B
	}
	aq = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
aR:
	P = base.I64_extend_i32_u(aq) | -2212217395085312
	goto r
U:
	bi = 9221120237041090560
	goto V
B:
	cu = 0
	ao = Fn3674(m, cu, 4)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	F = ao + cv
	bj = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(F))) = base.F64_lt(g, float64(0))
	if uint64(bj) < 4294967296 {
		goto aS
	}
	ap = 2
aT:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ap
	aq = ao
	goto aR
aS:
	ap = 1
	goto aT
f:
	Q = bk<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto s
W:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aU
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto f
	}
aU:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto C
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto C
	}
	at = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
aV:
	Q = base.I64_extend_i32_u(at) | -2212217395085312
	goto s
X:
	bn = 9221120237041090560
	goto Y
C:
	cw = 0
	ar = Fn3674(m, cw, 4)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, _consts[0]))
	G = ar + cx
	bo = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(G))) = base.F64_lt(h, float64(0))
	if uint64(bo) < 4294967296 {
		goto aW
	}
	as = 2
aX:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = as
	at = ar
	goto aV
aW:
	as = 1
	goto aX
g:
	R = bp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto t
Z:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aY
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
aY:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto D
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto D
	}
	aw = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
aZ:
	R = base.I64_extend_i32_u(aw) | -2212217395085312
	goto t
aa:
	bs = 9221120237041090560
	goto ab
D:
	cy = 0
	au = Fn3674(m, cy, 4)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, _consts[0]))
	H = au + cz
	bt = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(H))) = base.F64_lt(i, float64(0))
	if uint64(bt) < 4294967296 {
		goto a0
	}
	av = 2
a1:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = av
	aw = au
	goto aZ
a0:
	av = 1
	goto a1
h:
	S = bu<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto u
ac:
	if base.F64_ge(j, float64(0)) == 0 {
		goto a2
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto h
	}
a2:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto E
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto E
	}
	az = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
a3:
	S = base.I64_extend_i32_u(az) | -2212217395085312
	goto u
ad:
	bx = 9221120237041090560
	goto ae
E:
	cA = 0
	ax = Fn3674(m, cA, 4)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	I = ax + cB
	by = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(I))) = base.F64_lt(j, float64(0))
	if uint64(by) < 4294967296 {
		goto a4
	}
	ay = 2
a5:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ay
	az = ax
	goto a3
a4:
	ay = 1
	goto a5
i:
	T = bz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto v
af:
	if base.F64_ge(k, float64(0)) == 0 {
		goto a6
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto i
	}
a6:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto F
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto F
	}
	aC = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
a7:
	T = base.I64_extend_i32_u(aC) | -2212217395085312
	goto v
ag:
	bC = 9221120237041090560
	goto ah
F:
	cC = 0
	aA = Fn3674(m, cC, 4)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, _consts[0]))
	J = aA + cD
	bD = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(J))) = base.F64_lt(k, float64(0))
	if uint64(bD) < 4294967296 {
		goto a8
	}
	aB = 2
a9:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aB
	aC = aA
	goto a7
a8:
	aB = 1
	goto a9
j:
	U = bE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto w
ai:
	if base.F64_ge(l, float64(0)) == 0 {
		goto ba
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto j
	}
ba:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto G
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto G
	}
	aF = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
bb:
	U = base.I64_extend_i32_u(aF) | -2212217395085312
	goto w
aj:
	bH = 9221120237041090560
	goto ak
G:
	cE = 0
	aD = Fn3674(m, cE, 4)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, _consts[0]))
	K = aD + cF
	bI = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(K))) = base.F64_lt(l, float64(0))
	if uint64(bI) < 4294967296 {
		goto bc
	}
	aE = 2
bd:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aE
	aF = aD
	goto bb
bc:
	aE = 1
	goto bd
k:
	V = bJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto x
al:
	if base.F64_ge(n, float64(0)) == 0 {
		goto be
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto k
	}
be:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto H
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto H
	}
	aI = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
bf:
	V = base.I64_extend_i32_u(aI) | -2212217395085312
	goto x
am:
	bM = 9221120237041090560
	goto an
H:
	cG = 0
	aG = Fn3674(m, cG, 4)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, _consts[0]))
	L = aG + cH
	bN = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(L))) = base.F64_lt(n, float64(0))
	if uint64(bN) < 4294967296 {
		goto bg
	}
	aH = 2
bh:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aH
	aI = aG
	goto bf
bg:
	aH = 1
	goto bh
ap:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		aM = 0
		goto bi
	}
	b0 = float64(4.294967296e+09)
	aa = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), b0)), v)
	if base.F64_lt(aa, float64(0)) != 0 {
		goto bj
	}
	b1 = aa
bk:
	aM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b1))
bi:
	aN = aM
	goto aq
bj:
	b1 = base.F64_add(aa, b0)
	goto bk
as:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		aO = 0
		goto bl
	}
	b2 = float64(4.294967296e+09)
	ab = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), b2)), r)
	if base.F64_lt(ab, float64(0)) != 0 {
		goto bm
	}
	b3 = ab
bn:
	aO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b3))
bl:
	aP = aO
	goto at
bm:
	b3 = base.F64_add(ab, b2)
	goto bn
av:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		aQ = 0
		goto bo
	}
	b4 = float64(4.294967296e+09)
	ac = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), b4)), s)
	if base.F64_lt(ac, float64(0)) != 0 {
		goto bp
	}
	b5 = ac
bq:
	aQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b5))
bo:
	aR = aQ
	goto aw
bp:
	b5 = base.F64_add(ac, b4)
	goto bq
ay:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		aT = 0
		goto br
	}
	b8 = float64(4.294967296e+09)
	ae = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), b8)), t)
	if base.F64_lt(ae, float64(0)) != 0 {
		goto bs
	}
	b9 = ae
bt:
	aT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b9))
br:
	aU = aT
	goto az
bs:
	b9 = base.F64_add(ae, b8)
	goto bt
aB:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		aV = 0
		goto bu
	}
	ca = float64(4.294967296e+09)
	af = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), ca)), u)
	if base.F64_lt(af, float64(0)) != 0 {
		goto bv
	}
	cb = af
bw:
	aV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cb))
bu:
	aW = aV
	goto aC
bv:
	cb = base.F64_add(af, ca)
	goto bw
aH:
	Fn3694(m, 42, 85048)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Fn3694(m, 42, 85048)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn3694(m, 42, 85048)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(aY)
	goto aG
}
func Fn1221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, y, c, d, e, z, A, B, C, D, E, f int32
	var g, h int32
	var j, k, l, F, G, H, I, J, K, i, L, N, O, P, Q, n int64
	var R, S, T, o, U, p, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	var af, ag int64
	var ah, ai, q, r, aj, ak, s, t, al float64
	u = m.G0
	b = u - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+192)) < 131073 {
		goto e
	}
	Fn1427(m, b+192)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x != 7 {
		goto b
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(ah) != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y == 0 {
		goto k
	}
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	c = b + 128
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto f
	}
	if d&2147483519 == 67 {
		goto f
	}
	ai = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ai) != 0) != 0 {
		e = c
		goto l
	}
f:
	e = b + 112
l:
	H = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
d:
	m.G0 = b + 2240
	return
a:
	return
b:
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	Fn3806(m, b+176, b+96, 5712, 1202696)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = i
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l3))) = L
	if 1 < uint64(i+-1) {
		goto m
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+176))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto g
	}
c:
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(p+-1) {
		goto n
	}
	s = *(*float64)(unsafe.Add(a, uint32(l3)))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto h
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E == 0 {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto j
	}
	if g&2147483519 == 67 {
		goto j
	}
	al = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(al) != 0) != 0 {
		h = f
		goto q
	}
j:
	h = b
q:
	ad = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
g:
	P = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	Fn3806(m, b+144, b+64, 86328, 1202552)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	R = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	if n != 1 {
		goto r
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.F64_eq(aj, float64(5)) != 0 {
		goto c
	}
r:
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	Fn3806(m, b+144, b+48, 86328, 1202624)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	U = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	if o != 1 {
		goto b
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.F64_ne(ak, float64(27)) != 0 {
		goto b
	}
	goto c
m:
	if i == 0 {
		goto c
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	A = Fn3680(m, b+80)
	a = m.M
	if A == 0 {
		goto c
	}
	goto g
h:
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	goto o
n:
	if p == 0 {
		goto i
	}
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	D = Fn3680(m, b+32)
	a = m.M
	if D == 0 {
		goto i
	}
	goto h
p:
	af = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto d
}
func Fn1299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ap, b, aq, ar, as, s, at, au, av, aw, ax, ay, az, aA, aB, t int32
	var aC, aD, aE, aF, aG, aH, u, e, aI, d, aJ, v, k, aK, aL, w int32
	var aM, aN, aO, x, y, z, l, g, aP, aQ, aR, f, h, A, aS, aT int32
	var aU, B, C, aV, aW, aX, aY, aZ, a0, a1, D, E, F, n, i, a2 int32
	var a3, a4, j, o, a5, a6, a7, a8, a9, ba int32
	var c, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, G, bo int64
	var bp, bq, br, bs, bt, p, bu, bv, bw, H, bx, I, J, by, bz, bA int64
	var bB, K, bC, bD, bE, bF, bG, bH, bI, bJ, bK, L, N, bL, bM, bN int64
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int64
	var b4, O, b5, P, Q, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, R int64
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, S int64
	var cv, cw, T, cx, cy, U, V, q, r, cz, cA, cB, cC, cD, cE, cF int64
	var cG, W, X, cH, cI, cJ, cK, cL, cM, Y, cN, cO, cP, cQ, cR, cS int64
	var cT, cU, cV, cW, cX, Z, aa, cY, cZ, ab, c0, c1, c2, ac, ad, c3 int64
	var c4, ae, af, c5, c6, ag, ah, ai int64
	var aj, ak, c7, al, am, c8, c9, da, db, an, ao float64
	ap = m.G0
	b = ap - 3280
	m.G0 = b
	if 33030144 <= uint32(b+1232) {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aq-(b+1232)) < 131073 {
		goto e
	}
	Fn1427(m, b+1232)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
e:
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
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bc
	Fn3806(m, b+1216, b+912, 209848, 1512656)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+1224))
	if s != 33 {
		goto j
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = be
	Fn1896(m, b+1024, b+896)
	a = m.M
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bg
	at = Fn3786(m, b+880, 26696, 8)
	a = m.M
	ak = base.F64_convert_i32_s(at)
k:
	if base.F64_eq(ak, float64(0)) != 0 {
		goto b
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bi
	Fn3806(m, b+1200, b+864, 209568, 1512728)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	if av != 1 {
		goto l
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bk
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 1
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_add(c7, float64(1))
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bn
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = G
	if base.I32_wrap_i64(G) == 0 {
		goto n
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = br
	Fn1559(m, b+1152, b+832, 209568, b+816, 1512800, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bt
	Fn3806(m, b+1184, b+800, 207832, 1512872)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = p
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bu
	if 1 < uint64(p+-1) {
		goto o
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) != 1 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(l1)
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	C = B + l1
	S = int64(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[79]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = S
	db = *(*float64)(unsafe.Add(a, uint32(C)+uint32(_consts[80])))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = db
	if S != 6 {
		goto p
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cw
	Fn1927(m, b+944, b+304)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(T+-1) {
		goto q
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+944))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) == 1 {
		goto f
	}
g:
	D = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	E = 72
	F = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[3]))))
	n = D * 12
	i = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4])))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[5])))
	if uint32(a2) <= uint32(i) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4]))) = i + F
	a3 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(a3+int32(uint32(i)>>4)))) = uint8(E)
	j = i
s:
	o = B + j
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(j)
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	cR = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cP
	Fn1776(m, b+1008, b+208, b+192, b+176)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cT
t:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cV
u:
	cW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cX
	Fn3806(m, b+1008, b+160, 209848, 1513448)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	cY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cZ
	Fn2475(m, b+1008, b+144, b+128)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ab
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c0
	if base.I32_wrap_i64(ab) != 32 {
		goto v
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c2
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	Fn1899(m, b+1008, b+32, b+16, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
b:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	m.G0 = b + 3280
	return
a:
	return
j:
	if s == 6 {
		goto w
	}
	aj = float64(0)
x:
	ak = aj
	goto k
w:
	aj = float64(1)
	goto x
l:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bm
	Fn1514(m, b+1008, b+848)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto m
y:
	Fn3694(m, 42, 85048)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn3694(m, 42, 85048)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = H
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bx
	if base.I32_wrap_i64(H) == 0 {
		goto y
	}
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = I
	J = 4686441264244064256
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = J
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = I
	Fn2160(m, b+1120, b+768, b+752, 1277624172, 1512944)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bB
	Fn1298(m, b+1104, b+736)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	t = base.I32_wrap_i64(K)
	switch t + -58 {
	case 0, 9:
		goto z
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto h
	default:
	}
	if t != 195 {
		goto h
	}
z:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bF
	Fn1990(m, b+1088, b+720, b+704)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
i:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+1096))
	if aE != 58 {
		goto A
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = L
	N = 4686441264244064256
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = N
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = L
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bO
	Fn1983(m, b+1072, b+624, b+608, 1277624172, b+592, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
B:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bU
	aH = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if aH != 58 {
		goto C
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bW
	u = b + 1008
	e = b + 576
	aI = m.G0
	d = aI - 32
	m.G0 = d
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aJ != 58 {
		k = e
		goto D
	}
	bX = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = b0
	v = d + 16
	Fn3784(m, v, d)
	a = m.M
	k = v
D:
	b1 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(u))) = b2
	m.G0 = d + 32
C:
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b4
	Fn3806(m, b+1008, b+560, 207808, 1513088)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = O
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b5
	if base.I32_wrap_i64(O) != 72 {
		goto E
	}
	aL = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	da = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aM = *(*int32)(unsafe.Add(a, uint32(w+base.I32_trunc_sat_f64_u(da))+12))
	if aM == aL {
		goto F
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = P
	Fn3806(m, b+1056, b+480, 88560, 1513160)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cb
	Fn2464(m, b+1008, b+464, b+448, b+432)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cd
G:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cm
	goto d
o:
	if p == 0 {
		goto c
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bw
	az = Fn3680(m, b+784)
	a = m.M
	if az != 0 {
		goto d
	}
	goto c
h:
	if K != 1 {
		goto H
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if bG == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
		c8 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
		c9 = *(*float64)(unsafe.Add(a, uint32(b)+1104))
		*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_add(c8, c9)
		goto i
	}
H:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bK
	Fn1974(m, b+1088, b+688, b+672)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto i
A:
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bS
	Fn1559(m, b+1072, b+656, 209584, b+640, 1513016, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto B
E:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = co
	Fn3806(m, b+1040, b+544, 88560, 1695392)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cu
	Fn2464(m, b+1104, b+528, b+512, b+496)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto d
F:
	x = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	y = 72
	z = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[3]))))
	l = x * 12
	g = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4])))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[5])))
	if uint32(aP) <= uint32(g) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4]))) = g + z
	aQ = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aQ+int32(uint32(g)>>4)))) = uint8(y)
	f = g
J:
	h = w + f
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f + 16
	A = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cf
	Fn3768(m, f, A, b+416)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(f)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = R
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ci
	Fn1774(m, b+1008, b+400, b+384)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ck
	goto G
I:
	aR = Fn3696(m, z, y)
	a = m.M
	f = aR
	goto J
p:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cG
	Fn3806(m, b+1008, b+368, 86128, 1695464)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = W
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cK
	Fn2464(m, b+1008, b+352, b+336, b+320)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cM
	goto u
f:
	U = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	Fn3806(m, b+1008, b+272, 86128, 1513376)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = q
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cC
	Fn2464(m, b+1008, b+256, b+240, b+224)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cE
	goto t
q:
	if T == 0 {
		goto g
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cy
	aV = Fn3680(m, b+288)
	a = m.M
	if aV == 0 {
		goto g
	}
	goto f
r:
	a4 = Fn3696(m, F, E)
	a = m.M
	j = a4
	goto s
v:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c4
	Fn3806(m, b+1008, b+112, 47120, 1695536)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c6
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	Fn2469(m, b+1008, b+96, b+80, b+64, b+48)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1538(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, bY, bZ, b0, b1, ar, O, as, at, b2, b3, b4, j, b5, b6, b7 int64
	var b8, au, av, b9, ca, P, aw, ax, cb, cc, cd, k, ce, cf, cg, ch int64
	var ay, ci, az, cj, ck, aA, cl, cm, cn, co, cp, Q, aB, aC, cq, cr int64
	var cs, l, ct, cu, cv, cw, aD, aE, cx, aF, cy, cz, aG, aH, aI, cA int64
	var cB, aJ, aK, cC, cD, aL, cE, cF, aM, aN, cG, cH, aO, cI, cJ, cK int64
	var cL, cM, n, aP, cN, aQ, cO, cP, cQ, cR, aR, aS, cS, cT, aT, aU int64
	var cU, b, o, d, cV, aV, cW, cX, cY, cZ, aW, c0, c1, c2, c3, c4 int32
	var aX, c5, e, c6, aY, A, c7, c8, c9, aZ, R, da, db, dc, dd, de int32
	var a0, a1, S, df, dg, dh, di, dj, dk, dl, dm, a2, T, a3, i, B int32
	var U, a4, a5, a6, a7, a8, V, p, W, a9, ba, bb, bc, X, C, q int32
	var bd, be, bf, Y, Z, bg, bh, bi, bj, bk, aa, D, bl, bm, dn, bn int32
	var E, ab, do, bo, ac, bp, bq, r, br, bs, s, bt, f, ad, dp, ae int32
	var t, bu, bv, bw, bx, F, by, dq, dr, bz, bA, u, af, ds, bB, dt int32
	var bC, bD, du, bE, G, dv, ag, ah, H, bF, bG, dw, I, ai, J, dx int32
	var bH, v, bI, bJ, dy, bK, bL, dz, bM, aj, dA, dB, bN, ak, bO, bP int32
	var w, bQ, dC, dD, al, am, an, dE, bR, dF, g, c, dG, dH, dI, h int32
	var bS, dJ, dK, dL, bT, dM, bU, dN, dO, dP, dQ, dR, dS int32
	var dT, ao, dU, K, dV, ap, dW, L, dX, aq, dY, N, bV, bW, dZ, d0 float64
	var bX, x, d1, y, d2 float64
	_ = dJ
	z = 0
	cU = m.G0
	b = cU - 608
	m.G0 = b
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = z
	dT = *(*float64)(unsafe.Add(a, uint32(b)+464))
	o = base.I32_trunc_sat_f64_u(dT)
	if o == 0 {
		goto w
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+472))
	d = base.I32_wrap_i64(ar)
	if d != 33 {
		goto x
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l2)))
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(O) != 7 {
		j = O
		K = ao
		goto j
	}
	if base.I32_trunc_sat_f64_u(ao) == 0 {
		j = O
		K = ao
		goto j
	}
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = as
	at = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = at
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	Fn1765(m, b+576, b+64, b+48)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	dU = *(*float64)(unsafe.Add(a, uint32(b)+576))
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	j = b4
	K = dU
j:
	aV = base.I32_wrap_i64(j)
	if aV != 5 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = K
k:
	au = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = av
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ca
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	Fn1781(m, b+592, b+16, b)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	dV = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_ne(dV, float64(0)) != 0 {
		goto b
	}
	Fn3694(m, 42, 64424)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn3694(m, 42, 3400)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	m.G0 = b + 608
	return
l:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cM
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if a2 == 5 {
		s = 0
		goto m
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	T = base.I32_trunc_sat_f64_u(d0)
	a3 = 2147483647
	if uint32(T) < uint32(a3) {
		goto A
	}
	i = a3
B:
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*int32)(unsafe.Add(a, uint32(B+T)))
	if a2 != 67 {
		goto C
	}
	a4 = 1
	a5 = U << (uint(a4) % 32)
	if a4 <= a5 {
		goto D
	}
	r = 374761393
f:
	br = (int32(uint32(r)>>15) ^ r) * -2048144777
	bs = (int32(uint32(br)>>13) ^ br) * -1028477379
	s = int32(uint32(bs)>>16) ^ bs
m:
	bX = *(*float64)(unsafe.Add(a, uint32(b)+544))
	bt = base.I32_trunc_sat_f64_u(bX)
	if bt == 0 {
		goto b
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+536))
	x = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bX
	cN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cN
	Fn1533(m, b+592, b+192)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = f + bt
	dp = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = dp * 20
	t = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	bu = ae + t
	if base.I32_wrap_i64(n) != 5 {
		goto E
	}
	if ae < 1 {
		goto b
	}
	bv = base.I32_trunc_sat_f64_u(x)
	bw = 2147483647
	if uint32(bv) < uint32(bw) {
		goto F
	}
	bx = bw
G:
	F = t
H:
	by = f + F
	dq = *(*int32)(unsafe.Add(a, uint32(by+4)))
	if dq != bx {
		goto I
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(by+18))))
	if dr&255 == 5 {
		g = F
		goto d
	}
I:
	bz = F + 20
	if bz < bu {
		F = bz
		goto H
	}
	goto b
c:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cH
	Fn1767(m, b+592, b+208)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aO
	cI = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cI
	if base.I32_wrap_i64(aO) != 7 {
		goto b
	}
	goto l
g:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bV = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+o)))
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cz
	S = Fn1676(m, b+448)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if S == -1 {
		goto J
	}
	if S < a1 {
		goto K
	}
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aG
e:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if dk != 0 {
		goto L
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(dZ) == 0 {
		goto c
	}
L:
	Fn3694(m, 42, 3400)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn3694(m, 42, 3320)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if 11 < uint32(d+-80) {
		goto M
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l2)))
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(P) != 7 {
		k = P
		L = ap
		goto n
	}
	if base.I32_trunc_sat_f64_u(ap) == 0 {
		k = P
		L = ap
		goto n
	}
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aw
	ax = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ax
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aw
	Fn1765(m, b+576, b+272, b+256)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	dW = *(*float64)(unsafe.Add(a, uint32(b)+576))
	cd = *(*int64)(unsafe.Add(a, uint32(b)+584))
	k = cd
	L = dW
n:
	aW = base.I32_wrap_i64(k)
	if aW != 5 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = L
o:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ay
	ci = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ci
	if ay&4294967167 == 67 {
		goto O
	}
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = az
P:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aA
	cl = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cl
	if base.I32_wrap_i64(aA) != 1 {
		goto c
	}
	cm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cp
	Fn1692(m, b+592, b+96, b+80)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	dX = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_eq(dX, float64(0)) != 0 {
		goto b
	}
	Fn3694(m, 42, 3360)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
y:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = K
	if aV&-129 == 67 {
		b5 = *(*int64)(unsafe.Add(a, uint32(b)+600))
		*(*int64)(unsafe.Add(a, uint32(b)+584)) = b5
		b6 = *(*int64)(unsafe.Add(a, uint32(b)+592))
		*(*int64)(unsafe.Add(a, uint32(b)+576)) = b6
		goto k
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b8
	Fn1506(m, b+576, b+32)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto k
M:
	if 66 < d {
		goto Q
	}
	if d == 7 {
		goto l
	}
	if d != 36 {
		goto c
	}
	goto g
N:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = L
	if aW&-129 == 67 {
		ce = *(*int64)(unsafe.Add(a, uint32(b)+600))
		*(*int64)(unsafe.Add(a, uint32(b)+584)) = ce
		cf = *(*int64)(unsafe.Add(a, uint32(b)+592))
		*(*int64)(unsafe.Add(a, uint32(b)+576)) = cf
		goto o
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ch
	Fn1506(m, b+576, b+240)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto o
O:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ck
	Fn1992(m, b+592, b+224)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto P
Q:
	switch d + -67 {
	case 0:
		goto g
	case 1, 2, 3, 4:
		goto c
	case 5:
		goto R
	default:
	}
	if d == 195 {
		goto g
	}
	goto c
R:
	aq = *(*float64)(unsafe.Add(a, uint32(l2)))
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(Q) != 7 {
		l = Q
		N = aq
		goto p
	}
	if base.I32_trunc_sat_f64_u(aq) == 0 {
		l = Q
		N = aq
		goto p
	}
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aB
	aC = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aC
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aB
	Fn1765(m, b+576, b+336, b+320)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	dY = *(*float64)(unsafe.Add(a, uint32(b)+576))
	cs = *(*int64)(unsafe.Add(a, uint32(b)+584))
	l = cs
	N = dY
p:
	aX = base.I32_wrap_i64(l)
	if aX != 5 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = N
q:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aD
	e = Fn1676(m, b+288)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if e == -1 {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	A = aY + o
	c7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(c7) <= uint32(e) {
		goto h
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(c8) <= uint32(e) {
		goto h
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cx = *(*int64)(unsafe.Add(a, uint32(aY+c9+e<<3)))
	if cx == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	R = aZ + o
	da = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(da) <= uint32(e) {
		goto r
	}
	db = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(db) <= uint32(e) {
		goto r
	}
	dc = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int64)(unsafe.Add(a, uint32(aZ+dc+e<<3))) = 0
r:
	goto b
S:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = N
	if aX&-129 == 67 {
		ct = *(*int64)(unsafe.Add(a, uint32(b)+600))
		*(*int64)(unsafe.Add(a, uint32(b)+584)) = ct
		cu = *(*int64)(unsafe.Add(a, uint32(b)+592))
		*(*int64)(unsafe.Add(a, uint32(b)+576)) = cu
		goto q
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cw
	Fn1506(m, b+576, b+304)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto q
h:
	dd = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if dd != 0 {
		goto c
	}
	goto b
J:
	if base.I32_wrap_i64(aF) != 195 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bV
	di = *(*int32)(unsafe.Add(a, uint32(a0+base.I32_trunc_sat_f64_u(bV))))
	if di != 6 {
		goto i
	}
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aL
	cE = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cF
	aM = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aL
	dj = Fn3787(m, b+368, b+352)
	a = m.M
	if dj == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_s(a1)
	goto e
K:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(o)
	bW = base.F64_convert_i32_s(S)
	if ar&4294967295 != 195 {
		goto T
	}
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bW
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aH
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aI
	cA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aI
	cB = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cB
	Fn1679(m, b+496, b+400, b+384)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto e
T:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bW
	aJ = 67
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aJ
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aK
	cC = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aK
	cD = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cD
	Fn1679(m, b+496, b+432, b+416)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto e
i:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aN
	goto e
A:
	i = T
	goto B
C:
	aa = i + U
	if U < 4 {
		E = i
		ab = 374761393
		goto U
	}
	D = i
	bl = 374761393
V:
	bm = D + 4
	dn = *(*int32)(unsafe.Add(a, uint32(B+4+D)))
	bn = base.I32_rotl(dn*-1028477379+bl, int32(17)) * 668265263
	if D+8 <= aa {
		D = bm
		bl = bn
		goto V
	}
	E = bm
	ab = bn
U:
	if aa == E {
		ac = ab
		goto W
	}
	do = *(*int32)(unsafe.Add(a, uint32(B+E)+4))
	bo = -1
	ac = base.I32_rotl(do&int32(int64(bo<<(uint((aa-E)<<3)%32))^int64(bo))*-1028477379+ab, int32(17)) * 668265263
W:
	bp = (int32(uint32(ac)>>15) ^ ac) * -2048144777
	bq = (int32(uint32(bp)>>13) ^ bp) * -1028477379
	s = int32(uint32(bq)>>16) ^ bq
	goto m
D:
	a6 = a5 + i
	a7 = 0
	a8 = a7
	V = a7
	p = i + 2
	W = 374761393
X:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(B+p+2))))
	ba = int32(int64(a9&255<<(uint(V)%32)) | int64(a8))
	bb = V + 8
	if bb != 32 {
		X = ba
		C = bb
		q = W
		goto Y
	}
	bc = 0
	X = bc
	C = bc
	q = base.I32_rotl(ba*-1028477379+W, int32(17)) * 668265263
Y:
	bd = int32(uint32(a9) >> 8)
	if bd == 0 {
		Y = X
		Z = C
		goto Z
	}
	be = int32(int64(bd<<(uint(C)%32)) | int64(X))
	bf = C + 8
	if bf == 32 {
		goto aa
	}
	Y = be
	Z = bf
Z:
	if a6 <= p {
		goto ab
	}
	bi = Y
	bj = Z
	bk = q
ac:
	a8 = bi
	V = bj
	p = p + 2
	W = bk
	goto X
ab:
	if Z == 0 {
		r = q
		goto f
	}
	r = base.I32_rotl(Y*-1028477379+q, int32(17)) * 668265263
	goto f
aa:
	bg = base.I32_rotl(be*-1028477379+q, int32(17)) * 668265263
	bh = 0
	if p < a6 {
		bi = bh
		bj = bh
		bk = bg
		goto ac
	}
	r = bg
	goto f
d:
	if g == 0 {
		goto b
	}
	c = f + g
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if dG&2 == 0 {
		goto z
	}
	dH = 0
	dI = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = dI + 1
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	h = f + base.I32_trunc_sat_f64_u(d2)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bS&16 == dH {
		bT = bS
		goto ad
	}
	dJ = 0
	dK = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = dK + 1
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	bT = dL
ad:
	if bT&8 != 0 {
		goto s
	}
	dM = *(*int32)(unsafe.Add(a, uint32(h)))
	bU = dM + -1
	dN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if g != bU*20+dN {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+15)) = 0
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(c))) = aT
	*(*int32)(unsafe.Add(a, uint32(h))) = bU
	goto b
E:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if bA&8 != 0 {
		goto ae
	}
	if ae < 1 {
		goto b
	}
	u = t
af:
	af = f + u
	ds = *(*int32)(unsafe.Add(a, uint32(af)))
	if ds != s {
		goto ag
	}
	bB = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if bB == base.I32_trunc_sat_f64_u(x) {
		g = u
		goto d
	}
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(af+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_s(bB)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aQ
	cO = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cP
	dt = Fn3787(m, b+128, b+112)
	a = m.M
	if dt != 0 {
		g = u
		goto d
	}
ag:
	bC = u + 20
	if bC < bu {
		u = bC
		goto af
	}
	goto b
F:
	bx = bv
	goto G
ae:
	if bA&32 == 0 {
		goto ah
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cR
	bD = b + 592
	du = 0
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	d1 = *(*float64)(unsafe.Add(a, uint32(b+176)))
	G = bE + base.I32_trunc_sat_f64_u(d1)
	dv = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ag = bE + dv
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+19)))
	H = ah & 31
	bF = *(*int32)(unsafe.Add(a, uint32(G)))
	bG = int32(1) << (uint(ah) % 32)
	if bG < 16 {
		I = du
		goto t
	}
	if 15 < uint32(H) {
		goto ai
	}
	y = base.F64_convert_i32_u(int32(5) << (uint(H) % 32))
aj:
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto u
	}
	I = base.I32_trunc_sat_f64_s(y)
t:
	ai = int32(int64(ag) + int64(int32(20)<<(uint(ah)%32)))
	if I == 0 {
		goto ak
	}
	base.MemoryFill(m, ai, int32(0), I)
ak:
	if bF < 1 {
		goto al
	}
	J = 0
am:
	dx = *(*int32)(unsafe.Add(a, uint32(ag+J*20)))
	bH = dx
an:
	v = bH & int32(int64(int32(2)<<(uint(H)%32))+int64(int32(-1)))
	if bG < 32769 {
		goto ao
	}
	bI = 2
	bJ = ai + int32(uint32(v)>>(uint(bI)%32))*20 + v<<(uint(bI)%32)&12
	dy = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if dy != 0 {
		goto v
	}
	bK = J + 1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bK
	aj = bK
ap:
	if aj != bF {
		J = aj
		goto am
	}
al:
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(bD))) = aR
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = aR
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	dB = dA & 223
	*(*uint8)(unsafe.Add(a, uint32(G)+4)) = uint8(dB)
ah:
	bN = f + t
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+19)))
	bO = int32(int64(bN) + int64(int32(20)<<(uint(ak)%32)))
	bP = s
aq:
	w = bP & int32(int64(int32(2)<<(uint(ak)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ak)%32) < 32769 {
		goto ar
	}
	bQ = 2
	dC = *(*int32)(unsafe.Add(a, uint32(bO+int32(uint32(w)>>(uint(bQ)%32))*20+w<<(uint(bQ)%32)&12)))
	al = dC
as:
	if al == 0 {
		goto b
	}
	am = t + -20 + al*20
	an = f + am
	dE = *(*int32)(unsafe.Add(a, uint32(an)))
	if dE != s {
		goto at
	}
	bR = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if bR == base.I32_trunc_sat_f64_u(x) {
		g = am
		goto d
	}
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(an)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_s(bR)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aS
	cS = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cT
	dF = Fn3787(m, b+160, b+144)
	a = m.M
	if dF != 0 {
		g = am
		goto d
	}
at:
	bP = w + 1
	goto aq
u:
	dw = Fn3683(m, y)
	a = m.M
	I = dw
	goto t
ai:
	y = base.F64_convert_i32_s(int32(10) << (uint(H) % 32))
	goto aj
au:
	bM = J + 1
	*(*uint16)(unsafe.Add(a, uint32(bL))) = uint16(bM)
	aj = bM
	goto ap
v:
	bH = v + 1
	goto an
ao:
	bL = ai + v>>3*20 + v<<1&14
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(bL))))
	if dz == 0 {
		goto au
	}
	goto v
ar:
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(bO+w>>3*20+w<<1&14))))
	al = dD
	goto as
s:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(c))) = aU
	dO = 5
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(dO)
	dP = 16
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(dP)
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	dR = dQ | 128
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(dR)
	goto b
}
func Fn2019(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aZ, a0, b, c, e, a1, a2, a3, K, a4, L, a5, a6, a7, N, O int32
	var P, E, u, a8, a9, ba, bb, v, bc, Q, w, R, bd, S, T, U int32
	var F, x, be, bf, bg, y, f, bh, bi, V, W, X, Y, bj, bk, bl int32
	var bm, bn, Z, bo, bp, bq, aa, ab, ac, ad, ae, G, z, br, bs, bt int32
	var A, H, af, ag, ah, bu, ai, t, bv, I, aj, i, bw, ak, r, bx int32
	var by, bz, al, bA, am, s, bB, bC, bD, an, bE, bF, bG, bH, bI, ao int32
	var J, bJ, B, bK, bL, bM, ap, bN int32
	var d, bO, bP, aq, j, ar, as, bQ, bR, bS, at, bT, au, k, av, aw int64
	var ax, ay, az, aA, g, aB, bU, bV, bW, bX, bY, bZ, aC, aD, aE, b0 int64
	var b1, aF, aG, b2, b3, b4, b5, aH, l, aI, aJ, b6, aK, n, aL, b7 int64
	var b8, aM, C, b9, o, aN, ca, cb, cc, aO, cd, ce, cf, p, aP, cg int64
	var ch, ci, aQ, cj, ck, cl, cm, cn, aR, co, cp, cq, aS, cr, cs, ct int64
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int64
	var cK, cL, cM, aT, q, aU, aV, aW, D, cN, cO, aX int64
	var cP, cQ, cR, cS, cT, cU, cV, cW, h, aY float64
	_ = bw
	aZ = 0
	d = 0
	a0 = m.G0
	b = a0 - 848
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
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
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bP
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cP = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = c + base.I32_trunc_sat_f64_u(cP)
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a1 == aZ {
		goto q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a2 != 0 {
		goto r
	}
q:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aq
b:
	as = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = as
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bQ
	if as == 1 {
		L = b + 816
		goto s
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bS
	Fn1523(m, b+688, b+480)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	L = b + 688
s:
	cQ = *(*float64)(unsafe.Add(a, uint32(L)))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_add(cQ, float64(-1))
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = at
	bT = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bT
	cR = *(*float64)(unsafe.Add(a, uint32(b)+832))
	Fn3771(m, base.I32_trunc_sat_f64_u(cR), 0, b+464)
	a = m.M
	cS = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_ne(cS, float64(0)) != 0 {
		goto t
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(a5) < 2 {
		goto u
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 < uint32(a6) {
		goto v
	}
u:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = au
c:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aw
	if l2 != 3 {
		goto w
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[3]))))
	E = O * 12
	u = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4])))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[5])))
	if uint32(a8) <= uint32(u) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4]))) = u + P
	a9 = *(*int32)(unsafe.Add(a, _consts[6]))
	ba = 72
	*(*uint8)(unsafe.Add(a, uint32(a9+int32(uint32(u)>>4)))) = uint8(ba)
	v = u
y:
	bc = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	w = Q + v
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 4
	R = v + 16
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	base.MemoryFill(m, Q+R, int32(0), int32(32))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(v)
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ay
	az = 4679800214012297216
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = az
	aA = 6
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aA
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = g
	aB = 7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	bU = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	Fn1505(m, b+768, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bY
	S = 7
	T = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[3]))))
	F = T * 12
	x = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
	be = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[5])))
	if uint32(be) <= uint32(x) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4]))) = x + U
	bf = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bf+int32(uint32(x)>>4)))) = uint8(S)
	y = x
A:
	f = c + y
	*(*int64)(unsafe.Add(a, uint32(f))) = 281474976972804
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(y)
	bh = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bh)
	bi = 514
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(bi)
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(bZ)
	V = y + 16
	W = 2147483647
	if uint32(V) < uint32(W) {
		goto B
	}
	X = W
C:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = X
	aC = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aC
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aC
	cT = *(*float64)(unsafe.Add(a, uint32(b)+816))
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = cT
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	if Y != 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))) = -536561674351536
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))) = -536561674351552
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[87]))) = -536561674351584
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))) = -536561674351640
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89]))) = 4
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[90]))) = 4507138680422404
	aD = 4697257881681002496
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aD
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b1
	Fn2020(m, b+688, b+112, 1049312, b+96)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
E:
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aF
	aG = 4676633070768488448
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aG
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b5
	Fn1778(m, b+688, b+80, b+64, b+48)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	B = b + 768
k:
	cL = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cM
F:
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(bK) < 3 {
		goto G
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 2 < uint32(bL) {
		goto H
	}
G:
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aT
d:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aW
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	cN = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cO
	Fn2464(m, b+688, b+32, b+16, b)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
t:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
	m.G0 = b + 848
	return
r:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = *(*int64)(unsafe.Add(a, uint32(c+a3)))
	if j == 0 {
		ar = 0
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = ar
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = ar
		goto b
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = j
		goto b
	}
	if j&4398046511104 != 0 {
		K = b + 688
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto b
a:
	return
v:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+a7)+8))
	if k == 0 {
		av = 0
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = av
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = av
		goto c
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = k
		goto c
	}
	if k&4398046511104 != 0 {
		N = b + 688
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto c
w:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(bl) < 4 {
		goto I
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 3 < uint32(bm) {
		goto J
	}
I:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aH
e:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aJ
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b6
	if base.I32_wrap_i64(aJ) != 0 {
		goto K
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.I32_trunc_sat_f64_u(cU) == 0 {
		goto F
	}
K:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(bo) < 4 {
		goto L
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 3 < uint32(bp) {
		goto M
	}
L:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aK
f:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 72
	cV = *(*float64)(unsafe.Add(a, uint32(b)+816))
	ab = base.I32_trunc_sat_f64_u(cV)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(ab)
	ac = 7
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1)+uint32(_consts[3]))))
	G = ad * 12
	z = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4])))
	br = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[5])))
	if uint32(br) <= uint32(z) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4]))) = z + ae
	bs = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bs+int32(uint32(z)>>4)))) = uint8(ac)
	A = z
O:
	H = c + A
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(H))) = 281474976972800
	af = A + 16
	ag = 2147483647
	if uint32(af) < uint32(ag) {
		goto P
	}
	ah = ag
Q:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(A)
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aM
	C = 7
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = C
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aM
	Fn1786(m, b+688, b+448, b+432)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ai = b + 736
	t = c + ab
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	if bv == 0 {
		B = ai
		goto k
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+784))
	I = c + base.I32_trunc_sat_f64_u(cW)
	aj = *(*int32)(unsafe.Add(a, uint32(b)+792))
	i = 0
	h = float64(0)
R:
	bw = base.B2i32(-1 < i)
	if -1 < i {
		r = i
		goto S
	}
	if base.F64_gt(h, float64(0)) != 0 {
		goto T
	}
	ak = 0
U:
	r = ak
S:
	if 2147483646 < uint32(r) {
		goto l
	}
	if base.F64_ne(h, base.F64_convert_i32_u(r)) != 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(bx) <= uint32(r) {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(by) <= uint32(r) {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(t)+4))
	o = *(*int64)(unsafe.Add(a, uint32(c+bz+r<<3)))
	if o == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(o) {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = o
i:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ce
W:
	cf = int64(*(*uint32)(unsafe.Add(a, uint32(b)+808)))
	switch aj + -67 {
	case 0:
		goto m
	case 1, 2, 3, 4:
		goto X
	case 5:
		goto Y
	default:
	}
	if aj == 195 {
		goto m
	}
X:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = h
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aQ
	cj = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aQ
	cl = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cl
	Fn1759(m, b+688, b+320, b+304)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cn
n:
	if cf != 1 {
		goto Z
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cA
	Fn1764(m, b+688, b+240, b+224, b+208)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cC
aa:
	ao = i + 1
	if ao < i {
		goto ab
	}
	J = ao
ac:
	aY = base.F64_convert_i32_s(J)
	bJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(aY, base.F64_convert_i32_u(bJ)) != 0 {
		i = J
		h = aY
		goto R
	}
	B = ai
	goto k
x:
	bb = Fn3696(m, P, 72)
	a = m.M
	v = bb
	goto y
z:
	bg = Fn3696(m, U, S)
	a = m.M
	y = bg
	goto A
B:
	X = V
	goto C
D:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(Y)
	goto E
J:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+bn)+24))
	if l == 0 {
		aI = 0
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = aI
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = aI
		goto e
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = l
		goto e
	}
	if l&4398046511104 != 0 {
		Z = b + 688
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto e
M:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = *(*int64)(unsafe.Add(a, uint32(c+bq)+24))
	if n == 0 {
		aL = 0
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = aL
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = aL
		goto f
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = n
		goto f
	}
	if n&4398046511104 != 0 {
		aa = b + 688
		*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto f
N:
	bt = Fn3696(m, ae, ac)
	a = m.M
	A = bt
	goto O
P:
	ah = af
	goto Q
T:
	ak = -1
	goto U
h:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aO
	goto i
l:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = h
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aN
	ca = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aN
	cc = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cc
	Fn1759(m, b+800, b+416, b+400)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto W
V:
	if o&4398046511104 != 0 {
		al = b + 688
		*(*int64)(unsafe.Add(a, uint32(al)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto i
o:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cu
	goto n
g:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cs
	goto o
j:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aS
	goto g
m:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = h
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aR
	co = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aR
	cq = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cq
	Fn1679(m, b+720, b+384, b+368)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto n
Y:
	if -1 < i {
		s = i
		goto ad
	}
	if base.F64_gt(h, float64(0)) != 0 {
		goto ae
	}
	am = 0
af:
	s = am
ad:
	if 2147483646 < uint32(s) {
		goto p
	}
	if base.F64_ne(h, base.F64_convert_i32_u(s)) != 0 {
		goto p
	}
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(bB) <= uint32(s) {
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(bC) <= uint32(s) {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	p = *(*int64)(unsafe.Add(a, uint32(c+bD+s<<3)))
	if p == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(p) {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = p
	goto g
ae:
	am = -1
	goto af
p:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = h
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aP
	cg = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aP
	ci = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ci
	Fn1759(m, b+704, b+352, b+336)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto o
ag:
	if p&4398046511104 != 0 {
		an = b + 688
		*(*int64)(unsafe.Add(a, uint32(an)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto g
Z:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cI
	Fn1764(m, b+688, b+288, b+272, b+256)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cK
	goto aa
ab:
	J = 2147483647
	goto ac
H:
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = *(*int64)(unsafe.Add(a, uint32(c+bM)+16))
	if q == 0 {
		aU = 0
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = aU
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = aU
		goto d
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = q
		goto d
	}
	if q&4398046511104 != 0 {
		ap = b + 688
		*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto d
}
func Fn2263(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aB, b, H, aC, aD, I, J, B, t, aE, aF, aG, aH, r, aI, K int32
	var u, L, aJ, g, s, N, O, aK, aL, aM, aN, aO, aP, aQ, C, h int32
	var aR, P, i, aS, aT, aU, Q, aV, aW, R, j, aX, aY, aZ, S, a0 int32
	var a1, T, U, a2, v, V, w, a3, a4, a5, a6, a7, W, k, a8, a9 int32
	var ba, X, bb, bc, bd, be, bf, bg, Y, Z, D, x, bh, bi, bj, bk int32
	var l, aa, bl, y, bm, bn, bo, bp, bq, br int32
	var c, bs, bt, ab, ac, bu, bv, bw, bx, by, bz, bA, bB, ad, ae, af int64
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, ag, ah, ai, bL, bM, bN, bO int64
	var bP, n, bQ, bR, bS, bT, aj, ak, bU, al, bV, bW, bX, bY, bZ, o int64
	var b0, b1, b2, b3, b4, b5, am, an, b6, ao, b7, b8, b9, ca, cb, ap int64
	var aq, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, p, cp int64
	var E, ar, cq, cr, F, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC int64
	var cD, cE, cF, cG, cH, as, at, cI, cJ, au, cK, cL, cM, cN, cO, cP int64
	var av, cQ, cR, cS, cT, cU, cV, cW, cX, aw, cY, cZ, c0, c1, c2, c3 int64
	var c4, c5 int64
	var d, ax, z, c6, f, q, ay, az, A, c7, e, c8, c9, aA, da, G float64
	var db, dc float64
	_ = a3
	aB = m.G0
	b = aB - 4976
	m.G0 = b
	H = 33030144
	if uint32(H) <= uint32(b+848) {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aC-(b+848)) < 131073 {
		goto j
	}
	Fn1427(m, b+848)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
j:
	c = 0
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
	I = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[3]))))
	B = I * 12
	t = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4])))
	aE = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[5])))
	if uint32(aE) <= uint32(t) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4]))) = t + J
	aF = *(*int32)(unsafe.Add(a, _consts[6]))
	aG = 72
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(t)>>4)))) = uint8(aG)
	r = t
z:
	aI = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	u = K + r
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 4
	L = r + 16
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	base.MemoryFill(m, K+L, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(r)
	aJ = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(r+g))) = aJ
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = s & -129
	O = 67
	d = float64(0)
A:
	if s == 72 {
		goto B
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bt
	Fn2465(m, b+2928, b+640)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = ax
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ac
	if ab != ac {
		goto C
	}
	if base.F64_lt(d, ax) != 0 {
		goto k
	}
l:
	m.G0 = b + 4976
	return
a:
	return
y:
	aH = Fn3696(m, J, 72)
	a = m.M
	r = aH
	goto z
b:
	ay = *(*float64)(unsafe.Add(a, uint32(b)+800))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+840))
	az = *(*float64)(unsafe.Add(a, uint32(b)+832))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if aq != 1 {
		goto D
	}
	v = base.B2i32(ap == 1) & base.F64_eq(ay, az)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(v)
	if v == 0 {
		A = q
		goto n
	}
	A = base.F64_add(q, float64(1))
n:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = A
	c7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	V = base.I32_trunc_sat_f64_u(c7)
	w = g + V
	e = A
E:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = e
	a3 = base.B2i32(s != 72)
	if s != 72 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(a4)
G:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if ck != 1 {
		goto H
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_lt(e, c8) != 0 {
		goto o
	}
d:
	cK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cL
	bg = 3
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[3]))))
	D = Y * 12
	x = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4])))
	bh = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[5])))
	if uint32(bh) <= uint32(x) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4]))) = x + Z
	bi = *(*int32)(unsafe.Add(a, _consts[6]))
	bj = 72
	*(*uint8)(unsafe.Add(a, uint32(bi+int32(uint32(x)>>4)))) = uint8(bj)
	l = x
J:
	aa = 0
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	y = bl + l
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l + 16
	*(*int32)(unsafe.Add(a, uint32(y))) = aa
	cM = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cN
	Fn3768(m, l, 0, b+144)
	a = m.M
	cO = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cP
	Fn3768(m, l, 1, b+128)
	a = m.M
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = av
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = e
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	Fn2467(m, b+656, b+112, b+96, b+80)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cW
	Fn3771(m, l, 2, b+64)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(l)
	dc = *(*float64)(unsafe.Add(a, uint32(l0)))
	cX = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if uint32(H) <= uint32(b+2928) {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bn-(b+2928)) < 131073 {
		goto p
	}
	Fn1427(m, b+2928)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
p:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = aw
	if cX != 72 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 1
	bp = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(dc))))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(bp)
q:
	c0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c5
	Fn2466(m, b+2896, b+32, b+16, b)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	d = e
	goto A
L:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = d
	if base.F64_gt(d, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto r
	}
	i = base.I32_trunc_sat_f64_u(d)
M:
	if 2147483646 < uint32(i) {
		goto s
	}
	if base.F64_ne(d, base.F64_convert_i32_u(i)) != 0 {
		goto s
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(aS) <= uint32(i) {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(aT) <= uint32(i) {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	n = *(*int64)(unsafe.Add(a, uint32(g+aU+i<<3)))
	if n == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(n) {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = n
f:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ak
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bU
	if base.I32_wrap_i64(ak) != 0 {
		goto O
	}
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(C)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = al
	bV = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bV
	Fn2157(m, b+784, b+432, i)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
O:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bX
P:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	f = base.F64_add(d, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = f
	if base.F64_gt(f, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto t
	}
	j = base.I32_trunc_sat_f64_u(f)
Q:
	if 2147483646 < uint32(j) {
		goto u
	}
	if base.F64_ne(f, base.F64_convert_i32_u(j)) != 0 {
		goto u
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(aX) <= uint32(j) {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(aY) <= uint32(j) {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	o = *(*int64)(unsafe.Add(a, uint32(g+aZ+j<<3)))
	if o == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(o) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = o
h:
	an = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = an
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b6
	if base.I32_wrap_i64(an) != 0 {
		goto S
	}
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(C)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ao
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b7
	Fn2157(m, b+2928, b+384, j)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b9
S:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cb
	q = f
	goto b
B:
	c6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	C = base.I32_trunc_sat_f64_u(c6)
	h = g + C
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(d, base.F64_convert_i32_u(aR)) != 0 {
		goto L
	}
	goto l
k:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = d
	z = base.F64_add(d, float64(1))
	if base.B2i32(N == O) == 0 {
		goto T
	}
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bB
	Fn1679(m, b+2928, b+528, b+512)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = z
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ad
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = af
	Fn1679(m, b+2928, b+496, b+480)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bG
	q = z
	goto b
C:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bx
	aL = Fn3800(m, b+624, b+608)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != -1 {
		goto l
	}
	goto k
T:
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bK
	Fn2471(m, b+2928, b+592, b+576)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = z
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ag
	bL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ai
	Fn2471(m, b+2928, b+560, b+544)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bP
	q = z
	goto b
r:
	if base.F64_gt(d, float64(0)) != 0 {
		goto U
	}
	P = 0
V:
	i = P
	goto M
U:
	P = -1
	goto V
e:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = aj
	goto f
s:
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bT
	Fn2471(m, b+800, b+464, b+448)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto P
N:
	if n&4398046511104 != 0 {
		Q = b + 2928
		*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto f
t:
	if base.F64_gt(f, float64(0)) != 0 {
		goto W
	}
	R = 0
X:
	j = R
	goto Q
W:
	R = -1
	goto X
g:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = am
	goto h
u:
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b3
	Fn2471(m, b+2928, b+416, b+400)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b5
	q = f
	goto b
R:
	if o&4398046511104 != 0 {
		S = b + 2928
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto h
D:
	T = base.I32_wrap_i64(ap)
	U = base.I32_wrap_i64(aq)
	if U&-129 != 67 {
		goto Y
	}
	if T&-129 == 67 {
		cc = *(*int64)(unsafe.Add(a, uint32(b)+808))
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = cc
		cd = *(*int64)(unsafe.Add(a, uint32(b)+800))
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = cd
		ce = *(*int64)(unsafe.Add(a, uint32(b)+832))
		*(*int64)(unsafe.Add(a, uint32(b)+352)) = ce
		cf = *(*int64)(unsafe.Add(a, uint32(b)+840))
		*(*int64)(unsafe.Add(a, uint32(b)+360)) = cf
		a2 = Fn3787(m, b+368, b+352)
		a = m.M
		v = a2
		goto m
	}
Y:
	if U != T {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = 0
		A = q
		goto n
	}
	v = base.B2i32(base.I32_trunc_sat_f64_u(ay) == base.I32_trunc_sat_f64_u(az))
	goto m
F:
	cg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ch
	Fn2465(m, b+2928, b+336)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cj
	goto G
o:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = e
	if s != 72 {
		goto Z
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto v
	}
	k = base.I32_trunc_sat_f64_u(e)
aa:
	if 2147483646 < uint32(k) {
		goto w
	}
	if base.F64_ne(e, base.F64_convert_i32_u(k)) != 0 {
		goto w
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(a8) <= uint32(k) {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(a9) <= uint32(k) {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(w)+4))
	p = *(*int64)(unsafe.Add(a, uint32(g+ba+k<<3)))
	if p == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(p) {
		goto ab
	}
	G = base.F64_reinterpret_i64(p)
	F = 1
x:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = G
i:
	as = 4691767985763778560
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = as
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = at
	cI = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cJ
	Fn2268(m, b+2928, b+176, b+160)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	if au == 1 {
		goto ac
	}
	if base.I32_wrap_i64(au) != 1 {
		goto d
	}
ad:
	e = base.F64_add(e, float64(1))
	goto E
H:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = co
	a6 = Fn3800(m, b+320, b+304)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != -1 {
		goto d
	}
	goto o
Z:
	if N != O {
		goto ae
	}
	cw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cz
	Fn1679(m, b+2928, b+256, b+240)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cB
	goto i
v:
	if base.F64_gt(e, float64(0)) != 0 {
		goto af
	}
	W = 0
ag:
	k = W
	goto aa
af:
	W = -1
	goto ag
w:
	cs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cv
	Fn2471(m, b+736, b+224, b+208)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto i
c:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(V)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	cq = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cq
	Fn2157(m, b+2928, b+192, k)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	da = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	G = da
	F = cr
	goto x
ab:
	if p&4398046511104 == 0 {
		goto ah
	}
	X = b + 2928
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	aA = c9
	E = cp
ai:
	if base.I32_wrap_i64(E) != 0 {
		G = aA
		F = E
		goto x
	}
	goto c
ah:
	aA = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	E = int64(uint64(p)>>43) & 255
	goto ai
ae:
	cC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cF
	Fn2471(m, b+2928, b+288, b+272)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cH
	goto i
ac:
	db = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	if base.F64_ne(db, float64(-1)) != 0 {
		goto d
	}
	goto ad
I:
	bk = Fn3696(m, Z, 72)
	a = m.M
	l = bk
	goto J
K:
	cY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cZ
	Fn2465(m, b+2912, b+48)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto q
	goto q
}
func Fn2285(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var ad, a, ae, af, ag, ah, ai, aj, ak, j, al, am, an, ao, ap, aq int32
	var ar, k, as, at, au, l, av, aw, ax, ay, az, aA, x, y, f, z int32
	var n, aB, aC, aD, A, aE, aF, aG, aH, o, aI, aJ, aK, e, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var c, a1, a2, p, a3, a4, q, a5, a6, a7, a8, a9, ba, B, bb, bc int64
	var C, bd, be, D, E, bf, bg, F, bh, bi, bj, bk, bl, bm, bn, bo int64
	var bp, bq, br, bs, bt, bu, r, bv, bw, bx, by, G, H, I, bz, J int64
	var K, bA, bB, bC, bD, bE, bF, L, N, bG, bH, s, bI, O, bJ, bK int64
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, h, bY, bZ int64
	var P, b0, b1, b2, b3, b4, Q, b5, b6, b7, b8, b9, ca, cb, R, cc int64
	var g, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int64
	var cs, ct, cu, S, T, cv, U, cw, cx, cy, V, W, cz, cA, cB, cC int64
	var cD, cE, X, Y, cF, cG, Z, cH, cI, cJ, cK, cL, cM, cN, cO, cP int64
	var t int64
	var aa, u, ab, cQ, cR, v, ac, cS, cT, cU, cV, i, d, cW, cX, cY float64
	var cZ, c0, c1, w float64
	ad = m.G0
	a = ad - 3024
	m.G0 = a
	if 33030144 <= uint32(a+960) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(ae-(a+960)) < 131073 {
		goto m
	}
	Fn1427(m, a+960)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
m:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = c
	a1 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = a2
	Fn3806(m, a+3008, a+704, 370808, 1706840)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = p
	aa = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = aa
	a3 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = a4
	Fn3806(m, a+3008, a+688, 370912, 1706912)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	q = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = q
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = u
	if 1 < uint64(q+-1) {
		goto v
	}
	ab = float64(0)
	if base.F64_gt(u, ab)|base.F64_lt(u, ab) == 1 {
		goto n
	}
b:
	bt = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bu
	Fn3806(m, a+3008, a+496, 370832, 1707056)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	r = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = r
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = v
	if 1 < uint64(r+-1) {
		goto w
	}
	ac = float64(0)
	if base.F64_gt(v, ac)|base.F64_lt(v, ac) == 1 {
		goto o
	}
c:
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	cV = *(*float64)(unsafe.Add(b, uint32(a)+944))
	bX = *(*int64)(unsafe.Add(b, uint32(a)+952))
	i = cV
	d = float64(0)
	h = bX
x:
	bY = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bZ
	Fn3806(m, a+3008, a+304, 371048, 1707200)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = P
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = b0
	if base.I32_wrap_i64(P) != 72 {
		goto y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = 1
	cW = *(*float64)(unsafe.Add(b, uint32(a)+928))
	aw = *(*int32)(unsafe.Add(b, uint32(l+base.I32_trunc_sat_f64_u(cW))))
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = base.F64_convert_i32_u(aw)
z:
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = d
	Q = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = Q
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	if b5 != Q {
		goto A
	}
	cX = *(*float64)(unsafe.Add(b, uint32(a)+912))
	if base.F64_lt(d, cX) != 0 {
		goto p
	}
B:
	if h&-129 != 67 {
		goto q
	}
	e = base.I32_trunc_sat_f64_u(i)
	aL = *(*int32)(unsafe.Add(b, _consts[91]))
	if aL != e {
		goto C
	}
	aM = 0
	*(*int32)(unsafe.Add(b, _consts[92])) = aM
C:
	aN = *(*int32)(unsafe.Add(b, _consts[93]))
	if aN != e {
		goto D
	}
	aO = 0
	*(*int32)(unsafe.Add(b, _consts[94])) = aO
D:
	aP = *(*int32)(unsafe.Add(b, _consts[95]))
	if aP != e {
		goto E
	}
	aQ = 0
	*(*int32)(unsafe.Add(b, _consts[96])) = aQ
E:
	aR = *(*int32)(unsafe.Add(b, _consts[97]))
	if aR != e {
		goto F
	}
	aS = 0
	*(*int32)(unsafe.Add(b, _consts[98])) = aS
F:
	aT = *(*int32)(unsafe.Add(b, _consts[99]))
	if aT != e {
		goto G
	}
	aU = 0
	*(*int32)(unsafe.Add(b, _consts[100])) = aU
G:
	aV = *(*int32)(unsafe.Add(b, _consts[101]))
	if aV != e {
		goto H
	}
	aW = 0
	*(*int32)(unsafe.Add(b, _consts[102])) = aW
H:
	aX = *(*int32)(unsafe.Add(b, _consts[103]))
	if aX != e {
		goto I
	}
	aY = 0
	*(*int32)(unsafe.Add(b, _consts[104])) = aY
I:
	aZ = *(*int32)(unsafe.Add(b, _consts[105]))
	if aZ != e {
		goto q
	}
	a0 = 0
	*(*int32)(unsafe.Add(b, _consts[106])) = a0
q:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = h
	*(*float64)(unsafe.Add(b, uint32(l0))) = i
	m.G0 = a + 3024
	return
a:
	return
n:
	a7 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = a8
	Fn3806(m, a+928, a+656, 370912, 1706984)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ba
	Fn2278(m, a+912, a+640)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(a)+920))
	if j < 6 {
		goto d
	}
	cQ = *(*float64)(unsafe.Add(b, uint32(a)+912))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cQ) == 0) != 0 {
		goto d
	}
	if j|128 == 195 {
		goto d
	}
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = B
	bb = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bc
	C = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = B
	Fn1765(m, a+896, a+624, a+608)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
J:
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = D
	E = 4690118031127347200
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = D
	bf = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bg
	Fn1710(m, a+880, a+592, a+576)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+888))
	if p&4294967167 != 67 {
		goto K
	}
	if F&4294967167 != 67 {
		goto e
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bk
	Fn3780(m, a+864, a+528, a+512)
	b = m.M
r:
	br = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bs
	goto b
v:
	if q == 0 {
		goto b
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = a6
	ai = Fn3680(m, a+672)
	b = m.M
	if ai == 0 {
		goto b
	}
	goto n
d:
	bd = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = be
	goto J
e:
	bl = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bo
	Fn1593(m, a+3008, a+560, a+544)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bq
	goto r
K:
	if p != 1 {
		goto e
	}
	if F != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = 1
	cR = *(*float64)(unsafe.Add(b, uint32(a)+880))
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = base.F64_add(aa, cR)
	goto r
o:
	bx = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = by
	Fn3806(m, a+3008, a+464, 370832, 1707128)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = G
	Fn2371(m, a+3008, a+448)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = I
	bz = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bz
	k = base.I32_wrap_i64(I)
	if k < 6 {
		goto f
	}
	cS = *(*float64)(unsafe.Add(b, uint32(a)+912))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cS) == 0) != 0 {
		goto f
	}
	if k|128 == 195 {
		goto f
	}
	J = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = J
	K = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = K
	bA = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = K
	Fn1765(m, a+3008, a+432, a+416)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bD
L:
	L = 4690118031127347200
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = N
	bG = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bH
	Fn1710(m, a+3008, a+400, a+384)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = s
	bI = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bI
	O = *(*int64)(unsafe.Add(b, uint32(a)+952))
	if O&4294967167 != 67 {
		goto M
	}
	if s&4294967167 != 67 {
		goto g
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bM
	Fn3780(m, a+3008, a+336, a+320)
	b = m.M
	bN = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bO
s:
	bV = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bW
	goto c
w:
	if r == 0 {
		goto c
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bw
	ap = Fn3680(m, a+480)
	b = m.M
	if ap == 0 {
		goto c
	}
	goto o
f:
	bE = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bF
	goto L
g:
	bP = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bS
	Fn1593(m, a+3008, a+368, a+352)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bU
	goto s
M:
	if O != 1 {
		goto g
	}
	if s != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = 1
	cT = *(*float64)(unsafe.Add(b, uint32(a)+944))
	cU = *(*float64)(unsafe.Add(b, uint32(a)+880))
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = base.F64_add(cT, cU)
	goto s
y:
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = b2
	Fn2465(m, a+3008, a+288)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = b4
	goto z
p:
	ca = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cb
	Fn3806(m, a+3008, a+240, 371048, 1707272)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = R
	cc = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+880)) = d
	x = base.I32_wrap_i64(R)
	if x != 72 {
		goto N
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto t
	}
	f = base.I32_trunc_sat_f64_u(d)
O:
	if 2147483646 < uint32(f) {
		goto u
	}
	if base.F64_ne(d, base.F64_convert_i32_u(f)) != 0 {
		goto u
	}
	cY = *(*float64)(unsafe.Add(b, uint32(a)+896))
	z = base.I32_trunc_sat_f64_u(cY)
	n = l + z
	aB = *(*int32)(unsafe.Add(b, uint32(n)))
	if uint32(aB) <= uint32(f) {
		goto h
	}
	aC = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if uint32(aC) <= uint32(f) {
		goto h
	}
	aD = *(*int32)(unsafe.Add(b, uint32(n)+4))
	g = *(*int64)(unsafe.Add(b, uint32(l+aD+f<<3)))
	if g == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(g) {
		goto P
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = g
i:
	T = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = T
	cv = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cv
	if base.I32_wrap_i64(T) != 0 {
		goto Q
	}
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = base.F64_convert_i32_u(z)
	U = 72
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = U
	cw = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cw
	Fn2157(m, a+848, a+128, f)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
Q:
	cx = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cy
j:
	o = *(*int32)(unsafe.Add(b, uint32(a)+872))
	if o < 6 {
		goto k
	}
	cZ = *(*float64)(unsafe.Add(b, uint32(a)+864))
	if base.B2i32(o == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cZ) == 0) != 0 {
		goto k
	}
	if o|128 == 195 {
		goto k
	}
	V = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = V
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = W
	cz = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = W
	Fn1765(m, a+3008, a+112, a+96)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cC
R:
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = X
	Y = 4690118031127347200
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = X
	cF = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cG
	Fn1710(m, a+832, a+80, a+64)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+840))
	if h&4294967167 != 67 {
		goto S
	}
	if Z&4294967167 != 67 {
		goto l
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a))) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cK
	Fn3780(m, a+3008, a+16, a)
	b = m.M
T:
	cP = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	c1 = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	w = c1
	t = cP
U:
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = t
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = w
	i = w
	d = base.F64_add(d, float64(1))
	h = t
	goto x
A:
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = b9
	ay = Fn3800(m, a+272, a+256)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != -1 {
		goto B
	}
	goto p
h:
	S = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = S
	goto i
N:
	if x&-129 != 67 {
		goto V
	}
	cj = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cm
	Fn1679(m, a+3008, a+192, a+176)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = co
	goto j
t:
	if base.F64_gt(d, float64(0)) != 0 {
		goto W
	}
	y = 0
X:
	f = y
	goto O
W:
	y = -1
	goto X
u:
	cd = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cg
	Fn2471(m, a+3008, a+160, a+144)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = ci
	goto j
P:
	if g&4398046511104 != 0 {
		A = a + 3008
		*(*int64)(unsafe.Add(b, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto i
V:
	cp = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cs
	Fn2471(m, a+3008, a+224, a+208)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cu
	goto j
k:
	cD = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cE
	goto R
l:
	cL = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cO
	Fn1593(m, a+3008, a+48, a+32)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto T
S:
	if h != 1 {
		goto l
	}
	if Z != 1 {
		goto l
	}
	c0 = *(*float64)(unsafe.Add(b, uint32(a)+832))
	w = base.F64_add(i, c0)
	t = 1
	goto U
}
func Fn2379(m *base.Module, l0 int32) {
	b := m.M
	var ab, a, ac, ad, ae, af, f, e, ag, ah, ai, aj, ak, al, u, g int32
	var v, p, am, an, ao, w, ap, aq, ar, as, at, x, h, y, q, au int32
	var av, aw, z, ax, ay, az, aA, aB, A, i, B, r, aC, aD, aE, C int32
	var aF, aG, aH, aI, aJ, aK, aL, D, aM, E, o, aN, aO, aP, aQ int32
	var d, F, aR, aS, G, H, I, J, aT, aU, aV, s, aW, aX, aY, aZ int64
	var j, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	var bf, K, L, bg, N, bh, bi, bj, O, bk, bl, P, bm, bn, k, bo int64
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, Q, R, bG, S, bH, bI, bJ, T, U, bK, bL, bM, bN, bO, bP int64
	var l, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int64
	var b5, V, W, b6, X, b7, b8, b9, ca, Y, Z, cb, cc, cd, ce, cf int64
	var cg, ch, ci, aa, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int64
	var cv, cw, cx, cy, cz, cA, cB, cC int64
	var c, cD, cE, t, cF, cG, cH, cI, cJ, n float64
	_, _ = ag, ah
	ab = m.G0
	a = ab - 3168
	m.G0 = a
	if 33030144 <= uint32(a+1104) {
		goto l
	}
	ac = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(ac-(a+1104)) < 131073 {
		goto l
	}
	Fn1427(m, a+1104)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
l:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = d
	F = 7
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = d
	aR = *(*int64)(unsafe.Add(b, _consts[107]))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aR
	aS = *(*int64)(unsafe.Add(b, _consts[108]))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = d
	Fn2464(m, l0, a+752, a+736, a+720)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	G = 67
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = G
	H = 4691218917144657920
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = H
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = I
	J = 4690901708040044544
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = I
	Fn2240(m, a+1072, a+704, a+688)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	e = *(*int32)(unsafe.Add(b, uint32(a)+1080))
	ag = base.B2i32(e != 72)
	ah = base.B2i32(e&-129 != 67)
	c = float64(0)
b:
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1088)) = c
	if e != 72 {
		goto w
	}
	cD = *(*float64)(unsafe.Add(b, uint32(a)+1072))
	ai = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(cD))))
	t = base.F64_convert_i32_u(ai)
	s = 1
x:
	*(*float64)(unsafe.Add(b, uint32(a)+3152)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = s
	if s != 1 {
		goto y
	}
	if base.F64_lt(c, t) != 0 {
		goto m
	}
z:
	m.G0 = a + 3168
	return
a:
	return
n:
	Fn3694(m, 42, 363568)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aU
	Fn2465(m, a+3152, a+672)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	cE = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	t = cE
	s = aV
	goto x
m:
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = c
	if e != 72 {
		goto A
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto o
	}
	g = base.I32_trunc_sat_f64_u(c)
B:
	if 2147483646 < uint32(g) {
		goto p
	}
	if base.F64_ne(c, base.F64_convert_i32_u(g)) != 0 {
		goto p
	}
	cF = *(*float64)(unsafe.Add(b, uint32(a)+1072))
	v = base.I32_trunc_sat_f64_u(cF)
	p = f + v
	am = *(*int32)(unsafe.Add(b, uint32(p)))
	if uint32(am) <= uint32(g) {
		goto c
	}
	an = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if uint32(an) <= uint32(g) {
		goto c
	}
	ao = *(*int32)(unsafe.Add(b, uint32(p)+4))
	j = *(*int64)(unsafe.Add(b, uint32(f+ao+g<<3)))
	if j == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(j) {
		goto C
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = j
d:
	L = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = L
	bg = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bg
	if base.I32_wrap_i64(L) != 0 {
		goto D
	}
	*(*float64)(unsafe.Add(b, uint32(a)+848)) = base.F64_convert_i32_u(v)
	N = 72
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = N
	bh = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bh
	Fn2157(m, a+1008, a+528, g)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
D:
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bj
e:
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = O
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bl
	P = 4690635213909262336
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = O
	Fn2472(m, a+1056, a+512, a+496)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = c
	bm = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bn
	if e != 72 {
		goto E
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto q
	}
	h = base.I32_trunc_sat_f64_u(c)
F:
	if 2147483646 < uint32(h) {
		goto r
	}
	if base.F64_ne(c, base.F64_convert_i32_u(h)) != 0 {
		goto r
	}
	cG = *(*float64)(unsafe.Add(b, uint32(a)+1072))
	y = base.I32_trunc_sat_f64_u(cG)
	q = f + y
	au = *(*int32)(unsafe.Add(b, uint32(q)))
	if uint32(au) <= uint32(h) {
		goto f
	}
	av = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if uint32(av) <= uint32(h) {
		goto f
	}
	aw = *(*int32)(unsafe.Add(b, uint32(q)+4))
	k = *(*int64)(unsafe.Add(b, uint32(f+aw+h<<3)))
	if k == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(k) {
		goto G
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = k
g:
	R = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = R
	bG = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bG
	if base.I32_wrap_i64(R) != 0 {
		goto H
	}
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = base.F64_convert_i32_u(y)
	S = 72
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = S
	bH = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bH
	Fn2157(m, a+992, a+384, h)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
H:
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bJ
h:
	T = 0
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = T
	U = 1
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = U
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = U
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bN
	Fn2467(m, a+3152, a+368, a+352, a+336)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = c
	if e != 72 {
		goto I
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto s
	}
	i = base.I32_trunc_sat_f64_u(c)
J:
	if 2147483646 < uint32(i) {
		goto t
	}
	if base.F64_ne(c, base.F64_convert_i32_u(i)) != 0 {
		goto t
	}
	cH = *(*float64)(unsafe.Add(b, uint32(a)+1072))
	B = base.I32_trunc_sat_f64_u(cH)
	r = f + B
	aC = *(*int32)(unsafe.Add(b, uint32(r)))
	if uint32(aC) <= uint32(i) {
		goto i
	}
	aD = *(*int32)(unsafe.Add(b, uint32(r)+8))
	if uint32(aD) <= uint32(i) {
		goto i
	}
	aE = *(*int32)(unsafe.Add(b, uint32(r)+4))
	l = *(*int64)(unsafe.Add(b, uint32(f+aE+i<<3)))
	if l == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(l) {
		goto K
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = l
j:
	W = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = W
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = b6
	if base.I32_wrap_i64(W) != 0 {
		goto L
	}
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = base.F64_convert_i32_u(B)
	X = 72
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = X
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = b7
	Fn2157(m, a+944, a+224, i)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
L:
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = b9
k:
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	if ca != 1 {
		goto M
	}
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = 1
	cI = *(*float64)(unsafe.Add(b, uint32(a)+1056))
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = base.F64_add(cI, float64(1))
N:
	cf = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ci
	Fn2470(m, a+928, a+176, a+160)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aa = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1048)))
	aL = *(*int32)(unsafe.Add(b, uint32(a)+1000))
	if aL != 1 {
		goto O
	}
	D = base.I32_wrap_i64(aa)
	if D == 72 {
		goto P
	}
	if D != 0 {
		goto Q
	}
	Fn3694(m, 42, 363568)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aZ
	ak = Fn3800(m, a+656, a+640)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != -1 {
		goto z
	}
	goto m
c:
	K = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = K
	goto d
A:
	if e&-129 != 67 {
		goto R
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = a7
	Fn1679(m, a+3152, a+592, a+576)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = a9
	goto e
o:
	if base.F64_gt(c, float64(0)) != 0 {
		goto S
	}
	u = 0
T:
	g = u
	goto B
S:
	u = -1
	goto T
p:
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = a3
	Fn2471(m, a+1024, a+560, a+544)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto e
C:
	if j&4398046511104 != 0 {
		w = a + 3152
		*(*int64)(unsafe.Add(b, uint32(w)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(w))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3152)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto d
R:
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bd
	Fn2471(m, a+3152, a+624, a+608)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bf
	goto e
f:
	Q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = Q
	goto g
E:
	if e&-129 != 67 {
		goto U
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bx
	Fn1679(m, a+3152, a+448, a+432)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bz
	goto h
q:
	if base.F64_gt(c, float64(0)) != 0 {
		goto V
	}
	x = 0
W:
	h = x
	goto F
V:
	x = -1
	goto W
r:
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = br
	Fn2471(m, a+3152, a+416, a+400)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bt
	goto h
G:
	if k&4398046511104 != 0 {
		z = a + 3152
		*(*int64)(unsafe.Add(b, uint32(z)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3152)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto g
U:
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bD
	Fn2471(m, a+3152, a+480, a+464)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bF
	goto h
i:
	V = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = V
	goto j
I:
	if e&-129 != 67 {
		goto X
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bX
	Fn1679(m, a+3152, a+288, a+272)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bZ
	goto k
s:
	if base.F64_gt(c, float64(0)) != 0 {
		goto Y
	}
	A = 0
Z:
	i = A
	goto J
Y:
	A = -1
	goto Z
t:
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bT
	Fn2471(m, a+960, a+256, a+240)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto k
K:
	if l&4398046511104 != 0 {
		C = a + 3152
		*(*int64)(unsafe.Add(b, uint32(C)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3152)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto j
X:
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = b3
	Fn2471(m, a+3152, a+320, a+304)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = b5
	goto k
M:
	Y = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = Y
	Z = 1
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = Z
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = Z
	Fn1974(m, a+3152, a+208, a+192)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ce
	goto N
O:
	if aa == 0 {
		goto n
	}
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cC
	Fn1764(m, a+3152, a+144, a+128, a+112)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto b
Q:
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a))) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cw
	Fn1764(m, a+3152, a+32, a+16, a)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto b
P:
	cJ = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	n = *(*float64)(unsafe.Add(b, uint32(a)+992))
	if base.F64_gt(n, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(n, float64(4.294967296e+09)) == 0 {
		goto u
	}
	o = base.I32_trunc_sat_f64_u(n)
aa:
	if 2147483646 < uint32(o) {
		goto v
	}
	if base.F64_ne(n, base.F64_convert_i32_u(o)) != 0 {
		goto v
	}
	cj = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ck
	Fn3771(m, base.I32_trunc_sat_f64_u(cJ), o, a+48)
	b = m.M
	c = base.F64_add(c, float64(1))
	goto b
u:
	if base.F64_gt(n, float64(0)) != 0 {
		goto ab
	}
	E = 0
ac:
	o = E
	goto aa
ab:
	E = -1
	goto ac
v:
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cq
	Fn1764(m, a+3152, a+96, a+80, a+64)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto b
	goto n
}
func Fn3704(m *base.Module, l0 int32) {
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
	gG = *(*int32)(unsafe.Add(a, _consts[109]))
	if gG != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[110])) = 1
t:
	m.G0 = b + 32
	return
U:
	gH = 0
	gI = *(*int32)(unsafe.Add(a, _consts[111]))
	if gI == gH {
		goto t
	}
	gJ = 0
	a3 = 0
	*(*int64)(unsafe.Add(a, _consts[104])) = a3
	*(*int64)(unsafe.Add(a, _consts[100])) = a3
	*(*int64)(unsafe.Add(a, _consts[96])) = a3
	*(*int64)(unsafe.Add(a, _consts[92])) = a3
	y = gJ
V:
	R = y * 12
	if 23 < uint32(y+-32) {
		goto W
	}
	aq = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[112])))
	ar = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4])))
	if uint32(ar) <= uint32(aq) {
		U = aq
		A = ar
		goto c
	}
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[3]))))
	gL = *(*int32)(unsafe.Add(a, _consts[113]))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[112]))) = A
	gS = 0
	lf = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, _consts[114])) = lf + base.I64_extend_i32_u(A-U)
	cq = y + 1
	if cq != 56 {
		y = cq
		goto V
	}
	gT = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = l0
	av = *(*int32)(unsafe.Add(a, _consts[116]))
	aw = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[117])) = base.B2i32(33554432 < uint32(av-aw))
	if l0 != 0 {
		goto a
	}
	gU = 0
	ge = 0
	*(*int64)(unsafe.Add(a, _consts[118])) = ge
	*(*int64)(unsafe.Add(a, _consts[119])) = ge
	cr = *(*int32)(unsafe.Add(a, _consts[120]))
	if uint32(av) <= uint32(cr) {
		goto u
	}
	cs = *(*int32)(unsafe.Add(a, _consts[121]))
	if uint32(cs) <= uint32(aw) {
		goto u
	}
	B = int32(uint32(aw) >> 10)
	ax = int32(uint32(int32(uint32(cr)>>4)+63) >> 6)
	if uint32(ax) <= uint32(B) {
		goto v
	}
	gV = 0
	V = *(*int32)(unsafe.Add(a, _consts[113]))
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
	X = *(*int32)(unsafe.Add(a, _consts[113]))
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
	*(*int32)(unsafe.Add(a, _consts[122])) = cU
	cV = *(*int32)(unsafe.Add(a, _consts[123]))
	if cV == cU {
		goto w
	}
	gY = 0
	gZ = *(*int32)(unsafe.Add(a, _consts[124]))
	cW = gZ << 3
	if cW == gY {
		goto w
	}
	base.MemoryFill(m, cV, int32(0), cW)
w:
	aJ = 0
	*(*int32)(unsafe.Add(a, _consts[125])) = aJ
	*(*int32)(unsafe.Add(a, _consts[126])) = aJ
	*(*int32)(unsafe.Add(a, _consts[127])) = aJ
	*(*int32)(unsafe.Add(a, _consts[128])) = aJ
	g0 = *(*int32)(unsafe.Add(a, _consts[129]))
	if g0 < 1 {
		goto ae
	}
	cX = 0
	bk = cX
	cY = cX
af:
	g1 = 0
	g2 = *(*int32)(unsafe.Add(a, _consts[130]))
	g3 = *(*int32)(unsafe.Add(a, _consts[131]))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3+bk)))
	cZ = g2 + g4<<4
	a8 = *(*float64)(unsafe.Add(a, uint32(cZ)))
	ab = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	g5 = *(*int32)(unsafe.Add(a, _consts[117]))
	if g5 != 0 {
		goto ag
	}
	Fn3709(m, a8, ab)
	a = m.M
x:
	c1 = cY + 1
	ha = *(*int32)(unsafe.Add(a, _consts[129]))
	if c1 < ha {
		bk = bk + 4
		cY = c1
		goto af
	}
ae:
	c2 = *(*int32)(unsafe.Add(a, _consts[132]))
	if c2 < 1 {
		goto ah
	}
	c3 = 0
	hb = *(*int32)(unsafe.Add(a, _consts[133]))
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
	hc = *(*int32)(unsafe.Add(a, _consts[117]))
	if hc != 0 {
		goto al
	}
	Fn3709(m, a9, E)
	a = m.M
z:
	hh = 0
	hi = *(*int32)(unsafe.Add(a, _consts[132]))
	hj = *(*int32)(unsafe.Add(a, _consts[133]))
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
	hk = *(*int32)(unsafe.Add(a, _consts[134]))
	if hk < 1 {
		goto am
	}
	c8 = 0
	bu = c8
	c9 = c8
an:
	hl = 0
	hm = *(*int32)(unsafe.Add(a, _consts[135]))
	hn = *(*int32)(unsafe.Add(a, uint32(hm+bu)))
	ba = base.F64_convert_i32_u(hn)
	bv = 29
	ho = *(*int32)(unsafe.Add(a, _consts[117]))
	if ho != 0 {
		goto ao
	}
	Fn3709(m, ba, bv)
	a = m.M
A:
	da = c9 + 1
	hu = *(*int32)(unsafe.Add(a, _consts[134]))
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
	hw = *(*int32)(unsafe.Add(a, _consts[136]))
	if uint32(hw) <= uint32(af+8) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = af + 8
ap:
	db = *(*int32)(unsafe.Add(a, _consts[61]))
	if db < 1 {
		goto aq
	}
	dc = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn3761(m, dc, dc+db*164)
	a = m.M
aq:
	Fn3738(m)
	a = m.M
	Fn2459(m)
	a = m.M
B:
	dd = *(*int32)(unsafe.Add(a, _consts[126]))
	if dd < 1 {
		goto ar
	}
	hx = 0
	de = dd + -1
	*(*int32)(unsafe.Add(a, _consts[126])) = de
	hy = *(*int32)(unsafe.Add(a, _consts[137]))
	df = hy + de<<3
	hz = *(*int32)(unsafe.Add(a, uint32(df)))
	hA = *(*int32)(unsafe.Add(a, uint32(df)+4))
	Fn3708(m, hz, hA)
	a = m.M
	goto B
W:
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4])))
	z = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[112])))
	if uint32(S) <= uint32(z) {
		U = z
		A = S
		goto c
	}
	gM = 0
	gN = *(*int32)(unsafe.Add(a, _consts[138]))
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
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[139]))))
	gR = *(*int32)(unsafe.Add(a, _consts[113]))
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
	ld = *(*int64)(unsafe.Add(a, uint32(gQ<<3+34152032+int32(uint32(T-cj<<9&268434944)>>3)&536870904)))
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
	Z = *(*int32)(unsafe.Add(a, _consts[113]))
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
	c0 = *(*int32)(unsafe.Add(a, _consts[111]))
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
	bl = *(*int32)(unsafe.Add(a, _consts[140]))
	bm = *(*int32)(unsafe.Add(a, _consts[141]))
	if bm != 16 {
		goto aC
	}
	ac = bl << 4
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[142]))) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[143]))) = ab
	lN = *(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[144])))
	*(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[144]))) = a8
	*(*int32)(unsafe.Add(a, _consts[140])) = (bl + 1) & 15
	Fn3709(m, lN, g8)
	a = m.M
	goto x
i:
	goto x
aC:
	g9 = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = bm + 1
	bn = (bl + bm) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[142]))) = g9
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[143]))) = ab
	*(*float64)(unsafe.Add(a, uint32(bn)+uint32(_consts[144]))) = a8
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
	c6 = *(*int32)(unsafe.Add(a, _consts[111]))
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
	bq = *(*int32)(unsafe.Add(a, _consts[140]))
	br = *(*int32)(unsafe.Add(a, _consts[141]))
	if br != 16 {
		goto aG
	}
	ad = bq << 4
	he = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[142]))) = he
	hf = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[143]))) = E
	lO = *(*float64)(unsafe.Add(a, uint32(ad)+uint32(_consts[144])))
	*(*float64)(unsafe.Add(a, uint32(ad)+uint32(_consts[144]))) = a9
	*(*int32)(unsafe.Add(a, _consts[140])) = (bq + 1) & 15
	Fn3709(m, lO, hf)
	a = m.M
	goto z
j:
	goto z
aG:
	hg = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = br + 1
	bs = (bq + br) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[142]))) = hg
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[143]))) = E
	*(*float64)(unsafe.Add(a, uint32(bs)+uint32(_consts[144]))) = a9
	goto j
ao:
	bw = base.I32_trunc_sat_f64_s(ba)
	if bw != 0 {
		goto aH
	}
aI:
	goto A
aH:
	hp = *(*int32)(unsafe.Add(a, _consts[111]))
	if bw < 1 {
		goto aJ
	}
	if !(uint32(bw) < uint32(hp)) {
	}
aJ:
	hq = 0
	bx = *(*int32)(unsafe.Add(a, _consts[140]))
	by = *(*int32)(unsafe.Add(a, _consts[141]))
	if by == 16 {
		ae = bx << 4
		hr = 0
		*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[142]))) = hr
		hs = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[143])))
		*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[143]))) = bv
		lP = *(*float64)(unsafe.Add(a, uint32(ae)+uint32(_consts[144])))
		*(*float64)(unsafe.Add(a, uint32(ae)+uint32(_consts[144]))) = ba
		*(*int32)(unsafe.Add(a, _consts[140])) = (bx + 1) & 15
		Fn3709(m, lP, hs)
		a = m.M
		goto A
	}
	ht = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = by + 1
	bz = (bx + by) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[142]))) = ht
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[143]))) = bv
	*(*float64)(unsafe.Add(a, uint32(bz)+uint32(_consts[144]))) = ba
	goto aI
aK:
	hE = 0
	bb = *(*float64)(unsafe.Add(a, _consts[66]))
	ag = *(*int32)(unsafe.Add(a, _consts[67]))
	hF = *(*int32)(unsafe.Add(a, _consts[117]))
	if hF != 0 {
		goto aL
	}
	Fn3709(m, bb, ag)
	a = m.M
C:
	hK = 0
	bc = *(*float64)(unsafe.Add(a, _consts[145]))
	ai = *(*int32)(unsafe.Add(a, _consts[146]))
	hL = *(*int32)(unsafe.Add(a, _consts[117]))
	if hL != 0 {
		goto aM
	}
	Fn3709(m, bc, ai)
	a = m.M
D:
	Fn2455(m)
	a = m.M
E:
	dl = *(*int32)(unsafe.Add(a, _consts[126]))
	if dl < 1 {
		goto aN
	}
	hQ = 0
	dm = dl + -1
	*(*int32)(unsafe.Add(a, _consts[126])) = dm
	hR = *(*int32)(unsafe.Add(a, _consts[137]))
	dn = hR + dm<<3
	hS = *(*int32)(unsafe.Add(a, uint32(dn)))
	hT = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	Fn3708(m, hS, hT)
	a = m.M
	goto E
aO:
	m.G0 = af + 16
	goto aK
ar:
	hB = 0
	dg = *(*int32)(unsafe.Add(a, _consts[141]))
	if dg == hB {
		goto aO
	}
	hC = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = dg + -1
	dh = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = (dh + 1) & 15
	di = dh << 4
	lQ = *(*float64)(unsafe.Add(a, uint32(di)+uint32(_consts[144])))
	hD = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[143])))
	Fn3709(m, lQ, hD)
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
	dj = *(*int32)(unsafe.Add(a, _consts[111]))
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
	bA = *(*int32)(unsafe.Add(a, _consts[140]))
	bB = *(*int32)(unsafe.Add(a, _consts[141]))
	if bB != 16 {
		goto aS
	}
	ah = bA << 4
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[142]))) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[143]))) = ag
	lR = *(*float64)(unsafe.Add(a, uint32(ah)+uint32(_consts[144])))
	*(*float64)(unsafe.Add(a, uint32(ah)+uint32(_consts[144]))) = bb
	*(*int32)(unsafe.Add(a, _consts[140])) = (bA + 1) & 15
	Fn3709(m, lR, hI)
	a = m.M
	goto C
k:
	goto C
aS:
	hJ = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = bB + 1
	bC = (bA + bB) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[142]))) = hJ
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[143]))) = ag
	*(*float64)(unsafe.Add(a, uint32(bC)+uint32(_consts[144]))) = bb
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
	dk = *(*int32)(unsafe.Add(a, _consts[111]))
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
	bD = *(*int32)(unsafe.Add(a, _consts[140]))
	bE = *(*int32)(unsafe.Add(a, _consts[141]))
	if bE != 16 {
		goto aW
	}
	aj = bD << 4
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[142]))) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[143]))) = ai
	lS = *(*float64)(unsafe.Add(a, uint32(aj)+uint32(_consts[144])))
	*(*float64)(unsafe.Add(a, uint32(aj)+uint32(_consts[144]))) = bc
	*(*int32)(unsafe.Add(a, _consts[140])) = (bD + 1) & 15
	Fn3709(m, lS, hO)
	a = m.M
	goto D
l:
	goto D
aW:
	hP = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = bE + 1
	bF = (bD + bE) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[142]))) = hP
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[143]))) = ai
	*(*float64)(unsafe.Add(a, uint32(bF)+uint32(_consts[144]))) = bc
	goto l
aX:
	if l0 == 0 {
		goto aY
	}
	hX = 0
	hY = *(*int32)(unsafe.Add(a, _consts[111]))
	dr = 9
	ds = int32(uint32(hY) >> (uint(dr) % 32))
	dt = ds & 8388600
	hZ = *(*int32)(unsafe.Add(a, _consts[116]))
	bG = int32(uint32(hZ) >> (uint(dr) % 32))
	if uint32(bG) <= uint32(dt) {
		goto F
	}
	aQ = dt
aZ:
	h0 = *(*int32)(unsafe.Add(a, _consts[147]))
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
	h2 = *(*int32)(unsafe.Add(a, _consts[147]))
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(h2+ak))))
	if h3 == h1 {
		goto d
	}
	h4 = 0
	*(*int32)(unsafe.Add(a, _consts[148])) = h4
	Fn3763(m, ak)
	a = m.M
H:
	du = *(*int32)(unsafe.Add(a, _consts[126]))
	if du < 1 {
		goto a1
	}
	h5 = 0
	dv = du + -1
	*(*int32)(unsafe.Add(a, _consts[126])) = dv
	h6 = *(*int32)(unsafe.Add(a, _consts[137]))
	dw = h6 + dv<<3
	h7 = *(*int32)(unsafe.Add(a, uint32(dw)))
	h8 = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	Fn3708(m, h7, h8)
	a = m.M
	goto H
aN:
	hU = 0
	do = *(*int32)(unsafe.Add(a, _consts[141]))
	if do == hU {
		goto aX
	}
	hV = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = do + -1
	dp = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = (dp + 1) & 15
	dq = dp << 4
	lT = *(*float64)(unsafe.Add(a, uint32(dq)+uint32(_consts[144])))
	hW = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[143])))
	Fn3709(m, lT, hW)
	a = m.M
	goto E
b:
	ga = 0
	lM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, _consts[149])) = lM
	base.MemoryFill(m, int32(34236064), ga, int32(672))
	*(*int64)(unsafe.Add(a, _consts[114])) = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = ga
	goto t
I:
	k8 = 0
	lL = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, _consts[118])) = lL + gC
	*(*int32)(unsafe.Add(a, _consts[150])) = k8
	f4 = *(*int32)(unsafe.Add(a, _consts[116]))
	f5 = *(*int32)(unsafe.Add(a, _consts[111]))
	if uint32(f4) <= uint32(f5) {
		goto b
	}
	k9 = *(*int32)(unsafe.Add(a, _consts[151]))
	cb = f4
	cc = k9
a2:
	f6 = int32(uint32(cb)>>13) + -1
	gD = int64(1) << (uint(base.I64_extend_i32_u(f6)) % 64)
	f7 = int32(uint32(f6)>>3) & 536870904
	gE = *(*int64)(unsafe.Add(a, uint32(f7)+uint32(_consts[152])))
	if gD&gE == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f7)+uint32(_consts[152]))) = gE & (gD ^ -1)
	if cc != 0 {
		goto a3
	}
	f9 = 0
a4:
	cd = cb + -8192
	*(*int32)(unsafe.Add(a, _consts[116])) = cd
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
	js = *(*int32)(unsafe.Add(a, _consts[153]))
	jt = *(*int32)(unsafe.Add(a, _consts[154]))
	Fn3746(m, js, jt)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, _consts[155]))
	Fn3730(m, ju)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, _consts[156]))
	Fn3730(m, jv)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, _consts[157]))
	Fn3730(m, jw)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, _consts[158]))
	Fn3750(m, jx)
	a = m.M
	Fn1491(m)
	a = m.M
	jy = m.G0
	f = jy - 32
	m.G0 = f
	jz = Fn3754(m)
	a = m.M
	jA = Fn2457(m)
	a = m.M
	if jz|jA == 0 {
		goto J
	}
m:
	ey = *(*int32)(unsafe.Add(a, _consts[126]))
	if ey < 1 {
		goto a6
	}
	jB = 0
	ez = ey + -1
	*(*int32)(unsafe.Add(a, _consts[126])) = ez
	jC = *(*int32)(unsafe.Add(a, _consts[137]))
	eA = jC + ez<<3
	jD = *(*int32)(unsafe.Add(a, uint32(eA)))
	jE = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	Fn3708(m, jD, jE)
	a = m.M
	goto m
a7:
	ig = 0
	ih = *(*int32)(unsafe.Add(a, _consts[153]))
	ii = *(*int32)(unsafe.Add(a, _consts[154]))
	Fn3746(m, ih, ii)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, _consts[155]))
	Fn3730(m, ij)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, _consts[156]))
	Fn3730(m, ik)
	a = m.M
	il = *(*int32)(unsafe.Add(a, _consts[157]))
	Fn3730(m, il)
	a = m.M
	im = *(*int32)(unsafe.Add(a, _consts[158]))
	Fn3750(m, im)
	a = m.M
	Fn1491(m)
	a = m.M
	in = m.G0
	e = in - 32
	m.G0 = e
	io = Fn3754(m)
	a = m.M
	ip = Fn2457(m)
	a = m.M
	if io|ip == 0 {
		goto K
	}
n:
	dC = *(*int32)(unsafe.Add(a, _consts[126]))
	if dC < 1 {
		goto a8
	}
	iq = 0
	dD = dC + -1
	*(*int32)(unsafe.Add(a, _consts[126])) = dD
	ir = *(*int32)(unsafe.Add(a, _consts[137]))
	dE = ir + dD<<3
	is = *(*int32)(unsafe.Add(a, uint32(dE)))
	it = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	Fn3708(m, is, it)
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
	id = *(*int32)(unsafe.Add(a, _consts[147]))
	ie = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*uint8)(unsafe.Add(a, uint32(id+ak))) = uint8(ie)
	goto d
a1:
	h9 = 0
	dx = *(*int32)(unsafe.Add(a, _consts[141]))
	if dx == h9 {
		goto a9
	}
	ia = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = dx + -1
	dy = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = (dy + 1) & 15
	dz = dy << 4
	lU = *(*float64)(unsafe.Add(a, uint32(dz)+uint32(_consts[144])))
	ib = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[143])))
	Fn3709(m, lU, ib)
	a = m.M
	goto H
o:
	dM = *(*int32)(unsafe.Add(a, _consts[126]))
	if dM < 1 {
		goto ba
	}
	iD = 0
	dN = dM + -1
	*(*int32)(unsafe.Add(a, _consts[126])) = dN
	iE = *(*int32)(unsafe.Add(a, _consts[137]))
	dO = iE + dN<<3
	iF = *(*int32)(unsafe.Add(a, uint32(dO)))
	iG = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	Fn3708(m, iF, iG)
	a = m.M
	goto o
K:
	Fn3755(m)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, _consts[127]))
	if dI < 1 {
		goto bb
	}
	iy = 0
	iz = *(*int32)(unsafe.Add(a, _consts[159]))
	iA = *(*int32)(unsafe.Add(a, _consts[0]))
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
	iC = Fn3753(m, e)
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
	Fn3758(m)
	a = m.M
	Fn2458(m)
	a = m.M
	m.G0 = e + 32
	goto o
a8:
	dF = *(*int32)(unsafe.Add(a, _consts[141]))
	if dF != 0 {
		goto bf
	}
	iu = Fn3754(m)
	a = m.M
	iv = Fn2457(m)
	a = m.M
	if iu|iv == 0 {
		goto K
	}
	goto n
bf:
	iw = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = dF + -1
	dG = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = (dG + 1) & 15
	dH = dG << 4
	lV = *(*float64)(unsafe.Add(a, uint32(dH)+uint32(_consts[144])))
	ix = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[143])))
	Fn3709(m, lV, ix)
	a = m.M
	goto n
bd:
	if P&4398046511104 != 0 {
		Fn3675(m, e+16, P)
		a = m.M
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = int64(uint64(P)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(base.I32_wrap_i64(P))
	goto L
bg:
	Fn1494(m)
	a = m.M
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cf
	*(*int64)(unsafe.Add(a, uint32(b))) = cf
	iK = *(*int32)(unsafe.Add(a, _consts[150]))
	if iK < 1 {
		gC = cf
		goto I
	}
	dS = 0
	bJ = dS
	dT = dS
bh:
	iL = 0
	iM = *(*int32)(unsafe.Add(a, _consts[160]))
	iN = *(*int32)(unsafe.Add(a, _consts[161]))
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
	jn = *(*int32)(unsafe.Add(a, _consts[138]))
	ew = jn + d*12
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(ew)+2)))
	jp = jo & 254
	*(*uint8)(unsafe.Add(a, uint32(ew)+2)) = uint8(jp)
	ex = dT + 1
	jq = *(*int32)(unsafe.Add(a, _consts[150]))
	if jq <= ex {
		goto a5
	}
	bJ = bJ + 4
	dT = ex
	goto bh
ba:
	iH = 0
	dP = *(*int32)(unsafe.Add(a, _consts[141]))
	if dP == iH {
		goto bg
	}
	iI = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = dP + -1
	dQ = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = (dQ + 1) & 15
	dR = dQ << 4
	lW = *(*float64)(unsafe.Add(a, uint32(dR)+uint32(_consts[144])))
	iJ = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[143])))
	Fn3709(m, lW, iJ)
	a = m.M
	goto o
bj:
	em = 8
	en = b + em
	i8 = 0
	i9 = *(*int32)(unsafe.Add(a, _consts[113]))
	H = i9 + d<<(uint(em)%32)&134217472
	gk = *(*int64)(unsafe.Add(a, uint32(H)+16))
	gl = gk & 1
	ja = *(*int32)(unsafe.Add(a, _consts[138]))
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
	dW = *(*int32)(unsafe.Add(a, _consts[138]))
	g = dW + d*12
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[162]))))
	dX = k << 3
	if uint32(dU) < uint32(dX) {
		goto bl
	}
	dY = dU
bm:
	iQ = *(*int32)(unsafe.Add(a, _consts[113]))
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
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[163])))
	if d5 == 0 {
		goto p
	}
	d6 = d5 + -1
	if d6 != d {
		goto bp
	}
	eb = d4 + 34236736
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
	iT = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*uint8)(unsafe.Add(a, uint32(iT+d+G))) = uint8(aT)
	iU = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*uint8)(unsafe.Add(a, uint32(iU+d+G+1))) = uint8(aT)
	iV = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*uint8)(unsafe.Add(a, uint32(iV+d+G+2))) = uint8(aT)
	iW = *(*int32)(unsafe.Add(a, _consts[160]))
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
	iY = *(*int32)(unsafe.Add(a, _consts[160]))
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
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[164]))))
	if 7 < uint32(bN) {
		goto O
	}
	iZ = bN + 1
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[164]))) = uint8(iZ)
	*(*int32)(unsafe.Add(a, uint32(k<<5+bN<<2)+uint32(_consts[165]))) = d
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
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[166]))))
	if uint32(i5) <= uint32(aS) {
		goto e
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if ek&4 != 0 {
		goto e
	}
	el = aR << 2
	i6 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i6
	i7 = ek | 4
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(i7)
	*(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[163]))) = d + 1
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
	i1 = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*uint8)(unsafe.Add(a, uint32(i1+t))) = uint8(i0)
	ei = int32(uint32(t)>>3) & 536870904
	lm = *(*int64)(unsafe.Add(a, uint32(ei)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(ei)+uint32(_consts[152]))) = int64(1)<<(uint(base.I64_extend_i32_u(t))%64) | lm
	i2 = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = i2 + 1
	i3 = *(*int32)(unsafe.Add(a, _consts[167]))
	if uint32(i3) <= uint32(t) {
		goto by
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = t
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
	jb = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*uint8)(unsafe.Add(a, uint32(jb+d+I))) = uint8(aU)
	jc = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*uint8)(unsafe.Add(a, uint32(jc+d+I+1))) = uint8(aU)
	jd = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*uint8)(unsafe.Add(a, uint32(jd+d+I+2))) = uint8(aU)
	je = *(*int32)(unsafe.Add(a, _consts[160]))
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
	jg = *(*int32)(unsafe.Add(a, _consts[160]))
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
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[164]))))
	if 7 < uint32(bR) {
		goto P
	}
	jh = bR + 1
	*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[164]))) = uint8(jh)
	*(*int32)(unsafe.Add(a, uint32(h<<5+bR<<2)+uint32(_consts[165]))) = d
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
	jj = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*uint8)(unsafe.Add(a, uint32(jj+u))) = uint8(ji)
	eu = int32(uint32(u)>>3) & 536870904
	lq = *(*int64)(unsafe.Add(a, uint32(eu)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(eu)+uint32(_consts[152]))) = int64(1)<<(uint(base.I64_extend_i32_u(u))%64) | lq
	jk = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = jk + 1
	jl = *(*int32)(unsafe.Add(a, _consts[167]))
	if uint32(jl) <= uint32(u) {
		goto bF
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = u
bF:
	ev = et + -1
	if ev != 0 {
		u = u + 1
		et = ev
		goto bE
	}
	goto f
q:
	eI = *(*int32)(unsafe.Add(a, _consts[126]))
	if eI < 1 {
		goto bG
	}
	jO = 0
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, _consts[126])) = eJ
	jP = *(*int32)(unsafe.Add(a, _consts[137]))
	eK = jP + eJ<<3
	jQ = *(*int32)(unsafe.Add(a, uint32(eK)))
	jR = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	Fn3708(m, jQ, jR)
	a = m.M
	goto q
J:
	Fn3755(m)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, _consts[127]))
	if eE < 1 {
		goto bH
	}
	jJ = 0
	jK = *(*int32)(unsafe.Add(a, _consts[159]))
	jL = *(*int32)(unsafe.Add(a, _consts[0]))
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
	jN = Fn3753(m, f)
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
	Fn3758(m)
	a = m.M
	Fn2458(m)
	a = m.M
	m.G0 = f + 32
	goto q
a6:
	eB = *(*int32)(unsafe.Add(a, _consts[141]))
	if eB != 0 {
		goto bL
	}
	jF = Fn3754(m)
	a = m.M
	jG = Fn2457(m)
	a = m.M
	if jF|jG == 0 {
		goto J
	}
	goto m
bL:
	jH = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = eB + -1
	eC = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = (eC + 1) & 15
	eD = eC << 4
	lX = *(*float64)(unsafe.Add(a, uint32(eD)+uint32(_consts[144])))
	jI = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[143])))
	Fn3709(m, lX, jI)
	a = m.M
	goto m
bJ:
	if Q&4398046511104 != 0 {
		Fn3675(m, f+16, Q)
		a = m.M
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = int64(uint64(Q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(base.I32_wrap_i64(Q))
	goto Q
bM:
	Fn1494(m)
	a = m.M
	gp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gp
	*(*int64)(unsafe.Add(a, uint32(b))) = gp
	aV = *(*int32)(unsafe.Add(a, _consts[150]))
	if aV < 1 {
		goto R
	}
	eO = aV & 3
	jV = 0
	eP = *(*int32)(unsafe.Add(a, _consts[161]))
	al = *(*int32)(unsafe.Add(a, _consts[138]))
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
	*(*int32)(unsafe.Add(a, _consts[150])) = e0
	kb = *(*int32)(unsafe.Add(a, _consts[138]))
	bV = e0
bQ:
	e1 = bV << 2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[163])))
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
	*(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[163]))) = 0
	e7 = bV + 1
	if e7 != 56 {
		bV = e7
		goto bQ
	}
	ke = 0
	kf = *(*int32)(unsafe.Add(a, _consts[111]))
	e8 = 13
	bW = int32(uint32(kf) >> (uint(e8) % 32))
	kg = *(*int32)(unsafe.Add(a, _consts[116]))
	e9 = int32(uint32(kg) >> (uint(e8) % 32))
	if uint32(e9) <= uint32(bW) {
		ap = 0
		goto bT
	}
	c = bW
	bX = bW*12 | 2
bU:
	kh = *(*int32)(unsafe.Add(a, _consts[160]))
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
	*(*int64)(unsafe.Add(a, _consts[168])) = ap
	fN = 16
	b6 = b + fN
	kT = m.G0
	a1 = kT - fN
	m.G0 = a1
	kU = *(*int32)(unsafe.Add(a, _consts[169]))
	fO = Fn1635(m, kU, 1, a1+8)
	a = m.M
	if fO == kS {
		goto bX
	}
	*(*int32)(unsafe.Add(a, _consts[170])) = fO
bY:
	m.G0 = a1 + 16
	lG = *(*int64)(unsafe.Add(a, uint32(b)+16))
	kV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	kW = base.I32_div_s(kV, int32(1000000))
	a7 = base.I64_div_s(lG*1000+base.I64_extend_i32_s(kW), int64(125))
	a2 = base.I32_wrap_i64(a7) & 7 << 3
	lH = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[171])))
	if a7 != lH {
		goto bZ
	}
	lI = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[172])))
	if uint64(lI) <= uint64(ap) {
		goto b0
	}
bZ:
	*(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[172]))) = ap
b0:
	kX = 0
	*(*int64)(unsafe.Add(a, _consts[173])) = a7
	*(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[171]))) = a7
	*(*int64)(unsafe.Add(a, _consts[174])) = ap
	kY = *(*int32)(unsafe.Add(a, _consts[116]))
	fP = *(*int32)(unsafe.Add(a, _consts[111]))
	fQ = int32(uint32(kY-fP)>>9) + 1
	if fQ == kX {
		goto b1
	}
	kZ = 0
	k0 = *(*int32)(unsafe.Add(a, _consts[147]))
	base.MemoryFill(m, k0+int32(uint32(fP)>>9), kZ, fQ)
b1:
	x = 2
b2:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[164]))))
	if fR == 0 {
		goto b3
	}
	fS = fR
b4:
	fT = fS + -1
	*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[164]))) = uint8(fT)
	k1 = *(*int32)(unsafe.Add(a, uint32(x<<5+34235520+fT&255<<2)))
	b7 = 0
b5:
	an = k1 + b7
	k2 = 0
	k3 = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*uint8)(unsafe.Add(a, uint32(an+k3))) = uint8(k2)
	fU = int32(uint32(an)>>3) & 536870904
	lJ = *(*int64)(unsafe.Add(a, uint32(fU)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(fU)+uint32(_consts[152]))) = int64(1)<<(uint(base.I64_extend_i32_u(an))%64) | lJ
	k4 = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = k4 + 1
	k5 = *(*int32)(unsafe.Add(a, _consts[167]))
	if uint32(k5) <= uint32(an) {
		goto b6
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = an
b6:
	fV = b7 + 1
	if x != fV {
		b7 = fV
		goto b5
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[164]))))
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
	fY = *(*int32)(unsafe.Add(a, _consts[116]))
	fZ = *(*int32)(unsafe.Add(a, _consts[111]))
	if uint32(fY) <= uint32(fZ) {
		goto b
	}
	k7 = *(*int32)(unsafe.Add(a, _consts[151]))
	b8 = fY
	b9 = k7
b7:
	f0 = int32(uint32(b8)>>13) + -1
	gA = int64(1) << (uint(base.I64_extend_i32_u(f0)) % 64)
	f1 = int32(uint32(f0)>>3) & 536870904
	gB = *(*int64)(unsafe.Add(a, uint32(f1)+uint32(_consts[152])))
	if gA&gB == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f1)+uint32(_consts[152]))) = gB & (gA ^ -1)
	if b9 != 0 {
		goto b8
	}
	f3 = 0
b9:
	ca = b8 + -8192
	*(*int32)(unsafe.Add(a, _consts[116])) = ca
	if uint32(ca) <= uint32(fZ) {
		goto b
	}
	b8 = ca
	b9 = f3
	goto b7
bG:
	jS = 0
	eL = *(*int32)(unsafe.Add(a, _consts[141]))
	if eL == jS {
		goto bM
	}
	jT = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = eL + -1
	eM = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = (eM + 1) & 15
	eN = eM << 4
	lY = *(*float64)(unsafe.Add(a, uint32(eN)+uint32(_consts[144])))
	jU = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[143])))
	Fn3709(m, lY, jU)
	a = m.M
	goto q
bW:
	kE = 0
	fC = 8
	fD = b + fC
	kF = *(*int32)(unsafe.Add(a, _consts[113]))
	N = kF + c<<(uint(fC)%32)&134217472
	gu = *(*int64)(unsafe.Add(a, uint32(N)+16))
	kG = *(*int32)(unsafe.Add(a, _consts[138]))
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
	kH = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*uint8)(unsafe.Add(a, uint32(kH+c+O))) = uint8(a0)
	kI = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*uint8)(unsafe.Add(a, uint32(kI+c+O+1))) = uint8(a0)
	kJ = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*uint8)(unsafe.Add(a, uint32(kJ+c+O+2))) = uint8(a0)
	kK = *(*int32)(unsafe.Add(a, _consts[160]))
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
	kM = *(*int32)(unsafe.Add(a, _consts[160]))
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
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[164]))))
	if 7 < uint32(b5) {
		goto S
	}
	kN = b5 + 1
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[164]))) = uint8(kN)
	*(*int32)(unsafe.Add(a, uint32(j<<5+b5<<2)+uint32(_consts[165]))) = c
cf:
	goto r
bV:
	kj = *(*int32)(unsafe.Add(a, _consts[138]))
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(kj+bX))))
	if kk&8 != 0 {
		goto r
	}
	kl = 0
	fa = b + 8
	fb = *(*int32)(unsafe.Add(a, _consts[138]))
	i = fb + c*12
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[162]))))
	fc = l << 3
	fd = 1
	if uint32(fd) < uint32(fc) {
		goto cg
	}
	fe = fd
ch:
	km = *(*int32)(unsafe.Add(a, _consts[113]))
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
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[163])))
	if fl == 0 {
		goto s
	}
	fm = fl + -1
	if fm != c {
		goto ck
	}
	fr = fk + 34236736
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
	kp = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*uint8)(unsafe.Add(a, uint32(kp+c+L))) = uint8(aZ)
	kq = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*uint8)(unsafe.Add(a, uint32(kq+c+L+1))) = uint8(aZ)
	kr = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*uint8)(unsafe.Add(a, uint32(kr+c+L+2))) = uint8(aZ)
	ks = *(*int32)(unsafe.Add(a, _consts[160]))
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
	ku = *(*int32)(unsafe.Add(a, _consts[160]))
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
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[164]))))
	if 7 < uint32(b1) {
		goto T
	}
	kv = b1 + 1
	*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[164]))) = uint8(kv)
	*(*int32)(unsafe.Add(a, uint32(l<<5+b1<<2)+uint32(_consts[165]))) = c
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
	kB = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[166]))))
	if uint32(kB) <= uint32(aY) {
		goto h
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if fA&4 != 0 {
		goto h
	}
	fB = aX << 2
	kC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = kC
	kD = fA | 4
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(kD)
	*(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[163]))) = c + 1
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
	kx = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*uint8)(unsafe.Add(a, uint32(kx+v))) = uint8(kw)
	fy = int32(uint32(v)>>3) & 536870904
	ly = *(*int64)(unsafe.Add(a, uint32(fy)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(fy)+uint32(_consts[152]))) = int64(1)<<(uint(base.I64_extend_i32_u(v))%64) | ly
	ky = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = ky + 1
	kz = *(*int32)(unsafe.Add(a, _consts[167]))
	if uint32(kz) <= uint32(v) {
		goto ct
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = v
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
	kP = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*uint8)(unsafe.Add(a, uint32(kP+w))) = uint8(kO)
	fK = int32(uint32(w)>>3) & 536870904
	lB = *(*int64)(unsafe.Add(a, uint32(fK)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(fK)+uint32(_consts[152]))) = int64(1)<<(uint(base.I64_extend_i32_u(w))%64) | lB
	kQ = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = kQ + 1
	kR = *(*int32)(unsafe.Add(a, _consts[167]))
	if uint32(kR) <= uint32(w) {
		goto cv
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = w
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
	*(*int32)(unsafe.Add(a, _consts[151])) = f2
	f3 = f2
	goto b9
a3:
	f8 = cc + -1
	*(*int32)(unsafe.Add(a, _consts[151])) = f8
	f9 = f8
	goto a4
}
