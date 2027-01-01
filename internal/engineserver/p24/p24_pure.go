package p24

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p23"
	"math"
	"unsafe"
)

func Fn52(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ax, b, y, z, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, A int32
	var B, aJ, aK, C, o, p, g, D, aL, aM, E, aN, F, aO, G, H int32
	var q, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, I int32
	var a3, a4, r, a5, a6, a7, i, a8, a9, J, K, L, s, j, ba, bb int32
	var bc, h, bd, be, k, N, bf, O, bg, t, P, Q, bh, bi, R, bj int32
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, S, T, u, U, V int32
	var bv, v, bw int32
	var c, bx, by, bz, bA, bB, bC, W, X, bD, bE, bF, bG, Y, e, Z int64
	var l, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, aa, ab, bR, bS, bT int64
	var bU, ac, ad, ae, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int64
	var b7, b8, b9, ca, cb, cc, af, ag, cd, ce, cf, cg, ch, ci, cj, ck int64
	var cl, cm, cn, co, f, cp, cq, cr, cs, ct, cu, cv, cw, ah, cx, cy int64
	var w, cz, cA, cB, cC, ai, aj, ak, al, am, n, an, ao, cD, cE, cF int64
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, ap, cR, cS, cT, cU int64
	var cV, cW, aq, ar, cX, cY, cZ, c0, c1, c2, c3, as int64
	var c4, at, au, av, aw, x, d float64
	_, _, _, _, _ = aI, aK, aL, bm, bo
	ax = m.G0
	b = ax - 3360
	m.G0 = b
	y = -1
	z = 0
o:
	if y == 1 {
		q = z
		goto f
	}
	if 33030144 <= uint32(b+1312) {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ay-(b+1312)) < 131073 {
		goto g
	}
	Fn474(m, b+1312)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
g:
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
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = by
	Fn2110(m, b+1280, b+760, 101184, 1148112)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bC
	Fn2110(m, b+1120, b+744, 89512, 1148184)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = W
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bG
	Fn2110(m, b+1232, b+728, 101272, 1148256)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Y
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e
	Z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = e
	l = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Z
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	Fn46(m, b+1248, b+712, b+696, b+680, b+664, b+648, b+632)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if aE != 0 {
		goto p
	}
	Fn2001(m, 42, 72808)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	m.G0 = b + 3360
	return
a:
	bu = int32(m.ExcTag)
	c3 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bu == 0 {
		goto r
	}
	m.ExcPending = 1
s:
	return
f:
	if q != 0 {
		goto t
	}
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if ac != 0 {
		goto u
	}
	Fn2001(m, 42, 72808)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto c
p:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bO
	Fn727(m, b+1040, b+616, 88568, b+600, 1148328, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bQ
	aa = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aa
	ab = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ab
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aa
	Fn727(m, b+1024, b+584, 88544, b+568, 1148400, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = A + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = B
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bU
	aJ = *(*int32)(unsafe.Add(a, _consts[2]))
	if A < aJ {
		F = B
		goto h
	}
	aK = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if C <= o {
		D = o
		goto v
	}
	p = o
w:
	if p != 0 {
		goto x
	}
	g = 8
y:
	if g < C {
		p = g
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = g
	D = g
v:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[3]))
	E = Fn470(m, aM, D*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[3])) = E
	if E != 0 {
		goto z
	}
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aO = *(*int32)(unsafe.Add(a, _consts[3]))
	G = aO + F*164 + -164
	H = b + 780
	if H == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	q = 0
	goto f
z:
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	F = aN
	goto h
x:
	g = p << 1
	goto y
A:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if base.I32_wrap_i64(ap) != 0 {
		goto B
	}
	Fn2001(m, 42, 72808)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto c
t:
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = bp + -1
	cO = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cO
	cP = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cP
	cQ = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	ap = cQ
	goto i
u:
	ad = 7
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ad
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ae
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ad
	Fn727(m, b+992, b+552, 101184, b+536, 1148472, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b2
	Fn727(m, b+960, b+520, 89536, b+504, 1148544, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cc
	Fn284(m, b+944, l1, b+488, b+472, b+456, b+440)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = af
	ag = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ag
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = af
	Fn727(m, b+928, b+424, 73776, b+408, 1222488, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ck
	Fn53(m, b+896, l1, b+392, b+376, b+360)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if aV != 7 {
		goto j
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	if base.I32_trunc_sat_f64_u(c4) != 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aW != 0 {
		goto C
	}
	Fn2001(m, 42, 72808)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto c
b:
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = bn + -1
	ap = ac
	goto i
j:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[6]))
	a1 = Fn1981(m, aZ, 6)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, _consts[7]))
	I = a1 + a2
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(I))) = a0 + 308
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cu
	Fn54(m, b+848, b+344, l1, b+328, b+312, b+296, b+280)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cw
	Fn2110(m, b+1200, b+264, 88544, 1222632)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if 1 < uint64(ah+-1) {
		goto D
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) == 1 {
		goto k
	}
	goto b
C:
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = co
	Fn727(m, b+1200, b+104, 88040, b+88, 1222560, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
k:
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cA
	Fn2110(m, b+1168, b+232, 89672, 1222704)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+1176))
	if a9 != 72 {
		goto E
	}
	J = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	K = 72
	L = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[9]))))
	s = J * 12
	j = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[10])))
	ba = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[11])))
	if uint32(ba) <= uint32(j) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[10]))) = j + L
	bb = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(bb+int32(uint32(j)>>4)))) = uint8(K)
	h = j
G:
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[7]))
	k = be + h
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cC
	N = b + 152
	d = *(*float64)(unsafe.Add(a, uint32(N)))
	ai = *(*int64)(unsafe.Add(a, uint32(N)+8))
	aj = ai + -1
	if 3 < uint64(aj) {
		goto d
	}
	switch base.I32_wrap_i64(aj) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto H
	}
	ak = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(ak) {
		goto I
	}
	al = ak
J:
	n = al
l:
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[7]))
	R = bi + h
	*(*int32)(unsafe.Add(a, uint32(R))) = 1
	if n == 0 {
		goto K
	}
	an = n
L:
	*(*int64)(unsafe.Add(a, uint32(R+bh)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(h)
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	Fn669(m, b+1152, b+136, b+120)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
D:
	if ah == 0 {
		goto b
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cy
	r = b + 248
	w = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if w != 1 {
		goto M
	}
	av = *(*float64)(unsafe.Add(a, uint32(r)))
	aw = float64(0)
	i = base.F64_gt(av, aw) | base.F64_lt(av, aw)
e:
	if i == 0 {
		goto b
	}
	goto k
M:
	x = *(*float64)(unsafe.Add(a, uint32(r)))
	if w&-129 == 67 {
		a5 = 0
		a6 = *(*int32)(unsafe.Add(a, _consts[7]))
		a7 = *(*int32)(unsafe.Add(a, uint32(a6+base.I32_trunc_sat_f64_u(x))))
		i = base.B2i32(a7 != a5)
		goto e
	}
	if w == 4 {
		i = base.F64_ne(x, float64(0))
		goto e
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(x) != 0)
	goto e
E:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cH
	Fn2110(m, b+1136, b+216, 108584, 1268280)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cN
	Fn1300(m, b+1152, b+200, b+184, b+168)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
F:
	bc = Fn2003(m, L, K)
	a = m.M
	h = bc
	goto G
d:
	n = ai<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto l
H:
	if base.F64_ge(d, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
N:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto m
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto m
	}
	Q = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
O:
	n = base.I64_extend_i32_u(Q) | -2212217395085312
	goto l
I:
	al = 9221120237041090560
	goto J
m:
	bf = 0
	O = Fn1981(m, bf, 4)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, _consts[7]))
	t = O + bg
	am = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(t))) = base.F64_lt(d, float64(0))
	if uint64(am) < 4294967296 {
		goto P
	}
	P = 2
Q:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = P
	Q = O
	goto O
P:
	P = 1
	goto Q
K:
	an = -2243003720663040
	goto L
B:
	cR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cU
	Fn727(m, b+816, b+72, 101184, b+56, 1222776, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cW
	aq = 7
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aq
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ar
	cX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	Fn727(m, b+800, b+40, 89536, b+24, 1222848, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c0
	if q == 0 {
		goto q
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c2
	Fn1999(m, b+8)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto c
r:
	S = int32(c3)
	m.G0 = b
	T = *(*int32)(unsafe.Add(a, uint32(S+4)))
	u = *(*int32)(unsafe.Add(a, uint32(S)))
	U = b + 780
	V = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if V == 0 {
		goto n
	}
	if U == 0 {
		goto n
	}
	bv = *(*int32)(unsafe.Add(a, uint32(u)))
	if bv == U {
		goto R
	}
	v = 0
S:
	if v != 0 {
		goto T
	}
	Fn23(m, u, T)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	y = v
	z = T
	goto o
n:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	v = V
	goto S
}
func Fn254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cW, b, cX, cY, cZ, c0, w, o, c1, c2, aN, c3, aO, aP, aQ, aR int32
	var aS, Z, c4, c5, c6, aT, c7, aU, D, aa, aV, aW, aX, E, aY, aZ int32
	var a0, a1, ab, F, G, a2, a3, ac, a4, a5, H, a6, a7, a8, a9, ba int32
	var c8, bb, bc, bd, be, c9, da, bf, bg, bh, f, db, dc, dd, de, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, bi, bj, bk, bl int32
	var bm, bn, bo, ds, dt, bp, bq, du, br, bs, ad, I, dv, dw, dx, dy int32
	var J, dz, dA, K, bt, bu, bv, p, dB, dC, bw, dD, dE, g, dF, x int32
	var ae, bx, af, dG, dH, dI, ag, ah, ai, dJ, dK, by, bz, dL, bA, bB int32
	var h, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1, d2, bC, bD, bE, bF, bG, bH, bI, d3, bJ, bK, aj, L, d4, d5 int32
	var d6, d7, N, d8, d9, O, bL, bM, bN, q, ea, eb, bO, ec, ed, i int32
	var ee, y, ak, bP, al, ef, eg, eh, am, an, ao, ei, ej, bQ, bR, ek int32
	var z int32
	var r, el, em, en, eo, ep, eq, bS, bT, P, bU, er, es, et, eu, ev int64
	var ew, ex, ey, ez, bV, eA, bW, bX, eB, eC, eD, eE, bY, Q, eF, eG int64
	var eH, bZ, eI, eJ, eK, A, ap, s, b0, b1, b2, b3, b4, b5, b6, b7 int64
	var b8, b9, ca, aq, ar, as, at, cb, cc, au, av, R, aw, cd, ax, ce int64
	var eL, eM, S, cf, eN, cg, T, eO, eP, eQ, ch, eR, eS, eT, U, eU int64
	var eV, eW, eX, eY, eZ, e0, e1, ci, cj, e2, ck, e3, e4, e5, V, e6 int64
	var e7, e8, e9, fa, cl, cm, fb, cn, fc, fd, fe, ff, fg int64
	var ay, fh, fi, c, t, co, az, cp, cq, cr, aA, cs, e, fj, fk, fl float64
	var j, W, ct, cu, B, cv, d, u, cw, aB, cx, cy, cz, aC, cA, cB float64
	var aD, cC, cD, aE, cE, fm, k, fn, v, cF, aF, cG, X, fo, l, cH float64
	var aG, cI, C, cJ, aH, cK, cL, aI, cM, fp, fq, fr, cN, fs, cO, aJ float64
	var cP, Y, ft, n, cQ, aK, cR, cS, aL, cT, cU, aM, cV, fu, fv float64
	cW = m.G0
	b = cW - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto e
	}
	cX = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cX-(b+672)) < 131073 {
		goto e
	}
	Fn474(m, b+672)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
e:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = r
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = em
	Fn2110(m, b+640, b+416, 88568, 1155528)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eq
	Fn2110(m, b+624, b+400, 99592, 1155600)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bT
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bS
	*(*int64)(unsafe.Add(a, uint32(l2))) = bT
	ay = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	o = w + l1
	fh = *(*float64)(unsafe.Add(a, uint32(o)+2248))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = fh
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = P
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(o)+2256)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bU
	er = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	es = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = et
	Fn1300(m, b+608, b+384, b+368, b+352)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if eu == 1 {
		aN = b + 608
		goto l
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ew
	Fn782(m, b+528, b+336)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	aN = b + 528
l:
	fi = *(*float64)(unsafe.Add(a, uint32(aN)))
	ex = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if ex == 1 {
		aO = b + 656
		goto m
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ez
	Fn782(m, b+528, b+320)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	aO = b + 528
m:
	c = base.F64_add(base.F64_sub(float64(32), fi), float64(-1))
	t = *(*float64)(unsafe.Add(a, uint32(aO)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	aQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
o:
	cq = base.F64_abs(c)
	if base.F64_lt(cq, float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	aS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
q:
	Z = aQ & base.I32_rotl(int32(-2), aS)
	e = base.F64_convert_i32_s(Z)
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = e
	bV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bV
	eA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if eA != bV {
		goto r
	}
	fj = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_add(fj, float64(1))
s:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	fk = *(*float64)(unsafe.Add(a, uint32(o)+2248))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = fk
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(o)+2256)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bY
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Q
	eF = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eH
	Fn1300(m, b+528, b+272, b+256, b+240)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bZ
	eI = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eI
	if bZ == 1 {
		aT = b + 608
		goto t
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eK
	Fn782(m, b+528, b+224)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	aT = b + 528
t:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	fl = *(*float64)(unsafe.Add(a, uint32(aT)))
	j = base.F64_add(c, base.F64_sub(float64(32), fl))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = j
	if base.F64_gt(j, float64(30)) == 0 {
		goto u
	}
	if base.F64_gt(c, float64(0)) == 0 {
		goto c
	}
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto c
	}
	if base.F64_ne(c, base.F64_trunc(c)) != 0 {
		goto c
	}
	c7 = base.I32_rem_s(base.I32_trunc_sat_f64_s(c), int32(5))
	cv = base.F64_convert_i32_s(c7)
v:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eM
	d = base.F64_sub(c, cv)
	u = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	a7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
x:
	cy = base.F64_abs(d)
	if base.F64_lt(cy, float64(9.223372036854776e+18)) == 0 {
		goto y
	}
	a9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
z:
	ba = -1
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(a7 & int32(int64(ba<<(uint(a9)%32))^int64(ba)))
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = S
	cf = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	eN = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eN
	Fn1032(m, b+592, b+160, b+144)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) != 0 {
		bc = Z
		goto A
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		bb = 0
		goto B
	}
	cB = float64(4.294967296e+09)
	aD = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), cB)), e)
	if base.F64_lt(aD, float64(0)) != 0 {
		goto C
	}
	cC = aD
D:
	bb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cC))
B:
	bc = bb
A:
	if base.F64_lt(cy, float64(9.223372036854776e+18)) == 0 {
		goto E
	}
	be = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
F:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	fm = *(*float64)(unsafe.Add(a, uint32(o)+2248))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = fm
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(o)+2256)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cg
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	eO = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eQ
	Fn1300(m, b+528, b+128, b+112, b+96)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ch
	eR = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eR
	k = base.F64_sub(c, d)
	if ch == 1 {
		bf = b + 608
		goto G
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eT
	Fn782(m, b+528, b+80)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bf = b + 528
G:
	fn = *(*float64)(unsafe.Add(a, uint32(bf)))
	v = base.F64_add(k, base.F64_sub(float64(32), fn))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto H
	}
	bh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
I:
	X = *(*float64)(unsafe.Add(a, uint32(l4)))
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if U&-129 != 67 {
		goto J
	}
	f = base.I32_trunc_sat_f64_u(X)
	db = *(*int32)(unsafe.Add(a, _consts[13]))
	if db != f {
		goto K
	}
	dc = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = dc
K:
	dd = *(*int32)(unsafe.Add(a, _consts[15]))
	if dd != f {
		goto L
	}
	de = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = de
L:
	df = *(*int32)(unsafe.Add(a, _consts[17]))
	if df != f {
		goto M
	}
	dg = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = dg
M:
	dh = *(*int32)(unsafe.Add(a, _consts[19]))
	if dh != f {
		goto N
	}
	di = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = di
N:
	dj = *(*int32)(unsafe.Add(a, _consts[21]))
	if dj != f {
		goto O
	}
	dk = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = dk
O:
	dl = *(*int32)(unsafe.Add(a, _consts[23]))
	if dl != f {
		goto P
	}
	dm = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = dm
P:
	dn = *(*int32)(unsafe.Add(a, _consts[25]))
	if dn != f {
		goto Q
	}
	do = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = do
Q:
	dp = *(*int32)(unsafe.Add(a, _consts[27]))
	if dp != f {
		goto R
	}
	dq = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = dq
R:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = X
S:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eV
	Fn782(m, b+528, b+64)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	fo = *(*float64)(unsafe.Add(a, uint32(b)+528))
	l = fo
T:
	bi = bc >> (uint(be) % 32)
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto U
	}
	bk = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
V:
	C = base.F64_convert_i32_s(bi)
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto W
	}
	bm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
X:
	if base.F64_lt(base.F64_abs(C), float64(9.223372036854776e+18)) != 0 {
		bo = bi
		goto Y
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(C)&9223372036854775807 {
		bn = 0
		goto Z
	}
	cL = float64(4.294967296e+09)
	aI = base.F64_copysign(base.F64_sub(C, base.F64_mul(base.F64_trunc(base.F64_mul(C, float64(2.3283064365386963e-10))), cL)), C)
	if base.F64_lt(aI, float64(0)) != 0 {
		goto aa
	}
	cM = aI
ab:
	bn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cM))
Z:
	bo = bn
Y:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if eW != 1 {
		goto f
	}
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eX != 1 {
		goto f
	}
	fp = *(*float64)(unsafe.Add(a, uint32(b)+592))
	fq = *(*float64)(unsafe.Add(a, uint32(l2)))
	bp = 1
	cN = base.F64_add(fp, fq)
ac:
	bq = b + 560
	du = 2
	br = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br<<1)+uint32(_consts[9]))))
	ad = br * 12
	I = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[10])))
	dv = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[11])))
	if uint32(dv) <= uint32(I) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[10]))) = I + bs
	dw = *(*int32)(unsafe.Add(a, _consts[12]))
	dx = 7
	*(*uint8)(unsafe.Add(a, uint32(dw+int32(uint32(I)>>4)))) = uint8(dx)
	J = I
ae:
	*(*int64)(unsafe.Add(a, uint32(bq)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bq))) = base.F64_convert_i32_u(J)
	dz = 0
	dA = *(*int32)(unsafe.Add(a, _consts[7]))
	K = dA + J
	*(*uint16)(unsafe.Add(a, uint32(K)+2)) = uint16(du)
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(dz)
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = 65536
	bt = J + 16
	bu = 2147483647
	if uint32(bt) < uint32(bu) {
		goto af
	}
	bv = bu
ag:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bv
	fs = *(*float64)(unsafe.Add(a, uint32(b)+560))
	p = w + base.I32_trunc_sat_f64_u(fs)
	dB = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(dB)
	*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(bp)
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = cN
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = base.F64_convert_i32_s(int32(int64(bk<<(uint(bm)%32))|int64(int32(1)<<(uint(bh)%32))) | bo)
	dC = 2
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(dC)
	bw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[30])))
	if bw != 0 {
		goto ah
	}
	dD = 0
	dE = m.G0
	g = dE - 32
	m.G0 = g
	dF = *(*int32)(unsafe.Add(a, _consts[7]))
	x = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[31])))
	ae = Fn2071(m, x, x)
	a = m.M
	bx = x << 3
	if bx == dD {
		goto ai
	}
	af = *(*int32)(unsafe.Add(a, _consts[7]))
	dG = *(*int32)(unsafe.Add(a, uint32(af+ae)+4))
	base.MemoryCopy(m, af+dG, af+101768, bx)
ai:
	if x < 1 {
		goto aj
	}
	dH = 0
	dI = *(*int32)(unsafe.Add(a, _consts[7]))
	ag = 101768
	ah = dH
	ai = dI
ak:
	ci = *(*int64)(unsafe.Add(a, uint32(ai+ag)))
	if ci&-8796093022208 != -1618481116086272 {
		by = ai
		goto al
	}
	dJ = Fn2080(m, base.I32_wrap_i64(ci))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(dJ)
	cj = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cj
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cj
	e2 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = e2
	Fn2077(m, ae, ah, g)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, _consts[7]))
	by = dK
al:
	bz = ah + 1
	if x != bz {
		ag = ag + 8
		ah = bz
		ai = by
		goto ak
	}
aj:
	m.G0 = g + 32
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(ae)
	ck = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ck
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = e5
	Fn1003(m, b+528, b+16, 1058184, b)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	z = b + 560
d:
	ff = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fg
	m.G0 = b + 2720
	return
a:
	return
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		aP = 0
		goto am
	}
	co = float64(4.294967296e+09)
	az = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), co)), t)
	if base.F64_lt(az, float64(0)) != 0 {
		goto an
	}
	cp = az
ao:
	aP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cp))
am:
	aQ = aP
	goto o
an:
	cp = base.F64_add(az, co)
	goto ao
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		aR = 0
		goto ap
	}
	cr = float64(4.294967296e+09)
	aA = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), cr)), c)
	if base.F64_lt(aA, float64(0)) != 0 {
		goto aq
	}
	cs = aA
ar:
	aR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cs))
ap:
	aS = aR
	goto q
aq:
	cs = base.F64_add(aA, cr)
	goto ar
r:
	bW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bW
	bX = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bX
	eB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	eC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eB
	Fn856(m, b+528, b+304, b+288)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l4))) = eE
	goto s
u:
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto as
	}
	bB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
at:
	Y = *(*float64)(unsafe.Add(a, uint32(l4)))
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if V&-129 != 67 {
		goto au
	}
	h = base.I32_trunc_sat_f64_u(Y)
	dM = *(*int32)(unsafe.Add(a, _consts[13]))
	if dM != h {
		goto av
	}
	dN = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = dN
av:
	dO = *(*int32)(unsafe.Add(a, _consts[15]))
	if dO != h {
		goto aw
	}
	dP = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = dP
aw:
	dQ = *(*int32)(unsafe.Add(a, _consts[17]))
	if dQ != h {
		goto ax
	}
	dR = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = dR
ax:
	dS = *(*int32)(unsafe.Add(a, _consts[19]))
	if dS != h {
		goto ay
	}
	dT = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = dT
ay:
	dU = *(*int32)(unsafe.Add(a, _consts[21]))
	if dU != h {
		goto az
	}
	dV = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = dV
az:
	dW = *(*int32)(unsafe.Add(a, _consts[23]))
	if dW != h {
		goto aA
	}
	dX = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = dX
aA:
	dY = *(*int32)(unsafe.Add(a, _consts[25]))
	if dY != h {
		goto aB
	}
	dZ = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = dZ
aB:
	d0 = *(*int32)(unsafe.Add(a, _consts[27]))
	if d0 != h {
		goto aC
	}
	d1 = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = d1
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = Y
aD:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e7
	Fn782(m, b+528, b+208)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	ft = *(*float64)(unsafe.Add(a, uint32(b)+528))
	n = ft
aE:
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto aF
	}
	bD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
aG:
	if base.F64_lt(cq, float64(9.223372036854776e+18)) == 0 {
		goto aH
	}
	bF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
aI:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) != 0 {
		bH = Z
		goto aJ
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		bG = 0
		goto aK
	}
	cU = float64(4.294967296e+09)
	aM = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), cU)), e)
	if base.F64_lt(aM, float64(0)) != 0 {
		goto aL
	}
	cV = aM
aM:
	bG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cV))
aK:
	bH = bG
aJ:
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e9
	bI = b + 576
	d3 = 2
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(bJ<<1)+uint32(_consts[9]))))
	aj = bJ * 12
	L = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[10])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[11])))
	if uint32(d4) <= uint32(L) {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[10]))) = L + bK
	d5 = *(*int32)(unsafe.Add(a, _consts[12]))
	d6 = 7
	*(*uint8)(unsafe.Add(a, uint32(d5+int32(uint32(L)>>4)))) = uint8(d6)
	N = L
aO:
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bI))) = base.F64_convert_i32_u(N)
	d8 = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[7]))
	O = d9 + N
	*(*uint16)(unsafe.Add(a, uint32(O)+2)) = uint16(d3)
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(d8)
	*(*int64)(unsafe.Add(a, uint32(O)+4)) = 65536
	bL = N + 16
	bM = 2147483647
	if uint32(bL) < uint32(bM) {
		goto aP
	}
	bN = bM
aQ:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bN
	fu = *(*float64)(unsafe.Add(a, uint32(b)+576))
	q = w + base.I32_trunc_sat_f64_u(fu)
	ea = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(ea)
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = base.F64_convert_i32_s(int32(int64(bD<<(uint(bF)%32))|int64(int32(1)<<(uint(bB)%32))) | bH)
	fv = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(q)+32)) = fv
	fa = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*uint8)(unsafe.Add(a, uint32(q)+17)) = uint8(fa)
	eb = 2
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(eb)
	bO = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[32])))
	if bO != 0 {
		goto aR
	}
	ec = 0
	ed = m.G0
	i = ed - 32
	m.G0 = i
	ee = *(*int32)(unsafe.Add(a, _consts[7]))
	y = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[33])))
	ak = Fn2071(m, y, y)
	a = m.M
	bP = y << 3
	if bP == ec {
		goto aS
	}
	al = *(*int32)(unsafe.Add(a, _consts[7]))
	ef = *(*int32)(unsafe.Add(a, uint32(al+ak)+4))
	base.MemoryCopy(m, al+ef, al+101800, bP)
aS:
	if y < 1 {
		goto aT
	}
	eg = 0
	eh = *(*int32)(unsafe.Add(a, _consts[7]))
	am = 101800
	an = eg
	ao = eh
aU:
	cl = *(*int64)(unsafe.Add(a, uint32(ao+am)))
	if cl&-8796093022208 != -1618481116086272 {
		bQ = ao
		goto aV
	}
	ei = Fn2080(m, base.I32_wrap_i64(cl))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = base.F64_convert_i32_u(ei)
	cm = 72
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cm
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cm
	fb = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = fb
	Fn2077(m, ak, an, i)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, _consts[7]))
	bQ = ej
aV:
	bR = an + 1
	if y != bR {
		am = am + 8
		an = bR
		ao = bQ
		goto aU
	}
aT:
	m.G0 = i + 32
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(ak)
	cn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cn
	fc = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fe
	Fn1003(m, b+528, b+192, 1058256, b+176)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	z = b + 576
	goto d
c:
	W = float64(5)
	A = base.I64_reinterpret_f64(W)
	ap = A << 1
	if ap == 0 {
		goto g
	}
	if base.F64_ne(W, W) != 0 {
		goto g
	}
	s = base.I64_reinterpret_f64(c)
	aU = 2047
	D = base.I32_wrap_i64(int64(uint64(s)>>52)) & aU
	if D != aU {
		goto aW
	}
g:
	ct = base.F64_mul(c, W)
	B = base.F64_div(ct, ct)
b:
	cv = B
	goto v
aW:
	b0 = s << 1
	if uint64(ap) < uint64(b0) {
		goto aX
	}
	if b0 == ap {
		goto aY
	}
	cu = c
aZ:
	B = cu
	goto b
aX:
	aa = base.I32_wrap_i64(int64(uint64(A)>>52)) & 2047
	if D != 0 {
		goto a0
	}
	aV = 0
	b1 = s << 12
	if b1 < 0 {
		E = aV
		goto a1
	}
	b2 = b1
	aW = aV
a2:
	aX = aW + -1
	b3 = b2 << 1
	if -1 < b3 {
		b2 = b3
		aW = aX
		goto a2
	}
	E = aX
a1:
	b4 = s << (uint(base.I64_extend_i32_u(1-E)) % 64)
	if aa != 0 {
		b6 = b4
		aY = E
		goto h
	}
	b7 = b4
	aZ = E
a3:
	b8 = A << 12
	if 0 <= b8 {
		goto a4
	}
	ab = 0
a5:
	aq = A << (uint(base.I64_extend_i32_u(1-ab)) % 64)
	ar = b7
	F = aZ
	G = ab
a6:
	if F <= G {
		au = ar
		ac = F
		goto i
	}
	as = ar
	a2 = F
a7:
	at = as - aq
	if at <= -1 {
		cb = as
		goto j
	}
	if at != 0 {
		cb = at
		goto j
	}
	B = base.F64_mul(c, float64(0))
	goto b
aY:
	cu = base.F64_mul(c, float64(0))
	goto aZ
h:
	aq = A&4503599627370495 | 4503599627370496
	ar = b6
	F = aY
	G = aa
	goto a6
a0:
	b5 = s&4503599627370495 | 4503599627370496
	if aa == 0 {
		b7 = b5
		aZ = D
		goto a3
	}
	b6 = b5
	aY = D
	goto h
a4:
	b9 = b8
	a0 = 0
a8:
	a1 = a0 + -1
	ca = b9 << 1
	if -1 < ca {
		b9 = ca
		a0 = a1
		goto a8
	}
	ab = a1
	goto a5
i:
	av = au - aq
	if av <= -1 {
		R = au
		goto k
	}
	if av != 0 {
		R = av
		goto k
	}
	B = base.F64_mul(c, float64(0))
	goto b
a9:
	au = cc
	ac = G
	goto i
j:
	cc = cb << 1
	a3 = a2 + -1
	if G < a3 {
		as = cc
		a2 = a3
		goto a7
	}
	goto a9
k:
	if 4503599627370495 < uint64(R) {
		ax = R
		H = ac
		goto ba
	}
	aw = R
	a4 = ac
bb:
	a5 = a4 + -1
	cd = aw << 1
	if uint64(aw) < 2251799813685248 {
		aw = cd
		a4 = a5
		goto bb
	}
	ax = cd
	H = a5
ba:
	if H <= 0 {
		goto bc
	}
	ce = ax + -4503599627370496 | base.I64_extend_i32_u(H)<<52
bd:
	B = base.F64_reinterpret_i64(ce | s&int64(-9223372036854775807-1))
	goto b
bc:
	ce = int64(uint64(ax) >> (uint(base.I64_extend_i32_u(1-H)) % 64))
	goto bd
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		a6 = 0
		goto be
	}
	cw = float64(4.294967296e+09)
	aB = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), cw)), u)
	if base.F64_lt(aB, float64(0)) != 0 {
		goto bf
	}
	cx = aB
bg:
	a6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cx))
be:
	a7 = a6
	goto x
bf:
	cx = base.F64_add(aB, cw)
	goto bg
y:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		a8 = 0
		goto bh
	}
	cz = float64(4.294967296e+09)
	aC = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), cz)), d)
	if base.F64_lt(aC, float64(0)) != 0 {
		goto bi
	}
	cA = aC
bj:
	a8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cA))
bh:
	a9 = a8
	goto z
bi:
	cA = base.F64_add(aC, cz)
	goto bj
C:
	cC = base.F64_add(aD, cB)
	goto D
E:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		bd = 0
		goto bk
	}
	cD = float64(4.294967296e+09)
	aE = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), cD)), d)
	if base.F64_lt(aE, float64(0)) != 0 {
		goto bl
	}
	cE = aE
bm:
	bd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cE))
bk:
	be = bd
	goto F
bl:
	cE = base.F64_add(aE, cD)
	goto bm
H:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		bg = 0
		goto bn
	}
	cF = float64(4.294967296e+09)
	aF = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), cF)), v)
	if base.F64_lt(aF, float64(0)) != 0 {
		goto bo
	}
	cG = aF
bp:
	bg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cG))
bn:
	bh = bg
	goto I
bo:
	cG = base.F64_add(aF, cF)
	goto bp
J:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = U
	if U == 1 {
		l = X
		goto T
	}
	goto S
U:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		bj = 0
		goto bq
	}
	cH = float64(4.294967296e+09)
	aG = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), cH)), l)
	if base.F64_lt(aG, float64(0)) != 0 {
		goto br
	}
	cI = aG
bs:
	bj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cI))
bq:
	bk = bj
	goto V
br:
	cI = base.F64_add(aG, cH)
	goto bs
W:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		bl = 0
		goto bt
	}
	cJ = float64(4.294967296e+09)
	aH = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), cJ)), k)
	if base.F64_lt(aH, float64(0)) != 0 {
		goto bu
	}
	cK = aH
bv:
	bl = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cK))
bt:
	bm = bl
	goto X
bu:
	cK = base.F64_add(aH, cJ)
	goto bv
aa:
	cM = base.F64_add(aI, cL)
	goto ab
f:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e1
	Fn611(m, b+528, b+48, b+32)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	fr = *(*float64)(unsafe.Add(a, uint32(b)+528))
	bp = dt
	cN = fr
	goto ac
ad:
	dy = Fn2003(m, bs, 7)
	a = m.M
	J = dy
	goto ae
af:
	bv = bt
	goto ag
ah:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(bw)
	z = b + 560
	goto d
as:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		bA = 0
		goto bw
	}
	cO = float64(4.294967296e+09)
	aJ = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), cO)), j)
	if base.F64_lt(aJ, float64(0)) != 0 {
		goto bx
	}
	cP = aJ
by:
	bA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cP))
bw:
	bB = bA
	goto at
bx:
	cP = base.F64_add(aJ, cO)
	goto by
au:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = V
	if V == 1 {
		n = Y
		goto aE
	}
	goto aD
aF:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		bC = 0
		goto bz
	}
	cQ = float64(4.294967296e+09)
	aK = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), cQ)), n)
	if base.F64_lt(aK, float64(0)) != 0 {
		goto bA
	}
	cR = aK
bB:
	bC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cR))
bz:
	bD = bC
	goto aG
bA:
	cR = base.F64_add(aK, cQ)
	goto bB
aH:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		bE = 0
		goto bC
	}
	cS = float64(4.294967296e+09)
	aL = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), cS)), c)
	if base.F64_lt(aL, float64(0)) != 0 {
		goto bD
	}
	cT = aL
bE:
	bE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cT))
bC:
	bF = bE
	goto aI
bD:
	cT = base.F64_add(aL, cS)
	goto bE
aL:
	cV = base.F64_add(aM, cU)
	goto aM
aN:
	d7 = Fn2003(m, bK, 7)
	a = m.M
	N = d7
	goto aO
aP:
	bN = bL
	goto aQ
aR:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(bO)
	z = b + 576
	goto d
}
func Fn313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bq, b, br, bs, g, bt, ak, al, y, k, bu, bv, bw, bx, d, by int32
	var l, am, an, bz, ao, bA, ap, aq, bB, e, bC, ar, bD, as, at, bE int32
	var bF, bG, au, bH, av, aw, bI, bJ, bK, z, ax, bL, ay, bM, bN, az int32
	var bO, aA, aB, bP, bQ, aC, h, bR, bS, aD, A, B, bT, bU, bV, n int32
	var aE, aF, bW, bX, bY, o, aG, C, D, bZ, b0, b1, p, aH, E, aI int32
	var b2, b3, aJ, F, aK, G, H, b4, b5, b6, q, b7, aL, b8, b9, aM int32
	var ca, aN, cb, aO, cc, aP, cd, ce, cf, aQ, cg, aR, aS, ch, ci, cj int32
	var aT, I, J, ck, cl, cm, r, cn, aU, co, K, cp, cq, cr, s, aV int32
	var L, cs, ct, cu, cv, cw, cx, cy int32
	var c, aW, aX, cz, cA, aY, cB, cC, t, aZ, a0, a1, cD, a2, cE, cF int64
	var u, cG, N, cH, cI, cJ, O, a3, cK, cL, v, f, cM, cN, cO, cP int64
	var cQ, P, a4, cR, cS, Q, cT, cU, R, a5, cV, cW, S, cX, a6, a7 int64
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd int64
	var a8, de, df, T, dg, dh, U, a9, di, dj, i, dk, dl, V, ba, dm int64
	var dn, do, dp, dq, dr, ds, dt, du, bb int64
	var dv, dw, dx, w, dy, bc, W, X, bd, be, Y, dz, dA, Z, aa, ab float64
	var bf, bg, ac, dB, dC, ad, ae, af, bh, bi, ag, dD, dE, ah, dF, dG float64
	var dH, j, bj, bk, bl, ai, dI, dJ, x, bm, bn, bo, bp, aj, dK float64
	bq = m.G0
	b = bq - 2960
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(br-(b+896)) < 131073 {
		goto m
	}
	Fn474(m, b+896)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
m:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	bt = 12
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[9]))))
	y = ak * bt
	k = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	bu = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[11])))
	if uint32(bu) <= uint32(k) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[10]))) = k + al
	bv = *(*int32)(unsafe.Add(a, _consts[12]))
	bw = 37
	*(*uint8)(unsafe.Add(a, uint32(bv+int32(uint32(k)>>4)))) = uint8(bw)
	d = k
z:
	by = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(by+d))) = l1
	l = d + 32
	am = 0
A:
	an = 0
	bz = *(*int32)(unsafe.Add(a, _consts[7]))
	ao = bz + l
	*(*uint8)(unsafe.Add(a, uint32(ao+-16))) = uint8(an)
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(ao+-24))) = aW
	bA = *(*int32)(unsafe.Add(a, _consts[7]))
	ap = bA + l
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(an)
	*(*int64)(unsafe.Add(a, uint32(ap+-8))) = aW
	aq = am + 2
	if 6 != aq {
		l = l + 32
		am = aq
		goto A
	}
	bB = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(bB+d)+4)) = 6
	e = g + d
	dv = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = dv
	aX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+80)) = uint8(aX)
	if uint32(base.I32_wrap_i64(aX)) < 3 {
		goto b
	}
	bC = 0
	ar = *(*int32)(unsafe.Add(a, _consts[35]))
	if ar == bC {
		goto b
	}
	if uint32(d) < uint32(ar) {
		goto B
	}
	bD = *(*int32)(unsafe.Add(a, _consts[37]))
	as = int32(uint32(d) >> 5)
	at = bD + as&134217472 + as&224
	cz = *(*int64)(unsafe.Add(a, uint32(at)))
	cA = *(*int64)(unsafe.Add(a, uint32(at)+16))
	if cz&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(cA^-1) == 0 {
		goto b
	}
B:
	bE = *(*int32)(unsafe.Add(a, _consts[36]))
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(bE+int32(uint32(d)>>9)))) = uint8(bF)
b:
	dw = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(e)+88)) = dw
	aY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+96)) = uint8(aY)
	if uint32(base.I32_wrap_i64(aY)) < 3 {
		goto c
	}
	bG = 0
	au = *(*int32)(unsafe.Add(a, _consts[35]))
	if au == bG {
		goto c
	}
	if uint32(d) < uint32(au) {
		goto C
	}
	bH = *(*int32)(unsafe.Add(a, _consts[37]))
	av = int32(uint32(d) >> 5)
	aw = bH + av&134217472 + av&224
	cB = *(*int64)(unsafe.Add(a, uint32(aw)))
	cC = *(*int64)(unsafe.Add(a, uint32(aw)+16))
	if cB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(cC^-1) == 0 {
		goto c
	}
C:
	bI = *(*int32)(unsafe.Add(a, _consts[36]))
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(bI+int32(uint32(d)>>9)))) = uint8(bJ)
c:
	bK = 0
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	ax = Fn1981(m, bK, 6)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, _consts[7]))
	ay = ax + bL
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(ay))) = z + 355
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(ax)
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = t
	aZ = 4678805705744973824
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = t
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a0
	a1 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t
	cD = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cD
	Fn1011(m, b+2944, b+496, b+480, b+464)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(a2)
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = dx
	if uint32(base.I32_wrap_i64(a2)) < 3 {
		goto d
	}
	bN = 0
	az = *(*int32)(unsafe.Add(a, _consts[35]))
	if az == bN {
		goto d
	}
	if uint32(d) < uint32(az) {
		goto D
	}
	bO = *(*int32)(unsafe.Add(a, _consts[37]))
	aA = int32(uint32(d) >> 5)
	aB = bO + aA&134217472 + aA&224
	cE = *(*int64)(unsafe.Add(a, uint32(aB)))
	cF = *(*int64)(unsafe.Add(a, uint32(aB)+16))
	if cE&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(cF^-1) == 0 {
		goto d
	}
D:
	bP = *(*int32)(unsafe.Add(a, _consts[36]))
	bQ = 1
	*(*uint8)(unsafe.Add(a, uint32(bP+int32(uint32(d)>>9)))) = uint8(bQ)
d:
	u = 37
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = u
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	w = base.F64_convert_i32_u(aC)
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = w
	h = g + aC
	dy = *(*float64)(unsafe.Add(a, uint32(h)+8))
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	bc = *(*float64)(unsafe.Add(a, uint32(h)+24))
	N = int64(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cG
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = dy
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = N
	cH = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cH
	Fn2110(m, b+752, b+448, 85840, 1242720)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = g + bS
	A = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+48)))
	W = *(*float64)(unsafe.Add(a, uint32(aD)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = base.I64_extend_i32_u(A) & 255
	if 1 < uint32((A+-1)&255) {
		goto E
	}
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto n
	}
	v = 0
	Z = X
o:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = v
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	cM = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	cO = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	Fn225(m, b+720, bX, b+400, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = g + o
	C = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+48)))
	aa = *(*float64)(unsafe.Add(a, uint32(aG)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = base.I64_extend_i32_u(C) & 255
	if 1 < uint32((C+-1)&255) {
		goto F
	}
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		E = o
		goto p
	}
	F = o
	ad = ab
	Q = f
q:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ad
	aK = g + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+48)))
	ae = *(*float64)(unsafe.Add(a, uint32(aK)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = base.I64_extend_i32_u(G) & 255
	if 1 < uint32((G+-1)&255) {
		goto G
	}
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto r
	}
	S = 0
	ah = af
s:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = ah
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cX
	dF = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = dF
	b9 = 0
	aM = Fn1981(m, b9, 6)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, _consts[7]))
	aN = aM + ca
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(aN))) = z + 356
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(aM)
	cb = 0
	aO = Fn1981(m, cb, 6)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, _consts[7]))
	aP = aO + cc
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(aP))) = z + 359
	a6 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a6
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(aO)
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	dG = *(*float64)(unsafe.Add(a, uint32(e)+24))
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	cY = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a7
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = dG
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a6
	dc = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	dd = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dd
	Fn49(m, b+864, cd, b+240, b+224, b+208, b+192, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = dH
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(a8)
	if uint32(base.I32_wrap_i64(a8)) < 3 {
		goto e
	}
	cf = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[35]))
	if aQ == cf {
		goto e
	}
	if uint32(d) < uint32(aQ) {
		goto H
	}
	cg = *(*int32)(unsafe.Add(a, _consts[37]))
	aR = int32(uint32(d) >> 5)
	aS = cg + aR&134217472 + aR&224
	de = *(*int64)(unsafe.Add(a, uint32(aS)))
	df = *(*int64)(unsafe.Add(a, uint32(aS)+16))
	if de&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(df^-1) == 0 {
		goto e
	}
H:
	ch = *(*int32)(unsafe.Add(a, _consts[36]))
	ci = 1
	*(*uint8)(unsafe.Add(a, uint32(ch+int32(uint32(d)>>9)))) = uint8(ci)
e:
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = g + cj
	I = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+48)))
	j = *(*float64)(unsafe.Add(a, uint32(aT)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = j
	T = base.I64_extend_i32_u(I) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = T
	if 1 < uint32((I+-1)&255) {
		goto I
	}
	bj = float64(0)
	if base.F64_gt(j, bj)|base.F64_lt(j, bj) == 1 {
		goto t
	}
	i = T
	x = j
f:
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = i
	if 1 < uint64(i+-1) {
		goto J
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+848))
	bn = float64(0)
	if base.F64_gt(bm, bn)|base.F64_lt(bm, bn) == 1 {
		goto u
	}
g:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	cw = *(*int32)(unsafe.Add(a, uint32(g+cv)))
	dr = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b))) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ds
	Fn307(m, b+2944, cw, b)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cy == 0 {
		goto K
	}
	dt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = du
L:
	m.G0 = b + 2960
	return
a:
	return
y:
	bx = Fn2003(m, al, 37)
	a = m.M
	d = bx
	goto z
v:
	v = 0
	Z = float64(0)
	goto o
n:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = g + aE
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+48)))
	dz = *(*float64)(unsafe.Add(a, uint32(aF)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(aE)
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a3
	cK = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cK
	Fn2110(m, b+2944, b+416, 76968, 1242792)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	dA = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	v = cL
	Z = dA
	goto o
E:
	if A&255 == 0 {
		goto v
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cJ
	B = b + 432
	O = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if O != 1 {
		goto M
	}
	bd = *(*float64)(unsafe.Add(a, uint32(B)))
	be = float64(0)
	n = base.F64_gt(bd, be) | base.F64_lt(bd, be)
h:
	if n == 0 {
		goto v
	}
	goto n
M:
	Y = *(*float64)(unsafe.Add(a, uint32(B)))
	if O&-129 == 67 {
		bT = 0
		bU = *(*int32)(unsafe.Add(a, _consts[7]))
		bV = *(*int32)(unsafe.Add(a, uint32(bU+base.I32_trunc_sat_f64_u(Y))))
		n = base.B2i32(bV != bT)
		goto h
	}
	if O == 4 {
		n = base.F64_ne(Y, float64(0))
		goto h
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(Y) != 0)
	goto h
w:
	F = aJ
	ad = float64(0)
	Q = 0
	goto q
p:
	aI = g + E
	dB = *(*float64)(unsafe.Add(a, uint32(aI)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(E)
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(aI)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a4
	cR = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cR
	Fn2110(m, b+2944, b+288, 89328, 1242864)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	dC = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	F = b3
	ad = dC
	Q = cS
	goto q
F:
	if C&255 == 0 {
		aJ = o
		goto w
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cQ
	D = b + 304
	P = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if P != 1 {
		goto N
	}
	bf = *(*float64)(unsafe.Add(a, uint32(D)))
	bg = float64(0)
	p = base.F64_gt(bf, bg) | base.F64_lt(bf, bg)
i:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if p == 0 {
		aJ = aH
		goto w
	}
	E = aH
	goto p
N:
	ac = *(*float64)(unsafe.Add(a, uint32(D)))
	if P&-129 == 67 {
		bZ = 0
		b0 = *(*int32)(unsafe.Add(a, _consts[7]))
		b1 = *(*int32)(unsafe.Add(a, uint32(b0+base.I32_trunc_sat_f64_u(ac))))
		p = base.B2i32(b1 != bZ)
		goto i
	}
	if P == 4 {
		p = base.F64_ne(ac, float64(0))
		goto i
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(ac) != 0)
	goto i
x:
	S = 0
	ah = float64(0)
	goto s
r:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = g + b7
	dD = *(*float64)(unsafe.Add(a, uint32(aL)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = dD
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(aL)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a5
	cV = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cV
	Fn2110(m, b+640, b+256, 89304, 1242936)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+648))
	dE = *(*float64)(unsafe.Add(a, uint32(b)+640))
	S = cW
	ah = dE
	goto s
G:
	if G&255 == 0 {
		goto x
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cU
	H = b + 272
	R = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if R != 1 {
		goto O
	}
	bh = *(*float64)(unsafe.Add(a, uint32(H)))
	bi = float64(0)
	q = base.F64_gt(bh, bi) | base.F64_lt(bh, bi)
j:
	if q == 0 {
		goto x
	}
	goto r
O:
	ag = *(*float64)(unsafe.Add(a, uint32(H)))
	if R&-129 == 67 {
		b4 = 0
		b5 = *(*int32)(unsafe.Add(a, _consts[7]))
		b6 = *(*int32)(unsafe.Add(a, uint32(b5+base.I32_trunc_sat_f64_u(ag))))
		q = base.B2i32(b6 != b4)
		goto j
	}
	if R == 4 {
		q = base.F64_ne(ag, float64(0))
		goto j
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(ag) != 0)
	goto j
t:
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = g + cn
	dI = *(*float64)(unsafe.Add(a, uint32(aU)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = dI
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(aU)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a9
	di = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = di
	Fn2110(m, b+816, b+80, 106528, 1243296)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+824))
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+816))
	i = dj
	x = dJ
	goto f
I:
	if I&255 == 0 {
		i = 0
		x = j
		goto f
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dh
	J = b + 96
	U = *(*int64)(unsafe.Add(a, uint32(J)+8))
	if U != 1 {
		goto P
	}
	bk = *(*float64)(unsafe.Add(a, uint32(J)))
	bl = float64(0)
	r = base.F64_gt(bk, bl) | base.F64_lt(bk, bl)
k:
	if r == 0 {
		i = T
		x = j
		goto f
	}
	goto t
P:
	ai = *(*float64)(unsafe.Add(a, uint32(J)))
	if U&-129 == 67 {
		ck = 0
		cl = *(*int32)(unsafe.Add(a, _consts[7]))
		cm = *(*int32)(unsafe.Add(a, uint32(cl+base.I32_trunc_sat_f64_u(ai))))
		r = base.B2i32(cm != ck)
		goto k
	}
	if U == 4 {
		r = base.F64_ne(ai, float64(0))
		goto k
	}
	r = base.B2i32(base.I32_trunc_sat_f64_u(ai) != 0)
	goto k
u:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(aV)
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 37
	L = g + aV
	dK = *(*float64)(unsafe.Add(a, uint32(L)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = dK
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(L)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	dm = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dm
	Fn2110(m, b+784, b+48, 106528, 1243368)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(L)))
	dn = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dq
	Fn380(m, b+2944, ct, b+32, b+16)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto g
J:
	if i == 0 {
		goto g
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dl
	K = b + 64
	V = *(*int64)(unsafe.Add(a, uint32(K)+8))
	if V != 1 {
		goto Q
	}
	bo = *(*float64)(unsafe.Add(a, uint32(K)))
	bp = float64(0)
	s = base.F64_gt(bo, bp) | base.F64_lt(bo, bp)
l:
	if s == 0 {
		goto g
	}
	goto u
Q:
	aj = *(*float64)(unsafe.Add(a, uint32(K)))
	if V&-129 == 67 {
		cp = 0
		cq = *(*int32)(unsafe.Add(a, _consts[7]))
		cr = *(*int32)(unsafe.Add(a, uint32(cq+base.I32_trunc_sat_f64_u(aj))))
		s = base.B2i32(cr != cp)
		goto l
	}
	if V == 4 {
		s = base.F64_ne(aj, float64(0))
		goto l
	}
	s = base.B2i32(base.I32_trunc_sat_f64_u(aj) != 0)
	goto l
K:
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(l0))) = bb
	goto L
}
func Fn490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b9, b, ca, cb, cc, cd, aw, ax, H, z, ce, cf, cg, ch, g, ci int32
	var A, ay, az, cj, aA, ck, aB, aC, cl, B, o, cm, aD, cn, aE, aF int32
	var co, cp, aG, aH, cq, cr, cs, ct, aI, aJ, cu, cv, cw, cx, aK, cy int32
	var aL, cz, I, cA, cB, cC, C, cD, k, cE, cF, c, aM, J, cG, cH int32
	var cI, aN, aO, aP, aQ, K, cJ, L, N, cK, cL, p, aR, aS, aT, O int32
	var cM, P, Q, cN, cO, cP, cQ, cR, cS, q, aU, aV, aW, R, cT, S int32
	var T, cU, cV, cW, cX, cY, cZ, r, c0, c1, c2, aX, aY, aZ, U, c3 int32
	var V, W, c4, c5, c6, c7, c8, c9, s, a0, da, a1, db, a2, dc, dd int32
	var a3, a4, a5, X, de, Y, Z, df, dg, t, a6, a7, a8, aa, dh, ab int32
	var ac, di, dj, dk, dl, dm, dn, u, a9, ba, bb, ad, do, ae, af, dp int32
	var dq, dr, ds, dt, du, v, dv, dw, dx, dy, dz, dA, dB, l, dC, dD int32
	var d, bc, ag, dE, dF, dG, bd, be, bf, bg, ah, dH, ai, aj, dI, dJ int32
	var w, dK, dL, ak, dM, bh, dN, bi, bj, dO, dP, bk, bl, bm, al, dQ int32
	var am, an, dR, dS, x, n, dT, dU, e, bn, ao, dV, dW, dX, bo, bp int32
	var bq, br, ap, dY, aq, ar, dZ, d0, y, d1, d2, bs, d3, bt, d4 int32
	var f, bu, bv, d5, d6, bw, bx, d7, d8, d9, ea, eb, ec, ed, ee, ef int64
	var eg, by, bz, eh, ei, ej, ek, el, em, en, eo, bA, ep, eq, as, er int64
	var es, et, eu, ev, ew, bB, h, bC, bD, ex, ey, ez, eA, eB, bE, eC int64
	var eD, eE, eF, eG, eH, bF, eI, eJ, bG, bH, eK, eL, eM, eN, eO, eP int64
	var eQ, bI, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, bJ, e1, e2, e3 int64
	var e4, e5, e6, bK, e7, e8, bL, D, e9, fa, fb, fc, fd, fe, ff, fg int64
	var fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw int64
	var fx, fy, fz, fA, bM, i, bN, bO, fB, fC, fD, fE, fF, bP, fG, fH int64
	var fI, fJ, bQ, E, fK, fL, fM, fN, fO, F, fP, fQ, fR, fS, fT, fU int64
	var bR, fV, fW, fX, fY, bS, fZ, f0, f1, f2, f3, f4, bT, j, bU, bV int64
	var f5, f6, f7, f8, f9, bW, ga, gb, gc, gd, G, ge, gf, gg, gh, gi int64
	var gj int64
	var gk, bX, bY, bZ, b0, b1, b2, b3, b4, at, gl, gm, gn, b5, au, gp float64
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, b6, b7, gz, gA, gB, gC, gD float64
	var b8, av float64
	_, _ = dz, dA
	b9 = m.G0
	b = b9 - 3104
	m.G0 = b
	if 33030144 <= uint32(b+1040) {
		goto u
	}
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ca-(b+1040)) < 131073 {
		goto u
	}
	Fn474(m, b+1040)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
u:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = f
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[7]))
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[9]))))
	H = aw * 12
	z = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[10])))
	ce = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[11])))
	if uint32(ce) <= uint32(z) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[10]))) = z + ax
	cf = *(*int32)(unsafe.Add(a, _consts[12]))
	cg = 37
	*(*uint8)(unsafe.Add(a, uint32(cf+int32(uint32(z)>>4)))) = uint8(cg)
	g = z
H:
	ci = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(ci+g))) = cc
	A = g + 32
	ay = 0
I:
	az = 0
	cj = *(*int32)(unsafe.Add(a, _consts[7]))
	aA = cj + A
	*(*uint8)(unsafe.Add(a, uint32(aA+-16))) = uint8(az)
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(aA+-24))) = bu
	ck = *(*int32)(unsafe.Add(a, _consts[7]))
	aB = ck + A
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(az)
	*(*int64)(unsafe.Add(a, uint32(aB+-8))) = bu
	aC = ay + 2
	if 2 != aC {
		A = A + 32
		ay = aC
		goto I
	}
	cl = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(cl+g)+4)) = 2
	B = cd + g
	gk = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(B)+8)) = gk
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(B)+16)) = uint8(bv)
	o = base.I32_wrap_i64(bv)
	if uint32(o) < 3 {
		goto r
	}
	cm = 0
	aD = *(*int32)(unsafe.Add(a, _consts[35]))
	if aD == cm {
		goto r
	}
	if uint32(g) < uint32(aD) {
		goto J
	}
	cn = *(*int32)(unsafe.Add(a, _consts[37]))
	aE = int32(uint32(g) >> 5)
	aF = cn + aE&134217472 + aE&224
	d5 = *(*int64)(unsafe.Add(a, uint32(aF)))
	d6 = *(*int64)(unsafe.Add(a, uint32(aF)+16))
	if d5&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(d6^-1) == 0 {
		goto r
	}
J:
	co = *(*int32)(unsafe.Add(a, _consts[36]))
	cp = 1
	*(*uint8)(unsafe.Add(a, uint32(co+int32(uint32(g)>>9)))) = uint8(cp)
r:
	bX = *(*float64)(unsafe.Add(a, uint32(l3)))
	bw = *(*int64)(unsafe.Add(a, _consts[38]))
	bY = *(*float64)(unsafe.Add(a, _consts[39]))
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bx != 1 {
		goto K
	}
	if bw != 1 {
		goto c
	}
	if base.F64_ne(bX, bY) != 0 {
		goto c
	}
v:
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ec
	ed = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ed
	ee = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ee
	Fn656(m, b+1024, b+752, b+736)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eg
b:
	m.G0 = b + 3104
	return
a:
	return
G:
	ch = Fn2003(m, ax, 37)
	a = m.M
	g = ch
	goto H
c:
	ct = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ct != 5 {
		goto L
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	by = *(*int64)(unsafe.Add(a, _consts[40]))
	b0 = *(*float64)(unsafe.Add(a, _consts[41]))
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bz != 1 {
		goto M
	}
	if by != 1 {
		goto d
	}
	if base.F64_ne(bZ, b0) != 0 {
		goto d
	}
w:
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[42]))
	aK = Fn1981(m, cw, 6)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, _consts[7]))
	aL = aK + cy
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(aL))) = cx + 24
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(aK)
	goto b
K:
	aG = base.I32_wrap_i64(bw)
	aH = base.I32_wrap_i64(bx)
	if aH&-129 != 67 {
		goto N
	}
	if aG&-129 == 67 {
		goto O
	}
N:
	if aH != aG {
		goto c
	}
	if base.I32_trunc_sat_f64_u(bX) == base.I32_trunc_sat_f64_u(bY) {
		goto v
	}
	goto c
O:
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d8
	cq = 0
	d9 = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d9
	ea = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ea
	cr = Fn2093(m, b+784, b+768)
	a = m.M
	if cr == cq {
		goto c
	}
	goto v
d:
	fj = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fj
	fk = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fm
	Fn1298(m, b+1008, b+336, b+320)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if dx != 0 {
		goto x
	}
	gv = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	if base.I32_trunc_sat_f64_u(gv) != 0 {
		goto x
	}
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fq
	Fn1301(m, l0, b+16, b)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto b
L:
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eo
	Fn488(m, b+3088, b+720, b+704)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if 1 < uint64(bA+-1) {
		goto P
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	b2 = float64(0)
	if base.F64_gt(b1, b2)|base.F64_lt(b1, b2) == 1 {
		goto y
	}
z:
	if o != 33 {
		goto Q
	}
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ew
	k = b + 816
	cE = 0
	cF = m.G0
	c = cF - 48
	m.G0 = c
	aM = *(*int32)(unsafe.Add(a, _consts[7]))
	gl = *(*float64)(unsafe.Add(a, uint32(b+640)))
	J = aM + base.I32_trunc_sat_f64_u(gl)
	cG = *(*int32)(unsafe.Add(a, uint32(J)))
	if cG == cE {
		goto R
	}
	cH = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if cH != 0 {
		goto S
	}
R:
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bB
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bB
e:
	bD = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bD
	ex = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ex
	aN = base.I32_wrap_i64(bD)
	if aN == 33 {
		goto T
	}
	if aN != 6 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665131079630323712
A:
	m.G0 = c + 48
	eA = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eB
	aO = b + 624
	aP = 69528
	aQ = 8
	bE = *(*int64)(unsafe.Add(a, uint32(aO)+8))
	if bE&-129 == 67 {
		goto V
	}
	p = 0
f:
	au = base.F64_convert_i32_s(p)
W:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = au
	if base.F64_eq(au, float64(0)) != 0 {
		goto B
	}
	eG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eH
	aR = b + 608
	aS = 69408
	aT = 4
	bF = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	if bF&-129 == 67 {
		goto X
	}
	q = 0
g:
	if q != 0 {
		goto Y
	}
	eI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eJ
	aU = b + 592
	aV = 69416
	aW = 5
	bG = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	if bG&-129 == 67 {
		goto Z
	}
	r = 0
h:
	if r == 0 {
		goto aa
	}
Y:
	c0 = Fn967(m)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(c0)
	bH = 7
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bH
	eK = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eM
	Fn656(m, b+960, b+576, b+560)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eO
	goto b
M:
	aI = base.I32_wrap_i64(by)
	aJ = base.I32_wrap_i64(bz)
	if aJ&-129 != 67 {
		goto ab
	}
	if aI&-129 == 67 {
		goto ac
	}
ab:
	if aJ != aI {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bZ) == base.I32_trunc_sat_f64_u(b0) {
		goto w
	}
	goto d
ac:
	eh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ei
	cu = 0
	ej = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ej
	ek = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ek
	cv = Fn2093(m, b+368, b+352)
	a = m.M
	if cv == cu {
		goto d
	}
	goto w
y:
	er = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eu
	Fn1301(m, l0, b+672, b+656)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto b
P:
	if bA == 0 {
		goto z
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eq
	I = b + 688
	as = *(*int64)(unsafe.Add(a, uint32(I)+8))
	if as != 1 {
		goto ad
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(I)))
	b4 = float64(0)
	C = base.F64_gt(b3, b4) | base.F64_lt(b3, b4)
s:
	if C == 0 {
		goto z
	}
	goto y
ad:
	at = *(*float64)(unsafe.Add(a, uint32(I)))
	if as&-129 == 67 {
		cA = 0
		cB = *(*int32)(unsafe.Add(a, _consts[7]))
		cC = *(*int32)(unsafe.Add(a, uint32(cB+base.I32_trunc_sat_f64_u(at))))
		C = base.B2i32(cC != cA)
		goto s
	}
	if as == 4 {
		C = base.F64_ne(at, float64(0))
		goto s
	}
	C = base.B2i32(base.I32_trunc_sat_f64_u(at) != 0)
	goto s
Q:
	if o == 6 {
		goto ae
	}
	b5 = float64(0)
af:
	au = b5
	goto W
S:
	cI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	h = *(*int64)(unsafe.Add(a, uint32(aM+cI)))
	if h == 0 {
		bC = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = bC
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = bC
		goto e
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
		goto e
	}
	if h&4398046511104 != 0 {
		Fn1982(m, c+32, h)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto e
U:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665148671816368128
	goto A
T:
	ey = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ez
	Fn1045(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	gm = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gm))
	goto A
V:
	gn = *(*float64)(unsafe.Add(a, uint32(aO)))
	K = base.I32_trunc_sat_f64_u(gn)
	if aP == K {
		p = 1
		goto f
	}
	cJ = 0
	L = *(*int32)(unsafe.Add(a, _consts[7]))
	N = L + K
	cK = *(*int32)(unsafe.Add(a, uint32(N)))
	if cK != aQ {
		goto ag
	}
	if bE == 195 {
		goto ah
	}
	cL = Fn2091(m, aP, K, aQ)
	a = m.M
	p = cL
	goto f
ag:
	p = cJ
	goto f
ah:
	eC = *(*int64)(unsafe.Add(a, uint32(N+4)))
	eD = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[45])))
	eE = *(*int64)(unsafe.Add(a, uint32(N+4)))
	eF = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[45])))
	p = base.B2i32(eC == eD) & base.B2i32(eE == eF)
	goto f
ae:
	b5 = float64(1)
	goto af
B:
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eS
	eT = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eT
	eU = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eU
	Fn656(m, b+1024, b+528, b+512)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eY
	Fn484(m, b+912, b+496, b+480)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e0
	a3 = b + 464
	a4 = 2424
	a5 = 8
	bJ = *(*int64)(unsafe.Add(a, uint32(a3)+8))
	if bJ&-129 == 67 {
		goto ai
	}
	t = 0
i:
	if t != 0 {
		goto C
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e6
	a6 = b + 448
	a7 = 2440
	a8 = 7
	bK = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	if bK&-129 == 67 {
		goto aj
	}
	u = 0
j:
	if u != 0 {
		goto C
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e8
	a9 = b + 432
	ba = 69440
	bb = 4
	bL = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	if bL&-129 == 67 {
		goto ak
	}
	v = 0
k:
	if v == 0 {
		goto al
	}
C:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = D
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fa
	fb = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fb
	fc = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fc
	Fn1300(m, b+3088, b+416, b+400, b+384)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fe
am:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fi
	goto b
aa:
	eP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eQ
	aX = b + 544
	aY = 69432
	aZ = 4
	bI = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	if bI&-129 == 67 {
		goto an
	}
	s = 0
l:
	if s == 0 {
		goto B
	}
	a0 = 0
	da = *(*int32)(unsafe.Add(a, _consts[42]))
	a1 = Fn1981(m, a0, 6)
	a = m.M
	db = *(*int32)(unsafe.Add(a, _consts[7]))
	a2 = a1 + db
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(a2))) = da + 26
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(a1)
	goto b
X:
	gp = *(*float64)(unsafe.Add(a, uint32(aR)))
	O = base.I32_trunc_sat_f64_u(gp)
	if aS == O {
		q = 1
		goto g
	}
	cM = 0
	P = *(*int32)(unsafe.Add(a, _consts[7]))
	Q = P + O
	cN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cN != aT {
		goto ao
	}
	if bF == 195 {
		goto ap
	}
	cO = Fn2091(m, aS, O, aT)
	a = m.M
	q = cO
	goto g
ao:
	q = cM
	goto g
ap:
	cP = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	cQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[48])))
	cR = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	cS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[48])))
	q = base.B2i32(cP == cQ) & base.B2i32(cR == cS)
	goto g
Z:
	gq = *(*float64)(unsafe.Add(a, uint32(aU)))
	R = base.I32_trunc_sat_f64_u(gq)
	if aV == R {
		r = 1
		goto h
	}
	cT = 0
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	T = S + R
	cU = *(*int32)(unsafe.Add(a, uint32(T)))
	if cU != aW {
		goto aq
	}
	if bG == 195 {
		goto ar
	}
	cV = Fn2091(m, aV, R, aW)
	a = m.M
	r = cV
	goto h
aq:
	r = cT
	goto h
ar:
	cW = *(*int32)(unsafe.Add(a, uint32(T+4)))
	cX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[49])))
	cY = *(*int32)(unsafe.Add(a, uint32(T+5)))
	cZ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[50])))
	r = base.B2i32(cW == cX) & base.B2i32(cY == cZ)
	goto h
an:
	gr = *(*float64)(unsafe.Add(a, uint32(aX)))
	U = base.I32_trunc_sat_f64_u(gr)
	if aY == U {
		s = 1
		goto l
	}
	c3 = 0
	V = *(*int32)(unsafe.Add(a, _consts[7]))
	W = V + U
	c4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if c4 != aZ {
		goto as
	}
	if bI == 195 {
		goto at
	}
	c5 = Fn2091(m, aY, U, aZ)
	a = m.M
	s = c5
	goto l
as:
	s = c3
	goto l
at:
	c6 = *(*int32)(unsafe.Add(a, uint32(W+4)))
	c7 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[51])))
	c8 = *(*int32)(unsafe.Add(a, uint32(W+4)))
	c9 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[51])))
	s = base.B2i32(c6 == c7) & base.B2i32(c8 == c9)
	goto l
al:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fg
	goto am
ai:
	gs = *(*float64)(unsafe.Add(a, uint32(a3)))
	X = base.I32_trunc_sat_f64_u(gs)
	if a4 == X {
		t = 1
		goto i
	}
	de = 0
	Y = *(*int32)(unsafe.Add(a, _consts[7]))
	Z = Y + X
	df = *(*int32)(unsafe.Add(a, uint32(Z)))
	if df != a5 {
		goto au
	}
	if bJ == 195 {
		goto av
	}
	dg = Fn2091(m, a4, X, a5)
	a = m.M
	t = dg
	goto i
au:
	t = de
	goto i
av:
	e1 = *(*int64)(unsafe.Add(a, uint32(Z+4)))
	e2 = *(*int64)(unsafe.Add(a, uint32(Y+2428)))
	e3 = *(*int64)(unsafe.Add(a, uint32(Z+4)))
	e4 = *(*int64)(unsafe.Add(a, uint32(Y+2428)))
	t = base.B2i32(e1 == e2) & base.B2i32(e3 == e4)
	goto i
aj:
	gt = *(*float64)(unsafe.Add(a, uint32(a6)))
	aa = base.I32_trunc_sat_f64_u(gt)
	if a7 == aa {
		u = 1
		goto j
	}
	dh = 0
	ab = *(*int32)(unsafe.Add(a, _consts[7]))
	ac = ab + aa
	di = *(*int32)(unsafe.Add(a, uint32(ac)))
	if di != a8 {
		goto aw
	}
	if bK == 195 {
		goto ax
	}
	dj = Fn2091(m, a7, aa, a8)
	a = m.M
	u = dj
	goto j
aw:
	u = dh
	goto j
ax:
	dk = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	dl = *(*int32)(unsafe.Add(a, uint32(ab+2444)))
	dm = *(*int32)(unsafe.Add(a, uint32(ac+7)))
	dn = *(*int32)(unsafe.Add(a, uint32(ab+2447)))
	u = base.B2i32(dk == dl) & base.B2i32(dm == dn)
	goto j
ak:
	gu = *(*float64)(unsafe.Add(a, uint32(a9)))
	ad = base.I32_trunc_sat_f64_u(gu)
	if ba == ad {
		v = 1
		goto k
	}
	do = 0
	ae = *(*int32)(unsafe.Add(a, _consts[7]))
	af = ae + ad
	dp = *(*int32)(unsafe.Add(a, uint32(af)))
	if dp != bb {
		goto ay
	}
	if bL == 195 {
		goto az
	}
	dq = Fn2091(m, ba, ad, bb)
	a = m.M
	v = dq
	goto k
ay:
	v = do
	goto k
az:
	dr = *(*int32)(unsafe.Add(a, uint32(af+4)))
	ds = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[52])))
	dt = *(*int32)(unsafe.Add(a, uint32(af+4)))
	du = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[52])))
	v = base.B2i32(dr == ds) & base.B2i32(dt == du)
	goto k
x:
	dz = 0
	fr = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fr
	dA = 8
	fs = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fs
	ft = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ft
	fu = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fw = *(*int64)(unsafe.Add(a, uint32(l2)))
	fx = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fx
	fy = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fv
	Fn656(m, b+960, b+304, b+288)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if o != 33 {
		goto aA
	}
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fA
	l = b + 896
	dC = 0
	dD = m.G0
	d = dD - 48
	m.G0 = d
	bc = *(*int32)(unsafe.Add(a, _consts[7]))
	gw = *(*float64)(unsafe.Add(a, uint32(b+272)))
	ag = bc + base.I32_trunc_sat_f64_u(gw)
	dE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if dE == dC {
		goto aB
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if dF != 0 {
		goto aC
	}
aB:
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bM
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bM
m:
	bO = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bO
	fB = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fB
	bd = base.I32_wrap_i64(bO)
	if bd == 33 {
		goto aD
	}
	if bd != 6 {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665131079630323712
D:
	m.G0 = d + 48
	fE = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fF
	be = b + 256
	bf = 69528
	bg = 8
	bP = *(*int64)(unsafe.Add(a, uint32(be)+8))
	if bP&-129 == 67 {
		goto aF
	}
	w = 0
n:
	b7 = base.F64_convert_i32_s(w)
aG:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = b7
	bQ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bQ
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = E
	fK = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	fM = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bQ
	fO = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fO
	Fn1307(m, b+928, b+240, b+224, b+208, b+192)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fU
	Fn1307(m, b+992, b+176, b+160, b+144, b+128)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	gz = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(B)+24)) = gz
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*uint8)(unsafe.Add(a, uint32(B)+32)) = uint8(bR)
	ak = base.I32_wrap_i64(bR)
	if uint32(ak) < 3 {
		goto t
	}
	dM = 0
	bh = *(*int32)(unsafe.Add(a, _consts[35]))
	if bh == dM {
		goto t
	}
	if uint32(g) < uint32(bh) {
		goto aH
	}
	dN = *(*int32)(unsafe.Add(a, _consts[37]))
	bi = int32(uint32(g) >> 5)
	bj = dN + bi&134217472 + bi&224
	fV = *(*int64)(unsafe.Add(a, uint32(bj)))
	fW = *(*int64)(unsafe.Add(a, uint32(bj)+16))
	if fV&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(fW^-1) == 0 {
		goto t
	}
aH:
	dO = *(*int32)(unsafe.Add(a, _consts[36]))
	dP = 1
	*(*uint8)(unsafe.Add(a, uint32(dO+int32(uint32(g)>>9)))) = uint8(dP)
t:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fY
	bk = b + 112
	bl = 69320
	bm = 8
	bS = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	if bS&-129 == 67 {
		goto aI
	}
	x = 0
o:
	if x == 0 {
		goto E
	}
	if ak != 33 {
		goto aJ
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f4
	n = b + 848
	dT = 0
	dU = m.G0
	e = dU - 48
	m.G0 = e
	bn = *(*int32)(unsafe.Add(a, _consts[7]))
	gB = *(*float64)(unsafe.Add(a, uint32(b+96)))
	ao = bn + base.I32_trunc_sat_f64_u(gB)
	dV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if dV == dT {
		goto aK
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if dW != 0 {
		goto aL
	}
aK:
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bT
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bT
p:
	bV = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bV
	f5 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = f5
	bo = base.I32_wrap_i64(bV)
	if bo == 33 {
		goto aM
	}
	if bo != 6 {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665131079630323712
F:
	m.G0 = e + 48
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f9
	bp = b + 80
	bq = 69528
	br = 8
	bW = *(*int64)(unsafe.Add(a, uint32(bp)+8))
	if bW&-129 == 67 {
		goto aO
	}
	y = 0
q:
	av = base.F64_convert_i32_s(y)
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = av
	if base.F64_eq(av, float64(0)) != 0 {
		goto E
	}
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[42]))
	bs = Fn1981(m, d1, 6)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, _consts[7]))
	bt = bs + d3
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(bt))) = d2 + 25
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(bs)
aQ:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gj
	goto b
aA:
	if o == 6 {
		goto aR
	}
	b6 = float64(0)
aS:
	b7 = b6
	goto aG
aC:
	dG = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	i = *(*int64)(unsafe.Add(a, uint32(bc+dG)))
	if i == 0 {
		bN = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = bN
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = bN
		goto m
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
		goto m
	}
	if i&4398046511104 != 0 {
		Fn1982(m, d+32, i)
		a = m.M
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto m
aE:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665148671816368128
	goto D
aD:
	fC = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fD
	Fn1045(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	gx = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gx))
	goto D
aF:
	gy = *(*float64)(unsafe.Add(a, uint32(be)))
	ah = base.I32_trunc_sat_f64_u(gy)
	if bf == ah {
		w = 1
		goto n
	}
	dH = 0
	ai = *(*int32)(unsafe.Add(a, _consts[7]))
	aj = ai + ah
	dI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if dI != bg {
		goto aT
	}
	if bP == 195 {
		goto aU
	}
	dJ = Fn2091(m, bf, ah, bg)
	a = m.M
	w = dJ
	goto n
aT:
	w = dH
	goto n
aU:
	fG = *(*int64)(unsafe.Add(a, uint32(aj+4)))
	fH = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[45])))
	fI = *(*int64)(unsafe.Add(a, uint32(aj+4)))
	fJ = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[45])))
	w = base.B2i32(fG == fH) & base.B2i32(fI == fJ)
	goto n
aR:
	b6 = float64(1)
	goto aS
E:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	ge = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gf
	gg = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gg
	gh = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gh
	Fn1300(m, b+1024, b+64, b+48, b+32)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto aQ
aI:
	gA = *(*float64)(unsafe.Add(a, uint32(bk)))
	al = base.I32_trunc_sat_f64_u(gA)
	if bl == al {
		x = 1
		goto o
	}
	dQ = 0
	am = *(*int32)(unsafe.Add(a, _consts[7]))
	an = am + al
	dR = *(*int32)(unsafe.Add(a, uint32(an)))
	if dR != bm {
		goto aV
	}
	if bS == 195 {
		goto aW
	}
	dS = Fn2091(m, bl, al, bm)
	a = m.M
	x = dS
	goto o
aV:
	x = dQ
	goto o
aW:
	fZ = *(*int64)(unsafe.Add(a, uint32(an+4)))
	f0 = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[57])))
	f1 = *(*int64)(unsafe.Add(a, uint32(an+4)))
	f2 = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[57])))
	x = base.B2i32(fZ == f0) & base.B2i32(f1 == f2)
	goto o
aJ:
	if ak == 6 {
		goto aX
	}
	b8 = float64(0)
aY:
	av = b8
	goto aP
aL:
	dX = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	j = *(*int64)(unsafe.Add(a, uint32(bn+dX)))
	if j == 0 {
		bU = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = bU
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = bU
		goto p
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = j
		goto p
	}
	if j&4398046511104 != 0 {
		Fn1982(m, e+32, j)
		a = m.M
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto p
aN:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665148671816368128
	goto F
aM:
	f6 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = f7
	Fn1045(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	gC = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gC))
	goto F
aO:
	gD = *(*float64)(unsafe.Add(a, uint32(bp)))
	ap = base.I32_trunc_sat_f64_u(gD)
	if bq == ap {
		y = 1
		goto q
	}
	dY = 0
	aq = *(*int32)(unsafe.Add(a, _consts[7]))
	ar = aq + ap
	dZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if dZ != br {
		goto aZ
	}
	if bW == 195 {
		goto a0
	}
	d0 = Fn2091(m, bq, ap, br)
	a = m.M
	y = d0
	goto q
aZ:
	y = dY
	goto q
a0:
	ga = *(*int64)(unsafe.Add(a, uint32(ar+4)))
	gb = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[45])))
	gc = *(*int64)(unsafe.Add(a, uint32(ar+4)))
	gd = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[45])))
	y = base.B2i32(ga == gb) & base.B2i32(gc == gd)
	goto q
aX:
	b8 = float64(1)
	goto aY
}
func Fn517(m *base.Module, l0 int32) {
	a := m.M
	var b3, b, b4, b5, b6, aj, b7, O, g, s, t, ak, al, b8, i, n int32
	var b9, ca, cb, P, cc, am, Q, u, cd, ce, an, cf, cg, ch, ci, ao int32
	var ap, R, v, cj, ck, cl, aq, cm, j, o, cn, co, cp, S, cq, ar int32
	var T, w, cr, cs, as, ct, cu, cv, cw, x, cx, cy, at, cz, cA, au int32
	var cB, p, cC, av, cD, aw, cE, ax, ay, U, y, cF, cG, cH, cI, z int32
	var cJ, cK, A, az, aA, aB, cL, cM, cN, aC, cO, aD, cP, aE, aF, V int32
	var B, cQ, cR, cS, cT, C, cU, cV, aG, cW, cX, cY, cZ, W, aH, aI int32
	var aJ, aK, c0, aL, c1, X, aM, aN, c2, c3, c4, c5, c6, c7, aO, c8 int32
	var aP, aQ, Y, D, c9, da, db, dc, E, dd, de, F, aR, aS, aT, df int32
	var dg, dh, di, dj, dk, aU, aV, aW, Z, G, dl, dm, dn, do, q, dp int32
	var aX, H, aY, aZ, a0, dq, a1, a2, aa, I, dr, ds, dt, r, J, a3 int32
	var du, a4, dv, ab, a5, a6, dw, dx, a7, dy, dz, dA, dB, dC int32
	var c, dD, dE, a8, ac, dF, dG, a9, ba, ad, bb, ae, bc, bd, K, be int64
	var bf, bg, dH, dI, dJ, bh, af, dK, dL, bi, bj, ag, bk, ah, bl, bm int64
	var L, bn, bo, bp, dM, k, dN, dO, h, dP, dQ, bq, br, bs, bt, dR int64
	var dS, dT, dU, bu, bv, dV, dW, dX, dY, dZ, d0, d1, d2, bw, bx, by int64
	var bz, bA, bB, bC, ai, d3, d4, bD, bE, d5, d6, d7, d8, d9, ea, eb int64
	var ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er int64
	var es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, bF int64
	var bG, bH, bI, bJ, N, bK, bL, eH, eI, eJ, bM, l, bN, bO, eK, eL int64
	var eM, eN, bP, bQ, eO, eP, eQ, eR, eS, eT, bR int64
	var d, eU, e, bS, bT, bU, bV, bW, bX, bY, bZ, f, b0, b1, b2 float64
	_, _, _, _, _, _, _ = b6, ca, cf, ci, co, ct, cw
	b3 = m.G0
	b = b3 - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(b4-(b+848)) < 131073 {
		goto g
	}
	Fn474(m, b+848)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
g:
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
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	b6 = 0
	aj = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = aj + 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	b7 = *(*int32)(unsafe.Add(a, _consts[59]))
	O = b7 + aj<<4
	d = *(*float64)(unsafe.Add(a, uint32(O)+8))
	g = *(*int32)(unsafe.Add(a, uint32(O)+4))
	s = *(*int32)(unsafe.Add(a, uint32(O)))
	switch s + -4 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	case 11:
		goto w
	}
	if s&-2 != 16 {
		goto x
	}
	cB = *(*int32)(unsafe.Add(a, _consts[60]))
	p = base.I32_trunc_sat_f64_u(d)
	if uint32(cB) <= uint32(p) {
		goto h
	}
	cC = *(*int32)(unsafe.Add(a, _consts[61]))
	h = *(*int64)(unsafe.Add(a, uint32(cC+p<<3)))
	if h == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(h) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h
i:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dQ
h:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if cD != 0 {
		goto j
	}
	eU = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.I32_trunc_sat_f64_u(eU) != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = d
	if s != 16 {
		goto z
	}
	aw = b + 784
	cE = 2
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1)+uint32(_consts[9]))))
	U = ax * 12
	y = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[10])))
	cF = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[11])))
	if uint32(cF) <= uint32(y) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[10]))) = y + ay
	cG = *(*int32)(unsafe.Add(a, _consts[12]))
	cH = 7
	*(*uint8)(unsafe.Add(a, uint32(cG+int32(uint32(y)>>4)))) = uint8(cH)
	z = y
B:
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aw))) = base.F64_convert_i32_u(z)
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, _consts[7]))
	A = cK + z
	*(*uint16)(unsafe.Add(a, uint32(A)+2)) = uint16(cE)
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(cJ)
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = 65536
	az = z + 16
	aA = 2147483647
	if uint32(az) < uint32(aA) {
		goto C
	}
	aB = aA
D:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aB
	bq = 6
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bq
	br = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = br
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bs
	bt = 4682479174093373440
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bs
	Fn671(m, b+624, b+112, b+96, 132808088)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dU
	Fn681(m, b+640, b+80, b+64)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bu = 4682479174093373440
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bu
	bv = 6
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	dV = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dY
	Fn1333(m, b+816, b+48, b+32, b+16)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
E:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bx
	*(*int64)(unsafe.Add(a, uint32(b))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	cX = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(p) < uint32(cX) {
		goto F
	}
	cY = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[61]))
	W = p<<1 + 64
	aH = 3
	aI = Fn470(m, cZ, W<<(uint(aH)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[61])) = aI
	aJ = *(*int32)(unsafe.Add(a, _consts[60]))
	aK = (W - aJ) << (uint(aH) % 32)
	if aK == cY {
		goto G
	}
	base.MemoryFill(m, aI+aJ<<3, int32(0), aK)
G:
	*(*int32)(unsafe.Add(a, _consts[60])) = W
F:
	e = *(*float64)(unsafe.Add(a, uint32(b)))
	by = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bz = by + -1
	if 3 < uint64(bz) {
		goto d
	}
	switch base.I32_wrap_i64(bz) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto H
	}
	bA = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(bA) {
		goto I
	}
	bB = bA
J:
	ai = bB
k:
	c2 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(c2+p<<3))) = ai
j:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d4
b:
	m.G0 = b + 2896
	return
a:
	return
K:
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bR
	*(*int64)(unsafe.Add(a, uint32(l0))) = bR
	goto b
L:
	Fn517(m, b+816)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bM = 6
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bM
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = l
	bN = 7
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = l
	bO = 4678799108675207168
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = l
	eK = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eL
	Fn751(m, b+656, b+496, b+480, b+464, b+448)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eN
	Fn517(m, b+800)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bP
	bQ = 4679563819012325376
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bP
	eO = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eR
	Fn674(m, b+640, b+432, b+416, b+400, 1390467095)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eT
	goto b
M:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
N:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	b1 = float64(0)
	if base.F64_ne(d, b1) != 0 {
		goto O
	}
	b2 = b1
P:
	*(*float64)(unsafe.Add(a, uint32(l0))) = b2
	goto b
Q:
	dk = 0
	aU = *(*int32)(unsafe.Add(a, _consts[7]))
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[9]))))
	Z = aV * 12
	G = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[10])))
	dl = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[11])))
	if uint32(dl) <= uint32(G) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[10]))) = G + aW
	dm = *(*int32)(unsafe.Add(a, _consts[12]))
	dn = 72
	*(*uint8)(unsafe.Add(a, uint32(dm+int32(uint32(G)>>4)))) = uint8(dn)
	q = G
S:
	dp = 0
	aX = *(*int32)(unsafe.Add(a, _consts[7]))
	H = aX + q
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = dp
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 4
	aY = q + 16
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(H))) = dk
	base.MemoryFill(m, aX+aY, int32(0), int32(32))
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(aU+q))) = aZ
	bX = float64(0)
	bY = base.F64_convert_i32_u(q)
	if base.F64_gt(d, bX) == aZ {
		goto T
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	bZ = bX
U:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bY
	Fn517(m, b+800)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	a1 = 72
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(a0<<1)+uint32(_consts[9]))))
	aa = a0 * 12
	I = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[10])))
	dr = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[11])))
	if uint32(dr) <= uint32(I) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[10]))) = I + a2
	ds = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(ds+int32(uint32(I)>>4)))) = uint8(a1)
	r = I
W:
	J = aU + r
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	eF = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eG
	a3 = b + 384
	f = *(*float64)(unsafe.Add(a, uint32(a3)))
	bF = *(*int64)(unsafe.Add(a, uint32(a3)+8))
	bG = bF + -1
	if 3 < uint64(bG) {
		goto e
	}
	switch base.I32_wrap_i64(bG) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto X
	}
	bH = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bH) {
		goto Y
	}
	bI = bH
Z:
	N = bI
l:
	dw = 0
	dx = *(*int32)(unsafe.Add(a, _consts[7]))
	a7 = dx + r
	*(*int32)(unsafe.Add(a, uint32(a7))) = 1
	if N == 0 {
		goto aa
	}
	bK = N
ab:
	*(*int64)(unsafe.Add(a, uint32(a7+dw)+16)) = bK
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(r)
	bL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bL
	eH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eJ
	Fn669(m, b+640, b+368, b+352)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	b0 = base.F64_add(bZ, float64(1))
	if base.F64_lt(b0, d) != 0 {
		bZ = b0
		goto U
	}
T:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = bY
	goto b
ac:
	aO = b + 816
	c8 = 2
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[9]))))
	Y = aP * 12
	D = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[10])))
	c9 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[11])))
	if uint32(c9) <= uint32(D) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[10]))) = D + aQ
	da = *(*int32)(unsafe.Add(a, _consts[12]))
	db = 7
	*(*uint8)(unsafe.Add(a, uint32(da+int32(uint32(D)>>4)))) = uint8(db)
	E = D
ae:
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aO))) = base.F64_convert_i32_u(E)
	dd = 0
	de = *(*int32)(unsafe.Add(a, _consts[7]))
	F = de + E
	*(*uint16)(unsafe.Add(a, uint32(F)+2)) = uint16(c8)
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(dd)
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = 65536
	aR = E + 16
	aS = 2147483647
	if uint32(aR) < uint32(aS) {
		goto af
	}
	aT = aS
ag:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aT
	ej = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ek
	bU = float64(0)
	if base.F64_gt(d, bU) == 0 {
		goto ah
	}
	bV = bU
ai:
	Fn517(m, b+672)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eo
	Fn517(m, b+784)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if dh != 1 {
		goto aj
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eu
	Fn659(m, b+768, b+288, b+272, b+256)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
ak:
	bW = base.F64_add(bV, float64(1))
	if base.F64_lt(bW, d) != 0 {
		bV = bW
		goto ai
	}
ah:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eE
	goto b
al:
	Fn517(m, b+752)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	Fn517(m, b+736)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bD
	bE = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bD
	Fn2110(m, b+800, b+240, 70232, 1051336)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d6
	Fn517(m, b+720)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 2
	bS = float64(0)
	if base.F64_ne(d, bS) != 0 {
		goto am
	}
	bT = bS
an:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bT
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ei
	Fn1940(m, l0, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto b
z:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d2
	Fn518(m, b+816, b+128)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto E
c:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d0
	goto b
u:
	aC = b + 832
	cO = *(*int32)(unsafe.Add(a, _consts[65]))
	aD = g + 4
	if uint32(aD) < 8193 {
		goto ao
	}
	cP = Fn2003(m, aD, 195)
	a = m.M
	C = cP
m:
	cU = 0
	cV = *(*int32)(unsafe.Add(a, _consts[7]))
	aG = cV + C
	*(*int32)(unsafe.Add(a, uint32(aG))) = g
	if g == cU {
		goto ap
	}
	base.MemoryCopy(m, aG+4, cO+base.I32_trunc_sat_f64_u(d), g)
ap:
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(aC))) = base.F64_convert_i32_u(C)
	goto c
w:
	cA = *(*int32)(unsafe.Add(a, _consts[66]))
	k = *(*int64)(unsafe.Add(a, uint32(cA+base.I32_trunc_sat_f64_u(d)<<3)))
	if 18444492273895866367 < uint64(k) {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = k
n:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dO
	goto c
v:
	t = g << 1
	ak = t + 4
	if uint32(ak) < 8193 {
		goto ar
	}
	al = 67
	b8 = m.G0
	i = b8 - 32
	m.G0 = i
	n = ak
o:
	b9 = *(*int32)(unsafe.Add(a, _consts[35]))
	if b9 != 0 {
		goto as
	}
	Fn2005(m)
	a = m.M
	goto o
f:
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[7]))
	at = cy + x
	*(*int32)(unsafe.Add(a, uint32(at))) = g
	if t == cx {
		goto at
	}
	cz = *(*int32)(unsafe.Add(a, _consts[65]))
	base.MemoryCopy(m, at+4, cz+base.I32_trunc_sat_f64_u(d), t)
at:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 67
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(x)
	goto c
ar:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+11)>>3))+uint32(_consts[67]))))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[9]))))
	R = ao * 12
	v = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[10])))
	cj = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[11])))
	if uint32(cj) <= uint32(v) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[10]))) = v + ap
	ck = *(*int32)(unsafe.Add(a, _consts[12]))
	cl = 67
	*(*uint8)(unsafe.Add(a, uint32(ck+int32(uint32(v)>>4)))) = uint8(cl)
	x = v
	goto f
av:
	x = an
	goto f
aw:
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = cg
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	dH = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(dH) >> 20)
	ch = *(*int32)(unsafe.Add(a, _consts[70]))
	ci = Fn1975(m, ch, 33561946, i)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = i + 32
	goto av
ax:
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[10]))) = u + am
	ce = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(ce+int32(uint32(u)>>4)))) = uint8(al)
	an = u
	goto p
as:
	ca = 0
	dD = *(*int64)(unsafe.Add(a, _consts[71]))
	dE = *(*int64)(unsafe.Add(a, _consts[72]))
	a8 = dD + dE
	ac = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	dF = *(*int64)(unsafe.Add(a, _consts[74]))
	if dF < 51 {
		ae = ac
		goto ay
	}
	dG = *(*int64)(unsafe.Add(a, _consts[75]))
	a9 = dG << 1
	ba = 134217728
	if a9 < ba {
		goto az
	}
	ad = ba
aA:
	if ac < ad {
		goto aB
	}
	bb = ac
aC:
	ae = bb
ay:
	bc = 134217728
	bd = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	if uint64(bd) < uint64(bc) {
		goto aD
	}
	K = 0
aE:
	be = 1048576
	if uint64(be) < uint64(K) {
		goto aF
	}
	bf = be
aG:
	if uint64(K) < uint64(ae) {
		goto aH
	}
	bg = ae
aI:
	if a8 < bg {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn2024(m, a8)
	a = m.M
aJ:
	if uint32(n) < 8193 {
		goto aK
	}
	cb = Fn2025(m, n, al)
	a = m.M
	an = cb
	goto p
az:
	ad = a9
	goto aA
aB:
	bb = ad
	goto aC
aD:
	K = int64(uint64(bc-bd) >> 2)
	goto aE
aF:
	bf = K
	goto aG
aH:
	bg = bf
	goto aI
aK:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[67]))))
	cc = Fn2023(m, P)
	a = m.M
	if cc == 0 {
		goto aw
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[9]))))
	Q = P * 12
	u = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[10])))
	cd = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[11])))
	if uint32(cd) <= uint32(u) {
		n = am
		goto o
	}
	goto ax
au:
	aq = 67
	cm = m.G0
	j = cm - 32
	m.G0 = j
	o = ap
q:
	cn = *(*int32)(unsafe.Add(a, _consts[35]))
	if cn != 0 {
		goto aL
	}
	Fn2005(m)
	a = m.M
	goto q
aM:
	x = as
	goto f
aN:
	ct = 0
	cu = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = cu
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	dM = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(dM) >> 20)
	cv = *(*int32)(unsafe.Add(a, _consts[70]))
	cw = Fn1975(m, cv, 33561946, j)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = j + 32
	goto aM
aO:
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[10]))) = w + ar
	cs = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(cs+int32(uint32(w)>>4)))) = uint8(aq)
	as = w
	goto r
aL:
	co = 0
	dI = *(*int64)(unsafe.Add(a, _consts[71]))
	dJ = *(*int64)(unsafe.Add(a, _consts[72]))
	bh = dI + dJ
	af = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	dK = *(*int64)(unsafe.Add(a, _consts[74]))
	if dK < 51 {
		ah = af
		goto aP
	}
	dL = *(*int64)(unsafe.Add(a, _consts[75]))
	bi = dL << 1
	bj = 134217728
	if bi < bj {
		goto aQ
	}
	ag = bj
aR:
	if af < ag {
		goto aS
	}
	bk = af
aT:
	ah = bk
aP:
	bl = 134217728
	bm = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	if uint64(bm) < uint64(bl) {
		goto aU
	}
	L = 0
aV:
	bn = 1048576
	if uint64(bn) < uint64(L) {
		goto aW
	}
	bo = bn
aX:
	if uint64(L) < uint64(ah) {
		goto aY
	}
	bp = ah
aZ:
	if bh < bp {
		goto a0
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn2024(m, bh)
	a = m.M
a0:
	if uint32(o) < 8193 {
		goto a1
	}
	cp = Fn2025(m, o, aq)
	a = m.M
	as = cp
	goto r
aQ:
	ag = bi
	goto aR
aS:
	bk = ag
	goto aT
aU:
	L = int64(uint64(bl-bm) >> 2)
	goto aV
aW:
	bo = L
	goto aX
aY:
	bp = bo
	goto aZ
a1:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[67]))))
	cq = Fn2023(m, S)
	a = m.M
	if cq == 0 {
		goto aN
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[9]))))
	T = S * 12
	w = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[10])))
	cr = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[11])))
	if uint32(cr) <= uint32(w) {
		o = ar
		goto q
	}
	goto aO
aq:
	if k&4398046511104 != 0 {
		au = b + 640
		*(*int64)(unsafe.Add(a, uint32(au)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto n
x:
	switch s + -1 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto a2
	default:
		goto K
	case 11:
		goto Q
	case 12:
		goto ac
	case 13:
		goto al
	case 14:
		goto c
	case 17:
		goto L
	}
y:
	if h&4398046511104 != 0 {
		av = b + 640
		*(*int64)(unsafe.Add(a, uint32(av)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto i
A:
	cI = Fn2003(m, ay, 7)
	a = m.M
	z = cI
	goto B
C:
	aB = az
	goto D
a2:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	goto b
ao:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+11)>>3))+uint32(_consts[67]))))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<1)+uint32(_consts[9]))))
	V = aE * 12
	B = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[10])))
	cQ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[11])))
	if !(uint32(cQ) <= uint32(B)) {
		*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[10]))) = B + aF
		cR = *(*int32)(unsafe.Add(a, _consts[12]))
		cS = 195
		*(*uint8)(unsafe.Add(a, uint32(cR+int32(uint32(B)>>4)))) = uint8(cS)
		C = B
		goto m
	}
	cT = Fn2003(m, aF, 195)
	a = m.M
	C = cT
	goto m
d:
	ai = by<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto k
H:
	if base.F64_ge(e, float64(0)) == 0 {
		goto a3
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
a3:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto s
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto s
	}
	aN = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
a4:
	ai = base.I64_extend_i32_u(aN) | -2212217395085312
	goto k
I:
	bB = 9221120237041090560
	goto J
s:
	c0 = 0
	aL = Fn1981(m, c0, 4)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, _consts[7]))
	X = aL + c1
	bC = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(X))) = base.F64_lt(e, float64(0))
	if uint64(bC) < 4294967296 {
		goto a5
	}
	aM = 2
a6:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aM
	aN = aL
	goto a4
a5:
	aM = 1
	goto a6
am:
	bT = float64(1)
	goto an
ad:
	dc = Fn2003(m, aQ, 7)
	a = m.M
	E = dc
	goto ae
af:
	aT = aR
	goto ag
aj:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eA
	Fn659(m, b+640, b+336, b+320, b+304)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eC
	goto ak
R:
	do = Fn2003(m, aW, 72)
	a = m.M
	q = do
	goto S
V:
	dt = Fn2003(m, a2, a1)
	a = m.M
	r = dt
	goto W
e:
	N = bF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto l
X:
	if base.F64_ge(f, float64(0)) == 0 {
		goto a7
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
a7:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto t
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto t
	}
	a6 = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
a8:
	N = base.I64_extend_i32_u(a6) | -2212217395085312
	goto l
Y:
	bI = 9221120237041090560
	goto Z
t:
	du = 0
	a4 = Fn1981(m, du, 4)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, _consts[7]))
	ab = a4 + dv
	bJ = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(ab))) = base.F64_lt(f, float64(0))
	if uint64(bJ) < 4294967296 {
		goto a9
	}
	a5 = 2
ba:
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = a5
	a6 = a4
	goto a8
a9:
	a5 = 1
	goto ba
aa:
	bK = -2243003720663040
	goto ab
O:
	b2 = float64(1)
	goto P
}
func Fn522(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, aQ, b, P, Q, c, i, j, R, aR, aS, aT, aU, aV, aW, S int32
	var aX, aY, T, U, E, y, aZ, a0, a1, a2, t, a3, V, z, W, a4 int32
	var k, o, X, a5, a6, a7, Y, Z, F, A, a8, a9, ba, u, B, aa int32
	var bb, ab, bc, G, ac, ad, bd, be, ae, bf, bg, af, ag, ah, bh, bi int32
	var ai, H, I, v, aj, bj, bk, ak, bl, al, bm, am, an, e, d, f int32
	var ao, bn, bo, bp, ap, bq, aq, br, bs, bt, ar, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, as, at, J, au, av, bF, K, bG, bH, bI int32
	var bJ int32
	var l, bK, bL, p, bM, w, n, bN, g, bO, bP, bQ float64
	var h, L, bR, aw, bS, bT, bU, bV, bW, bX, ax, s, bY, bZ, b0, ay int64
	var b1, b2, b3, b4, b5, b6, az, b7, b8, b9, aA, aB, aC, aD, aE, C int64
	var aF, aG, ca, cb, cc, N, aH, q, cd, ce, cf, cg, r, O, ch, ci int64
	var aI, aJ, cj, aK, ck, aL, aM, D, cl, cm, cn, co, cp, cq, cr, cs int64
	var ct, cu, cv, cw, aN, aO, cx, cy, cz, aP int64
	_, _, _, _, _ = bg, bi, bj, bu, bB
	x = 0
	aQ = m.G0
	b = aQ - 4928
	m.G0 = b
	P = 33030144
	Q = -1
	l = float64(0)
	c = x
	i = x
	j = x
	R = x
r:
	if Q == 1 {
		g = l
		e = c
		d = i
		f = j
		ao = R
		goto f
	}
	if uint32(P) <= uint32(b+768) {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aR-(b+768)) < 131073 {
		goto g
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = j
	Fn474(m, b+768)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
g:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = L
	bR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bR
	if L == 1 {
		goto s
	}
	if base.I32_wrap_i64(L) == 1 {
		goto h
	}
t:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if aw == 1 {
		goto u
	}
	if base.I32_wrap_i64(aw) == 1 {
		goto i
	}
v:
	S = 0
	aX = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = S
	if aX == S {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = j
	Fn473(m, b+560)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[81])) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[82])) = bZ
w:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = j
	T = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[9]))))
	E = T * 12
	y = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[10])))
	aZ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[11])))
	if uint32(aZ) <= uint32(y) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[10]))) = y + U
	a0 = *(*int32)(unsafe.Add(a, _consts[12]))
	a1 = 72
	*(*uint8)(unsafe.Add(a, uint32(a0+int32(uint32(y)>>4)))) = uint8(a1)
	t = y
y:
	a3 = 0
	V = *(*int32)(unsafe.Add(a, _consts[7]))
	z = V + t
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 4
	W = t + 16
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	base.MemoryFill(m, V+W, int32(0), int32(32))
	a4 = 0
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	o = k + t
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 72
	p = base.F64_convert_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = p
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bM = *(*float64)(unsafe.Add(a, uint32(l2)))
	X = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	w = float64(0)
z:
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = w
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ay
	if b0 != ay {
		goto A
	}
	if base.F64_lt(w, bM) != 0 {
		goto j
	}
B:
	bg = 0
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = af + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = ag
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = N
	bN = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = N
	ah = b + 696
	bh = *(*int32)(unsafe.Add(a, _consts[2]))
	if af < bh {
		al = ag
		goto k
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = k
	bi = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	if ai <= H {
		aj = H
		goto C
	}
	I = H
D:
	if I != 0 {
		goto E
	}
	v = 8
F:
	if v < ai {
		I = v
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = v
	aj = v
C:
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[3]))
	ak = Fn470(m, bk, aj*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[3])) = ak
	if ak != 0 {
		goto G
	}
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(l0))) = aP
	m.G0 = b + 4928
	return
b:
	goto H
a:
	bE = int32(m.ExcTag)
	cz = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bE == 0 {
		goto I
	}
	m.ExcPending = 1
J:
	return
f:
	if ao != 0 {
		goto K
	}
	bO = *(*float64)(unsafe.Add(a, uint32(l1)))
	if uint32(P) <= uint32(b+2848) {
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bn-(b+2848)) < 131073 {
		goto l
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = f
	Fn474(m, b+2848)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
l:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aH
	bp = *(*int32)(unsafe.Add(a, _consts[83]))
	ap = base.I32_trunc_sat_f64_u(bO)
	if uint32(bp) <= uint32(ap) {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, _consts[84]))
	q = *(*int64)(unsafe.Add(a, uint32(bq+ap<<3)))
	if q == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(q) {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = q
n:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ce
m:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cg
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if br == 0 {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bs == 0 {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int64)(unsafe.Add(a, uint32(f+bt)))
	if r == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(r) {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = r
d:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aJ
	cj = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cj
	if base.I32_wrap_i64(aJ) != 0 {
		goto N
	}
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aK
	*(*float64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	ck = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ck
	Fn1095(m, b+704, b+152, 0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
N:
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aL
	aM = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aM
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = f
	cl = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	Fn589(m, b+672, b+136, b+120, b+104)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = f
	cn = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cs
	Fn1049(m, b+656, b+88, b+72, b+56)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = f
	ct = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cu
	Fn480(m, b+424, b+40)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = bC + -1
	cv = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cw
O:
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aN
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aO
	cx = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cy
	Fn481(m, b+368, b+24, b+8)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = j
	Fn521(m, b+640)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
s:
	bK = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.F64_ne(bK, float64(-2)) != 0 {
		goto t
	}
	goto h
i:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = j
	bS = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bS
	bT = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bT
	Fn2110(m, b+736, b+344, 70272, 1051480)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = j
	bU = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bV
	bW = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bW
	bX = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bX
	Fn1311(m, b+624, b+328, b+312)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ax
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = s
	Fn476(m, b+576, b+296, b+280)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
u:
	bL = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.F64_ne(bL, float64(-1)) != 0 {
		goto v
	}
	goto i
x:
	a2 = Fn2003(m, U, 72)
	a = m.M
	t = a2
	goto y
j:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b6
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = az
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b7
	Fn482(m, b+704, b+232)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = k
	Y = 72
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[9]))))
	F = X * 12
	A = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[10])))
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[11])))
	if uint32(a8) <= uint32(A) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[10]))) = A + Z
	a9 = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(a9+int32(uint32(A)>>4)))) = uint8(Y)
	u = A
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = k
	B = k + u
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = u + 16
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = o
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b9
	aa = b + 216
	n = *(*float64)(unsafe.Add(a, uint32(aa)))
	aA = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	aB = aA + -1
	if 3 < uint64(aB) {
		goto e
	}
	switch base.I32_wrap_i64(aB) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto R
	}
	aC = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(aC) {
		goto S
	}
	aD = aC
T:
	C = aD
o:
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[7]))
	ae = be + u
	*(*int32)(unsafe.Add(a, uint32(ae))) = 1
	if C == 0 {
		goto U
	}
	aF = C
V:
	*(*int64)(unsafe.Add(a, uint32(ae+bd)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = k
	ca = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	Fn669(m, b+528, b+200, b+184)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	w = base.F64_add(w, float64(1))
	goto z
A:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = k
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b4
	a5 = Fn2105(m, b+264, b+248)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != -1 {
		goto B
	}
	goto j
P:
	ba = Fn2003(m, Z, Y)
	a = m.M
	u = ba
	goto Q
e:
	C = aA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto o
R:
	if base.F64_ge(n, float64(0)) == 0 {
		goto W
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto e
	}
W:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto p
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto p
	}
	ad = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
X:
	C = base.I64_extend_i32_u(ad) | -2212217395085312
	goto o
S:
	aD = 9221120237041090560
	goto T
p:
	bb = 0
	ab = Fn1981(m, bb, 4)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, _consts[7]))
	G = ab + bc
	aE = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(G))) = base.F64_lt(n, float64(0))
	if uint64(aE) < 4294967296 {
		goto Y
	}
	ac = 2
Z:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ac
	ad = ab
	goto X
Y:
	ac = 1
	goto Z
U:
	aF = -2243003720663040
	goto V
k:
	bm = *(*int32)(unsafe.Add(a, _consts[3]))
	am = bm + al*164 + -164
	an = b + 364
	if an == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	g = p
	e = ah
	d = o
	f = k
	ao = 0
	goto f
G:
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	al = bl
	goto k
E:
	v = I << 1
	goto F
aa:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aI
	goto d
K:
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = bv + -1
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = O
	bP = *(*float64)(unsafe.Add(a, uint32(b)+520))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bP
	*(*int64)(unsafe.Add(a, uint32(e))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = g
	ch = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ch
	ci = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ci
	Fn523(m, b+400, b+168)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto O
L:
	if q&4398046511104 != 0 {
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = f
		aq = b + 2832
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto n
M:
	if r&4398046511104 != 0 {
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = f
		ar = b + 488
		*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+488)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto d
I:
	as = int32(cz)
	m.G0 = b
	at = *(*int32)(unsafe.Add(a, uint32(as+4)))
	J = *(*int32)(unsafe.Add(a, uint32(as)))
	au = b + 364
	av = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if av == 0 {
		goto q
	}
	if au == 0 {
		goto q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(J)))
	if bF == au {
		goto ab
	}
	K = 0
ac:
	if K != 0 {
		bG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
		bH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
		bQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
		bI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
		Q = K
		l = bQ
		c = bI
		i = bH
		j = bG
		R = at
		goto r
	}
	Fn23(m, J, at)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	K = av
	goto ac
}
func Fn577(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bo, b, ad, aw, B, bp, e, bq, ax, ay, c, h, P, ae, az, aA int32
	var aB, aC, aD, aE, C, t, aF, aG, aH, af, f, br, aI, aJ, Q, R int32
	var aK, aL, aM, bs, aN, aO, aP, aQ, i, aR, bt, aS, aT, ag, x, ah int32
	var aU, bu, D, aV, aW, bv, E, aX, aY, bw, ai, S, aZ, a0, aj, g int32
	var F, ak, bx, a1, G, a2, a3, a4, al, H, a5, a6, T, a7, l, a8 int32
	var U, by, bz, bA, bB, bC int32
	var d, y, bD, bE, bF, p, bG, bH, bI, bJ, bK, bL, bM, bN, a9, bO int64
	var ba, bP int64
	var bQ, z, u, V, j, I, bb, q, v, am, J, an, W, K, L, w float64
	var bc, X, ao, r, ap, n, bd, be, aq, A, ar, as, bf, at, o, s float64
	var bg, au, N, bh, av, bi, k, bj, bk, bl, Y, Z, aa, ab, ac, O float64
	var bm, bR, bn float64
	bo = m.G0
	b = bo - 336
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	bQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	ad = base.I32_trunc_sat_f64_u(bQ)
	aw = 2147483647
	if uint32(ad) < uint32(aw) {
		goto w
	}
	B = aw
x:
	bp = 0
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	bq = *(*int32)(unsafe.Add(a, uint32(e+ad)))
	z = base.F64_add(base.F64_convert_i32_u(B), base.F64_convert_i32_s(bq))
	if base.F64_gt(z, float64(-2.147483649e+09)) == bp {
		goto p
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto p
	}
	c = base.I32_trunc_sat_f64_s(z)
y:
	h = e + B
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	switch P + -43 {
	case 0, 2:
		goto z
	default:
	}
	I = math.Float64frombits(uint64(0x7ff8000000000000))
	t = B + 4
	if c < t {
		f = t
		q = I
		goto b
	}
	if uint32((P+-58)&255) < 246 {
		f = t
		q = I
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if uint32((aF+-58)&255) < 246 {
		f = t
		q = I
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if uint32((aG+-58)&255) < 246 {
		f = t
		q = I
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+7)))
	if uint32((aH+-58)&255) < 246 {
		f = t
		q = I
		goto b
	}
	af = -48
	bb = float64(10)
	f = t
	q = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_convert_i32_u(P*10+-480), base.F64_convert_i32_u(aF+af)), bb), base.F64_convert_i32_u(aG+af)), bb), base.F64_convert_i32_u(aH+af))
b:
	if c <= f {
		v = float64(0)
		goto A
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(e+f)+4)))
	v = base.F64_convert_i32_u(br)
A:
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto q
	}
	Q = base.I32_trunc_sat_f64_s(v)
B:
	switch Q + -45 {
	case 0, 2:
		goto C
	default:
		i = f
		K = float64(0)
		L = float64(1)
	}
r:
	aR = i + 1
	if c <= aR {
		w = float64(0)
		goto D
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(e+i)+4)))
	w = base.F64_convert_i32_u(bt)
D:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto s
	}
	ag = base.I32_trunc_sat_f64_s(w)
E:
	x = e + i
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(x)+5)))
	if ag&-33 == 84 {
		goto t
	}
	if base.B2i32(ag == 32)&base.B2i32(uint32((ah+-48)&255) < 10) != 0 {
		goto t
	}
	if Q == 47 {
		goto F
	}
	bc = float64(0)
G:
	X = float64(0)
	U = i
	Y = X
	Z = bc
	aa = X
	ab = X
	ac = X
h:
	if base.F64_gt(L, float64(31)) != 0 {
		goto e
	}
	if base.F64_lt(L, float64(1)) != 0 {
		goto e
	}
	if base.F64_gt(K, float64(11)) != 0 {
		goto e
	}
	if base.F64_lt(K, float64(0)) != 0 {
		goto e
	}
	if U == c {
		goto H
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
c:
	m.G0 = b + 336
	return
p:
	if base.F64_lt(z, float64(0)) != 0 {
		goto I
	}
	ax = 2147483647
J:
	if base.F64_ne(z, z) != 0 {
		goto K
	}
	ay = ax
L:
	c = ay
	goto y
w:
	B = ad
	goto x
I:
	ax = -2147483648
	goto J
K:
	ay = 0
	goto L
z:
	u = math.Float64frombits(uint64(0x7ff8000000000000))
	ae = B + 7
	if c < ae {
		j = u
		goto d
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if uint32((az+-58)&255) < 246 {
		j = u
		goto d
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if uint32((aA+-58)&255) < 246 {
		j = u
		goto d
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+7)))
	if uint32((aB+-58)&255) < 246 {
		j = u
		goto d
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if uint32((aC+-58)&255) < 246 {
		j = u
		goto d
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if uint32((aD+-58)&255) < 246 {
		j = u
		goto d
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	if uint32((aE+-58)&255) < 246 {
		j = u
		goto d
	}
	C = -48
	V = float64(10)
	j = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_convert_i32_u(az*10+-480), base.F64_convert_i32_u(aA+C)), V), base.F64_convert_i32_u(aB+C)), V), base.F64_convert_i32_u(aC+C)), V), base.F64_convert_i32_u(aD+C)), V), base.F64_convert_i32_u(aE+C))
d:
	if P != 45 {
		f = ae
		q = j
		goto b
	}
	if base.F64_ne(j, float64(0)) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
		goto c
	}
	f = ae
	q = base.F64_neg(j)
	goto b
q:
	if base.F64_lt(v, float64(0)) != 0 {
		goto M
	}
	aI = 2147483647
N:
	if base.F64_ne(v, v) != 0 {
		goto O
	}
	aJ = aI
P:
	Q = aJ
	goto B
M:
	aI = -2147483648
	goto N
O:
	aJ = 0
	goto P
C:
	am = math.Float64frombits(uint64(0x7ff8000000000000))
	R = f + 3
	if c < R {
		J = am
		goto i
	}
	aK = e + f
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+5))))
	if uint32((aL+-58)&255) < 246 {
		J = am
		goto i
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aK+6))))
	if uint32((aM+-58)&255) < 246 {
		J = am
		goto i
	}
	J = base.F64_add(base.F64_add(base.F64_convert_i32_u(aL*10+-480), base.F64_convert_i32_u(aM+-48)), float64(-1))
i:
	if c <= R {
		goto u
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(e+R)+4)))
	if Q != bs {
		goto u
	}
	an = math.Float64frombits(uint64(0x7ff8000000000000))
	aN = f + 6
	if uint32(c) < uint32(aN) {
		W = an
		goto j
	}
	aO = e + f
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO+8))))
	if uint32((aP+-58)&255) < 246 {
		W = an
		goto j
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aO+9))))
	if uint32((aQ+-58)&255) < 246 {
		W = an
		goto j
	}
	W = base.F64_add(base.F64_convert_i32_u(aP*10+-480), base.F64_convert_i32_u(aQ+-48))
j:
	i = aN
	K = J
	L = W
	goto r
u:
	i = R
	K = J
	L = float64(1)
	goto r
s:
	if base.F64_lt(w, float64(0)) != 0 {
		goto Q
	}
	aS = 2147483647
R:
	if base.F64_ne(w, w) != 0 {
		goto S
	}
	aT = aS
T:
	ag = aT
	goto E
Q:
	aS = -2147483648
	goto R
S:
	aT = 0
	goto T
t:
	ao = math.Float64frombits(uint64(0x7ff8000000000000))
	if c < i+3 {
		r = ao
		goto k
	}
	if uint32((ah+-58)&255) < 246 {
		r = ao
		goto k
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e+aR)+5)))
	if uint32((aU+-58)&255) < 246 {
		r = ao
		goto k
	}
	r = base.F64_add(base.F64_convert_i32_u(ah*10+-480), base.F64_convert_i32_u(aU+-48))
k:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(x)+7)))
	if bu == 58 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto c
F:
	bc = float64(1)
	goto G
U:
	ap = math.Float64frombits(uint64(0x7ff8000000000000))
	D = i + 6
	if c < D {
		n = ap
		goto l
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(x+8))))
	if uint32((aV+-58)&255) < 246 {
		n = ap
		goto l
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(x+9))))
	if uint32((aW+-58)&255) < 246 {
		n = ap
		goto l
	}
	n = base.F64_add(base.F64_convert_i32_u(aV*10+-480), base.F64_convert_i32_u(aW+-48))
l:
	if D < c {
		goto V
	}
	bd = float64(0)
	g = D
	o = bd
	s = bd
f:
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
		goto W
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto c
V:
	be = float64(0)
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(e+D)+4)))
	if bv&255 != 58 {
		g = D
		o = be
		s = be
		goto f
	}
	aq = math.Float64frombits(uint64(0x7ff8000000000000))
	E = i + 9
	if uint32(c) < uint32(E) {
		A = aq
		goto n
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(x+11))))
	if uint32((aX+-58)&255) < 246 {
		A = aq
		goto n
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(x+12))))
	if uint32((aY+-58)&255) < 246 {
		A = aq
		goto n
	}
	A = base.F64_add(base.F64_convert_i32_u(aX*10+-480), base.F64_convert_i32_u(aY+-48))
n:
	if !(uint32(E) < uint32(c)) {
		g = E
		o = A
		s = float64(0)
		goto f
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(e+E)+4)))
	if bw&255 != 46 {
		g = E
		o = A
		s = float64(0)
		goto f
	}
	ai = i + 10
	if uint32(c) <= uint32(ai) {
		goto X
	}
	S = ai
	ar = float64(0)
	as = float64(100)
Y:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e+S+4))))
	if uint32((aZ+-58)&255) < 246 {
		aj = S
		at = ar
		goto Z
	}
	bf = base.F64_add(base.F64_mul(base.F64_convert_i32_u(aZ+-48), as), ar)
	a0 = S + 1
	if c != a0 {
		S = a0
		ar = bf
		as = base.F64_div(as, float64(10))
		goto Y
	}
	aj = c
	at = bf
Z:
	if aj != ai {
		goto aa
	}
X:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto c
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = at
	g = aj
	o = A
	s = base.F64_floor(at)
	goto f
W:
	F = e + g
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	bx = base.B2i32(c <= g)
	if c <= g {
		goto v
	}
	if ak&-33&255 != 90 {
		goto v
	}
	a8 = g + 1
	bl = n
ab:
	U = a8
	Y = r
	Z = float64(0)
	aa = bl
	ab = o
	ac = s
	goto h
v:
	bg = float64(1)
	if bx != 0 {
		U = g
		Y = r
		Z = bg
		aa = n
		ab = o
		ac = s
		goto h
	}
	a1 = ak & 255
	if base.B2i32(a1 == 43)|base.B2i32(a1 == 45) == 0 {
		U = g
		Y = r
		Z = bg
		aa = n
		ab = o
		ac = s
		goto h
	}
	au = math.Float64frombits(uint64(0x7ff8000000000000))
	G = g + 3
	if c < G {
		N = au
		goto o
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(F+5))))
	if uint32((a2+-58)&255) < 246 {
		N = au
		goto o
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(F+6))))
	if uint32((a3+-58)&255) < 246 {
		N = au
		goto o
	}
	N = base.F64_add(base.F64_convert_i32_u(a2*10+-480), base.F64_convert_i32_u(a3+-48))
o:
	bh = float64(0)
	if c <= G {
		l = G
		k = bh
		goto a
	}
	a4 = e + G
	al = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+4)))
	if al != 58 {
		goto ac
	}
	av = math.Float64frombits(uint64(0x7ff8000000000000))
	H = g + 6
	if c < H {
		l = H
		k = av
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(F+8))))
	if uint32((a5+-58)&255) < 246 {
		l = H
		k = av
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(F+9))))
	if uint32((a6+-58)&255) < 246 {
		l = H
		k = av
		goto a
	}
	l = H
	k = base.F64_add(base.F64_convert_i32_u(a5*10+-480), base.F64_convert_i32_u(a6+-48))
a:
	if base.F64_gt(N, float64(23)) != 0 {
		goto ad
	}
	if base.F64_gt(k, float64(59)) == 0 {
		goto ae
	}
ad:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto c
ac:
	if 9 < uint32((al+-48)&255) {
		l = G
		k = bh
		goto a
	}
	bi = math.Float64frombits(uint64(0x7ff8000000000000))
	T = g + 5
	if c < T {
		l = T
		k = bi
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+5)))
	if uint32((a7+-58)&255) < 246 {
		l = T
		k = bi
		goto a
	}
	l = T
	k = base.F64_add(base.F64_convert_i32_u(al*10+-480), base.F64_convert_i32_u(a7+-48))
	goto a
ae:
	bj = base.F64_add(base.F64_mul(N, float64(60)), k)
	if ak&255 == 43 {
		goto af
	}
	bk = bj
ag:
	a8 = l
	bl = base.F64_add(n, bk)
	goto ab
af:
	bk = base.F64_neg(bj)
	goto ag
H:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = L
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	bD = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bF
	Fn744(m, b+272, b+160, b+144, b+128)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto g
	}
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ac
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	bG = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
	Fn571(m, b+192, b+112, b+96, b+80, b+64)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto g
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bN
	Fn572(m, b+176, b+48, b+32)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto g
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.F64_eq(Z, float64(0)) != 0 {
		goto ah
	}
	bm = base.F64_sub(O, O)
	if base.F64_eq(bm, bm) != 0 {
		goto ai
	}
	bn = math.Float64frombits(uint64(0x7ff8000000000000))
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = bn
	a9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	bO = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = bO
	Fn852(m, l0, b)
	a = m.M
	bB = m.ExcPending
	if bB == 0 {
		goto c
	}
g:
	return
ah:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = O
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba
	bP = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bP
	Fn852(m, l0, b+16)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto g
	}
	goto c
ai:
	bR = Fn1996(m, O, 0)
	a = m.M
	bn = base.F64_sub(O, bR)
	goto aj
}
func Fn585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, A, x, f, X, Y, Z, aa, B, C, D, ab, ac, ad, l, ae int64
	var E, af, ag, ah, g, F, ai, aj, ak, G, al, am, an, ao, n, ap int64
	var aq, H, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, I, aM, aN, aO, aP, aQ, J, aR, aS int64
	var K, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, L, a6 int64
	var a7, a8, a9, ba, N, bb, bc, bd, be, o, O, bf, bg, bh, bi, bj int64
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int64
	var p int64
	var bA, b, bB, y, bC, bD, bE, bF, q, r, bG, P, h, e, bH, bI int32
	var bJ, bK, Q, i, bL, bM, bN, R, bO, bP, bQ, bR, S, s, bS, bT int32
	var bU, bV, T, t, bW, U, z, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, k, u, b6, v, d, b7, b8, V, j, b9, ca, W, w float64
	_ = bK
	c = 0
	bA = m.G0
	b = bA - 992
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	bB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bB != 0 {
		goto o
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l3))) = A
o:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	if x != 7 {
		goto p
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(b5) == 0 {
		goto h
	}
p:
	y = base.I32_wrap_i64(x)
	if uint32(y+-1) < 2 {
		goto i
	}
	if y == 195 {
		goto i
	}
	if y != 67 {
		goto q
	}
i:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Y
	Fn1133(m, b+768, b+656, b+640, b+624)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
r:
	B = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = C
	Fn704(m, b+976, b+608)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bE != 6 {
		goto s
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = k
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = D
	ab = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = D
	ad = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ad
	Fn804(m, b+976, b+592, b+576)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+976))
	l = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if base.I32_wrap_i64(l) != 72 {
		goto c
	}
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(b)+952)))
	if ae != 72 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	r = base.I32_trunc_sat_f64_u(u)
	bG = *(*int32)(unsafe.Add(a, uint32(q+r)+12))
	if bG != 0 {
		goto c
	}
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = E
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	P = base.I32_trunc_sat_f64_u(b6)
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(P)
	v = base.F64_convert_i32_u(r)
	if base.F64_gt(k, float64(0)) == 0 {
		p = E
		w = v
		goto d
	}
	h = q + P
	e = 0
	d = float64(0)
t:
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(bH) <= uint32(e) {
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(bI) <= uint32(e) {
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	af = *(*int64)(unsafe.Add(a, uint32(q+bJ+e<<3)))
	if af == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = v
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ah
	bK = base.B2i32(-1 < e)
	if -1 < e {
		i = e
		goto u
	}
	if base.F64_gt(d, float64(0)) != 0 {
		goto v
	}
	Q = 0
w:
	i = Q
u:
	if 2147483646 < uint32(i) {
		goto j
	}
	if base.F64_ne(d, base.F64_convert_i32_u(i)) != 0 {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(bL) <= uint32(i) {
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(bM) <= uint32(i) {
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g = *(*int64)(unsafe.Add(a, uint32(q+bN+i<<3)))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = g
g:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aS
y:
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = d
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a1
	Fn1939(m, b+896, b+336, b+320, b+304, b+288, b+272)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if -1 < e {
		t = e
		goto z
	}
	if base.F64_gt(d, float64(0)) != 0 {
		goto A
	}
	T = 0
B:
	t = T
z:
	if 2147483646 < uint32(t) {
		goto k
	}
	if base.F64_ne(d, base.F64_convert_i32_u(t)) != 0 {
		goto k
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a3
	Fn2077(m, r, t, b+208)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a5
b:
	U = e + 1
	if U < e {
		goto C
	}
	z = U
D:
	V = base.F64_convert_i32_s(z)
	if base.F64_gt(k, V) != 0 {
		e = z
		d = V
		goto t
	}
	p = 72
	w = v
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 992
	return
E:
	Fn2001(m, 42, 6960)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn2001(m, 42, 7032)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if base.F64_gt(k, float64(0)) == 0 {
		p = l
		w = u
		goto d
	}
	j = float64(0)
F:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = j
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = N
	bb = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = N
	bd = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bd
	Fn707(m, b+976, b+560, b+544)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.F64_eq(b9, float64(0)) != 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = j
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = be
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = o
	if o == 0 {
		goto l
	}
	if o != 7 {
		goto H
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.I32_trunc_sat_f64_u(ca) == 0 {
		goto l
	}
H:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = j
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = O
	bf = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = O
	bh = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bh
	Fn657(m, b+976, b+528, b+512)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = j
	if base.I32_wrap_i64(o) != 6 {
		goto E
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bt
	Fn1939(m, b+784, b+496, b+480, b+464, b+448, b+432)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bz
	Fn658(m, b+976, b+416, b+400, b+384)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
G:
	W = base.F64_add(j, float64(1))
	if base.F64_lt(W, k) != 0 {
		j = W
		goto F
	}
	p = l
	w = u
	goto d
h:
	Fn2001(m, 42, 5024)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aa
	goto r
a:
	return
s:
	Fn2001(m, 42, 6928)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = J
	goto g
e:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = d
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = G
	al = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	an = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	Fn707(m, b+976, b+192, b+176)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.F64_eq(b7, float64(0)) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = v
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ao
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = n
	if n == 0 {
		goto m
	}
	if n != 7 {
		goto I
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.I32_trunc_sat_f64_u(b8) == 0 {
		goto m
	}
I:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = d
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aq
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = H
	ar = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	at = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	Fn656(m, b+976, b+160, b+144)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = d
	if base.I32_wrap_i64(n) != 6 {
		goto J
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aB
	aD = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aA
	aE = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	Fn1939(m, b+832, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if -1 < e {
		s = e
		goto K
	}
	if base.F64_gt(d, float64(0)) != 0 {
		goto L
	}
	S = 0
M:
	s = S
K:
	if 2147483646 < uint32(s) {
		goto n
	}
	if base.F64_ne(d, base.F64_convert_i32_u(s)) != 0 {
		goto n
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	Fn2077(m, r, s, b)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aL
	goto b
v:
	Q = -1
	goto w
j:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = d
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = F
	ai = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	ak = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ak
	Fn656(m, b+864, b+368, b+352)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto y
x:
	if g&4398046511104 != 0 {
		R = b + 976
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
J:
	Fn2001(m, 42, 6960)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2001(m, 42, 7032)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	S = -1
	goto M
n:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = d
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = I
	aM = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	aO = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	Fn659(m, b+816, b+48, b+32, b+16)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
A:
	T = -1
	goto B
k:
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = d
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = L
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ba
	Fn659(m, b+880, b+256, b+240, b+224)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
C:
	z = 2147483647
	goto D
}
func Fn684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, ab, eU, b, J, b0, ac, ad, ae, eV, eW, eX, eY, eZ, n, K int32
	var e0, e1, e2, aO, e3, af, aP, o, e4, e5, e6, e7, e8, aQ, e9, fa int32
	var fb, fc, fd, b1, ag, aR, p, fe, ff, fg, fh, fi, fj, b2, aS, aT int32
	var fk, c, b3, b4, b5, b6, b7, b8, b9, ca, fl, q, cb, r, cc, i int32
	var ah, L, fm, fn, fo, cd, ce, fp, fq, fr, fs, ft, j, k, s, cf int32
	var cg, ch, ci, cj, fu, ck, fv, fw, cl, cm, ai, fx, aU, cn, fy, co int32
	var fz, cp, aV, cq, aj, cr, fA, cs, ct, aW, aX, fB, cu, aY, cv, cw int32
	var N, l, cx, ak, cy, fC, cz, O, aZ, fD, cA, fE, cB, cC, fF, cD int32
	var al, fG, a0, a1, am, cE, cF, fH, an, a2, ao, fI, cG, P, cH, cI int32
	var fJ, cJ, cK, fK, cL, a3, fL, fM, cM, a4, cN, cO, Q, cP, fN, fO int32
	var a5, a6, a7, fP, cQ, fQ, R, fR, cR, cS, cT, cU, ap, fS, a8, a9 int32
	var fT, cV, cW, fU, cX, cY, fV, cZ, c0, fW, c1, c2, c3, c4, fX, fY int32
	var c5, fZ, c6, c7, f0, ba, f1, t, S, f2, f3, f4, bb, f5, aq, bc int32
	var u, f6, f7, f8, f9, ga, bd, gb, gc, gd, ge, c8, ar, be, v, gf int32
	var gg, gh, gi, gj, w, T, gk, gl, gm, bf, gn, as, bg, x, gp, gq int32
	var gr, gs, gt, bh, gu, gv, gw, gx, U, c9, at, gy, gz, da, gA, gB int32
	var gC, gD, db, f, dc, dd, de, g, gE, bi, h, df, gF, gG, gH, dg int32
	var gI, bj, bk, gJ, gK, dh, di, bl, dj, gL, y, V, gM, gN, gO, bm int32
	var gP, au, bn, z, gQ, gR, gS, gT, gU, av, gV, gW, gX, gY, dk, dl int32
	var dm, aw, bo, A, gZ, g0, g1, g2, g3, B, W, g4, g5, g6, bp, g7 int32
	var ax, bq, C, g8, g9, ha, hb, hc, br, hd, he, hf, hg, ay, dn, bs int32
	var az, do, dp, aA, bt, dq, dr, aB, hh, hi, bu, bv, hj, D, X, hk int32
	var hl, hm, bw, hn, aC, bx, E, ho, hp, hq, hr, hs, by, ht, hu, hv int32
	var hw, ds, aD, bz, F, hx, hy, hz, hA, hB, G, Y, hC, hD, hE, bA int32
	var hF, aE, bB, H, hG, hH, hI, hJ, hK, bC, hL, hM, hN, hO, Z, hP int32
	var dt, du, hQ, hR, dv, hS, aF, bD, hT, dw, hU, hV, dx, dy, dz, dA int32
	var dB, hW, dC, dD, dE, dF, hX, dG, dH, d int32
	var bE, hY, aa, I float64
	var aG, hZ, h0, dI, bF, h1, h2, dJ, dK, bG, dL, bH, dM, dN, aH, dO int64
	var dP, dQ, h3, dR, h4, h5, dS, dT, dU, h6, h7, h8, dV, dW, dX, dY int64
	var h9, dZ, d0, d1, ia, ib, ic, d2, bI, id, ie, d3, d4, bJ, d5, bK int64
	var d6, d7, aI, d8, d9, ea, ig, ih, ii, eb, bL, ij, ik, ec, ed, bM int64
	var ee, bN, ef, eg, aJ, eh, ei, ej, il, im, in, io, ip, ek, bO, iq int64
	var ir, el, em, bP, en, bQ, eo, ep, aK, eq, er, es, is, it, iu, et int64
	var bR, iv, iw, eu, ev, bS, ew, bT, ex, ey, aL, ez, eA, eB, ix, iy int64
	var iz, eC, bU, iA, iB, eD, eE, bV, eF, bW, eG, eH, aM, eI, eJ, eK int64
	var iC, iD, iE, eL, bX, iF, iG, eM, eN, bY, eO, bZ, eP, eQ, aN, eR int64
	var eS, eT, iH int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e1, e9, fc, fq, fZ, f3, gb, ge, gl, gu, gx, gB, gN, gV, gY, g5
	_, _, _, _, _, _, _, _, _, _, _ = hd, hg, hh, hl, ht, hw, hD, hL, hO, hP, hQ
	e = l0
	ab = l3
	eU = m.G0
	b = eU - 208
	m.G0 = b
	bE = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = base.I32_trunc_sat_f64_u(bE)
	b0 = 2147483647
	if uint32(J) < uint32(b0) {
		goto K
	}
	ac = b0
L:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ad = base.I32_wrap_i64(aG)
	if ad == 5 {
		goto M
	}
	ae = l2
N:
	eV = 0
	eW = *(*int32)(unsafe.Add(a, _consts[85]))
	if eW == eV {
		goto O
	}
	eX = *(*int32)(unsafe.Add(a, _consts[86]))
	aT = eX
P:
	fk = 0
	c = *(*int32)(unsafe.Add(a, _consts[7]))
	b3 = *(*int32)(unsafe.Add(a, _consts[87]))
	b4 = 16
	b5 = ab<<8 ^ e<<(uint(b4)%32) ^ ae
	b6 = (int32(uint32(b5)>>15) ^ b5) * -2048144777
	b7 = (int32(uint32(b6)>>13) ^ b6) * -1028477379
	b8 = (b3 + -1) & (int32(uint32(b7)>>(uint(b4)%32)) ^ b7)
	b9 = b8 << 1
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c+aT+b9))))
	if ca == fk {
		cj = b9
		goto Q
	}
	fl = *(*int32)(unsafe.Add(a, _consts[85]))
	q = aT
	cb = ca
	r = b3
	cc = b8
	i = fl
R:
	ah = cb & 65535
	L = c + i + ah*24
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(L)+4)))
	if e != fm {
		j = q
		k = r
		s = i
		goto d
	}
	fn = *(*int32)(unsafe.Add(a, uint32(L)))
	if fn != ae {
		j = q
		k = r
		s = i
		goto d
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(L)+20)))
	if ab != fo {
		j = q
		k = r
		s = i
		goto d
	}
	if e&-2 == 2 {
		d = ah
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if cd == J {
		d = ah
		goto a
	}
	if ad == 5 {
		j = q
		k = r
		s = i
		goto d
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(L)+21)))
	if ce&255 == 5 {
		j = q
		k = r
		s = i
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = bE
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(cd)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	dR = base.I64_extend_i32_u(ce) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dR
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h5
	fp = Fn2093(m, b+144, b+128)
	a = m.M
	if fp != 0 {
		d = ah
		goto a
	}
	fq = 0
	fr = *(*int32)(unsafe.Add(a, _consts[86]))
	fs = *(*int32)(unsafe.Add(a, _consts[87]))
	ft = *(*int32)(unsafe.Add(a, _consts[85]))
	j = fr
	k = fs
	s = ft
d:
	cf = 1
	cg = (k + -1) & (cc + cf)
	ch = cg << (uint(cf) % 32)
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(c+j+ch))))
	if ci != 0 {
		q = j
		cb = ci
		r = k
		cc = cg
		i = s
		goto R
	}
	cj = ch
Q:
	fu = *(*int32)(unsafe.Add(a, _consts[88]))
	if fu <= 65534 {
		goto S
	}
	d = 0
a:
	m.G0 = b + 208
	return d
K:
	ac = J
	goto L
M:
	ae = ac
	goto N
O:
	eY = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = 4
	*(*int32)(unsafe.Add(a, _consts[89])) = 1024
	eZ = m.G0
	n = eZ - 32
	m.G0 = n
	K = 24576
p:
	e0 = *(*int32)(unsafe.Add(a, _consts[35]))
	if e0 != 0 {
		goto T
	}
	Fn2005(m)
	a = m.M
	goto p
U:
	fd = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = 4096
	*(*int32)(unsafe.Add(a, _consts[85])) = aQ
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(b1<<1)+uint32(_consts[9]))))
	aR = b1 * 12
	p = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[10])))
	fe = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[11])))
	if uint32(fe) <= uint32(p) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[10]))) = p + ag
	ff = *(*int32)(unsafe.Add(a, _consts[12]))
	fg = -2
	*(*uint8)(unsafe.Add(a, uint32(ff+int32(uint32(p)>>4)))) = uint8(fg)
	if ag == 0 {
		b2 = p
		goto q
	}
	fh = 0
	fi = *(*int32)(unsafe.Add(a, _consts[7]))
	base.MemoryFill(m, fi+p, fh, ag)
	aS = p
W:
	*(*int32)(unsafe.Add(a, _consts[86])) = aS
	aT = aS
	goto P
X:
	e9 = 0
	fa = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = fa
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	h3 = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(h3) >> 20)
	fb = *(*int32)(unsafe.Add(a, _consts[70]))
	fc = Fn1975(m, fb, 33561946, n)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = n + 32
	goto U
Y:
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[10]))) = o + af
	e5 = *(*int32)(unsafe.Add(a, _consts[12]))
	e6 = -2
	*(*uint8)(unsafe.Add(a, uint32(e5+int32(uint32(o)>>4)))) = uint8(e6)
	if af == 0 {
		aQ = o
		goto h
	}
	e7 = 0
	e8 = *(*int32)(unsafe.Add(a, _consts[7]))
	base.MemoryFill(m, e8+o, e7, af)
	aQ = o
	goto h
T:
	e1 = 0
	hZ = *(*int64)(unsafe.Add(a, _consts[71]))
	h0 = *(*int64)(unsafe.Add(a, _consts[72]))
	dI = hZ + h0
	bF = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	h1 = *(*int64)(unsafe.Add(a, _consts[74]))
	if h1 < 51 {
		bH = bF
		goto Z
	}
	h2 = *(*int64)(unsafe.Add(a, _consts[75]))
	dJ = h2 << 1
	dK = 134217728
	if dJ < dK {
		goto aa
	}
	bG = dK
ab:
	if bF < bG {
		goto ac
	}
	dL = bF
ad:
	bH = dL
Z:
	dM = 134217728
	dN = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	if uint64(dN) < uint64(dM) {
		goto ae
	}
	aH = 0
af:
	dO = 1048576
	if uint64(dO) < uint64(aH) {
		goto ag
	}
	dP = dO
ah:
	if uint64(aH) < uint64(bH) {
		goto ai
	}
	dQ = bH
aj:
	if dI < dQ {
		goto ak
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn2024(m, dI)
	a = m.M
ak:
	if uint32(K) < 8193 {
		goto al
	}
	e2 = Fn2025(m, K, eY)
	a = m.M
	aQ = e2
	goto h
aa:
	bG = dJ
	goto ab
ac:
	dL = bG
	goto ad
ae:
	aH = int64(uint64(dM-dN) >> 2)
	goto af
ag:
	dP = aH
	goto ah
ai:
	dQ = dP
	goto aj
al:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+7)>>3))+uint32(_consts[67]))))
	e3 = Fn2023(m, aO)
	a = m.M
	if e3 == 0 {
		goto X
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<1)+uint32(_consts[9]))))
	aP = aO * 12
	o = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[10])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[11])))
	if uint32(e4) <= uint32(o) {
		K = af
		goto p
	}
	goto Y
q:
	aS = b2
	goto W
V:
	fj = Fn2003(m, ag, fd)
	a = m.M
	b2 = fj
	goto q
S:
	ck = e + -4
	if 4294967293 < uint32(ck) {
		goto r
	}
	if e == 1 {
		goto b
	}
	fv = 0
	fw = *(*int32)(unsafe.Add(a, _consts[85]))
	cl = fw + e*24
	cm = c + cl
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(cm)+6)))
	if 11 < uint32(ai) {
		goto am
	}
	if ai == 0 {
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	aU = c + fx + 8
	cn = ai
an:
	fy = *(*int32)(unsafe.Add(a, uint32(aU)))
	if fy == l2 {
		goto ao
	}
	co = cn + -1
	if co == 0 {
		goto r
	}
	aU = aU + 12
	cn = co
	goto an
b:
	fZ = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[88]))
	c7 = *(*int32)(unsafe.Add(a, _consts[89]))
	if c7 <= c6 {
		goto ap
	}
	f0 = *(*int32)(unsafe.Add(a, _consts[85]))
	db = f0
	f = c6
aq:
	dc = f + 1
	if dc < f {
		goto ar
	}
	dd = dc
as:
	*(*int32)(unsafe.Add(a, _consts[88])) = dd
	de = c + db
	g = de + f*24
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(e)
	gE = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*uint16)(unsafe.Add(a, uint32(c+gE+cj))) = uint16(f)
	if 4294967293 < uint32(ck) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ac
	*(*uint8)(unsafe.Add(a, uint32(g)+21)) = uint8(ad)
	bi = de + e*24
	h = int32(*(*uint16)(unsafe.Add(a, uint32(bi)+6)))
	df = h + 1
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(df)
	im = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = in
	gF = Fn802(m, b)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto at
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+22)))
	dg = 0
	gI = base.B2i32(gF != -1) | base.B2i32(gH != dg)
	*(*uint8)(unsafe.Add(a, uint32(g)+22)) = uint8(gI)
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	bk = c + bj
	if bj == dg {
		goto t
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if gJ != h {
		goto t
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if gK != h {
		bt = bj
		goto u
	}
t:
	dh = h << 1
	di = 4
	if uint32(di) < uint32(dh) {
		goto au
	}
	bl = di
av:
	dj = bl * 12
	if uint32(h) < 342 {
		goto aw
	}
	gL = m.G0
	y = gL - 32
	m.G0 = y
	V = dj + 8
v:
	gM = *(*int32)(unsafe.Add(a, _consts[35]))
	if gM != 0 {
		goto ax
	}
	Fn2005(m)
	a = m.M
	goto v
r:
	if e != 2 {
		goto b
	}
	if J == 0 {
		goto b
	}
	cp = 16
	aV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cq = aV + cp
	if aV < 4 {
		aW = cp
		aX = 374761393
		goto ay
	}
	aj = 20
	cr = 374761393
az:
	fA = *(*int32)(unsafe.Add(a, uint32(c+aj)))
	cs = base.I32_rotl(fA*-1028477379+cr, int32(17)) * 668265263
	ct = aj + 4
	if ct <= cq {
		aj = ct
		cr = cs
		goto az
	}
	aW = aj + 0
	aX = cs
ay:
	if aW == cq {
		aY = aX
		goto aA
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c+aW)+4))
	cu = -1
	aY = base.I32_rotl(fB&int32(int64(cu<<(uint(aV<<3)%32))^int64(cu))*-1028477379+aX, int32(17)) * 668265263
aA:
	cv = (int32(uint32(aY)>>15) ^ aY) * -2048144777
	cw = (int32(uint32(cv)>>13) ^ cv) * -1028477379
	N = int32(uint32(cw)>>16) ^ cw
	l = c + J
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	switch cx {
	case 0:
		goto aB
	case 1:
		goto c
	default:
	}
	cR = *(*int32)(unsafe.Add(a, _consts[85]))
	cS = cx * 24
	cT = cR + cS
	cU = c + cT
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(cU)+6)))
	if 11 < uint32(ap) {
		goto aC
	}
	if ap == 0 {
		goto c
	}
	fS = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	a8 = c + fS + 8
	a9 = 0
aD:
	fT = *(*int32)(unsafe.Add(a, uint32(a8)))
	if fT == N {
		goto aE
	}
	cV = a9 + 1
	if ap != cV {
		a8 = a8 + 12
		a9 = cV
		goto aD
	}
c:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if c4&64 != 0 {
		goto aF
	}
	fX = c4 | 64
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(fX)
	d = 0
	goto a
am:
	fz = Fn1188(m, cl, ai, l2)
	a = m.M
	if fz == 0 {
		goto b
	}
	d = fv
	goto a
ao:
	d = 0
	goto a
w:
	if c3 != 0 {
		goto b
	}
	goto c
x:
	if base.F64_lt(I, float64(0)) != 0 {
		goto aG
	}
	c1 = 2147483647
aH:
	if base.F64_ne(I, I) != 0 {
		goto aI
	}
	c2 = c1
aJ:
	c3 = c2
	goto w
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = bE
	ak = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if cy&8 != 0 {
		goto aK
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l)))
	cz = fC * 20
	if cz < 1 {
		goto c
	}
	O = ak
aL:
	aZ = c + O
	fD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if fD != N {
		goto aM
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	if cA == 16 {
		R = O
		goto e
	}
	dS = int64(*(*uint8)(unsafe.Add(a, uint32(aZ+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(cA)
	dT = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dT
	dU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dS
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h6
	fE = Fn2093(m, b+64, b+48)
	a = m.M
	if fE != 0 {
		R = O
		goto e
	}
aM:
	cB = O + 20
	if cB < cz+ak {
		O = cB
		goto aL
	}
	goto c
e:
	if R == 0 {
		goto c
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	I = base.F64_add(base.F64_div(base.F64_convert_i32_s(R-fR), float64(20)), float64(1))
	if base.F64_gt(I, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(I, float64(2.147483648e+09)) == 0 {
		goto x
	}
	c3 = base.I32_trunc_sat_f64_s(I)
	goto w
aK:
	if cy&32 == 0 {
		goto aN
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h8
	cC = b + 192
	fF = 0
	cD = *(*int32)(unsafe.Add(a, _consts[7]))
	hY = *(*float64)(unsafe.Add(a, uint32(b+112)))
	al = cD + base.I32_trunc_sat_f64_u(hY)
	fG = *(*int32)(unsafe.Add(a, uint32(al)+12))
	a0 = cD + fG
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+19)))
	am = a1 & 31
	cE = *(*int32)(unsafe.Add(a, uint32(al)))
	cF = int32(1) << (uint(a1) % 32)
	if cF < 16 {
		an = fF
		goto y
	}
	if 15 < uint32(am) {
		goto aO
	}
	aa = base.F64_convert_i32_u(int32(5) << (uint(am) % 32))
aP:
	if base.F64_gt(aa, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(aa, float64(2.147483648e+09)) == 0 {
		goto z
	}
	an = base.I32_trunc_sat_f64_s(aa)
y:
	a2 = int32(int64(a0) + int64(int32(20)<<(uint(a1)%32)))
	if an == 0 {
		goto aQ
	}
	base.MemoryFill(m, a2, int32(0), an)
aQ:
	if cE < 1 {
		goto aR
	}
	ao = 0
aS:
	fI = *(*int32)(unsafe.Add(a, uint32(a0+ao*20)))
	cG = fI
aT:
	P = cG & int32(int64(int32(2)<<(uint(am)%32))+int64(int32(-1)))
	if cF < 32769 {
		goto aU
	}
	cH = 2
	cI = a2 + int32(uint32(P)>>(uint(cH)%32))*20 + P<<(uint(cH)%32)&12
	fJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if fJ != 0 {
		goto A
	}
	cJ = ao + 1
	*(*int32)(unsafe.Add(a, uint32(cI))) = cJ
	a3 = cJ
aV:
	if a3 != cE {
		ao = a3
		goto aS
	}
aR:
	dV = 0
	*(*int64)(unsafe.Add(a, uint32(cC))) = dV
	*(*int64)(unsafe.Add(a, uint32(cC)+8)) = dV
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	fM = fL & 223
	*(*uint8)(unsafe.Add(a, uint32(al)+4)) = uint8(fM)
aN:
	cM = c + ak
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+19)))
	cN = int32(int64(cM) + int64(int32(20)<<(uint(a4)%32)))
	cO = N
aW:
	Q = cO & int32(int64(int32(2)<<(uint(a4)%32))+int64(int32(-1)))
	if int32(1)<<(uint(a4)%32) < 32769 {
		goto aX
	}
	cP = 2
	fN = *(*int32)(unsafe.Add(a, uint32(cN+int32(uint32(Q)>>(uint(cP)%32))*20+Q<<(uint(cP)%32)&12)))
	a5 = fN
aY:
	if a5 == 0 {
		goto c
	}
	a6 = ak + -20 + a5*20
	a7 = c + a6
	fP = *(*int32)(unsafe.Add(a, uint32(a7)))
	if fP != N {
		goto aZ
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if cQ == 16 {
		R = a6
		goto e
	}
	dW = int64(*(*uint8)(unsafe.Add(a, uint32(a7)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(cQ)
	dX = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dX
	dY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dW
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h9
	fQ = Fn2093(m, b+96, b+80)
	a = m.M
	if fQ != 0 {
		R = a6
		goto e
	}
aZ:
	cO = Q + 1
	goto aW
z:
	fH = Fn1990(m, aa)
	a = m.M
	an = fH
	goto y
aO:
	aa = base.F64_convert_i32_s(int32(10) << (uint(am) % 32))
	goto aP
a0:
	cL = ao + 1
	*(*uint16)(unsafe.Add(a, uint32(cK))) = uint16(cL)
	a3 = cL
	goto aV
A:
	cG = P + 1
	goto aT
aU:
	cK = a2 + P>>3*20 + P<<1&14
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(cK))))
	if fK == 0 {
		goto a0
	}
	goto A
aX:
	fO = int32(*(*uint16)(unsafe.Add(a, uint32(cN+Q>>3*20+Q<<1&14))))
	a5 = fO
	goto aY
B:
	fV = *(*int32)(unsafe.Add(a, uint32(c+cX+cS)+8))
	cZ = c + fV + cY*12
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if c0 == 16 {
		goto b
	}
	dZ = int64(*(*uint8)(unsafe.Add(a, uint32(cZ+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(c0)
	d0 = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d0
	d1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dZ
	ia = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ia
	fW = Fn2093(m, b+32, b+16)
	a = m.M
	if fW == 0 {
		goto c
	}
	goto b
aE:
	cX = cR
	cY = a9 + 1
	goto B
aC:
	cW = Fn1188(m, cT, ap, N)
	a = m.M
	if cW == 0 {
		goto c
	}
	fU = *(*int32)(unsafe.Add(a, _consts[85]))
	cX = fU
	cY = cW
	goto B
aG:
	c1 = -2147483648
	goto aH
aI:
	c2 = 0
	goto aJ
aF:
	fY = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[91]))
	if 2047 < c5 {
		d = fY
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = c5 + 1
	goto b
ap:
	ba = c7 * 48
	if uint32(ba) < 8193 {
		goto a1
	}
	f1 = m.G0
	t = f1 - 32
	m.G0 = t
	S = ba
C:
	f2 = *(*int32)(unsafe.Add(a, _consts[35]))
	if f2 != 0 {
		goto a2
	}
	Fn2005(m)
	a = m.M
	goto C
f:
	c9 = 2147483647
	if uint32(U) < uint32(c9) {
		goto a3
	}
	at = c9
a4:
	gy = 0
	gz = *(*int32)(unsafe.Add(a, _consts[89]))
	da = gz * 24
	if da == gy {
		goto a5
	}
	gA = *(*int32)(unsafe.Add(a, _consts[85]))
	base.MemoryCopy(m, c+at, c+gA, da)
a5:
	gB = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = at
	gC = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = gC << 1
	gD = *(*int32)(unsafe.Add(a, _consts[88]))
	db = at
	f = gD
	goto aq
a1:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ba)>>3))+uint32(_consts[67]))))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c8<<1)+uint32(_consts[9]))))
	be = c8 * 12
	v = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[10])))
	gf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[11])))
	if uint32(gf) <= uint32(v) {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[10]))) = v + ar
	gg = 0
	gh = *(*int32)(unsafe.Add(a, _consts[12]))
	gi = 254
	*(*uint8)(unsafe.Add(a, uint32(gh+int32(uint32(v)>>4)))) = uint8(gi)
	if ar == gg {
		U = v
		goto f
	}
	base.MemoryFill(m, c+v, int32(0), ar)
	U = v
	goto f
a7:
	U = bd
	goto f
a8:
	gb = 0
	gc = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(t+16))) = gc
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	ig = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = int64(uint64(ig) >> 20)
	gd = *(*int32)(unsafe.Add(a, _consts[70]))
	ge = Fn1975(m, gd, 33561946, t)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = t + 32
	goto a7
a9:
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[10]))) = u + aq
	f7 = *(*int32)(unsafe.Add(a, _consts[12]))
	f8 = -2
	*(*uint8)(unsafe.Add(a, uint32(f7+int32(uint32(u)>>4)))) = uint8(f8)
	if aq == 0 {
		bd = u
		goto i
	}
	f9 = 0
	ga = *(*int32)(unsafe.Add(a, _consts[7]))
	base.MemoryFill(m, ga+u, f9, aq)
	bd = u
	goto i
a2:
	f3 = 0
	ib = *(*int64)(unsafe.Add(a, _consts[71]))
	ic = *(*int64)(unsafe.Add(a, _consts[72]))
	d2 = ib + ic
	bI = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	id = *(*int64)(unsafe.Add(a, _consts[74]))
	if id < 51 {
		bK = bI
		goto ba
	}
	ie = *(*int64)(unsafe.Add(a, _consts[75]))
	d3 = ie << 1
	d4 = 134217728
	if d3 < d4 {
		goto bb
	}
	bJ = d4
bc:
	if bI < bJ {
		goto bd
	}
	d5 = bI
be:
	bK = d5
ba:
	d6 = 134217728
	d7 = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	if uint64(d7) < uint64(d6) {
		goto bf
	}
	aI = 0
bg:
	d8 = 1048576
	if uint64(d8) < uint64(aI) {
		goto bh
	}
	d9 = d8
bi:
	if uint64(aI) < uint64(bK) {
		goto bj
	}
	ea = bK
bk:
	if d2 < ea {
		goto bl
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn2024(m, d2)
	a = m.M
bl:
	if uint32(S) < 8193 {
		goto bm
	}
	f4 = Fn2025(m, S, 0)
	a = m.M
	bd = f4
	goto i
bb:
	bJ = d3
	goto bc
bd:
	d5 = bJ
	goto be
bf:
	aI = int64(uint64(d6-d7) >> 2)
	goto bg
bh:
	d9 = aI
	goto bi
bj:
	ea = d9
	goto bk
bm:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S+7)>>3))+uint32(_consts[67]))))
	f5 = Fn2023(m, bb)
	a = m.M
	if f5 == 0 {
		goto a8
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[9]))))
	bc = bb * 12
	u = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[10])))
	f6 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[11])))
	if uint32(f6) <= uint32(u) {
		S = aq
		goto C
	}
	goto a9
a6:
	gj = m.G0
	w = gj - 32
	m.G0 = w
	T = ar
D:
	gk = *(*int32)(unsafe.Add(a, _consts[35]))
	if gk != 0 {
		goto bn
	}
	Fn2005(m)
	a = m.M
	goto D
bo:
	U = bh
	goto f
bp:
	gu = 0
	gv = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = gv
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	il = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(il) >> 20)
	gw = *(*int32)(unsafe.Add(a, _consts[70]))
	gx = Fn1975(m, gw, 33561946, w)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = w + 32
	goto bo
bq:
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[10]))) = x + as
	gq = *(*int32)(unsafe.Add(a, _consts[12]))
	gr = -2
	*(*uint8)(unsafe.Add(a, uint32(gq+int32(uint32(x)>>4)))) = uint8(gr)
	if as == 0 {
		bh = x
		goto j
	}
	gs = 0
	gt = *(*int32)(unsafe.Add(a, _consts[7]))
	base.MemoryFill(m, gt+x, gs, as)
	bh = x
	goto j
bn:
	gl = 0
	ih = *(*int64)(unsafe.Add(a, _consts[71]))
	ii = *(*int64)(unsafe.Add(a, _consts[72]))
	eb = ih + ii
	bL = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	ij = *(*int64)(unsafe.Add(a, _consts[74]))
	if ij < 51 {
		bN = bL
		goto br
	}
	ik = *(*int64)(unsafe.Add(a, _consts[75]))
	ec = ik << 1
	ed = 134217728
	if ec < ed {
		goto bs
	}
	bM = ed
bt:
	if bL < bM {
		goto bu
	}
	ee = bL
bv:
	bN = ee
br:
	ef = 134217728
	eg = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	if uint64(eg) < uint64(ef) {
		goto bw
	}
	aJ = 0
bx:
	eh = 1048576
	if uint64(eh) < uint64(aJ) {
		goto by
	}
	ei = eh
bz:
	if uint64(aJ) < uint64(bN) {
		goto bA
	}
	ej = bN
bB:
	if eb < ej {
		goto bC
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn2024(m, eb)
	a = m.M
bC:
	if uint32(T) < 8193 {
		goto bD
	}
	gm = Fn2025(m, T, 0)
	a = m.M
	bh = gm
	goto j
bs:
	bM = ec
	goto bt
bu:
	ee = bM
	goto bv
bw:
	aJ = int64(uint64(ef-eg) >> 2)
	goto bx
by:
	ei = aJ
	goto bz
bA:
	ej = ei
	goto bB
bD:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T+7)>>3))+uint32(_consts[67]))))
	gn = Fn2023(m, bf)
	a = m.M
	if gn == 0 {
		goto bp
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<1)+uint32(_consts[9]))))
	bg = bf * 12
	x = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[10])))
	gp = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[11])))
	if uint32(gp) <= uint32(x) {
		T = as
		goto D
	}
	goto bq
a3:
	at = U
	goto a4
ar:
	dd = 2147483647
	goto as
s:
	hh = 0
	hi = *(*int32)(unsafe.Add(a, _consts[88]))
	bu = *(*int32)(unsafe.Add(a, _consts[87]))
	if hi<<1 <= bu {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = bu << 1
	bv = bu << 2
	if uint32(bv) < 8193 {
		goto bE
	}
	hj = m.G0
	D = hj - 32
	m.G0 = D
	X = bv
E:
	hk = *(*int32)(unsafe.Add(a, _consts[35]))
	if hk != 0 {
		goto bF
	}
	Fn2005(m)
	a = m.M
	goto E
at:
	return 0
u:
	dq = c + bt
	*(*int32)(unsafe.Add(a, uint32(dq))) = df
	dr = 12
	aB = dq + h*dr
	*(*uint8)(unsafe.Add(a, uint32(aB+17))) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(aB+16))) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(aB+dr))) = ac
	*(*int32)(unsafe.Add(a, uint32(aB+8))) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bt
	goto s
au:
	bl = dh
	goto av
k:
	*(*int32)(unsafe.Add(a, uint32(c+aA)+4)) = bl
	bt = aA
	goto u
F:
	do = h * 12
	if do == 0 {
		aA = az
		goto k
	}
	dp = 8
	base.MemoryCopy(m, c+az+dp, bk+dp, do)
	aA = az
	goto k
aw:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(dj+15)>>3))+uint32(_consts[67]))))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(dm<<1)+uint32(_consts[9]))))
	bo = dm * 12
	A = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[10])))
	gZ = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[11])))
	if uint32(gZ) <= uint32(A) {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[10]))) = A + aw
	g0 = 0
	g1 = *(*int32)(unsafe.Add(a, _consts[12]))
	g2 = 254
	*(*uint8)(unsafe.Add(a, uint32(g1+int32(uint32(A)>>4)))) = uint8(g2)
	if aw == g0 {
		ay = A
		goto G
	}
	base.MemoryFill(m, c+A, int32(0), aw)
	ay = A
G:
	dn = 2147483647
	if uint32(ay) < uint32(dn) {
		goto bH
	}
	bs = dn
bI:
	if h == 0 {
		aA = bs
		goto k
	}
	az = bs
	goto F
bJ:
	dk = 2147483647
	if uint32(av) < uint32(dk) {
		goto bK
	}
	dl = dk
bL:
	az = dl
	goto F
bM:
	gV = 0
	gW = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(y+16))) = gW
	*(*int32)(unsafe.Add(a, uint32(y))) = V
	is = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = int64(uint64(is) >> 20)
	gX = *(*int32)(unsafe.Add(a, _consts[70]))
	gY = Fn1975(m, gX, 33561946, y)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = y + 32
	goto bJ
bN:
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[10]))) = z + au
	gR = *(*int32)(unsafe.Add(a, _consts[12]))
	gS = -2
	*(*uint8)(unsafe.Add(a, uint32(gR+int32(uint32(z)>>4)))) = uint8(gS)
	if au == 0 {
		av = z
		goto l
	}
	gT = 0
	gU = *(*int32)(unsafe.Add(a, _consts[7]))
	base.MemoryFill(m, gU+z, gT, au)
	av = z
	goto l
ax:
	gN = 0
	io = *(*int64)(unsafe.Add(a, _consts[71]))
	ip = *(*int64)(unsafe.Add(a, _consts[72]))
	ek = io + ip
	bO = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	iq = *(*int64)(unsafe.Add(a, _consts[74]))
	if iq < 51 {
		bQ = bO
		goto bO
	}
	ir = *(*int64)(unsafe.Add(a, _consts[75]))
	el = ir << 1
	em = 134217728
	if el < em {
		goto bP
	}
	bP = em
bQ:
	if bO < bP {
		goto bR
	}
	en = bO
bS:
	bQ = en
bO:
	eo = 134217728
	ep = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	if uint64(ep) < uint64(eo) {
		goto bT
	}
	aK = 0
bU:
	eq = 1048576
	if uint64(eq) < uint64(aK) {
		goto bV
	}
	er = eq
bW:
	if uint64(aK) < uint64(bQ) {
		goto bX
	}
	es = bQ
bY:
	if ek < es {
		goto bZ
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn2024(m, ek)
	a = m.M
bZ:
	if uint32(V) < 8193 {
		goto b0
	}
	gO = Fn2025(m, V, 0)
	a = m.M
	av = gO
	goto l
bP:
	bP = el
	goto bQ
bR:
	en = bP
	goto bS
bT:
	aK = int64(uint64(eo-ep) >> 2)
	goto bU
bV:
	er = aK
	goto bW
bX:
	es = er
	goto bY
b0:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V+7)>>3))+uint32(_consts[67]))))
	gP = Fn2023(m, bm)
	a = m.M
	if gP == 0 {
		goto bM
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(bm<<1)+uint32(_consts[9]))))
	bn = bm * 12
	z = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[10])))
	gQ = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[11])))
	if uint32(gQ) <= uint32(z) {
		V = au
		goto v
	}
	goto bN
bK:
	dl = av
	goto bL
bG:
	g3 = m.G0
	B = g3 - 32
	m.G0 = B
	W = aw
H:
	g4 = *(*int32)(unsafe.Add(a, _consts[35]))
	if g4 != 0 {
		goto b1
	}
	Fn2005(m)
	a = m.M
	goto H
b2:
	ay = br
	goto G
b3:
	hd = 0
	he = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(B+16))) = he
	*(*int32)(unsafe.Add(a, uint32(B))) = W
	ix = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = int64(uint64(ix) >> 20)
	hf = *(*int32)(unsafe.Add(a, _consts[70]))
	hg = Fn1975(m, hf, 33561946, B)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = B + 32
	goto b2
b4:
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[10]))) = C + ax
	g9 = *(*int32)(unsafe.Add(a, _consts[12]))
	ha = -2
	*(*uint8)(unsafe.Add(a, uint32(g9+int32(uint32(C)>>4)))) = uint8(ha)
	if ax == 0 {
		br = C
		goto m
	}
	hb = 0
	hc = *(*int32)(unsafe.Add(a, _consts[7]))
	base.MemoryFill(m, hc+C, hb, ax)
	br = C
	goto m
b1:
	g5 = 0
	it = *(*int64)(unsafe.Add(a, _consts[71]))
	iu = *(*int64)(unsafe.Add(a, _consts[72]))
	et = it + iu
	bR = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	iv = *(*int64)(unsafe.Add(a, _consts[74]))
	if iv < 51 {
		bT = bR
		goto b5
	}
	iw = *(*int64)(unsafe.Add(a, _consts[75]))
	eu = iw << 1
	ev = 134217728
	if eu < ev {
		goto b6
	}
	bS = ev
b7:
	if bR < bS {
		goto b8
	}
	ew = bR
b9:
	bT = ew
b5:
	ex = 134217728
	ey = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	if uint64(ey) < uint64(ex) {
		goto ca
	}
	aL = 0
cb:
	ez = 1048576
	if uint64(ez) < uint64(aL) {
		goto cc
	}
	eA = ez
cd:
	if uint64(aL) < uint64(bT) {
		goto ce
	}
	eB = bT
cf:
	if et < eB {
		goto cg
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn2024(m, et)
	a = m.M
cg:
	if uint32(W) < 8193 {
		goto ch
	}
	g6 = Fn2025(m, W, 0)
	a = m.M
	br = g6
	goto m
b6:
	bS = eu
	goto b7
b8:
	ew = bS
	goto b9
ca:
	aL = int64(uint64(ex-ey) >> 2)
	goto cb
cc:
	eA = aL
	goto cd
ce:
	eB = eA
	goto cf
ch:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(W+7)>>3))+uint32(_consts[67]))))
	g7 = Fn2023(m, bp)
	a = m.M
	if g7 == 0 {
		goto b3
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<1)+uint32(_consts[9]))))
	bq = bp * 12
	C = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[10])))
	g8 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[11])))
	if uint32(g8) <= uint32(C) {
		W = ax
		goto H
	}
	goto b4
bH:
	bs = ay
	goto bI
g:
	hP = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = Z
	dt = *(*int32)(unsafe.Add(a, _consts[88]))
	if dt < 5 {
		d = f
		goto a
	}
	du = c + Z
	hQ = 0
	hR = *(*int32)(unsafe.Add(a, _consts[87]))
	dv = hR + -1
	hS = *(*int32)(unsafe.Add(a, _consts[85]))
	aF = 4
ci:
	bD = c + hS + aF*24
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(bD)+4)))
	dw = 16
	hU = *(*int32)(unsafe.Add(a, uint32(bD)))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+20)))
	dx = hT<<(uint(dw)%32) ^ hU ^ hV<<8
	dy = (int32(uint32(dx)>>15) ^ dx) * -2048144777
	dz = (int32(uint32(dy)>>13) ^ dy) * -1028477379
	dA = (int32(uint32(dz)>>(uint(dw)%32)) ^ dz) & dv
	dB = du + dA<<1
	hW = int32(*(*uint16)(unsafe.Add(a, uint32(dB))))
	if hW == 0 {
		dG = dB
		goto cj
	}
	dC = dA
ck:
	dD = 1
	dE = (dC + dD) & dv
	dF = du + dE<<(uint(dD)%32)
	hX = int32(*(*uint16)(unsafe.Add(a, uint32(dF))))
	if hX != 0 {
		dC = dE
		goto ck
	}
	dG = dF
cj:
	*(*uint16)(unsafe.Add(a, uint32(dG))) = uint16(aF)
	dH = aF + 1
	if dH < dt {
		aF = dH
		goto ci
	}
	d = f
	goto a
bE:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bv+7)>>3))+uint32(_consts[67]))))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(ds<<1)+uint32(_consts[9]))))
	bz = ds * 12
	F = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[10])))
	hx = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[11])))
	if uint32(hx) <= uint32(F) {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[10]))) = F + aD
	hy = 0
	hz = *(*int32)(unsafe.Add(a, _consts[12]))
	hA = 254
	*(*uint8)(unsafe.Add(a, uint32(hz+int32(uint32(F)>>4)))) = uint8(hA)
	if aD == hy {
		Z = F
		goto g
	}
	base.MemoryFill(m, c+F, int32(0), aD)
	Z = F
	goto g
cm:
	Z = by
	goto g
cn:
	ht = 0
	hu = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(D+16))) = hu
	*(*int32)(unsafe.Add(a, uint32(D))) = X
	iC = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = int64(uint64(iC) >> 20)
	hv = *(*int32)(unsafe.Add(a, _consts[70]))
	hw = Fn1975(m, hv, 33561946, D)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = D + 32
	goto cm
co:
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[10]))) = E + aC
	hp = *(*int32)(unsafe.Add(a, _consts[12]))
	hq = -2
	*(*uint8)(unsafe.Add(a, uint32(hp+int32(uint32(E)>>4)))) = uint8(hq)
	if aC == 0 {
		by = E
		goto n
	}
	hr = 0
	hs = *(*int32)(unsafe.Add(a, _consts[7]))
	base.MemoryFill(m, hs+E, hr, aC)
	by = E
	goto n
bF:
	hl = 0
	iy = *(*int64)(unsafe.Add(a, _consts[71]))
	iz = *(*int64)(unsafe.Add(a, _consts[72]))
	eC = iy + iz
	bU = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	iA = *(*int64)(unsafe.Add(a, _consts[74]))
	if iA < 51 {
		bW = bU
		goto cp
	}
	iB = *(*int64)(unsafe.Add(a, _consts[75]))
	eD = iB << 1
	eE = 134217728
	if eD < eE {
		goto cq
	}
	bV = eE
cr:
	if bU < bV {
		goto cs
	}
	eF = bU
ct:
	bW = eF
cp:
	eG = 134217728
	eH = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	if uint64(eH) < uint64(eG) {
		goto cu
	}
	aM = 0
cv:
	eI = 1048576
	if uint64(eI) < uint64(aM) {
		goto cw
	}
	eJ = eI
cx:
	if uint64(aM) < uint64(bW) {
		goto cy
	}
	eK = bW
cz:
	if eC < eK {
		goto cA
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn2024(m, eC)
	a = m.M
cA:
	if uint32(X) < 8193 {
		goto cB
	}
	hm = Fn2025(m, X, 0)
	a = m.M
	by = hm
	goto n
cq:
	bV = eD
	goto cr
cs:
	eF = bV
	goto ct
cu:
	aM = int64(uint64(eG-eH) >> 2)
	goto cv
cw:
	eJ = aM
	goto cx
cy:
	eK = eJ
	goto cz
cB:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(X+7)>>3))+uint32(_consts[67]))))
	hn = Fn2023(m, bw)
	a = m.M
	if hn == 0 {
		goto cn
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(bw<<1)+uint32(_consts[9]))))
	bx = bw * 12
	E = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[10])))
	ho = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[11])))
	if uint32(ho) <= uint32(E) {
		X = aC
		goto E
	}
	goto co
cl:
	hB = m.G0
	G = hB - 32
	m.G0 = G
	Y = aD
I:
	hC = *(*int32)(unsafe.Add(a, _consts[35]))
	if hC != 0 {
		goto cC
	}
	Fn2005(m)
	a = m.M
	goto I
cD:
	Z = bC
	goto g
cE:
	hL = 0
	hM = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(G+16))) = hM
	*(*int32)(unsafe.Add(a, uint32(G))) = Y
	iH = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = int64(uint64(iH) >> 20)
	hN = *(*int32)(unsafe.Add(a, _consts[70]))
	hO = Fn1975(m, hN, 33561946, G)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = G + 32
	goto cD
J:
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[10]))) = H + aE
	hH = *(*int32)(unsafe.Add(a, _consts[12]))
	hI = -2
	*(*uint8)(unsafe.Add(a, uint32(hH+int32(uint32(H)>>4)))) = uint8(hI)
	if aE == 0 {
		bC = H
		goto o
	}
	hJ = 0
	hK = *(*int32)(unsafe.Add(a, _consts[7]))
	base.MemoryFill(m, hK+H, hJ, aE)
	bC = H
	goto o
cC:
	hD = 0
	iD = *(*int64)(unsafe.Add(a, _consts[71]))
	iE = *(*int64)(unsafe.Add(a, _consts[72]))
	eL = iD + iE
	bX = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	iF = *(*int64)(unsafe.Add(a, _consts[74]))
	if iF < 51 {
		bZ = bX
		goto cF
	}
	iG = *(*int64)(unsafe.Add(a, _consts[75]))
	eM = iG << 1
	eN = 134217728
	if eM < eN {
		goto cG
	}
	bY = eN
cH:
	if bX < bY {
		goto cI
	}
	eO = bX
cJ:
	bZ = eO
cF:
	eP = 134217728
	eQ = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	if uint64(eQ) < uint64(eP) {
		goto cK
	}
	aN = 0
cL:
	eR = 1048576
	if uint64(eR) < uint64(aN) {
		goto cM
	}
	eS = eR
cN:
	if uint64(aN) < uint64(bZ) {
		goto cO
	}
	eT = bZ
cP:
	if eL < eT {
		goto cQ
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn2024(m, eL)
	a = m.M
cQ:
	if uint32(Y) < 8193 {
		goto cR
	}
	hE = Fn2025(m, Y, 0)
	a = m.M
	bC = hE
	goto o
cG:
	bY = eM
	goto cH
cI:
	eO = bY
	goto cJ
cK:
	aN = int64(uint64(eP-eQ) >> 2)
	goto cL
cM:
	eS = aN
	goto cN
cO:
	eT = eS
	goto cP
cR:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Y+7)>>3))+uint32(_consts[67]))))
	hF = Fn2023(m, bA)
	a = m.M
	if hF == 0 {
		goto cE
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(bA<<1)+uint32(_consts[9]))))
	bB = bA * 12
	H = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[10])))
	hG = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[11])))
	if uint32(hG) <= uint32(H) {
		Y = aE
		goto I
	}
	goto J
	goto J
}
func Fn700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, a3, a4, a5, a6, Q, a7, a8, a9, R, S, ba, bb, T, bc, bd int64
	var be, bf, bg, U, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, V, br int64
	var W, X, bs, bt, v, w, bu, bv, bw, bx, o, Y, r, Z, aa, ab int64
	var by, bz, bA, ac, g, ad, ae, af, ag, ah, bB, bC, bD, bE, bF, bG int64
	var ai, x, aj, ak, al, am, an, bH, bI, ao, ap, bJ, bK, bL, bM, aq int64
	var bN, bO, bP, ar, as, bQ, bR, bS, bT, bU int64
	var bV, b, bW, h, at, au, y, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, av, aw, p, b7, ax, ay, az, b8, b9, z, A, B, C, ca, cb int32
	var q, D, cc, c, aA, cd, aB, E, ce, cf, cg, ch, ci, cj, aC, ck int32
	var aD, aE, F, s, cl, cm, cn, co, t, cp, cq, u, aF, aG, aH, cr int32
	var cs, ct, cu, G, aI, cv, aJ, aK, cw, cx, aL, aM, cy, aN, aO, H int32
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, k, I, aP, aQ, i, cM, cN, l, J, aR, aS, n, e float64
	var K, L, N, aT, O, aU, cO, aV, cP, j, cQ, cR, aW, cS, cT, cU float64
	var aX, aY, aZ, a0, a1, P, a2, f, cV float64
	d = 0
	bV = m.G0
	b = bV - 800
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bW != 13 {
		goto p
	}
	h = *(*int32)(unsafe.Add(a, _consts[7]))
	cJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	at = base.I32_trunc_sat_f64_u(cJ)
	au = h + at
	y = *(*int32)(unsafe.Add(a, uint32(au)))
	if y <= -1 {
		goto q
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bX != 1 {
		goto r
	}
	cK = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = cK
s:
	I = float64(0)
	if base.F64_gt(k, I)|base.F64_lt(k, I) != 1 {
		i = I
		goto d
	}
	if base.F64_ne(base.F64_abs(k), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto t
	}
	i = k
d:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l2))) = i
	bZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bZ != 0 {
		goto u
	}
	n = base.F64_convert_i32_u(y)
b:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = n
	e = base.F64_convert_i32_u(y)
	if base.F64_lt(i, float64(0)) == 0 {
		L = i
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	K = base.F64_add(i, e)
	*(*float64)(unsafe.Add(a, uint32(l2))) = K
	if base.F64_lt(K, float64(0)) == 0 {
		L = K
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
	L = float64(0)
h:
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = e
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Q
	b2 = Fn2104(m, b+512, b+496)
	a = m.M
	if b2 != 1 {
		N = L
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l2))) = e
	N = e
v:
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = R
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = S
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = R
	b3 = Fn2104(m, b+480, b+464)
	a = m.M
	if b3 != -1 {
		O = n
		goto i
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = e
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = T
	bc = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = be
	Fn2103(m, b+768, b+448, b+432)
	a = m.M
	bf = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bg
	aT = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_lt(aT, float64(0)) == 0 {
		O = aT
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	O = float64(0)
i:
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = e
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U
	b4 = Fn2104(m, b+416, b+400)
	a = m.M
	if b4 != 1 {
		aU = O
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = e
	aU = e
w:
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bn
	b5 = Fn2104(m, b+384, b+368)
	a = m.M
	if b5 != 1 {
		goto x
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bo == 1 {
		aV = aU
		goto y
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bq
	Fn782(m, b+784, b+352)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aV = cO
y:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_sub(aV, N)
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = V
	br = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = V
	cP = *(*float64)(unsafe.Add(a, uint32(b)+768))
	j = cP
z:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto j
	}
	p = base.I32_trunc_sat_f64_s(j)
A:
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = W
	X = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = X
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = W
	Fn671(m, b+736, b+336, b+320, -1793307432)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = v
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+736))
	ax = base.I32_trunc_sat_f64_u(cQ)
	ay = 1
	w = int64(*(*uint32)(unsafe.Add(a, uint32(b)+744)))
	if w != v {
		goto k
	}
	if ax != 0 {
		goto k
	}
	A = 0
	B = 0
	C = ay
l:
	if C|A&base.B2i32(B == 62304) == 0 {
		goto B
	}
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_s(p)
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = r
	Z = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = r
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aa
	ab = 2
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ab
	by = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = by
	ca = Fn1144(m, b+272, b+256, b+240)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 13
	aW = base.F64_convert_i32_s(ca)
	*(*float64)(unsafe.Add(a, uint32(l0))) = aW
	a0 = aW
C:
	aM = *(*int32)(unsafe.Add(a, uint32(au)))
	if aM <= -1 {
		goto D
	}
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aq
	a1 = base.F64_convert_i32_u(aM)
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = a1
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	cy = Fn2104(m, b+48, b+32)
	a = m.M
	if cy != -1 {
		goto m
	}
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ar
	P = base.F64_sub(a1, N)
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = P
	a2 = base.F64_convert_i32_s(p)
	if base.F64_lt(P, a2) != 0 {
		goto E
	}
	f = a2
F:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = f
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto n
	}
	H = base.I32_trunc_sat_f64_s(f)
G:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(at + 8)
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bS
	Fn2103(m, b+784, b+16, b)
	a = m.M
	bT = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bU
	if H == 0 {
		goto m
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+768))
	base.MemoryCopy(m, h+base.I32_trunc_sat_f64_u(a0)+8, h+base.I32_trunc_sat_f64_u(cV), H)
m:
	m.G0 = b + 800
	return
e:
	Fn2001(m, 42, 41360)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn2001(m, 42, 40952)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn2001(m, 42, 41416)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn2001(m, 42, 41296)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn2001(m, 42, 41240)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn2001(m, 42, 41184)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn2001(m, 42, 41136)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2001(m, 42, 41016)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn2001(m, 42, 40952)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2001(m, 42, 40880)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a4
	Fn749(m, b+784, b+544)
	a = m.M
	bY = m.ExcPending
	if bY == 0 {
		cL = *(*float64)(unsafe.Add(a, uint32(b)+784))
		k = cL
		goto s
	}
a:
	return
t:
	aP = float64(0)
	aQ = base.F64_trunc(k)
	if base.F64_eq(aQ, aP) != 0 {
		i = aP
		goto d
	}
	i = aQ
	goto d
u:
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b0 != 1 {
		goto M
	}
	cM = *(*float64)(unsafe.Add(a, uint32(l3)))
	l = cM
N:
	J = float64(0)
	if base.F64_gt(l, J)|base.F64_lt(l, J) != 1 {
		n = J
		goto b
	}
	if base.F64_ne(base.F64_abs(l), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto O
	}
	n = l
	goto b
M:
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a6
	Fn749(m, b+784, b+528)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+784))
	l = cN
	goto N
O:
	aR = float64(0)
	aS = base.F64_trunc(l)
	if base.F64_eq(aS, aR) != 0 {
		n = aR
		goto b
	}
	n = aS
	goto b
x:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = 0
	j = float64(0)
	goto z
j:
	if base.F64_lt(j, float64(0)) != 0 {
		goto P
	}
	av = 2147483647
Q:
	if base.F64_ne(j, j) != 0 {
		goto R
	}
	aw = av
S:
	p = aw
	goto A
P:
	av = -2147483648
	goto Q
R:
	aw = 0
	goto S
k:
	az = base.I32_wrap_i64(w)
	if az&-129 == 67 {
		goto f
	}
	if az < 6 {
		goto f
	}
	if base.B2i32(w == 7)&base.B2i32(ax == 0) != 0 {
		goto f
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bv
	b8 = 0
	bw = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bw
	bx = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bx
	Fn656(m, b+784, b+304, b+288)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = o
	Y = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = o
	cR = *(*float64)(unsafe.Add(a, uint32(b)+720))
	z = base.I32_trunc_sat_f64_u(cR)
	if o == 0 {
		A = b8
		B = z
		C = ay
		goto l
	}
	A = base.B2i32(base.I32_wrap_i64(o) == 6)
	B = z
	C = base.B2i32(o == 7) & base.B2i32(z == 0)
	goto l
B:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bA
	q = b + 784
	D = b + 224
	cc = m.G0
	c = cc - 48
	m.G0 = c
	aA = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if aA == 6 {
		goto T
	}
	if aA != 33 {
		goto U
	}
	cd = 0
	aB = *(*int32)(unsafe.Add(a, _consts[7]))
	cS = *(*float64)(unsafe.Add(a, uint32(D)))
	E = aB + base.I32_trunc_sat_f64_u(cS)
	ce = *(*int32)(unsafe.Add(a, uint32(E)))
	if ce == cd {
		goto V
	}
	cf = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if cf != 0 {
		goto W
	}
V:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ac
c:
	ae = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = af
	*(*int64)(unsafe.Add(a, uint32(c))) = af
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ae
	Fn1040(m, q, c)
	a = m.M
o:
	m.G0 = c + 48
	cU = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.F64_eq(cU, float64(0)) != 0 {
		goto L
	}
	aC = b + 768
	ck = 4
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<1)+uint32(_consts[9]))))
	F = aD * 12
	s = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[10])))
	cl = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[11])))
	if uint32(cl) <= uint32(s) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[10]))) = s + aE
	cm = *(*int32)(unsafe.Add(a, _consts[12]))
	cn = 7
	*(*uint8)(unsafe.Add(a, uint32(cm+int32(uint32(s)>>4)))) = uint8(cn)
	t = s
Y:
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aC))) = base.F64_convert_i32_u(t)
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[7]))
	u = cq + t
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(ck)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(cp)
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = 65536
	aF = t + 16
	aG = 2147483647
	if uint32(aF) < uint32(aG) {
		goto Z
	}
	aH = aG
aa:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aH
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ag
	ah = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	bB = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	Fn671(m, b+752, b+208, b+192, 132808088)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bG
	Fn681(m, b+784, b+176, b+160)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ai = base.I64_reinterpret_f64(base.F64_convert_i32_s(p))
	if 18444492273895866367 < uint64(ai) {
		goto ab
	}
	x = ai
ac:
	if x == 0 {
		goto ad
	}
	aj = x
ae:
	*(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[95]))) = aj
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96]))) = 2
	*(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[97]))) = 4507757155713025
	ak = 4697258500156293120
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ak
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	bH = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	Fn1946(m, l0, b+144, b+128, b+112, b+96)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cu != 13 {
		goto K
	}
	aX = *(*float64)(unsafe.Add(a, uint32(l0)))
	G = h + base.I32_trunc_sat_f64_u(aX)
	aI = *(*int32)(unsafe.Add(a, uint32(G)))
	if aI <= -1 {
		goto J
	}
	cv = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if cv&2147483647 == 2147483646 {
		goto I
	}
	aY = *(*float64)(unsafe.Add(a, uint32(l0)))
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	ap = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if ap != 1 {
		goto af
	}
	if ao != 1 {
		goto g
	}
	if base.F64_eq(aY, aZ) != 0 {
		goto e
	}
g:
	cx = *(*int32)(unsafe.Add(a, uint32(G)))
	aL = cx
ag:
	if aL < p {
		goto H
	}
	a0 = aX
	goto C
T:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	ch = *(*int32)(unsafe.Add(a, _consts[7]))
	cT = *(*float64)(unsafe.Add(a, uint32(D)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+base.I32_trunc_sat_f64_u(cT))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[98]))))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(int32(uint32(cj)>>4) & 1)
	goto o
U:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	goto o
W:
	cg = *(*int32)(unsafe.Add(a, uint32(E)+4))
	g = *(*int64)(unsafe.Add(a, uint32(aB+cg)))
	if g == 0 {
		ad = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ad
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ad
		goto c
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
		goto c
	}
	if g&4398046511104 != 0 {
		Fn1982(m, c+32, g)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
X:
	co = Fn2003(m, aE, 7)
	a = m.M
	t = co
	goto Y
Z:
	aH = aF
	goto aa
ab:
	x = 9221120237041090560
	goto ac
ad:
	aj = -2243003720663040
	goto ae
af:
	aJ = base.I32_wrap_i64(ao)
	aK = base.I32_wrap_i64(ap)
	if aK&-129 != 67 {
		goto ah
	}
	if aJ&-129 == 67 {
		goto ai
	}
ah:
	if aK != aJ {
		aL = aI
		goto ag
	}
	if base.I32_trunc_sat_f64_u(aY) != base.I32_trunc_sat_f64_u(aZ) {
		goto g
	}
	goto e
ai:
	bJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bM
	cw = Fn2093(m, b+80, b+64)
	a = m.M
	if cw != 0 {
		goto e
	}
	goto g
E:
	f = P
	goto F
n:
	if base.F64_lt(f, float64(0)) != 0 {
		goto aj
	}
	aN = 2147483647
ak:
	if base.F64_ne(f, f) != 0 {
		goto al
	}
	aO = aN
am:
	H = aO
	goto G
aj:
	aN = -2147483648
	goto ak
al:
	aO = 0
	goto am
}
func Fn733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, aW, b, h, V, W, d, c, e, l, X, aX, o, Y, aY, aZ int32
	var Z, a0, a1, a2, n, aa, ab, a3, v, ac, a4, ad, ae, a5, a6, a7 int32
	var af, ag, a8, a9, ah, F, G, p, ai, ba, bb, aj, bc, ak, bd, al int32
	var am, f, g, an, be, ao, H, w, I, bf, bg, bh, J, x, K, ap int32
	var aq, ar, as, bi, at, y, bj, z, au, bk, A, av, q, aw, ax, r int32
	var L, bl, N, O, bm, ay, P, az, aA, bn, aB, aC, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, aD, aE, Q, aF, aG, bx, R, by, bz, bA, bB int32
	var bC, bD int32
	var B, bE, bF, S, aH, aI, bG, bH, bI, s, bJ, bK, bL, bM, aJ, aK int64
	var bN, bO, bP, bQ, bR, bS, aL, aM, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var aN, aO, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, aP, cd int64
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int64
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int64
	var cK, cL int64
	var cM, T, cN, C, aQ, aR, cO, aS, aT, cP, t, cQ, cR, j, u, cS float64
	var cT, D, E, i, aU, U, aV float64
	_, _, _, _, _ = a7, a9, ba, br, bt
	k = 0
	aW = m.G0
	b = aW - 624
	m.G0 = b
	h = l1 + 8
	V = -1
	W = k
	d = k
	c = k
	e = k
	l = k
	X = k
y:
	if V == 1 {
		f = W
		g = l
		an = X
		goto i
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = B
	aX = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aX != 0 {
		goto z
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = bF
z:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o&-129 == 67 {
		goto j
	}
	if o < 6 {
		goto j
	}
	cM = *(*float64)(unsafe.Add(a, uint32(l1)))
	Y = 0
	if base.B2i32(o == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cM) == Y) == Y {
		goto A
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = h
	Fn2001(m, 42, 40032)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bw = int32(m.ExcTag)
	cL = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bw == 0 {
		goto B
	}
	m.ExcPending = 1
C:
	return
D:
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = f
	Fn2001(m, 42, 47800)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto k
b:
	m.G0 = b + 624
	return
i:
	if an != 0 {
		goto E
	}
	aP = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if be != 1 {
		goto F
	}
	ao = base.I32_wrap_i64(aP)
	switch ao + -72 {
	case 0:
		goto G
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto H
	case 9:
		goto I
	default:
	}
	if ao == 0 {
		goto D
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = f
	cz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cE
	Fn659(m, b+536, b+32, b+16, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = bs + -1
	goto b
A:
	if o != 33 {
		goto J
	}
	T = *(*float64)(unsafe.Add(a, uint32(l2)))
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(S) != 7 {
		C = T
		s = S
		goto l
	}
	if base.I32_trunc_sat_f64_u(T) == 0 {
		C = T
		s = S
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = h
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aH
	aI = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aI
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aH
	Fn660(m, b+552, b+288, b+272)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+552))
	bI = *(*int64)(unsafe.Add(a, uint32(b)+560))
	C = cN
	s = bI
l:
	Z = base.I32_wrap_i64(s)
	if Z != 5 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+504)) = C
m:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = h
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bN
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bS
	Fn665(m, l0, b+240, b+224, b+208, b+192)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = l2 + 8
	aQ = *(*float64)(unsafe.Add(a, uint32(l4)))
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*float64)(unsafe.Add(a, uint32(l1)))
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aM != 1 {
		goto L
	}
	v = base.B2i32(aL != 1) | base.F64_ne(aQ, aR)
f:
	ac = 1
	if base.B2i32(uint32(o+-80) < 12)&base.B2i32(a2 == ac)&v != ac {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = h
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b0
	Fn616(m, b+488, b+416, b+400)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+488))
	if base.F64_ne(cO, float64(0)) != 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
K:
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+568)) = C
	if Z&-129 == 67 {
		bJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
		*(*int64)(unsafe.Add(a, uint32(b)+512)) = bJ
		bK = *(*int64)(unsafe.Add(a, uint32(b)+568))
		*(*int64)(unsafe.Add(a, uint32(b)+504)) = bK
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = h
	bL = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bM
	Fn575(m, b+504, b+256)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto m
L:
	aa = base.I32_wrap_i64(aL)
	ab = base.I32_wrap_i64(aM)
	if ab&-129 != 67 {
		goto M
	}
	if aa&-129 == 67 {
		*(*int32)(unsafe.Add(a, uint32(b)+608)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+604)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+612)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+616)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+620)) = h
		bT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = bT
		bU = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = bU
		bV = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = bV
		bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+440)) = bW
		a3 = Fn2093(m, b+448, b+432)
		a = m.M
		v = base.B2i32(a3 == 0)
		goto f
	}
M:
	if ab != aa {
		v = 1
		goto f
	}
	v = base.B2i32(base.I32_trunc_sat_f64_u(aQ) != base.I32_trunc_sat_f64_u(aR))
	goto f
n:
	aS = *(*float64)(unsafe.Add(a, uint32(l4)))
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aT = *(*float64)(unsafe.Add(a, uint32(l1)))
	aO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aO != 1 {
		goto N
	}
	if aN != 1 {
		goto c
	}
	if base.F64_eq(aS, aT) != 0 {
		goto g
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = h
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cc
	Fn813(m, l0, b+352, b+336, b+320, b+304)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
g:
	a7 = 0
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = af + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = ag
	a8 = *(*int32)(unsafe.Add(a, _consts[2]))
	if af < a8 {
		ak = ag
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = h
	a9 = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	if ah <= F {
		ai = F
		goto O
	}
	G = F
P:
	if G != 0 {
		goto Q
	}
	p = 8
R:
	if p < ah {
		G = p
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = p
	ai = p
O:
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[3]))
	aj = Fn470(m, bb, ai*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[3])) = aj
	if aj != 0 {
		goto S
	}
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ad = base.I32_wrap_i64(aN)
	ae = base.I32_wrap_i64(aO)
	if ae&-129 != 67 {
		goto T
	}
	if ad&-129 == 67 {
		goto U
	}
T:
	if ae != ad {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aS) != base.I32_trunc_sat_f64_u(aT) {
		goto c
	}
	goto g
U:
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = h
	b1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b4
	a5 = Fn2093(m, b+384, b+368)
	a = m.M
	if a5 != 0 {
		goto g
	}
	goto c
o:
	bd = *(*int32)(unsafe.Add(a, _consts[3]))
	al = bd + ak*164 + -164
	am = b + 468
	if am == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	f = h
	g = n
	an = 0
	goto i
S:
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = bc
	goto o
Q:
	p = G << 1
	goto R
V:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = bu + -1
	goto b
F:
	if aP != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = f
	Fn2001(m, 42, 47800)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto k
I:
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cp != 1 {
		goto X
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = cQ
Y:
	u = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(u, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(u, float64(4.294967296e+09)) == 0 {
		goto p
	}
	x = base.I32_trunc_sat_f64_u(u)
	K = d
Z:
	if base.F64_ne(u, base.F64_convert_i32_u(x)) != 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, _consts[7]))
	cS = *(*float64)(unsafe.Add(a, uint32(l1)))
	aq = ap + base.I32_trunc_sat_f64_u(cS)
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar != -1 {
		az = c
		aA = ar
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = f
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cv
	as = b + 112
	bi = 0
	at = *(*int32)(unsafe.Add(a, _consts[7]))
	cT = *(*float64)(unsafe.Add(a, uint32(as)))
	y = at + base.I32_trunc_sat_f64_u(cT)
	bj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	au = bj - z + at
	bk = *(*int32)(unsafe.Add(a, uint32(au)))
	if bk&2147483647 == 2147483646 {
		ay = bi
		goto r
	}
	D = float64(0)
	A = *(*int32)(unsafe.Add(a, uint32(au+-4)))
	if A < 0 {
		i = D
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if -1 < av {
		O = av
		goto s
	}
	cw = *(*int64)(unsafe.Add(a, uint32(as)+8))
	q = base.I32_wrap_i64(cw)
	if 83 <= q {
		goto ab
	}
	r = 1
h:
	L = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if -1 < L {
		goto ac
	}
	if A < z {
		i = D
		goto d
	}
	E = base.F64_floor(base.F64_div(base.F64_convert_i32_s(A-z), base.F64_convert_i32_u(r)))
	if base.F64_gt(E, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(E, float64(2.147483648e+09)) == 0 {
		goto t
	}
	N = base.I32_trunc_sat_f64_s(E)
ad:
	if N < 0 {
		i = D
		goto d
	}
	O = N
s:
	i = base.F64_convert_i32_u(O)
d:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto u
	}
	P = base.I32_trunc_sat_f64_s(i)
ae:
	az = P
	aA = P
aa:
	if uint32(aA) <= uint32(x) {
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto af
	}
	aC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
ag:
	*(*uint8)(unsafe.Add(a, uint32(ap+bn+x)+4)) = uint8(aC)
q:
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cy
	goto e
G:
	cP = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(t, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto v
	}
	w = base.I32_trunc_sat_f64_u(t)
	I = e
ah:
	if 2147483646 < uint32(w) {
		goto w
	}
	if base.F64_ne(t, base.F64_convert_i32_u(w)) != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = f
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ce
	Fn2077(m, base.I32_trunc_sat_f64_u(cP), w, b+48)
	a = m.M
	cf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cg
ai:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = co
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = f
	if base.F64_gt(t, float64(0)) != 0 {
		goto aj
	}
	H = 0
ak:
	w = H
	I = H
	goto ah
aj:
	H = -1
	goto ak
w:
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = f
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	Fn659(m, b+520, b+96, b+80, b+64)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto ai
X:
	bg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bg != 1 {
		goto al
	}
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cr
am:
	cR = *(*float64)(unsafe.Add(a, uint32(b)+472))
	j = cR
	goto Y
al:
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = f
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ct
	Fn749(m, b+472, b+128)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto am
p:
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = f
	if base.F64_gt(u, float64(0)) != 0 {
		goto an
	}
	J = 0
ao:
	x = J
	K = J
	goto Z
an:
	J = -1
	goto ao
r:
	P = ay
	goto ae
ab:
	if !(85 <= uint32(q)) {
		r = 2
		goto h
	}
	if !(87 <= uint32(q)) {
		r = 4
		goto h
	}
	if q == 90 {
		goto ap
	}
	aw = 8
aq:
	if q == 89 {
		goto ar
	}
	ax = aw
as:
	r = ax
	goto h
ap:
	aw = 4
	goto aq
ar:
	ax = 2
	goto as
t:
	bl = Fn1990(m, E)
	a = m.M
	N = bl
	goto ad
ac:
	if L*r+z <= A {
		O = L
		goto s
	}
	i = D
	goto d
u:
	bm = Fn1990(m, i)
	a = m.M
	ay = bm
	goto r
af:
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = f
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		aB = 0
		goto at
	}
	aU = float64(4.294967296e+09)
	U = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), aU)), j)
	if base.F64_lt(U, float64(0)) != 0 {
		goto au
	}
	aV = U
av:
	aB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aV))
at:
	aC = aB
	goto ag
au:
	aV = base.F64_add(U, aU)
	goto av
W:
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = f
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cK
	Fn659(m, b+536, b+176, b+160, b+144)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto e
B:
	aD = int32(cL)
	m.G0 = b
	aE = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = b + 468
	aG = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if aG == 0 {
		goto x
	}
	if aF == 0 {
		goto x
	}
	bx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bx == aF {
		goto aw
	}
	R = 0
ax:
	if R != 0 {
		by = *(*int32)(unsafe.Add(a, uint32(b)+620))
		bz = *(*int32)(unsafe.Add(a, uint32(b)+616))
		bA = *(*int32)(unsafe.Add(a, uint32(b)+612))
		bB = *(*int32)(unsafe.Add(a, uint32(b)+608))
		bC = *(*int32)(unsafe.Add(a, uint32(b)+604))
		V = R
		W = by
		d = bB
		c = bC
		e = bA
		l = bz
		X = aE
		goto y
	}
	Fn23(m, Q, aE)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	R = aG
	goto ax
}
func Fn764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, a3, cL, cM, a4, a5, cN, a6, a7, cO, cP, cQ, cR, cS, cT, a8 int64
	var cU, cV, cW, n, cX, cY, o, a9, ba, cZ, c0, ao, c1, bb, p, bc int64
	var c2, c3, c4, c5, bd, c6, c7, c8, be, q, c9, da, db, ap, dc, bf int64
	var bg, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr int64
	var ds, bh, dt, du, bi, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF int64
	var dG, dH, bj, bk, bl, bm, aq, r, dI, s, dJ, dK, dL, dM, dN, dO int64
	var bn, dP, dQ, ar, bo, bp, dR, dS, dT, dU, dV, dW int64
	var dX, b, dY, bq, br, as, H, dZ, d0, d1, d2, t, d3, bs, I, bt int32
	var bu, bv, at, J, d4, d5, d6, d7, u, d8, bw, K, bx, by, L, au int32
	var v, d9, ea, eb, ec, ed, ee, bz, f, bA, bB, bC, c, N, bD, bE int32
	var bF, ef, bG, bH, eg, bI, bJ, eh, ei, ej, bK, ek, el, av, em, en int32
	var eo, aw, ep, eq, bL, er, es, et, eu, ax, ev, ew, bM, g, bN, ex int32
	var ey, ay, O, h, bO, ez, eA, bP, eB, az, eC, eD, eE, bQ, aA, eF int32
	var eG, eH, P, eI, eJ, e, bR, aB, eK, eL, eM, eN, eO, Q, w, y int32
	var bS, aC, eP, eQ, eR, bT, bU, bV, bW, eS, bX, R, eT, S, T, bY int32
	var z, bZ, b0, A, aD, eU, aE, aF, eV, b1, b2, eW, eX, eY, eZ, aG int32
	var b3, b4, e0, b5, U, e1, V, W, b6, B, b7, b8, C, aH, e2, aI int32
	var aJ, e3, b9, ca, e4, e5, cb, cc, aK, X, e6, e7, e8, aL, cd, e9 int32
	var fa, aM, ce, cf, fb, cg, Y, fc, Z, aa, ch, D, ci, cj, E, aN int32
	var fd, aO, aP, fe, ck, cl, ff, fg, cm, cn, aQ, ab, fh, fi, fj, aR int32
	var co, fk, cp, cq, cr, fl, cs, ac, fm, ad, ae, ct, F, cu, cv, G int32
	var aS, fn, aT, aU, fo, cw, cx, fp, fq, aV, fr, fs, ft, cy, fu, fv int32
	var aW, fw, fx, fy, af, fz, aX, cz, fA int32
	var aY, aZ, cA, fB, fC, fD, fE, cB, cC, cD, cE, a0, fF, fG, fH, ag float64
	var fI, ah, i, cF, fJ, ai, fK, aj, j, fL, ak, fM, al, k, am, fN float64
	var an, l, cG, a1, fO, x, cH, cI, cJ, cK, a2, fP, fQ float64
	_, _, _ = ev, eI, eN
	d = 0
	dX = m.G0
	b = dX - 592
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dY == 0 {
		goto V
	}
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(bq<<1)+uint32(_consts[9]))))
	as = bq * 12
	H = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[10])))
	dZ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[11])))
	if uint32(dZ) <= uint32(H) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[10]))) = H + br
	d0 = *(*int32)(unsafe.Add(a, _consts[12]))
	d1 = 72
	*(*uint8)(unsafe.Add(a, uint32(d0+int32(uint32(H)>>4)))) = uint8(d1)
	t = H
X:
	d3 = 0
	bs = *(*int32)(unsafe.Add(a, _consts[7]))
	I = bs + t
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = d3
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 4
	bt = t + 16
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	base.MemoryFill(m, bs+bt, int32(0), int32(32))
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(bu<<1)+uint32(_consts[9]))))
	at = bu * 12
	J = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[10])))
	d4 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[11])))
	if uint32(d4) <= uint32(J) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[10]))) = J + bv
	d5 = *(*int32)(unsafe.Add(a, _consts[12]))
	d6 = 72
	*(*uint8)(unsafe.Add(a, uint32(d5+int32(uint32(J)>>4)))) = uint8(d6)
	u = J
Z:
	d8 = 0
	bw = *(*int32)(unsafe.Add(a, _consts[7]))
	K = bw + u
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = d8
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 4
	bx = u + 16
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	base.MemoryFill(m, bw+bx, int32(0), int32(32))
	by = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(by<<1)+uint32(_consts[9]))))
	au = by * 12
	v = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[10])))
	d9 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[11])))
	if uint32(d9) <= uint32(v) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[10]))) = v + L
	ea = *(*int32)(unsafe.Add(a, _consts[12]))
	eb = -2
	*(*uint8)(unsafe.Add(a, uint32(ea+int32(uint32(v)>>4)))) = uint8(eb)
	if L == 0 {
		bz = v
		goto A
	}
	ec = 0
	ed = *(*int32)(unsafe.Add(a, _consts[7]))
	base.MemoryFill(m, ed+v, ec, L)
	f = v
ab:
	if -1 < t {
		bC = t
		goto ac
	}
	aY = base.F64_convert_i32_u(t)
	if base.F64_lt(aY, float64(0)) != 0 {
		goto ad
	}
	bA = 2147483647
ae:
	if base.F64_ne(aY, aY) != 0 {
		goto af
	}
	bB = bA
ag:
	bC = bB
ac:
	c = *(*int32)(unsafe.Add(a, _consts[7]))
	N = c + f
	*(*int32)(unsafe.Add(a, uint32(N))) = bC
	if -1 < u {
		bF = u
		goto ah
	}
	aZ = base.F64_convert_i32_u(u)
	if base.F64_lt(aZ, float64(0)) != 0 {
		goto ai
	}
	bD = 2147483647
aj:
	if base.F64_ne(aZ, aZ) != 0 {
		goto ak
	}
	bE = bD
al:
	bF = bE
ah:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bF
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 31
	cA = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = cA
	if f == 0 {
		goto b
	}
	ef = 0
	bG = *(*int32)(unsafe.Add(a, _consts[35]))
	if bG == ef {
		goto b
	}
	bH = int32(uint32(f) >> 4)
	if uint32(f) < uint32(bG) {
		goto am
	}
	eg = *(*int32)(unsafe.Add(a, _consts[37]))
	bI = int32(uint32(f) >> 5)
	bJ = eg + bI&134217472 + bI&224
	cL = *(*int64)(unsafe.Add(a, uint32(bJ)))
	cM = *(*int64)(unsafe.Add(a, uint32(bJ)+16))
	if cL&(int64(1)<<(uint(base.I64_extend_i32_u(bH))%64))&(cM^-1) == 0 {
		goto an
	}
am:
	eh = *(*int32)(unsafe.Add(a, _consts[36]))
	ei = 1
	*(*uint8)(unsafe.Add(a, uint32(eh+int32(uint32(f)>>9)))) = uint8(ei)
an:
	ej = *(*int32)(unsafe.Add(a, _consts[12]))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(ej+bH))))
	if bK == 31 {
		goto b
	}
	if bK == 246 {
		goto b
	}
	ek = 31
	el = *(*int32)(unsafe.Add(a, _consts[100]))
	av = int32(uint32(f) >> 13)
	em = int32(*(*uint8)(unsafe.Add(a, uint32(el+av))))
	switch em + -1 {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
	}
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a4 == 0 {
		goto e
	}
	if a4 != 7 {
		goto aq
	}
	fB = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(fB) == 0 {
		goto e
	}
aq:
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	cN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cN
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a6
	a7 = a5 & 4294967295
	if a7 == 72 {
		goto ar
	}
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cP
	Fn703(m, b+512, b+384)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cR
	ax = b + 368
	ev = 0
	ew = m.G0
	bM = 48
	g = ew - bM
	m.G0 = g
	fC = *(*float64)(unsafe.Add(a, uint32(ax)))
	cS = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cS
	cT = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cT
	bN = base.I32_trunc_sat_f64_u(fC)
	Fn2077(m, bN, 4, g+16)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, _consts[1]))
	ey = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_s(ex - ey)
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = a8
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = a8
	cU = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = cU
	Fn2077(m, bN, 5, g)
	a = m.M
	cV = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	*(*int64)(unsafe.Add(a, _consts[101])) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, _consts[102])) = cW
	m.G0 = g + bM
ar:
	fD = *(*float64)(unsafe.Add(a, uint32(l0)))
	ay = c + base.I32_trunc_sat_f64_u(fD)
	O = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	h = 0
as:
	if a7 != 72 {
		goto at
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bO <= h {
		goto l
	}
	if uint32(bO) <= uint32(h) {
		goto m
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if uint32(ez) <= uint32(h) {
		goto m
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	n = *(*int64)(unsafe.Add(a, uint32(c+eA+h<<3)))
	if n == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(n) {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = n
n:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c7
	Q = h + 1
o:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c8
	be = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = be
	w = base.I32_wrap_i64(be)
	if w&-129 == 67 {
		goto p
	}
	if w < 6 {
		goto p
	}
	fH = *(*float64)(unsafe.Add(a, uint32(b)+496))
	y = base.I32_trunc_sat_f64_u(fH)
	if base.B2i32(w == 7)&base.B2i32(y == 0) != 0 {
		goto p
	}
	bS = w + -67
	switch bS {
	case 0:
		goto B
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto av
	case 5:
		goto aw
	case 14:
		goto ax
	default:
	}
	if w == 195 {
		goto B
	}
av:
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bf
	bg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bg
	dd = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bg
	Fn656(m, b+576, b+240, b+224)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dg
ay:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ds
	switch bS {
	case 0:
		goto C
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto az
	case 5:
		goto D
	case 14:
		goto E
	default:
	}
	if w == 195 {
		goto C
	}
az:
	bh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bh
	dt = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = du
	bi = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bh
	Fn656(m, b+448, b+144, b+128)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
q:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dO
	Fn765(m, b+576, b+112, b+96, b+80)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	h = Q
	goto as
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 31
	*(*float64)(unsafe.Add(a, uint32(l0))) = cA
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(bn+-1) {
		goto aA
	}
	cH = *(*float64)(unsafe.Add(a, uint32(l1)))
	cI = float64(0)
	if base.F64_gt(cH, cI)|base.F64_lt(cH, cI) == 1 {
		goto F
	}
c:
	m.G0 = b + 592
	return
V:
	Fn2001(m, 42, 4032)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	d2 = Fn2003(m, br, 72)
	a = m.M
	t = d2
	goto X
Y:
	d7 = Fn2003(m, bv, 72)
	a = m.M
	u = d7
	goto Z
A:
	f = bz
	goto ab
aa:
	ee = Fn2003(m, L, 0)
	a = m.M
	bz = ee
	goto A
ad:
	bA = -2147483648
	goto ae
af:
	bB = 0
	goto ag
ai:
	bD = -2147483648
	goto aj
ak:
	bE = 0
	goto al
G:
	et = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(et+int32(uint32(f)>>4)))) = uint8(ek)
	goto b
ap:
	if f&8191 != 0 {
		goto b
	}
	goto G
ao:
	en = 0
	eo = *(*int32)(unsafe.Add(a, _consts[105]))
	aw = eo + av*12
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+2)))
	if ep&8 == en {
		bL = av
		goto aB
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	bL = eq
aB:
	er = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	es = base.I32_rem_u_s(f-bL<<13, er)
	if es == 0 {
		goto G
	}
	goto b
a:
	return
m:
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bd
	goto n
l:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if c1 != 0 {
		goto aC
	}
	fF = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(fF) == 0 {
		goto e
	}
aC:
	eI = 0
	eJ = m.G0
	e = eJ - 16
	m.G0 = e
	bR = *(*int32)(unsafe.Add(a, _consts[7]))
	fG = *(*float64)(unsafe.Add(a, _consts[102]))
	aB = bR + base.I32_trunc_sat_f64_u(fG)
	eK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(eK) < 5 {
		goto aD
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if 4 < uint32(eL) {
		goto aE
	}
aD:
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(e))) = bb
f:
	eN = 0
	c2 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, _consts[101])) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, _consts[102])) = c3
	m.G0 = e + 16
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c5
	Fn850(m, b+576, b+320)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto e
at:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cY
	Fn1135(m, b+480, b+352)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	fE = *(*float64)(unsafe.Add(a, uint32(b)+512))
	az = c + base.I32_trunc_sat_f64_u(fE)
	eC = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(eC) < 3 {
		goto r
	}
	eD = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if uint32(eD) <= 2 {
		goto r
	}
	eE = *(*int32)(unsafe.Add(a, uint32(az)+4))
	o = *(*int64)(unsafe.Add(a, uint32(c+eE)+16))
	if o == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(o) {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = o
s:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(ba+-1) {
		goto aG
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+432))
	cC = float64(0)
	if base.F64_gt(cB, cC)|base.F64_lt(cB, cC) != 1 {
		Q = h
		goto o
	}
	goto l
au:
	if n&4398046511104 != 0 {
		bP = b + 576
		*(*int64)(unsafe.Add(a, uint32(bP)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto n
r:
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a9
	goto s
aF:
	if o&4398046511104 != 0 {
		bQ = b + 432
		*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto s
aG:
	if ba == 0 {
		Q = h
		goto o
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c0
	aA = b + 336
	ao = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	if ao != 1 {
		goto aH
	}
	cD = *(*float64)(unsafe.Add(a, uint32(aA)))
	cE = float64(0)
	P = base.F64_gt(cD, cE) | base.F64_lt(cD, cE)
t:
	if P == 0 {
		Q = h
		goto o
	}
	goto l
aH:
	a0 = *(*float64)(unsafe.Add(a, uint32(aA)))
	if ao&-129 == 67 {
		eF = 0
		eG = *(*int32)(unsafe.Add(a, _consts[7]))
		eH = *(*int32)(unsafe.Add(a, uint32(eG+base.I32_trunc_sat_f64_u(a0))))
		P = base.B2i32(eH != eF)
		goto t
	}
	if ao == 4 {
		P = base.F64_ne(a0, float64(0))
		goto t
	}
	P = base.B2i32(base.I32_trunc_sat_f64_u(a0) != 0)
	goto t
aE:
	eM = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	p = *(*int64)(unsafe.Add(a, uint32(bR+eM)+32))
	if p == 0 {
		bc = 0
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = bc
		*(*int64)(unsafe.Add(a, uint32(e))) = bc
		goto f
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(e))) = p
		goto f
	}
	if p&4398046511104 != 0 {
		Fn1982(m, e, p)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto f
D:
	a1 = float64(0)
	aq = 0
	aV = c + y
	fr = *(*int32)(unsafe.Add(a, uint32(aV)))
	if uint32(fr) < 2 {
		s = aq
		x = a1
		goto d
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if uint32(fs) < 2 {
		s = aq
		x = a1
		goto d
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	r = *(*int64)(unsafe.Add(a, uint32(c+ft)+8))
	if r == 0 {
		s = aq
		x = a1
		goto d
	}
	if 18444492273895866367 < uint64(r) {
		goto aI
	}
	s = 1
	x = base.F64_reinterpret_i64(r)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = x
	goto q
g:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bl
	goto D
u:
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bk
	goto g
E:
	cp = c + y
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	if cq != -1 {
		cx = cq
		goto aJ
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dG
	cr = b + 208
	am = float64(0)
	fl = 0
	cs = *(*int32)(unsafe.Add(a, _consts[7]))
	fN = *(*float64)(unsafe.Add(a, uint32(cr)))
	ac = cs + base.I32_trunc_sat_f64_u(fN)
	fm = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(cs+(fm-ad)+-4)))
	if ae < fl {
		l = am
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ac)))
	if -1 < ct {
		aU = ct
		goto H
	}
	dH = *(*int64)(unsafe.Add(a, uint32(cr)+8))
	F = base.I32_wrap_i64(dH)
	if 83 <= F {
		goto aK
	}
	G = 1
v:
	aS = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if -1 < aS {
		goto aL
	}
	if ae < ad {
		l = am
		goto h
	}
	an = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ae-ad), base.F64_convert_i32_u(G)))
	if base.F64_gt(an, float64(-2.147483649e+09)) == 0 {
		goto I
	}
	if base.F64_lt(an, float64(2.147483648e+09)) == 0 {
		goto I
	}
	aT = base.I32_trunc_sat_f64_s(an)
aM:
	if aT < 0 {
		l = am
		goto h
	}
	aU = aT
H:
	l = base.F64_convert_i32_u(aU)
h:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto J
	}
	cw = base.I32_trunc_sat_f64_s(l)
aN:
	cx = cw
aJ:
	if 2 <= uint32(cx) {
		goto aO
	}
	bj = 0
	cG = float64(0)
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bj
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = cG
	goto q
B:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = 0
	dh = int64(*(*uint32)(unsafe.Add(a, uint32(b)+504)))
	fJ = *(*float64)(unsafe.Add(a, uint32(b)+496))
	aG = c + base.I32_trunc_sat_f64_u(fJ)
	b3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if b3 != -1 {
		ca = b3
		goto aQ
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dj
	b4 = b + 288
	ai = float64(0)
	e0 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[7]))
	fK = *(*float64)(unsafe.Add(a, uint32(b4)))
	U = b5 + base.I32_trunc_sat_f64_u(fK)
	e1 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+8))
	W = *(*int32)(unsafe.Add(a, uint32(b5+(e1-V)+-4)))
	if W < e0 {
		j = ai
		goto i
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if -1 < b6 {
		aJ = b6
		goto K
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b4)+8))
	B = base.I32_wrap_i64(dk)
	if 83 <= B {
		goto aR
	}
	C = 1
w:
	aH = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if -1 < aH {
		goto aS
	}
	if W < V {
		j = ai
		goto i
	}
	aj = base.F64_floor(base.F64_div(base.F64_convert_i32_s(W-V), base.F64_convert_i32_u(C)))
	if base.F64_gt(aj, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(aj, float64(2.147483648e+09)) == 0 {
		goto L
	}
	aI = base.I32_trunc_sat_f64_s(aj)
aT:
	if aI < 0 {
		j = ai
		goto i
	}
	aJ = aI
K:
	j = base.F64_convert_i32_u(aJ)
i:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto M
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto M
	}
	b9 = base.I32_trunc_sat_f64_s(j)
aU:
	ca = b9
aQ:
	if 0 < ca {
		goto aV
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = do
	Fn656(m, b+560, b+272, b+256)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
N:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dq
	goto ay
p:
	Fn2001(m, 42, 4456)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	bU = c + y
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if bV != -1 {
		b2 = bV
		goto aW
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = da
	bW = b + 304
	ag = float64(0)
	eS = 0
	bX = *(*int32)(unsafe.Add(a, _consts[7]))
	fI = *(*float64)(unsafe.Add(a, uint32(bW)))
	R = bX + base.I32_trunc_sat_f64_u(fI)
	eT = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	T = *(*int32)(unsafe.Add(a, uint32(bX+(eT-S)+-4)))
	if T < eS {
		i = ag
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(R)))
	if -1 < bY {
		aF = bY
		goto O
	}
	db = *(*int64)(unsafe.Add(a, uint32(bW)+8))
	z = base.I32_wrap_i64(db)
	if 83 <= z {
		goto aX
	}
	A = 1
x:
	aD = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if -1 < aD {
		goto aY
	}
	if T < S {
		i = ag
		goto j
	}
	ah = base.F64_floor(base.F64_div(base.F64_convert_i32_s(T-S), base.F64_convert_i32_u(A)))
	if base.F64_gt(ah, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(ah, float64(2.147483648e+09)) == 0 {
		goto P
	}
	aE = base.I32_trunc_sat_f64_s(ah)
aZ:
	if aE < 0 {
		i = ag
		goto j
	}
	aF = aE
O:
	i = base.F64_convert_i32_u(aF)
j:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	b1 = base.I32_trunc_sat_f64_s(i)
a0:
	b2 = b1
aW:
	if b2 != 0 {
		goto a1
	}
	ap = 0
	cF = float64(0)
a2:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ap
	dc = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dc
	goto E
aw:
	aC = c + y
	eP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if eP == 0 {
		goto u
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if eQ == 0 {
		goto u
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	q = *(*int64)(unsafe.Add(a, uint32(c+eR)))
	if q == 0 {
		goto u
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+576)) = q
		goto g
	}
	if q&4398046511104 != 0 {
		bT = b + 576
		*(*int64)(unsafe.Add(a, uint32(bT)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto g
aX:
	if !(85 <= uint32(z)) {
		A = 2
		goto x
	}
	if !(87 <= uint32(z)) {
		A = 4
		goto x
	}
	if z == 90 {
		goto a3
	}
	bZ = 8
a4:
	if z == 89 {
		goto a5
	}
	b0 = bZ
a6:
	A = b0
	goto x
a3:
	bZ = 4
	goto a4
a5:
	b0 = 2
	goto a6
P:
	eU = Fn1990(m, ah)
	a = m.M
	aE = eU
	goto aZ
aY:
	if aD*A+S <= T {
		aF = aD
		goto O
	}
	i = ag
	goto j
Q:
	eV = Fn1990(m, i)
	a = m.M
	b1 = eV
	goto a0
a1:
	eW = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(c+eW)+4)))
	ap = 1
	cF = base.F64_convert_i32_u(eX)
	goto a2
aR:
	if !(85 <= uint32(B)) {
		C = 2
		goto w
	}
	if !(87 <= uint32(B)) {
		C = 4
		goto w
	}
	if B == 90 {
		goto a7
	}
	b7 = 8
a8:
	if B == 89 {
		goto a9
	}
	b8 = b7
ba:
	C = b8
	goto w
a7:
	b7 = 4
	goto a8
a9:
	b8 = 2
	goto ba
L:
	e2 = Fn1990(m, aj)
	a = m.M
	aI = e2
	goto aT
aS:
	if aH*C+V <= W {
		aJ = aH
		goto K
	}
	j = ai
	goto i
M:
	e3 = Fn1990(m, j)
	a = m.M
	b9 = e3
	goto aU
aV:
	if dh == 195 {
		*(*int64)(unsafe.Add(a, uint32(b)+568)) = 195
		e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+4)))
		*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(e5<<3 + 376)
		goto N
	}
	cb = 67
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[9]))))
	aK = O * 12
	X = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[10])))
	e6 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[11])))
	if uint32(e6) <= uint32(X) {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[10]))) = X + cc
	e7 = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(e7+int32(uint32(X)>>4)))) = uint8(cb)
	aL = X
bc:
	cd = c + aL
	*(*int32)(unsafe.Add(a, uint32(cd))) = 1
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(aG)+4)))
	*(*uint16)(unsafe.Add(a, uint32(cd)+4)) = uint16(e9)
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 67
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(aL)
	goto N
bb:
	e8 = Fn2003(m, cc, cb)
	a = m.M
	aL = e8
	goto bc
C:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = 4607182418800017408
	dv = int64(*(*uint32)(unsafe.Add(a, uint32(b)+504)))
	fL = *(*float64)(unsafe.Add(a, uint32(b)+496))
	aM = c + base.I32_trunc_sat_f64_u(fL)
	ce = *(*int32)(unsafe.Add(a, uint32(aM)))
	if ce != -1 {
		cl = ce
		goto bd
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dx
	cf = b + 192
	ak = float64(0)
	fb = 0
	cg = *(*int32)(unsafe.Add(a, _consts[7]))
	fM = *(*float64)(unsafe.Add(a, uint32(cf)))
	Y = cg + base.I32_trunc_sat_f64_u(fM)
	fc = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(cg+(fc-Z)+-4)))
	if aa < fb {
		k = ak
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Y)))
	if -1 < ch {
		aP = ch
		goto R
	}
	dy = *(*int64)(unsafe.Add(a, uint32(cf)+8))
	D = base.I32_wrap_i64(dy)
	if 83 <= D {
		goto be
	}
	E = 1
y:
	aN = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if -1 < aN {
		goto bf
	}
	if aa < Z {
		k = ak
		goto k
	}
	al = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aa-Z), base.F64_convert_i32_u(E)))
	if base.F64_gt(al, float64(-2.147483649e+09)) == 0 {
		goto S
	}
	if base.F64_lt(al, float64(2.147483648e+09)) == 0 {
		goto S
	}
	aO = base.I32_trunc_sat_f64_s(al)
bg:
	if aO < 0 {
		k = ak
		goto k
	}
	aP = aO
R:
	k = base.F64_convert_i32_u(aP)
k:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto T
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto T
	}
	ck = base.I32_trunc_sat_f64_s(k)
bh:
	cl = ck
bd:
	if 1 < cl {
		goto bi
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dC
	Fn656(m, b+560, b+176, b+160)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
U:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dE
	goto q
be:
	if !(85 <= uint32(D)) {
		E = 2
		goto y
	}
	if !(87 <= uint32(D)) {
		E = 4
		goto y
	}
	if D == 90 {
		goto bj
	}
	ci = 8
bk:
	if D == 89 {
		goto bl
	}
	cj = ci
bm:
	E = cj
	goto y
bj:
	ci = 4
	goto bk
bl:
	cj = 2
	goto bm
S:
	fd = Fn1990(m, al)
	a = m.M
	aO = fd
	goto bg
bf:
	if aN*E+Z <= aa {
		aP = aN
		goto R
	}
	k = ak
	goto k
T:
	fe = Fn1990(m, k)
	a = m.M
	ck = fe
	goto bh
bi:
	if dv == 195 {
		*(*int64)(unsafe.Add(a, uint32(b)+568)) = 195
		fg = int32(*(*uint8)(unsafe.Add(a, uint32(aM+5))))
		*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(fg<<3 + 376)
		goto U
	}
	cm = 67
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[9]))))
	aQ = O * 12
	ab = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[10])))
	fh = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[11])))
	if uint32(fh) <= uint32(ab) {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[10]))) = ab + cn
	fi = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(fi+int32(uint32(ab)>>4)))) = uint8(cm)
	aR = ab
bo:
	co = c + aR
	*(*int32)(unsafe.Add(a, uint32(co))) = 1
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(aM+6))))
	*(*uint16)(unsafe.Add(a, uint32(co)+4)) = uint16(fk)
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 67
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(aR)
	goto U
bn:
	fj = Fn2003(m, cn, cm)
	a = m.M
	aR = fj
	goto bo
aK:
	if !(85 <= uint32(F)) {
		G = 2
		goto v
	}
	if !(87 <= uint32(F)) {
		G = 4
		goto v
	}
	if F == 90 {
		goto bp
	}
	cu = 8
bq:
	if F == 89 {
		goto br
	}
	cv = cu
bs:
	G = cv
	goto v
bp:
	cu = 4
	goto bq
br:
	cv = 2
	goto bs
I:
	fn = Fn1990(m, an)
	a = m.M
	aT = fn
	goto aM
aL:
	if aS*G+ad <= ae {
		aU = aS
		goto H
	}
	l = am
	goto h
J:
	fo = Fn1990(m, l)
	a = m.M
	cw = fo
	goto aN
aO:
	fp = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(c+fp)+5)))
	bj = 1
	cG = base.F64_convert_i32_u(fq)
	goto aP
aI:
	if r&4398046511104 != 0 {
		cy = b + 576
		*(*int64)(unsafe.Add(a, uint32(cy)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cy))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		dI = *(*int64)(unsafe.Add(a, uint32(b)+584))
		fO = *(*float64)(unsafe.Add(a, uint32(b)+576))
		s = dI
		x = fO
		goto d
	}
	s = int64(uint64(r)>>43) & 255
	x = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto d
F:
	fP = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(fP) == 62480 {
		goto c
	}
	bo = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bo
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bp
	dR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bp
	Fn671(m, b+576, b+48, b+32, 132808088)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if aX&-129 == 67 {
		goto c
	}
	if aX < 6 {
		goto c
	}
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+576))
	cz = 0
	if base.B2i32(aX != 7)|base.B2i32(base.I32_trunc_sat_f64_u(fQ) != cz) == cz {
		goto c
	}
	dT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b))) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dW
	Fn681(m, b+544, b+16, b)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	goto c
aA:
	if bn == 0 {
		goto c
	}
	dP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dQ
	aW = b + 64
	ar = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	if ar != 1 {
		goto bt
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(aW)))
	cK = float64(0)
	af = base.F64_gt(cJ, cK) | base.F64_lt(cJ, cK)
z:
	if af == 0 {
		goto c
	}
	goto F
bt:
	a2 = *(*float64)(unsafe.Add(a, uint32(aW)))
	if ar&-129 == 67 {
		fw = 0
		fx = *(*int32)(unsafe.Add(a, _consts[7]))
		fy = *(*int32)(unsafe.Add(a, uint32(fx+base.I32_trunc_sat_f64_u(a2))))
		af = base.B2i32(fy != fw)
		goto z
	}
	if ar == 4 {
		af = base.F64_ne(a2, float64(0))
		goto z
	}
	af = base.B2i32(base.I32_trunc_sat_f64_u(a2) != 0)
	goto z
}
func Fn815(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ao, dr, a0, q, f, g, b, a1, l, n, a2, a3, ds, dt, a4, a5 int32
	var a6, a7, a8, du, dv, dw, a9, dx, ap, ba, h, aq, bb, bc, ac, dy int32
	var bd, be, ar, as, dz, bf, at, bg, bh, J, d, e, ad, r, bi, au int32
	var K, bj, bk, L, av, dA, bl, dB, bm, aw, ax, ae, bn, bo, ay, az int32
	var af, aA, ag, dC, bp, N, bq, br, dD, bs, bt, dE, bu, aB, dF, dG int32
	var O, bv, aC, bw, bx, P, by, dH, dI, aD, aE, aF, dJ, bz, dK, s int32
	var Q, dL, bA, bB, bC, bD, ah, dM, aG, aH, dN, bE, bF, dO, bG, bH int32
	var dP, bI, bJ, dQ, bK, aI, bL, aJ, i, j, bM, bN, y, z, bO, ai int32
	var dR, A, bP, t, R, dS, bQ, bR, dT, dU, bS, bT, dV, bU, bV, dW int32
	var dX, dY, bW, aK, bX, bY, bZ, b0, aj, dZ, B, b1, u, S, d0, b2 int32
	var b3, d1, d2, b4, b5, d3, b6, b7, d4, d5, d6, b8, aL, b9, ca, aM int32
	var aN, d7, cb, cc, d8, d9, cd, aO, aP, T, ce, ea, eb, cf, ec, cg int32
	var ed, ch, ci, U, o, p, c, C, D, cj, ee, ef, eg, eh, ei, k int32
	var ej, ck, ek, el, em, cl, cm, en, cn, co, eo, ep, eq, er, es, et int32
	var cp, ak, eu, E, cq, v, V, ev, cr, cs, ew, ex, ct, cu, ey, cv int32
	var cw, ez, eA, eB, cx, aQ, cy, cz, cA, cB, cC, F, eC, cD, cE, aR int32
	var cF, cG, eD, aS, eE, eF, eG, w, G int32
	var al, W, am, eH, eI, eJ, cH, cI, cJ, cK, cL, cM, an, eK, eL, eM int64
	var eN, eO, eP, cN, cO, H, cP, cQ, cR, eQ, cS, cT, cU, eR, cV, cW int64
	var cX, eS, cY, X, eT, eU, eV, eW, cZ, c0, c1, c2, eX, aT, c3, eY int64
	var eZ, e0, e1, c4, e2, e3, e4, e5, c5, c6, c7, c8, e6, aU, c9, e7 int64
	var e8, e9, fa, da, db, dc, fb, fc, fd, fe, ff, fg, fh, fi, aV, fj int64
	var dd, de, df, fk, aW, fl, fm, dg, fn, fo, fp, fq, fr, fs, ft, fu int64
	var dh, di, dj, dk, fv, aX, dl, fw, fx, fy, fz, dm, fA, dn int64
	var do, dp, aY, aZ, fB, dq, x, I, fC, Y, fD, fE, Z, aa, fF, ab float64
	_, _, _, _, _, _, _ = ds, dt, d7, d9, ea, ef, es
	ao = 0
	dr = m.G0
	a0 = dr - 768
	m.G0 = a0
	q = l0
	f = l1
	g = l2
	b = a0
	a1 = -1
	l = ao
	n = ao
	a2 = ao
K:
	if a1 == 1 {
		U = q
		o = f
		p = g
		c = b
		C = l
		D = n
		cj = a2
		goto n
	}
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = al
	W = *(*int64)(unsafe.Add(a, uint32(f)+8))
	do = *(*float64)(unsafe.Add(a, uint32(f)))
	am = *(*int64)(unsafe.Add(a, uint32(g)+8))
	dp = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = W
	eH = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eJ
	a3 = Fn2106(m, b+416, b+400)
	a = m.M
	if a3 != 2 {
		a9 = a3
		goto o
	}
	ds = base.B2i32(base.I32_wrap_i64(am) == 2)
	if base.I32_wrap_i64(am) == 2 {
		goto L
	}
	aY = dp
M:
	dt = base.B2i32(base.I32_wrap_i64(W) == 2)
	if base.I32_wrap_i64(W) == 2 {
		goto N
	}
	aZ = do
O:
	if base.I32_wrap_i64(am) == 2 {
		goto P
	}
	cH = am
Q:
	a4 = base.I32_wrap_i64(cH)
	if base.I32_wrap_i64(W) == 2 {
		goto R
	}
	cI = W
S:
	a5 = base.I32_wrap_i64(cI)
	if a5&-129 != 67 {
		goto p
	}
	if a4 != 1 {
		goto p
	}
	if base.F64_ne(aY, float64(0)) != 0 {
		goto b
	}
	a6 = base.I32_trunc_sat_f64_u(aZ)
	if a6 != 0 {
		a8 = a6
		goto q
	}
r:
	cJ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cJ
	cK = 4678815601349623808
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cK
	cL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cL
	cM = 4674320797815275520
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cM
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cK
	eK = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	Fn762(m, b+648, b+224, b+208, b+192, b+176)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		cA = q
		cB = f
		cC = g
		F = b
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = n
	eM = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eP
	Fn892(m, b+552, b+160, b+144)
	a = m.M
	w = q
	G = b
c:
	dn = 0
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = dn
	*(*int64)(unsafe.Add(a, uint32(w))) = dn
	m.G0 = G + 768
	return
s:
	eC = int32(m.ExcTag)
	fA = int64(m.ExcVals[0])
	m.ExcPending = 0
	if eC == 0 {
		goto T
	}
	m.ExcPending = 1
U:
	return
n:
	if cj != 0 {
		goto V
	}
	db = 195
	*(*int64)(unsafe.Add(a, uint32(c)+496)) = db
	dc = 4674338390001319936
	*(*int64)(unsafe.Add(a, uint32(c)+488)) = dc
	*(*int32)(unsafe.Add(a, uint32(c)+760)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+764)) = D
	fb = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = fc
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = dc
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = db
	Fn656(m, c+504, c+96, c+80)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		cA = U
		cB = o
		cC = p
		F = c
		goto s
	}
	ef = 0
	eg = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = eg + -1
	fd = *(*int64)(unsafe.Add(a, uint32(c)+512))
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(c)+504))
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = fe
	eh = *(*int32)(unsafe.Add(a, uint32(c)+640))
	if eh != 6 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+764)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+760)) = C
	ff = *(*int64)(unsafe.Add(a, uint32(c)+640))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(c)+632))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fi
	ei = 0
	k = Fn1041(m, c+32, c+16, ei)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(ej+k)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+760)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+764)) = D
	aV = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aV
	fj = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(c))) = fj
	ck = c + 456
	aa = *(*float64)(unsafe.Add(a, uint32(c)))
	dd = aV + -1
	if 3 < uint64(dd) {
		goto i
	}
	switch base.I32_wrap_i64(dd) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto X
	}
	de = base.I64_reinterpret_f64(aa)
	if 18444492273895866367 < uint64(de) {
		goto Y
	}
	df = de
Z:
	aW = df
t:
	ek = 0
	el = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(el+k)+16)) = aW
	if k == ek {
		goto j
	}
	em = 0
	cl = *(*int32)(unsafe.Add(a, _consts[35]))
	if cl == em {
		goto j
	}
	cm = int32(uint32(k) >> 4)
	if uint32(k) < uint32(cl) {
		goto aa
	}
	en = *(*int32)(unsafe.Add(a, _consts[37]))
	cn = int32(uint32(k) >> 5)
	co = en + cn&134217472 + cn&224
	fl = *(*int64)(unsafe.Add(a, uint32(co)))
	fm = *(*int64)(unsafe.Add(a, uint32(co)+16))
	if fl&(int64(1)<<(uint(base.I64_extend_i32_u(cm))%64))&(fm^-1) == 0 {
		goto ab
	}
aa:
	eo = *(*int32)(unsafe.Add(a, _consts[36]))
	ep = 1
	*(*uint8)(unsafe.Add(a, uint32(eo+int32(uint32(k)>>9)))) = uint8(ep)
ab:
	eq = *(*int32)(unsafe.Add(a, _consts[12]))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(eq+cm))))
	switch er + -246 {
	case 0, 2:
		goto j
	default:
	}
	Fn2026(m, k, 248)
	a = m.M
j:
	Fn1984(m, k)
	a = m.M
	dg = 0
	*(*int64)(unsafe.Add(a, uint32(ck)+8)) = dg
	*(*int64)(unsafe.Add(a, uint32(ck))) = dg
	w = U
	G = c
	goto c
b:
	cN = *(*int64)(unsafe.Add(a, uint32(f)+8))
	cO = cN & 4294967295
	ap = base.I32_wrap_i64(cN)
	if ap != 7 {
		goto ac
	}
	ba = 31320
	h = *(*int32)(unsafe.Add(a, _consts[7]))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	bb = aq + ba
	if aq < 4 {
		ar = 374761393
		as = ba
		goto ad
	}
	bc = 374761393
	ac = 31324
ae:
	dy = *(*int32)(unsafe.Add(a, uint32(h+ac)))
	bd = base.I32_rotl(dy*-1028477379+bc, int32(17)) * 668265263
	be = ac + 4
	if be <= bb {
		bc = bd
		ac = be
		goto ae
	}
	ar = bd
	as = ac
ad:
	if as == bb {
		at = ar
		goto af
	}
	dz = *(*int32)(unsafe.Add(a, uint32(h+as)+4))
	bf = -1
	at = base.I32_rotl(dz&int32(int64(bf<<(uint(aq<<3)%32))^int64(bf))*-1028477379+ar, int32(17)) * 668265263
af:
	bg = (int32(uint32(at)>>15) ^ at) * -2048144777
	bh = (int32(uint32(bg)>>13) ^ bg) * -1028477379
	J = int32(uint32(bh)>>16) ^ bh
	fB = *(*float64)(unsafe.Add(a, uint32(f)))
	d = l
	e = n
	H = cO
	dq = fB
ag:
	if H&255 != 7 {
		y = d
		z = e
		X = H
		goto d
	}
	ad = base.I32_trunc_sat_f64_u(dq)
	if ad == 0 {
		i = d
		j = e
		goto a
	}
	r = h + ad
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	switch bi {
	case 0:
		goto ah
	case 1:
		i = d
		j = e
		goto a
	default:
	}
	bA = *(*int32)(unsafe.Add(a, _consts[85]))
	bB = bi * 24
	bC = bA + bB
	bD = h + bC
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(bD)+6)))
	if 11 < uint32(ah) {
		goto ai
	}
	if ah == 0 {
		i = d
		j = e
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	aG = h + dM + 8
	aH = 0
aj:
	dN = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dN == J {
		goto ak
	}
	bE = aH + 1
	if ah != bE {
		aG = aG + 12
		aH = bE
		goto aj
	}
	i = d
	j = e
a:
	bM = h + ad
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(bM)+5)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if bN != ad {
		d = i
		e = j
		H = cY
		dq = base.F64_convert_i32_s(bN)
		goto ag
	}
	y = i
	z = j
	X = cY
d:
	if base.I32_wrap_i64(X) == 7 {
		aM = y
		aN = z
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = z
	eT = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eW
	bO = b + 536
	ai = b + 240
	dR = m.G0
	A = dR - 32
	m.G0 = A
	bP = *(*int32)(unsafe.Add(a, _consts[7]))
	fC = *(*float64)(unsafe.Add(a, uint32(b+256)))
	t = base.I32_trunc_sat_f64_u(fC)
	R = bP + t
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(R)+32)))
	if dS != 0 {
		goto v
	}
	bQ = R + 8
	Y = *(*float64)(unsafe.Add(a, uint32(ai)))
	bR = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cZ = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	c0 = cZ + -1
	if 3 < uint64(c0) {
		goto k
	}
	switch base.I32_wrap_i64(c0) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto al
	}
	c1 = base.I64_reinterpret_f64(Y)
	if 18444492273895866367 < uint64(c1) {
		goto am
	}
	c2 = c1
an:
	aT = c2
w:
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(bQ))) = c3
	*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = c3
	dT = 1
	*(*uint8)(unsafe.Add(a, uint32(R)+32)) = uint8(dT)
	*(*int64)(unsafe.Add(a, uint32(R))) = aT
	if t == 0 {
		goto e
	}
	dU = 0
	bS = *(*int32)(unsafe.Add(a, _consts[35]))
	if bS == dU {
		goto e
	}
	bT = int32(uint32(t) >> 4)
	if uint32(t) < uint32(bS) {
		goto ao
	}
	dV = *(*int32)(unsafe.Add(a, _consts[37]))
	bU = int32(uint32(t) >> 5)
	bV = dV + bU&134217472 + bU&224
	eY = *(*int64)(unsafe.Add(a, uint32(bV)))
	eZ = *(*int64)(unsafe.Add(a, uint32(bV)+16))
	if eY&(int64(1)<<(uint(base.I64_extend_i32_u(bT))%64))&(eZ^-1) == 0 {
		goto ap
	}
ao:
	dW = *(*int32)(unsafe.Add(a, _consts[36]))
	dX = 1
	*(*uint8)(unsafe.Add(a, uint32(dW+int32(uint32(t)>>9)))) = uint8(dX)
ap:
	dY = *(*int32)(unsafe.Add(a, _consts[12]))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(dY+bT))))
	if bW == 32 {
		goto e
	}
	if bW == 246 {
		goto e
	}
	Fn2026(m, t, 32)
	a = m.M
e:
	if bR == 0 {
		goto v
	}
	aK = bR
aq:
	bX = bP + aK
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+24))
	*(*int32)(unsafe.Add(a, uint32(bX)+24)) = 0
	e0 = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(A))) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = e1
	Fn1100(m, A+16, aK, A)
	a = m.M
	if bY != 0 {
		aK = bY
		goto aq
	}
v:
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(bO)+8)) = c4
	*(*int64)(unsafe.Add(a, uint32(bO))) = c4
	m.G0 = A + 32
	w = q
	G = b
	goto c
o:
	if a9 == 0 {
		goto b
	}
	goto r
L:
	aY = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dp))
	goto M
N:
	aZ = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(do))
	goto O
P:
	cH = 1
	goto Q
q:
	du = 0
	dv = *(*int32)(unsafe.Add(a, _consts[7]))
	dw = *(*int32)(unsafe.Add(a, uint32(dv+a8)))
	a9 = base.B2i32(dw == du)
	goto o
p:
	if a5 != 1 {
		goto b
	}
	if a4&-129 != 67 {
		goto b
	}
	if base.F64_ne(aZ, float64(0)) != 0 {
		goto b
	}
	a7 = base.I32_trunc_sat_f64_u(aY)
	if a7 == 0 {
		goto r
	}
	a8 = a7
	goto q
R:
	cI = 1
	goto S
u:
	d7 = 0
	cb = *(*int32)(unsafe.Add(a, _consts[1]))
	cc = cb + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = cc
	d8 = *(*int32)(unsafe.Add(a, _consts[2]))
	if cb < d8 {
		cg = cc
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = aM
	d9 = 0
	cd = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = *(*int32)(unsafe.Add(a, _consts[2]))
	if cd <= aO {
		ce = aO
		goto ar
	}
	aP = aO
as:
	if aP != 0 {
		goto at
	}
	T = 8
au:
	if T < cd {
		aP = T
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = T
	ce = T
ar:
	ea = 0
	eb = *(*int32)(unsafe.Add(a, _consts[3]))
	cf = Fn470(m, eb, ce*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[3])) = cf
	if cf != 0 {
		goto av
	}
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	if ap&-129 == 67 {
		goto y
	}
	if ap < 6 {
		goto y
	}
	fD = *(*float64)(unsafe.Add(a, uint32(f)))
	bZ = 0
	if base.B2i32(cO == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fD) == bZ) == bZ {
		aM = l
		aN = n
		goto u
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = n
	e2 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e5
	b0 = b + 520
	aj = b + 368
	dZ = m.G0
	B = dZ - 32
	m.G0 = B
	b1 = *(*int32)(unsafe.Add(a, _consts[7]))
	fE = *(*float64)(unsafe.Add(a, uint32(b+384)))
	u = base.I32_trunc_sat_f64_u(fE)
	S = b1 + u
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+32)))
	if d0 != 0 {
		goto z
	}
	b2 = S + 8
	Z = *(*float64)(unsafe.Add(a, uint32(aj)))
	b3 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	c5 = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	c6 = c5 + -1
	if 3 < uint64(c6) {
		goto l
	}
	switch base.I32_wrap_i64(c6) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aw
	}
	c7 = base.I64_reinterpret_f64(Z)
	if 18444492273895866367 < uint64(c7) {
		goto ax
	}
	c8 = c7
ay:
	aU = c8
A:
	c9 = 0
	*(*int64)(unsafe.Add(a, uint32(b2))) = c9
	*(*int64)(unsafe.Add(a, uint32(b2)+8)) = c9
	d1 = 1
	*(*uint8)(unsafe.Add(a, uint32(S)+32)) = uint8(d1)
	*(*int64)(unsafe.Add(a, uint32(S))) = aU
	if u == 0 {
		goto f
	}
	d2 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[35]))
	if b4 == d2 {
		goto f
	}
	b5 = int32(uint32(u) >> 4)
	if uint32(u) < uint32(b4) {
		goto az
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[37]))
	b6 = int32(uint32(u) >> 5)
	b7 = d3 + b6&134217472 + b6&224
	e7 = *(*int64)(unsafe.Add(a, uint32(b7)))
	e8 = *(*int64)(unsafe.Add(a, uint32(b7)+16))
	if e7&(int64(1)<<(uint(base.I64_extend_i32_u(b5))%64))&(e8^-1) == 0 {
		goto aA
	}
az:
	d4 = *(*int32)(unsafe.Add(a, _consts[36]))
	d5 = 1
	*(*uint8)(unsafe.Add(a, uint32(d4+int32(uint32(u)>>9)))) = uint8(d5)
aA:
	d6 = *(*int32)(unsafe.Add(a, _consts[12]))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d6+b5))))
	if b8 == 32 {
		goto f
	}
	if b8 == 246 {
		goto f
	}
	Fn2026(m, u, 32)
	a = m.M
f:
	if b3 == 0 {
		goto z
	}
	aL = b3
aB:
	b9 = b1 + aL
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+24))
	*(*int32)(unsafe.Add(a, uint32(b9)+24)) = 0
	e9 = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(B))) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = fa
	Fn1100(m, B+16, aL, B)
	a = m.M
	if ca != 0 {
		aL = ca
		goto aB
	}
z:
	da = 0
	*(*int64)(unsafe.Add(a, uint32(b0)+8)) = da
	*(*int64)(unsafe.Add(a, uint32(b0))) = da
	m.G0 = B + 32
	w = q
	G = b
	goto c
B:
	if bL != 0 {
		y = aJ
		z = s
		X = H
		goto d
	}
	i = aJ
	j = s
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = d
	if base.F64_lt(I, float64(0)) != 0 {
		goto aC
	}
	bK = 2147483647
aD:
	if base.F64_ne(I, I) != 0 {
		goto aE
	}
	aI = bK
aF:
	bL = aI
	aJ = aI
	goto B
ah:
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	K = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if bj&8 != 0 {
		goto aG
	}
	bk = au * 20
	if bk < 1 {
		i = d
		j = e
		goto a
	}
	L = K
aH:
	av = h + L
	dA = *(*int32)(unsafe.Add(a, uint32(av)))
	if dA != J {
		goto aI
	}
	bl = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if bl == 31320 {
		s = e
		Q = L
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = e
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(av)+18)))
	cQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cQ
	cR = 4674338390001319936
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cP
	*(*float64)(unsafe.Add(a, uint32(b)+712)) = base.F64_convert_i32_s(bl)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cR
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cP
	dB = Fn2093(m, b+320, b+304)
	a = m.M
	if dB != 0 {
		s = e
		Q = L
		goto g
	}
aI:
	bm = L + 20
	if bm < bk+K {
		L = bm
		goto aH
	}
	i = d
	j = e
	goto a
g:
	if Q == 0 {
		i = d
		j = s
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	I = base.F64_add(base.F64_div(base.F64_convert_i32_s(Q-dL), float64(20)), float64(1))
	if base.F64_gt(I, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(I, float64(2.147483648e+09)) == 0 {
		goto C
	}
	bL = base.I32_trunc_sat_f64_s(I)
	aJ = d
	goto B
aG:
	if bj&32 == 0 {
		O = e
		goto aJ
	}
	aw = h + K
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+19)))
	ae = ax & 31
	bn = int32(1) << (uint(ax) % 32)
	if bn < 16 {
		az = e
		af = 0
		goto D
	}
	if 15 < uint32(ae) {
		goto aK
	}
	x = base.F64_convert_i32_u(int32(5) << (uint(ae) % 32))
aL:
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto E
	}
	az = e
	af = base.I32_trunc_sat_f64_s(x)
D:
	aA = int32(int64(aw) + int64(int32(20)<<(uint(ax)%32)))
	if af == 0 {
		goto aM
	}
	base.MemoryFill(m, aA, int32(0), af)
aM:
	if au < 1 {
		goto aN
	}
	ag = 0
aO:
	dC = *(*int32)(unsafe.Add(a, uint32(aw+ag*20)))
	bp = dC
aP:
	N = bp & int32(int64(int32(2)<<(uint(ae)%32))+int64(int32(-1)))
	if bn < 32769 {
		goto aQ
	}
	bq = 2
	br = aA + int32(uint32(N)>>(uint(bq)%32))*20 + N<<(uint(bq)%32)&12
	dD = *(*int32)(unsafe.Add(a, uint32(br)))
	if dD != 0 {
		goto F
	}
	bs = ag + 1
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	aB = bs
aR:
	if aB != au {
		ag = aB
		goto aO
	}
aN:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	dG = dF & 223
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(dG)
	O = az
aJ:
	bv = h + K
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+19)))
	bw = int32(int64(bv) + int64(int32(20)<<(uint(aC)%32)))
	bx = J
aS:
	P = bx & int32(int64(int32(2)<<(uint(aC)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aC)%32) < 32769 {
		goto aT
	}
	by = 2
	dH = *(*int32)(unsafe.Add(a, uint32(bw+int32(uint32(P)>>(uint(by)%32))*20+P<<(uint(by)%32)&12)))
	aD = dH
aU:
	if aD == 0 {
		i = d
		j = O
		goto a
	}
	aE = K + -20 + aD*20
	aF = h + aE
	dJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dJ != J {
		goto aV
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if bz == 31320 {
		s = O
		Q = aE
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = O
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+18)))
	cT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cT
	cU = 4674338390001319936
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cS
	*(*float64)(unsafe.Add(a, uint32(b)+744)) = base.F64_convert_i32_s(bz)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cU
	eR = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cS
	dK = Fn2093(m, b+352, b+336)
	a = m.M
	if dK != 0 {
		s = O
		Q = aE
		goto g
	}
aV:
	bx = P + 1
	goto aS
E:
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = d
	if base.F64_lt(x, float64(0)) != 0 {
		goto aW
	}
	bo = 2147483647
aX:
	if base.F64_ne(x, x) != 0 {
		goto aY
	}
	ay = bo
aZ:
	az = ay
	af = ay
	goto D
aK:
	x = base.F64_convert_i32_s(int32(10) << (uint(ae) % 32))
	goto aL
aW:
	bo = -2147483648
	goto aX
aY:
	ay = 0
	goto aZ
a0:
	bu = ag + 1
	*(*uint16)(unsafe.Add(a, uint32(bt))) = uint16(bu)
	aB = bu
	goto aR
F:
	bp = N + 1
	goto aP
aQ:
	bt = aA + N>>3*20 + N<<1&14
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	if dE == 0 {
		goto a0
	}
	goto F
aT:
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(bw+P>>3*20+P<<1&14))))
	aD = dI
	goto aU
G:
	dP = *(*int32)(unsafe.Add(a, uint32(h+bH+bB)+8))
	bI = h + dP + bG*12
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if bJ == 31320 {
		y = d
		z = e
		X = H
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = e
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(bI+5))))
	cW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cW
	cX = 4674338390001319936
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cV
	*(*float64)(unsafe.Add(a, uint32(b)+680)) = base.F64_convert_i32_s(bJ)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cX
	eS = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cV
	dQ = Fn2093(m, b+288, b+272)
	a = m.M
	if dQ == 0 {
		i = d
		j = e
		goto a
	}
	y = d
	z = e
	X = H
	goto d
ak:
	bG = aH + 1
	bH = bA
	goto G
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = d
	bF = Fn1188(m, bC, ah, J)
	a = m.M
	if bF == 0 {
		i = d
		j = e
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, _consts[85]))
	bG = bF
	bH = dO
	goto G
aC:
	bK = -2147483648
	goto aD
aE:
	aI = 0
	goto aF
k:
	aT = cZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Y)) | -2251799813685248
	goto w
al:
	if base.F64_ge(Y, float64(0)) == 0 {
		goto a1
	}
	if base.F64_lt(Y, float64(4.294967296e+09)) != 0 {
		goto k
	}
a1:
	eX = Fn2102(m, Y)
	a = m.M
	aT = eX
	goto w
am:
	c2 = 9221120237041090560
	goto an
l:
	aU = c5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Z)) | -2251799813685248
	goto A
aw:
	if base.F64_ge(Z, float64(0)) == 0 {
		goto a2
	}
	if base.F64_lt(Z, float64(4.294967296e+09)) != 0 {
		goto l
	}
a2:
	e6 = Fn2102(m, Z)
	a = m.M
	aU = e6
	goto A
ax:
	c8 = 9221120237041090560
	goto ay
x:
	ed = *(*int32)(unsafe.Add(a, _consts[3]))
	ch = ed + cg*164 + -164
	ci = b + 436
	if ci == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	U = q
	o = f
	p = g
	c = b
	C = aM
	D = aN
	cj = 0
	goto n
av:
	ec = *(*int32)(unsafe.Add(a, _consts[1]))
	cg = ec
	goto x
at:
	T = aP << 1
	goto au
a3:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(c)+760)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+764)) = D
	fr = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fu
	cp = c + 440
	ak = c + 48
	eu = m.G0
	E = eu - 32
	m.G0 = E
	cq = *(*int32)(unsafe.Add(a, _consts[7]))
	fF = *(*float64)(unsafe.Add(a, uint32(c+64)))
	v = base.I32_trunc_sat_f64_u(fF)
	V = cq + v
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(V)+32)))
	if ev != 0 {
		goto H
	}
	cr = V + 8
	ab = *(*float64)(unsafe.Add(a, uint32(ak)))
	cs = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dh = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	di = dh + -1
	if 3 < uint64(di) {
		goto m
	}
	switch base.I32_wrap_i64(di) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto a4
	}
	dj = base.I64_reinterpret_f64(ab)
	if 18444492273895866367 < uint64(dj) {
		goto a5
	}
	dk = dj
a6:
	aX = dk
I:
	dl = 0
	*(*int64)(unsafe.Add(a, uint32(cr))) = dl
	*(*int64)(unsafe.Add(a, uint32(cr)+8)) = dl
	ew = 1
	*(*uint8)(unsafe.Add(a, uint32(V)+32)) = uint8(ew)
	*(*int64)(unsafe.Add(a, uint32(V))) = aX
	if v == 0 {
		goto h
	}
	ex = 0
	ct = *(*int32)(unsafe.Add(a, _consts[35]))
	if ct == ex {
		goto h
	}
	cu = int32(uint32(v) >> 4)
	if uint32(v) < uint32(ct) {
		goto a7
	}
	ey = *(*int32)(unsafe.Add(a, _consts[37]))
	cv = int32(uint32(v) >> 5)
	cw = ey + cv&134217472 + cv&224
	fw = *(*int64)(unsafe.Add(a, uint32(cw)))
	fx = *(*int64)(unsafe.Add(a, uint32(cw)+16))
	if fw&(int64(1)<<(uint(base.I64_extend_i32_u(cu))%64))&(fx^-1) == 0 {
		goto a8
	}
a7:
	ez = *(*int32)(unsafe.Add(a, _consts[36]))
	eA = 1
	*(*uint8)(unsafe.Add(a, uint32(ez+int32(uint32(v)>>9)))) = uint8(eA)
a8:
	eB = *(*int32)(unsafe.Add(a, _consts[12]))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(eB+cu))))
	if cx == 32 {
		goto h
	}
	if cx == 246 {
		goto h
	}
	Fn2026(m, v, 32)
	a = m.M
h:
	if cs == 0 {
		goto H
	}
	aQ = cs
a9:
	cy = cq + aQ
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+24))
	*(*int32)(unsafe.Add(a, uint32(cy)+24)) = 0
	fy = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(E))) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = fz
	Fn1100(m, E+16, aQ, E)
	a = m.M
	if cz != 0 {
		aQ = cz
		goto a9
	}
H:
	dm = 0
	*(*int64)(unsafe.Add(a, uint32(cp)+8)) = dm
	*(*int64)(unsafe.Add(a, uint32(cp))) = dm
	m.G0 = E + 32
	w = U
	G = c
	goto c
V:
	es = 0
	et = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = et + -1
	*(*int32)(unsafe.Add(a, uint32(c)+760)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+764)) = D
	fn = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = fo
	fp = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = fp
	fq = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = fq
	Fn892(m, c+472, c+128, c+112)
	a = m.M
	w = U
	G = c
	goto c
i:
	aW = aV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aa)) | -2251799813685248
	goto t
X:
	if base.F64_ge(aa, float64(0)) == 0 {
		goto ba
	}
	if base.F64_lt(aa, float64(4.294967296e+09)) != 0 {
		goto i
	}
ba:
	fk = Fn2102(m, aa)
	a = m.M
	aW = fk
	goto t
Y:
	df = 9221120237041090560
	goto Z
m:
	aX = dh<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ab)) | -2251799813685248
	goto I
a4:
	if base.F64_ge(ab, float64(0)) == 0 {
		goto bb
	}
	if base.F64_lt(ab, float64(4.294967296e+09)) != 0 {
		goto m
	}
bb:
	fv = Fn2102(m, ab)
	a = m.M
	aX = fv
	goto I
a5:
	dk = 9221120237041090560
	goto a6
T:
	cD = int32(fA)
	m.G0 = F
	cE = *(*int32)(unsafe.Add(a, uint32(cD+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = F + 436
	cG = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if cG == 0 {
		goto J
	}
	if cF == 0 {
		goto J
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aR)))
	if eD == cF {
		goto bc
	}
	aS = 0
bd:
	if aS != 0 {
		eE = *(*int32)(unsafe.Add(a, uint32(F)+764))
		eF = *(*int32)(unsafe.Add(a, uint32(F)+760))
		q = cA
		f = cB
		g = cC
		b = F
		a1 = aS
		l = eF
		n = eE
		a2 = cE
		goto K
	}
	Fn23(m, aR, cE)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	aS = cG
	goto bd
}
func Fn863(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, dZ, d0, by, bz, bA, k, bB, d1, d2, d3, bC, d4, d5, l, bD int64
	var d6, d7, d8, d9, ea, bE, eb, ec, v, ed, ee, ef, eg, eh, ei, ej int64
	var ek, w, bF, Y, el, em, en, eo, bG, aD, ep, eq, bH, bI, aE, bJ int64
	var aF, bK, bL, Z, bM, bN, bO, er, es, et, bP, aG, eu, ev, bQ, bR int64
	var aH, bS, aI, bT, bU, aa, bV, bW, bX, ew, bY, ex, ey, ez, eA, bZ int64
	var aJ, n, b0, eB, eC, eD, eE, o, eF, aK, p, b1, eG, eH, eI, eJ int64
	var q, eK, aL int64
	var eL, b, b2, N, eM, eN, eO, aM, b3, b4, b5, aN, eP, eQ, aO, aP int32
	var b6, aQ, ab, ac, eR, b7, b8, b9, ca, aR, ad, cb, aS, cc, cd, aT int32
	var aU, ce, aV, cf, cg, ch, ci, aW, cj, ck, aX, ae, eS, eT, eU, eV int32
	var af, eW, cl, ag, cm, eX, cn, co, aY, ah, eY, eZ, e0, e1, ai, e2 int32
	var cp, aj, cq, e3, e4, cr, e5, e6, cs, aZ, e7, ct, r, e8, cu, ak int32
	var a0, x, e9, fa, fb, fc, fd, fe, ff, O, cv, a1, fg, cw, cx, fh int32
	var cy, d, fi, fj, cz, cA, s, cB, a2, t, al, cC, fk, fl, cD, fm int32
	var cE, cF, cG, a3, fn, fo, fp, cH, fq, fr, cI, y, fs, ft, fu, cJ int32
	var fv, fw, cK, cL, cM, cN, cO, fx, cP, am, a4, z, fy, fz, fA, fB int32
	var fC, fD, cQ, a5, cR, cS, an, fE, fF, ao, h, ap, fG, cT, fH, fI int32
	var fJ, cU, cV, a6, a7, cW, aq, cX, fK, cY, a8, cZ, fL, c0, c1, a9 int32
	var c2, c3, c4, fM, fN, c5, c6, c7, A, g, c8, fO, fP, c, c9, da int32
	var ar, fQ, fR, fS, db, dc, dd, ba, de, df, dg, fT, fU, B, dh, di int32
	var bb, dj, dk, dl, dm, bc, bd, fV, dn, do, dp, P, Q, dq, dr, fW int32
	var C, R, fX, fY, fZ, be, f0, as, bf, D, f1, f2, f3, f4, f5, bg int32
	var f6, f7, f8, f9, ds, at, bh, E, ga, gb, gc, gd, ge, F, S, gf int32
	var gg, gh, bi, gi, au, bj, G, gj, gk, gl, gm, gn, bk, gp, gq, gr int32
	var gs, T, dt, bl, du, bm, f, gt, gu, gv, av, dv, gw, dw, i, dx int32
	var dy, dz, bn, aw, ax, dA, ay, az, dB, gx, dC, dD, bo, aA, gy, gz int32
	var gA, gB, u, dE, dF, aB, dG, dH, j, aC, dI, gC, gD, dJ, gE, bp int32
	var gF, gG, gH, dK, gI, dL, dM, gJ, gK int32
	var gL, gM, U, dN, gN, gO, gP, bq, H, V, br, gQ, e, gR, dO, dP float64
	var dQ, dR, gS, gT, gU, gV, W, gW, gX, dS, dT, dU, gY, gZ, I, g0 float64
	var g1, g2, dV, bs, g3, bt, g4, g5, g6, dW, J, dX, bu, bv, g7, K float64
	var bw, g8, L, dY, bx float64
	_, _, _, _, _, _, _, _, _, _, _, _ = e5, fh, fE, fF, fO, fY, f6, f9, gg, gp, gs, gJ
	X = 0
	eL = m.G0
	b = eL - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = X
	dZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d0
	b2 = b + 384
	N = Fn923(m, b+224, l1)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	eN = 0
	eO = m.G0
	aM = eO - 16
	m.G0 = aM
	b3 = *(*int32)(unsafe.Add(a, _consts[7]))
	b4 = b3 + N*24
	gL = *(*float64)(unsafe.Add(a, _consts[107]))
	b5 = base.I32_trunc_sat_f64_u(gL)
	aN = b4 + b5
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if eP != 6 {
		aO = eN
		aP = 65535
		goto J
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	aO = 1
	aP = eQ
J:
	b6 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if b6 == -1 {
		aV = aO
		cf = aP
		cg = b5
		goto K
	}
	aQ = b6
	ab = aO
	ac = aP
L:
	Fn904(m, aM, aQ)
	a = m.M
	eR = 0
	gM = *(*float64)(unsafe.Add(a, _consts[107]))
	b7 = base.I32_trunc_sat_f64_u(gM)
	b8 = b3 + aQ*24 + b7
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+20))
	ca = int32(uint32(b9) >> 16)
	if ca == eR {
		aT = ab
		aU = ac
		goto M
	}
	aR = b9 & 65535
	if aR < ac {
		goto N
	}
	ad = ac
O:
	cb = ad + ab
	aS = aR + ca
	if aS < cb {
		goto P
	}
	cc = aS
Q:
	if ab != 0 {
		goto R
	}
	cd = aS
S:
	aT = cd - ad
	aU = ad
M:
	ce = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	if ce != -1 {
		aQ = ce
		ab = aT
		ac = aU
		goto L
	}
	aV = aT
	cf = aU
	cg = b7
K:
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b2))) = by
	*(*int64)(unsafe.Add(a, uint32(b2)+8)) = by
	if aV != 0 {
		goto T
	}
	ch = 0
U:
	ci = 16
	*(*int32)(unsafe.Add(a, uint32(b4+cg)+20)) = ch | aV<<(uint(ci)%32)
	m.G0 = aM + ci
	aW = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = aW
	*(*int32)(unsafe.Add(a, _consts[109])) = aW
	cj = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(cj<<1)+uint32(_consts[9]))))
	aX = cj * 12
	ae = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[10])))
	eS = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[11])))
	if uint32(eS) <= uint32(ae) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[10]))) = ae + ck
	eT = *(*int32)(unsafe.Add(a, _consts[12]))
	eU = 72
	*(*uint8)(unsafe.Add(a, uint32(eT+int32(uint32(ae)>>4)))) = uint8(eU)
	af = ae
W:
	eW = 0
	cl = *(*int32)(unsafe.Add(a, _consts[7]))
	ag = cl + af
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = eW
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 16
	cm = af + 16
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(ag))) = aW
	base.MemoryFill(m, cl+cm, int32(0), int32(128))
	*(*int64)(unsafe.Add(a, _consts[111])) = 72
	eX = 0
	*(*float64)(unsafe.Add(a, _consts[112])) = base.F64_convert_i32_u(af)
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	co = int32(*(*uint16)(unsafe.Add(a, uint32(cn<<1)+uint32(_consts[9]))))
	aY = cn * 12
	ah = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[10])))
	eY = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[11])))
	if uint32(eY) <= uint32(ah) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[10]))) = ah + co
	eZ = *(*int32)(unsafe.Add(a, _consts[12]))
	e0 = 72
	*(*uint8)(unsafe.Add(a, uint32(eZ+int32(uint32(ah)>>4)))) = uint8(e0)
	ai = ah
Y:
	e2 = 0
	cp = *(*int32)(unsafe.Add(a, _consts[7]))
	aj = cp + ai
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = e2
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = 16
	cq = ai + 16
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = cq
	*(*int32)(unsafe.Add(a, uint32(aj))) = eX
	base.MemoryFill(m, cp+cq, int32(0), int32(128))
	*(*int64)(unsafe.Add(a, _consts[113])) = 72
	e3 = 0
	*(*float64)(unsafe.Add(a, _consts[114])) = base.F64_convert_i32_u(ai)
	Fn916(m, b+384, N, e3)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	cr = b + 384
	e5 = 0
	e6 = *(*int32)(unsafe.Add(a, _consts[108]))
	cs = e6 + 1
	aZ = *(*int32)(unsafe.Add(a, _consts[115]))
	if cs <= aZ {
		goto Z
	}
	if aZ != 0 {
		goto aa
	}
	U = float64(4096)
ab:
	if base.F64_gt(U, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(U, float64(2.147483648e+09)) == 0 {
		goto r
	}
	ct = base.I32_trunc_sat_f64_s(U)
ac:
	r = ct
ad:
	if r < cs {
		r = r << 1
		goto ad
	}
	if uint32(r) < 8193 {
		goto ae
	}
	e8 = Fn2003(m, r, 0)
	a = m.M
	O = e8
j:
	cv = 2147483647
	if uint32(O) < uint32(cv) {
		goto af
	}
	a1 = cv
ag:
	dN = *(*float64)(unsafe.Add(a, _consts[116]))
	if base.F64_eq(dN, float64(0)) != 0 {
		goto s
	}
	fg = 0
	cw = *(*int32)(unsafe.Add(a, _consts[108]))
	if cw == fg {
		goto s
	}
	cx = *(*int32)(unsafe.Add(a, _consts[7]))
	base.MemoryCopy(m, cx+a1, cx+base.I32_trunc_sat_f64_u(dN), cw)
s:
	*(*int64)(unsafe.Add(a, _consts[117])) = 195
	fh = 0
	*(*float64)(unsafe.Add(a, _consts[116])) = base.F64_convert_i32_u(a1)
	*(*int32)(unsafe.Add(a, _consts[115])) = r
Z:
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(cr)+8)) = bz
	*(*int64)(unsafe.Add(a, uint32(cr))) = bz
	cy = 0
	d = *(*int32)(unsafe.Add(a, _consts[7]))
	gN = *(*float64)(unsafe.Add(a, _consts[116]))
	fi = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(gN)+fi))) = uint8(cy)
	fj = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = fj + 1
	bA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bA
	gO = *(*float64)(unsafe.Add(a, _consts[112]))
	cz = base.I32_trunc_sat_f64_u(gO)
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(cz)
	gP = *(*float64)(unsafe.Add(a, _consts[114]))
	cA = base.I32_trunc_sat_f64_u(gP)
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(cA)
	s = d + cA
	cB = *(*int32)(unsafe.Add(a, uint32(s)))
	if cB == cy {
		goto ah
	}
	a2 = d + cz
	t = 0
	al = d
	cC = cB
	bq = float64(0)
ai:
	if base.F64_ne(bq, base.F64_convert_i32_u(t)) != 0 {
		goto aj
	}
	if uint32(cC) <= uint32(t) {
		goto k
	}
	fk = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(fk) <= uint32(t) {
		goto k
	}
	fl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	k = *(*int64)(unsafe.Add(a, uint32(al+fl)))
	if k == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(k) {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k
l:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d5
al:
	H = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto t
	}
	cG = base.I32_trunc_sat_f64_s(H)
am:
	a3 = t + 1
	if t == 2147483646 {
		goto an
	}
	fn = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(fn) <= uint32(a3) {
		goto m
	}
	fo = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(fo) <= uint32(a3) {
		goto m
	}
	fp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	l = *(*int64)(unsafe.Add(a, uint32(al+fp+8)))
	if l == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(l) {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = l
n:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ec
ap:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if fr != 1 {
		goto aq
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.F64_gt(V, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(V, float64(4.294967296e+09)) == 0 {
		goto u
	}
	y = base.I32_trunc_sat_f64_u(V)
ar:
	if 2147483646 < uint32(y) {
		goto v
	}
	if base.F64_ne(V, base.F64_convert_i32_u(y)) != 0 {
		goto v
	}
	br = float64(0)
	fs = *(*int32)(unsafe.Add(a, uint32(a2)))
	if uint32(fs) <= uint32(y) {
		e = br
		goto d
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if uint32(ft) <= uint32(y) {
		e = br
		goto d
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	v = *(*int64)(unsafe.Add(a, uint32(d+fu+y<<3)))
	if v == 0 {
		e = br
		goto d
	}
	if 18444492273895866367 < uint64(v) {
		goto as
	}
	e = base.F64_reinterpret_i64(v)
d:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto w
	}
	cM = base.I32_trunc_sat_f64_s(e)
at:
	gR = *(*float64)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(gR)+cG))) = cM
	cN = t + 2
	dO = base.F64_convert_i32_u(cN)
	cO = *(*int32)(unsafe.Add(a, uint32(s)))
	if base.F64_lt(dO, base.F64_convert_i32_u(cO)) != 0 {
		t = cN
		al = al + 16
		cC = cO
		bq = dO
		goto ai
	}
ah:
	fx = 0
	dP = *(*float64)(unsafe.Add(a, _consts[118]))
	if base.F64_ne(dP, float64(0)) != 0 {
		dR = dP
		goto au
	}
	cP = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(cP<<1)+uint32(_consts[9]))))
	a4 = cP * 12
	z = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[10])))
	fy = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[11])))
	if uint32(fy) <= uint32(z) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[10]))) = z + am
	fz = *(*int32)(unsafe.Add(a, _consts[12]))
	fA = -2
	*(*uint8)(unsafe.Add(a, uint32(fz+int32(uint32(z)>>4)))) = uint8(fA)
	if am == 0 {
		cQ = z
		goto x
	}
	fB = 0
	fC = *(*int32)(unsafe.Add(a, _consts[7]))
	base.MemoryFill(m, fC+z, fB, am)
	a5 = z
aw:
	*(*int64)(unsafe.Add(a, _consts[119])) = 195
	cR = 2147483647
	if uint32(a5) < uint32(cR) {
		goto ax
	}
	cS = cR
ay:
	dQ = base.F64_convert_i32_u(cS)
	*(*float64)(unsafe.Add(a, _consts[118])) = dQ
	dR = dQ
au:
	an = d + base.I32_trunc_sat_f64_u(dR)
	w = 0
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(an))) = w
	fE = 8
	bF = 2
	*(*int64)(unsafe.Add(a, _consts[120])) = bF
	fF = 0
	*(*int64)(unsafe.Add(a, _consts[121])) = w
	*(*int64)(unsafe.Add(a, _consts[122])) = bF
	*(*int64)(unsafe.Add(a, _consts[123])) = w
	Fn918(m, b+384, N)
	a = m.M
	gS = *(*float64)(unsafe.Add(a, uint32(b)+384))
	ao = *(*int32)(unsafe.Add(a, _consts[7]))
	gT = *(*float64)(unsafe.Add(a, _consts[107]))
	h = ao + N*24 + base.I32_trunc_sat_f64_u(gT)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch ap + -1 {
	case 0:
		goto az
	case 1:
		goto aA
	case 2:
		A = 1
		goto c
	default:
	}
	if ap&251 != 0 {
		goto aB
	}
	g = 0
b:
	c8 = b + 384
	fO = 0
	fP = m.G0
	c = fP - 64
	m.G0 = c
	c9 = *(*int32)(unsafe.Add(a, _consts[7]))
	gX = *(*float64)(unsafe.Add(a, _consts[107]))
	da = N
aC:
	dS = float64(0)
	ar = c9 + base.I32_trunc_sat_f64_u(gX) + da*24
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	switch fQ + -4 {
	case 0:
		goto aD
	default:
		I = dS
	case 2, 5:
		goto aE
	case 4:
		goto aF
	}
e:
	*(*int64)(unsafe.Add(a, uint32(c8)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(c8))) = I
	m.G0 = c + 64
	g0 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.F64_ne(g0, float64(0)) != 0 {
		P = 1
		Q = fx
		goto h
	}
	dg = 0
	if base.F64_eq(gS, float64(0)) != 0 {
		goto aG
	}
	P = dg
	Q = 0
h:
	dq = *(*int32)(unsafe.Add(a, _consts[108]))
	dr = dq + 40
	if uint32(dr) < 8193 {
		goto aH
	}
	fW = m.G0
	C = fW - 32
	m.G0 = C
	R = dr
y:
	fX = *(*int32)(unsafe.Add(a, _consts[35]))
	if fX != 0 {
		goto aI
	}
	Fn2005(m)
	a = m.M
	goto y
a:
	return 0
N:
	ad = aR
	goto O
P:
	cc = cb
	goto Q
R:
	cd = cc
	goto S
T:
	ch = cf
	goto U
V:
	eV = Fn2003(m, ck, 72)
	a = m.M
	af = eV
	goto W
X:
	e1 = Fn2003(m, co, 72)
	a = m.M
	ai = e1
	goto Y
r:
	e7 = Fn1990(m, U)
	a = m.M
	ct = e7
	goto ac
aa:
	U = base.F64_convert_i32_s(aZ)
	goto ab
ae:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[67]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(cu<<1)+uint32(_consts[9]))))
	a0 = cu * 12
	x = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[10])))
	e9 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[11])))
	if uint32(e9) <= uint32(x) {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[10]))) = x + ak
	fa = 0
	fb = *(*int32)(unsafe.Add(a, _consts[12]))
	fc = 254
	*(*uint8)(unsafe.Add(a, uint32(fb+int32(uint32(x)>>4)))) = uint8(fc)
	if ak == fa {
		O = x
		goto j
	}
	fd = 0
	fe = *(*int32)(unsafe.Add(a, _consts[7]))
	base.MemoryFill(m, fe+x, fd, ak)
	O = x
	goto j
aJ:
	ff = Fn2003(m, ak, 0)
	a = m.M
	O = ff
	goto j
af:
	a1 = O
	goto ag
k:
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bC
	goto l
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = bq
	bB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bB
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bB
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d3
	Fn656(m, b+320, b+208, b+192)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto al
ak:
	if k&4398046511104 != 0 {
		cD = b + 384
		*(*int64)(unsafe.Add(a, uint32(cD)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto l
t:
	if base.F64_lt(H, float64(0)) != 0 {
		goto aK
	}
	cE = 2147483647
aL:
	if base.F64_ne(H, H) != 0 {
		goto aM
	}
	cF = cE
aN:
	cG = cF
	goto am
aK:
	cE = -2147483648
	goto aL
aM:
	cF = 0
	goto aN
m:
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bE
	goto n
an:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(a3)
	bD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bD
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bD
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d8
	Fn656(m, b+384, b+176, b+160)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ea
	goto ap
ao:
	if l&4398046511104 != 0 {
		cH = b + 384
		*(*int64)(unsafe.Add(a, uint32(cH)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto n
o:
	gQ = *(*float64)(unsafe.Add(a, uint32(b)+384))
	e = gQ
	goto d
aq:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ek
	Fn656(m, b+384, b+144, b+128)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto o
u:
	if base.F64_gt(V, float64(0)) != 0 {
		goto aO
	}
	cI = 0
aP:
	y = cI
	goto ar
aO:
	cI = -1
	goto aP
v:
	ed = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eg
	Fn656(m, b+384, b+112, b+96)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	goto o
as:
	if v&4398046511104 != 0 {
		cJ = b + 384
		*(*int64)(unsafe.Add(a, uint32(cJ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cJ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto o
	}
	e = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto d
w:
	if base.F64_lt(e, float64(0)) != 0 {
		goto aQ
	}
	cK = 2147483647
aR:
	if base.F64_ne(e, e) != 0 {
		goto aS
	}
	cL = cK
aT:
	cM = cL
	goto at
aQ:
	cK = -2147483648
	goto aR
aS:
	cL = 0
	goto aT
x:
	a5 = cQ
	goto aw
av:
	fD = Fn2003(m, am, 0)
	a = m.M
	cQ = fD
	goto x
ax:
	cS = a5
	goto ay
c:
	g = A
	goto b
aA:
	fH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fH != 0 {
		goto aU
	}
	g = 65535
	goto b
az:
	fG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 65535 < fG {
		goto aV
	}
	cT = 1
aW:
	g = cT
	goto b
aV:
	cT = 2
	goto aW
aU:
	gU = *(*float64)(unsafe.Add(a, _consts[124]))
	fI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(ao+base.I32_trunc_sat_f64_u(gU)+fI<<3)))
	if 65535 < fJ {
		goto aX
	}
	cU = 1
aY:
	g = cU
	goto b
aX:
	cU = 2
	goto aY
aB:
	if ap&253 == 5 {
		g = 0
		goto b
	}
	switch ap + -6 {
	case 0, 3:
		goto aZ
	default:
		A = 0
		goto c
	case 2:
		goto a0
	case 4:
	}
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if c4 == c3 {
		A = c3
		goto c
	}
	fM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fN = Fn917(m, fM)
	a = m.M
	c5 = fN * c4
	c6 = 65535
	if c5 < c6 {
		goto a1
	}
	c7 = c6
a2:
	A = c7
	goto c
aZ:
	cY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cY == -1 {
		A = 0
		goto c
	}
	a8 = cY
	cZ = 0
a3:
	fL = Fn917(m, a8)
	a = m.M
	c0 = fL + cZ
	c1 = 65535
	if c0 < c1 {
		goto a4
	}
	a9 = c1
a5:
	gW = *(*float64)(unsafe.Add(a, _consts[107]))
	c2 = *(*int32)(unsafe.Add(a, uint32(ao+a8*24+base.I32_trunc_sat_f64_u(gW))+16))
	if c2 != -1 {
		a8 = c2
		cZ = a9
		goto a3
	}
	A = a9
	goto c
a0:
	cV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cV == -1 {
		goto z
	}
	a6 = cV
	a7 = 65535
a6:
	cW = Fn917(m, a6)
	a = m.M
	if cW < a7 {
		goto a7
	}
	aq = a7
a8:
	gV = *(*float64)(unsafe.Add(a, _consts[107]))
	cX = *(*int32)(unsafe.Add(a, uint32(ao+a6*24+base.I32_trunc_sat_f64_u(gV))+16))
	if cX != -1 {
		a6 = cX
		a7 = aq
		goto a6
	}
	if aq == 65535 {
		goto z
	}
	W = base.F64_convert_i32_s(aq)
a9:
	if base.F64_gt(W, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(W, float64(2.147483648e+09)) == 0 {
		goto A
	}
	g = base.I32_trunc_sat_f64_s(W)
	goto b
z:
	W = float64(0)
	goto a9
a7:
	aq = cW
	goto a8
A:
	fK = Fn1990(m, W)
	a = m.M
	g = fK
	goto b
a4:
	a9 = c0
	goto a5
a1:
	c7 = c5
	goto a2
ba:
	I = dS
	goto e
aE:
	df = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if df != -1 {
		da = df
		goto aC
	}
	goto ba
aF:
	dd = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if dd != -1 {
		goto bb
	}
	I = float64(1)
	goto e
aD:
	fR = *(*int32)(unsafe.Add(a, _consts[125]))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1)))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(fS)
	if fR&4 != 0 {
		goto bc
	}
	dT = float64(0)
bd:
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = dT
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = Y
	el = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = el
	em = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c))) = em
	db = Fn2106(m, c+16, c)
	a = m.M
	if db == 2 {
		goto be
	}
	dc = db
bf:
	I = base.F64_convert_i32_s(dc)
	goto e
bc:
	dT = float64(16)
	goto bd
be:
	dc = 0
	goto bf
bb:
	ba = dd
bg:
	Fn903(m, c+48, ba)
	a = m.M
	dU = float64(0)
	gY = *(*float64)(unsafe.Add(a, uint32(c)+48))
	if base.F64_eq(gY, dU) != 0 {
		I = dU
		goto e
	}
	gZ = *(*float64)(unsafe.Add(a, _consts[107]))
	de = *(*int32)(unsafe.Add(a, uint32(c9+ba*24+base.I32_trunc_sat_f64_u(gZ))+16))
	if de != -1 {
		ba = de
		goto bg
	}
	I = float64(1)
	goto e
aG:
	fT = 0
	g1 = *(*float64)(unsafe.Add(a, _consts[123]))
	if base.F64_ne(g1, float64(0)) != 0 {
		P = dg
		Q = fT
		goto h
	}
	fU = 0
	g2 = *(*float64)(unsafe.Add(a, _consts[118]))
	B = 1
	dh = fU
	di = -1
bh:
	bb = B + -1
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(g2)+int32(uint32(bb)>>3)))))
	dk = int32(uint32(dj)>>(uint(bb&6)%32)) & 1
	if dk != 0 {
		goto bi
	}
	dl = di
bj:
	dm = int32(uint32(dj)>>(uint(B&7)%32)) & 1
	if dm != 0 {
		goto bk
	}
	bc = dl
bl:
	bd = dh + dk + dm
	if B != 255 {
		B = B + 2
		dh = bd
		di = bc
		goto bh
	}
	fV = 0
	dV = *(*float64)(unsafe.Add(a, _consts[121]))
	if bd != 1 {
		goto B
	}
	if base.F64_ne(dV, float64(0)) != 0 {
		goto B
	}
	P = 2
	Q = bc
	goto h
bi:
	dl = bb
	goto bj
bk:
	bc = B
	goto bl
B:
	dn = 3
	if base.F64_ne(dV, float64(0)) != 0 {
		goto bm
	}
	do = 0
bn:
	if bd != 0 {
		goto bo
	}
	dp = do
bp:
	P = dp
	Q = fV
	goto h
bm:
	do = dn
	goto bn
bo:
	dp = dn
	goto bp
i:
	bY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bY
	dt = 65535
	if g < dt {
		goto bq
	}
	bl = dt
br:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_s(bl)
	du = 2147483647
	if uint32(T) < uint32(du) {
		goto bs
	}
	bm = du
bt:
	f = d + bm
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(P)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	bs = float64(0)
	g3 = *(*float64)(unsafe.Add(a, _consts[121]))
	if base.F64_ne(g3, bs) != 0 {
		goto bu
	}
	bt = bs
bv:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bt
	gt = base.I32_trunc_sat_f64_s(bt)
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(gt)
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(Q)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bl)
	gu = 0
	gv = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(gv)
	g4 = *(*float64)(unsafe.Add(a, _consts[118]))
	av = d + base.I32_trunc_sat_f64_u(g4)
	ex = *(*int64)(unsafe.Add(a, uint32(av)))
	ey = *(*int64)(unsafe.Add(a, uint32(av)+8))
	ez = *(*int64)(unsafe.Add(a, uint32(av)+16))
	eA = *(*int64)(unsafe.Add(a, uint32(av)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = eA
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ez
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ey
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ex
	dv = *(*int32)(unsafe.Add(a, _consts[108]))
	if dv == gu {
		goto bw
	}
	g5 = *(*float64)(unsafe.Add(a, _consts[116]))
	base.MemoryCopy(m, f+40, d+base.I32_trunc_sat_f64_u(g5), dv)
bw:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 72
	gw = 0
	g6 = *(*float64)(unsafe.Add(a, _consts[126]))
	dw = base.I32_trunc_sat_f64_u(g6)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(dw)
	i = d + dw
	dx = *(*int32)(unsafe.Add(a, uint32(i)))
	if dx == gw {
		aL = bY
		bx = bs
		goto C
	}
	dW = base.F64_div(base.F64_convert_i32_u(dx), float64(3))
	J = base.F64_add(dW, dW)
	if base.F64_gt(J, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(J, float64(2.147483648e+09)) == 0 {
		goto D
	}
	bn = base.I32_trunc_sat_f64_s(J)
bx:
	aw = 0
	if aw < bn {
		goto by
	}
	ax = aw
bz:
	dA = 4
	if dA < ax {
		goto bA
	}
	ay = dA
bB:
	if 16777217 <= ax {
		goto bC
	}
	az = ay << 3
	dB = az + 16
	if uint32(dB) < 8193 {
		goto bD
	}
	gx = Fn2003(m, dB, 72)
	a = m.M
	u = gx
E:
	dE = 0
	dF = *(*int32)(unsafe.Add(a, _consts[7]))
	aB = dF + u
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = dE
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = ay
	dG = u + 16
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = dG
	*(*int32)(unsafe.Add(a, uint32(aB))) = aw
	if az == dE {
		goto bE
	}
	base.MemoryFill(m, dF+dG, int32(0), az)
bE:
	dX = base.F64_convert_i32_u(u)
	bZ = 72
	dH = *(*int32)(unsafe.Add(a, uint32(i)))
	if dH == 0 {
		aL = bZ
		bx = dX
		goto C
	}
	j = aw
	aC = d
	dI = dH
	bu = float64(0)
bF:
	if j == 2147483647 {
		goto F
	}
	if base.F64_ne(bu, base.F64_convert_i32_u(j)) != 0 {
		goto F
	}
	bv = float64(0)
	aJ = 0
	if uint32(dI) <= uint32(j) {
		K = bv
		o = aJ
		goto f
	}
	gC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(gC) <= uint32(j) {
		K = bv
		o = aJ
		goto f
	}
	gD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = *(*int64)(unsafe.Add(a, uint32(aC+gD)))
	if n == 0 {
		K = bv
		o = aJ
		goto f
	}
	if 18444492273895866367 < uint64(n) {
		goto bG
	}
	K = base.F64_reinterpret_i64(n)
	o = 1
f:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	eF = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eF
	Fn2085(m, b+384, u, b+48)
	a = m.M
	bp = j + 1
	if j == 2147483646 {
		goto bH
	}
	bw = float64(0)
	aK = 0
	gF = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(gF) <= uint32(bp) {
		L = bw
		q = aK
		goto g
	}
	gG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(gG) <= uint32(bp) {
		L = bw
		q = aK
		goto g
	}
	gH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p = *(*int64)(unsafe.Add(a, uint32(aC+gH+8)))
	if p == 0 {
		L = bw
		q = aK
		goto g
	}
	if 18444492273895866367 < uint64(p) {
		goto bI
	}
	L = base.F64_reinterpret_i64(p)
	q = 1
g:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	eK = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = eK
	Fn2085(m, b+384, u, b)
	a = m.M
	dL = j + 3
	dY = base.F64_convert_i32_u(dL)
	dM = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(dY, base.F64_convert_i32_u(dM)) != 0 {
		j = dL
		aC = aC + 24
		dI = dM
		bu = dY
		goto bF
	}
	aL = bZ
	bx = dX
C:
	*(*int64)(unsafe.Add(a, _consts[127])) = aL
	gJ = 0
	*(*float64)(unsafe.Add(a, _consts[128])) = bx
	gK = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[130])) = gK
	m.G0 = b + 400
	return bm
aH:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(dq+47)>>3))+uint32(_consts[67]))))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(ds<<1)+uint32(_consts[9]))))
	bh = ds * 12
	E = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[10])))
	ga = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[11])))
	if uint32(ga) <= uint32(E) {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[10]))) = E + at
	gb = 0
	gc = *(*int32)(unsafe.Add(a, _consts[12]))
	gd = 254
	*(*uint8)(unsafe.Add(a, uint32(gc+int32(uint32(E)>>4)))) = uint8(gd)
	if at == gb {
		T = E
		goto i
	}
	base.MemoryFill(m, d+E, int32(0), at)
	T = E
	goto i
bK:
	T = bg
	goto i
bL:
	f6 = 0
	f7 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(C+16))) = f7
	*(*int32)(unsafe.Add(a, uint32(C))) = R
	er = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = int64(uint64(er) >> 20)
	f8 = *(*int32)(unsafe.Add(a, _consts[70]))
	f9 = Fn1975(m, f8, 33561946, C)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = C + 32
	goto bK
bM:
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[10]))) = D + as
	f2 = *(*int32)(unsafe.Add(a, _consts[12]))
	f3 = -2
	*(*uint8)(unsafe.Add(a, uint32(f2+int32(uint32(D)>>4)))) = uint8(f3)
	if as == 0 {
		bg = D
		goto p
	}
	f4 = 0
	f5 = *(*int32)(unsafe.Add(a, _consts[7]))
	base.MemoryFill(m, f5+D, f4, as)
	bg = D
	goto p
aI:
	fY = 0
	en = *(*int64)(unsafe.Add(a, _consts[71]))
	eo = *(*int64)(unsafe.Add(a, _consts[72]))
	bG = en + eo
	aD = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	ep = *(*int64)(unsafe.Add(a, _consts[74]))
	if ep < 51 {
		aF = aD
		goto bN
	}
	eq = *(*int64)(unsafe.Add(a, _consts[75]))
	bH = eq << 1
	bI = 134217728
	if bH < bI {
		goto bO
	}
	aE = bI
bP:
	if aD < aE {
		goto bQ
	}
	bJ = aD
bR:
	aF = bJ
bN:
	bK = 134217728
	bL = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	if uint64(bL) < uint64(bK) {
		goto bS
	}
	Z = 0
bT:
	bM = 1048576
	if uint64(bM) < uint64(Z) {
		goto bU
	}
	bN = bM
bV:
	if uint64(Z) < uint64(aF) {
		goto bW
	}
	bO = aF
bX:
	if bG < bO {
		goto bY
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn2024(m, bG)
	a = m.M
bY:
	if uint32(R) < 8193 {
		goto bZ
	}
	fZ = Fn2025(m, R, 0)
	a = m.M
	bg = fZ
	goto p
bO:
	aE = bH
	goto bP
bQ:
	bJ = aE
	goto bR
bS:
	Z = int64(uint64(bK-bL) >> 2)
	goto bT
bU:
	bN = Z
	goto bV
bW:
	bO = bN
	goto bX
bZ:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R+7)>>3))+uint32(_consts[67]))))
	f0 = Fn2023(m, be)
	a = m.M
	if f0 == 0 {
		goto bL
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(be<<1)+uint32(_consts[9]))))
	bf = be * 12
	D = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[10])))
	f1 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[11])))
	if uint32(f1) <= uint32(D) {
		R = as
		goto y
	}
	goto bM
bJ:
	ge = m.G0
	F = ge - 32
	m.G0 = F
	S = at
G:
	gf = *(*int32)(unsafe.Add(a, _consts[35]))
	if gf != 0 {
		goto b0
	}
	Fn2005(m)
	a = m.M
	goto G
b1:
	T = bk
	goto i
b2:
	gp = 0
	gq = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(F+16))) = gq
	*(*int32)(unsafe.Add(a, uint32(F))) = S
	ew = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = int64(uint64(ew) >> 20)
	gr = *(*int32)(unsafe.Add(a, _consts[70]))
	gs = Fn1975(m, gr, 33561946, F)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = F + 32
	goto b1
b3:
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[10]))) = G + au
	gk = *(*int32)(unsafe.Add(a, _consts[12]))
	gl = -2
	*(*uint8)(unsafe.Add(a, uint32(gk+int32(uint32(G)>>4)))) = uint8(gl)
	if au == 0 {
		bk = G
		goto q
	}
	gm = 0
	gn = *(*int32)(unsafe.Add(a, _consts[7]))
	base.MemoryFill(m, gn+G, gm, au)
	bk = G
	goto q
b0:
	gg = 0
	es = *(*int64)(unsafe.Add(a, _consts[71]))
	et = *(*int64)(unsafe.Add(a, _consts[72]))
	bP = es + et
	aG = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	eu = *(*int64)(unsafe.Add(a, _consts[74]))
	if eu < 51 {
		aI = aG
		goto b4
	}
	ev = *(*int64)(unsafe.Add(a, _consts[75]))
	bQ = ev << 1
	bR = 134217728
	if bQ < bR {
		goto b5
	}
	aH = bR
b6:
	if aG < aH {
		goto b7
	}
	bS = aG
b8:
	aI = bS
b4:
	bT = 134217728
	bU = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	if uint64(bU) < uint64(bT) {
		goto b9
	}
	aa = 0
ca:
	bV = 1048576
	if uint64(bV) < uint64(aa) {
		goto cb
	}
	bW = bV
cc:
	if uint64(aa) < uint64(aI) {
		goto cd
	}
	bX = aI
ce:
	if bP < bX {
		goto cf
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn2024(m, bP)
	a = m.M
cf:
	if uint32(S) < 8193 {
		goto cg
	}
	gh = Fn2025(m, S, 0)
	a = m.M
	bk = gh
	goto q
b5:
	aH = bQ
	goto b6
b7:
	bS = aH
	goto b8
b9:
	aa = int64(uint64(bT-bU) >> 2)
	goto ca
cb:
	bW = aa
	goto cc
cd:
	bX = bW
	goto ce
cg:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S+7)>>3))+uint32(_consts[67]))))
	gi = Fn2023(m, bi)
	a = m.M
	if gi == 0 {
		goto b2
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(bi<<1)+uint32(_consts[9]))))
	bj = bi * 12
	G = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[10])))
	gj = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[11])))
	if uint32(gj) <= uint32(G) {
		S = au
		goto G
	}
	goto b3
bq:
	bl = g
	goto br
bs:
	bm = T
	goto bt
bu:
	bt = float64(1)
	goto bv
D:
	if base.F64_lt(J, float64(0)) != 0 {
		goto ch
	}
	dy = 2147483647
ci:
	if base.F64_ne(J, J) != 0 {
		goto cj
	}
	dz = dy
ck:
	bn = dz
	goto bx
ch:
	dy = -2147483648
	goto ci
cj:
	dz = 0
	goto ck
by:
	ax = bn
	goto bz
bA:
	ay = ax
	goto bB
bC:
	Fn2070(m, base.I64_extend_i32_u(ay))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az+23)>>3))+uint32(_consts[67]))))
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(dC<<1)+uint32(_consts[9]))))
	bo = dC * 12
	aA = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[10])))
	gy = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[11])))
	if !(uint32(gy) <= uint32(aA)) {
		*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[10]))) = aA + dD
		gz = *(*int32)(unsafe.Add(a, _consts[12]))
		gA = 72
		*(*uint8)(unsafe.Add(a, uint32(gz+int32(uint32(aA)>>4)))) = uint8(gA)
		u = aA
		goto E
	}
	gB = Fn2003(m, dD, 72)
	a = m.M
	u = gB
	goto E
H:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	K = g7
	o = eE
	goto f
F:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = bu
	b0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b0
	eB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b0
	eD = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eD
	Fn656(m, b+384, b+80, b+64)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	goto H
bG:
	if n&4398046511104 != 0 {
		dJ = b + 384
		*(*int64)(unsafe.Add(a, uint32(dJ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(dJ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto H
	}
	K = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	o = int64(uint64(n)>>43) & 255
	goto f
I:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	L = g8
	q = eJ
	goto g
bH:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(bp)
	b1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b1
	eG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b1
	eI = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eI
	Fn656(m, b+384, b+32, b+16)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	goto I
bI:
	if p&4398046511104 != 0 {
		dK = b + 384
		*(*int64)(unsafe.Add(a, uint32(dK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(dK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto I
	}
	L = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	q = int64(uint64(p)>>43) & 255
	goto g
}
func Fn876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, r, G, ax, ay, H, s, c, g, I, az, aA, aB, J, aC, aD int64
	var K, L, aE, aF, aG, aH, aI, aJ, aK, q, aL, aM, N, O, P, Q int64
	var aN, z, h, R, aO, aP, aQ, S, aR, aS, aT, aU, i, t int64
	var aV, b, T, U, aW, aX, aY, V, A, j, W, aZ, n, X, f, B int32
	var a0, Y, o, a1, a2, a3, Z, a4, aa, a5, ab, a6, ac, a7, a8, ad int32
	var ae, af, ag, ah, a9, ai, aj, ak, ba, al, am, an, C, u, bb, bc int32
	var bd, be, v, bf, ao, w, ap, aq, p, bg, bh, bi, ar, bj, as, D int32
	var bk int32
	var bl, bm, bn, at, au, k, d, av, E, F, x, l, aw, y float64
	_, _, _ = a0, a7, a8
	e = 0
	aV = m.G0
	b = aV - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	G = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	bl = *(*float64)(unsafe.Add(a, uint32(l1)))
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	T = Fn2106(m, b+224, b+208)
	a = m.M
	if T != 2 {
		V = T
		goto i
	}
	if G == 2 {
		goto b
	}
	if G&4294967167 != 67 {
		goto b
	}
	U = base.I32_trunc_sat_f64_u(bl)
	if U != 0 {
		goto r
	}
	t = r
	y = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 368
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 72
	bm = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = base.I32_trunc_sat_f64_u(bm)
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(A)
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	W = j + A
	aZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if aZ != 0 {
		goto s
	}
	t = 1
	y = float64(0)
	goto c
i:
	if V == 0 {
		goto b
	}
	t = r
	y = float64(0)
	goto c
r:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[7]))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+U)))
	V = base.B2i32(aY == aW)
	goto i
s:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	n = j + A
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bn = *(*float64)(unsafe.Add(a, uint32(l2)))
	X = base.I32_trunc_sat_f64_u(bn)
	at = *(*float64)(unsafe.Add(a, uint32(l3)))
	au = float64(0)
	f = 0
	c = 1
	k = au
	d = au
	B = W
t:
	a0 = base.B2i32(-1 < f)
	if -1 < f {
		o = f
		goto u
	}
	if base.F64_gt(k, float64(0)) != 0 {
		goto v
	}
	Y = 0
w:
	o = Y
u:
	if 2147483646 < uint32(o) {
		goto j
	}
	if base.F64_ne(k, base.F64_convert_i32_u(o)) != 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(a1) <= uint32(o) {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(a2) <= uint32(o) {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+a3+o<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
e:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aD
y:
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = L
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	aa = Fn2106(m, b+160, b+144)
	a = m.M
	if aa != 2 {
		ab = aa
		goto z
	}
	if base.B2i32(base.I32_wrap_i64(H) != 2)&base.B2i32(H&4294967167 == 67) == 0 {
		goto k
	}
	if X == 0 {
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j+X)))
	ab = base.B2i32(a5 == 0)
z:
	if ab == 0 {
		goto k
	}
A:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 0
B:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	av = *(*float64)(unsafe.Add(a, uint32(b)+256))
	ac = Fn2106(m, b+96, b+80)
	a = m.M
	if ac != 2 {
		ai = ac
		goto l
	}
	a7 = base.B2i32(s&4294967295 == 2)
	if s&4294967295 == 2 {
		goto C
	}
	E = at
D:
	a8 = base.B2i32(base.I32_wrap_i64(q) == 2)
	if base.I32_wrap_i64(q) == 2 {
		goto E
	}
	F = av
F:
	if s&4294967295 == 2 {
		goto G
	}
	N = s
H:
	ad = base.I32_wrap_i64(N)
	if base.I32_wrap_i64(q) == 2 {
		goto I
	}
	O = q
J:
	ae = base.I32_wrap_i64(O)
	if ae&-129 != 67 {
		goto m
	}
	if ad != 1 {
		goto m
	}
	if base.F64_ne(E, float64(0)) != 0 {
		i = c
		l = d
		goto a
	}
	af = base.I32_trunc_sat_f64_u(F)
	if af != 0 {
		ah = af
		goto n
	}
o:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = P
	aN = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aj = Fn2106(m, b+64, b+48)
	a = m.M
	if aj != 2 {
		al = aj
		goto K
	}
	if c&4294967167 != 67 {
		z = c
		x = d
		goto p
	}
	ak = base.I32_trunc_sat_f64_u(d)
	if ak == 0 {
		goto L
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j+ak)))
	al = base.B2i32(ba == 0)
K:
	if al == 0 {
		z = c
		x = d
		goto p
	}
L:
	am = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[9]))))
	C = am * 12
	u = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[10])))
	bb = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[11])))
	if uint32(bb) <= uint32(u) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[10]))) = u + an
	bc = *(*int32)(unsafe.Add(a, _consts[12]))
	bd = 72
	*(*uint8)(unsafe.Add(a, uint32(bc+int32(uint32(u)>>4)))) = uint8(bd)
	v = u
N:
	bf = 0
	ao = *(*int32)(unsafe.Add(a, _consts[7]))
	w = ao + v
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 4
	ap = v + 16
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	base.MemoryFill(m, ao+ap, int32(0), int32(32))
	z = 72
	x = base.F64_convert_i32_u(v)
p:
	if -1 < f {
		p = f
		goto O
	}
	if base.F64_gt(k, float64(0)) != 0 {
		goto P
	}
	aq = 0
Q:
	p = aq
O:
	if 2147483646 < uint32(p) {
		goto q
	}
	if base.F64_ne(k, base.F64_convert_i32_u(p)) != 0 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(bg) <= uint32(p) {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(bh) <= uint32(p) {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h = *(*int64)(unsafe.Add(a, uint32(j+bi+p<<3)))
	if h == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(h) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
g:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aS
S:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn2085(m, b+352, base.I32_trunc_sat_f64_u(x), b)
	a = m.M
	i = z
	l = x
a:
	as = f + 1
	if as < f {
		goto T
	}
	D = as
U:
	aw = base.F64_convert_i32_s(D)
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(aw, base.F64_convert_i32_u(bk)) != 0 {
		f = D
		c = i
		k = aw
		d = l
		B = n
		goto t
	}
	t = i
	y = l
	goto c
v:
	Y = -1
	goto w
d:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = J
	goto e
j:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = k
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	az = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	aB = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	Fn656(m, b+304, b+192, b+176)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto h
	}
	goto y
x:
	if g&4398046511104 != 0 {
		Z = b + 352
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
h:
	return
k:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	Fn1201(m, b+256, b+128, b+112)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto h
	}
	goto B
l:
	if ai == 0 {
		i = c
		l = d
		goto a
	}
	goto o
C:
	E = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(at))
	goto D
E:
	F = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(av))
	goto F
G:
	N = 1
	goto H
n:
	a9 = *(*int32)(unsafe.Add(a, uint32(j+ah)))
	ai = base.B2i32(a9 == 0)
	goto l
m:
	if ae != 1 {
		i = c
		l = d
		goto a
	}
	if ad&-129 != 67 {
		i = c
		l = d
		goto a
	}
	if base.F64_ne(F, float64(0)) != 0 {
		i = c
		l = d
		goto a
	}
	ag = base.I32_trunc_sat_f64_u(E)
	if ag == 0 {
		goto o
	}
	ah = ag
	goto n
I:
	O = 1
	goto J
M:
	be = Fn2003(m, an, 72)
	a = m.M
	v = be
	goto N
P:
	aq = -1
	goto Q
f:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = S
	goto g
q:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = k
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	aO = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	Fn656(m, b+288, b+32, b+16)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto h
	}
	goto S
R:
	if h&4398046511104 != 0 {
		ar = b + 352
		*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
T:
	D = 2147483647
	goto U
}
func Fn886(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, x, N, aL, aM, aN, aO, aP, aQ, aR, aS, aT, O, aU, aV, P int64
	var aW, aX, aY, aZ, Q, R, a0, a1, a2, a3, a4, a5, a6, S, T, a7 int64
	var a8, a9, ba, bb, bc, y, bd, be, bf, z, bg, bh, bi, bj, bk, bl int64
	var U, V, bm, bn, bo, bp, bq, br, bs, bt, A, W, g, X, Y, Z int64
	var aa, bu, bv, ab, bw, ac, bx, by, bz, bA, B, bB, bC, bD, ad, ae int64
	var bE, bF, bG, af, bH, bI, bJ, bK, bL, bM, bN, bO, bP, ag, ah, ai int64
	var bQ, bR, bS, bT int64
	var bU, b, C, bV, aj, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, D int32
	var b6, b7, b8, o, b9, f, ca, ak, cb, cc, al, am, E, p, cd, ce int32
	var cf, cg, h, ch, an, q, ao, ci, F, cj, ck, cl, ap, cm, cn, co int32
	var r, aq, cp, s, t, l, ar, as, n, G, at, au, H, av, aw, ax int32
	var I, cq, ay, cr, cs, ct, cu, cv, J, cw, az, aA, cx, cy int32
	var aB, cz, cA, cB, aC, aD, aE, aF, K, cC, u, aG, v, i, e, cD float64
	var cE, cF, j, L, aH, aI, w, aJ, aK, k, cG, cH, c float64
	d = 0
	bU = m.G0
	b = bU - 720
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
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	C = base.I32_wrap_i64(x)
	if C&-129 == 67 {
		goto h
	}
	if C < 6 {
		goto h
	}
	N = x & 4294967295
	aB = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(N == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aB) == 0) != 0 {
		goto h
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aL&4294967167 != 67 {
		goto v
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aN
w:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aR
	if C != 9 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = aB
	if N != 9 {
		goto c
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aT
	Fn581(m, b+704, b+496)
	a = m.M
	cz = *(*float64)(unsafe.Add(a, uint32(b)+704))
	aj = base.I32_trunc_sat_f64_u(cz)
	if aj == 0 {
		goto x
	}
	bW = *(*int32)(unsafe.Add(a, _consts[7]))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(bW+aj))))
	if bX != 0 {
		goto c
	}
x:
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = O
	aU = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aV
	P = 4674204249582731264
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = O
	Fn579(m, b+688, b+480, b+464)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if bZ != 6 {
		goto c
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(cA) != 67960 {
		goto c
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b))) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	Fn868(m, l0, b+16, b)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
i:
	m.G0 = b + 720
	return
h:
	Fn2001(m, 42, 39904)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aP
	Fn575(m, b+704, b+512)
	a = m.M
	bV = m.ExcPending
	if bV == 0 {
		goto w
	}
a:
	return
c:
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Q
	R = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = R
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Q
	Fn579(m, b+608, b+448, b+432)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if a2&4294967167 != 67 {
		goto y
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a4
z:
	S = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = S
	Fn639(m, b+704, b+400, 103)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.F64_ne(cB, float64(0)) != 0 {
		goto A
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	Fn822(m, l0, b+48, b+32)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto i
y:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a6
	Fn575(m, b+704, b+416)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto z
A:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bc
	Fn639(m, b+704, b+384, 117)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = y
	bd = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bd
	if 1 < uint64(y+-1) {
		goto B
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) != 1 {
		goto j
	}
m:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = 0
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ca != 9 {
		goto n
	}
	cC = *(*float64)(unsafe.Add(a, uint32(l1)))
	ak = f + base.I32_trunc_sat_f64_u(cC)
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+20)))
	if cb != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = 0
C:
	al = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[9]))))
	E = al * 12
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[10])))
	cd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[11])))
	if uint32(cd) <= uint32(p) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[10]))) = p + am
	ce = *(*int32)(unsafe.Add(a, _consts[12]))
	cf = 72
	*(*uint8)(unsafe.Add(a, uint32(ce+int32(uint32(p)>>4)))) = uint8(cf)
	h = p
E:
	ch = 0
	an = *(*int32)(unsafe.Add(a, _consts[7]))
	q = an + h
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ch
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 4
	ao = h + 16
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	base.MemoryFill(m, an+ao, int32(0), int32(32))
d:
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bt
	Fn822(m, b+704, b+288, b+272)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+704))
	A = *(*int64)(unsafe.Add(a, uint32(b)+712))
	W = A & 4294967295
	if W != 7 {
		goto F
	}
	if base.I32_trunc_sat_f64_u(u) == 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = u
o:
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aa
	bu = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bv
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	Fn656(m, b+528, b+256, b+240)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
H:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bw
	ac = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ac
	if ac&4294967167 != 67 {
		goto I
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = by
J:
	B = *(*int64)(unsafe.Add(a, uint32(b)+712))
	aG = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	bB = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bB
	Fn2085(m, b+704, h, b+208)
	a = m.M
	r = f + base.I32_trunc_sat_f64_u(aG)
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if aq != -1 {
		I = aq
		goto p
	}
	v = float64(0)
	cp = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	t = *(*int32)(unsafe.Add(a, uint32(f+(cp-s)+-4)))
	if t < 0 {
		e = v
		goto e
	}
	l = base.I32_wrap_i64(B)
	if 83 <= l {
		goto K
	}
	n = 1
k:
	G = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if -1 < G {
		goto L
	}
	if t < s {
		e = v
		goto e
	}
	i = base.F64_floor(base.F64_div(base.F64_convert_i32_s(t-s), base.F64_convert_i32_u(n)))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto q
	}
	H = base.I32_trunc_sat_f64_s(i)
M:
	if H < 0 {
		e = v
		goto e
	}
	av = H
N:
	e = base.F64_convert_i32_u(av)
e:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto r
	}
	I = base.I32_trunc_sat_f64_s(e)
p:
	if I != 0 {
		goto d
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bD
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cq != 9 {
		goto s
	}
	cD = *(*float64)(unsafe.Add(a, uint32(l1)))
	ay = f + base.I32_trunc_sat_f64_u(cD)
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+20)))
	if cr != 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	cs = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(cs)
O:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bG
	af = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = af
	if base.I32_wrap_i64(af) != 1 {
		goto P
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+576))
	j = cE
Q:
	L = float64(0)
	if base.F64_gt(j, L)|base.F64_lt(j, L) != 1 {
		k = L
		goto f
	}
	if base.F64_eq(base.F64_abs(j), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		w = j
		goto R
	}
	aH = float64(0)
	aI = base.F64_trunc(j)
	if base.F64_eq(aI, aH) != 0 {
		k = aH
		goto f
	}
	w = aI
R:
	aJ = float64(0)
	if base.F64_le(w, aJ) != 0 {
		k = aJ
		goto f
	}
	aK = float64(9.007199254740991e+15)
	if base.F64_gt(w, aK) != 0 {
		k = aK
		goto f
	}
	k = w
f:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = k
	cG = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_ne(cG, float64(0)) != 0 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_add(k, float64(1))
T:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bP
	ag = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ag
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cv != 9 {
		goto b
	}
	cH = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = f + base.I32_trunc_sat_f64_u(cH)
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(J)+20)))
	if cw != 0 {
		goto b
	}
	if ag&4294967295 != 1 {
		goto b
	}
	c = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_ne(c, base.F64_trunc(c)) != 0 {
		goto b
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto b
	}
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		goto b
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto U
	}
	if base.F64_lt(base.F64_div(float64(1), c), float64(0)) != 0 {
		goto b
	}
U:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = base.I32_trunc_sat_f64_s(c)
	goto d
j:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bh
	Fn639(m, b+704, b+352, 118)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bj
	goto m
B:
	if y == 0 {
		goto j
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bf
	D = b + 368
	z = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if z != 1 {
		goto V
	}
	aE = *(*float64)(unsafe.Add(a, uint32(D)))
	aF = float64(0)
	o = base.F64_gt(aE, aF) | base.F64_lt(aE, aF)
l:
	if o != 0 {
		goto m
	}
	goto j
V:
	K = *(*float64)(unsafe.Add(a, uint32(D)))
	if z&-129 == 67 {
		b6 = 0
		b7 = *(*int32)(unsafe.Add(a, _consts[7]))
		b8 = *(*int32)(unsafe.Add(a, uint32(b7+base.I32_trunc_sat_f64_u(K))))
		o = base.B2i32(b8 != b6)
		goto l
	}
	if z == 4 {
		o = base.F64_ne(K, float64(0))
		goto l
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(K) != 0)
	goto l
n:
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = U
	V = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = V
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = U
	bo = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bp
	Fn659(m, b+688, b+336, b+320, b+304)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto C
D:
	cg = Fn2003(m, am, 72)
	a = m.M
	h = cg
	goto E
g:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Y
	goto H
u:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = X
	goto g
G:
	cm = *(*int32)(unsafe.Add(a, uint32(f+h)))
	if cm != 0 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto i
F:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = u
	if W != 72 {
		goto o
	}
	F = f + base.I32_trunc_sat_f64_u(u)
	cj = *(*int32)(unsafe.Add(a, uint32(F)))
	if cj == 0 {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if ck == 0 {
		goto u
	}
	cl = *(*int32)(unsafe.Add(a, uint32(F)+4))
	g = *(*int64)(unsafe.Add(a, uint32(f+cl)))
	if g == 0 {
		goto u
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = g
		goto g
	}
	if g&4398046511104 != 0 {
		ap = b + 688
		*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
W:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(h)
	goto i
I:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bA
	Fn575(m, b+704, b+224)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto J
K:
	if !(85 <= uint32(l)) {
		n = 2
		goto k
	}
	if !(87 <= uint32(l)) {
		n = 4
		goto k
	}
	if l == 90 {
		goto X
	}
	ar = 8
Y:
	if l == 89 {
		goto Z
	}
	as = ar
aa:
	n = as
	goto k
X:
	ar = 4
	goto Y
Z:
	as = 2
	goto aa
q:
	if base.F64_lt(i, float64(0)) != 0 {
		goto ab
	}
	at = 2147483647
ac:
	if base.F64_ne(i, i) != 0 {
		goto ad
	}
	au = at
ae:
	H = au
	goto M
L:
	if G*n+s <= t {
		av = G
		goto N
	}
	e = v
	goto e
ab:
	at = -2147483648
	goto ac
ad:
	au = 0
	goto ae
r:
	if base.F64_lt(e, float64(0)) != 0 {
		goto af
	}
	aw = 2147483647
ag:
	if base.F64_ne(e, e) != 0 {
		goto ah
	}
	ax = aw
ai:
	I = ax
	goto p
af:
	aw = -2147483648
	goto ag
ah:
	ax = 0
	goto ai
s:
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ad
	ae = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ae
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	Fn656(m, b+688, b+192, b+176)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto O
P:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bI
	Fn749(m, b+704, b+160)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+704))
	j = cF
	goto Q
S:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bO
	Fn1101(m, b+688, b+144, b+128, b+112)
	a = m.M
	goto T
b:
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ah
	ai = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ai
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	bS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bT
	Fn659(m, b+688, b+96, b+80, b+64)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto d
t:
	if base.F64_lt(c, float64(0)) != 0 {
		goto aj
	}
	az = 2147483647
ak:
	if base.F64_ne(c, c) != 0 {
		goto al
	}
	aA = az
am:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aA
	goto d
aj:
	az = -2147483648
	goto ak
al:
	aA = 0
	goto am
}
func Fn893(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aB, b, I, J, K, L, v, n, aC, aD, aE, w, e, x, y, aF int32
	var N, O, aG, aH, z, aI, P, Q, aJ, A, aK, R, S, aL, B, aM int32
	var T, U, aN, C, aO, V, W, aP, D, aQ, X, Y, aR, E, aS, Z int32
	var aa, aT, F, aU, ab, ac int32
	var k, aV, ad, l, ae, aW, aX, o, af, aY, aZ, a0, p, ag, a1, a2 int64
	var a3, q, ah, a4, a5, a6, ai, r, a7, a8, a9, aj, s, ba, bb, bc int64
	var ak, t, bd, be, bf, al, u, bg, bh, bi int64
	var j, h, am, an, ao, ap, G, g, aq, bj, ar, as, at, au, av, f float64
	var c, d, i, aw, ax, ay, az, H, aA float64
	_, _, _, _, _, _, _, _ = aG, aH, aJ, aL, aN, aP, aR, aT
	aB = m.G0
	b = aB - 592
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = k
	j = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = base.F64_add(base.F64_floor(base.F64_div(j, float64(3.1556952e+10))), float64(1970))
	am = base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(h, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(h, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(h, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(h, float64(-1901)), float64(100))))), float64(8.64e+07))
	if base.F64_gt(am, j) == 0 {
		goto f
	}
	g = base.F64_add(h, float64(-1))
c:
	I = *(*int32)(unsafe.Add(a, _consts[7]))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	K = 195
	L = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[9]))))
	v = J * 12
	n = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10])))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[11])))
	if uint32(aC) <= uint32(n) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10]))) = n + L
	aD = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(n)>>4)))) = uint8(K)
	w = n
h:
	e = I + w
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 195
	aq = base.F64_convert_i32_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aq
	if base.F64_lt(g, float64(0)) != 0 {
		goto i
	}
	if base.F64_ge(g, float64(10000)) == 0 {
		goto j
	}
i:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aV
	bj = *(*float64)(unsafe.Add(a, uint32(b)+560))
	x = I + base.I32_trunc_sat_f64_u(bj)
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = g
	if base.F64_gt(g, float64(0)) != 0 {
		goto k
	}
	ar = float64(45)
l:
	aF = base.I32_trunc_sat_f64_s(ar)
	*(*uint8)(unsafe.Add(a, uint32(x+y)+4)) = uint8(aF)
	N = -1
	if N < y {
		goto m
	}
	O = N
n:
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_abs(g)
	ad = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ad
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = l
	ae = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	aW = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ad
	aX = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aX
	aG = Fn711(m, b+320, b+304, b+288)
	a = m.M
o:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = 45
	*(*uint8)(unsafe.Add(a, uint32(e+z)+4)) = uint8(aI)
	P = -1
	if P < z {
		goto p
	}
	Q = P
q:
	*(*int32)(unsafe.Add(a, uint32(e))) = Q + 1
	as = float64(0)
	at = float64(1)
	au = float64(400)
	if base.F64_eq(base.F64_sub(g, base.F64_mul(base.F64_floor(base.F64_div(g, au)), au)), as) != 0 {
		f = at
		goto d
	}
	av = float64(100)
	if base.F64_eq(base.F64_sub(g, base.F64_mul(base.F64_floor(base.F64_div(g, av)), av)), float64(0)) != 0 {
		goto r
	}
	if base.F64_eq(base.F64_add(g, base.F64_mul(base.F64_floor(base.F64_mul(g, float64(0.25))), float64(-4))), float64(0)) != 0 {
		f = at
		goto d
	}
r:
	f = float64(0)
d:
	c = base.F64_sub(base.F64_floor(base.F64_div(j, float64(8.64e+07))), base.F64_add(base.F64_floor(base.F64_div(base.F64_add(g, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(g, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(g, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(g, float64(-1901)), float64(100))))))
	if base.F64_lt(c, float64(31)) != 0 {
		d = as
		goto a
	}
	if base.F64_lt(c, base.F64_add(f, float64(59))) == 0 {
		goto s
	}
	d = float64(1)
a:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_add(d, float64(1))
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = p
	ag = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a3
	aJ = Fn711(m, b+272, b+256, b+240)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = 45
	*(*uint8)(unsafe.Add(a, uint32(e+A)+4)) = uint8(aK)
	R = -1
	if R < A {
		goto t
	}
	S = R
u:
	*(*int32)(unsafe.Add(a, uint32(e))) = S + 1
	if base.F64_ne(d, float64(0)) != 0 {
		goto v
	}
	i = base.F64_add(c, float64(1))
b:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = i
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = q
	ah = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a6
	aL = Fn711(m, b+224, b+208, b+192)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	aM = 84
	*(*uint8)(unsafe.Add(a, uint32(e+B)+4)) = uint8(aM)
	T = -1
	if T < B {
		goto w
	}
	U = T
x:
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
	aw = base.F64_floor(base.F64_div(j, float64(3.6e+06)))
	ax = float64(24)
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_sub(aw, base.F64_mul(base.F64_floor(base.F64_div(aw, ax)), ax))
	ai = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ai
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	aN = Fn711(m, b+176, b+160, b+144)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = 58
	*(*uint8)(unsafe.Add(a, uint32(e+C)+4)) = uint8(aO)
	V = -1
	if V < C {
		goto y
	}
	W = V
z:
	*(*int32)(unsafe.Add(a, uint32(e))) = W + 1
	ay = base.F64_floor(base.F64_div(j, float64(60000)))
	az = float64(60)
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_sub(ay, base.F64_mul(base.F64_floor(base.F64_div(ay, az)), az))
	aj = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aj
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	ba = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	aP = Fn711(m, b+128, b+112, b+96)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	aQ = 58
	*(*uint8)(unsafe.Add(a, uint32(e+D)+4)) = uint8(aQ)
	X = -1
	if X < D {
		goto A
	}
	Y = X
B:
	*(*int32)(unsafe.Add(a, uint32(e))) = Y + 1
	H = base.F64_floor(base.F64_div(j, float64(1000)))
	aA = float64(60)
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_sub(H, base.F64_mul(base.F64_floor(base.F64_div(H, aA)), aA))
	ak = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ak
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	bd = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	aR = Fn711(m, b+80, b+64, b+48)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = 46
	*(*uint8)(unsafe.Add(a, uint32(e+E)+4)) = uint8(aS)
	Z = -1
	if Z < E {
		goto C
	}
	aa = Z
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_sub(j, base.F64_mul(H, float64(1000)))
	al = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = al
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	bg = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bi
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	aT = Fn711(m, b+32, b+16, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = aq
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = 90
	*(*uint8)(unsafe.Add(a, uint32(e+F)+4)) = uint8(aU)
	ab = -1
	if ab < F {
		goto E
	}
	ac = ab
F:
	*(*int32)(unsafe.Add(a, uint32(e))) = ac + 1
	m.G0 = b + 592
	return
f:
	an = float64(366)
	ao = float64(400)
	if base.F64_eq(base.F64_sub(h, base.F64_mul(base.F64_floor(base.F64_div(h, ao)), ao)), float64(0)) != 0 {
		G = an
		goto e
	}
	ap = float64(100)
	if base.F64_eq(base.F64_sub(h, base.F64_mul(base.F64_floor(base.F64_div(h, ap)), ap)), float64(0)) != 0 {
		goto G
	}
	if base.F64_eq(base.F64_add(h, base.F64_mul(base.F64_floor(base.F64_mul(h, float64(0.25))), float64(-4))), float64(0)) != 0 {
		G = an
		goto e
	}
G:
	G = float64(365)
e:
	if base.F64_le(base.F64_add(base.F64_mul(G, float64(8.64e+07)), am), j) == 0 {
		g = h
		goto c
	}
	g = base.F64_add(h, float64(1))
	goto c
g:
	aE = Fn2003(m, L, K)
	a = m.M
	w = aE
	goto h
j:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = g
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = o
	af = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	aY = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a0
	aH = Fn711(m, b+368, b+352, b+336)
	a = m.M
	goto o
k:
	ar = float64(43)
	goto l
m:
	O = y
	goto n
p:
	Q = z
	goto q
s:
	if base.F64_lt(c, base.F64_add(f, float64(90))) != 0 {
		d = float64(2)
		goto a
	}
	if base.F64_lt(c, base.F64_add(f, float64(120))) != 0 {
		d = float64(3)
		goto a
	}
	if base.F64_lt(c, base.F64_add(f, float64(151))) != 0 {
		d = float64(4)
		goto a
	}
	if base.F64_lt(c, base.F64_add(f, float64(181))) != 0 {
		d = float64(5)
		goto a
	}
	if base.F64_lt(c, base.F64_add(f, float64(212))) != 0 {
		d = float64(6)
		goto a
	}
	if base.F64_lt(c, base.F64_add(f, float64(243))) != 0 {
		d = float64(7)
		goto a
	}
	if base.F64_lt(c, base.F64_add(f, float64(273))) != 0 {
		d = float64(8)
		goto a
	}
	if base.F64_lt(c, base.F64_add(f, float64(304))) != 0 {
		d = float64(9)
		goto a
	}
	if base.F64_lt(c, base.F64_add(f, float64(334))) != 0 {
		d = float64(10)
		goto a
	}
	d = float64(11)
	goto a
t:
	S = A
	goto u
v:
	if base.F64_ne(d, float64(1)) == 0 {
		i = base.F64_add(c, float64(-30))
		goto b
	}
	if base.F64_ne(d, float64(2)) == 0 {
		i = base.F64_sub(base.F64_add(c, float64(-58)), f)
		goto b
	}
	if base.F64_ne(d, float64(3)) == 0 {
		i = base.F64_sub(base.F64_add(c, float64(-89)), f)
		goto b
	}
	if base.F64_ne(d, float64(4)) == 0 {
		i = base.F64_sub(base.F64_add(c, float64(-119)), f)
		goto b
	}
	if base.F64_ne(d, float64(5)) == 0 {
		i = base.F64_sub(base.F64_add(c, float64(-150)), f)
		goto b
	}
	if base.F64_ne(d, float64(6)) == 0 {
		i = base.F64_sub(base.F64_add(c, float64(-180)), f)
		goto b
	}
	if base.F64_ne(d, float64(7)) == 0 {
		i = base.F64_sub(base.F64_add(c, float64(-211)), f)
		goto b
	}
	if base.F64_ne(d, float64(8)) == 0 {
		i = base.F64_sub(base.F64_add(c, float64(-242)), f)
		goto b
	}
	if base.F64_ne(d, float64(9)) == 0 {
		i = base.F64_sub(base.F64_add(c, float64(-272)), f)
		goto b
	}
	if base.F64_ne(d, float64(10)) == 0 {
		i = base.F64_sub(base.F64_add(c, float64(-303)), f)
		goto b
	}
	i = base.F64_sub(base.F64_add(c, float64(-333)), f)
	goto b
w:
	U = B
	goto x
y:
	W = C
	goto z
A:
	Y = D
	goto B
C:
	aa = E
	goto D
E:
	ac = F
	goto F
}
func Fn937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, av, aw, ax, ay, g, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, N, bo, bp, bq, br, bs, bt int64
	var bu, bv, bw, bx, by, bz, bA, bB, O, p, bC, bD, bE, bF, bG, bH int64
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, q, P, bT, bU, bV int64
	var bW, bX, bY, bZ, Q, R, b0, b1, S, b2, b3, b4, b5, b6, b7, b8 int64
	var b9, ca, cb, cc, cd, T, U, ce, cf int64
	var cg, b, E, V, ch, W, ci, X, cj, ck, r, s, Y, cl, t, u int32
	var j, Z, aa, k, F, ab, ac, G, ad, ae, af, H, cm, cn, co, v int32
	var ag, cp, w, x, l, ah, ai, n, I, aj, ak, J, al, am, an, y int32
	var cq, cr, cs, ao, ap, o, ct, cu, cv, cw, cx, cy, cz, aq, ar, K int32
	var z, cA, cB, cC, cD, A, cE, as, B, at, cF, cG, cH, cI int32
	var cJ, L, cK, C, h, c, cL, D, i, d, cM, e, au, cN float64
	f = 0
	cg = m.G0
	b = cg - 880
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E&-129 == 67 {
		goto b
	}
	if E < 6 {
		goto b
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	V = 0
	if base.B2i32(E != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cJ) != V) == V {
		goto b
	}
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aw
	ax = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ax
	ay = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ay
	Fn579(m, b+864, b+720, b+704)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+864))
	g = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if g == 1 {
		goto e
	}
	if base.I32_wrap_i64(g) != 6 {
		goto s
	}
	W = base.I32_trunc_sat_f64_u(L)
	if W != 67936 {
		X = W
		goto j
	}
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	Fn887(m, l0, b+96, b+80, b+64)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
f:
	m.G0 = b + 880
	return
b:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aM&4294967167 == 67 {
		goto t
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aN&4294967167 != 67 {
		goto u
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aP
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aT
t:
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	cK = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = r + base.I32_trunc_sat_f64_u(cK)
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	if Y != -1 {
		H = Y
		goto k
	}
	C = float64(0)
	cl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	u = *(*int32)(unsafe.Add(a, uint32(r+(cl-t)+-4)))
	if u < 0 {
		c = C
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 83 <= j {
		goto w
	}
	k = 1
g:
	F = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if -1 < F {
		goto x
	}
	if u < t {
		c = C
		goto c
	}
	h = base.F64_floor(base.F64_div(base.F64_convert_i32_s(u-t), base.F64_convert_i32_u(k)))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto l
	}
	G = base.I32_trunc_sat_f64_s(h)
y:
	if G < 0 {
		c = C
		goto c
	}
	ad = G
z:
	c = base.F64_convert_i32_u(ad)
c:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto m
	}
	H = base.I32_trunc_sat_f64_s(c)
k:
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aU&4294967167 != 67 {
		goto A
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aW
B:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l2))) = a0
	cn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cn == 6 {
		goto C
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a1&4294967167 != 67 {
		goto D
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a3
E:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a7
C:
	cL = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = r + base.I32_trunc_sat_f64_u(cL)
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if ag != -1 {
		y = ag
		goto n
	}
	D = float64(0)
	cp = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	x = *(*int32)(unsafe.Add(a, uint32(r+(cp-w)+-4)))
	if x < 0 {
		d = D
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 83 <= l {
		goto F
	}
	n = 1
h:
	I = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if -1 < I {
		goto G
	}
	if x < w {
		d = D
		goto d
	}
	i = base.F64_floor(base.F64_div(base.F64_convert_i32_s(x-w), base.F64_convert_i32_u(n)))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto o
	}
	J = base.I32_trunc_sat_f64_s(i)
H:
	if J < 0 {
		d = D
		goto d
	}
	al = J
I:
	d = base.F64_convert_i32_u(al)
d:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto p
	}
	y = base.I32_trunc_sat_f64_s(d)
n:
	if y != 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = 0
	e = float64(0)
K:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto q
	}
	o = base.I32_trunc_sat_f64_s(e)
L:
	if o != -1 {
		goto M
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bn
	goto f
a:
	return
e:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g
	aF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	Fn1307(m, l0, b+48, b+32, b+16, b)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto f
j:
	if g != 7 {
		goto e
	}
	if X == 0 {
		goto b
	}
	goto e
s:
	if g == 0 {
		goto b
	}
	X = base.I32_trunc_sat_f64_u(L)
	goto j
u:
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aR
	Fn575(m, b+864, b+688)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto v
w:
	if !(85 <= uint32(j)) {
		k = 2
		goto g
	}
	if !(87 <= uint32(j)) {
		k = 4
		goto g
	}
	if j == 90 {
		goto N
	}
	Z = 8
O:
	if j == 89 {
		goto P
	}
	aa = Z
Q:
	k = aa
	goto g
N:
	Z = 4
	goto O
P:
	aa = 2
	goto Q
l:
	if base.F64_lt(h, float64(0)) != 0 {
		goto R
	}
	ab = 2147483647
S:
	if base.F64_ne(h, h) != 0 {
		goto T
	}
	ac = ab
U:
	G = ac
	goto y
x:
	if F*k+t <= u {
		ad = F
		goto z
	}
	c = C
	goto c
R:
	ab = -2147483648
	goto S
T:
	ac = 0
	goto U
m:
	if base.F64_lt(c, float64(0)) != 0 {
		goto V
	}
	ae = 2147483647
W:
	if base.F64_ne(c, c) != 0 {
		goto X
	}
	af = ae
Y:
	H = af
	goto k
V:
	ae = -2147483648
	goto W
X:
	af = 0
	goto Y
A:
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aY
	Fn575(m, b+864, b+672)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto B
D:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a5
	Fn575(m, b+864, b+656)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto E
F:
	if !(85 <= uint32(l)) {
		n = 2
		goto h
	}
	if !(87 <= uint32(l)) {
		n = 4
		goto h
	}
	if l == 90 {
		goto Z
	}
	ah = 8
aa:
	if l == 89 {
		goto ab
	}
	ai = ah
ac:
	n = ai
	goto h
Z:
	ah = 4
	goto aa
ab:
	ai = 2
	goto ac
o:
	if base.F64_lt(i, float64(0)) != 0 {
		goto ad
	}
	aj = 2147483647
ae:
	if base.F64_ne(i, i) != 0 {
		goto af
	}
	ak = aj
ag:
	J = ak
	goto H
G:
	if I*n+w <= x {
		al = I
		goto I
	}
	d = D
	goto d
ad:
	aj = -2147483648
	goto ae
af:
	ak = 0
	goto ag
p:
	if base.F64_lt(d, float64(0)) != 0 {
		goto ah
	}
	am = 2147483647
ai:
	if base.F64_ne(d, d) != 0 {
		goto aj
	}
	an = am
ak:
	y = an
	goto n
ah:
	am = -2147483648
	goto ai
aj:
	an = 0
	goto ak
J:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cq != 195 {
		goto al
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bd
	Fn776(m, b+848, b+592, b+576, b+560)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
am:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bl
	cM = *(*float64)(unsafe.Add(a, uint32(b)+800))
	e = cM
	goto K
al:
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bj
	Fn838(m, b+848, b+640, b+624, b+608)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto am
q:
	if base.F64_lt(e, float64(0)) != 0 {
		goto an
	}
	ao = 2147483647
ao:
	if base.F64_ne(e, e) != 0 {
		goto ap
	}
	ap = ao
aq:
	o = ap
	goto L
an:
	ao = -2147483648
	goto ao
ap:
	ap = 0
	goto aq
M:
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = N
	au = base.F64_convert_i32_s(o)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = au
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ct != 195 {
		goto ar
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bt
	Fn1154(m, b+832, b+496, b+480, b+464)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
as:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = au
	cw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = O
	if cw != 6 {
		goto at
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = p
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bE
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bJ
	Fn1939(m, b+864, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if bK&4294967167 != 67 {
		goto au
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bM
i:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = R
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	Fn896(m, b+784, b+256, b+240)
	a = m.M
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_s(o + y)
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_s(H)
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cG != 195 {
		goto av
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b7
	Fn1154(m, b+832, b+176, b+160, b+144)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
r:
	T = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = U
	ce = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	Fn896(m, l0, b+128, b+112)
	a = m.M
	goto f
ar:
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bz
	Fn1195(m, b+832, b+544, b+528, b+512)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto as
at:
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bQ
	Fn639(m, b+848, b+448, 36)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.F64_ne(cN, float64(0)) != 0 {
		goto aw
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bS
	goto i
au:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bO
	Fn575(m, b+736, b+272)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto i
aw:
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[9]))))
	K = aq * 12
	z = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[10])))
	cA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[11])))
	if uint32(cA) <= uint32(z) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[10]))) = z + ar
	cB = *(*int32)(unsafe.Add(a, _consts[12]))
	cC = 72
	*(*uint8)(unsafe.Add(a, uint32(cB+int32(uint32(z)>>4)))) = uint8(cC)
	A = z
ay:
	cE = 0
	as = *(*int32)(unsafe.Add(a, _consts[7]))
	B = as + A
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cE
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 4
	at = A + 16
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	base.MemoryFill(m, as+at, int32(0), int32(32))
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = q
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(A)
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bV
	bX = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = q
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bZ
	Fn919(m, b+736, b+432, b+416, o, b+400, b+384, b+368)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto i
ax:
	cD = Fn2003(m, ar, 72)
	a = m.M
	A = cD
	goto ay
av:
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cd
	Fn1195(m, b+832, b+224, b+208, b+192)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn984(m *base.Module) int32 {
	b := m.M
	var aN, a, r, aO, s, t, u, p, d, aP, aQ, aR, c, q, v, w int32
	var x, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, y int32
	var z, A, B, C, D, e, be, E, F, G, H, bf, bg, I, J, K int64
	var L, f, bh, bi, N, O, P, Q, g, bj, bk, R, S, T, U, h int64
	var bl, bm, V, W, X, Y, i, bn, bo, Z, aa, ab, ac, j, bp, bq int64
	var ad, ae, af, ag, k, br, bs, ah, ai, aj, ak, l, bt, bu, al, am int64
	var an, ao, n, bv, bw, ap, aq, ar, as, o, bx, by, at, au, av, aw int64
	var bz, bA, ax, ay, az, aA, bB, bC, aB, aC, aD, aE, bD, bE, aF, aG int64
	var bF, bG, bH, bI, aH, aI, bJ, bK, bL, bM, aJ, aK, bN, bO, bP, bQ int64
	var aL, aM, bR, bS, bT, bU int64
	_ = ba
	aN = m.G0
	a = aN - 1744
	m.G0 = a
	r = *(*int32)(unsafe.Add(b, _consts[134]))
	if r != 0 {
		y = r
		goto b
	}
	aO = *(*int32)(unsafe.Add(b, _consts[7]))
	s = int32(*(*uint8)(unsafe.Add(b, _consts[135])))
	t = 7
	u = int32(*(*uint16)(unsafe.Add(b, uint32(s<<1)+uint32(_consts[9]))))
	p = s * 12
	d = *(*int32)(unsafe.Add(b, uint32(p)+uint32(_consts[10])))
	aP = *(*int32)(unsafe.Add(b, uint32(p)+uint32(_consts[11])))
	if uint32(aP) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(p)+uint32(_consts[10]))) = d + u
	aQ = *(*int32)(unsafe.Add(b, _consts[12]))
	*(*uint8)(unsafe.Add(b, uint32(aQ+int32(uint32(d)>>4)))) = uint8(t)
	c = d
d:
	q = aO + c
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
	*(*int32)(unsafe.Add(b, _consts[134])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+1728)) = base.F64_convert_i32_u(c)
	z = 4674750706861735936
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = z
	A = 4679410437140250624
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = A
	B = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = B
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = C
	D = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = D
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = D
	be = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = e
	Fn958(m, a+1664, a+1008, a+992, a+976, a+960, 3)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	E = 4676576995675471872
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = E
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = F
	G = 4679409337628622848
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = G
	H = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = H
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bg
	Fn955(m, a+1664, a+944, a+928, a+912, 10)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	I = 4674752905884991488
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = I
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = J
	K = 4679407138605367296
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = K
	L = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = L
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = f
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bi
	Fn958(m, a+1664, a+896, a+880, a+864, a+848, 3)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	N = 4676341700187127808
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = O
	P = 4679407688361181184
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = P
	Q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = Q
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = g
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bk
	Fn958(m, a+1664, a+832, a+816, a+800, a+784, 3)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	R = 4676343899210383360
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = R
	S = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = S
	T = 4679408787872808960
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = T
	U = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = U
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = h
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bm
	Fn958(m, a+1664, a+768, a+752, a+736, a+720, 3)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	V = 4676346098233638912
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = V
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = W
	X = 4679409887384436736
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = X
	Y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = Y
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = i
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bo
	Fn958(m, a+1664, a+704, a+688, a+672, a+656, 3)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Z = 4676348297256894464
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = Z
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aa
	ab = 4679406039093739520
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = ab
	ac = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ac
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = j
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bq
	Fn958(m, a+1664, a+640, a+624, a+608, a+592, 3)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ad = 4676350496280150016
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = ad
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ae
	af = 4679412636163506176
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = af
	ag = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ag
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = k
	br = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bs
	Fn958(m, a+1664, a+576, a+560, a+544, a+528, 3)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ah = 4676354894326661120
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = ah
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = ai
	aj = 4679410986896064512
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = aj
	ak = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = ak
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = l
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bu
	Fn958(m, a+1664, a+512, a+496, a+480, a+464, 3)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	al = 4676339501163872256
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = al
	am = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = am
	an = 4679408238116995072
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = an
	ao = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = ao
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = n
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bw
	Fn958(m, a+1664, a+448, a+432, a+416, a+400, 3)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ap = 4676352695303405568
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ap
	aq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = aq
	ar = 4679413185919320064
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = ar
	as = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = as
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = o
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = by
	Fn958(m, a+1664, a+384, a+368, a+352, a+336, 3)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	at = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = at
	au = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = au
	av = 4679412086407692288
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = av
	aw = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aw
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bA
	Fn955(m, a+1664, a+320, a+304, a+288, 10)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ax = 4674204249582731264
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ax
	ay = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ay
	az = 4679406588849553408
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = az
	aA = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bC
	Fn955(m, a+1664, a+272, a+256, a+240, 10)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	aB = 4676580294210355200
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = aB
	aC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aC
	aD = 4679411536651878400
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = aD
	aE = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aE
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bE
	Fn955(m, a+1664, a+224, a+208, a+192, 10)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	aF = 4679404389826297856
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = aF
	aG = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aG
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bG
	bH = *(*int64)(unsafe.Add(b, _consts[136]))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bH
	bI = *(*int64)(unsafe.Add(b, _consts[137]))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bI
	Fn955(m, a+1664, a+176, a+160, a+144, 10)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	aH = 4679404939582111744
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = aH
	aI = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bK
	bL = *(*int64)(unsafe.Add(b, _consts[132]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bL
	bM = *(*int64)(unsafe.Add(b, _consts[133]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bM
	Fn955(m, a+1664, a+128, a+112, a+96, 10)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aJ = 4679405489337925632
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = aJ
	aK = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aK
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bO
	bP = *(*int64)(unsafe.Add(b, _consts[138]))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bP
	bQ = *(*int64)(unsafe.Add(b, _consts[139]))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bQ
	Fn955(m, a+1664, a+80, a+64, a+48, 10)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = 4625196817309499392
	a9 = *(*int32)(unsafe.Add(b, _consts[140]))
	if a9 != 0 {
		goto g
	}
	ba = Fn983(m)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
g:
	aL = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = aL
	aM = 4678810103791484928
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = aM
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bU
	*(*int64)(unsafe.Add(b, uint32(a))) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aL
	Fn955(m, a+1664, a+32, a+16, a, 10)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(b, _consts[134]))
	y = bd
b:
	m.G0 = a + 1744
	return y
c:
	aR = Fn2003(m, u, t)
	b = m.M
	c = aR
	goto d
e:
	x = v
	goto f
a:
	return 0
}
func Fn996(m *base.Module) int32 {
	b := m.M
	var aJ, a, k, aK, l, n, o, i, d, aL, aM, aN, c, j, p, q int32
	var r, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, s int32
	var t, u, v, w, x, e, ba, y, z, A, B, f, bb, bc, C, D int64
	var E, F, g, bd, be, G, H, h, bf, bg, bh, bi, I, J, K, L int64
	var bj, bk, N, O, P, Q, bl, bm, R, S, T, U, bn, bo, V, W int64
	var X, Y, bp, bq, Z, aa, ab, ac, br, bs, ad, ae, af, ag, bt, bu int64
	var ah, ai, aj, ak, bv, bw, al, am, an, ao, bx, by, ap, aq, ar, as int64
	var bz, bA, at, au, av, aw, bB, bC, ax, ay, az, aA, bD, bE, aB, aC int64
	var aD, aE, bF, bG, aF, aG, bH, bI, bJ, bK, aH, aI, bL, bM, bN, bO int64
	_ = a6
	aJ = m.G0
	a = aJ - 1568
	m.G0 = a
	k = *(*int32)(unsafe.Add(b, _consts[141]))
	if k != 0 {
		s = k
		goto b
	}
	aK = *(*int32)(unsafe.Add(b, _consts[7]))
	l = int32(*(*uint8)(unsafe.Add(b, _consts[142])))
	n = 7
	o = int32(*(*uint16)(unsafe.Add(b, uint32(l<<1)+uint32(_consts[9]))))
	i = l * 12
	d = *(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[10])))
	aL = *(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[11])))
	if uint32(aL) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[10]))) = d + o
	aM = *(*int32)(unsafe.Add(b, _consts[12]))
	*(*uint8)(unsafe.Add(b, uint32(aM+int32(uint32(d)>>4)))) = uint8(n)
	c = d
d:
	j = aK + c
	*(*int32)(unsafe.Add(b, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(j))) = 281474979332096
	p = c + 16
	q = 2147483647
	if uint32(p) < uint32(q) {
		goto e
	}
	r = q
f:
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = r
	*(*int32)(unsafe.Add(b, _consts[141])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+1552)) = base.F64_convert_i32_u(c)
	t = 4676933237442871296
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = t
	u = 4679436275663503360
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = u
	v = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = v
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = w
	x = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = x
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = x
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = e
	Fn958(m, a+1488, a+912, a+896, a+880, a+864, 3)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	y = 4676623175163838464
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = z
	A = 4679436825419317248
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = B
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = f
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bc
	Fn958(m, a+1488, a+848, a+832, a+816, a+800, 3)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	C = 4644055640749113344
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = D
	E = 4679440123954200576
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = E
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = F
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = g
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = be
	Fn958(m, a+1488, a+784, a+768, a+752, a+736, 3)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	G = 4679435725907689472
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = G
	H = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = H
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = h
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bg
	bh = *(*int64)(unsafe.Add(b, _consts[143]))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bh
	bi = *(*int64)(unsafe.Add(b, _consts[144]))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bi
	Fn958(m, a+1488, a+720, a+704, a+688, a+672, 3)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	I = 4676838679442882560
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = I
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = J
	K = 4679437375175131136
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = K
	L = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = L
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bk
	Fn955(m, a+1488, a+656, a+640, a+624, 10)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	N = 4676834281396371456
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = O
	P = 4679437924930945024
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = P
	Q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = Q
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bm
	Fn955(m, a+1488, a+608, a+592, a+576, 10)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	R = 4676829883349860352
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = R
	S = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = S
	T = 4679438474686758912
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = T
	U = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = U
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bo
	Fn955(m, a+1488, a+560, a+544, a+528, 10)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	V = 4674804582931496960
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = V
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = W
	X = 4679439024442572800
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = X
	Y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = Y
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bq
	Fn955(m, a+1488, a+512, a+496, a+480, 10)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Z = 4676832082373115904
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = Z
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aa
	ab = 4679439574198386688
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ab
	ac = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ac
	br = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bs
	Fn955(m, a+1488, a+464, a+448, a+432, 10)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ad = 4676843077489393664
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ad
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ae
	af = 4679440673710014464
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = af
	ag = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ag
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bu
	Fn955(m, a+1488, a+416, a+400, a+384, 10)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ah = 4676845276512649216
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ah
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ai
	aj = 4679441223465828352
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = aj
	ak = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ak
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bw
	Fn955(m, a+1488, a+368, a+352, a+336, 10)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	al = 4663635743816548352
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = al
	am = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = am
	an = 4679441773221642240
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = an
	ao = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ao
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = by
	Fn955(m, a+1488, a+320, a+304, a+288, 10)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ap = 4676653961489416192
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = ap
	aq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = aq
	ar = 4679442322977456128
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = ar
	as = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = as
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bA
	Fn955(m, a+1488, a+272, a+256, a+240, 10)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	at = 4676935436466126848
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = at
	au = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = au
	av = 4679442872733270016
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = av
	aw = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aw
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bC
	Fn955(m, a+1488, a+224, a+208, a+192, 10)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ax = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = ax
	ay = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ay
	az = 4679443422489083904
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = az
	aA = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aA
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bE
	Fn955(m, a+1488, a+176, a+160, a+144, 10)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	aB = 4676847475535904768
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = aB
	aC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = aC
	aD = 4679443972244897792
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = aD
	aE = 6
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bG
	Fn955(m, a+1488, a+128, a+112, a+96, 10)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	aF = 4679435176151875584
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = aF
	aG = 6
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bI
	bJ = *(*int64)(unsafe.Add(b, _consts[145]))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bJ
	bK = *(*int64)(unsafe.Add(b, _consts[146]))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bK
	Fn955(m, a+1488, a+80, a+64, a+48, 10)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = 4625196817309499392
	a5 = *(*int32)(unsafe.Add(b, _consts[147]))
	if a5 != 0 {
		goto g
	}
	a6 = Fn995(m)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
g:
	aH = 6
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = aH
	aI = 4678816700861251584
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = aI
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bO
	*(*int64)(unsafe.Add(b, uint32(a))) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aH
	Fn955(m, a+1488, a+32, a+16, a, 10)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(b, _consts[141]))
	s = a9
b:
	m.G0 = a + 1568
	return s
c:
	aN = Fn2003(m, o, n)
	b = m.M
	c = aN
	goto d
e:
	r = p
	goto f
a:
	return 0
}
func Fn1284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var co, fu, b, fv, fw, fx, cp, cq, g, o, k, K, L, fy, aq, aN int32
	var cr, fz, fA, fB, aO, fC, fD, cs, ct, aP, fE, fF, aQ, cu, W, aR int32
	var aS, cv, cw, aT, cx, cy, cz, fG, aU, fH, fI, fJ, fK, aV, fL, fM int32
	var cA, cB, aW, fN, fO, aX, cC, X, aY, aZ, cD, cE, ar, a0, fP, fQ int32
	var cF, cG, a1, fR, fS, a2, cH, Y, a3, a4, cI, cJ, as, at, fT, fU int32
	var fV, fW, cK, fX, a5, fY, fZ, Z, B, d, a6, cL, cM, cN, cO, cP int32
	var cQ, cR, a7, a8, au, aa, a9, ba, f0, cS, n, C, e, f, ab, bb int32
	var f1, cT, cU, bc, f2, cV, cW, c, N, ac, f3, O, s, cX, cY, f4 int32
	var f5, f6, bd, f7, f8, cZ, c0, be, f9, ga, bf, c1, ad, bg, bh, c2 int32
	var c3, bi, c4, c5, c6, gb, av, gc, bj, bk, bl, c7, gd, c8, c9, bm int32
	var ge, gf, bn, da, ae, bo, bp, db, dc, gg, gh, bq, br, aw, gi, dd int32
	var de, df, dg, dh, di, ax, gj, gk, gl, gm, gn, x, bs, dj, dk, dl int32
	var dm, dn, ay, do, t, gp, y, dp, dq, dr, ds, bt, q, bu, dt, az int32
	var du, aA, dv, dw, bv, dx, dy, dz, aB, aC, af, gq, P, dA, bw, gr int32
	var bx, dB, dC, z, by, Q, bz, gs, gt, dD, dE, bA, gu, gv, bB, dF int32
	var ag, bC, bD, dG, dH, bE, gw, R, bF, dI, ah, aD, bG, bH, dJ, dK int32
	var dL, gx, dM, gy, dN, dO, aE, dP, dQ, bI, aF, dR, dS, gz, dT, dU int32
	var D, gA, ai, dV, dW, dX, dY, dZ, gB, d0, bJ, gC, bK, d1, S, bL int32
	var aG, bM, gD, gE, d2, d3, bN, gF, gG, bO, d4, aj, bP, bQ, d5, d6 int32
	var bR, gH, bS, d7, d8, d9, aH, bT, gI, gJ, ea, eb, bU, gK, gL, bV int32
	var ec, ak, bW, bX, ed, ee, bY, gM, bZ, gN, gO, ef, eg, b0, gP, gQ int32
	var b1, eh, al, b2, b3, ei, ej, ek, gR, aI, am, aJ, u, r, el, em int32
	var en, gS, gT, h, i, j, gU, gV, b4, b5, b6, b7, eo, ep, E, F int32
	var G, eq, T, an, H, I, er, aK, b8, es, et, gW, eu, ev, ew, gX int32
	var ex, aL, b9, ey, ez, gY, eA, eB, eC, gZ, eD, U, V int32
	var l, g0, ca, eE, eF, eG, eH, g1, g2, g3, cb, eI, eJ, eK, eL, g4 int64
	var cc, eM, eN, eO, eP, g5, g6, g7, cd, eQ, eR, eS, eT, g8, g9, ce int64
	var ao, ha, cf, eU, eV, eW, eX, hb, ap, hc, hd, J, p, v, cg, eY int64
	var eZ, e0, e1, he, hf, hg, e2, e3, ch, e4, A, ci, e5, e6, e7, e8 int64
	var e9, hh, aM, hi, hj, fa, w, hk, cj, fb, fc, fd, fe, hl, ck, ff int64
	var fg, fh, fi, hm, cl, fj, fk, fl, fm, hn, cm, fn, fo, fp, fq, ho int64
	var hp, fr, hq, cn, fs, ft int64
	_, _, _, _ = fw, f1, f2, f3
	co = 0
	fu = m.G0
	b = fu - 320
	m.G0 = b
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if fv != 0 {
		goto T
	}
	fw = Fn1273(m, l0)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if fx == 0 {
		eD = b
		goto U
	}
T:
	cp = b + 32
	cq = cp | 10
	g = l1
	o = l2
	k = 0
	l = 0
	K = co
	L = co
d:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch fy {
	case 0:
		U = b
		V = k
		goto g
	default:
	case 9, 10, 11, 12, 13, 32:
		goto V
	case 37:
		goto W
	}
X:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(fH - fI)
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fJ
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if fK != 37 {
		goto Y
	}
q:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aV == fL {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aV + 1
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	ar = fM
aa:
	if uint32(ar+-9) < 5 {
		goto q
	}
	if ar == 32 {
		goto q
	}
	as = g + 1
	at = ar
r:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if at == fT {
		goto ab
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if g5 < 0 {
		goto ac
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fU + -1
ac:
	if -1 < at {
		U = b
		V = k
		goto g
	}
	if k != 0 {
		U = b
		V = k
		goto g
	}
	eD = b
U:
	U = eD
	V = -1
g:
	m.G0 = U + 320
	return V
h:
	if an == 0 {
		U = b
		V = T
		goto g
	}
	if H == 0 {
		goto s
	}
	fs = *(*int64)(unsafe.Add(a, uint32(H+-8)))
	er = int32(1) << (uint(base.I32_wrap_i64(fs)) % 32)
	aK = H - er
	b8 = int32(int64(base.I32_wrap_i64(int64(uint64(fs)>>5))) + int64(er))
	if 32768 < uint32(b8+4) {
		goto ad
	}
	es = 32 - base.I32_clz(b8+3)
	et = es & 65535 << 2
	gW = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(aK+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(es)&65535)%64))+-4))) = gW
	*(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[148]))) = aK
ae:
	if I == 0 {
		goto t
	}
	ft = *(*int64)(unsafe.Add(a, uint32(I+-8)))
	ex = int32(1) << (uint(base.I32_wrap_i64(ft)) % 32)
	aL = I - ex
	b9 = int32(int64(base.I32_wrap_i64(int64(uint64(ft)>>5))) + int64(ex))
	if 32768 < uint32(b9+4) {
		goto af
	}
	ey = 32 - base.I32_clz(b9+3)
	ez = ey & 65535 << 2
	gY = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(aL+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ey)&65535)%64))+-4))) = gY
	*(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[148]))) = aL
ag:
	U = b
	V = T
	goto g
e:
	if k != 0 {
		goto ah
	}
	eq = -1
ai:
	T = eq
	an = E
	H = F
	I = G
	goto h
u:
	ep = 0
	E = 1
	F = ep
	G = ep
	goto e
v:
	E = n
	F = eo
	G = z
	goto e
aj:
	eo = 0
	goto v
n:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32((a6+-48)&255) <= 9 {
		goto ak
	}
	au = Z
	aa = 0
	a9 = a6
al:
	if a9&255 == 109 {
		goto am
	}
	cS = a9
	n = 0
	C = au
	e = K
	f = L
an:
	ab = C + 1
	switch cS&255 + -65 {
	case 0, 2, 4, 5, 6, 18, 23, 26, 32, 34, 35, 36, 37, 38, 40, 45, 46, 47, 50, 52, 55:
		goto ao
	default:
		E = n
		F = e
		G = f
		goto e
	case 11:
		goto ap
	case 39:
		goto aq
	case 41:
		c = ab
		N = 3
		goto f
	case 43:
		goto ar
	case 51, 57:
		goto as
	}
at:
	cK = aU + -48
	if 9 < uint32(cK) {
		goto w
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if fX != 36 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = o
	if 49 < uint32(aU) {
		goto au
	}
	a5 = o
av:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = a5 + 4
	fY = *(*int32)(unsafe.Add(a, uint32(a5)))
	Z = g + 3
	B = o
	d = fY
	goto n
aw:
	Z = g + 2
	B = o
	d = 0
	goto n
W:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	switch aU + -37 {
	case 0:
		goto X
	default:
		goto at
	case 5:
		goto aw
	}
V:
	aq = g
x:
	aN = aq + 1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if uint32(cr+-9) < 5 {
		aq = aN
		goto x
	}
	if cr == 32 {
		aq = aN
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(fz - fA)
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fB
y:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aO == fC {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aO + 1
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	aT = fD
ay:
	if uint32(aT+-9) < 5 {
		goto y
	}
	if aT == 32 {
		goto y
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g1 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if g1 < 0 {
		cz = cx
		goto az
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cy
	cz = cy
az:
	g2 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	g = aq + 1
	l = g2 + l + base.I64_extend_i32_s(cz-fG)
	goto d
ax:
	g0 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ca = g0 + base.I64_extend_i32_s(cs-ct)
	eE = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eE == 0 {
		goto aA
	}
	if eE <= ca {
		aQ = cs
		cu = ct
		goto aB
	}
aA:
	aP = Fn1274(m, l0)
	a = m.M
	if -1 < aP {
		goto aC
	}
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aQ = fE
	cu = fF
aB:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aQ
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = ca + base.I64_extend_i32_s(cu-aQ)
	cw = -1
aD:
	aT = cw
	goto ay
aC:
	eF = ca + 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eG = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eG == 0 {
		aS = aR
		goto z
	}
	eH = eG - eF
	if base.I64_extend_i32_s(aR-W) <= eH {
		aS = aR
		goto z
	}
	aS = W + base.I32_wrap_i64(eH)
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aS
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = eF + base.I64_extend_i32_s(cv-W)
	if uint32(cv) < uint32(W) {
		goto aE
	}
	*(*uint8)(unsafe.Add(a, uint32(W+-1))) = uint8(aP)
aE:
	cw = aP
	goto aD
Y:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if a0 == fP {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a0 + 1
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	as = g
	at = fQ
	goto r
Z:
	g3 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cb = g3 + base.I64_extend_i32_s(cA-cB)
	eI = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eI == 0 {
		goto aG
	}
	if eI <= cb {
		aX = cA
		cC = cB
		goto aH
	}
aG:
	aW = Fn1274(m, l0)
	a = m.M
	if -1 < aW {
		goto aI
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aX = fN
	cC = fO
aH:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aX
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cb + base.I64_extend_i32_s(cC-aX)
	cE = -1
aJ:
	ar = cE
	goto aa
aI:
	eJ = cb + 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eK = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eK == 0 {
		aZ = aY
		goto A
	}
	eL = eK - eJ
	if base.I64_extend_i32_s(aY-X) <= eL {
		aZ = aY
		goto A
	}
	aZ = X + base.I32_wrap_i64(eL)
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aZ
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = eJ + base.I64_extend_i32_s(cD-X)
	if uint32(cD) < uint32(X) {
		goto aK
	}
	*(*uint8)(unsafe.Add(a, uint32(X+-1))) = uint8(aW)
aK:
	cE = aW
	goto aJ
aF:
	g4 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cc = g4 + base.I64_extend_i32_s(cF-cG)
	eM = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eM == 0 {
		goto aL
	}
	if eM <= cc {
		a2 = cF
		cH = cG
		goto aM
	}
aL:
	a1 = Fn1274(m, l0)
	a = m.M
	if -1 < a1 {
		goto aN
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a2 = fR
	cH = fS
aM:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a2
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cc + base.I64_extend_i32_s(cH-a2)
	cJ = -1
aO:
	as = g
	at = cJ
	goto r
aN:
	eN = cc + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eO = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eO == 0 {
		a4 = a3
		goto B
	}
	eP = eO - eN
	if base.I64_extend_i32_s(a3-Y) <= eP {
		a4 = a3
		goto B
	}
	a4 = Y + base.I32_wrap_i64(eP)
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a4
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = eN + base.I64_extend_i32_s(cI-Y)
	if uint32(cI) < uint32(Y) {
		goto aP
	}
	*(*uint8)(unsafe.Add(a, uint32(Y+-1))) = uint8(a1)
aP:
	cJ = a1
	goto aO
ab:
	g6 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	g = as + 1
	l = g6 + l + base.I64_extend_i32_s(fV-fW)
	goto d
w:
	fZ = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = g + 1
	B = o + 4
	d = fZ
	goto n
au:
	a5 = o + cK<<2 + -4
	goto av
ak:
	cL = Z
	cM = 0
	cN = a6
aQ:
	cO = 10
	cP = 255
	cQ = -48
	cR = cM*cO + cN&cP + cQ
	a7 = cL + 1
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if uint32((a8+cQ)&cP) < uint32(cO) {
		cL = a7
		cM = cR
		cN = a8
		goto aQ
	}
	au = a7
	aa = cR
	a9 = a8
	goto al
am:
	ba = 0
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(au)+1)))
	cS = f0
	n = base.B2i32(d != ba)
	C = au + 1
	e = ba
	f = ba
	goto an
f:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	f3 = base.B2i32(ac&47 == 3)
	if ac&47 == 3 {
		goto aR
	}
	O = N
aS:
	if ac&47 == 3 {
		goto aT
	}
	s = ac
aU:
	switch s + -91 {
	case 0:
		ce = l
		av = aa
		goto C
	default:
	case 8:
		goto aV
	case 19:
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(f4 - f5)
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = f6
D:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bd == f7 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bd + 1
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	bi = f8
aY:
	if uint32(bi+-9) < 5 {
		goto D
	}
	if bi == 32 {
		goto D
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g8 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if g8 < 0 {
		c6 = c4
		goto aZ
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c5
	c6 = c5
aZ:
	g9 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ce = g9 + l + base.I64_extend_i32_s(c6-gb)
	av = aa
C:
	ao = base.I64_extend_i32_s(av)
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = ao
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(gc - bj)
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ao == 0 {
		bl = bk
		goto E
	}
	if base.I64_extend_i32_s(bk-bj) <= ao {
		bl = bk
		goto E
	}
	bl = bj + base.I32_wrap_i64(ao)
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bl
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if c7 == gd {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c7 + 1
a1:
	hb = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if hb < 0 {
		goto a2
	}
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gg + -1
a2:
	switch s + -65 {
	case 0, 4, 5, 6, 32, 36, 37, 38:
		goto a3
	default:
		h = e
		i = f
		j = c
	case 23, 47, 55:
		ax = 16
		goto j
	case 26, 34, 50:
		goto a4
	case 35, 52:
		goto a5
	case 40:
		goto a6
	case 46:
		goto a7
	}
a:
	hq = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	gU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b4 = k + base.B2i32(d != 0)
	cn = hq + ce + base.I64_extend_i32_s(gU-gV)
	b5 = h
	b6 = i
	b7 = j
F:
	g = b7 + 1
	o = B
	k = b4
	l = cn
	K = b5
	L = b6
	goto d
ao:
	c = C
	N = 0
	goto f
ap:
	c = ab
	N = 2
	goto f
as:
	c = ab
	N = 1
	goto f
ar:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	f2 = base.B2i32(bc == 108)
	if bc == 108 {
		goto a8
	}
	cV = ab
a9:
	if bc == 108 {
		goto ba
	}
	cW = 1
bb:
	c = cV
	N = cW
	goto f
aq:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	f1 = base.B2i32(bb == 104)
	if bb == 104 {
		goto bc
	}
	cT = ab
bd:
	if bb == 104 {
		goto be
	}
	cU = -1
bf:
	c = cT
	N = cU
	goto f
bc:
	cT = C + 2
	goto bd
be:
	cU = -2
	goto bf
a8:
	cV = C + 2
	goto a9
ba:
	cW = 3
	goto bb
aR:
	O = 1
	goto aS
aW:
	if d == 0 {
		b4 = k
		cn = l
		b5 = e
		b6 = f
		b7 = c
		goto F
	}
	switch O + 2 {
	case 0:
		goto bg
	case 1:
		goto bh
	case 2, 3:
		goto bi
	default:
		b4 = k
		cn = l
		b5 = e
		b6 = f
		b7 = c
		goto F
	case 5:
		goto bj
	}
aV:
	cX = 1
	if cX < aa {
		goto bk
	}
	cY = cX
bl:
	ce = l
	av = cY
	goto C
aT:
	s = ac | 32
	goto aU
bk:
	cY = aa
	goto bl
bj:
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	g = c + 1
	o = B
	K = e
	L = f
	goto d
bi:
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(l)
	g = c + 1
	o = B
	K = e
	L = f
	goto d
bh:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	g = c + 1
	o = B
	K = e
	L = f
	goto d
bg:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(l)
	g = c + 1
	o = B
	K = e
	L = f
	goto d
aX:
	g7 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cd = g7 + base.I64_extend_i32_s(cZ-c0)
	eQ = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eQ == 0 {
		goto bm
	}
	if eQ <= cd {
		bf = cZ
		c1 = c0
		goto bn
	}
bm:
	be = Fn1274(m, l0)
	a = m.M
	if -1 < be {
		goto bo
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bf = f9
	c1 = ga
bn:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bf
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cd + base.I64_extend_i32_s(c1-bf)
	c3 = -1
bp:
	bi = c3
	goto aY
bo:
	eR = cd + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eS = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eS == 0 {
		bh = bg
		goto G
	}
	eT = eS - eR
	if base.I64_extend_i32_s(bg-ad) <= eT {
		bh = bg
		goto G
	}
	bh = ad + base.I32_wrap_i64(eT)
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bh
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = eR + base.I64_extend_i32_s(c2-ad)
	if uint32(c2) < uint32(ad) {
		goto bq
	}
	*(*uint8)(unsafe.Add(a, uint32(ad+-1))) = uint8(be)
bq:
	c3 = be
	goto bp
a0:
	ha = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cf = ha + base.I64_extend_i32_s(c8-c9)
	eU = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eU == 0 {
		goto br
	}
	if eU <= cf {
		bn = c8
		da = c9
		goto bs
	}
br:
	bm = Fn1274(m, l0)
	a = m.M
	if -1 < bm {
		goto bt
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bn = ge
	da = gf
bs:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bn
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cf + base.I64_extend_i32_s(da-bn)
	dc = -1
bu:
	if dc < 0 {
		E = n
		F = e
		G = f
		goto e
	}
	goto a1
bt:
	eV = cf + 1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eW = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eW == 0 {
		bp = bo
		goto H
	}
	eX = eW - eV
	if base.I64_extend_i32_s(bo-ae) <= eX {
		bp = bo
		goto H
	}
	bp = ae + base.I32_wrap_i64(eX)
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bp
	db = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = eV + base.I64_extend_i32_s(db-ae)
	if uint32(db) < uint32(ae) {
		goto bv
	}
	*(*uint8)(unsafe.Add(a, uint32(ae+-1))) = uint8(bm)
bv:
	dc = bm
	goto bu
o:
	gq = base.B2i32(s != 99)
	if s != 99 {
		goto bw
	}
	P = av + 1
bx:
	if O != 1 {
		goto by
	}
	if n == 0 {
		dB = d
		goto bz
	}
	dA = P << 2
	bw = Fn468(m, dA+16, 4)
	a = m.M
	if bw == 0 {
		goto bA
	}
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = base.I64_extend_i32_u(dA)<<5 | 4
	bx = bw + 16
bB:
	if bx == 0 {
		goto u
	}
	dB = bx
bz:
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 0
	dC = 0
	z = dB
	by = P
bC:
	Q = dC
p:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bz == gs {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bz + 1
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	bE = gt
bE:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(b+32+bE+1))))
	if gw == 0 {
		goto bF
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(bE)
	R = b + 28
	bF = b + 27
	dI = b + 304
	if dI != 0 {
		goto bG
	}
	ah = 33740256
bH:
	aD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bF != 0 {
		goto bI
	}
	if aD != 0 {
		goto k
	}
	D = 0
i:
	if D == -2 {
		goto p
	}
	if D == -1 {
		goto aj
	}
	if z == 0 {
		ai = Q
		goto bJ
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(z+Q<<2))) = gA
	ai = Q + 1
bJ:
	if n == 0 {
		Q = ai
		goto p
	}
	if ai != by {
		Q = ai
		goto p
	}
	dV = 1
	dW = by<<(uint(dV)%32) | dV
	dX = Fn470(m, z, dW<<2)
	a = m.M
	if dX != 0 {
		dC = ai
		z = dX
		by = dW
		goto bC
	}
	E = 1
	F = 0
	G = z
	goto e
I:
	q = dd
	bu = ds
J:
	switch bu {
	case 0:
		goto bK
	default:
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if az == 45 {
		goto bL
	}
	if az == 0 {
		E = n
		F = e
		G = f
		goto e
	}
	if az != 93 {
		aB = q
		aC = az
		goto l
	}
	af = q
	goto o
bM:
	ds = 1
	bt = aw ^ 1
	goto I
a3:
	Fn1279(m, b, l0, O, 0)
	a = m.M
	hd = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if hd == 0-base.I64_extend_i32_s(gl-gm) {
		T = k
		an = n
		H = e
		I = f
		goto h
	}
	if d == 0 {
		h = e
		i = f
		j = c
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+8))
	p = *(*int64)(unsafe.Add(a, uint32(b)))
	switch O {
	case 0:
		goto bN
	case 1:
		goto bO
	case 2:
		goto bP
	default:
		h = e
		i = f
		j = c
		goto a
	}
j:
	ap = Fn1278(m, l0, ax, 0, -1)
	a = m.M
	hc = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if hc == 0-base.I64_extend_i32_s(gj-gk) {
		T = k
		an = n
		H = e
		I = f
		goto h
	}
	if s != 112 {
		goto K
	}
	if d == 0 {
		goto K
	}
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(ap)
	h = e
	i = f
	j = c
	goto a
a6:
	ax = 0
	goto j
a5:
	ax = 10
	goto j
a7:
	ax = 8
	goto j
a4:
	switch s + -99 {
	case 0, 16:
		goto bQ
	default:
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aw = base.B2i32(br == 94)
	base.MemoryFill(m, b+32, aw, int32(257))
	gi = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(gi)
	if br == 94 {
		goto bR
	}
	dd = c + 1
bS:
	if br == 94 {
		goto bT
	}
	de = 1
bU:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(c+de))))
	if df == 45 {
		goto bV
	}
	if df == 93 {
		goto bW
	}
	goto bM
bQ:
	base.MemoryFill(m, b+32, int32(255), int32(257))
	gh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(gh)
	if s != 115 {
		af = c
		goto o
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(cq))) = bq
	*(*uint8)(unsafe.Add(a, uint32(cq)+4)) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(bq)
	af = c
	goto o
bR:
	dd = c + 2
	goto bS
L:
	ds = 0
	bt = di
	goto I
bW:
	dh = aw ^ 1
	*(*uint8)(unsafe.Add(a, uint32(b)+126)) = uint8(dh)
	di = dh
	goto L
bV:
	dg = aw ^ 1
	*(*uint8)(unsafe.Add(a, uint32(b)+78)) = uint8(dg)
	di = dg
	goto L
bT:
	de = 2
	goto bU
K:
	if d == 0 {
		h = e
		i = f
		j = c
		goto a
	}
	switch O + 2 {
	case 0:
		goto bX
	case 1:
		goto bY
	case 2, 3:
		goto bZ
	default:
		h = e
		i = f
		j = c
		goto a
	case 5:
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = ap
	h = e
	i = f
	j = c
	goto a
bZ:
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(ap)
	h = e
	i = f
	j = c
	goto a
bY:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ap)
	h = e
	i = f
	j = c
	goto a
bX:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ap)
	h = e
	i = f
	j = c
	goto a
bP:
	*(*int64)(unsafe.Add(a, uint32(d))) = p
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = J
	h = e
	i = f
	j = c
	goto a
bO:
	gp = m.G0
	y = gp - 32
	m.G0 = y
	A = J & 9223372036854775807
	if uint64(A+-4899634919602388992) <= uint64(A+-4323737117252386816) {
		goto b0
	}
	ci = int64(uint64(p)>>60) | A<<4
	e5 = p & 1152921504606846975
	if uint64(e5) <= 576460752303423488 {
		goto b1
	}
	w = ci + 4611686018427387905
b:
	m.G0 = y + 32
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_reinterpret_i64(w | J&int64(-9223372036854775807-1))
	h = e
	i = f
	j = c
	goto a
bN:
	gn = m.G0
	x = gn - 32
	m.G0 = x
	v = J & 9223372036854775807
	if uint64(v+-4647433340469641216) <= uint64(v+-4575938696385134592) {
		goto b2
	}
	bs = base.I32_wrap_i64(int64(uint64(v) >> 25))
	cg = v & 33554431
	eY = 16777216
	if cg == eY {
		goto b3
	}
	dj = base.B2i32(uint64(eY) < uint64(cg))
b4:
	if dj == 0 {
		goto b5
	}
	t = bs + 1073741825
c:
	m.G0 = x + 32
	*(*float32)(unsafe.Add(a, uint32(d))) = base.F32_reinterpret_i32(t | base.I32_wrap_i64(int64(uint64(J)>>32))&-2147483648)
	h = e
	i = f
	j = c
	goto a
b2:
	eZ = 9223090561878065152
	if v == eZ {
		goto b6
	}
	dl = base.B2i32(uint64(eZ) < uint64(v))
b7:
	if dl != 0 {
		goto b8
	}
	if uint64(v) <= 4647433340469641215 {
		goto b9
	}
	t = 2139095040
	goto c
b5:
	dk = bs + 1073741824
	if p|(cg^16777216) != 0 {
		t = dk
		goto c
	}
	t = dk + bs&1
	goto c
b3:
	dj = base.B2i32(p != 0)
	goto b4
b8:
	t = base.I32_wrap_i64(int64(uint64(v)>>25))&4194303 | 2143289344
	goto c
b6:
	dl = base.B2i32(p != 0)
	goto b7
b9:
	dm = base.I32_wrap_i64(int64(uint64(v) >> 48))
	dn = 16257 - dm
	if !(uint32(dn) <= 112) {
		t = 0
		goto c
	}
	e0 = J&281474976710655 | 281474976710656
	Fn2168(m, x+16, p, e0, (dm+-1)&127)
	a = m.M
	Fn2167(m, x, p, e0, dn)
	a = m.M
	e1 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	ay = base.I32_wrap_i64(int64(uint64(e1) >> 25))
	he = *(*int64)(unsafe.Add(a, uint32(x)))
	hf = *(*int64)(unsafe.Add(a, uint32(x)+16))
	hg = *(*int64)(unsafe.Add(a, uint32(x)+24))
	e2 = 0
	e3 = he | base.I64_extend_i32_u(base.B2i32(hf|hg != e2))
	ch = e1 & 33554431
	e4 = 16777216
	if ch == e4 {
		goto ca
	}
	do = base.B2i32(uint64(ch) < uint64(e4))
cb:
	if do == 0 {
		t = ay + 1
		goto c
	}
	if e3|(ch^16777216) != 0 {
		t = ay
		goto c
	}
	t = ay&1 + ay
	goto c
ca:
	do = base.B2i32(e3 == e2)
	goto cb
b0:
	e7 = 9223090561878065152
	if A == e7 {
		goto cc
	}
	dp = base.B2i32(uint64(e7) < uint64(A))
cd:
	if dp != 0 {
		goto ce
	}
	if uint64(A) <= 4899634919602388991 {
		goto cf
	}
	w = 9218868437227405312
	goto b
b1:
	e6 = ci + 4611686018427387904
	if e5 != 576460752303423488 {
		w = e6
		goto b
	}
	w = e6 + ci&1
	goto b
ce:
	w = (int64(uint64(p)>>60)|A<<4)&2251799813685247 | 9221120237041090560
	goto b
cc:
	dp = base.B2i32(p != 0)
	goto cd
cf:
	dq = base.I32_wrap_i64(int64(uint64(A) >> 48))
	dr = 15361 - dq
	if !(uint32(dr) <= 112) {
		w = 0
		goto b
	}
	e8 = J&281474976710655 | 281474976710656
	Fn2168(m, y+16, p, e8, (dq+-1)&127)
	a = m.M
	Fn2167(m, y, p, e8, dr)
	a = m.M
	e9 = *(*int64)(unsafe.Add(a, uint32(y)))
	hh = *(*int64)(unsafe.Add(a, uint32(y)+8))
	aM = int64(uint64(e9)>>60) | hh<<4
	hi = *(*int64)(unsafe.Add(a, uint32(y)+16))
	hj = *(*int64)(unsafe.Add(a, uint32(y)+24))
	fa = e9&1152921504606846975 | base.I64_extend_i32_u(base.B2i32(hi|hj != 0))
	if !(uint64(fa) < 576460752303423489) {
		w = aM + 1
		goto b
	}
	if fa != 576460752303423488 {
		w = aM
		goto b
	}
	w = aM&1 + aM
	goto b
bK:
	dt = 1
	q = q + dt
	bu = dt
	goto J
l:
	*(*uint8)(unsafe.Add(a, uint32(b+32+aC)+1)) = uint8(bt)
	q = aB
	bu = 0
	goto J
bL:
	du = 45
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if aA == 0 {
		aB = q
		aC = du
		goto l
	}
	if aA == 93 {
		aB = q
		aC = du
		goto l
	}
	dv = q + 1
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(q+-1))))
	if uint32(dw) < uint32(aA) {
		goto cg
	}
	dz = aA
ch:
	aB = dv
	aC = dz
	goto l
cg:
	bv = dw
ci:
	*(*uint8)(unsafe.Add(a, uint32(cp|1+bv))) = uint8(bt)
	dx = bv + 1
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if uint32(dx) < uint32(dy) {
		bv = dx
		goto ci
	}
	dz = dy
	goto ch
bw:
	P = 31
	goto bx
m:
	el = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ho = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if ho < 0 {
		en = el
		goto cj
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = em
	en = em
cj:
	hp = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fr = hp + base.I64_extend_i32_s(en-gS)
	if fr == 0 {
		T = k
		an = n
		H = u
		I = r
		goto h
	}
	if gq|base.B2i32(fr == ao) == 0 {
		T = k
		an = n
		H = u
		I = r
		goto h
	}
	if n == 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
ck:
	if s == 99 {
		h = u
		i = r
		j = af
		goto a
	}
	if r == 0 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(r+am<<2))) = 0
cl:
	if u != 0 {
		goto cm
	}
	h = 0
	i = r
	j = af
	goto a
by:
	if n == 0 {
		goto cn
	}
	bJ = Fn468(m, P+16, 4)
	a = m.M
	if bJ == 0 {
		goto co
	}
	*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = base.I64_extend_i32_u(P)<<5 | 4
	bK = bJ + 16
cp:
	if bK == 0 {
		goto u
	}
	d1 = 0
	S = bK
	bL = P
cq:
	aG = d1
cr:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bM == gD {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bM + 1
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	bR = gE
ct:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(b+32+bR+1))))
	if gH != 0 {
		goto cu
	}
	am = aG
	aJ = S
	u = S
	r = 0
	goto m
bA:
	gr = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = 48
	bx = gr
	goto bB
bF:
	dY = 0
	dZ = b + 304
	if dZ != 0 {
		goto cv
	}
	d0 = 1
cw:
	if d0 != 0 {
		am = Q
		aJ = z
		u = dY
		r = z
		goto m
	}
	eo = dY
	goto v
bD:
	hk = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cj = hk + base.I64_extend_i32_s(dD-dE)
	fb = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fb == 0 {
		goto cx
	}
	if fb <= cj {
		bB = dD
		dF = dE
		goto cy
	}
cx:
	bA = Fn1274(m, l0)
	a = m.M
	if -1 < bA {
		goto cz
	}
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bB = gu
	dF = gv
cy:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bB
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cj + base.I64_extend_i32_s(dF-bB)
	dH = -1
cA:
	bE = dH
	goto bE
cz:
	fc = cj + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fd = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fd == 0 {
		bD = bC
		goto M
	}
	fe = fd - fc
	if base.I64_extend_i32_s(bC-ag) <= fe {
		bD = bC
		goto M
	}
	bD = ag + base.I32_wrap_i64(fe)
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bD
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = fc + base.I64_extend_i32_s(dG-ag)
	if uint32(dG) < uint32(ag) {
		goto cB
	}
	*(*uint8)(unsafe.Add(a, uint32(ag+-1))) = uint8(bA)
cB:
	dH = bA
	goto cA
bG:
	ah = dI
	goto bH
N:
	*(*int32)(unsafe.Add(a, uint32(ah))) = dU
	D = -2
	goto i
O:
	D = dT
	goto i
k:
	gz = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = 25
	*(*int32)(unsafe.Add(a, uint32(ah))) = gz
	dT = -1
	goto O
bI:
	if aD == 0 {
		goto cC
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	dO = int32(uint32(dN) >> 3)
	if 7 < uint32(dO+-16|(aD>>26+dO)) {
		goto k
	}
	aE = 0
	dP = aD
	dQ = dN
	bI = b + 28
cD:
	aF = dQ&255 + -128 | dP<<6
	if aF < 0 {
		goto cE
	}
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(ah))) = dR
	if R == dR {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aF
cF:
	D = 1 - aE
	goto i
cC:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	bH = base.I32_extend8_s(bG)
	if bH < 0 {
		goto cG
	}
	if R == 0 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bG
cH:
	D = base.B2i32(bH != 0)
	goto i
cG:
	dJ = *(*int32)(unsafe.Add(a, _consts[150]))
	if dJ != 0 {
		dL = dJ
		goto cI
	}
	dK = 33740228
	*(*int32)(unsafe.Add(a, _consts[150])) = dK
	dL = dK
cI:
	gx = *(*int32)(unsafe.Add(a, uint32(dL)))
	if gx != 0 {
		goto cJ
	}
	if R == 0 {
		dT = 1
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bH & 57343
	D = 1
	goto i
cJ:
	dM = bG + -194
	if 50 < uint32(dM) {
		goto k
	}
	gy = *(*int32)(unsafe.Add(a, uint32(dM<<2)+uint32(_consts[151])))
	dU = gy
	goto N
cE:
	if aE == 0 {
		dU = aF
		goto N
	}
	dS = int32(*(*int8)(unsafe.Add(a, uint32(bI))))
	if dS < -64 {
		aE = aE + -1
		dP = aF
		dQ = dS
		bI = bI + 1
		goto cD
	}
	goto k
cv:
	gB = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = base.B2i32(gB == 0)
	goto cw
cn:
	if d == 0 {
		goto P
	}
	aH = 0
cK:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bT == gI {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bT + 1
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	bY = gJ
cM:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(b+32+bY+1))))
	if gM != 0 {
		goto cN
	}
	am = aH
	aJ = d
	u = d
	r = 0
	goto m
co:
	gC = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = 48
	bK = gC
	goto cp
cO:
	E = 1
	F = S
	G = 0
	goto e
cP:
	d7 = 1
	d8 = bL<<(uint(d7)%32) | d7
	d9 = Fn470(m, S, d8)
	a = m.M
	if d9 != 0 {
		d1 = bS
		S = d9
		bL = d8
		goto cq
	}
	goto cO
cs:
	hl = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ck = hl + base.I64_extend_i32_s(d2-d3)
	ff = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if ff == 0 {
		goto cQ
	}
	if ff <= ck {
		bO = d2
		d4 = d3
		goto cR
	}
cQ:
	bN = Fn1274(m, l0)
	a = m.M
	if -1 < bN {
		goto cS
	}
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bO = gF
	d4 = gG
cR:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bO
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = ck + base.I64_extend_i32_s(d4-bO)
	d6 = -1
cT:
	bR = d6
	goto ct
cS:
	fg = ck + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fh = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fh == 0 {
		bQ = bP
		goto Q
	}
	fi = fh - fg
	if base.I64_extend_i32_s(bP-aj) <= fi {
		bQ = bP
		goto Q
	}
	bQ = aj + base.I32_wrap_i64(fi)
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bQ
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = fg + base.I64_extend_i32_s(d5-aj)
	if uint32(d5) < uint32(aj) {
		goto cU
	}
	*(*uint8)(unsafe.Add(a, uint32(aj+-1))) = uint8(bN)
cU:
	d6 = bN
	goto cT
cu:
	*(*uint8)(unsafe.Add(a, uint32(S+aG))) = uint8(bR)
	bS = aG + 1
	if bL != bS {
		aG = bS
		goto cr
	}
	goto cP
P:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bZ == gN {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bZ + 1
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	ek = gO
cW:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(b+32+ek+1))))
	if gR != 0 {
		goto P
	}
	aI = 0
	am = aI
	aJ = aI
	u = aI
	r = aI
	goto m
cL:
	hm = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cl = hm + base.I64_extend_i32_s(ea-eb)
	fj = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fj == 0 {
		goto cX
	}
	if fj <= cl {
		bV = ea
		ec = eb
		goto cY
	}
cX:
	bU = Fn1274(m, l0)
	a = m.M
	if -1 < bU {
		goto cZ
	}
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bV = gK
	ec = gL
cY:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bV
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cl + base.I64_extend_i32_s(ec-bV)
	ee = -1
c0:
	bY = ee
	goto cM
cZ:
	fk = cl + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fl = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fl == 0 {
		bX = bW
		goto R
	}
	fm = fl - fk
	if base.I64_extend_i32_s(bW-ak) <= fm {
		bX = bW
		goto R
	}
	bX = ak + base.I32_wrap_i64(fm)
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bX
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = fk + base.I64_extend_i32_s(ed-ak)
	if uint32(ed) < uint32(ak) {
		goto c1
	}
	*(*uint8)(unsafe.Add(a, uint32(ak+-1))) = uint8(bU)
c1:
	ee = bU
	goto c0
cN:
	*(*uint8)(unsafe.Add(a, uint32(d+aH))) = uint8(bY)
	aH = aH + 1
	goto cK
cV:
	hn = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cm = hn + base.I64_extend_i32_s(ef-eg)
	fn = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fn == 0 {
		goto c2
	}
	if fn <= cm {
		b1 = ef
		eh = eg
		goto c3
	}
c2:
	b0 = Fn1274(m, l0)
	a = m.M
	if -1 < b0 {
		goto c4
	}
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b1 = gP
	eh = gQ
c3:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = b1
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cm + base.I64_extend_i32_s(eh-b1)
	ej = -1
c5:
	ek = ej
	goto cW
c4:
	fo = cm + 1
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fp = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fp == 0 {
		b3 = b2
		goto S
	}
	fq = fp - fo
	if base.I64_extend_i32_s(b2-al) <= fq {
		b3 = b2
		goto S
	}
	b3 = al + base.I32_wrap_i64(fq)
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = b3
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = fo + base.I64_extend_i32_s(ei-al)
	if uint32(ei) < uint32(al) {
		goto c6
	}
	*(*uint8)(unsafe.Add(a, uint32(al+-1))) = uint8(b0)
c6:
	ej = b0
	goto c5
cm:
	gT = 0
	*(*uint8)(unsafe.Add(a, uint32(u+am))) = uint8(gT)
	h = u
	i = r
	j = af
	goto a
ah:
	eq = k
	goto ai
s:
	goto ae
ad:
	eu = 16
	ev = 32 - base.I32_clz(int32(uint32(b8+65543)>>(uint(eu)%32))+-1)
	ew = ev & 65535 << 2
	gX = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(aK+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ev)&65535)%64))<<(uint(eu)%32)+-4))) = gX
	*(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[152]))) = aK
	goto s
t:
	goto ag
af:
	eA = 16
	eB = 32 - base.I32_clz(int32(uint32(b9+65543)>>(uint(eA)%32))+-1)
	eC = eB & 65535 << 2
	gZ = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(aL+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(eB)&65535)%64))<<(uint(eA)%32)+-4))) = gZ
	*(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[152]))) = aL
	goto t
}
func Fn1982(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l1)), float64(2.251799813685248e+15))
	return
}
