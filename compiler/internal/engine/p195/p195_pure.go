package p195

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p194"
	"math"
	"unsafe"
)

func Fn829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aB, b, aC, aD, p, d, g, aE, h, j, aF, q, r, s, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, t, aS, aT, aU, aV, aW int32
	var aX, aY, u, v, k, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, w, e, bi, x, bj, bk, bl, bm int32
	var bn, bo, bp, i, bq, br, y, bs, bt, f, bu int32
	var c, bv, bw, bx, by, bz, bA, l, n, bB, bC, bD, bE, bF, bG, z int64
	var bH, bI, A, B, C, D, bJ, bK, bL, bM, bN, bO, E, F, bP, bQ int64
	var G, H, bR, bS, bT, bU, I, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int64
	var b4, b5, b6, b7, b8, b9, J, K, L, N, O, ca, cb, cc, cd, P int64
	var Q, R, S, T, ce, U, V, W, X, Y, Z, cf, cg, ch, ci, cj int64
	var ck, aa, ab, cl, cm, cn, co, cp, cq, ac, ad, cr, cs, ae, af, ag int64
	var ah, ct, cu, ai, aj, ak, cv, al, am, cw, cx, an, ao, cy, cz, cA int64
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, ap, cL, cM, cN, aq, cO int64
	var cP, cQ, cR, o, cS, cT, cU, ar, cV, as, at, cW, cX, cY, cZ, c0 int64
	var c1, au, c2, c3, c4, c5, c6 int64
	var c7, c8, c9, da, av, aw, ax, ay, db, dc, dd, de, az, aA, df, dg float64
	aB = m.G0
	b = aB - 3216
	m.G0 = b
	if 33030144 <= uint32(b+1168) {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aC-(b+1168)) < 131073 {
		goto g
	}
	Fn8678(m, b+1168)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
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
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bw
	p = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bx == 7 {
		goto l
	}
	g = p
m:
	if g == 0 {
		h = p
		goto n
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = aE
n:
	if h == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[2])))
	if int32(uint32(j)>>16) != h {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	q = d + aF
	r = j & 65535
	s = r << 3
	by = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = by
	c8 = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = c8
o:
	l = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = n
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bG
	Fn9876(m, b+1024, b+864, b+848, b+832, b+816)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto i
	}
	if z != 7 {
		goto p
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(c9) == 0 {
		goto i
	}
p:
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bI
	Fn10157(m, b+1152, b+800, 622144, 6096696)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = A
	Fn10157(m, b+1024, b+784, 139696, 6096768)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = C
	aK = Fn10129(m, b+768, 123616, 5)
	a = m.M
	if aK != 0 {
		goto q
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bK
	Fn10157(m, b+1136, b+752, 139696, 6096840)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bM
	aM = Fn10129(m, b+736, 123656, 8)
	a = m.M
	if aM == 0 {
		goto j
	}
q:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bO
	Fn10157(m, b+1024, b+720, 700736, 6096912)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = E
	aO = Fn10129(m, b+704, 700768, 7)
	a = m.M
	if aO == 0 {
		goto j
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bQ
	Fn10157(m, b+1024, b+688, 149488, 6096984)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = H
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = G
	Fn9887(m, b+1024, b+672, b+656)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
j:
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bU
	Fn10157(m, b+1024, b+640, 132312, 6097056)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = I
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bV
	if base.I32_wrap_i64(I) == 7 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = 4607182418800017408
s:
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bX
	Fn10157(m, b+1120, b+624, 132312, 6097128)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bZ
	Fn10157(m, b+1072, b+608, 111736, 6097200)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b3
	Fn9886(m, b+1024, b+592, b+576)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = b5
t:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b9
	Fn10157(m, b+1024, b+560, 622144, 6097272)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = J
	Fn10157(m, b+1024, b+544, 139696, 6097344)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = L
	aX = Fn10129(m, b+528, 132312, 5)
	a = m.M
	if aX == 0 {
		goto k
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(O+-1) {
		goto u
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) != 1 {
		goto d
	}
k:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(aq+-1) {
		goto v
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) != 1 {
		goto e
	}
c:
	Fn9120(m, b+1024, 2)
	a = m.M
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c1
	dg = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	i = d + base.I32_trunc_sat_f64_u(dg)
	bq = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(bq)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4695741345908654080
	br = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(br)
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	if y != 0 {
		goto w
	}
	bs = Fn10115(m, 893488)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(bs)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b))) = c4
	Fn9394(m, b+1024, b+16, 2611248, b)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	f = b + 1120
f:
	c5 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c6
	m.G0 = b + 3216
	return
a:
	return
l:
	g = base.I32_trunc_sat_f64_u(c7)
	goto m
h:
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bA
	Fn9162(m, b+1024, b+880, 872136, 6096624)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto o
x:
	Fn10017(m, 42, 96824)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 96968)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 2
	da = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	t = base.I32_trunc_sat_f64_u(da)
	if t != 0 {
		goto y
	}
	av = float64(0)
z:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = av
	if t == 0 {
		goto t
	}
	goto s
y:
	av = float64(1)
	goto z
d:
	u = 0
	v = Fn10106(m, u, 2)
	a = m.M
	k = d + v
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cd
	Fn10157(m, b+1024, b+496, 622144, 6097416)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = P
	Fn10157(m, b+1024, b+480, 142488, 6097488)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ay = base.F64_convert_i32_u(v)
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = ay
	R = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = S
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = R
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ce
	Fn9212(m, b+1024, b+464, b+448)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = ay
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if a2 == 0 {
		goto A
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = V
	W = 4687831596697387008
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = W
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = X
	Fn9303(m, b+1040, b+432, b+416, 2099370986)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Y = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = Y
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Z
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ci
	Fn9870(m, b+1024, b+400, b+384, b+368)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ck
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	if a6 != 0 {
		goto C
	}
	db = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.I32_trunc_sat_f64_u(db) == 0 {
		goto b
	}
C:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cq
	Fn10157(m, b+1024, b+320, 139696, 6097560)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ac
	a8 = Fn10129(m, b+304, 622144, 8)
	a = m.M
	if a8 == 0 {
		goto b
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cs
	Fn10157(m, b+1024, b+288, 622144, 6097632)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	Fn10157(m, b+1024, b+272, 139696, 6097704)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ag
	bb = Fn10129(m, b+256, 123616, 5)
	a = m.M
	if bb == 0 {
		goto b
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cu
	Fn10157(m, b+1024, b+240, 622144, 6097776)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	Fn10157(m, b+1024, b+224, 149488, 6097848)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ak
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cv
	if base.I32_wrap_i64(ak) != 7 {
		goto b
	}
	dc = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.I32_trunc_sat_f64_u(dc) != 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if be == 0 {
		goto D
	}
	al = 4686542969069633536
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = am
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	Fn9303(m, b+1024, b+208, b+192, 394662465)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cz
	Fn9881(m, b+1024, b+176, b+160)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cB
b:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cH
	w = 2
	Fn9120(m, b+1024, w)
	a = m.M
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cJ
	dd = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	e = d + base.I32_trunc_sat_f64_u(dd)
	bi = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bi)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4695741552067084288
	de = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = de
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(cK)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	if x != 0 {
		goto E
	}
	bj = Fn10115(m, 893456)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(bj)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cN
	Fn9394(m, b+1024, b+128, 2611176, b+112)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	f = b + 1072
	goto f
u:
	if O == 0 {
		goto d
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cb
	aY = Fn10003(m, b+512)
	a = m.M
	if aY != 0 {
		goto k
	}
	goto d
A:
	aa = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aa
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ab
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ab
	Fn8722(m, b+1024, b+352, b+336)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = co
	goto B
D:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cD
	Fn8734(m, b+1024, b+144)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cF
	goto b
E:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(x)
	f = b + 1072
	goto f
e:
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cR
	Fn10157(m, b+1024, b+80, 132312, 6097920)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = o
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cS
	if o == 0 {
		goto c
	}
	if o != 7 {
		goto F
	}
	df = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.I32_trunc_sat_f64_u(df) == 0 {
		goto c
	}
F:
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cU
	Fn10157(m, b+1024, b+64, 132312, 6097992)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ar
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cV
	if base.I32_wrap_i64(ar) == 0 {
		goto x
	}
	as = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = as
	at = 2
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = at
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	Fn9166(m, b+1024, b+48, 700752, b+32, 6098064, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cZ
	goto c
v:
	if aq == 0 {
		goto e
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cP
	bm = Fn10003(m, b+96)
	a = m.M
	if bm != 0 {
		goto c
	}
	goto e
w:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(y)
	f = b + 1120
	goto f
}
func Fn1814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, b, N, O, P, Q, k, d, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var c, ao, ap, aq, ar, l, n, as, at, au, av, aw, ax, ay, az, aA int64
	var aB, aC, aD, o, aE, aF, aG, aH, aI, aJ, e, aK, aL, aM, aN, aO int64
	var aP, aQ, f, aR, aS, aT, p, q, aU, aV, aW, aX, g, aY, aZ, a0 int64
	var r, s, a1, a2, a3, a4, h, a5, a6, a7, a8, a9, ba, bb, i, bc int64
	var bd, be, bf, bg, bh, bi, j, bj, bk, bl, t, u, bm, bn, bo, bp int64
	var bq, br int64
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K float64
	L = m.G0
	b = L - 4736
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(N-(b+624)) < 131073 {
		goto k
	}
	Fn8678(m, b+624)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ap
	Fn10157(m, b+608, b+496, 139696, 6152712)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ar
	Fn10157(m, b+576, b+480, 139696, 6152784)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+608))
	l = *(*int64)(unsafe.Add(a, uint32(b)+584))
	w = *(*float64)(unsafe.Add(a, uint32(b)+576))
	n = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if n != 1 {
		goto v
	}
	if l != 1 {
		goto b
	}
	if base.F64_ne(v, w) != 0 {
		goto b
	}
d:
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aD
	Fn1815(m, b+608, b+400, b+384)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(o+-1) {
		goto w
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+608))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) != 1 {
		goto e
	}
l:
	e = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	aK = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aK
	if 1 < uint64(e+-1) {
		goto x
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+608))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto f
	}
m:
	f = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f
	aR = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aR
	if 1 < uint64(f+-1) {
		goto y
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+592))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) != 1 {
		goto g
	}
n:
	g = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = g
	aY = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aY
	if 1 < uint64(g+-1) {
		goto z
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+576))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) != 1 {
		goto h
	}
o:
	h = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a5
	if 1 < uint64(h+-1) {
		goto A
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+560))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) != 1 {
		goto i
	}
p:
	i = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = i
	bc = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bc
	if 1 < uint64(i+-1) {
		goto B
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+544))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) != 1 {
		goto j
	}
q:
	j = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	bj = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bj
	if 1 < uint64(j+-1) {
		goto C
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+528))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) != 1 {
		goto c
	}
r:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
D:
	m.G0 = b + 4736
	return
a:
	return
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto D
v:
	k = base.I32_wrap_i64(l)
	d = base.I32_wrap_i64(n)
	if d&-129 != 67 {
		goto E
	}
	if k&-129 == 67 {
		goto F
	}
E:
	if d != k {
		goto b
	}
	if d != 4 {
		goto G
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = av
	R = Fn10146(m, b+464, b+448)
	a = m.M
	if R != 0 {
		goto b
	}
	goto d
G:
	if base.I32_trunc_sat_f64_u(v) != base.I32_trunc_sat_f64_u(w) {
		goto b
	}
	goto d
F:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = az
	S = Fn10130(m, b+432, b+416)
	a = m.M
	if S != 0 {
		goto d
	}
	goto b
e:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aJ
	Fn1816(m, b+608, l1, b+352, b+336)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto l
w:
	if o == 0 {
		goto e
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aF
	U = Fn10003(m, b+368)
	a = m.M
	if U != 0 {
		goto l
	}
	goto e
f:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aQ
	Fn1817(m, b+592, b+304, b+288)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto m
x:
	if e == 0 {
		goto f
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aM
	W = Fn10003(m, b+320)
	a = m.M
	if W != 0 {
		goto m
	}
	goto f
g:
	if 33030144 <= uint32(b+2688) {
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+2688)) < 131073 {
		goto s
	}
	Fn8678(m, b+2688)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
s:
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = p
	q = 4693366194634227712
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = q
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	Fn1818(m, b+576, b+256, b+240, b+224)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto n
y:
	if f == 0 {
		goto g
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aT
	Y = Fn10003(m, b+272)
	a = m.M
	if Y != 0 {
		goto n
	}
	goto g
h:
	if 33030144 <= uint32(b+2688) {
		goto t
	}
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ad-(b+2688)) < 131073 {
		goto t
	}
	Fn8678(m, b+2688)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
t:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = r
	s = 4695510448466821120
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = s
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	Fn1818(m, b+560, b+192, b+176, b+160)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto o
z:
	if g == 0 {
		goto h
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a0
	ac = Fn10003(m, b+208)
	a = m.M
	if ac != 0 {
		goto o
	}
	goto h
i:
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bb
	Fn1819(m, b+544, b+128, b+112)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto p
A:
	if h == 0 {
		goto i
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a7
	ag = Fn10003(m, b+144)
	a = m.M
	if ag != 0 {
		goto p
	}
	goto i
j:
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	Fn1820(m, b+528, l1, b+80, b+64)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto q
B:
	if i == 0 {
		goto j
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	ai = Fn10003(m, b+96)
	a = m.M
	if ai != 0 {
		goto q
	}
	goto j
c:
	if 33030144 <= uint32(b+2688) {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(al-(b+2688)) < 131073 {
		goto u
	}
	Fn8678(m, b+2688)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
u:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = t
	u = 4681506106302791680
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = u
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn1818(m, b+512, b+32, b+16, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto r
C:
	if j == 0 {
		goto c
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bl
	ak = Fn10003(m, b+48)
	a = m.M
	if ak != 0 {
		goto r
	}
	goto c
	goto c
}
func Fn1816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, n, o, p int32
	var c, q, r, s, t, u, v, w, x, y, z, d, e, A, B, C int64
	var D, E, F int64
	f = m.G0
	b = f - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	Fn10157(m, b+176, b+112, 139696, 6153144)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	j = Fn10129(m, b+96, 135696, 8)
	a = m.M
	if j == 0 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn10157(m, b+160, b+80, 139696, 6153216)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	l = Fn10129(m, b+64, 135696, 8)
	a = m.M
	if l != 0 {
		goto e
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
c:
	m.G0 = b + 2240
	return
a:
	return
e:
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	Fn10157(m, b+128, b+48, 5712, 6153288)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	e = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	Fn10157(m, b+144, b+32, 5712, 6153360)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	Fn1814(m, l0, l1, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, A, B, C, D, E, F, G, H, I, J, l, h int32
	var K, L, e, N, O, n, i, P, Q, f int32
	var c, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, ah, ai, o, aj, ak, al, am, an, ao, ap, aq, j, ar, p, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, q, r, aE, aF, aG int64
	var aH, aI, aJ, aK, aL int64
	var g, k, s, t, u, v, w, d float64
	x = m.G0
	b = x - 2480
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(y-(b+416)) < 131073 {
		goto e
	}
	Fn8678(m, b+416)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	Fn10157(m, b+400, b+320, 139696, 6154368)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = U
	g = float64(0)
	B = Fn10129(m, b+304, 136568, 8)
	a = m.M
	if B == 0 {
		d = g
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = W
	Fn10157(m, b+384, b+288, 139696, 6154440)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Y
	D = Fn10129(m, b+272, 136568, 8)
	a = m.M
	if D == 0 {
		d = g
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	Fn10157(m, b+2464, b+256, 163968, 6154512)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	Fn10157(m, b+368, b+240, 163968, 6154584)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	Fn1814(m, b+2464, l1, b+224, b+208)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if 1 < uint64(o+-1) {
		goto g
	}
	k = float64(0)
	s = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	if base.F64_gt(s, k)|base.F64_lt(s, k) == 1 {
		goto f
	}
	d = k
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 2480
	return
a:
	return
f:
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	Fn10157(m, b+2464, b+176, 296896, 6154656)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	Fn10157(m, b+2464, b+160, 296896, 6154728)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ar
	t = *(*float64)(unsafe.Add(a, uint32(b)+384))
	u = *(*float64)(unsafe.Add(a, uint32(b)+368))
	p = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if p != 1 {
		goto h
	}
	e = base.B2i32(j == 1) & base.F64_eq(t, u)
d:
	if e != 0 {
		goto i
	}
	d = base.F64_convert_i32_u(e)
	goto b
g:
	if o == 0 {
		d = g
		goto b
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	H = Fn10003(m, b+192)
	a = m.M
	if H == 0 {
		d = g
		goto b
	}
	goto f
h:
	l = base.I32_wrap_i64(j)
	h = base.I32_wrap_i64(p)
	if h&-129 != 67 {
		goto j
	}
	if l&-129 == 67 {
		as = *(*int64)(unsafe.Add(a, uint32(b)+392))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
		at = *(*int64)(unsafe.Add(a, uint32(b)+384))
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
		au = *(*int64)(unsafe.Add(a, uint32(b)+368))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
		av = *(*int64)(unsafe.Add(a, uint32(b)+376))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
		K = Fn10130(m, b+112, b+96)
		a = m.M
		e = K
		goto d
	}
j:
	if h != l {
		d = float64(0)
		goto b
	}
	if h == 4 {
		aw = *(*int64)(unsafe.Add(a, uint32(b)+392))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
		ax = *(*int64)(unsafe.Add(a, uint32(b)+384))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
		ay = *(*int64)(unsafe.Add(a, uint32(b)+368))
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
		az = *(*int64)(unsafe.Add(a, uint32(b)+376))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
		L = Fn10146(m, b+144, b+128)
		a = m.M
		e = base.B2i32(L == 0)
		goto d
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(t) == base.I32_trunc_sat_f64_u(u))
	goto d
i:
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	Fn10157(m, b+352, b+80, 638096, 6154800)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	Fn10157(m, b+336, b+64, 638096, 6154872)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+352))
	q = *(*int64)(unsafe.Add(a, uint32(b)+344))
	w = *(*float64)(unsafe.Add(a, uint32(b)+336))
	r = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if r != 1 {
		goto k
	}
	f = base.B2i32(q == 1) & base.F64_eq(v, w)
c:
	d = base.F64_convert_i32_s(f)
	goto b
k:
	n = base.I32_wrap_i64(q)
	i = base.I32_wrap_i64(r)
	if i&-129 != 67 {
		goto l
	}
	if n&-129 == 67 {
		aE = *(*int64)(unsafe.Add(a, uint32(b)+360))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
		aF = *(*int64)(unsafe.Add(a, uint32(b)+352))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
		aG = *(*int64)(unsafe.Add(a, uint32(b)+336))
		*(*int64)(unsafe.Add(a, uint32(b))) = aG
		aH = *(*int64)(unsafe.Add(a, uint32(b)+344))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
		P = Fn10130(m, b+16, b)
		a = m.M
		f = P
		goto c
	}
l:
	if i != n {
		f = 0
		goto c
	}
	if i == 4 {
		aI = *(*int64)(unsafe.Add(a, uint32(b)+360))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
		aJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
		aK = *(*int64)(unsafe.Add(a, uint32(b)+336))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
		aL = *(*int64)(unsafe.Add(a, uint32(b)+344))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
		Q = Fn10146(m, b+48, b+32)
		a = m.M
		f = base.B2i32(Q == 0)
		goto c
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(v) == base.I32_trunc_sat_f64_u(w))
	goto c
}
func Fn2078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ap, b, aq, ar, j, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, i, aE, aF, aG, aH, aI, aJ, aK, f, k, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, l, n, aY, aZ, a0, a1, a2, o int32
	var d, p, a3, a4, a5, q, g, r, a6, a7 int32
	var c, a8, a9, ba, bb, s, t, u, v, bc, bd, w, x, be, bf, bg int64
	var bh, bi, bj, bk, bl, y, bm, bn, bo, bp, bq, br, z, A, bs, bt int64
	var bu, bv, bw, bx, by, bz, B, C, D, E, bA, bB, F, G, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, H, I, bK, bL, bM, bN, bO, bP, J, K int64
	var bQ, bR, bS, bT, bU, bV, L, bW, bX, bY, bZ, b0, b1, N, b2, b3 int64
	var O, P, b4, b5, Q, R, S, b6, b7, b8, T, U, b9, ca, V, W int64
	var cb, cc, cd, ce, cf, cg, X, ch, ci, cj, Y, ck, cl, cm, cn, Z int64
	var e, co, cp, cq, cr, cs, ct, cu, aa, ab, ac, ad, ae, af, cv, cw int64
	var cx, cy, cz, cA, cB, cC, cD, cE, ag, cF, cG, cH, h, cI, cJ, cK int64
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, ah, cY, cZ int64
	var c0 int64
	var c1, ai, aj, c2, ak, al, c3, c4, c5, c6, am, an, ao, c7, c8, c9 float64
	var da, db, dc, dd, de float64
	ap = m.G0
	b = ap - 3552
	m.G0 = b
	if 33030144 <= uint32(b+1504) {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aq-(b+1504)) < 131073 {
		goto d
	}
	Fn8678(m, b+1504)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = 4689207498060595200
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j == 81 {
		goto n
	}
	if j != 72 {
		goto o
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	c1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	au = *(*int32)(unsafe.Add(a, uint32(at+base.I32_trunc_sat_f64_u(c1))+12))
	if au == as {
		goto p
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bb
	Fn10157(m, b+1424, b+800, 97264, 3667992)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = s
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = v
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bc
	Fn9870(m, b+1440, b+784, b+768, b+752)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
q:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bj
e:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bJ
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+1496))
	if i < 6 {
		goto b
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(c2) == 0) != 0 {
		goto b
	}
	if i|128 == 195 {
		goto b
	}
	H = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = I
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = I
	Fn9293(m, b+1200, b+640, b+624)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bN
r:
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = J
	K = 4689207772938502144
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = J
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bR
	Fn9233(m, b+1488, b+608, b+592)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bV
	Fn9889(m, b+1072, b+576, b+560)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(L+-1) {
		goto s
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto f
	}
g:
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b1
	Fn2079(m, b+1392, b+528, b+512)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if N == 0 {
		goto h
	}
	if N != 7 {
		goto t
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	if base.I32_trunc_sat_f64_u(c3) == 0 {
		goto h
	}
t:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b3
	Fn10157(m, b+1200, b+496, 261248, 3668064)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = O
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b5
	Fn10157(m, b+1200, b+480, 125304, 3668136)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(l1)
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	k = f + l1
	S = int64(*(*uint8)(unsafe.Add(a, uint32(k)+48)))
	c4 = *(*float64)(unsafe.Add(a, uint32(k)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = S
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b6
	Fn10157(m, l0, b+464, 6328, 3668208)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = b8
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = U
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ca
	Fn10157(m, b+1200, b+448, 125304, 3668280)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = V
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cb
	Fn9870(m, b+1296, b+432, b+416, b+400)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cg
	Fn10157(m, b+1200, b+384, 221424, 3668352)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if X == 0 {
		goto i
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	if X != 7 {
		goto u
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	if base.I32_trunc_sat_f64_u(c6) == 0 {
		goto i
	}
u:
	ci = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cj
	Fn10157(m, b+1280, b+368, 221344, 3668424)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if 1 < uint64(Y+-1) {
		goto v
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto j
	}
k:
	l = 0
	n = Fn10106(m, l, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+n))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(n)
w:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cu
	Fn9891(m, b+1200, b+256, b+240)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ab
	ac = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ac
	ad = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ad
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ae
	af = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	Fn8869(m, b+1200, b+224, b+208, b+192)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	cw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cx
	Fn10157(m, b+1200, b+176, 221368, 3668568)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	cz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cA
	Fn10157(m, b+1200, b+160, 211232, 3668640)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	cC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cD
	Fn10157(m, b+1200, b+144, 221392, 3668712)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	da = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	o = 5
	Fn9120(m, b+1232, o)
	a = m.M
	db = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	d = f + base.I32_trunc_sat_f64_u(db)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(cB)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ch)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(cv)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(cy)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(cE)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = c7
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = c5
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = c8
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = c9
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = da
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
	if p != 0 {
		goto x
	}
	a3 = Fn10115(m, 318096)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(a3)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cH
	Fn9394(m, b+1200, b+128, 2228640, b+112)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
y:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = h
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cP
	Fn9933(m, b+1344, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cT
	q = 2
	Fn9120(m, b+1200, q)
	a = m.M
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cV
	dc = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = f + base.I32_trunc_sat_f64_u(dc)
	dd = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = dd
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(cW)
	de = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = de
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(cX)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	if r != 0 {
		goto z
	}
	a6 = Fn10115(m, 318168)
	a = m.M
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(a6)
	cY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b))) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn9394(m, b+1200, b+16, 2228712, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
A:
	m.G0 = b + 3552
	return
a:
	return
l:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bH
	goto e
c:
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = F
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = G
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bC
	Fn9179(m, b+1200, b+832, b+816)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bF
	goto l
o:
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bz
	Fn10157(m, b+1328, b+704, 97264, 6211896)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = E
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bA
	Fn9870(m, b+1456, b+688, b+672, b+656)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto e
n:
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bl
	Fn8778(m, b+1168, b+928)
	a = m.M
	y = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if 1 < uint64(y+-1) {
		goto B
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto m
	}
	goto c
p:
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = w
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = x
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = be
	Fn9192(m, b+1200, b+736, b+720)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bh
	goto q
m:
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = br
	Fn10157(m, b+1312, b+896, 97264, 6211824)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = z
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = A
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bu
	Fn9870(m, b+1408, b+880, b+864, b+848)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto l
B:
	if y == 0 {
		goto c
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bn
	ay = Fn10003(m, b+912)
	a = m.M
	if ay == 0 {
		goto c
	}
	goto m
b:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bP
	goto r
s:
	if L == 0 {
		goto g
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bX
	aH = Fn10003(m, b+544)
	a = m.M
	if aH != 0 {
		goto f
	}
	goto g
i:
	Fn10017(m, 42, 97192)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 96968)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cn
	Fn10157(m, b+1248, b+336, 221344, 3668496)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, _consts[7]))
	if aS != 0 {
		ao = float64(87744)
		goto C
	}
	aT = Fn9340(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ao = base.F64_convert_i32_u(aT)
C:
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = ao
	Z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = Z
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Z
	co = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cq
	Fn9128(m, b+1264, b+320, b+304, b+288, b+272)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto w
v:
	if Y == 0 {
		goto k
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cl
	aQ = Fn10003(m, b+352)
	a = m.M
	if aQ == 0 {
		goto k
	}
	goto j
x:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(p)
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(r)
	goto A
}
func Fn2114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aV, b, aW, aX, J, c, e, aY, f, A, aZ, K, L, N, a0, a1 int32
	var a2, a3, O, g, a4, h, B, a5, P, Q, R, a6, a7, a8, S, i int32
	var a9, j, C, ba, T, U, V, bb, W, bc, bd, X, k, be, l, D int32
	var bf, Y, Z, aa, bg, bh, ab, n, bi, o, E, bj, ac, ad, ae, bk int32
	var af, p, bl, q, F, bm, ag, ah, ai, bn, bo, bp, aj, r, bq, s int32
	var G, br, ak, al, am, bs, an, bt, bu, ao, t, bv, u, H, bw, ap int32
	var aq, ar, bx, by, as, v, bz, w, I, bA, at, au, av, bB, x, bC int32
	var bD, y, bE, bF, z, bG, aw, bH, bI, bJ, bK int32
	var d, bL, bM, bN, bO, ax, ay, bP, bQ, bR, bS, bT, bU, bV, bW, az int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, aA, aB, b5, b6, aC, b7, b8, b9 int64
	var ca, cb, cc, cd, ce, cf, cg, aD, ch, ci, cj, ck, cl, cm, cn, co int64
	var cp, cq, cr, cs, ct, aE, aF, cu, cv, cw, cx, cy, cz, cA, cB, cC int64
	var cD, cE, cF, aG, aH, cG, cH, aI, cI, cJ, cK, cL, cM, cN, cO, cP int64
	var cQ, cR, aJ, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int64
	var aK, aL, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di int64
	var dj, dk, dl, dm, aM, dn, do, dp, aN, dq, dr, ds, dt, aO, du, dv int64
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI int64
	var dJ, dK, aP, aQ, dL, dM, aR, aS, dN, dO, dP, dQ, dR, dS, dT, dU float64
	var dV, aT, aU, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 float64
	aV = m.G0
	b = aV - 3152
	m.G0 = b
	if 33030144 <= uint32(b+1088) {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aW-(b+1088)) < 131073 {
		goto d
	}
	Fn8678(m, b+1088)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
	J = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bL == 7 {
		goto r
	}
	e = J
s:
	if e == 0 {
		f = J
		goto t
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aY
t:
	if f == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[8])))
	if int32(uint32(A)>>16) != f {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	K = c + aZ
	L = A & 65535
	N = L << 3
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bM
	dK = *(*float64)(unsafe.Add(a, uint32(K+N+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = dK
u:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ay
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bW
	Fn9933(m, b+944, b+800, b+784, b+768, b+752, b+736)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(az+-1) {
		goto v
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) == 1 {
		goto f
	}
g:
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dm
	Fn10155(m, b+1040, b+176, 245448, 3320016, 1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	y = c + l1
	d3 = *(*float64)(unsafe.Add(a, uint32(y)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = d3
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(y)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aM
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dn
	Fn10157(m, b+992, b+160, 241672, 3320088)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dp
	d4 = *(*float64)(unsafe.Add(a, uint32(y)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = d4
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(y)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ds
	Fn9878(m, b+864, b+144, b+128)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	dt = *(*int64)(unsafe.Add(a, uint32(b)+872))
	Fn9120(m, b+960, 2)
	a = m.M
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+960))
	z = c + base.I32_trunc_sat_f64_u(d6)
	*(*uint8)(unsafe.Add(a, uint32(z)+16)) = uint8(dt)
	*(*float64)(unsafe.Add(a, uint32(z)+24)) = d5
	bG = 1
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(bG)
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	if aw != 0 {
		goto w
	}
	bH = Fn10115(m, 291568)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(bH)
	aO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	du = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dw
	Fn9394(m, b+3136, b+112, 2219496, b+96)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
x:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dz
	dD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dG
	Fn9933(m, b+832, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = dI
	Fn10015(m, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
r:
	e = base.I32_trunc_sat_f64_u(dJ)
	goto s
e:
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bO
	Fn9162(m, b+3136, b+816, 291448, 3319224)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto u
f:
	bZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b0
	a3 = Fn10129(m, b+704, 265576, 4)
	a = m.M
	if a3 == 0 {
		goto y
	}
	O = 0
	dL = *(*float64)(unsafe.Add(a, uint32(l2)))
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b1 == 7 {
		goto z
	}
	g = O
A:
	if g == 0 {
		h = O
		goto B
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = a4
B:
	if h == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[10])))
	if int32(uint32(B)>>16) != h {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	P = c + a5
	Q = B & 65535
	R = Q << 3
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = b2
	dM = *(*float64)(unsafe.Add(a, uint32(P+R+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = dM
C:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aA
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b6
	Fn9881(m, b+928, b+672, b+656)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if 1 < uint64(aC+-1) {
		goto D
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+928))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) != 1 {
		goto b
	}
i:
	X = 0
	dQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cq == 7 {
		goto E
	}
	k = X
F:
	if k == 0 {
		l = X
		goto G
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = be
G:
	if l == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[11])))
	if int32(uint32(D)>>16) != l {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	Y = c + bf
	Z = D & 65535
	aa = Z << 3
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = cr
	dR = *(*float64)(unsafe.Add(a, uint32(Y+aa+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = dR
H:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aE
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cv
	Fn9881(m, b+3136, b+512, b+496)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ab = 0
	dS = *(*float64)(unsafe.Add(a, uint32(l2)))
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cw == 7 {
		goto I
	}
	n = ab
J:
	if n == 0 {
		o = ab
		goto K
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bi
K:
	if o == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[12])))
	if int32(uint32(E)>>16) != o {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ac = c + bj
	ad = E & 65535
	ae = ad << 3
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = cx
	dT = *(*float64)(unsafe.Add(a, uint32(ac+ae+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = dT
L:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = 4681751297395785728
	x = b + 912
M:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dk
	Fn9876(m, l0, b+240, b+224, b+208, b+192)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	m.G0 = b + 3152
	return
v:
	if az == 0 {
		goto g
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bY
	a2 = Fn10003(m, b+720)
	a = m.M
	if a2 == 0 {
		goto g
	}
	goto f
y:
	af = 0
	dU = *(*float64)(unsafe.Add(a, uint32(l2)))
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cC == 7 {
		goto N
	}
	p = af
O:
	if p == 0 {
		q = af
		goto P
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bl
P:
	if q == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[13])))
	if int32(uint32(F)>>16) != q {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ag = c + bm
	ah = F & 65535
	ai = ah << 3
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = cD
	dV = *(*float64)(unsafe.Add(a, uint32(ag+ai+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = dV
Q:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aG
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cH
	Fn9881(m, b+896, b+448, b+432)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if 1 < uint64(aI+-1) {
		goto R
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+896))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) != 1 {
		goto c
	}
m:
	ao = 0
	dZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c1 == 7 {
		goto S
	}
	t = ao
T:
	if t == 0 {
		u = ao
		goto U
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bv
U:
	if u == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[14])))
	if int32(uint32(H)>>16) != u {
		goto n
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ap = c + bw
	aq = H & 65535
	ar = aq << 3
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = c2
	d0 = *(*float64)(unsafe.Add(a, uint32(ap+ar+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = d0
V:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aK
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c6
	Fn9881(m, b+3136, b+288, b+272)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	as = 0
	d1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c7 == 7 {
		goto W
	}
	v = as
X:
	if v == 0 {
		w = as
		goto Y
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = bz
Y:
	if w == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[15])))
	if int32(uint32(I)>>16) != w {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	at = c + bA
	au = I & 65535
	av = au << 3
	c8 = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = c8
	d2 = *(*float64)(unsafe.Add(a, uint32(at+av+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = d2
Z:
	db = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = 4681783732988805120
	x = b + 880
	goto M
z:
	g = base.I32_trunc_sat_f64_u(dL)
	goto A
h:
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b4
	Fn9162(m, b+3136, b+688, 291488, 3319296)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto C
b:
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ca
	S = 0
	dN = *(*float64)(unsafe.Add(a, uint32(l2)))
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cb == 7 {
		goto aa
	}
	i = S
ab:
	if i == 0 {
		j = S
		goto ac
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = a9
ac:
	if j == 0 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[16])))
	if int32(uint32(C)>>16) != j {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	T = c + ba
	U = C & 65535
	V = U << 3
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = cc
	dO = *(*float64)(unsafe.Add(a, uint32(T+V+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = dO
ad:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cg
	W = c + l1
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(W)+144)))
	dP = *(*float64)(unsafe.Add(a, uint32(W)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aD
	ch = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ch
	Fn10157(m, b+976, b+608, 241648, 3319440)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	cm = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ck
	co = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cp
	Fn9876(m, b+3136, b+592, b+576, b+560, b+544)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto i
D:
	if aC == 0 {
		goto b
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b8
	a8 = Fn10003(m, b+640)
	a = m.M
	if a8 != 0 {
		goto i
	}
	goto b
aa:
	i = base.I32_trunc_sat_f64_u(dN)
	goto ab
p:
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ce
	Fn9162(m, b+3136, b+624, 245448, 3319368)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto ad
E:
	k = base.I32_trunc_sat_f64_u(dQ)
	goto F
j:
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ct
	Fn9162(m, b+3136, b+528, 291536, 3319512)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto H
I:
	n = base.I32_trunc_sat_f64_u(dS)
	goto J
k:
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cz
	Fn9162(m, b+3136, b+480, 245008, 3319584)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto L
N:
	p = base.I32_trunc_sat_f64_u(dU)
	goto O
l:
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cF
	Fn9162(m, b+3136, b+464, 291488, 3319656)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto Q
c:
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cL
	aj = 0
	dW = *(*float64)(unsafe.Add(a, uint32(l2)))
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cM == 7 {
		goto ae
	}
	r = aj
af:
	if r == 0 {
		s = aj
		goto ag
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bq
ag:
	if s == 0 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[17])))
	if int32(uint32(G)>>16) != s {
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ak = c + br
	al = G & 65535
	am = al << 3
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = cN
	dX = *(*float64)(unsafe.Add(a, uint32(ak+am+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = dX
ah:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cR
	an = c + l1
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(an)+144)))
	dY = *(*float64)(unsafe.Add(a, uint32(an)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aJ
	cS = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cS
	Fn10157(m, b+976, b+384, 242336, 3319800)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	cX = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cV
	cZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c0
	Fn9876(m, b+3136, b+368, b+352, b+336, b+320)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto m
R:
	if aI == 0 {
		goto c
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cJ
	bp = Fn10003(m, b+416)
	a = m.M
	if bp != 0 {
		goto m
	}
	goto c
ae:
	r = base.I32_trunc_sat_f64_u(dW)
	goto af
q:
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cP
	Fn9162(m, b+3136, b+400, 245448, 3319728)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto ah
S:
	t = base.I32_trunc_sat_f64_u(dZ)
	goto T
n:
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c4
	Fn9162(m, b+3136, b+304, 291536, 3319872)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto V
W:
	v = base.I32_trunc_sat_f64_u(d1)
	goto X
o:
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = da
	Fn9162(m, b+3136, b+256, 245008, 3319944)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto Z
w:
	*(*uint16)(unsafe.Add(a, uint32(z)+6)) = uint16(aw)
	goto x
}
func Fn3346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ak, b, al, am, e, d, an, ao, ap, aq, q, ar, y, f, as, at int32
	var z, au, av, A, i, B, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, r, aR, aS, C, g int32
	var aT, aU, D, aV, aW, E, j, F, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6 int32
	var c, G, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, l, n, bi int64
	var bj, H, bk, bl, bm, bn, bo, I, J, bp, bq, br, bs, bt, bu, bv int64
	var bw, bx, by, bz, K, bA, L, N, bB, bC, O, P, Q, R, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, S, bN, T, U, V, bO, bP, bQ int64
	var W, X, bR, bS, bT, bU, bV, bW, Y, Z, bX, bY, bZ, b0, b1, b2 int64
	var b3, b4, b5, b6, b7, b8, aa, b9, ab, ac, ca, cb, cc, cd, ad, ae int64
	var ce, cf, cg, ch, k, ci, o, cj, ck, af, cl, cm, cn, co, cp, ag int64
	var ah, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int64
	var h, cF, cG, cH, cI, ai, cJ, s, t, cK, cL, cM, cN, cO, cP, cQ int64
	var cR, cS, cT, cU, cV, cW, cX int64
	var p, cY, u, v, cZ, c0, aj, c1, c2, c3, c4, c5, w, x, c6, c7 float64
	var c8, c9 float64
	_ = a2
	ak = m.G0
	b = ak - 3456
	m.G0 = b
	if 33030144 <= uint32(b+1408) {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(al-(b+1408)) < 131073 {
		goto c
	}
	Fn8678(m, b+1408)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
c:
	c = 0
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
	p = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 37
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l2
	G = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1120)))
	cY = *(*float64)(unsafe.Add(a, uint32(d)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = G
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = a7
	Fn10157(m, b+1360, b+992, 487464, 5307864)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bb
	Fn10157(m, b+1328, b+976, 111688, 5307936)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bd
	Fn10157(m, b+1312, b+960, 97528, 5308008)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bf
	aq = Fn10129(m, b+944, 102208, 10)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_s(aq)
	q = Fn10106(m, 0, 2)
	a = m.M
	bg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bh
	Fn10157(m, b+1280, b+928, 128032, 5308080)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if l == 0 {
		goto f
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	if l != 7 {
		n = l
		v = u
		goto d
	}
	if base.I32_trunc_sat_f64_u(u) != 0 {
		n = l
		v = u
		goto d
	}
f:
	n = 7
	v = float64(0)
d:
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = n
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bi
	y = 3
	Fn9120(m, b+1232, y)
	a = m.M
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	f = e + base.I32_trunc_sat_f64_u(cZ)
	as = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(as)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4688354277037441024
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = c0
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bj)
	at = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(at)
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	if z != 0 {
		goto g
	}
	au = Fn10115(m, 697920)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(au)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = H
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bm
	Fn9394(m, b+1088, b+912, 2459400, b+896)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
h:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bo
	Fn10112(m, q, 0, b+880)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+q))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 72
	aj = base.F64_convert_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = aj
	A = 4
	Fn9120(m, b+1200, A)
	a = m.M
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	i = e + base.I32_trunc_sat_f64_u(c1)
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 122161091
	I = 0
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4694241749487321088
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = aj
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = I
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	if B != 0 {
		goto i
	}
	aw = Fn10115(m, 697960)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(aw)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = J
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = br
	Fn9394(m, b+1088, b+864, 2459472, b+848)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
j:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bz
	Fn9876(m, b+1088, b+832, b+816, b+800, b+784)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = p
	K = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[20]))))
	c2 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = K
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bA
	Fn10157(m, b+1088, b+768, 185096, 5308152)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = L
	bB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bC
	Fn10157(m, b+1088, b+752, 111688, 5308224)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = O
	Fn10157(m, b+1088, b+736, 368, 5308296)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = R
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Q
	Fn9870(m, b+1184, b+720, b+704, b+688)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bI
	Fn10157(m, b+1392, b+672, 111656, 5308368)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bK
	Fn10157(m, b+1376, b+656, 97528, 5308440)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bM
	aF = Fn10129(m, b+640, 102208, 10)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = p
	if aF == 0 {
		goto k
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = c3
	S = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[20]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = S
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bN
	Fn10157(m, b+1088, b+624, 185176, 5308512)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = T
	V = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[20]))))
	c4 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = V
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bO
	Fn10157(m, b+1264, b+608, 185096, 5308584)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bQ
	Fn10157(m, b+1088, b+592, 111656, 5308656)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = W
	Fn10157(m, b+1216, b+576, 368, 5308728)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bW
	Fn9870(m, b+1088, b+560, b+544, b+528)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = Z
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Y
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b2
	Fn9876(m, b+1168, b+512, b+496, b+480, b+464)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM == 0 {
		goto l
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b6
	Fn10004(m, l0, b+448, b+432)
	a = m.M
b:
	m.G0 = b + 3456
	return
a:
	return
g:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(z)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(B)
	goto j
k:
	c5 = *(*float64)(unsafe.Add(a, uint32(d)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = c5
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aa
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b9
	Fn10157(m, b+1088, b+416, 487464, 5308800)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ab
	ca = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cb
	Fn10157(m, b+1296, b+400, 111656, 5308872)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cd
	Fn10157(m, b+1088, b+384, 97528, 5308944)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ad
	aQ = Fn10129(m, b+368, 101888, 16)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_s(aQ)
	r = Fn10106(m, 0, 2)
	a = m.M
	ce = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cf
	Fn10157(m, b+1248, b+352, 111656, 5309016)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ch
	Fn10157(m, b+1088, b+336, 128032, 5309088)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = k
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ci
	if k == 0 {
		goto m
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	if k != 7 {
		o = k
		x = w
		goto e
	}
	if base.I32_trunc_sat_f64_u(w) != 0 {
		o = k
		x = w
		goto e
	}
m:
	o = 7
	x = float64(0)
e:
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = o
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cj
	C = 3
	Fn9120(m, b+1168, C)
	a = m.M
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	g = e + base.I32_trunc_sat_f64_u(c6)
	aT = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aT)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4688354277037441024
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = c7
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(ck)
	aU = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(aU)
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	if D != 0 {
		goto n
	}
	aV = Fn10115(m, 698096)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(aV)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = af
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cn
	Fn9394(m, b+1088, b+320, 2459544, b+304)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
o:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cp
	Fn10112(m, r, 0, b+288)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+r))) = 1
	E = 4
	Fn9120(m, b+1152, E)
	a = m.M
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	j = e + base.I32_trunc_sat_f64_u(c8)
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 122161091
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = ag
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4694243055157379072
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = base.F64_convert_i32_u(r)
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = ag
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	if F != 0 {
		goto p
	}
	aX = Fn10115(m, 698136)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(aX)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ah
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cs
	Fn9394(m, b+1088, b+272, 2459616, b+256)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
q:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cA
	Fn9876(m, b+1088, b+240, b+224, b+208, b+192)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cC
	Fn10157(m, b+1088, b+176, 111656, 5309160)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cE
	a1 = *(*int32)(unsafe.Add(a, _consts[24]))
	a2 = Fn10113(m, a1+7894, l2)
	a = m.M
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cI
	Fn3346(m, b+1136, b+160, l2, b+144, b+128, b+112)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 37
	c9 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = c9
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[20]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cJ
	Fn10157(m, b+1088, b+96, 185176, 5309232)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cP
	Fn9876(m, b+1088, b+80, b+64, b+48, b+32)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cR
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a6 == 0 {
		goto r
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cV
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
l:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b8
	goto b
n:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(D)
	goto o
p:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(F)
	goto q
r:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cX
	goto b
}
func Fn3632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aO, b, aP, aQ, F, c, t, G, f, aR, g, u, aS, H, I, J int32
	var aT, K, aU, aV, L, aW, aX, aY, aZ, v, N, h, a0, i, w, a1 int32
	var O, P, Q, a2, a3, a4, a5, R, j, a6, k, x, a7, S, T, U int32
	var a8, V, a9, ba, W, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, y, X, l, bn, n, z, bo, Y, Z, aa, bp, bq, ab, o, br int32
	var p, A, bs, ac, ad, ae, bt, af, bu, bv, ag, q, bw, r, B, bx int32
	var ah, ai, aj, by, ak, bz, bA int32
	var d, al, bB, bC, bD, bE, bF, bG, bH, C, am, an, bI, bJ, bK, bL int64
	var bM, bN, bO, bP, bQ, bR, bS, ao, bT, bU, bV, bW, D, bX, bY, bZ int64
	var b0, b1, ap, b2, b3, aq, b4, b5, b6, b7, e, ar, b8, b9, ca, cb int64
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int64
	var as, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, at int64
	var cW, cX, cY, cZ, c0, c1, c2, c3, au, av, aw, ax, c4, c5, c6, c7 int64
	var c8, c9, da, db, dc, ay, dd, de, az, aA, df, dg, dh, di, dj, dk int64
	var dl, dm, dn, do, dp, dq, dr, E, aB, aC, ds, dt, du, dv, dw, aD int64
	var dx, dy, dz, dA, aE, aF, aG, s, dB, dC, aH, aI, dD, dE, aJ, dF float64
	var dG, dH, aK, aL, aM, aN, dI, dJ, dK, dL, dM, dN float64
	aO = m.G0
	b = aO - 3088
	m.G0 = b
	if 33030144 <= uint32(b+1040) {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aP-(b+1040)) < 131073 {
		goto d
	}
	Fn8678(m, b+1040)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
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
	F = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	t = Fn10114(m, F, 1)
	a = m.M
	G = c + t
	dx = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(G)+8)) = dx
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(G)+16)) = uint8(al)
	if uint32(base.I32_wrap_i64(al)) < 3 {
		goto r
	}
	Fn10056(m, t)
	a = m.M
r:
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bC
	dy = *(*float64)(unsafe.Add(a, uint32(l2)))
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bD == 7 {
		goto s
	}
	f = 0
t:
	if f == 0 {
		g = F
		goto u
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aR
u:
	if g == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[25])))
	if int32(uint32(u)>>16) != g {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	H = c + aS
	I = u & 65535
	J = I << 3
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	K = H + J + u&65528 + 8
	C = bE
v:
	dz = *(*float64)(unsafe.Add(a, uint32(K)))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = C
	am = 4633641066610819072
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = am
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = C
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bJ
	Fn9870(m, b+880, b+784, b+768, b+752)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bM
	Fn10157(m, b+1024, b+736, 97528, 3880032)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bO
	L = Fn10129(m, b+720, 97848, 23)
	a = m.M
	if L != 0 {
		goto w
	}
	s = base.F64_convert_i32_u(L)
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = s
	N = 0
	dB = *(*float64)(unsafe.Add(a, uint32(l2)))
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bT == 7 {
		goto y
	}
	h = N
z:
	if h == 0 {
		i = N
		goto A
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = a0
A:
	if i == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[26])))
	if int32(uint32(w)>>16) != i {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	O = c + a1
	P = w & 65535
	Q = P << 3
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bU
	dC = *(*float64)(unsafe.Add(a, uint32(O+Q+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = dC
B:
	D = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = D
	bX = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bX
	if 1 < uint64(D+-1) {
		goto C
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto g
	}
b:
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c7
	ab = 0
	dK = *(*float64)(unsafe.Add(a, uint32(l2)))
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c8 == 7 {
		goto D
	}
	o = ab
E:
	if o == 0 {
		p = ab
		goto F
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = br
F:
	if p == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[27])))
	if int32(uint32(A)>>16) != p {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ac = c + bs
	ad = A & 65535
	ae = ad << 3
	c9 = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	af = ac + ae + A&65528 + 8
	ay = c9
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ay
	dL = *(*float64)(unsafe.Add(a, uint32(af)))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dL
	dd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = de
	Fn10157(m, b+880, b+128, 135176, 3880896)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aA
	df = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	di = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dh
	dj = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dk
	Fn9876(m, b+880, b+112, b+96, b+80, b+64)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dm
	ag = 0
	dM = *(*float64)(unsafe.Add(a, uint32(l2)))
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dn == 7 {
		goto H
	}
	q = ag
I:
	if q == 0 {
		r = ag
		goto J
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bw
J:
	if r == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[28])))
	if int32(uint32(B)>>16) != r {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ah = c + bx
	ai = B & 65535
	aj = ai << 3
	do = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	ak = ah + aj + B&65528 + 8
	E = do
K:
	dN = *(*float64)(unsafe.Add(a, uint32(ak)))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = E
	aB = 4633922541587529728
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aB
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dt
	Fn9870(m, b+880, b+32, b+16, b)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bA == 0 {
		goto L
	}
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dw
M:
	m.G0 = b + 3088
	return
a:
	return
s:
	f = base.I32_trunc_sat_f64_u(dy)
	goto t
e:
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bG
	Fn9162(m, b+880, b+800, 444056, 3879960)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+888))
	K = b + 880
	C = bH
	goto v
w:
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bQ
	Fn10157(m, b+1008, b+704, 135176, 3880104)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if aX != 72 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 1
	dA = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	aY = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(dA))))
	aE = base.F64_convert_i32_u(aY)
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = aE
	aG = aE
O:
	v = base.F64_eq(aG, float64(1))
j:
	s = base.F64_convert_i32_u(v)
	goto x
P:
	if base.I32_wrap_i64(ao) != 1 {
		v = 0
		goto j
	}
	v = base.B2i32(base.I32_trunc_sat_f64_u(aF) == 1)
	goto j
N:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bS
	Fn9872(m, b+976, b+688)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+976))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if ao != 1 {
		goto P
	}
	aG = aF
	goto O
y:
	h = base.I32_trunc_sat_f64_u(dB)
	goto z
f:
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bW
	Fn9162(m, b+880, b+672, 443848, 3880176)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto B
g:
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b1
	Fn10157(m, b+880, b+640, 128016, 3880248)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if ap == 0 {
		goto b
	}
	if ap != 7 {
		goto Q
	}
	dD = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.I32_trunc_sat_f64_u(dD) == 0 {
		goto b
	}
Q:
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b3
	Fn10157(m, b+880, b+624, 128040, 3880320)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if aq == 0 {
		goto b
	}
	if aq != 7 {
		goto R
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.I32_trunc_sat_f64_u(dE) == 0 {
		goto b
	}
R:
	aJ = float64(0)
	if base.F64_gt(s, aJ)|base.F64_lt(s, aJ) != 1 {
		goto k
	}
	R = 0
	dF = *(*float64)(unsafe.Add(a, uint32(l2)))
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b4 == 7 {
		goto S
	}
	j = R
T:
	if j == 0 {
		k = R
		goto U
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = a6
U:
	if k == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[29])))
	if int32(uint32(x)>>16) != k {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	S = c + a7
	T = x & 65535
	U = T << 3
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b5
	dG = *(*float64)(unsafe.Add(a, uint32(S+U+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = dG
V:
	e = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = e
	ar = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = e
	if e == 0 {
		goto m
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+976))
	V = base.I32_trunc_sat_f64_u(dH)
	if e != 7 {
		goto W
	}
	if V == 0 {
		goto m
	}
W:
	a9 = *(*int32)(unsafe.Add(a, _consts[24]))
	ba = Fn10113(m, a9+3055, t)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(ba)
	W = base.I32_wrap_i64(e)
	if W == 81 {
		goto X
	}
	if W != 72 {
		goto Y
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+V)+12))
	if bb == 0 {
		goto Z
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b9
	Fn10157(m, b+912, b+432, 296120, 3880608)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	cg = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ce
	Fn9876(m, b+928, b+416, b+400, b+384, b+368)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
aa:
	co = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cp
n:
	at = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(at+-1) {
		goto ab
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aN = float64(0)
	y = base.F64_gt(aM, aN) | base.F64_lt(aM, aN)
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_s(y)
	if y != 0 {
		goto b
	}
k:
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cZ
	X = 0
	dI = *(*float64)(unsafe.Add(a, uint32(l2)))
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c0 == 7 {
		goto ad
	}
	l = X
ae:
	if l == 0 {
		n = X
		goto af
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bn
af:
	if n == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[30])))
	if int32(uint32(z)>>16) != n {
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	Y = c + bo
	Z = z & 65535
	aa = Z << 3
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c1
	dJ = *(*float64)(unsafe.Add(a, uint32(Y+aa+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = dJ
ag:
	au = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = av
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aw
	ax = 4683493473569996800
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = au
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c4
	Fn9870(m, b+992, b+192, b+176, b+160)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
C:
	if D == 0 {
		goto b
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bZ
	a3 = Fn10003(m, b+656)
	a = m.M
	if a3 == 0 {
		goto b
	}
	goto g
S:
	j = base.I32_trunc_sat_f64_u(dF)
	goto T
l:
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b7
	Fn9162(m, b+880, b+608, 443848, 3880392)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto V
p:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cV
	goto n
c:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	cS = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cQ
	Fn9626(m, b+928, b+480, b+464, b+448)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto p
m:
	Fn10017(m, 42, 97192)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cF
	Fn10157(m, b+896, b+304, 296120, 6221688)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cL = *(*int64)(unsafe.Add(a, uint32(l3)))
	cM = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cK
	Fn9876(m, b+944, b+288, b+272, b+256, b+240)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto n
X:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cr
	Fn8778(m, b+848, b+592)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(as+-1) {
		goto ah
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+848))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) == 1 {
		goto q
	}
	goto c
Z:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	cm = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ck
	Fn8725(m, b+928, b+352, b+336, b+320)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto aa
q:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cv
	Fn10157(m, b+912, b+560, 296120, 3880680)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cB = *(*int64)(unsafe.Add(a, uint32(l3)))
	cC = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cA
	Fn9876(m, b+928, b+544, b+528, b+512, b+496)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto p
ah:
	if as == 0 {
		goto c
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ct
	bf = Fn10003(m, b+576)
	a = m.M
	if bf == 0 {
		goto c
	}
	goto q
ab:
	if at == 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+992)) = 0
		goto k
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cX
	bm = Fn10003(m, b+224)
	a = m.M
	y = bm
	goto ac
ad:
	l = base.I32_trunc_sat_f64_u(dI)
	goto ae
o:
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c3
	Fn9162(m, b+880, b+208, 444136, 3880752)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto ag
D:
	o = base.I32_trunc_sat_f64_u(dK)
	goto E
h:
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = db
	Fn9162(m, b+880, b+144, 444120, 3880824)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+888))
	af = b + 880
	ay = dc
	goto G
H:
	q = base.I32_trunc_sat_f64_u(dM)
	goto I
i:
	dp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dq
	Fn9162(m, b+880, b+48, 444056, 3880968)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+888))
	ak = b + 880
	E = dr
	goto K
L:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	goto M
}
func Fn3972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bf, b, bg, bh, bi, bj, bk, bl, aa, bm, bn, ab, bo, d, ac, f int32
	var bp, g, C, bq, ad, ae, af, br, bs, ag, h, bt, i, D, bu, ah int32
	var ai, aj, bv, bw, c, ak, j, bx, k, E, by, al, am, an, bz, bA int32
	var ao, l, bB, n, F, bC, ap, aq, ar, bD, bE, as, o, bF, p, G int32
	var bG, at, au, av, bH, bI, aw, q, bJ, r, H, bK, ax, ay, az, bL int32
	var bM, aA, s, bN, t, I, bO, aB, aC, aD, bP, bQ, aE, u, bR, v int32
	var J, bS, aF, aG, aH, bT, bU, aI, w, bV, x, K, bW, aJ, aK, aL int32
	var bX, bY, aM, y, bZ, z, L, b0, aN, aO, aP, b1, b2, aQ, A, b3 int32
	var B, N, b4, aR, aS, aT, b5, b6, b7, b8 int32
	var e, aU, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int64
	var aV, cn, co, cp, cq, cr, cs, ct, cu, O, P, aW, aX, cv, cw, cx int64
	var cy, cz, cA, aY, aZ, cB, cC, cD, cE, cF, cG, cH, cI, Q, R, a0 int64
	var a1, cJ, cK, cL, cM, cN, cO, a2, a3, cP, cQ, cR, cS, cT, cU, cV int64
	var cW, S, T, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, U, V, c7 int64
	var c8, c9, da, db, dc, dd, de, a4, a5, df, dg, dh, di, dj, dk, dl int64
	var dm, W, X, a6, a7, dn, do, dp, dq, dr, ds, a8, a9, dt, du, dv int64
	var dw, dx, dy, dz, dA, Y, Z, dB, dC, dD, dE, dF, dG, dH, dI, ba int64
	var bb, dJ, dK, dL, dM, bc int64
	var dN, bd, be, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0 float64
	var d1, d2, d3, d4, d5, d6, d7, d8, d9 float64
	bf = m.G0
	b = bf - 2928
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bg-(b+880)) < 131073 {
		goto c
	}
	Fn8678(m, b+880)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aU == e {
		goto d
	}
	if aU != 7 {
		goto q
	}
	dN = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(dN) == 0 {
		goto d
	}
q:
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ca
	Fn10157(m, b+864, b+688, 135424, 3875136)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cc
	Fn10157(m, b+832, b+672, 111736, 3875208)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cg
	Fn10157(m, b+800, b+656, 127936, 3875280)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ck
	Fn10157(m, b+768, b+640, 127912, 3875352)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cm
	aV = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if 1 < uint64(aV+-1) {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = *(*float64)(unsafe.Add(a, uint32(b)+864))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) == 1 {
		d = aa
		goto e
	}
	c = aa
b:
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cE
	ak = 0
	dS = *(*float64)(unsafe.Add(a, uint32(l2)))
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cF == 7 {
		goto s
	}
	j = ak
t:
	if j == 0 {
		k = ak
		goto u
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bx
u:
	if k == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[31])))
	if int32(uint32(E)>>16) != k {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	al = c + by
	am = E & 65535
	an = am << 3
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cG
	dT = *(*float64)(unsafe.Add(a, uint32(al+an+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dT
v:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Q
	a0 = 4681438486337683456
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a0
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = R
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a0
	Fn9870(m, b+752, b+480, b+464, b+448)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ao = 0
	dU = *(*float64)(unsafe.Add(a, uint32(l2)))
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cL == 7 {
		goto w
	}
	l = ao
x:
	if l == 0 {
		n = ao
		goto y
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bB
y:
	if n == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[32])))
	if int32(uint32(F)>>16) != n {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	ap = c + bC
	aq = F & 65535
	ar = aq << 3
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cM
	dV = *(*float64)(unsafe.Add(a, uint32(ap+ar+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dV
z:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a2
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cQ
	Fn9881(m, b+752, b+416, b+400)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cS
	as = 0
	dW = *(*float64)(unsafe.Add(a, uint32(l2)))
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cT == 7 {
		goto A
	}
	o = as
B:
	if o == 0 {
		p = as
		goto C
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bF
C:
	if p == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[33])))
	if int32(uint32(G)>>16) != p {
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	at = c + bG
	au = G & 65535
	av = au << 3
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cU
	dX = *(*float64)(unsafe.Add(a, uint32(at+av+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dX
D:
	S = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = S
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c0
	Fn9870(m, b+752, b+368, b+352, b+336)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c2
	aw = 0
	dY = *(*float64)(unsafe.Add(a, uint32(l2)))
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c3 == 7 {
		goto E
	}
	q = aw
F:
	if q == 0 {
		r = aw
		goto G
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bJ
G:
	if r == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[34])))
	if int32(uint32(H)>>16) != r {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ax = c + bK
	ay = H & 65535
	az = ay << 3
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c4
	dZ = *(*float64)(unsafe.Add(a, uint32(ax+az+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dZ
H:
	U = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = U
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = da
	Fn9870(m, b+752, b+304, b+288, b+272)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aA = 0
	d0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if db == 7 {
		goto I
	}
	s = aA
J:
	if s == 0 {
		t = aA
		goto K
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bN
K:
	if t == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[35])))
	if int32(uint32(I)>>16) != t {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aB = c + bO
	aC = I & 65535
	aD = aC << 3
	dc = int64(*(*uint8)(unsafe.Add(a, uint32(aB+aC+aD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dc
	d1 = *(*float64)(unsafe.Add(a, uint32(aB+aD+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = d1
L:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a4
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dg
	Fn9881(m, b+752, b+240, b+224)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = di
	aE = 0
	d2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dj == 7 {
		goto M
	}
	u = aE
N:
	if u == 0 {
		v = aE
		goto O
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = bR
O:
	if v == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[36])))
	if int32(uint32(J)>>16) != v {
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aF = c + bS
	aG = J & 65535
	aH = aG << 3
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(aF+aG+aH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dk
	d3 = *(*float64)(unsafe.Add(a, uint32(aF+aH+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = d3
P:
	W = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = W
	a6 = 4633781804099174400
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a6
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a6
	Fn9870(m, b+752, b+192, b+176, b+160)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aI = 0
	d4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dp == 7 {
		goto Q
	}
	w = aI
R:
	if w == 0 {
		x = aI
		goto S
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = bV
S:
	if x == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[37])))
	if int32(uint32(K)>>16) != x {
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aJ = c + bW
	aK = K & 65535
	aL = aK << 3
	dq = int64(*(*uint8)(unsafe.Add(a, uint32(aJ+aK+aL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dq
	d5 = *(*float64)(unsafe.Add(a, uint32(aJ+aL+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = d5
T:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a8
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = du
	Fn9881(m, b+752, b+128, b+112)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dw
	aM = 0
	d6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dx == 7 {
		goto U
	}
	y = aM
V:
	if y == 0 {
		z = aM
		goto W
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = bZ
W:
	if z == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[38])))
	if int32(uint32(L)>>16) != z {
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aN = c + b0
	aO = L & 65535
	aP = aO << 3
	dy = int64(*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dy
	d7 = *(*float64)(unsafe.Add(a, uint32(aN+aP+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = d7
X:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dE
	Fn9870(m, b+752, b+80, b+64, b+48)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aQ = 0
	d8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dF == 7 {
		goto Y
	}
	A = aQ
Z:
	if A == 0 {
		B = aQ
		goto aa
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = b3
aa:
	if B == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[39])))
	if int32(uint32(N)>>16) != B {
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	aR = c + b4
	aS = N & 65535
	aT = aS << 3
	dG = int64(*(*uint8)(unsafe.Add(a, uint32(aR+aS+aT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dG
	d9 = *(*float64)(unsafe.Add(a, uint32(aR+aT+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = d9
ab:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dK
	Fn9881(m, b+752, b+16, b)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b7 == 0 {
		goto ac
	}
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dM
ad:
	m.G0 = b + 2928
	return
a:
	return
d:
	Fn10017(m, 42, 96968)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cq
	ac = 0
	dO = *(*float64)(unsafe.Add(a, uint32(l2)))
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cr == 7 {
		goto ae
	}
	f = ac
af:
	if f == 0 {
		g = ac
		goto ag
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = bp
ag:
	if g == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[40])))
	if int32(uint32(C)>>16) != g {
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	ad = d + bq
	ae = C & 65535
	af = ae << 3
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cs
	dP = *(*float64)(unsafe.Add(a, uint32(ad+af+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dP
ah:
	O = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = O
	aW = 4683893146046693376
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aW
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = P
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aW
	Fn9870(m, b+752, b+592, b+576, b+560)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ag = 0
	dQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cx == 7 {
		goto ai
	}
	h = ag
aj:
	if h == 0 {
		i = ag
		goto ak
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = bt
ak:
	if i == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[41])))
	if int32(uint32(D)>>16) != i {
		goto p
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	ah = d + bu
	ai = D & 65535
	aj = ai << 3
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cy
	dR = *(*float64)(unsafe.Add(a, uint32(ah+aj+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dR
al:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aY
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cC
	Fn9881(m, b+752, b+528, b+512)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	c = d
	goto b
r:
	if aV == 0 {
		bm = *(*int32)(unsafe.Add(a, _consts[0]))
		c = bm
		goto b
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = co
	bn = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = Fn10003(m, b+624)
	a = m.M
	if bo == bn {
		c = ab
		goto b
	}
	d = ab
	goto e
ae:
	f = base.I32_trunc_sat_f64_u(dO)
	goto af
o:
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cu
	Fn9162(m, b+752, b+608, 444072, 3875424)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto ah
ai:
	h = base.I32_trunc_sat_f64_u(dQ)
	goto aj
p:
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cA
	Fn9162(m, b+752, b+544, 444040, 3875496)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto al
s:
	j = base.I32_trunc_sat_f64_u(dS)
	goto t
f:
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cI
	Fn9162(m, b+752, b+496, 444072, 3875568)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto v
w:
	l = base.I32_trunc_sat_f64_u(dU)
	goto x
g:
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cO
	Fn9162(m, b+752, b+432, 444040, 3875640)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto z
A:
	o = base.I32_trunc_sat_f64_u(dW)
	goto B
h:
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cW
	Fn9162(m, b+752, b+384, 443768, 3875712)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto D
E:
	q = base.I32_trunc_sat_f64_u(dY)
	goto F
i:
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c6
	Fn9162(m, b+752, b+320, 443768, 3875784)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto H
I:
	s = base.I32_trunc_sat_f64_u(d0)
	goto J
j:
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = de
	Fn9162(m, b+752, b+256, 444040, 3875856)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto L
M:
	u = base.I32_trunc_sat_f64_u(d2)
	goto N
k:
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dm
	Fn9162(m, b+752, b+208, 444056, 3875928)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto P
Q:
	w = base.I32_trunc_sat_f64_u(d4)
	goto R
l:
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ds
	Fn9162(m, b+752, b+144, 444040, 3876000)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto T
U:
	y = base.I32_trunc_sat_f64_u(d6)
	goto V
m:
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dA
	Fn9162(m, b+752, b+96, 443768, 3876072)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto X
Y:
	A = base.I32_trunc_sat_f64_u(d8)
	goto Z
n:
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dI
	Fn9162(m, b+752, b+32, 268064, 3876144)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto ab
ac:
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(l0))) = bc
	goto ad
}
func Fn4258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var as, b, at, au, e, d, av, aw, ax, ay, az, u, aA, aB, v, aC int32
	var aD, aE, aF, aG, q, aH, r, s, j, aI, aJ, w, aK, aL, x, f int32
	var aM, aN, y, aO, aP, aQ, aR, aS, aT, aU, aV, z, g, A, aW, aX int32
	var aY, B, h, C, aZ, a0, a1, k, l, D, E, a2, a3, F, i, G int32
	var a4, a5, a6, a7 int32
	var c, H, I, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, J int64
	var K, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, L, bw, N int64
	var bx, O, P, n, by, bz, bA, bB, Q, R, bC, bD, S, bE, bF, bG int64
	var bH, bI, bJ, bK, T, U, V, t, W, bL, bM, bN, bO, bP, bQ, X int64
	var Y, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, Z, aa, o, b2 int64
	var b3, b4, b5, ab, ac, b6, b7, ad, ae, p, b8, b9, ca, cb, af, cc int64
	var cd, ce, ag, ah, cf, cg, ch, ci, cj, ck, cl, cm, cn, ai, co, cp int64
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int64
	var cG, cH, aj, cI, cJ, cK, cL, cM, ak, cN, cO, cP, al, am, cQ, cR int64
	var cS, cT, cU, cV, cW, an, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int64
	var c6, c7, c8, c9, da, ao, db, dc, dd, ap, aq, de, ar, df, dg, dh float64
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx float64
	as = m.G0
	b = as - 3440
	m.G0 = b
	if 33030144 <= uint32(b+1392) {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(at-(b+1392)) < 131073 {
		goto b
	}
	Fn8678(m, b+1392)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	H = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[42]))))
	c6 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = H
	I = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[44]))))
	c7 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = H
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = I
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a9
	Fn9876(m, b+1376, b+880, b+864, b+848, b+832)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bd
	Fn10157(m, b+1312, b+816, 210600, 5998128)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bf
	Fn9067(m, b+1328, b+800)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bj
	ay = *(*int32)(unsafe.Add(a, uint32(b)+1336))
	if ay != 4 {
		goto f
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = J
	K = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = J
	Fn9085(m, b+1264, b+784)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	u = base.B2i32(bk == 1)
g:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if bl != 1 {
		goto c
	}
	if u == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 1
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_add(c8, c9)
h:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if aB == 0 {
		goto i
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bt
	v = 1
	Fn9166(m, b+1232, b+736, 210600, b+720, 5998200, v)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bv
	da = *(*float64)(unsafe.Add(a, uint32(d)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = da
	L = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = L
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bw
	Fn10157(m, b+1104, b+704, 487464, 5998272)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	N = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = N
	ao = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = ao
	db = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	O = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = O
	dc = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = dc
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bx
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = db
	P = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = P
	dd = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = dd
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = O
	by = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = n
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = P
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bB
	Fn9876(m, b+1104, b+688, b+672, b+656, b+640)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Q
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bD
	Fn9886(m, b+1072, b+624, b+608)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(S+-1) {
		goto j
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	aq = float64(0)
	q = base.F64_gt(ap, aq) | base.F64_lt(ap, aq) ^ 1
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(q)
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bG&4294967167 != 67 {
		goto k
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bI
l:
	T = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = 4695823740561260544
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = V
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = t
	r = 3
	Fn10143(m, b+1216, r, b+1024)
	a = m.M
	s = Fn10106(m, 0, 2)
	a = m.M
	Fn9120(m, b+1200, r)
	a = m.M
	de = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	j = e + base.I32_trunc_sat_f64_u(de)
	aI = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(aI)
	aJ = 1799
	*(*uint16)(unsafe.Add(a, uint32(j)+17)) = uint16(aJ)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4688354277037441024
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = t
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(r)
	w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	if w != 0 {
		goto m
	}
	aK = Fn10115(m, 882064)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(aK)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = W
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bN
	Fn9394(m, b+1104, b+560, 2596272, b+544)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
n:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bP
	Fn10112(m, s, 0, b+528)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+s))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 72
	ar = base.F64_convert_i32_u(s)
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = ar
	x = 4
	Fn9120(m, b+1168, x)
	a = m.M
	df = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	f = e + base.I32_trunc_sat_f64_u(df)
	dg = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = dg
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bQ)
	aM = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(aM)
	aN = 1864
	*(*uint16)(unsafe.Add(a, uint32(f)+18)) = uint16(aN)
	X = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = X
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = ar
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = X
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	if y != 0 {
		goto o
	}
	aO = Fn10115(m, 882104)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(aO)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Y
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bT
	Fn9394(m, b+1104, b+512, 2596344, b+496)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
p:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b1
	Fn9876(m, b+1104, b+480, b+464, b+448, b+432)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	dh = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = dh
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = Z
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aa
	di = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = di
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aa
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b5
	Fn9876(m, b+1104, b+416, b+400, b+384, b+368)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ab
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b7
	Fn9887(m, b+1104, b+352, b+336)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	dj = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = dj
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ad
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[50]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ae
	dk = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = dk
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cb
	Fn9876(m, b+1104, b+320, b+304, b+288, b+272)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = af
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cc
	if base.I32_wrap_i64(af) != 72 {
		goto q
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	aU = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(dl))+12))
	if aU == 0 {
		goto r
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ce
	Fn10157(m, b+1104, b+160, 111680, 5998344)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ag
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ck
	z = 3
	Fn9120(m, b+1184, z)
	a = m.M
	dm = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	g = e + base.I32_trunc_sat_f64_u(dm)
	dn = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = dn
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(cl)
	do = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = do
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(cm)
	dp = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = dp
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(cn)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	if A != 0 {
		goto s
	}
	aW = Fn10115(m, 882152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(aW)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	co = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cq
	Fn9394(m, b+1104, b+144, 2596416, b+128)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
t:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cw
	Fn9870(m, b+1296, b+112, b+96, b+80)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
e:
	m.G0 = b + 3440
	return
a:
	return
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = 4607182418800017408
	u = 1
	goto g
c:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bp
	Fn9558(m, b+1248, b+768, b+752)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto h
i:
	Fn10017(m, 42, 96824)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if S == 0 {
		q = v
		goto d
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bF
	aG = Fn10003(m, b+592)
	a = m.M
	q = base.B2i32(aG == 0)
	goto d
k:
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bK
	Fn9072(m, b+1104, b+576)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(w)
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(y)
	goto p
q:
	al = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	Fn10157(m, b+1104, b+256, 111680, 6320616)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cT
	du = *(*float64)(unsafe.Add(a, uint32(l4)))
	dv = *(*float64)(unsafe.Add(a, uint32(l0)))
	cU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	F = 3
	Fn9120(m, b+1152, F)
	a = m.M
	dw = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	i = e + base.I32_trunc_sat_f64_u(dw)
	dx = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = dx
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(cV)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(cW)
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(cU)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = dv
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = du
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
	if G != 0 {
		goto u
	}
	a4 = Fn10115(m, 910752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(a4)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cZ
	Fn9394(m, b+1104, b+240, 5998416, b+224)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
v:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c5
	Fn9870(m, b+1104, b+208, b+192, b+176)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto e
r:
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cC
	B = 3
	Fn9120(m, b+1104, B)
	a = m.M
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cE
	dq = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	h = e + base.I32_trunc_sat_f64_u(dq)
	dr = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = dr
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(cF)
	ds = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = ds
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(cG)
	dt = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = dt
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(cH)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	if C != 0 {
		goto w
	}
	aZ = Fn10115(m, 882192)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(aZ)
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cK
	Fn9394(m, b+1104, b+64, 2596488, b+48)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
x:
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	k = Fn10049(m, a1, 72)
	a = m.M
	l = e + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	D = 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + D
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cM
	Fn10109(m, k, E, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(k)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b))) = cP
	Fn9301(m, b+1296, b+D, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto e
s:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(A)
	goto t
w:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(C)
	goto x
u:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(G)
	goto v
}
func Fn5012(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var aF, a, aG, aH, aI, aJ, aK, e, y, o, d, z, aL, aM, A, aN int32
	var p, aO, aP, aQ, B, aR, aS, aT, j, k, aU, C, aV, aW, D, q int32
	var aX, aY, aZ, E, a0, a1, a2, F, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, G, H, r, bd, be, bf, I, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var c, bw, bx, J, K, by, bz, bA, bB, f, bC, bD, bE, bF, g, L int64
	var N, bG, bH, bI, bJ, bK, O, P, Q, bL, R, bM, bN, s, S, T int64
	var bO, bP, U, V, t, W, bQ, bR, bS, bT, bU, l, h, u, X, bV int64
	var bW, Y, Z, aa, bX, bY, bZ, b0, ab, ac, b1, ad, b2, b3, b4, v int64
	var b5, ae, af, b6, b7, b8, b9, w, x, ag, ah, ca, cb, ai, aj, cc int64
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, ak, co, i, al, am int64
	var cp, cq, cr, cs, an, ao, ct, cu, cv, cw, ap, aq, cx, ar, cy, cz int64
	var cA, as, at, cB, cC, cD, n, cE, cF, cG, cH, cI, cJ, cK, cL, cM int64
	var cN, au, av, aw, ax, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int64
	var cZ, ay, az, aA, c0, c1, c2, c3, c4, c5, c6 int64
	var c7, c8, aB, aC, c9, da, db, dc, dd, aD, de, df, aE float64
	aF = m.G0
	a = aF - 3136
	m.G0 = a
	if 33030144 <= uint32(a+1088) {
		goto n
	}
	aG = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(aG-(a+1088)) < 131073 {
		goto n
	}
	Fn8678(m, a+1088)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
n:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = c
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
	bw = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bx
	Fn10157(m, a+1072, a+688, 622128, 5162424)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	J = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = J
	c7 = *(*float64)(unsafe.Add(b, uint32(a)+1072))
	K = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1080)))
	if K == 72 {
		goto u
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bz
	Fn9115(m, a+1056, a+672)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bB
	Fn10116(m, a+656)
	b = m.M
u:
	aK = 0
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	y = base.I32_trunc_sat_f64_u(c7)
	o = e + y
	d = aK
o:
	if K != 72 {
		goto v
	}
	z = *(*int32)(unsafe.Add(b, uint32(o)))
	if z <= d {
		goto c
	}
	if uint32(z) <= uint32(d) {
		goto d
	}
	aL = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if uint32(aL) <= uint32(d) {
		goto d
	}
	aM = *(*int32)(unsafe.Add(b, uint32(o)+4))
	f = *(*int64)(unsafe.Add(b, uint32(e+aM+d<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto w
	}
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = f
e:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = Q
	bL = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bL
	if base.I32_wrap_i64(Q) != 0 {
		goto x
	}
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = base.F64_convert_i32_u(y)
	R = 72
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = R
	bM = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bM
	Fn9424(m, a+1024, a+592, d)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
x:
	j = d + 1
f:
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bN
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = s
	S = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = S
	k = base.I32_wrap_i64(S)
	if uint32(k+-80) < 12 {
		u = s
		goto p
	}
	da = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	T = 0
	if k == 72 {
		l = T
		goto g
	}
	if k == 195 {
		l = T
		goto g
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bP
	Fn9115(m, a+832, a+576)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = U
	Fn10116(m, a+560)
	b = m.M
	db = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	C = base.I32_trunc_sat_f64_u(db)
	t = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	W = t & 4294967295
	if W != 0 {
		goto y
	}
	if C == 0 {
		l = t
		goto g
	}
y:
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bR
	Fn8912(m, a+832, a+528)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bT
	Fn9207(m, a+832, a+512)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+840))
	dc = *(*float64)(unsafe.Add(b, uint32(a)+832))
	aD = dc
	F = base.B2i32(W == 0) | base.B2i32(C != 0)
	ae = bU
	af = t
z:
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = ae
	*(*float64)(unsafe.Add(b, uint32(a)+1008)) = aD
	if af != 0 {
		goto A
	}
	if F == 0 {
		goto B
	}
A:
	Fn10117(m)
	b = m.M
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = b7
	Fn9116(m, a+832, a+432)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
B:
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = b9
	Fn10157(m, a+832, a+416, 622144, 5162496)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = w
	Fn10157(m, a+832, a+400, 139696, 5162568)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ag
	a6 = Fn10129(m, a+384, 268120, 5)
	b = m.M
	if a6 != 0 {
		goto C
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cb
	Fn10157(m, a+832, a+368, 139696, 5162640)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ai
	a8 = Fn10129(m, a+352, 622440, 12)
	b = m.M
	if a8 == 0 {
		d = j
		goto o
	}
C:
	cc = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cd
	Fn10157(m, a+832, a+336, 622128, 5162712)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ch
	Fn10157(m, a+928, a+320, 598376, 5162784)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cl
	Fn9900(m, a+944, a+304, a+288)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cn
	Fn10157(m, a+832, a+272, 622176, 5162856)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ak
	co = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = co
	G = base.I32_wrap_i64(ak)
	if G != 72 {
		goto D
	}
	de = *(*float64)(unsafe.Add(b, uint32(a)+976))
	H = base.I32_trunc_sat_f64_u(de)
	r = e + H
	bd = *(*int32)(unsafe.Add(b, uint32(r)))
	if bd == 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(b, uint32(r)+8))
	if be == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(b, uint32(r)+4))
	i = *(*int64)(unsafe.Add(b, uint32(e+bf)))
	if i == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(i) {
		goto E
	}
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = i
i:
	aq = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = aq
	cx = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cx
	if base.I32_wrap_i64(aq) != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(b, uint32(a)+736)) = base.F64_convert_i32_u(H)
	ar = 72
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ar
	cy = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cy
	Fn9424(m, a+896, a+192, 0)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
F:
	cz = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = cA
q:
	as = *(*int64)(unsafe.Add(b, uint32(a)+936))
	if as == 0 {
		goto G
	}
	if as != 7 {
		goto r
	}
	df = *(*float64)(unsafe.Add(b, uint32(a)+928))
	if base.I32_trunc_sat_f64_u(df) != 0 {
		goto r
	}
G:
	at = 0
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = at
s:
	cE = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cF
	Fn10157(m, a+864, a+160, 622144, 5163000)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cH
	Fn10157(m, a+848, a+144, 111736, 5163072)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cJ
H:
	cK = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cN
	Fn10157(m, a+832, a+128, 268120, 5163144)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = au
	Fn10157(m, a+832, a+112, 244576, 5163216)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = aw
	cO = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cP
	Fn10157(m, a+832, a+96, 111736, 5163288)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cR
	bp = *(*int32)(unsafe.Add(b, uint32(a)+904))
	if bp == 0 {
		goto t
	}
	cS = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cV
	Fn9166(m, a+832, a+80, 128016, a+64, 5163360, 1)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cZ
	Fn10157(m, a+832, a+48, 268120, 5163432)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ay
	Fn10157(m, a+832, a+32, 244576, 5163504)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = aA
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = c0
	if base.I32_wrap_i64(aA) == 0 {
		goto I
	}
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a))) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c4
	Fn9166(m, a+832, a+16, 128040, a, 5163576, 1)
	b = m.M
	bt = m.ExcPending
	if bt == 0 {
		c5 = *(*int64)(unsafe.Add(b, uint32(a)+840))
		*(*int64)(unsafe.Add(b, uint32(a)+904)) = c5
		c6 = *(*int64)(unsafe.Add(b, uint32(a)+832))
		*(*int64)(unsafe.Add(b, uint32(a)+896)) = c6
		d = j
		goto o
	}
a:
	return
I:
	Fn10017(m, 42, 96824)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn10017(m, 42, 96824)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = 0
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = P
	goto e
c:
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	if bI != 0 {
		goto J
	}
	c9 = *(*float64)(unsafe.Add(b, uint32(a)+1056))
	if base.I32_trunc_sat_f64_u(c9) == 0 {
		goto K
	}
J:
	Fn10117(m)
	b = m.M
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bK
	Fn9116(m, a+832, a+608)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
K:
	O = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(b, uint32(l0))) = O
	m.G0 = a + 3136
	return
v:
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bD
	Fn9207(m, a+832, a+640)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bF
	c8 = *(*float64)(unsafe.Add(b, uint32(a)+1056))
	p = e + base.I32_trunc_sat_f64_u(c8)
	aO = *(*int32)(unsafe.Add(b, uint32(p)))
	if uint32(aO) < 3 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if uint32(aP) <= 2 {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(b, uint32(p)+4))
	g = *(*int64)(unsafe.Add(b, uint32(e+aQ)+16))
	if g == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(g) {
		goto L
	}
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = g
k:
	N = *(*int64)(unsafe.Add(b, uint32(a)+808))
	if 1 < uint64(N+-1) {
		goto M
	}
	aB = *(*float64)(unsafe.Add(b, uint32(a)+800))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) != 1 {
		j = d
		goto f
	}
	goto c
w:
	if f&4398046511104 != 0 {
		A = a + 832
		*(*int64)(unsafe.Add(b, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
j:
	L = 0
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = L
	goto k
L:
	if g&4398046511104 != 0 {
		B = a + 800
		*(*int64)(unsafe.Add(b, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto k
M:
	if N == 0 {
		j = d
		goto f
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bH
	aR = Fn10003(m, a+624)
	b = m.M
	if aR == 0 {
		j = d
		goto f
	}
	goto c
l:
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	dd = *(*float64)(unsafe.Add(b, uint32(a)+992))
	aD = dd
	F = 0
	ae = b5
	af = v
	goto z
b:
	ac = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ac
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = b1
	if base.I32_wrap_i64(ac) != 0 {
		goto N
	}
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = base.F64_convert_i32_u(D)
	ad = 72
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ad
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = b2
	Fn9424(m, a+976, a+544, 1)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
N:
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = b4
	v = l
	goto l
m:
	ab = 0
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ab
	goto b
p:
	if k&-129 != 67 {
		goto O
	}
	X = 1
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = X
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bW
	Y = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = X
	Fn9060(m, a+992, a+464, a+448)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	v = u
	goto l
g:
	if k != 72 {
		u = l
		goto p
	}
	D = base.I32_trunc_sat_f64_u(da)
	q = e + D
	aX = *(*int32)(unsafe.Add(b, uint32(q)))
	if uint32(aX) < 2 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if uint32(aY) <= 1 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(b, uint32(q)+4))
	h = *(*int64)(unsafe.Add(b, uint32(e+aZ)+8))
	if h == 0 {
		goto m
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(b, uint32(a)+840)) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+832)) = h
		goto b
	}
	if h&4398046511104 != 0 {
		E = a + 832
		*(*int64)(unsafe.Add(b, uint32(E)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto b
O:
	Z = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = Z
	aa = 1
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aa
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aa
	Fn9878(m, a+832, a+496, a+480)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = b0
	v = u
	goto l
h:
	ap = 0
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ap
	goto i
D:
	if G&-129 != 67 {
		goto P
	}
	al = 0
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = al
	am = 1
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = am
	cp = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = am
	Fn9060(m, a+832, a+224, a+208)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = cs
	goto q
E:
	if i&4398046511104 != 0 {
		I = a + 832
		*(*int64)(unsafe.Add(b, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto i
P:
	an = 0
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = an
	ao = 1
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ao
	ct = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ao
	Fn9878(m, a+832, a+256, a+240)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = cw
	goto q
r:
	cB = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cC
	Fn10157(m, a+880, a+176, 111736, 5162928)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cD
	n = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = n
	if n == 0 {
		goto s
	}
	aE = *(*float64)(unsafe.Add(b, uint32(a)+896))
	if n != 7 {
		goto Q
	}
	if base.I32_trunc_sat_f64_u(aE) == 0 {
		goto s
	}
Q:
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = n
	*(*float64)(unsafe.Add(b, uint32(a)+880)) = aE
	goto H
	goto t
}
func Fn5453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var am, b, an, ao, h, f, c, ap, aq, ar, as, at, t, u, n, au int32
	var av, v, g, aw, ax, w, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, x, aN, aO, aP, aQ, aR, aS, aT, aU, aV, y int32
	var e, aW, z, aX, aY, aZ, a0, A, i, a1, B, a2, a3, a4 int32
	var d, C, D, a5, a6, a7, a8, a9, ba, E, F, bb, bc, G, bd, be int64
	var H, I, k, bf, bg, l, J, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var K, bq, br, bs, bt, o, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, bL, L, bM, bN, bO, bP, p, q, N int64
	var O, bQ, bR, r, bS, bT, bU, bV, bW, bX, bY, bZ, P, Q, R, b0 int64
	var b1, b2, b3, b4, b5, b6, S, b7, b8, b9, ca, T, U, V, W, X int64
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, Y, Z, aa, ck, cl, cm, cn int64
	var co, cp, cq, cr, cs, ct, cu, ab, ac, cv, cw, cx, cy, cz, cA, ad int64
	var ae, cB, cC, cD, cE, af, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int64
	var cP, ag, ah, ai, aj, cQ, cR, cS, cT, ak, cU, cV, cW, cX, cY, cZ int64
	var c0, c1, c2 int64
	var c3, c4, c5, s, c6, j, c7, c8, c9, da, al, db, dc, dd, de, df float64
	var dg, dh, di, dj, dk float64
	am = m.G0
	b = am - 3248
	m.G0 = b
	if 33030144 <= uint32(b+1120) {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(an-(b+1120)) < 131073 {
		goto b
	}
	Fn8678(m, b+1120)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 9)
	a = m.M
	c = h + f
	c3 = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = c3
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(C)
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto d
	}
	Fn10056(m, f)
	a = m.M
d:
	c4 = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = c4
	D = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(D)
	if uint32(base.I32_wrap_i64(D)) < 3 {
		goto e
	}
	Fn10056(m, f)
	a = m.M
e:
	a5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a6
	Fn10157(m, b+1088, b+816, 214592, 4560360)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a8
	Fn10157(m, b+1072, b+800, 128088, 4560432)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ba
	E = 4683614969604866048
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = F
	bb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = F
	Fn9900(m, b+3232, b+784, b+768)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	G = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = c5
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	bd = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = be
	Fn10157(m, b+3232, b+752, 214592, 4560504)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = H
	Fn10157(m, b+3232, b+736, 128032, 4560576)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = k
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bf
	if k == 0 {
		goto g
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if k != 7 {
		l = k
		j = s
		goto c
	}
	if base.I32_trunc_sat_f64_u(s) != 0 {
		l = k
		j = s
		goto c
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 37
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(t)
	u = h + t
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[56]))))
	c6 = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[57])))
	l = bg
	j = c6
c:
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = j
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = l
	n = base.I32_wrap_i64(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(n)
	if uint32(n) < 3 {
		goto h
	}
	Fn10056(m, f)
	a = m.M
h:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = j
	bh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bi
	Fn10157(m, b+3232, b+720, 593608, 4548408)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bm = *(*int64)(unsafe.Add(a, uint32(l5)))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bl
	Fn9870(m, b+3216, b+704, b+688, b+672)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	v = 5
	Fn9120(m, b+3216, v)
	a = m.M
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	g = h + base.I32_trunc_sat_f64_u(c8)
	aw = 707
	*(*uint16)(unsafe.Add(a, uint32(g)+18)) = uint16(aw)
	ax = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bp)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = c7
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4693342142817370112
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = j
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[58])))
	if w != 0 {
		goto i
	}
	ay = Fn10115(m, 594432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = base.F64_convert_i32_u(ay)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = K
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bs
	Fn9394(m, b+3184, b+656, 2348088, b+640)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
j:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bt
	o = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = o
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = c9
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto k
	}
	Fn10056(m, f)
	a = m.M
k:
	bu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bx
	Fn10157(m, b+3232, b+624, 597888, 4560648)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bB
	Fn10157(m, b+1040, b+608, 597904, 4560720)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bF
	Fn9881(m, b+992, b+592, b+576)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	bK = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bI
	Fn9870(m, b+1008, b+560, b+544, b+528)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	da = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = da
	L = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(L)
	if uint32(base.I32_wrap_i64(L)) < 3 {
		goto l
	}
	Fn10056(m, f)
	a = m.M
l:
	bM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bP
	Fn10157(m, b+3232, b+512, 597888, 4560792)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = p
	N = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = N
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	bQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bQ
	Fn9870(m, b+3232, b+496, b+480, b+464)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	r = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = al
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto m
	}
	Fn10056(m, f)
	a = m.M
m:
	aG = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if aG != 7 {
		goto n
	}
	db = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.I32_trunc_sat_f64_u(db) == 0 {
		goto o
	}
n:
	bS = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bT
p:
	dc = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	S = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = dc
	if uint32(base.I32_wrap_i64(S)) < 3 {
		goto q
	}
	Fn10056(m, f)
	a = m.M
q:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(aL)
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 0
	b7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ca
	Fn10157(m, b+3232, b+368, 214544, 4561008)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = T
	x = *(*int32)(unsafe.Add(a, _consts[24]))
	aN = Fn10113(m, x+7501, f)
	a = m.M
	V = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = V
	W = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = W
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = X
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cb
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(aN)
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ce = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = X
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cd
	Fn9876(m, b+976, b+352, b+336, b+320, b+304)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cj
	Fn10157(m, b+3232, b+288, 598576, 4565184)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = Y
	aQ = Fn10113(m, x+7502, f)
	a = m.M
	aa = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(aQ)
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cn = *(*int64)(unsafe.Add(a, uint32(l5)))
	co = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cm
	Fn9876(m, b+3232, b+272, b+256, b+240, b+224)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cu
	Fn10157(m, b+3232, b+208, 599336, 4565760)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ab
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cA
	Fn10157(m, b+3232, b+192, 111736, 4565832)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ad
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ae
	dd = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ae
	Fn3492(m, b+3232, aU, b+176)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	de = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	y = 6
	Fn9120(m, b+960, y)
	a = m.M
	df = *(*float64)(unsafe.Add(a, uint32(b)+960))
	e = h + base.I32_trunc_sat_f64_u(df)
	aW = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aW)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4683538553546735616
	dg = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = dg
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(cD)
	dh = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = dh
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(cC)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(cE)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(cB)
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = dd
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = de
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = j
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[59])))
	if z != 0 {
		goto r
	}
	aX = Fn10115(m, 600040)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(aX)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	cF = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cH
	Fn9394(m, b+3232, b+160, 2354712, b+144)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
s:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cP
	Fn9876(m, b+3232, b+128, b+112, b+96, b+80)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	Fn10157(m, b+3232, b+64, 128032, 4565904)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ai
	A = 3
	Fn9120(m, b+3232, A)
	a = m.M
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cR
	di = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	i = h + base.I32_trunc_sat_f64_u(di)
	a1 = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(a1)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4693353069214171136
	dj = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = dj
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(cS)
	dk = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = dk
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(cT)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[60])))
	if B != 0 {
		goto t
	}
	a2 = Fn10115(m, 600104)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(a2)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cW
	Fn9394(m, b+3232, b+48, 2354784, b+32)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
u:
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a4 == 0 {
		goto v
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c0
	Fn10004(m, l0, b+16, b)
	a = m.M
w:
	m.G0 = b + 3248
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(w)
	goto j
o:
	bU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bX
	Fn10157(m, b+1056, b+448, 214544, 4560864)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bZ
	aI = *(*int32)(unsafe.Add(a, _consts[24]))
	aJ = Fn10113(m, aI+7500, f)
	a = m.M
	P = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(aJ)
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = Q
	R = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = R
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	b3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Q
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b2
	Fn9876(m, b+3232, b+432, b+416, b+400, b+384)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b6
	goto p
r:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(z)
	goto s
t:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(B)
	goto u
v:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c2
	goto w
}
func Fn5924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aq, b, ar, as, at, F, G, H, au, av, p, aw, ax, I, ay, az int32
	var aA, aB, q, r, J, aC, aD, aE, aF, aG, K, d, aH, aI, L, aJ int32
	var aK, aL, N, f, n, O, s, aM, aN, aO, aP, aQ, aR, t, aS, P int32
	var aT, aU, aV, aW, aX, aY, Q, R, S, x, y, aZ, z, a0, a1, o int32
	var u, A, a2, a3, a4, T, U, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, V, e, bf, bg, W, bh, bi, bj, X, bk, bl, bm, bn, bo, bp int32
	var bq, br int32
	var c, bs, bt, bu, bv, v, bw, bx, by, bz, bA, B, bB, bC, bD, bE int64
	var bF, bG, bH, g, Y, bI, bJ, bK, bL, bM, h, bN, bO, bP, bQ, bR int64
	var bS, Z, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, C, aa int64
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ab, ce, ac, cf, cg, ch, ci int64
	var j, k, ad, ae, cj, ck, cl, cm, cn, co, af, cp, cq, cr, cs, i int64
	var ct, cu, cv, cw, cx, cy, ag, cz, cA, cB, cC, cD, cE, cF, cG, cH int64
	var cI, cJ, cK, D, ah, cL, cM, cN, cO, cP, cQ, cR, cS, cT, l, cU int64
	var cV, ai, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int64
	var da, db, aj, ak, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn int64
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int64
	var dz, al, dA, w, dB, E, dC, dD, dE, dF, dG, dH, am, an, dI, dJ float64
	var dK, ao, ap, dL float64
	_, _, _, _ = aD, aO, aV, bb
	aq = m.G0
	b = aq - 3472
	m.G0 = b
	if 33030144 <= uint32(b+1408) {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ar-(b+1408)) < 131073 {
		goto h
	}
	Fn8678(m, b+1408)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c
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
	bs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bv
	Fn9878(m, b+1392, b+1008, b+992)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if v == 0 {
		goto b
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	F = base.I32_trunc_sat_f64_u(dz)
	if v != 7 {
		goto o
	}
	if F == 0 {
		goto b
	}
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 2
	G = base.I32_wrap_i64(v)
	H = base.B2i32(2 < uint32(G&-5)) & base.B2i32(G&-129 != 67)
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(H)
	if H == 0 {
		goto b
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bx
	Fn8719(m, b+3456, b+976)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	al = float64(0)
	dA = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	if base.F64_eq(dA, al) != 0 {
		goto p
	}
	av = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*int32)(unsafe.Add(a, _consts[24]))
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	w = al
	I = av
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = w
	if v&4294967295 != 72 {
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p+F)))
	B = 1
	E = base.F64_convert_i32_u(ay)
s:
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = E
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if bB != 1 {
		goto i
	}
	if B != 1 {
		goto i
	}
	dC = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	if base.F64_lt(dC, E) != 0 {
		goto j
	}
b:
	bk = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if bk != 6 {
		goto t
	}
	cU = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cV
	Fn8778(m, b+1024, b+208)
	a = m.M
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if 1 < uint64(ai+-1) {
		goto u
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto k
	}
l:
	dk = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l6)))
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dp
	Fn9876(m, b+3456, b+80, b+64, b+48, b+32)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
v:
	dL = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ds
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = dL
w:
	br = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if br == 0 {
		goto x
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dw
	Fn10004(m, l0, b+16, b)
	a = m.M
y:
	m.G0 = b + 3472
	return
a:
	return
p:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ab
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ce
	N = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = ab & 4294967295
	if ac != 7 {
		t = N
		goto e
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	n = base.I32_trunc_sat_f64_u(dG)
	O = f + n
	s = int32(*(*uint16)(unsafe.Add(a, uint32(O)+6)))
	if s == 0 {
		t = n
		goto e
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cg
	aM = Fn9094(m, b+960)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		t = n
		goto e
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = *(*int32)(unsafe.Add(a, _consts[61]))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aP+aQ+s*24)+22)))
	if aR == 0 {
		goto z
	}
	t = n
e:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ci
	Fn8826(m, b+3456, b+944)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	P = base.I32_trunc_sat_f64_u(dH)
	aT = *(*int32)(unsafe.Add(a, uint32(f+P)))
	Q = t
	R = N
	S = P
	x = aT
	y = 65536
A:
	aZ = *(*int32)(unsafe.Add(a, _consts[62]))
	if x == 0 {
		goto b
	}
	z = f + S
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[24]))
	j = 0
	o = R + f + 4
	u = a0
	A = f
B:
	if y != 65536 {
		goto C
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(a2) <= uint32(u) {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(a3) <= uint32(u) {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	k = *(*int64)(unsafe.Add(a, uint32(A+a4)))
	if k == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(k) {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = k
g:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ck
E:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(f+Q)+6)))
	if y == a7 {
		goto d
	}
	if ac != 7 {
		goto F
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[62]))
	if a8 == aZ {
		goto d
	}
F:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = co
	Fn9434(m, b+1104, b+928, b+912)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(af+-1) {
		goto G
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto d
	}
	l = j
c:
	X = u + 1
	if x != X {
		j = l
		o = o + 12
		u = X
		A = A + 8
		goto B
	}
	goto b
r:
	by = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bz
	Fn9872(m, b+3456, b+656)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	dB = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	B = bA
	E = dB
	goto s
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = w
	q = Fn10049(m, ax, 72)
	a = m.M
	r = p + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q + 16
	J = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = J
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bH
	Fn10109(m, q, J, b+608)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = g
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bK
	Fn9185(m, b+1360, b+592, b+576, b+560, b+544)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if I&1 != 0 {
		goto H
	}
	aD = Fn10113(m, aw+4908, l2)
	a = m.M
H:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bM
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = h
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bS
	Fn5924(m, b+1328, b+528, l2, b+512, b+496, b+480, b+464, b+448)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = Z
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bT
	if base.I32_wrap_i64(Z) != 0 {
		goto m
	}
	dD = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	if base.I32_trunc_sat_f64_u(dD) != 0 {
		goto m
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bV
	Fn9074(m, b+1136, b+352)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bZ
	Fn8736(m, b+3456, b+336, b+320)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
I:
	w = base.F64_add(w, float64(1))
	I = 1
	goto q
i:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bF
	aA = Fn10149(m, b+640, b+624)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != -1 {
		goto b
	}
	goto j
m:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = b3
	K = 4
	Fn9120(m, b+1264, K)
	a = m.M
	dE = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	d = p + base.I32_trunc_sat_f64_u(dE)
	dF = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = dF
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(b4)
	aH = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aH)
	aI = 514
	*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(aI)
	C = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = C
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(K)
	L = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[63])))
	if L != 0 {
		goto J
	}
	aJ = Fn10115(m, 569760)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(aJ)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aa
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b7
	Fn9394(m, b+3456, b+432, 2334480, b+416)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
K:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cd
	Fn9304(m, b+3456, b+400, b+384, b+368)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto I
J:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(L)
	goto K
z:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*int32)(unsafe.Add(a, _consts[61]))
	aY = *(*int32)(unsafe.Add(a, uint32(aW+aX+s*24)+8))
	Q = n
	R = aY + 8
	S = 0
	x = aU
	y = s
	goto A
f:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = ae
	goto g
C:
	U = 4
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(o+U))))
	if a5&U == 0 {
		l = j
		goto c
	}
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(o+5))))
	if ad == 5 {
		l = j
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ad
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(a6)
	goto E
D:
	if k&4398046511104 != 0 {
		T = b + 3456
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto g
d:
	if j == 6 {
		goto L
	}
	bb = Fn10113(m, a1+4908, l2)
	a = m.M
L:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cs
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = i
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = i
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cy
	Fn5924(m, b+1248, b+880, l2, b+864, b+848, b+832, b+816, b+800)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ag
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cz
	if base.I32_wrap_i64(ag) != 0 {
		goto n
	}
	dI = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.I32_trunc_sat_f64_u(dI) != 0 {
		goto n
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cB
	Fn9074(m, b+1056, b+704)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cF
	Fn8736(m, b+3456, b+688, b+672)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
M:
	l = 6
	goto c
G:
	if af == 0 {
		l = j
		goto c
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cq
	ba = Fn10003(m, b+896)
	a = m.M
	if ba == 0 {
		l = j
		goto c
	}
	goto d
n:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cJ
	V = 4
	Fn9120(m, b+1232, V)
	a = m.M
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	e = f + base.I32_trunc_sat_f64_u(dJ)
	dK = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = dK
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(cK)
	bf = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(bf)
	bg = 514
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(bg)
	D = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = D
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(V)
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	if W != 0 {
		goto N
	}
	bh = Fn10115(m, 569808)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(bh)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ah
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cN
	Fn9394(m, b+3456, b+784, 2334552, b+768)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
O:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cT
	Fn9304(m, b+3456, b+752, b+736, b+720)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto M
N:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(W)
	goto O
t:
	da = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = db
	Fn10157(m, b+1280, b+304, 96720, 6255600)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ak
	dc = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dj
	Fn9933(m, b+1376, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto w
k:
	cY = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cZ
	Fn10157(m, b+1296, b+176, 96720, 4488792)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c9
	Fn9933(m, b+3456, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto v
u:
	if ai == 0 {
		goto l
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cX
	bl = Fn10003(m, b+192)
	a = m.M
	if bl == 0 {
		goto l
	}
	goto k
x:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dy
	goto y
}
func Fn5982(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var az, b, aA, aB, D, E, e, d, aC, F, j, aD, G, H, I, aE int32
	var J, B, k, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, K, g, L int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, N, h, O, aZ, a0, P int32
	var l, a1, a2, n, a3, Q, a4, a5, i, o, R, a6, S, f, a7, a8 int32
	var T, a9, ba, bb int32
	var c, bc, bd, be, bf, bg, p, bh, bi, q, bj, bk, U, bl, r, V int64
	var W, bm, bn, bo, X, bp, s, Y, Z, bq, br, bs, aa, bt, ab, bu int64
	var t, ac, ad, bv, bw, u, bx, by, bz, bA, bB, ae, bC, bD, bE, bF int64
	var bG, af, bH, bI, bJ, ag, bK, v, ah, ai, aj, ak, w, bL, bM, bN int64
	var bO, bP, al, bQ, am, bR, x, an, ao, bS, bT, y, bU, bV, bW, bX int64
	var bY, ap, bZ, b0, b1, aq, ar, as, b2, z, at, au, b3, b4, b5, b6 int64
	var b7, av, b8, b9, ca, cb, cc, cd, ce, aw, cf, cg, ch, ci, cj, ck int64
	var ax, cl, cm, cn, A, co, cp, cq, cr, cs, ct, ay int64
	var cu, C, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI float64
	var cJ, cK, cL, cM, cN, cO float64
	az = m.G0
	b = az - 3824
	m.G0 = b
	if 33030144 <= uint32(b+1776) {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aA-(b+1776)) < 131073 {
		goto b
	}
	Fn8678(m, b+1776)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bd
	D = Fn10129(m, b+896, 100104, 12)
	a = m.M
	E = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	be = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = be
	cu = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = cu
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bg
	aC = Fn10115(m, 156512)
	a = m.M
	F = Fn10106(m, E, 5)
	a = m.M
	j = e + F
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = -536561674230840
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = -536561674226752
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = -536561674242952
	*(*int32)(unsafe.Add(a, uint32(j))) = 3
	if D == E {
		goto d
	}
	aD = Fn10115(m, 156560)
	a = m.M
	I = aD
e:
	C = base.F64_convert_i32_u(F)
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(I)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = p
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bi
	Fn9212(m, b+1280, b+880, b+864)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	B = Fn10049(m, J, 72)
	a = m.M
	k = e + B
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = -536561674227640
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = B + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(B)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = q
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bk
	Fn9301(m, b+1280, b+848, b+832)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn10115(m, 156616)
	a = m.M
	cv = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = cv
	U = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = U
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bl
	Fn10157(m, b+1696, b+816, 130024, 2733288)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = r
	V = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = V
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = W
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bn
	Fn9870(m, b+1280, b+800, b+784, b+768)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	cx = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = cx
	X = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = X
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bp
	Fn10157(m, b+1664, b+752, 129968, 2733360)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = s
	Y = 4681831561744613376
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = Y
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Z
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = br
	Fn9870(m, b+1280, b+736, b+720, b+704)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	cz = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = cz
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aa
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bt
	Fn10157(m, b+1632, b+688, 129912, 2733432)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	cA = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = cA
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ab
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bu
	Fn10157(m, b+1600, b+672, 128800, 2733504)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = t
	ac = 4681817817849266176
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ac
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ad
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bw
	Fn9870(m, b+1584, b+656, b+640, b+624)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = u
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bA
	Fn9870(m, b+1280, b+608, b+592, b+576)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	K = 3
	Fn9120(m, b+1568, K)
	a = m.M
	cC = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	g = e + base.I32_trunc_sat_f64_u(cC)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bs)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bo)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(bB)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = cw
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = cy
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = cB
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(K)
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	if L != 0 {
		goto f
	}
	aP = Fn10115(m, 156656)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(aP)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ae
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bE
	Fn9394(m, b+1280, b+560, 2138064, b+544)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
g:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bG
	if D == 0 {
		goto h
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 37
	cD = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = cD
	af = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = af
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bH
	Fn10157(m, b+1488, b+528, 129912, 2733576)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bJ
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	cE = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ag
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bK
	Fn10157(m, b+1440, b+512, 128800, 2733648)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = v
	ah = 4681817817849266176
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aj
	Fn9870(m, b+1408, b+496, b+480, b+464)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bO
	Fn9870(m, b+1280, b+448, b+432, b+416)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	cG = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = cG
	al = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = al
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bQ
	Fn10157(m, b+1376, b+400, 129912, 2733720)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	cH = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = cH
	am = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = am
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bR
	Fn10157(m, b+1344, b+384, 128800, 2733792)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = x
	an = 4681550086767902720
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ao
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bT
	Fn9870(m, b+1328, b+368, b+352, b+336)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bX
	Fn9870(m, b+1280, b+320, b+304, b+288)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	N = 2
	Fn9120(m, b+1312, N)
	a = m.M
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	h = e + base.I32_trunc_sat_f64_u(cJ)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(bP)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(bY)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = cI
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = cF
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(N)
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	if O != 0 {
		goto i
	}
	aZ = Fn10115(m, 156696)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(aZ)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b1
	Fn9394(m, b+1280, b+272, 2138136, b+256)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	l = b + 1312
c:
	aq = *(*int64)(unsafe.Add(a, uint32(l)+8))
	ar = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aq
	as = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	cK = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = as
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b2
	Fn10157(m, b+1472, b+240, 130024, 2733864)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = z
	at = 4681822765651591168
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = at
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = au
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b4
	Fn9870(m, b+1456, b+224, b+208, b+192)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn9120(m, b+1280, 2)
	a = m.M
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = b6
	cL = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	n = e + base.I32_trunc_sat_f64_u(cL)
	cM = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = cM
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(b7)
	a3 = 1
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(a3)
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	if Q != 0 {
		goto j
	}
	a4 = Fn10115(m, 156728)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(a4)
	av = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = av
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ca
	Fn9394(m, b+1280, b+176, 2138208, b+160)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
k:
	i = Fn10049(m, J, 72)
	a = m.M
	o = e + i
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = i + 16
	R = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cc
	Fn10109(m, i, R, b+144)
	a = m.M
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ce
	Fn10109(m, i, 1, b+128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(i)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ch
	Fn9309(m, b+1424, b+112, b+96)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	S = 4
	Fn9120(m, b+1280, S)
	a = m.M
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cj
	cN = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	f = e + base.I32_trunc_sat_f64_u(cN)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = C
	a7 = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(a7)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = base.F64_convert_i32_u(aC)
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = base.F64_convert_i32_u(aG)
	a8 = 18504
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(a8)
	cO = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = cO
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(ck)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(S)
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	if T != 0 {
		goto l
	}
	a9 = Fn10115(m, 156752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(a9)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	Fn9394(m, b+1280, b+80, 2138280, b+64)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
m:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = A
	co = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b))) = ct
	Fn9876(m, b+1280, b+48, b+32, b+16, b)
	a = m.M
	bb = m.ExcPending
	if bb == 0 {
		ay = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
		*(*int64)(unsafe.Add(a, uint32(l0))) = ay
		m.G0 = b + 3824
		return
	}
a:
	return
d:
	G = 0
	H = Fn10106(m, G, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+H))) = G
	I = H
	goto e
f:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(L)
	goto g
h:
	P = b + 1520
	Fn9120(m, P, 2)
	a = m.M
	l = P
	goto c
i:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(O)
	l = b + 1312
	goto c
j:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(Q)
	goto k
l:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(T)
	goto m
}
func Fn8252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aS, b, aT, aU, h, q, e, u, aV, E, F, G, aW, aX, H, p int32
	var r, aY, f, I, aZ, a0, a1, a2, a3, a4, a5, v, a6, w, a7, a8 int32
	var x, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, J, g, K, bk int32
	var bl, bm, L, i, bn, bo, bp, N, bq, O, j, br, bs, bt, P, bu int32
	var bv, Q, k, bw, bx, by, R, bz, bA, bB, bC, S, s, t, T, bD int32
	var bE, bF, bG, bH int32
	var c, U, V, bI, bJ, W, bK, bL, bM, bN, bO, X, bP, bQ, bR, bS int64
	var bT, bU, bV, bW, Y, Z, bX, bY, aa, bZ, b0, ab, ac, ad, ae, b1 int64
	var b2, b3, b4, af, ag, b5, b6, b7, ah, ai, y, aj, ak, b8, al, am int64
	var b9, ca, cb, cc, an, z, cd, ao, ce, cf, cg, ap, aq, ar, as, at int64
	var l, ch, ci, cj, ck, n, cl, cm, cn, co, cp, cq, au, av, aw, ax int64
	var o, cr, A, ay, cs, ct, B, cu, cv, cw, cx, cy, cz, cA, cB, cC int64
	var cD, cE, cF, az, aA, cG, aB, cH, cI, cJ, cK, cL, cM, cN, aC, cO int64
	var cP, cQ, aD, aE, cR, aF, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int64
	var c2, c3, c4, c5, c6, c7, c8 int64
	var aG, c9, aH, da, db, dc, dd, aI, aJ, de, df, dg, aK, dh, aL, aM float64
	var aN, aO, di, dj, C, d, aP, dk, aQ, dl, D, dm, aR, dn float64
	aS = m.G0
	b = aS - 3152
	m.G0 = b
	if 33030144 <= uint32(b+1104) {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aT-(b+1104)) < 131073 {
		goto h
	}
	Fn8678(m, b+1104)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
h:
	c = 0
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	q = Fn10114(m, l2, 1)
	a = m.M
	e = h + q
	u = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(u)
	aG = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = aG
	if uint32(u) < 3 {
		E = u
		aH = aG
		goto y
	}
	Fn10056(m, q)
	a = m.M
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	c9 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	E = aV
	aH = c9
y:
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	U = base.I64_extend_i32_u(E) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = U
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(F)
	G = h + F
	da = *(*float64)(unsafe.Add(a, uint32(G)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = da
	V = int64(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = V
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = V
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bJ
	Fn9164(m, b+928, b+712, b+696)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	db = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if base.F64_ne(db, float64(0)) != 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	H = h + aX
	dc = *(*float64)(unsafe.Add(a, uint32(H)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = dc
	W = int64(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = W
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bK
	p = b + 896
	r = b + 680
	aY = m.G0
	f = aY - 48
	m.G0 = f
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I == 6 {
		goto z
	}
	if I != 33 {
		goto A
	}
	bL = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bM
	Fn8721(m, f+32, f+16)
	a = m.M
	bN = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = bO
	Fn8779(m, p, f)
	a = m.M
j:
	m.G0 = f + 48
	X = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if 1 < uint64(X+-1) {
		goto B
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+896))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) == 1 {
		goto k
	}
l:
	Fn10017(m, 42, 243456)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
m:
	df = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = base.I64_extend_i32_u(w) & 255
	if w&255 == 0 {
		goto C
	}
	aa = 7
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aa
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b0
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aa
	Fn9166(m, b+1072, b+552, 151160, b+536, 4348752, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ac
	dg = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = dg
	if ac == 0 {
		goto D
	}
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ad
	ae = 7
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ae
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ae
	Fn9166(m, b+928, b+520, 487888, b+504, 4348824, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = b4
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	aK = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = base.I64_extend_i32_u(x)
	if x == 72 {
		goto E
	}
	if x == 0 {
		goto F
	}
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = af
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ag
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ag
	Fn9166(m, b+928, b+440, 352, b+424, 4348896, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	dh = *(*float64)(unsafe.Add(a, uint32(b)+928))
	aL = dh
	al = b7
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = aL
	am = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(am+-1) {
		goto H
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l5)))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == 1 {
		goto n
	}
d:
	dj = *(*float64)(unsafe.Add(a, uint32(l6)))
	J = base.I32_trunc_sat_f64_u(dj)
	g = h + J
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if K == 0 {
		goto o
	}
	C = base.F64_convert_i32_u(J)
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	d = float64(0)
I:
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ap
	aP = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = aP
	if ap != 72 {
		goto J
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(aP))+12))
	if bl == 0 {
		goto K
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aq
	Fn10157(m, b+928, b+232, 111680, 4349112)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = d
	if base.F64_gt(d, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto p
	}
	i = base.I32_trunc_sat_f64_u(d)
L:
	if 2147483646 < uint32(i) {
		goto q
	}
	if base.F64_ne(d, base.F64_convert_i32_u(i)) != 0 {
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(bn) <= uint32(i) {
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bo) <= uint32(i) {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = *(*int64)(unsafe.Add(a, uint32(h+bp+i<<3)))
	if l == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(l) {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = l
f:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aE
	cR = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cR
	if base.I32_wrap_i64(aE) != 0 {
		goto N
	}
	*(*float64)(unsafe.Add(a, uint32(b)+776)) = C
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aF
	cS = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cS
	Fn9424(m, b+976, b+184, i)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
N:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cU
O:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c0
	Fn9870(m, b+928, b+168, b+152, b+136)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
P:
	dm = *(*float64)(unsafe.Add(a, uint32(b)+928))
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c1
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = dm
Q:
	aR = base.F64_add(d, float64(1))
	if base.F64_lt(aR, base.F64_convert_i32_u(K)) != 0 {
		d = aR
		goto I
	}
o:
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c2
	dn = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = dn
	bG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bG == 0 {
		goto R
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c6
	Fn10004(m, l0, b+24, b+8)
	a = m.M
S:
	m.G0 = b + 3152
	return
i:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	w = a6
	goto m
z:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	dd = *(*float64)(unsafe.Add(a, uint32(r)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+base.I32_trunc_sat_f64_u(dd))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[69]))))
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(int32(uint32(a1)>>4) & 1)
	goto j
A:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	goto j
k:
	Fn9120(m, b+1040, 2)
	a = m.M
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bS
	Fn10157(m, b+1024, b+648, 376, 4348680)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bW
	Fn9306(m, b+928, b+632, b+616)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = -2251799813685248
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = Z
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Z
	Fn9895(m, b+1008, b+600, b+584, b+568, 0, b+888)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	de = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = de
	v = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(v)
	if uint32(v) < 3 {
		w = v
		goto m
	}
	Fn10056(m, q)
	a = m.M
	goto i
B:
	if X == 0 {
		goto l
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bQ
	a2 = Fn10003(m, b+664)
	a = m.M
	if a2 == 0 {
		goto l
	}
	goto k
F:
	Fn10017(m, 42, 96824)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*float64)(unsafe.Add(a, uint32(b)+840)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aK))
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ah
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ai
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = y
	aj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aj
	ak = 2
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ak
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b8
	Fn9083(m, b+928, b+488, b+472, b+456)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	aL = float64(0)
	al = y
	goto G
D:
	Fn10017(m, 42, 96824)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn10017(m, 42, 96824)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cc
	Fn10157(m, b+1088, b+392, 167048, 4348968)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 2
	an = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1096)))
	if an == 6 {
		goto T
	}
	aO = float64(0)
U:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = aO
	if an != 6 {
		goto d
	}
	z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = z
	cd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cd
	if z == 0 {
		goto r
	}
	if z != 7 {
		goto V
	}
	di = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if base.I32_trunc_sat_f64_u(di) == 0 {
		goto r
	}
V:
	bg = *(*int32)(unsafe.Add(a, _consts[24]))
	bh = Fn10113(m, bg+4210, q)
	a = m.M
	ao = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(bh)
	ce = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ao
	Fn9892(m, b+928, b+376, b+360)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto o
H:
	if am == 0 {
		goto d
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ca
	be = Fn10003(m, b+408)
	a = m.M
	if be == 0 {
		goto d
	}
	goto n
T:
	aO = float64(1)
	goto U
r:
	Fn10017(m, 42, 97192)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aD
	goto f
s:
	S = 72
	s = Fn10049(m, bk, S)
	a = m.M
	t = h + s
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s + 16
	T = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = T
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cN
	Fn10109(m, s, T, b+S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+744)) = base.F64_convert_i32_u(s)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cQ
	Fn9301(m, b+928, b+56, b+40)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto P
b:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aA
	cG = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cG
	if base.I32_wrap_i64(aA) != 0 {
		goto W
	}
	*(*float64)(unsafe.Add(a, uint32(b)+760)) = C
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	cH = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cH
	Fn9424(m, b+928, b+88, j)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cJ
W:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cL
	goto s
g:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = az
	goto b
J:
	au = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = au
	Fn10157(m, b+928, b+344, 111680, 6245088)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = d
	if base.F64_gt(d, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto t
	}
	k = base.I32_trunc_sat_f64_u(d)
X:
	if 2147483646 < uint32(k) {
		goto u
	}
	if base.F64_ne(d, base.F64_convert_i32_u(k)) != 0 {
		goto u
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(bw) <= uint32(k) {
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bx) <= uint32(k) {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int64)(unsafe.Add(a, uint32(h+by+k<<3)))
	if o == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(o) {
		goto Y
	}
	B = 1
	D = base.F64_reinterpret_i64(o)
v:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = D
Z:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cD
	Fn9870(m, b+928, b+280, b+264, b+248)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cF
	goto Q
K:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = d
	if base.F64_gt(d, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto w
	}
	j = base.I32_trunc_sat_f64_u(d)
aa:
	if 2147483646 < uint32(j) {
		goto x
	}
	if base.F64_ne(d, base.F64_convert_i32_u(j)) != 0 {
		goto x
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(br) <= uint32(j) {
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bs) <= uint32(j) {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)+4))
	n = *(*int64)(unsafe.Add(a, uint32(h+bt+j<<3)))
	if n == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(n) {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = n
	goto b
p:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ac
	}
	L = 0
ad:
	i = L
	goto L
ac:
	L = -1
	goto ad
q:
	ch = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ck
	Fn9290(m, b+992, b+216, b+200)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto O
M:
	if l&4398046511104 != 0 {
		N = b + 928
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto f
w:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ae
	}
	O = 0
af:
	j = O
	goto aa
ae:
	O = -1
	goto af
x:
	cl = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = co
	Fn9290(m, b+928, b+120, b+104)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cq
	goto s
ab:
	if n&4398046511104 != 0 {
		P = b + 928
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto b
t:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ag
	}
	Q = 0
ah:
	k = Q
	goto X
ag:
	Q = -1
	goto ah
u:
	cu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cx
	Fn9290(m, b+944, b+328, b+312)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto Z
c:
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = C
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	cs = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cs
	Fn9424(m, b+928, b+296, k)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+936))
	dl = *(*float64)(unsafe.Add(a, uint32(b)+928))
	B = ct
	D = dl
	goto v
Y:
	if o&4398046511104 == 0 {
		goto ai
	}
	R = b + 928
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	cr = *(*int64)(unsafe.Add(a, uint32(b)+936))
	dk = *(*float64)(unsafe.Add(a, uint32(b)+928))
	A = cr
	aQ = dk
aj:
	if base.I32_wrap_i64(A) != 0 {
		B = A
		D = aQ
		goto v
	}
	goto c
ai:
	A = int64(uint64(o)>>43) & 255
	aQ = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto aj
R:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c8
	goto S
}
func Fn8740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, by, bz, bA, bB, bC, bD, bE, bF, ac, bG, bH, bI, bJ, bK, ad int64
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, ae, bU, bV, bW, bX, bY, J int64
	var af, ag, bZ, b0, b1, b2, b3, b4, b5, ah, b6, b7, b8, ai, aj, ak int64
	var b9, al, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, am int64
	var an, ao, cn, co, cp, ap, cq, cr, cs, aq, ar, ct, cu, cv, cw, cx int64
	var cy, cz, cA, as, cB, cC, cD, cE, cF, k, at, au, av, cG, cH, cI int64
	var cJ, aw, cK, cL, cM, cN, cO int64
	var cP, b, cQ, cR, cS, cT, j, ax, y, l, cU, cV, cW, cX, i, cY int32
	var h, ay, az, aA, K, aB, aC, z, A, cZ, c0, aD, aE, aF, c1, o int32
	var L, c2, c3, aG, aH, N, v, aI, aJ, p, aK, aL, n, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, B, c4, aU, c5, aV, aW, c6, aX, aY, c7, c8 int32
	var c9, aZ, da, db, O, dc, dd, de, P, df, dg, a0, dh, di, dj, a1 int32
	var a2, a3, a4, dk, a5, dl, a6, a7, dm, a8, a9, dn, do, dp, ba, dq int32
	var dr, Q, ds, dt, du, R, dv, dw, bb, dx, dy, dz, bc, q, C, S int32
	var T, U, bd, be, dA, dB, V, dC, dD, dE, dF, dG, dH, dI, dJ, dK int32
	var dL, dM, dN, dO, dP, W, D, dQ, dR, dS, bf, dT, bg, dU int32
	var dV, d, dW, dX, r, X, bh, bi, E, F, bj, c, dY, dZ, d0, s float64
	var Y, bk, bl, w, bm, bn, Z, bo, e, x, g, d1, d2, d3, d4, t float64
	var u, G, bp, d5, bq, br, H, bs, d6, bt, bu, I, bv, d7, bw, bx float64
	var aa, ab float64
	f = 0
	cP = m.G0
	b = cP - 848
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = f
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
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	dV = *(*float64)(unsafe.Add(a, uint32(l4)))
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bz
	Fn8723(m, b+816, b+656)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bB
	Fn9188(m, b+832, b+640)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	d = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = d
	cS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cS != 1 {
		goto y
	}
	dW = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = dW
z:
	X = float64(0)
	if base.F64_gt(r, X)|base.F64_lt(r, X) != 1 {
		F = X
		goto k
	}
	if base.F64_eq(base.F64_abs(r), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		E = r
		goto A
	}
	bh = float64(0)
	bi = base.F64_trunc(r)
	if base.F64_eq(bi, bh) != 0 {
		F = bh
		goto k
	}
	E = bi
A:
	if base.F64_lt(E, float64(0)) != 0 {
		goto B
	}
	F = E
k:
	if base.F64_gt(F, d) == 0 {
		c = F
		goto g
	}
	c = d
g:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = base.I32_trunc_sat_f64_u(dV)
	y = j + ax
	l = *(*int32)(unsafe.Add(a, uint32(y)))
	dY = *(*float64)(unsafe.Add(a, uint32(l5)))
	cU = *(*int32)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(dY))))
	switch cU {
	case 0:
		e = float64(0)
		goto l
	case 1:
		goto C
	default:
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cV != 1 {
		goto D
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	s = dZ
E:
	Y = float64(0)
	if base.F64_gt(s, Y)|base.F64_lt(s, Y) != 1 {
		w = Y
		goto h
	}
	if base.F64_ne(base.F64_abs(s), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto F
	}
	w = s
h:
	bm = base.F64_sub(d, c)
	bn = float64(0)
	if base.F64_lt(w, bn) != 0 {
		goto G
	}
	Z = w
H:
	if base.F64_gt(Z, bm) != 0 {
		goto I
	}
	bo = Z
J:
	e = bo
l:
	x = base.F64_convert_i32_s(l)
	g = base.F64_sub(base.F64_add(d, x), e)
	if base.F64_gt(g, float64(9.007199254740991e+15)) != 0 {
		goto K
	}
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = e
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ac
	bG = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ac
	bI = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bI
	Fn9145(m, b+752, b+592, b+576)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if base.F64_le(g, float64(2.147483647e+09)) == 0 {
		goto d
	}
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+824)))
	if bJ != 72 {
		goto d
	}
	bK = int64(*(*uint32)(unsafe.Add(a, uint32(b)+760)))
	if bK != 72 {
		goto d
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+752))
	i = base.I32_trunc_sat_f64_u(d1)
	cY = *(*int32)(unsafe.Add(a, uint32(j+i)+12))
	if cY != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 72
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = d
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+816))
	h = base.I32_trunc_sat_f64_u(d2)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = c
	ay = base.F64_gt(c, float64(-2.147483649e+09)) & base.F64_lt(c, float64(2.147483648e+09))
	if ay != 1 {
		goto L
	}
	K = base.I32_trunc_sat_f64_s(c)
M:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto m
	}
	z = base.I32_trunc_sat_f64_s(d)
N:
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	A = j + base.I32_trunc_sat_f64_u(d3)
	cZ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if cZ < z {
		goto d
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bM
	Fn9319(m, b+832, b+560)
	a = m.M
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.F64_ne(d4, float64(0)) != 0 {
		goto O
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bO
	Fn9320(m, b+832, b+544)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto n
	}
	aF = base.I32_trunc_sat_f64_s(t)
P:
	if z <= K {
		v = 1
		goto f
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(A)))
	o = K
Q:
	L = 0
	if uint32(c1) <= uint32(o) {
		v = L
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(c2) <= uint32(o) {
		v = L
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bP = *(*int64)(unsafe.Add(a, uint32(j+c3+o<<3)))
	if bP == 0 {
		v = L
		goto f
	}
	aG = 1
	aH = o + aG
	if aH < o {
		goto R
	}
	N = aH
S:
	if N < z {
		o = N
		goto Q
	}
	v = aG
f:
	if v&aF == 0 {
		goto d
	}
O:
	if ay == 0 {
		goto T
	}
	p = base.I32_trunc_sat_f64_s(c)
U:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto o
	}
	n = base.I32_trunc_sat_f64_s(e)
V:
	u = base.F64_sub(base.F64_sub(d, base.F64_convert_i32_s(p)), base.F64_convert_i32_s(n))
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto p
	}
	aO = base.I32_trunc_sat_f64_s(u)
W:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto q
	}
	aR = base.I32_trunc_sat_f64_s(g)
X:
	aS = Fn10111(m, h, aR)
	a = m.M
	aT = 2147483647
	if uint32(aS) < uint32(aT) {
		goto Y
	}
	B = aT
Z:
	if n < 1 {
		goto b
	}
	c4 = Fn10111(m, i, n)
	a = m.M
	aU = n << 3
	if aU == 0 {
		goto aa
	}
	base.MemoryCopy(m, j+c4, j+B+p<<3, aU)
aa:
	if i == 0 {
		goto b
	}
	c5 = 0
	aV = *(*int32)(unsafe.Add(a, _consts[70]))
	if aV == c5 {
		goto b
	}
	aW = int32(uint32(i) >> 4)
	if uint32(i) < uint32(aV) {
		goto ab
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[71]))
	aX = int32(uint32(i) >> 5)
	aY = c6 + aX&134217472 + aX&224
	bQ = *(*int64)(unsafe.Add(a, uint32(aY)))
	bR = *(*int64)(unsafe.Add(a, uint32(aY)+16))
	if bQ&(int64(1)<<(uint(base.I64_extend_i32_u(aW))%64))&(bR^-1) == 0 {
		goto ac
	}
ab:
	c7 = *(*int32)(unsafe.Add(a, _consts[72]))
	c8 = 1
	*(*uint8)(unsafe.Add(a, uint32(c7+int32(uint32(i)>>9)))) = uint8(c8)
ac:
	c9 = *(*int32)(unsafe.Add(a, _consts[73]))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c9+aW))))
	if aZ == 72 {
		goto b
	}
	if aZ == 246 {
		goto b
	}
	da = 72
	db = *(*int32)(unsafe.Add(a, _consts[74]))
	O = int32(uint32(i) >> 13)
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(db+O))))
	switch dc + -1 {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
	}
b:
	if l == n {
		goto r
	}
	a1 = aO << 3
	if a1 == 0 {
		goto r
	}
	a2 = j + B
	a3 = 3
	base.MemoryCopy(m, a2+(p+l)<<(uint(a3)%32), a2+(n+p)<<(uint(a3)%32), a1)
r:
	if l < 1 {
		goto s
	}
	a4 = 0
	dk = Fn10111(m, ax, a4)
	a = m.M
	a5 = l << 3
	if a5 == a4 {
		goto s
	}
	base.MemoryCopy(m, j+B+p<<3, j+dk, a5)
s:
	if h == 0 {
		goto c
	}
	dl = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[70]))
	if a6 == dl {
		goto c
	}
	a7 = int32(uint32(h) >> 4)
	if uint32(h) < uint32(a6) {
		goto af
	}
	dm = *(*int32)(unsafe.Add(a, _consts[71]))
	a8 = int32(uint32(h) >> 5)
	a9 = dm + a8&134217472 + a8&224
	bS = *(*int64)(unsafe.Add(a, uint32(a9)))
	bT = *(*int64)(unsafe.Add(a, uint32(a9)+16))
	if bS&(int64(1)<<(uint(base.I64_extend_i32_u(a7))%64))&(bT^-1) == 0 {
		goto ag
	}
af:
	dn = *(*int32)(unsafe.Add(a, _consts[72]))
	do = 1
	*(*uint8)(unsafe.Add(a, uint32(dn+int32(uint32(h)>>9)))) = uint8(do)
ag:
	dp = *(*int32)(unsafe.Add(a, _consts[73]))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(dp+a7))))
	if ba == 72 {
		goto c
	}
	if ba == 246 {
		goto c
	}
	dq = 72
	dr = *(*int32)(unsafe.Add(a, _consts[74]))
	Q = int32(uint32(h) >> 13)
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(dr+Q))))
	switch ds + -1 {
	case 0:
		goto ah
	case 1:
		goto ai
	default:
	}
c:
	if base.F64_gt(g, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto t
	}
	q = base.I32_trunc_sat_f64_u(g)
aj:
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	S = C + h
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(T) <= uint32(q) {
		V = C
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(U) <= uint32(q) {
		V = C
		goto u
	}
	if uint32(T) < uint32(U) {
		goto ak
	}
	bd = U
al:
	be = (bd - q) << 3
	if be == 0 {
		goto am
	}
	dA = *(*int32)(unsafe.Add(a, uint32(S)+4))
	base.MemoryFill(m, C+dA+q<<3, int32(0), be)
am:
	dB = *(*int32)(unsafe.Add(a, _consts[0]))
	V = dB
u:
	*(*int32)(unsafe.Add(a, uint32(V+h))) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(i)
an:
	m.G0 = b + 848
	return
a:
	return
y:
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bD
	Fn9062(m, b+832, b+624)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	dX = *(*float64)(unsafe.Add(a, uint32(b)+832))
	r = dX
	goto z
B:
	bj = base.F64_add(d, E)
	if base.F64_lt(bj, float64(0)) == 0 {
		c = bj
		goto g
	}
	c = float64(0)
	goto g
C:
	e = base.F64_sub(d, c)
	goto l
D:
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bF
	Fn9062(m, b+832, b+608)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	s = d0
	goto E
F:
	bk = float64(0)
	bl = base.F64_trunc(s)
	if base.F64_eq(bl, bk) != 0 {
		w = bk
		goto h
	}
	w = bl
	goto h
G:
	Z = bn
	goto H
I:
	bo = bm
	goto J
e:
	if l < 1 {
		goto ao
	}
	W = j
	D = 0
	ab = float64(0)
ap:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_add(c, ab)
	dQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(dQ) <= uint32(D) {
		goto i
	}
	dR = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(dR) <= uint32(D) {
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(y)+4))
	k = *(*int64)(unsafe.Add(a, uint32(W+dS)))
	if k == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(k) {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = k
j:
	au = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = av
	cG = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	Fn9210(m, b+832, b+64, b+48, b+32)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bg = D + 1
	if l != bg {
		W = W + 8
		D = bg
		ab = base.F64_add(ab, float64(1))
		goto ap
	}
ao:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = g
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aw
	cK = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	cM = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b))) = cM
	Fn9236(m, b+832, b+16, b)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cO
	goto an
v:
	if base.F64_gt(d, g) == 0 {
		goto e
	}
	bx = d
ar:
	aa = base.F64_add(bx, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aa
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = as
	cB = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	cD = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cD
	Fn8735(m, b+832, b+96, b+80)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if base.F64_gt(aa, g) != 0 {
		bx = aa
		goto ar
	}
	goto e
K:
	Fn10017(m, 42, 6872)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if base.F64_gt(e, float64(0)) == 0 {
		goto as
	}
	G = float64(0)
at:
	bp = base.F64_add(c, G)
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bp
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ae
	bU = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ae
	bW = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bW
	Fn9189(m, b+832, b+528, b+512)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.F64_eq(d5, float64(0)) != 0 {
		goto au
	}
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bp
	bX = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bY
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = G
	af = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = J
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bZ
	Fn9193(m, b+688, b+496, b+480)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b5
	Fn9291(m, b+832, b+464, b+448, b+432)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
au:
	bq = base.F64_add(G, float64(1))
	if base.F64_lt(bq, e) != 0 {
		G = bq
		goto at
	}
as:
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ah
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = e
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b8
	Fn9236(m, b+832, b+416, b+400)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if base.F64_gt(e, x) == 0 {
		goto av
	}
	br = base.F64_sub(d, e)
	if base.F64_lt(c, br) == 0 {
		goto v
	}
	H = c
aw:
	bs = base.F64_add(e, H)
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bs
	ai = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aj
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ak
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b9
	Fn9189(m, b+832, b+240, b+224)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_add(H, x)
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.F64_eq(d6, float64(0)) != 0 {
		goto ax
	}
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bs
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = al
	ca = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	cc = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cc
	Fn9193(m, b+672, b+176, b+160)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ci
	Fn9210(m, b+832, b+144, b+128, b+112)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
ay:
	bt = base.F64_add(H, float64(1))
	if base.F64_lt(bt, br) != 0 {
		H = bt
		goto aw
	}
	goto v
L:
	if base.F64_lt(c, float64(0)) != 0 {
		goto az
	}
	az = 2147483647
aA:
	if base.F64_ne(c, c) != 0 {
		goto aB
	}
	aA = az
aC:
	K = aA
	goto M
az:
	az = -2147483648
	goto aA
aB:
	aA = 0
	goto aC
m:
	if base.F64_lt(d, float64(0)) != 0 {
		goto aD
	}
	aB = 2147483647
aE:
	if base.F64_ne(d, d) != 0 {
		goto aF
	}
	aC = aB
aG:
	z = aC
	goto N
aD:
	aB = -2147483648
	goto aE
aF:
	aC = 0
	goto aG
n:
	if base.F64_lt(t, float64(0)) != 0 {
		goto aH
	}
	aD = 2147483647
aI:
	if base.F64_ne(t, t) != 0 {
		goto aJ
	}
	aE = aD
aK:
	aF = aE
	goto P
aH:
	aD = -2147483648
	goto aI
aJ:
	aE = 0
	goto aK
R:
	N = 2147483647
	goto S
T:
	if base.F64_lt(c, float64(0)) != 0 {
		goto aL
	}
	aI = 2147483647
aM:
	if base.F64_ne(c, c) != 0 {
		goto aN
	}
	aJ = aI
aO:
	p = aJ
	goto U
aL:
	aI = -2147483648
	goto aM
aN:
	aJ = 0
	goto aO
o:
	if base.F64_lt(e, float64(0)) != 0 {
		goto aP
	}
	aK = 2147483647
aQ:
	if base.F64_ne(e, e) != 0 {
		goto aR
	}
	aL = aK
aS:
	n = aL
	goto V
aP:
	aK = -2147483648
	goto aQ
aR:
	aL = 0
	goto aS
p:
	if base.F64_lt(u, float64(0)) != 0 {
		goto aT
	}
	aM = 2147483647
aU:
	if base.F64_ne(u, u) != 0 {
		goto aV
	}
	aN = aM
aW:
	aO = aN
	goto W
aT:
	aM = -2147483648
	goto aU
aV:
	aN = 0
	goto aW
q:
	if base.F64_lt(g, float64(0)) != 0 {
		goto aX
	}
	aP = 2147483647
aY:
	if base.F64_ne(g, g) != 0 {
		goto aZ
	}
	aQ = aP
a0:
	aR = aQ
	goto X
aX:
	aP = -2147483648
	goto aY
aZ:
	aQ = 0
	goto a0
Y:
	B = aS
	goto Z
w:
	dj = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*uint8)(unsafe.Add(a, uint32(dj+int32(uint32(i)>>4)))) = uint8(da)
	goto b
ae:
	if i&8191 != 0 {
		goto b
	}
	goto w
ad:
	dd = 0
	de = *(*int32)(unsafe.Add(a, _consts[75]))
	P = de + O*12
	df = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	if df&8 == dd {
		a0 = O
		goto a1
	}
	dg = *(*int32)(unsafe.Add(a, uint32(P)+8))
	a0 = dg
a1:
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	di = base.I32_rem_u_s(i-a0<<13, dh)
	if di == 0 {
		goto w
	}
	goto b
x:
	dz = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*uint8)(unsafe.Add(a, uint32(dz+int32(uint32(h)>>4)))) = uint8(dq)
	goto c
ai:
	if h&8191 != 0 {
		goto c
	}
	goto x
ah:
	dt = 0
	du = *(*int32)(unsafe.Add(a, _consts[75]))
	R = du + Q*12
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	if dv&8 == dt {
		bb = Q
		goto a2
	}
	dw = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bb = dw
a2:
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	dy = base.I32_rem_u_s(h-bb<<13, dx)
	if dy == 0 {
		goto x
	}
	goto c
t:
	if base.F64_gt(g, float64(0)) != 0 {
		goto a3
	}
	bc = 0
a4:
	q = bc
	goto aj
a3:
	bc = -1
	goto a4
ak:
	bd = T
	goto al
av:
	if base.F64_lt(e, x) == 0 {
		goto e
	}
	bu = base.F64_sub(d, e)
	if base.F64_gt(bu, c) == 0 {
		goto e
	}
	I = bu
a5:
	bv = base.F64_add(base.F64_add(e, I), float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bv
	am = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = an
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ao
	cn = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cn
	Fn9189(m, b+832, b+384, b+368)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_add(base.F64_add(I, x), float64(-1))
	co = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cp
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.F64_eq(d7, float64(0)) != 0 {
		goto a6
	}
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bv
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ap
	cq = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ap
	cs = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cs
	Fn9193(m, b+832, b+320, b+304)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ar
	ct = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	Fn9210(m, b+832, b+288, b+272, b+256)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
a7:
	bw = base.F64_add(I, float64(-1))
	if base.F64_gt(bw, c) != 0 {
		I = bw
		goto a5
	}
	goto e
ax:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cm
	Fn8735(m, b+832, b+208, b+192)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto ay
a6:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cA
	Fn8735(m, b+832, b+352, b+336)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto a7
i:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = at
	goto j
aq:
	if k&4398046511104 != 0 {
		bf = b + 832
		*(*int64)(unsafe.Add(a, uint32(bf)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bf))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto j
}
func Fn9905(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, d, o, p, q, r, s, t, u, v, w, x, y int32
	var z int32
	var c, A, B, e, C, D, E, F, G, H, I, J, K, L, N, O int64
	var f, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int64
	var au, av, aw, ax, ay, az, aA int64
	var g, h, i, j float64
	k = m.G0
	b = k - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+464)) < 131073 {
		goto f
	}
	Fn8678(m, b+464)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch d + -11 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	switch d + -30 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	Fn10157(m, b+416, b+48, 1236592, 6360296)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = b + 2512
	return
a:
	return
g:
	az = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	goto b
c:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	Fn8801(m, b+448, b+80, b+64)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto g
h:
	at = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto b
d:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = as
	Fn8754(m, b+448, b+208, b+192)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto h
l:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	Fn8807(m, l0, b+368, b+352)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
k:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ac
	Fn8812(m, l0, b+336, b+320)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
j:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = O
	Fn8778(m, b+384, b+304)
	a = m.M
	f = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(f+-1) {
		goto m
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+384))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) == 1 {
		goto e
	}
	goto d
i:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	Fn8778(m, b+400, b+176)
	a = m.M
	e = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(e+-1) {
		goto n
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+400))
	h = float64(0)
	if base.F64_gt(g, h)|base.F64_lt(g, h) != 1 {
		goto c
	}
o:
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	Fn10157(m, b+432, b+144, 1236592, 6354680)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	Fn9870(m, b+448, b+128, b+112, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto g
n:
	if e == 0 {
		goto c
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	o = Fn10003(m, b+160)
	a = m.M
	if o == 0 {
		goto c
	}
	goto o
e:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = S
	Fn10157(m, b+432, b+272, 1236592, 6354752)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	Fn9870(m, b+448, b+256, b+240, b+224)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto h
m:
	if f == 0 {
		goto d
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Q
	r = Fn10003(m, b+288)
	a = m.M
	if r == 0 {
		goto d
	}
	goto e
	goto e
}
func Fn17952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	i = *(*int32)(unsafe.Add(a, uint32(l4<<2)+uint32(_consts[76])))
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
	L = B<<(uint(bo)%32) - l3<<(uint(bo)%32) + 35121344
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
	ew = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[77])))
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
	eG = *(*int32)(unsafe.Add(a, uint32(B<<(uint(bC)%32)+35121336+U<<2)))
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
	e7 = *(*float64)(unsafe.Add(a, uint32(ae)+uint32(_consts[78])))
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
	eZ = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[78])))
	ad = ab + t
	e0 = *(*float64)(unsafe.Add(a, uint32(ad)))
	e1 = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[79])))
	e2 = *(*float64)(unsafe.Add(a, uint32(ad+8)))
	e3 = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[80])))
	e4 = *(*float64)(unsafe.Add(a, uint32(ad+16)))
	e5 = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[81])))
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
