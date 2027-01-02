package p190

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p189"
	"unsafe"
)

func Fn183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a2, b, a3, a4, a5, a6, a7, aj, a8, a9, ba, ak, bb, bc, bd, al int32
	var be, bf, am, an, H, x, bg, bh, bi, bj, u, ao, bk, y, z, bl int32
	var c, bm, bn, ap, aq, I, A, bo, bp, bq, br, l, ar, bs, B, bt int32
	var C, e, bu, bv, bw, as, bx, by, bz, bA, bB, bC, at, bD, bE, bF int32
	var bG, bH, bI, au, bJ, bK, bL, bM int32
	var d, av, bN, bO, aw, ax, bP, bQ, ay, bR, bS, az, aA, bT, bU, J int64
	var bV, aB, aC, bW, bX, bY, bZ, b0, b1, aD, aE, b2, b3, K, b4, aF int64
	var aG, b5, b6, b7, b8, b9, ca, aH, L, D, cb, cc, cd, ce, cf, cg int64
	var aI, ch, g, ci, N, O, n, aJ, cj, P, h, ck, Q, R, o, S int64
	var aK, cl, p, aL, cm, T, q, U, aM, cn, i, co, V, aN, cp, cq int64
	var E, cr, cs, ct, cu, cv, cw, W, cx, r, cy, X, aO, cz, cA, F int64
	var cB, cC, cD, cE, cF, cG, Y, cH, s, cI, Z, aP, cJ, cK, G, cL int64
	var cM, cN, cO, cP, cQ, aQ, cR, cS, cT, cU, cV, cW, cX int64
	var cY, cZ, aR, j, c0, c1, aS, f, c2, c3, aT, aa, k, t, v, aU float64
	var w, aV, ab, ac, c4, aW, c5, ad, c6, c7, ae, aX, c8, aY, c9, af float64
	var da, db, ag, aZ, dc, a0, dd, ah, de, df, ai, a1 float64
	a2 = m.G0
	b = a2 - 3408
	m.G0 = b
	if 33030144 <= uint32(b+1360) {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a3-(b+1360)) < 131073 {
		goto h
	}
	Fn8678(m, b+1360)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
h:
	d = 0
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
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = d
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	Fn9878(m, b+1344, b+832, b+816)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if base.I32_wrap_i64(aw) != 4 {
		goto p
	}
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ax
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bQ
	ay = 4645040803167600640
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ax
	Fn9070(m, b+1328, 3, b+784, b+768)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	j = cY
q:
	az = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = az
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aA
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aA
	Fn9878(m, b+1200, b+752, b+736)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = J
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bV
	if base.I32_wrap_i64(J) != 4 {
		goto r
	}
	aB = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aB
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aC
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aC
	Fn9070(m, b+1200, 3, b+704, b+688)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bZ
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	f = c0
s:
	aD = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aD
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aE
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aE
	Fn9878(m, b+1200, b+672, b+656)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = K
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = b4
	if base.I32_wrap_i64(K) != 4 {
		goto t
	}
	aF = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aF
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aG
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aG
	Fn9070(m, b+1200, 3, b+624, b+608)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = b8
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	aa = c2
u:
	if base.F64_ne(f, float64(0)) != 0 {
		goto v
	}
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	bf = 3
	am = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[3]))))
	H = am * 12
	x = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[4])))
	bg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[5])))
	if uint32(bg) <= uint32(x) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[4]))) = x + an
	bh = *(*int32)(unsafe.Add(a, _consts[6]))
	bi = 72
	*(*uint8)(unsafe.Add(a, uint32(bh+int32(uint32(x)>>4)))) = uint8(bi)
	u = x
x:
	ao = 0
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
	y = bk + u
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = u + 16
	*(*int32)(unsafe.Add(a, uint32(y))) = ao
	z = be + u
	aH = base.I64_reinterpret_f64(base.F64_mul(aa, float64(255)))
	if 18444492273895866367 < uint64(aH) {
		goto y
	}
	L = aH
z:
	if L == 0 {
		goto A
	}
	D = L
B:
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(z))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(u)
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 72
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bl == 0 {
		goto C
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ce
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 3408
	return
a:
	return
p:
	if aw == 1 {
		aj = b + 1344
		goto D
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bS
	Fn9067(m, b+1200, b+800)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aj = b + 1200
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 1
	cZ = *(*float64)(unsafe.Add(a, uint32(aj)))
	aR = base.F64_div(cZ, float64(360))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = aR
	j = aR
	goto q
r:
	if J == 1 {
		ak = b + 1344
		goto E
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b1
	Fn9067(m, b+1200, b+720)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ak = b + 1200
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 1
	c1 = *(*float64)(unsafe.Add(a, uint32(ak)))
	aS = base.F64_div(c1, float64(100))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = aS
	f = aS
	goto s
t:
	if K == 1 {
		al = b + 1344
		goto F
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ca
	Fn9067(m, b+1200, b+640)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	al = b + 1200
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 1
	c3 = *(*float64)(unsafe.Add(a, uint32(al)))
	aT = base.F64_div(c3, float64(100))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = aT
	aa = aT
	goto u
v:
	c = Fn10115(m, 582792)
	a = m.M
	if base.F64_gt(j, float64(0)) == 0 {
		goto i
	}
	if base.F64_le(j, float64(2.147483647e+09)) == 0 {
		goto i
	}
	if base.F64_eq(j, base.F64_trunc(j)) != 0 {
		t = float64(0)
		goto g
	}
i:
	k = base.F64_mul(base.F64_copysign(base.F64_sub(j, base.F64_trunc(j)), j), float64(6))
	if base.F64_gt(k, float64(0)) == 0 {
		t = k
		goto g
	}
	if base.F64_le(k, float64(2.147483647e+09)) == 0 {
		t = k
		goto g
	}
	if base.F64_eq(k, base.F64_trunc(k)) != 0 {
		v = float64(0)
		aU = k
		goto G
	}
	t = k
g:
	v = base.F64_copysign(base.F64_sub(t, base.F64_trunc(t)), t)
	aU = t
G:
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = aU
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aI
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ch
	Fn9075(m, b+1200, b+592)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	if base.F64_eq(w, float64(0)) != 0 {
		goto H
	}
	aV = float64(1)
	ab = base.F64_sub(aV, v)
	if base.F64_eq(w, aV) != 0 {
		goto I
	}
	if base.F64_eq(w, float64(2)) != 0 {
		goto J
	}
	if base.F64_eq(w, float64(3)) != 0 {
		goto K
	}
	if base.F64_ne(w, float64(4)) != 0 {
		goto L
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = v
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ci
	Fn10112(m, c, 0, b+528)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = g
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	Fn10112(m, c, 1, b+512)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = N
	O = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g
	Fn10112(m, c, 2, b+496)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = O
b:
	bn = 3
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<1)+uint32(_consts[3]))))
	I = ap * 12
	A = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4])))
	bo = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[5])))
	if uint32(bo) <= uint32(A) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4]))) = A + aq
	bp = *(*int32)(unsafe.Add(a, _consts[6]))
	bq = 72
	*(*uint8)(unsafe.Add(a, uint32(bp+int32(uint32(A)>>4)))) = uint8(bq)
	l = A
N:
	ar = 0
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	B = bs + l
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l + 16
	*(*int32)(unsafe.Add(a, uint32(B))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = f
	ac = base.F64_mul(base.F64_sub(float64(1), f), aa)
	bt = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	e = C + c
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if bu == bt {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bv == 0 {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = *(*int64)(unsafe.Add(a, uint32(C+bw)))
	if i == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(i) {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = i
	ae = base.F64_reinterpret_i64(i)
j:
	aX = base.F64_mul(f, ae)
P:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_mul(base.F64_add(ac, aX), float64(255))
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	cx = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cx
	Fn10112(m, l, 0, b+224)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = f
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(bA) < 2 {
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(bB) < 2 {
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = *(*int64)(unsafe.Add(a, uint32(C+bC)+8))
	if r == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(r) {
		goto Q
	}
	ag = base.F64_reinterpret_i64(r)
k:
	aZ = base.F64_mul(f, ag)
R:
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_mul(base.F64_add(ac, aZ), float64(255))
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	cH = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cH
	Fn10112(m, l, 1, b+144)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = f
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(bG) < 3 {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(bH) < 3 {
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	s = *(*int64)(unsafe.Add(a, uint32(C+bI)+16))
	if s == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(s) {
		goto S
	}
	ai = base.F64_reinterpret_i64(s)
l:
	a1 = base.F64_mul(f, ai)
T:
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_mul(base.F64_add(ac, a1), float64(255))
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cR
	Fn10112(m, l, 2, b+64)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(l)
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bM == 0 {
		goto U
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cV
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto f
w:
	bj = Fn10019(m, an, 72)
	a = m.M
	u = bj
	goto x
y:
	L = 9221120237041090560
	goto z
A:
	D = -2243003720663040
	goto B
C:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cg
	goto f
L:
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = q
	U = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = q
	Fn10112(m, c, 0, b+576)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = U
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = q
	Fn10112(m, c, 1, b+560)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = q
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cn
	Fn10112(m, c, 2, b+544)
	a = m.M
	goto b
K:
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = p
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = p
	Fn10112(m, c, 0, b+480)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cm
	Fn10112(m, c, 1, b+464)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = p
	T = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p
	Fn10112(m, c, 2, b+448)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = T
	goto b
J:
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = o
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	Fn10112(m, c, 0, b+432)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = S
	aK = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	Fn10112(m, c, 1, b+416)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cl
	Fn10112(m, c, 2, b+400)
	a = m.M
	goto b
I:
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = ab
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ck
	Fn10112(m, c, 0, b+384)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = h
	Q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	Fn10112(m, c, 1, b+368)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = Q
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	Fn10112(m, c, 2, b+352)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = R
	goto b
H:
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = n
	aJ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	Fn10112(m, c, 0, b+336)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cj
	Fn10112(m, c, 1, b+320)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = n
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	Fn10112(m, c, 2, b+304)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = P
	goto b
M:
	br = Fn10019(m, aq, 72)
	a = m.M
	l = br
	goto N
m:
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = E
	if base.I32_wrap_i64(E) != 4 {
		goto V
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cu
	Fn9070(m, b+1200, 2, b+256, b+240)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	aX = c6
	goto P
c:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(c)
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aN
	cp = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cp
	Fn9424(m, b+1200, b+288, 0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	E = cq
	ad = c5
	goto m
O:
	if i&4398046511104 == 0 {
		goto W
	}
	as = b + 1200
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(as))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	co = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	V = co
	aW = c4
X:
	if base.I32_wrap_i64(V) != 0 {
		E = V
		ad = aW
		goto m
	}
	goto c
W:
	V = int64(uint64(i)>>43) & 255
	aW = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto X
V:
	if E == 1 {
		ae = ad
		goto j
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cw
	Fn9067(m, b+1200, b+272)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	ae = c7
	goto j
n:
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = F
	if base.I32_wrap_i64(F) != 4 {
		goto Y
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cE
	Fn9070(m, b+1200, 2, b+176, b+160)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	da = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	aZ = da
	goto R
d:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(c)
	aO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	cz = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cz
	Fn9424(m, b+1200, b+208, 1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	F = cA
	af = c9
	goto n
Q:
	if r&4398046511104 == 0 {
		goto Z
	}
	at = b + 1200
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(at))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	X = cy
	aY = c8
aa:
	if base.I32_wrap_i64(X) != 0 {
		F = X
		af = aY
		goto n
	}
	goto d
Z:
	X = int64(uint64(r)>>43) & 255
	aY = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto aa
Y:
	if F == 1 {
		ag = af
		goto k
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cG
	Fn9067(m, b+1200, b+192)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	db = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	ag = db
	goto k
o:
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = G
	if base.I32_wrap_i64(G) != 4 {
		goto ab
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cO
	Fn9070(m, b+1200, 2, b+96, b+80)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	de = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	a1 = de
	goto T
e:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(c)
	aP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cJ
	Fn9424(m, b+1200, b+128, 2)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	dd = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	G = cK
	ah = dd
	goto o
S:
	if s&4398046511104 == 0 {
		goto ac
	}
	au = b + 1200
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	dc = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	Z = cI
	a0 = dc
ad:
	if base.I32_wrap_i64(Z) != 0 {
		G = Z
		ah = a0
		goto o
	}
	goto e
ac:
	Z = int64(uint64(s)>>43) & 255
	a0 = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto ad
ab:
	if G == 1 {
		ai = ah
		goto l
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cQ
	Fn9067(m, b+1200, b+112)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	df = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	ai = df
	goto l
U:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cX
	goto f
}
func Fn1206(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, l, a2, a3, a4, a5, a6, a7, x, a8, a9, ba, bb, bc, bd, be int64
	var bf, K, bg, bh, bi, L, N, bj, bk, O, P, bl, bm, bn, bo, Q int64
	var R, bp, bq, br, bs, S, bt, bu, bv, bw, bx, by, bz, T, d, U int64
	var V, bA, bB, bC, bD, W, bE, bF, bG, bH, bI, X, Y, bJ, bK, bL int64
	var bM, bN, bO, bP, bQ, p, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, b2, Z, aa, b3, b4, b5, b6, b7, b8, ab, b9, ca, cb, cc, cd int64
	var ce, cf, cg, ch, ac, e, ad, ae, ci, cj, ck, cl, af, cm, cn, co int64
	var cp, cq, ag, cr, cs, ct, ah, ai, aj, ak, cu, cv, cw, cx, cy, cz int64
	var q, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, al, am, r int64
	var an, ao, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, ap int64
	var cW, b, aq, ar, cX, cY, as, at, au, cZ, s, c0, c1, c2, y, av int32
	var c3, t, u, c4, c5, c6, aw, z, c7, c8, c9, da, ax, ay, A, az int32
	var db, aA, aB, aC, dc, B, dd, de, C, f, g, df, v, D, dg, dh int32
	var di, aD, aE, aF, dj, dk, aG, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, E, F, dv, dw, dx, dy, aH, aI, G, aJ, dz, aK, aL, aM, dA int32
	var H, dB, dC, dD, I, n, h, dE, w, J, dF, dG, dH, aN, aO, dI int32
	var dJ, dK, aP, aQ, aR, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, i, j, k, o, dX, aS, dY, aT, aU, dZ, d0 int32
	var d1, d2, aV, aW, aX, d3, d4, aY, aZ, a0, a1 float64
	_ = c1
	c = 0
	cW = m.G0
	b = cW - 1168
	m.G0 = b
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
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if aq != 0 {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= cX {
		goto m
	}
	x = -2251799813685248
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
g:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = a9
	Fn9120(m, b+1120, 2)
	a = m.M
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bd
	Fn10157(m, b+1088, b+768, 149184, 4401600)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	y = 0
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	c3 = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	t = Fn10049(m, c3, 72)
	a = m.M
	u = av + t
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t + 16
	*(*int32)(unsafe.Add(a, uint32(u))) = y
	be = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bf
	Fn10109(m, t, y, b+752)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(t)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = K
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bi
	Fn9309(m, b+1136, b+736, b+720)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = L
	N = 4692460952967184384
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = L
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bk
	Fn8736(m, b+1008, b+704, b+688)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	O = 4689173275761180672
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = O
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = P
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bm
	Fn8736(m, b+1008, b+672, b+656)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	aw = 0
	z = Fn10106(m, aw, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av+z))) = aw
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bo
	Fn10157(m, b+1008, b+640, 262352, 4401672)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Q
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bq
	Fn9881(m, b+944, b+624, b+608)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bs
	Fn9115(m, b+1104, b+592)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = S
	da = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if da != 1 {
		C = y
		f = ar
		g = z
		goto o
	}
	ax = ar
	ay = z
p:
	A = l1 + 64
q:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = az
	db = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if db == az {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if bt == 38 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 1
t:
	B = A
u:
	bu = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bv
	dd = *(*int32)(unsafe.Add(a, _consts[7]))
	de = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if de == 1 {
		goto q
	}
	C = dd
	f = ax
	g = ay
o:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bz
	Fn9150(m, b+1072, b+576, b+560, C)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	D = v + base.I32_trunc_sat_f64_u(d2)
	dg = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(dg) < 3 {
		goto v
	}
	dh = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if 2 < uint32(dh) {
		goto w
	}
v:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = T
c:
	V = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if 1 < uint64(V+-1) {
		goto x
	}
	aE = 1
	aV = *(*float64)(unsafe.Add(a, uint32(b)+928))
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) == aE {
		goto h
	}
	i = f
	j = g
	k = aE
b:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = cN
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = k
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(l1)+184)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(l1)+200)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(l1)+208)) = cT
	*(*int32)(unsafe.Add(a, uint32(l1)+220)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+216)) = i
	o = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if o == 0 {
		goto e
	}
	dX = 0
	aS = *(*int32)(unsafe.Add(a, _consts[9]))
	if aS == dX {
		goto e
	}
	if uint32(o) < uint32(aS) {
		goto y
	}
	dY = *(*int32)(unsafe.Add(a, _consts[10]))
	aT = int32(uint32(o) >> 5)
	aU = dY + aT&134217472 + aT&224
	cU = *(*int64)(unsafe.Add(a, uint32(aU)))
	cV = *(*int64)(unsafe.Add(a, uint32(aU)+16))
	if cU&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(o)>>4)))%64))&(cV^-1) == 0 {
		goto e
	}
y:
	dZ = *(*int32)(unsafe.Add(a, _consts[11]))
	d0 = 1
	*(*uint8)(unsafe.Add(a, uint32(dZ+int32(uint32(o)>>9)))) = uint8(d0)
e:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
f:
	m.G0 = b + 1168
	return
i:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cf
	Fn9150(m, b+1008, b+288, b+272, I)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ch
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	J = w + base.I32_trunc_sat_f64_u(d4)
	dF = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(dF) < 3 {
		goto z
	}
	dG = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if 2 < uint32(dG) {
		goto A
	}
z:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ac
d:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if 1 < uint64(ae+-1) {
		goto B
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+864))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) == 1 {
		goto j
	}
	i = n
	j = h
	k = 2
	goto b
C:
	Fn10017(m, 42, 96824)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	G = l1 + 64
D:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = aJ
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if dz == aJ {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if b9 == 38 {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 1
G:
	H = G
H:
	ca = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cb
	dB = *(*int32)(unsafe.Add(a, _consts[7]))
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if dC == 2 {
		goto D
	}
	I = dB
	n = aH
	h = aI
	goto i
l:
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = a7
	at = *(*int32)(unsafe.Add(a, uint32(l1)+220))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	switch aq + -1 {
	case 0:
		ax = au
		ay = at
		goto p
	case 1:
		aH = au
		aI = at
		goto k
	default:
	}
	cZ = m.G0
	s = cZ - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(s))) = 33554836
	c0 = *(*int32)(unsafe.Add(a, _consts[12]))
	c1 = Fn9991(m, c0, 33554854, s)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	l = *(*int64)(unsafe.Add(a, uint32(l1+cY)+168))
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1008)) = l
		goto g
	}
	if l&4398046511104 == 0 {
		x = l
		goto n
	}
	as = b + 1008
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(as))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	goto g
a:
	return
r:
	dc = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = dc
	goto t
s:
	d1 = *(*float64)(unsafe.Add(a, uint32(A)))
	aA = base.I32_trunc_sat_f64_u(d1)
	if aA != 0 {
		goto I
	}
	aB = 2
J:
	*(*int32)(unsafe.Add(a, _consts[7])) = aB
	if aA != 0 {
		goto K
	}
	aC = l1 + 48
L:
	B = aC
	goto u
I:
	aB = 1
	goto J
K:
	aC = A
	goto L
w:
	di = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d = *(*int64)(unsafe.Add(a, uint32(v+di)+16))
	if d == 0 {
		U = 0
		*(*int64)(unsafe.Add(a, uint32(b)+936)) = U
		*(*int64)(unsafe.Add(a, uint32(b)+928)) = U
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		aD = b + 928
		*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
h:
	if C != 2 {
		goto M
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bD
	goto f
x:
	aF = 1
	if V == 0 {
		i = f
		j = g
		k = aF
		goto b
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bB
	dj = Fn10003(m, b+544)
	a = m.M
	if dj == 0 {
		i = f
		j = g
		k = aF
		goto b
	}
	goto h
M:
	aX = base.F64_convert_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aX
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = W
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bG
	Fn9212(m, b+1008, b+528, b+512)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	aG = v + g
	dl = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dl == 0 {
		goto N
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = aX
	dm = 0
	dn = *(*int32)(unsafe.Add(a, _consts[13]))
	do = Fn10113(m, dn+4451, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(do)
	dp = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if dp == dm {
		goto O
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = X
	Fn10157(m, b+1040, b+496, 97256, 4402536)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bO
	Fn9870(m, b+1008, b+480, b+464, b+448)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bQ
P:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	if dt == 0 {
		goto C
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b0
	Fn9166(m, b+1056, b+384, 262352, b+368, 4402608, 1)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
N:
	E = 0
	F = Fn10106(m, E, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v+F))) = E
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b2
	Fn10157(m, b+1008, b+352, 503448, 4402680)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Z
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b4
	Fn9881(m, b+880, b+336, b+320)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b6
	Fn9115(m, b+1008, b+304)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = b8
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ab
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if dy != 2 {
		I = E
		n = f
		h = F
		goto i
	}
	aH = f
	aI = F
	goto k
O:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = p
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	Fn8733(m, b+1008, b+432, b+416, b+400)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bW
	goto P
E:
	dA = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = dA
	goto G
F:
	d3 = *(*float64)(unsafe.Add(a, uint32(G)))
	aK = base.I32_trunc_sat_f64_u(d3)
	if aK != 0 {
		goto Q
	}
	aL = 2
R:
	*(*int32)(unsafe.Add(a, _consts[7])) = aL
	if aK != 0 {
		goto S
	}
	aM = l1 + 48
T:
	H = aM
	goto H
Q:
	aL = 1
	goto R
S:
	aM = G
	goto T
A:
	dH = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e = *(*int64)(unsafe.Add(a, uint32(w+dH)+16))
	if e == 0 {
		ad = 0
		*(*int64)(unsafe.Add(a, uint32(b)+872)) = ad
		*(*int64)(unsafe.Add(a, uint32(b)+864)) = ad
		goto d
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+864)) = e
		goto d
	}
	if e&4398046511104 != 0 {
		aN = b + 864
		*(*int64)(unsafe.Add(a, uint32(aN)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
j:
	if I != 2 {
		goto U
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cl
	goto f
B:
	aO = 2
	if ae == 0 {
		i = n
		j = h
		k = aO
		goto b
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cj
	dI = Fn10003(m, b+256)
	a = m.M
	if dI == 0 {
		i = n
		j = h
		k = aO
		goto b
	}
	goto j
U:
	a0 = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = a0
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = af
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = co
	Fn9212(m, b+1008, b+240, b+224)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = a0
	dK = *(*int32)(unsafe.Add(a, uint32(w+h)))
	if dK == 0 {
		goto V
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cq
	aP = 0
	aQ = Fn10106(m, aP, 2)
	a = m.M
	aR = w + aQ
	*(*int32)(unsafe.Add(a, uint32(aR))) = aP
	a1 = base.F64_convert_i32_u(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = a1
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ag
	cr = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ct
	Fn9212(m, b+1008, b+208, b+192)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = a1
	dM = 0
	dN = *(*int32)(unsafe.Add(a, _consts[13]))
	dO = Fn10113(m, dN+4452, n)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(dO)
	dP = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if dP == dM {
		goto W
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	Fn10157(m, b+1008, b+176, 97256, 4402752)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cx
	Fn9870(m, b+1008, b+160, b+144, b+128)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cz
X:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	if dT == 0 {
		goto Y
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cJ
	Fn9166(m, b+1008, b+64, 503448, b+48, 4402824, 1)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cL
V:
	al = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = am
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = r
	an = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = an
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn8818(m, l0, b+32, b+16, b)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto f
Y:
	Fn10017(m, 42, 96824)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = q
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	Fn8733(m, b+1008, b+112, b+96, b+80)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cF
	goto X
}
func Fn2149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, b, Q, R, j, c, i, x, y, S, T, z, A, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, d, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, B int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, k, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var e, C, D, bf, E, F, bg, bh, bi, bj, bk, bl, G, bm, l, n int64
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, H, I, bx, by, f, bz int64
	var o, bA, bB, bC, bD, bE, bF, bG, bH, g, bI, p, bJ, bK, bL, bM int64
	var bN, bO, bP, bQ, bR, bS, h, bT, q, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg int64
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int64
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int64
	var cN, J, cO, cP, cQ, cR, cS, K, L, N, cT, cU, cV, cW, cX, cY int64
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int64
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int64
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int64
	var dL, dM, dN, dO, dP, O int64
	var dQ, dR, dS, r, s, t, u, v, w, dT float64
	P = m.G0
	b = P - 3024
	m.G0 = b
	if 33030144 <= uint32(b+976) {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Q-(b+976)) < 131073 {
		goto b
	}
	Fn8678(m, b+976)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Fn10114(m, l1, 1)
	a = m.M
	i = j + c
	dQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = dQ
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(C)
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto f
	}
	Fn10056(m, c)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 37
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(x)
	y = j + x
	D = int64(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[14]))))
	dR = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = D
	bf = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bf
	Fn10157(m, b+928, b+816, 127168, 5811864)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = E
	bg = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bl
	Fn9876(m, b+896, b+800, b+784, b+768, b+752)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 37
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(z)
	A = j + z
	G = int64(*(*uint8)(unsafe.Add(a, uint32(A)+2816)))
	dS = *(*float64)(unsafe.Add(a, uint32(A)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = G
	bm = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bm
	Fn10157(m, b+896, b+736, 127168, 5811936)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = l
	bn = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = l
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bs
	Fn9876(m, b+896, b+720, b+704, b+688, b+672)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bu
	Fn10157(m, b+960, b+656, 721928, 5812008)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bw
	Fn10157(m, b+944, b+640, 723760, 5812080)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = I
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = H
	Fn10157(m, b+864, b+624, 444352, 5812152)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = f
	bz = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bz
	if f == 0 {
		goto g
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if f != 7 {
		o = f
		s = r
		goto c
	}
	if base.I32_trunc_sat_f64_u(r) != 0 {
		o = f
		s = r
		goto c
	}
g:
	o = 7
	s = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = s
	Z = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if Z == 0 {
		goto h
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bD
	Fn9166(m, b+912, b+608, 444352, b+592, 5812224, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bH
	Fn10157(m, b+864, b+576, 725136, 5812296)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g
	bI = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bI
	if g == 0 {
		goto i
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if g != 7 {
		p = g
		u = t
		goto d
	}
	if base.I32_trunc_sat_f64_u(t) != 0 {
		p = g
		u = t
		goto d
	}
i:
	p = 7
	u = float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = u
	ac = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if ac == 0 {
		goto j
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bM
	Fn9166(m, b+864, b+560, 729128, b+544, 5812368, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bS
	Fn10157(m, b+864, b+528, 724936, 5812440)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = h
	bT = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bT
	if h == 0 {
		goto k
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if h != 7 {
		q = h
		w = v
		goto e
	}
	if base.I32_trunc_sat_f64_u(v) != 0 {
		q = h
		w = v
		goto e
	}
k:
	q = 7
	w = float64(0)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = w
	af = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if af == 0 {
		goto l
	}
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bX
	Fn9166(m, b+864, b+512, 729096, b+496, 5812512, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b1
	ah = 0
	d = *(*int32)(unsafe.Add(a, _consts[13]))
	ai = Fn10113(m, d+6919, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if aj == ah {
		goto m
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b5
	Fn9166(m, b+864, b+480, 244120, b+464, 5812656, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b9
	al = Fn10113(m, d+6920, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(al)
	am = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if am == 0 {
		goto n
	}
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cd
	Fn9166(m, b+864, b+448, 206696, b+432, 5812800, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ch
	ao = Fn10113(m, d+6921, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if ap == 0 {
		goto o
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cl
	Fn9166(m, b+864, b+416, 729504, b+400, 5812944, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cp
	ar = Fn10113(m, d+6922, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(ar)
	as = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if as == 0 {
		goto p
	}
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ct
	Fn9166(m, b+864, b+384, 451208, b+368, 5813088, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cx
	au = Fn10113(m, d+6923, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(au)
	av = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if av == 0 {
		goto q
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cB
	Fn9166(m, b+864, b+352, 56584, b+336, 5813232, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cF
	ax = Fn10113(m, d+6924, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if ay == 0 {
		goto r
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cJ
	Fn9166(m, b+864, b+320, 56576, b+304, 5813376, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cN
	aA = Fn10113(m, d+6925, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(aA)
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = J
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cO
	B = base.I32_wrap_i64(J)
	if B == 72 {
		goto s
	}
	if B == 0 {
		goto t
	}
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cS
	Fn9166(m, b+880, b+240, 352, b+224, 5813520, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	k = b + 880
u:
	cW = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cZ
	aN = Fn10113(m, d+6926, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(aN)
	aO = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if aO == 0 {
		goto v
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c3
	Fn9166(m, b+864, b+208, 838824, b+192, 5813664, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c7
	aQ = Fn10113(m, d+6927, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(aQ)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if aR == 0 {
		goto w
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = db
	Fn9166(m, b+864, b+176, 724680, b+160, 5813808, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = df
	aT = Fn10113(m, d+6928, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(aT)
	aU = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if aU == 0 {
		goto x
	}
	dg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dj
	Fn9166(m, b+864, b+144, 727144, b+128, 5813952, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dn
	aW = Fn10113(m, d+6929, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if aX == 0 {
		goto y
	}
	do = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dr
	Fn9166(m, b+864, b+112, 729648, b+96, 5814096, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dv
	aZ = Fn10113(m, d+6930, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(aZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if a0 == 0 {
		goto z
	}
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dz
	Fn9166(m, b+864, b+80, 729240, b+64, 5814240, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dD
	a2 = Fn10113(m, d+6931, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(a2)
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if a3 == 0 {
		goto A
	}
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dH
	Fn9166(m, b+864, b+48, 729600, b+32, 5814384, 1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dL
	a5 = Fn10113(m, d+6932, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if a6 == 0 {
		goto B
	}
	dM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b))) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dP
	Fn9166(m, b+864, b+16, 729616, b, 5814528, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 == 0 {
		O = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
		*(*int64)(unsafe.Add(a, uint32(l0))) = O
		m.G0 = b + 3024
		return
	}
a:
	return
t:
	Fn10017(m, 42, 96824)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dT = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dT))
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = K
	L = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = L
	N = 2
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	cT = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = N
	cV = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cV
	Fn9083(m, b+864, b+288, b+272, b+256)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	k = b + 944
	goto u
r:
	Fn10017(m, 42, 96824)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn10017(m, 42, 96824)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn10017(m, 42, 96824)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn10017(m, 42, 96824)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn10017(m, 42, 96824)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn10017(m, 42, 96824)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn10017(m, 42, 96824)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn10017(m, 42, 96824)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 96824)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn10017(m, 42, 96824)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn10017(m, 42, 96824)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn10017(m, 42, 96824)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn10017(m, 42, 96824)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn10017(m, 42, 96824)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn10017(m, 42, 96824)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 42, 96824)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var az, b, aA, aB, d, e, aC, aD, aE, aF, C, f, aG, D, aH, aI int32
	var aJ, E, g, aK, F, aL, aM, aN, p, q, G, aO, aP, H, h, aQ int32
	var I, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, J, a3, a4 int32
	var a5, a6, K, v, a7, a8, l, a9, ba, L, w, bb, bc, n, x, N int32
	var i, bd, be, O, bf, bg, P, j, Q, bh, bi, bj int32
	var c, R, S, bk, bl, bm, bn, T, U, bo, bp, bq, br, bs, bt, V int64
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, W int64
	var bJ, bK, bL, bM, bN, X, bO, bP, bQ, bR, Y, Z, bS, bT, bU, bV int64
	var aa, bW, bX, bY, bZ, b0, b1, b2, b3, b4, r, b5, b6, ab, ac, s int64
	var b7, b8, b9, ca, ad, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int64
	var cm, ae, af, cn, co, cp, cq, cr, cs, ag, ct, cu, ah, cv, cw, ai int64
	var aj, y, cx, cy, cz, cA, cB, z, ak, cC, cD, cE, cF, cG, cH, cI int64
	var cJ, o, cK, cL, cM, cN, A, cO, al, cP, cQ, cR, cS, cT, cU, cV int64
	var cW, t, cX, cY, am, an, cZ, c0, c1, c2, c3, c4, c5, ao, ap, c6 int64
	var c7, c8, c9, da, db, dc, dd, de, df, dg int64
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw float64
	var dx, dy, dz, dA, aq, ar, as, B, at, au, dB, k, av, aw, ax, u float64
	var dC, ay, dD float64
	az = m.G0
	b = az - 3312
	m.G0 = b
	if 33030144 <= uint32(b+1248) {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aA-(b+1248)) < 131073 {
		goto e
	}
	Fn8678(m, b+1248)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
e:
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d + l1
	R = int64(*(*uint8)(unsafe.Add(a, uint32(e)+256)))
	dh = *(*float64)(unsafe.Add(a, uint32(e)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = R
	S = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[16]))))
	di = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = R
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = S
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bl
	Fn9876(m, b+1200, b+912, b+896, b+880, b+864)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	if aD != 72 {
		goto i
	}
	dj = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	aE = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(dj))+12))
	if aE == 0 {
		goto j
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = T
	Fn10157(m, b+1152, b+752, 111680, 5860752)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = br
	dk = *(*float64)(unsafe.Add(a, uint32(l3)))
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	C = 3
	Fn9120(m, b+1104, C)
	a = m.M
	dl = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	f = d + base.I32_trunc_sat_f64_u(dl)
	aG = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aG)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4683786218540892160
	dm = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = dm
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bt)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(bs)
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = dk
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	if D != 0 {
		goto k
	}
	aH = Fn10115(m, 842464)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(aH)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = V
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bw
	Fn9394(m, b+3296, b+736, 2539032, b+720)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
l:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bC
	Fn9870(m, b+3296, b+704, b+688, b+672)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
m:
	dq = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	bR = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bR
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = dq
n:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = r
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r
	Fn9881(m, l0, b+576, b+560)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	du = *(*float64)(unsafe.Add(a, uint32(e)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = du
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(e)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ab
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ac
	dv = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = dv
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = s
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ac
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ca
	Fn9876(m, b+3296, b+544, b+528, b+512, b+496)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ad
	cb = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cb
	if base.I32_wrap_i64(ad) != 72 {
		goto o
	}
	dw = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	aW = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(dw))+12))
	if aW == 0 {
		goto p
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cd
	Fn10157(m, b+1168, b+432, 212544, 5860896)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ch
	Fn9881(m, b+3296, b+416, b+400)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
q:
	dx = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ck
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = dx
r:
	dy = *(*float64)(unsafe.Add(a, uint32(e)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = dy
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cs
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ag
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ct
	Fn10157(m, b+3296, b+368, 487464, 5860968)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cu
	dz = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = dz
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if base.B2i32(ah == 0) == 0 {
		goto s
	}
	aq = float64(0)
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = aq
u:
	y = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = y
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cx
	if 1 < uint64(y+-1) {
		goto v
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) == 1 {
		goto f
	}
g:
	dB = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	k = dB
w:
	o = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = k
	if 1 < uint64(o+-1) {
		goto x
	}
	av = float64(0)
	if base.F64_gt(k, av)|base.F64_lt(k, av) == 1 {
		goto h
	}
	t = o
	u = k
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = u
	x = Fn10106(m, 0, 2)
	a = m.M
	N = 3
	Fn9120(m, b+3296, N)
	a = m.M
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cY
	dC = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	i = d + base.I32_trunc_sat_f64_u(dC)
	bd = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(bd)
	be = 1799
	*(*uint16)(unsafe.Add(a, uint32(i)+17)) = uint16(be)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4688354277037441024
	am = 0
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = am
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = am
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(N)
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	if O != 0 {
		goto y
	}
	bf = Fn10115(m, 842568)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(bf)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c1
	Fn9394(m, b+3296, b+128, 2539176, b+112)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
z:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c3
	Fn10112(m, x, 0, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+x))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 72
	ay = base.F64_convert_i32_u(x)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ay
	P = 4
	Fn9120(m, b+3296, P)
	a = m.M
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c5
	dD = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	j = d + base.I32_trunc_sat_f64_u(dD)
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 122161091
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = ao
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4695484609943568384
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = ay
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = ao
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(P)
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	if Q != 0 {
		goto A
	}
	bh = Fn10115(m, 842608)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(bh)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c8
	Fn9394(m, b+3296, b+80, 2539248, b+64)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
B:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b))) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dg
	Fn9876(m, b+3296, b+48, b+32, b+16, b)
	a = m.M
	bj = m.ExcPending
	if bj == 0 {
		m.G0 = b + 3312
		return
	}
a:
	return
i:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Y
	Fn10157(m, b+1120, b+848, 111680, 6313344)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bT
	dr = *(*float64)(unsafe.Add(a, uint32(l3)))
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	H = 3
	Fn9120(m, b+1072, H)
	a = m.M
	ds = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	h = d + base.I32_trunc_sat_f64_u(ds)
	aQ = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aQ)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4683786218540892160
	dt = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = dt
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(bV)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(bU)
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = dr
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	if I != 0 {
		goto C
	}
	aR = Fn10115(m, 909184)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(aR)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aa
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bY
	Fn9394(m, b+3296, b+832, 5860824, b+816)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
D:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b4
	Fn9870(m, b+1184, b+800, b+784, b+768)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto n
j:
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bG
	E = 3
	Fn9120(m, b+1136, E)
	a = m.M
	dn = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	g = d + base.I32_trunc_sat_f64_u(dn)
	aK = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aK)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4683786218540892160
	do = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = do
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bH)
	dp = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = dp
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(bI)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	if F != 0 {
		goto E
	}
	aL = Fn10115(m, 842504)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(aL)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = W
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bL
	Fn9394(m, b+3296, b+656, 2539104, b+640)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
F:
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	p = Fn10049(m, aN, 72)
	a = m.M
	q = d + p
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = p + 16
	G = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = G
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bN
	Fn10109(m, p, G, b+624)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(p)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = X
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bQ
	Fn9301(m, b+3296, b+608, b+592)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto m
k:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(D)
	goto l
E:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(F)
	goto F
C:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(I)
	goto D
o:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cm
	Fn10157(m, b+3296, b+480, 212544, 6313416)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ae
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = co
	Fn9881(m, b+3296, b+464, b+448)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cq
	goto r
p:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cj
	Fn8734(m, b+3296, b+384)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto q
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 2
	dA = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	J = base.B2i32(ah != 7) | base.B2i32(base.I32_trunc_sat_f64_u(dA) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(J)
	if J != 1 {
		goto u
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cw
	Fn10157(m, b+3296, b+352, 139696, 5861040)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	a4 = Fn10129(m, b+336, 132312, 5)
	a = m.M
	aq = base.F64_convert_i32_s(a4)
	goto t
f:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cB
	Fn10157(m, b+3296, b+304, 132312, 5861112)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	z = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = B
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	at = *(*float64)(unsafe.Add(a, uint32(l3)))
	if z != 1 {
		goto G
	}
	l = base.B2i32(ak == 1) & base.F64_eq(B, at)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 2
	au = base.F64_convert_i32_s(l)
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = au
	k = au
	goto w
v:
	if y == 0 {
		goto g
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cz
	a5 = Fn10003(m, b+320)
	a = m.M
	if a5 == 0 {
		goto g
	}
	goto f
G:
	K = base.I32_wrap_i64(ak)
	v = base.I32_wrap_i64(z)
	if v&-129 != 67 {
		goto H
	}
	if K&-129 == 67 {
		cC = *(*int64)(unsafe.Add(a, uint32(b)+3304))
		*(*int64)(unsafe.Add(a, uint32(b)+264)) = cC
		cD = *(*int64)(unsafe.Add(a, uint32(b)+3296))
		*(*int64)(unsafe.Add(a, uint32(b)+256)) = cD
		cE = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = cE
		cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = cF
		a7 = Fn10130(m, b+256, b+240)
		a = m.M
		l = a7
		goto b
	}
H:
	if v != K {
		l = 0
		goto b
	}
	if v == 4 {
		cG = *(*int64)(unsafe.Add(a, uint32(b)+3304))
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = cG
		cH = *(*int64)(unsafe.Add(a, uint32(b)+3296))
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = cH
		cI = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = cI
		cJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = cJ
		a8 = Fn10146(m, b+288, b+272)
		a = m.M
		l = base.B2i32(a8 == 0)
		goto b
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(B) == base.I32_trunc_sat_f64_u(at))
	goto b
h:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cN
	Fn10157(m, b+3296, b+208, 842448, 5861184)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = A
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cO
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aw = *(*float64)(unsafe.Add(a, uint32(l4)))
	ax = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	if A != 1 {
		goto I
	}
	n = base.B2i32(al == 1) & base.F64_eq(ax, aw)
c:
	t = 2
	u = base.F64_convert_i32_s(n)
	goto d
x:
	if o == 0 {
		t = 0
		u = k
		goto d
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cL
	a9 = Fn10003(m, b+224)
	a = m.M
	if a9 == 0 {
		t = o
		u = k
		goto d
	}
	goto h
I:
	L = base.I32_wrap_i64(al)
	w = base.I32_wrap_i64(A)
	if w&-129 != 67 {
		goto J
	}
	if L&-129 == 67 {
		cP = *(*int64)(unsafe.Add(a, uint32(b)+1176))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = cP
		cQ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = cQ
		cR = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = cR
		cS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = cS
		bb = Fn10130(m, b+160, b+144)
		a = m.M
		n = bb
		goto c
	}
J:
	if w != L {
		n = 0
		goto c
	}
	if w == 4 {
		cT = *(*int64)(unsafe.Add(a, uint32(b)+1176))
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = cT
		cU = *(*int64)(unsafe.Add(a, uint32(b)+1168))
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = cU
		cV = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = cV
		cW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = cW
		bc = Fn10146(m, b+192, b+176)
		a = m.M
		n = base.B2i32(bc == 0)
		goto c
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(ax) == base.I32_trunc_sat_f64_u(aw))
	goto c
y:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(O)
	goto z
A:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(Q)
	goto B
}
func Fn2530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var az, b, aA, aB, d, e, aC, aD, aE, aF, C, f, aG, D, aH, aI int32
	var aJ, E, g, aK, F, aL, aM, aN, p, q, G, aO, aP, H, h, aQ int32
	var I, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, J, a3, a4 int32
	var a5, a6, K, v, a7, a8, l, a9, ba, L, w, bb, bc, n, x, N int32
	var i, bd, be, O, bf, bg, P, j, Q, bh, bi, bj int32
	var c, R, S, bk, bl, bm, bn, T, U, bo, bp, bq, br, bs, bt, V int64
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, W int64
	var bJ, bK, bL, bM, bN, X, bO, bP, bQ, bR, Y, Z, bS, bT, bU, bV int64
	var aa, bW, bX, bY, bZ, b0, b1, b2, b3, b4, r, b5, b6, ab, ac, s int64
	var b7, b8, b9, ca, ad, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int64
	var cm, ae, af, cn, co, cp, cq, cr, cs, ag, ct, cu, ah, cv, cw, ai int64
	var aj, y, cx, cy, cz, cA, cB, z, ak, cC, cD, cE, cF, cG, cH, cI int64
	var cJ, o, cK, cL, cM, cN, A, cO, al, cP, cQ, cR, cS, cT, cU, cV int64
	var cW, t, cX, cY, am, an, cZ, c0, c1, c2, c3, c4, c5, ao, ap, c6 int64
	var c7, c8, c9, da, db, dc, dd, de, df, dg int64
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw float64
	var dx, dy, dz, dA, aq, ar, as, B, at, au, dB, k, av, aw, ax, u float64
	var dC, ay, dD float64
	az = m.G0
	b = az - 3312
	m.G0 = b
	if 33030144 <= uint32(b+1248) {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aA-(b+1248)) < 131073 {
		goto e
	}
	Fn8678(m, b+1248)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
e:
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d + l1
	R = int64(*(*uint8)(unsafe.Add(a, uint32(e)+256)))
	dh = *(*float64)(unsafe.Add(a, uint32(e)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = R
	S = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[16]))))
	di = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = R
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = S
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bl
	Fn9876(m, b+1200, b+912, b+896, b+880, b+864)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	if aD != 72 {
		goto i
	}
	dj = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	aE = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(dj))+12))
	if aE == 0 {
		goto j
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = T
	Fn10157(m, b+1152, b+752, 111680, 5861256)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = br
	dk = *(*float64)(unsafe.Add(a, uint32(l3)))
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	C = 3
	Fn9120(m, b+1104, C)
	a = m.M
	dl = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	f = d + base.I32_trunc_sat_f64_u(dl)
	aG = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aG)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4683239486383980544
	dm = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = dm
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bt)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(bs)
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = dk
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	if D != 0 {
		goto k
	}
	aH = Fn10115(m, 842656)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(aH)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = V
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bw
	Fn9394(m, b+3296, b+736, 2539320, b+720)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
l:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bC
	Fn9870(m, b+3296, b+704, b+688, b+672)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
m:
	dq = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	bR = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bR
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = dq
n:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = r
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r
	Fn9881(m, l0, b+576, b+560)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	du = *(*float64)(unsafe.Add(a, uint32(e)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = du
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(e)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ab
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ac
	dv = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = dv
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = s
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ac
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ca
	Fn9876(m, b+3296, b+544, b+528, b+512, b+496)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ad
	cb = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cb
	if base.I32_wrap_i64(ad) != 72 {
		goto o
	}
	dw = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	aW = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(dw))+12))
	if aW == 0 {
		goto p
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cd
	Fn10157(m, b+1168, b+432, 212544, 5861400)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ch
	Fn9881(m, b+3296, b+416, b+400)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
q:
	dx = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ck
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = dx
r:
	dy = *(*float64)(unsafe.Add(a, uint32(e)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = dy
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cs
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ag
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ct
	Fn10157(m, b+3296, b+368, 487464, 5861472)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cu
	dz = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = dz
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if base.B2i32(ah == 0) == 0 {
		goto s
	}
	aq = float64(0)
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = aq
u:
	y = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = y
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cx
	if 1 < uint64(y+-1) {
		goto v
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) == 1 {
		goto f
	}
g:
	dB = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	k = dB
w:
	o = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = k
	if 1 < uint64(o+-1) {
		goto x
	}
	av = float64(0)
	if base.F64_gt(k, av)|base.F64_lt(k, av) == 1 {
		goto h
	}
	t = o
	u = k
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = u
	x = Fn10106(m, 0, 2)
	a = m.M
	N = 3
	Fn9120(m, b+3296, N)
	a = m.M
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cY
	dC = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	i = d + base.I32_trunc_sat_f64_u(dC)
	bd = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(bd)
	be = 1799
	*(*uint16)(unsafe.Add(a, uint32(i)+17)) = uint16(be)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4688354277037441024
	am = 0
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = am
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = am
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(N)
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	if O != 0 {
		goto y
	}
	bf = Fn10115(m, 842736)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(bf)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c1
	Fn9394(m, b+3296, b+128, 2539464, b+112)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
z:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c3
	Fn10112(m, x, 0, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+x))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 72
	ay = base.F64_convert_i32_u(x)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ay
	P = 4
	Fn9120(m, b+3296, P)
	a = m.M
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c5
	dD = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	j = d + base.I32_trunc_sat_f64_u(dD)
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 122161091
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = ao
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4695484609943568384
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = ay
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = ao
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(P)
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	if Q != 0 {
		goto A
	}
	bh = Fn10115(m, 842776)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(bh)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c8
	Fn9394(m, b+3296, b+80, 2539536, b+64)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
B:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b))) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dg
	Fn9876(m, b+3296, b+48, b+32, b+16, b)
	a = m.M
	bj = m.ExcPending
	if bj == 0 {
		m.G0 = b + 3312
		return
	}
a:
	return
i:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Y
	Fn10157(m, b+1120, b+848, 111680, 6313488)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bT
	dr = *(*float64)(unsafe.Add(a, uint32(l3)))
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	H = 3
	Fn9120(m, b+1072, H)
	a = m.M
	ds = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	h = d + base.I32_trunc_sat_f64_u(ds)
	aQ = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aQ)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4683239486383980544
	dt = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = dt
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(bV)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(bU)
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = dr
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	if I != 0 {
		goto C
	}
	aR = Fn10115(m, 909224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(aR)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aa
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bY
	Fn9394(m, b+3296, b+832, 5861328, b+816)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
D:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b4
	Fn9870(m, b+1184, b+800, b+784, b+768)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto n
j:
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bG
	E = 3
	Fn9120(m, b+1136, E)
	a = m.M
	dn = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	g = d + base.I32_trunc_sat_f64_u(dn)
	aK = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aK)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4683239486383980544
	do = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = do
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bH)
	dp = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = dp
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(bI)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	if F != 0 {
		goto E
	}
	aL = Fn10115(m, 842696)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(aL)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = W
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bL
	Fn9394(m, b+3296, b+656, 2539392, b+640)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
F:
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	p = Fn10049(m, aN, 72)
	a = m.M
	q = d + p
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = p + 16
	G = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = G
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bN
	Fn10109(m, p, G, b+624)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(p)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = X
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bQ
	Fn9301(m, b+3296, b+608, b+592)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto m
k:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(D)
	goto l
E:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(F)
	goto F
C:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(I)
	goto D
o:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cm
	Fn10157(m, b+3296, b+480, 212544, 6313560)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ae
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = co
	Fn9881(m, b+3296, b+464, b+448)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cq
	goto r
p:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cj
	Fn8734(m, b+3296, b+384)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto q
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 2
	dA = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	J = base.B2i32(ah != 7) | base.B2i32(base.I32_trunc_sat_f64_u(dA) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(J)
	if J != 1 {
		goto u
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cw
	Fn10157(m, b+3296, b+352, 139696, 5861544)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	a4 = Fn10129(m, b+336, 123736, 6)
	a = m.M
	aq = base.F64_convert_i32_s(a4)
	goto t
f:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cB
	Fn10157(m, b+3296, b+304, 132312, 5861616)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	z = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = B
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	at = *(*float64)(unsafe.Add(a, uint32(l3)))
	if z != 1 {
		goto G
	}
	l = base.B2i32(ak == 1) & base.F64_eq(B, at)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 2
	au = base.F64_convert_i32_s(l)
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = au
	k = au
	goto w
v:
	if y == 0 {
		goto g
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cz
	a5 = Fn10003(m, b+320)
	a = m.M
	if a5 == 0 {
		goto g
	}
	goto f
G:
	K = base.I32_wrap_i64(ak)
	v = base.I32_wrap_i64(z)
	if v&-129 != 67 {
		goto H
	}
	if K&-129 == 67 {
		cC = *(*int64)(unsafe.Add(a, uint32(b)+3304))
		*(*int64)(unsafe.Add(a, uint32(b)+264)) = cC
		cD = *(*int64)(unsafe.Add(a, uint32(b)+3296))
		*(*int64)(unsafe.Add(a, uint32(b)+256)) = cD
		cE = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = cE
		cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = cF
		a7 = Fn10130(m, b+256, b+240)
		a = m.M
		l = a7
		goto b
	}
H:
	if v != K {
		l = 0
		goto b
	}
	if v == 4 {
		cG = *(*int64)(unsafe.Add(a, uint32(b)+3304))
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = cG
		cH = *(*int64)(unsafe.Add(a, uint32(b)+3296))
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = cH
		cI = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = cI
		cJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = cJ
		a8 = Fn10146(m, b+288, b+272)
		a = m.M
		l = base.B2i32(a8 == 0)
		goto b
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(B) == base.I32_trunc_sat_f64_u(at))
	goto b
h:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cN
	Fn10157(m, b+3296, b+208, 842448, 5861688)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = A
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cO
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aw = *(*float64)(unsafe.Add(a, uint32(l4)))
	ax = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	if A != 1 {
		goto I
	}
	n = base.B2i32(al == 1) & base.F64_eq(ax, aw)
c:
	t = 2
	u = base.F64_convert_i32_s(n)
	goto d
x:
	if o == 0 {
		t = 0
		u = k
		goto d
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cL
	a9 = Fn10003(m, b+224)
	a = m.M
	if a9 == 0 {
		t = o
		u = k
		goto d
	}
	goto h
I:
	L = base.I32_wrap_i64(al)
	w = base.I32_wrap_i64(A)
	if w&-129 != 67 {
		goto J
	}
	if L&-129 == 67 {
		cP = *(*int64)(unsafe.Add(a, uint32(b)+1176))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = cP
		cQ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = cQ
		cR = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = cR
		cS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = cS
		bb = Fn10130(m, b+160, b+144)
		a = m.M
		n = bb
		goto c
	}
J:
	if w != L {
		n = 0
		goto c
	}
	if w == 4 {
		cT = *(*int64)(unsafe.Add(a, uint32(b)+1176))
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = cT
		cU = *(*int64)(unsafe.Add(a, uint32(b)+1168))
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = cU
		cV = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = cV
		cW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = cW
		bc = Fn10146(m, b+192, b+176)
		a = m.M
		n = base.B2i32(bc == 0)
		goto c
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(ax) == base.I32_trunc_sat_f64_u(aw))
	goto c
y:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(O)
	goto z
A:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(Q)
	goto B
}
func Fn4352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aM, b, aN, aO, d, k, f, aP, E, s, aQ, aR, F, aS, G, H int32
	var t, I, J, aT, aU, K, u, L, e, v, N, aV, aW, O, aX, w int32
	var aY, aZ, a0, P, a1, a2, g, a3, a4, a5, Q, x, R, j, a6, S int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, l, n, T, y, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, o, p, U, br, V, bs, bt, z int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var c, W, X, bG, bH, Y, q, bI, bJ, bK, bL, bM, Z, bN, aa, ab int64
	var bO, bP, bQ, bR, h, bS, bT, bU, bV, i, ac, ad, bW, bX, ae, af int64
	var bY, ag, bZ, ah, ai, A, B, b0, b1, b2, aj, b3, b4, b5, b6, b7 int64
	var b8, b9, ca, cb, cc, cd, ak, ce, cf, cg, ch, ci, cj, ck, al, cl int64
	var cm, cn, co, cp, am, an, ao, ap, aq, ar, cq, cr, cs, ct, cu, cv int64
	var cw, cx, as, cy, cz, cA, at, cB, cC, au, av, aw, ax, ay, az, cD int64
	var cE, cF, cG, cH, cI, cJ, cK, aA, cL, cM, cN, cO, cP, cQ, cR, cS int64
	var cT, cU, aB, cV, cW, cX, cY, cZ, c0, c1, aC, c2, c3, c4, C, r int64
	var c5, c6, c7, c8, c9, da, db, dc, aD, dd, de, df, dg, dh, di, dj int64
	var dk, dl int64
	var dm, dn, D, aE, do, dp, dq, dr, aF, aG, ds, dt, aH, du, dv, aI float64
	var aJ, aK, dw, dx, aL, dy, dz float64
	aM = m.G0
	b = aM - 3328
	m.G0 = b
	if 33030144 <= uint32(b+1264) {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aN-(b+1264)) < 131073 {
		goto j
	}
	Fn8678(m, b+1264)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
j:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn10114(m, l1, 2)
	a = m.M
	f = d + k
	dm = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = dm
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(W)
	if uint32(base.I32_wrap_i64(W)) < 3 {
		goto q
	}
	Fn10056(m, k)
	a = m.M
q:
	dn = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = dn
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(X)
	if uint32(base.I32_wrap_i64(X)) < 3 {
		goto r
	}
	Fn10056(m, k)
	a = m.M
r:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	E = d + aP
	s = int32(*(*uint8)(unsafe.Add(a, uint32(E)+32)))
	D = *(*float64)(unsafe.Add(a, uint32(E)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = base.I64_extend_i32_u(s) & 255
	if 1 < uint32((s+-1)&255) {
		goto s
	}
	aE = float64(0)
	if base.F64_gt(D, aE)|base.F64_lt(D, aE) == 1 {
		goto k
	}
l:
	G = 0
	H = Fn10106(m, G, 2)
	a = m.M
	t = d + H
	*(*int32)(unsafe.Add(a, uint32(t))) = G
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(I)
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 37
	J = d + I
	dp = *(*float64)(unsafe.Add(a, uint32(J)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = dp
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(H)
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = Z
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 72
	Fn10157(m, b+1216, b+784, 149184, 5598888)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aa
	dq = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1224)))
	if ab == 72 {
		goto t
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bP
	Fn9115(m, b+1184, b+768)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bR
	Fn10116(m, b+752)
	a = m.M
t:
	K = base.I32_trunc_sat_f64_u(dq)
	u = d + K
	L = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	e = 0
	v = 1
b:
	if ab != 72 {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if N <= e {
		goto d
	}
	if uint32(N) <= uint32(e) {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(aV) <= uint32(e) {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+aW+e<<3)))
	if h == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(h) {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = h
f:
	af = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = af
	bY = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bY
	if base.I32_wrap_i64(af) != 0 {
		goto w
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(K)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ag
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bZ
	Fn9424(m, b+1136, b+704, e)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
w:
	g = e + 1
g:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ah
	Fn10157(m, b+3312, b+688, 721928, 5598960)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = A
	Fn10157(m, b+1088, b+672, 455464, 5599032)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b1
	Fn10157(m, b+1072, b+656, 3152, 5599104)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ds = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	Q = 0
	x = 2
	R = Fn10106(m, Q, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+R))) = Q
	Fn9120(m, b+1056, x)
	a = m.M
	dt = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	j = d + base.I32_trunc_sat_f64_u(dt)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(b2)
	a6 = 72
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(a6)
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = base.F64_convert_i32_u(R)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = ds
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(x)
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	if S != 0 {
		goto x
	}
	a7 = Fn10115(m, 755152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(a7)
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aj
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b5
	Fn9394(m, b+3312, b+640, 2500008, b+624)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
y:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cd
	Fn9876(m, b+1120, b+608, b+592, b+576, b+560)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	if ba != 33 {
		goto z
	}
	bb = *(*int32)(unsafe.Add(a, _consts[29]))
	if bb != 0 {
		aH = float64(87832)
		goto A
	}
	bc = Fn9365(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aH = base.F64_convert_i32_u(bc)
A:
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = aH
	ak = 6
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ak
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ak
	cg = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cg
	Fn9164(m, b+3312, b+528, b+512)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
B:
	du = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	if base.F64_eq(du, float64(0)) != 0 {
		goto C
	}
	bh = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if bh != 0 {
		goto D
	}
	l = Fn10049(m, L, 72)
	a = m.M
	n = d + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	T = 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + T
	y = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ck
	Fn10109(m, l, y, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(l)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b))) = cn
	Fn9301(m, b+3312, b+T, b)
	a = m.M
	bi = m.ExcPending
	if bi == 0 {
		co = *(*int64)(unsafe.Add(a, uint32(b)+3320))
		*(*int64)(unsafe.Add(a, uint32(b)+1144)) = co
		cp = *(*int64)(unsafe.Add(a, uint32(b)+3312))
		*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cp
		e = g
		v = y
		goto b
	}
a:
	return
m:
	Fn10017(m, 42, 97192)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 3328
	return
k:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	F = d + aR
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(F)+48)))
	do = *(*float64)(unsafe.Add(a, uint32(F)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = do
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = q
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bM
	Fn9876(m, l0, b+848, b+832, b+816, b+800)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto c
s:
	if s&255 == 0 {
		goto l
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bH
	aQ = Fn10003(m, b+864)
	a = m.M
	if aQ == 0 {
		goto l
	}
	goto k
n:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if cQ != 0 {
		goto E
	}
	dw = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	if base.I32_trunc_sat_f64_u(dw) == 0 {
		goto F
	}
E:
	Fn10117(m)
	a = m.M
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cS
	Fn9116(m, b+3312, b+336)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
F:
	if V == 0 {
		goto G
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cU
	goto c
d:
	V = 0
	goto n
e:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = ae
	goto f
u:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bT
	Fn9207(m, b+3312, b+736)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bV
	dr = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	w = d + base.I32_trunc_sat_f64_u(dr)
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(aY) < 3 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(aZ) <= 2 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+a0)+16))
	if i == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(i) {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = i
i:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(ad+-1) {
		goto I
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) == 1 {
		goto d
	}
	g = e
	goto g
v:
	if h&4398046511104 != 0 {
		O = b + 3312
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto f
h:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ac
	goto i
H:
	if i&4398046511104 != 0 {
		P = b + 1008
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto i
I:
	if ad == 0 {
		g = e
		goto g
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bX
	a1 = Fn10003(m, b+720)
	a = m.M
	if a1 != 0 {
		goto d
	}
	g = e
	goto g
x:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(S)
	goto y
z:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ci
	bf = *(*int32)(unsafe.Add(a, _consts[30]))
	Fn9034(m, b+3312, b+544, 32, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto B
C:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cx
	Fn10157(m, b+3312, b+496, 710344, 5599176)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = as
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cy
	if base.I32_wrap_i64(as) != 72 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	dv = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	bm = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(dv))))
	aI = base.F64_convert_i32_u(bm)
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = aI
	aK = aI
K:
	if base.F64_eq(aK, float64(0)) != 0 {
		goto o
	}
p:
	bo = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if bo == 0 {
		goto L
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = av
	aw = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aw
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ax
	Fn9303(m, b+3312, b+464, b+448, -378767545)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ay
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cG
	Fn9870(m, b+3312, b+432, b+416, b+400)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cI
	e = g
	goto b
D:
	am = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = an
	ao = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	Fn9303(m, b+3312, b+112, b+96, -378767545)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ct
	Fn9870(m, b+3312, b+80, b+64, b+48)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cv
	e = g
	v = 0
	goto b
o:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cC
	V = 1
	goto n
M:
	if base.I32_wrap_i64(at) != 1 {
		goto p
	}
	if base.I32_trunc_sat_f64_u(aJ) != 0 {
		goto p
	}
	goto o
J:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cA
	Fn9872(m, b+1104, b+480)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	at = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if at != 1 {
		goto M
	}
	aK = aJ
	goto K
L:
	o = Fn10049(m, L, 72)
	a = m.M
	p = d + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o + 16
	U = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cK
	Fn10109(m, o, U, b+384)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(o)
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aA
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cN
	Fn9301(m, b+3312, b+368, b+352)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cP
	e = g
	goto b
G:
	if v&1 == 0 {
		goto N
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	z = d + bt
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(z)+64)))
	dx = *(*float64)(unsafe.Add(a, uint32(z)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aB
	bu = *(*int32)(unsafe.Add(a, uint32(z)))
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c1
	Fn4351(m, l0, bu, b+176, b+160, b+144, b+128)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto c
N:
	bw = *(*int32)(unsafe.Add(a, _consts[29]))
	if bw != 0 {
		aL = float64(87832)
		goto O
	}
	bx = Fn9365(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aL = base.F64_convert_i32_u(bx)
O:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = aL
	aC = 6
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aC
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c4
	Fn8940(m, b+1248, b+320, b+304)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if C == 0 {
		goto m
	}
	if C != 7 {
		goto P
	}
	dy = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if base.I32_trunc_sat_f64_u(dy) == 0 {
		goto m
	}
P:
	bA = *(*int32)(unsafe.Add(a, _consts[13]))
	bB = Fn10113(m, bA+6277, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(bB)
	if base.I32_wrap_i64(C) != 32 {
		goto Q
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = r
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	Fn8768(m, b+3312, b+224, b+208, b+192)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = da
R:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dl
	goto c
Q:
	db = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dc
	Fn10157(m, b+3312, b+288, 54560, 6306144)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = dz
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aD
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dh
	Fn9870(m, b+3312, b+272, b+256, b+240)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dj
	goto R
}
func Fn4691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aI, b, aJ, aK, x, c, f, aL, g, p, aM, y, z, A, aN, aO int32
	var aP, aQ, B, aR, aS, aT, aU, aV, aW, aX, C, h, aY, i, q, aZ int32
	var D, E, F, a0, a1, a2, a3, G, j, a4, k, r, a5, H, I, J int32
	var a6, a7, K, a8, a9, ba, bb, bc, bd, be, bf, bg, L, l, bh, n int32
	var s, bi, N, O, P, bj, bk, bl, bm, Q, e, bn, o, t, bo, R int32
	var S, T, U, bp, bq, br int32
	var d, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, V int64
	var bG, W, bH, bI, X, bJ, bK, Y, Z, bL, bM, bN, bO, bP, bQ, bR int64
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int64
	var b8, aa, ab, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, u, cj, ck int64
	var cl, cm, cn, co, cp, cq, cr, ac, ad, cs, ct, ae, af, cu, cv, ag int64
	var ah, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, v, w, ai, aj, cG int64
	var cH, ak, cI, cJ, al, cK, cL, am, an, cM, cN, cO, cP, ao, ap, aq int64
	var ar, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, as, at, c2 int64
	var c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, au, av, de, df, dg int64
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, aw, ax, ds, dt, ay int64
	var az, du, dv, dw, dx, dy, dz, dA, aA, dB, dC, dD, dE, dF, dG, aB int64
	var dH, dI, dJ, dK, dL, aC, aD, aE, aF, dM, dN, dO, dP, dQ, aG, aH float64
	var dR, dS, dT, dU float64
	aI = m.G0
	b = aI - 3344
	m.G0 = b
	if 33030144 <= uint32(b+1280) {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aJ-(b+1280)) < 131073 {
		goto d
	}
	Fn8678(m, b+1280)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d
	x = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	dH = *(*float64)(unsafe.Add(a, uint32(l3)))
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bs == 7 {
		goto p
	}
	f = x
q:
	if f == 0 {
		g = x
		goto r
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aL
r:
	if g == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[31])))
	if int32(uint32(p)>>16) != g {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	y = c + aM
	z = p & 65535
	A = z << 3
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = bt
	dI = *(*float64)(unsafe.Add(a, uint32(y+A+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = dI
s:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bz
	Fn10157(m, b+1232, b+992, 127936, 3835968)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bC
	Fn9870(m, b+3328, b+976, b+960, b+944)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if aQ != 0 {
		goto c
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(dJ) != 0 {
		goto c
	}
	V = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = V
	bG = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bG
	if base.I32_wrap_i64(V) != 0 {
		goto c
	}
	dK = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	if base.I32_trunc_sat_f64_u(dK) == 0 {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(l1)
	B = c + l1
	W = int64(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	dL = *(*float64)(unsafe.Add(a, uint32(B)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = W
	if W != 6 {
		goto t
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bI
	Fn8778(m, b+1104, b+832)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(X+-1) {
		goto u
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto f
	}
g:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ab
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ce
	Fn9876(m, b+3328, b+704, b+688, b+672, b+656)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cg
v:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ci
w:
	u = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = u
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cj
	if 1 < uint64(u+-1) {
		goto x
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) == 1 {
		goto h
	}
b:
	G = 0
	dO = *(*float64)(unsafe.Add(a, uint32(l3)))
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cC == 7 {
		goto y
	}
	j = G
z:
	if j == 0 {
		k = G
		goto A
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = a4
A:
	if k == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[32])))
	if int32(uint32(r)>>16) != k {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	H = c + a5
	I = r & 65535
	J = I << 3
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = cD
	dP = *(*float64)(unsafe.Add(a, uint32(H+J+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = dP
B:
	v = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = v
	ai = 4630826316843712512
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ai
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = w
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ai
	Fn9870(m, b+3328, b+496, b+480, b+464)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	K = c + l1
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(K)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ak
	dQ = *(*float64)(unsafe.Add(a, uint32(K)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = dQ
	if ak != 6 {
		goto C
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cJ
	Fn8778(m, b+1072, b+336)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(al+-1) {
		goto D
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) == 1 {
		goto j
	}
k:
	da = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dd
	Fn10157(m, b+1184, b+192, 135176, 3839208)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = au
	av = 4630967054332067840
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = av
	de = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dh = *(*int64)(unsafe.Add(a, uint32(l3)))
	di = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dg
	Fn9876(m, b+3328, b+176, b+160, b+144, b+128)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dl
E:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dn
F:
	L = 0
	dR = *(*float64)(unsafe.Add(a, uint32(l3)))
	do = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if do == 7 {
		goto G
	}
	l = L
H:
	if l == 0 {
		n = L
		goto I
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bh
I:
	if n == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[33])))
	if int32(uint32(s)>>16) != n {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	N = c + bi
	O = s & 65535
	P = O << 3
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = dp
	dS = *(*float64)(unsafe.Add(a, uint32(N+P+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = dS
J:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aw
	ds = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dt
	Fn10157(m, b+3328, b+96, 127960, 3839352)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = az
	du = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dw
	dy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dz
	Fn9876(m, b+3328, b+80, b+64, b+48, b+32)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bm == 0 {
		goto K
	}
	Q = 0
	dT = *(*float64)(unsafe.Add(a, uint32(l3)))
	dA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dA == 7 {
		goto L
	}
	e = Q
M:
	if e == 0 {
		o = Q
		goto N
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	o = bn
N:
	if o == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[34])))
	if int32(uint32(t)>>16) != o {
		goto m
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	R = c + bo
	S = t & 65535
	T = 3
	U = S << (uint(T) % 32)
	dU = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(R+U+t&65528)+8)) = dU
	*(*uint8)(unsafe.Add(a, uint32(R+S+U&524224))) = uint8(aA)
	if uint32(base.I32_wrap_i64(aA)) < uint32(T) {
		goto n
	}
	Fn10056(m, e)
	a = m.M
n:
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bq == 0 {
		goto O
	}
	dF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dG
P:
	m.G0 = b + 3344
	return
a:
	return
p:
	f = base.I32_trunc_sat_f64_u(dH)
	goto q
e:
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bv
	Fn9162(m, b+3328, b+1008, 443768, 3835896)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto s
t:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bW
	Fn10157(m, b+1152, b+928, 96720, 6218880)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b6
	Fn9933(m, b+3328, b+912, b+896, b+880, b+864, b+848)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = b8
	goto w
f:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Y
	Fn10157(m, b+1168, b+800, 96720, 3837696)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bU
	Fn9933(m, b+1200, b+784, b+768, b+752, b+736, b+720)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto v
u:
	if X == 0 {
		goto g
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bK
	aR = Fn10003(m, b+816)
	a = m.M
	if aR == 0 {
		goto g
	}
	goto f
h:
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cn
	C = 0
	dM = *(*float64)(unsafe.Add(a, uint32(l3)))
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if co == 7 {
		goto Q
	}
	h = C
R:
	if h == 0 {
		i = C
		goto S
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aY
S:
	if i == 0 {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[35])))
	if int32(uint32(q)>>16) != i {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	D = c + aZ
	E = q & 65535
	F = E << 3
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = cp
	dN = *(*float64)(unsafe.Add(a, uint32(D+F+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = dN
T:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ac
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ct
	Fn10157(m, b+3328, b+608, 368, 3837840)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ae
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cv
	Fn10157(m, b+3328, b+592, 125312, 3837912)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ah
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cz = *(*int64)(unsafe.Add(a, uint32(l3)))
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ag
	Fn9876(m, b+3328, b+576, b+560, b+544, b+528)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
x:
	if u == 0 {
		goto b
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cl
	aX = Fn10003(m, b+640)
	a = m.M
	if aX == 0 {
		goto b
	}
	goto h
Q:
	h = base.I32_trunc_sat_f64_u(dM)
	goto R
o:
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cr
	Fn9162(m, b+3328, b+624, 444936, 3837768)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto T
y:
	j = base.I32_trunc_sat_f64_u(dO)
	goto z
i:
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cF
	Fn9162(m, b+3328, b+512, 444056, 3837984)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto B
C:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cZ
	Fn10157(m, b+1136, b+448, 96720, 6219024)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c1
	Fn10157(m, b+1120, b+432, 135176, 6219096)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = as
	at = 4630967054332067840
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = at
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = at
	Fn9933(m, b+1248, b+416, b+400, b+384, b+368, b+352)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto F
j:
	am = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	Fn10157(m, b+1184, b+304, 96720, 3839064)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cP
	Fn10157(m, b+3328, b+288, 135176, 3839136)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ap
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aq
	ar = 4630967054332067840
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ar
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ar
	Fn9933(m, b+3328, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cX
	goto E
D:
	if al == 0 {
		goto k
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cL
	a8 = Fn10003(m, b+320)
	a = m.M
	if a8 == 0 {
		goto k
	}
	goto j
G:
	l = base.I32_trunc_sat_f64_u(dR)
	goto H
l:
	dq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dr
	Fn9162(m, b+3328, b+112, 443768, 3839280)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto J
K:
	Fn10017(m, 42, 96824)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	e = base.I32_trunc_sat_f64_u(dT)
	goto M
m:
	dB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dE
	Fn9166(m, b+3328, b+16, 444976, b, 3839424, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto n
O:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	goto P
}
func Fn4742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var am, a, an, ao, ap, aq, ar, as, at, au, av, aw, d, ax, ay, az int32
	var aA, aB, aC, aD, aE, s, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, e, aS, t, aT int32
	var c, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int64
	var a9, ba, bb, u, v, bc, bd, w, be, bf, bg, bh, x, y, f, bi int64
	var bj, bk, bl, bm, bn, bo, bp, z, bq, br, bs, A, bt, bu, B, bv int64
	var bw, bx, by, bz, bA, C, D, E, bB, bC, F, g, bD, bE, bF, G int64
	var bG, bH, H, h, bI, bJ, bK, bL, bM, I, J, K, L, N, bN, bO int64
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int64
	var b5, b6, b7, i, b8, b9, ca, cb, cc, l, cd, O, ce, cf, cg, ch int64
	var ci, cj, ck, cl, cm, P, cn, co, cp, cq, cr, Q, R, S, n, cs int64
	var T, ct, cu, cv, cw, cx, cy, cz, cA, cB, U, cC, cD, cE, cF, cG int64
	var cH, cI, cJ, cK, V, W, X, o, cL, Y, cM, cN, cO, cP, Z, cQ int64
	var cR, cS, cT, j, p, cU, cV, cW, cX, cY, cZ int64
	var c0, c1, c2, c3, c4, q, c5, aa, ab, c6, ac, ad, c7, ae, af, c8 float64
	var ag, ah, ai, c9, da, db, dc, aj, dd, de, df, ak, dg, dh, al, k float64
	var r float64
	am = m.G0
	a = am - 3392
	m.G0 = a
	if 33030144 <= uint32(a+1328) {
		goto h
	}
	an = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(an-(a+1328)) < 131073 {
		goto h
	}
	Fn8678(m, a+1328)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = c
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
	aU = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	if aU&4294967167 != 67 {
		goto q
	}
	aV = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = aW
r:
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = a2
	Fn10157(m, a+1280, a+704, 222232, 4454088)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	if a3&4294967167 != 67 {
		goto s
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = a5
t:
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	c0 = *(*float64)(unsafe.Add(b, uint32(a)+3376))
	a9 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = ba
	Fn10157(m, a+1264, a+672, 222240, 4454160)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	if bb != 1 {
		goto u
	}
	c1 = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3376)) = base.F64_add(c1, float64(1))
v:
	bg = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bh
	Fn9072(m, a+1120, a+624)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
w:
	x = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = y
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = 4692728821487501312
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = 4687607021447413760
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = a8
	*(*float64)(unsafe.Add(b, uint32(a)+1056)) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = 4692729646121222144
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = 4692730195877036032
	Fn10143(m, a+1232, 7, a+1008)
	b = m.M
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	if bk != 1 {
		goto i
	}
	bl = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	if bl != 1 {
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = 1
	c3 = *(*float64)(unsafe.Add(b, uint32(a)+1232))
	c4 = *(*float64)(unsafe.Add(b, uint32(l6)))
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = base.F64_add(c3, c4)
x:
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = 37
	q = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = q
	aw = *(*int32)(unsafe.Add(b, _consts[1]))
	d = aw + l1
	z = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	c5 = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1280)) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = z
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bs
	Fn9878(m, a+1216, a+576, a+560)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	if 1 < uint64(A+-1) {
		goto y
	}
	aa = *(*float64)(unsafe.Add(b, uint32(a)+1216))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto j
	}
b:
	cC = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cD
	aP = Fn10129(m, a+112, 306976, 7)
	b = m.M
	if aP == 0 {
		goto z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = 4692735555996221440
A:
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	if cG&4294967167 != 67 {
		goto B
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = cI
C:
	V = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = W
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = 4692736105752035328
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = 4692740778676453376
	Fn10143(m, a+3376, 3, a+736)
	b = m.M
	o = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = o
	cL = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = cL
	Y = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	if Y&4294967167 != 67 {
		goto D
	}
	if o&4294967167 != 67 {
		goto c
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cP
	Fn10122(m, a+3376, a+48, a+32)
	b = m.M
E:
	j = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	k = *(*float64)(unsafe.Add(b, uint32(a)+3376))
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = j
	if j&-129 != 67 {
		p = j
		r = k
		goto k
	}
	e = -32
F:
	aS = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[36])))
	if aS != base.I32_trunc_sat_f64_u(k) {
		goto G
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[37]))) = 0
G:
	t = e + 4
	if t != 0 {
		e = t
		goto F
	}
	p = j
	r = k
k:
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = p
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = r
	aT = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if aT == 0 {
		goto H
	}
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cX
	Fn10004(m, l0, a+16, a)
	b = m.M
I:
	m.G0 = a + 3392
	return
a:
	return
q:
	aX = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aY
	Fn9072(m, a+3376, a+720)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto r
s:
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = a7
	Fn9072(m, a+3376, a+688)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto t
u:
	u = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = u
	v = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = v
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = v
	Fn9558(m, a+3376, a+656, a+640)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c2 = *(*float64)(unsafe.Add(b, uint32(a)+3376))
	w = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = w
	*(*float64)(unsafe.Add(b, uint32(a)+3376)) = c2
	if w&4294967167 != 67 {
		goto v
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bf
	goto w
i:
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bp
	Fn9558(m, a+1312, a+608, a+592)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto x
j:
	B = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	if B == 0 {
		goto l
	}
	if B != 7 {
		goto J
	}
	c6 = *(*float64)(unsafe.Add(b, uint32(a)+1216))
	if base.I32_trunc_sat_f64_u(c6) == 0 {
		goto l
	}
J:
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bw
	Fn10157(m, a+1296, a+528, 523096, 4454232)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bA
	Fn10157(m, a+3376, a+512, 523112, 4454304)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = C
	E = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	if 1 < uint64(E+-1) {
		goto K
	}
	ac = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto m
	}
	goto b
y:
	if A == 0 {
		goto b
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bu
	ay = Fn10003(m, a+544)
	b = m.M
	if ay == 0 {
		goto b
	}
	goto j
d:
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	if cn&4294967167 != 67 {
		goto L
	}
	co = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = cp
M:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = R
	S = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = 4692731295388663808
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = 4692734319045640192
	Fn10143(m, a+3376, 3, a+784)
	b = m.M
	n = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = n
	cs = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = cs
	T = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	if T&4294967167 != 67 {
		goto N
	}
	if n&4294967167 != 67 {
		goto e
	}
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cw
	Fn10122(m, a+3376, a+144, a+128)
	b = m.M
O:
	cB = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	df = *(*float64)(unsafe.Add(b, uint32(a)+3376))
	U = cB
	ak = df
P:
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = U
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = ak
	goto b
n:
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = 195
	*(*float64)(unsafe.Add(b, uint32(a)+1280)) = ai
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	if bP&4294967167 != 67 {
		goto Q
	}
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = bR
R:
	bU = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	if bW&4294967167 != 67 {
		goto S
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = bY
T:
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	if b3&4294967167 != 67 {
		goto U
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = b5
V:
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = 4692731295388663808
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = 4692731570266570752
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = i
	c9 = *(*float64)(unsafe.Add(b, uint32(a)+3376))
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = c9
	cc = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = 4692733494411919360
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = 4692731845144477696
	Fn10143(m, a+3376, 7, a+832)
	b = m.M
	l = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = l
	cd = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = cd
	O = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	if O&4294967167 != 67 {
		goto W
	}
	if l&4294967167 != 67 {
		goto f
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ch
	Fn10122(m, a+3376, a+224, a+208)
	b = m.M
X:
	cm = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	dc = *(*float64)(unsafe.Add(b, uint32(a)+3376))
	P = cm
	aj = dc
Y:
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = P
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = aj
	goto b
o:
	ai = float64(262352)
	goto n
l:
	Fn10017(m, 42, 96968)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = q
	F = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	c7 = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+1280)) = c7
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = g
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bF
	Fn9870(m, a+1168, a+480, a+464, a+448)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	if 1 < uint64(G+-1) {
		goto Z
	}
	ae = *(*float64)(unsafe.Add(b, uint32(a)+1184))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto p
	}
	goto d
K:
	if E == 0 {
		goto b
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bC
	aB = Fn10003(m, a+496)
	b = m.M
	if aB == 0 {
		goto b
	}
	goto m
p:
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = q
	H = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	c8 = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+1280)) = c8
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = h
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bK
	Fn9870(m, a+1152, a+416, a+400, a+384)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bM
	s = 368
	Fn10157(m, a+3376, a+s, s, 4454376)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = J
	K = 4692730883071803392
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = I
	Fn9903(m, a+960, a+352, a+336)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+968))
	if 1 < uint64(N+-1) {
		goto aa
	}
	ag = *(*float64)(unsafe.Add(b, uint32(a)+960))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) != 1 {
		goto g
	}
	goto o
Z:
	if G == 0 {
		goto d
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bH
	aD = Fn10003(m, a+432)
	b = m.M
	if aD == 0 {
		goto d
	}
	goto p
g:
	ai = float64(503448)
	goto n
aa:
	if N == 0 {
		goto g
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bO
	aH = Fn10003(m, a+320)
	b = m.M
	if aH != 0 {
		goto o
	}
	goto g
Q:
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bT
	Fn9072(m, a+3376, a+304)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto R
S:
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = b0
	Fn9072(m, a+3376, a+288)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto T
U:
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = b7
	Fn9072(m, a+3376, a+272)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto V
f:
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cl
	Fn9559(m, a+3376, a+256, a+240)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto X
W:
	if O != 1 {
		goto f
	}
	if l != 1 {
		goto f
	}
	da = *(*float64)(unsafe.Add(b, uint32(a)+1312))
	db = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	P = 1
	aj = base.F64_add(da, db)
	goto Y
L:
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cr
	Fn9072(m, a+3376, a+192)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto M
e:
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cA
	Fn9559(m, a+3376, a+176, a+160)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto O
N:
	if T != 1 {
		goto e
	}
	if n != 1 {
		goto e
	}
	dd = *(*float64)(unsafe.Add(b, uint32(a)+1312))
	de = *(*float64)(unsafe.Add(b, uint32(a)+1280))
	U = 1
	ak = base.F64_add(dd, de)
	goto P
z:
	cE = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cF
	goto A
B:
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cK
	Fn9072(m, a+3376, a+96)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto C
c:
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cT
	Fn9559(m, a+3376, a+80, a+64)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto E
D:
	if Y != 1 {
		goto c
	}
	if o != 1 {
		goto c
	}
	Z = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = Z
	dg = *(*float64)(unsafe.Add(b, uint32(a)+1312))
	dh = *(*float64)(unsafe.Add(b, uint32(a)+1280))
	al = base.F64_add(dg, dh)
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = al
	p = Z
	r = al
	goto k
H:
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(l0))) = cZ
	goto I
}
func Fn4783(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bi, b, bj, bk, J, c, d, g, bl, h, x, bm, K, L, N, bn int32
	var bo, O, i, bp, j, y, bq, P, Q, R, br, S, k, bs, l, z int32
	var bt, T, U, V, bu, bv, bw, bx, W, X, by, bz, bA, bB, Y, n int32
	var bC, o, A, bD, Z, aa, ab, bE, bF, bG, bH, ac, p, bI, q, B int32
	var bJ, ad, ae, af, bK, bL, bM, bN, bO, bP, bQ, ag, r, bR, s, C int32
	var bS, ah, ai, aj, bT, bU, bV, ak, t, bW, u, D, bX, al, am, an int32
	var bY, bZ, b0, b1, ao, v, b2, w, E, b3, ap, aq, ar, b4, b5, b6 int32
	var b7 int32
	var e, as, b8, b9, ca, F, G, at, cb, cc, cd, ce, cf, au, cg, ch int64
	var ci, av, aw, ax, cj, ck, cl, ay, az, cm, cn, co, cp, cq, cr, cs int64
	var ct, aA, aB, cu, cv, cw, cx, aC, aD, cy, cz, cA, cB, cC, cD, cE int64
	var cF, cG, cH, cI, cJ, aE, cK, cL, cM, aF, aG, cN, cO, cP, cQ, cR int64
	var cS, cT, cU, aH, cV, cW, cX, aI, aJ, aK, cY, aL, aM, cZ, c0, c1 int64
	var c2, c3, c4, aN, c5, c6, aO, aP, aQ, c7, aR, c8, c9, aS, da, db int64
	var dc, H, I, dd, de, df, dg, aT, dh, di, aU, dj, dk, dl, dm, dn int64
	var do, dp, dq, dr, aV, aW, aX, aY, ds, dt, du, dv, aZ, dw, dx, dy int64
	var a0, a1, a2, a3, dz, dA int64
	var f, a4, dB, dC, a5, dD, a6, dE, dF, dG, a7, dH, a8, dI, dJ, a9 float64
	var ba, dK, bb, bc, bd, dL, be, bf, bg, dM, bh, dN float64
	bi = m.G0
	b = bi - 3104
	m.G0 = b
	if 33030144 <= uint32(b+1056) {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bj-(b+1056)) < 131073 {
		goto c
	}
	Fn8678(m, b+1056)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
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
	f = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 37
	J = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d = c + l1
	a4 = *(*float64)(unsafe.Add(a, uint32(d)+56))
	as = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = a4
	if as == 7 {
		goto p
	}
	g = J
q:
	if g == 0 {
		h = J
		goto r
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bl
r:
	if h == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[38])))
	if int32(uint32(x)>>16) != h {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	K = c + bm
	L = x & 65535
	N = L << 3
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b8
	dB = *(*float64)(unsafe.Add(a, uint32(K+N+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = dB
s:
	F = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = F
	at = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	dC = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = at
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cd
	Fn9870(m, l0, b+752, b+736, b+720)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = f
	au = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = au
	a5 = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = a5
	O = 0
	if au == 7 {
		goto t
	}
	i = O
u:
	if i == 0 {
		j = O
		goto v
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bp
v:
	if j == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[39])))
	if int32(uint32(y)>>16) != j {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	P = c + bq
	Q = y & 65535
	R = Q << 3
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cg
	dD = *(*float64)(unsafe.Add(a, uint32(P+R+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = dD
w:
	av = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = f
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ax
	a6 = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = a6
	S = 0
	if ax == 7 {
		goto x
	}
	k = S
y:
	if k == 0 {
		l = S
		goto z
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bs
z:
	if l == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[40])))
	if int32(uint32(z)>>16) != l {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	T = c + bt
	U = z & 65535
	V = U << 3
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cj
	dE = *(*float64)(unsafe.Add(a, uint32(T+V+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = dE
A:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = az
	cm = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ay
	Fn9870(m, b+912, b+672, b+656, b+640)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if bw == 0 {
		goto B
	}
	cq = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ct
	Fn9166(m, b+880, b+624, 127936, b+608, 3552720, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aA = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = f
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	X = c + W
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	dF = *(*float64)(unsafe.Add(a, uint32(d)+56))
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	dG = *(*float64)(unsafe.Add(a, uint32(X)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cu
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = dF
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(W)
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aB
	cv = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cv
	Fn10157(m, b+960, b+592, 376, 3552792)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cx
	Fn8763(m, b+864, b+576)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aC
	aD = 4688568269487996928
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aC
	cy = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cB
	Fn9218(m, b+944, b+560, b+544, b+528)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cH
	Fn9870(m, b+880, b+512, b+496, b+480)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cJ
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aE
	a7 = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = a7
	Y = 0
	if aE == 7 {
		goto C
	}
	n = Y
D:
	if n == 0 {
		o = Y
		goto E
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bC
E:
	if o == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[41])))
	if int32(uint32(A)>>16) != o {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	Z = c + bD
	aa = A & 65535
	ab = aa << 3
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cK
	dH = *(*float64)(unsafe.Add(a, uint32(Z+ab+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = dH
F:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aF
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cO
	Fn9881(m, b+976, b+448, b+432)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if bG == 0 {
		goto G
	}
	cP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cS
	Fn9166(m, b+880, b+416, 127960, b+400, 3552936, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = f
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aH
	a8 = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = a8
	ac = 0
	if aH == 7 {
		goto H
	}
	p = ac
I:
	if p == 0 {
		q = ac
		goto J
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bI
J:
	if q == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[42])))
	if int32(uint32(B)>>16) != q {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ad = c + bJ
	ae = B & 65535
	af = ae << 3
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cV
	dI = *(*float64)(unsafe.Add(a, uint32(ad+af+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = dI
K:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = f
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	dJ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	cY = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cY
	Fn10157(m, b+880, b+368, 45288, 3553080)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aM
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aL
	Fn9870(m, b+896, b+352, b+336, b+320)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c4
	Fn10157(m, b+1040, b+304, 127960, 3553152)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(aN+-1) {
		goto L
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	ba = float64(0)
	if base.F64_gt(a9, ba)|base.F64_lt(a9, ba) == 1 {
		goto i
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = f
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aZ
	bh = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = bh
	ao = 0
	if aZ == 7 {
		goto M
	}
	v = ao
N:
	if v == 0 {
		w = ao
		goto O
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = b2
O:
	if w == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[43])))
	if int32(uint32(E)>>16) != w {
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	ap = c + b3
	aq = E & 65535
	ar = aq << 3
	dw = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dw
	dN = *(*float64)(unsafe.Add(a, uint32(ap+ar+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = dN
k:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a1
	a2 = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a2
	a3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	Fn9870(m, b+880, b+32, b+16, b)
	a = m.M
	b5 = m.ExcPending
	if b5 == 0 {
		m.G0 = b + 3104
		return
	}
a:
	return
p:
	g = base.I32_trunc_sat_f64_u(a4)
	goto q
d:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ca
	Fn9162(m, b+880, b+768, 269176, 3552504)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto s
t:
	i = base.I32_trunc_sat_f64_u(a5)
	goto u
e:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ci
	Fn9162(m, b+880, b+704, 305936, 3552576)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto w
x:
	k = base.I32_trunc_sat_f64_u(a6)
	goto y
f:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cl
	Fn9162(m, b+880, b+688, 304280, 3552648)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto A
G:
	Fn10017(m, 42, 96824)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn10017(m, 42, 96824)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	n = base.I32_trunc_sat_f64_u(a7)
	goto D
g:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cM
	Fn9162(m, b+880, b+464, 307528, 3552864)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto F
H:
	p = base.I32_trunc_sat_f64_u(a8)
	goto I
h:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cX
	Fn9162(m, b+880, b+384, 262328, 3553008)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto K
i:
	dK = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dK
	aO = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aO
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aP
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aP
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c7
	Fn9906(m, b+832, b+272, b+256)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(aR+-1) {
		goto P
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+832))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) == 1 {
		goto l
	}
	goto b
L:
	if aN == 0 {
		goto b
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c6
	bO = Fn10003(m, b+288)
	a = m.M
	if bO == 0 {
		goto b
	}
	goto i
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = f
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aS
	bd = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = bd
	ag = 0
	if aS == 7 {
		goto Q
	}
	r = ag
R:
	if r == 0 {
		s = ag
		goto S
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bR
S:
	if s == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[44])))
	if int32(uint32(C)>>16) != s {
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ah = c + bS
	ai = C & 65535
	aj = ai << 3
	da = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = da
	dL = *(*float64)(unsafe.Add(a, uint32(ah+aj+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = dL
T:
	H = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dg
	Fn9870(m, b+800, b+208, b+192, b+176)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(aT+-1) {
		goto U
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+800))
	bf = float64(0)
	if base.F64_gt(be, bf)|base.F64_lt(be, bf) == 1 {
		goto n
	}
	goto b
P:
	if aR == 0 {
		goto b
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c9
	bQ = Fn10003(m, b+240)
	a = m.M
	if bQ == 0 {
		goto b
	}
	goto l
Q:
	r = base.I32_trunc_sat_f64_u(bd)
	goto R
m:
	db = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dc
	Fn9162(m, b+880, b+224, 308560, 3553224)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto T
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = f
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aU
	bg = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = bg
	ak = 0
	if aU == 7 {
		goto V
	}
	t = ak
W:
	if t == 0 {
		u = ak
		goto X
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bW
X:
	if u == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[45])))
	if int32(uint32(D)>>16) != u {
		goto o
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	al = c + bX
	am = D & 65535
	an = am << 3
	dj = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dj
	dM = *(*float64)(unsafe.Add(a, uint32(al+an+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = dM
Y:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dr
	Fn10157(m, b+880, b+128, 127960, 3553368)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aV
	Fn10157(m, b+880, b+112, 128016, 3553440)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aY
	ds = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aX
	Fn9901(m, b+880, b+96, b+80, b+64)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto b
U:
	if aT == 0 {
		goto b
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = di
	bV = Fn10003(m, b+160)
	a = m.M
	if bV == 0 {
		goto b
	}
	goto n
V:
	t = base.I32_trunc_sat_f64_u(bg)
	goto W
o:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dl
	Fn9162(m, b+880, b+144, 304832, 3553296)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto Y
M:
	v = base.I32_trunc_sat_f64_u(bh)
	goto N
j:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dy
	Fn9162(m, b+880, b+48, 268080, 3553512)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn5231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var at, b, au, av, aw, e, f, ax, g, c, E, ay, F, l, az, G int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, H, aR, aS, I, k, aT, J, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, K, i, a3, L, a4, a5, a6, a7, a8, a9, N, h, O, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, P, j, bj, Q, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv int32
	var d, bw, bx, R, by, bz, bA, S, T, bB, bC, bD, bE, bF, bG, bH int64
	var bI, U, bJ, n, bK, bL, bM, bN, V, bO, bP, bQ, bR, bS, W, bT int64
	var bU, bV, X, B, o, bW, bX, bY, bZ, b0, b1, Y, p, b2, b3, b4 int64
	var Z, q, b5, b6, b7, aa, b8, b9, ab, r, ca, cb, cc, ac, ad, cd int64
	var ce, cf, s, cg, ch, ci, cj, ck, cl, cm, cn, ae, t, co, cp, cq int64
	var C, u, cr, cs, ct, cu, af, cv, cw, cx, v, cy, cz, cA, cB, ag int64
	var cC, cD, ah, w, cE, cF, cG, ai, cH, cI, aj, cJ, cK, cL, x, cM int64
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, ak, y, c0 int64
	var c1, c2, D, z, c3, c4, c5, c6, c7, c8, al, c9, da, db, A, dc int64
	var dd, de, df, dg, dh, di, dj, dk, dl, am int64
	var dm, dn, do, dp, dq, an, ao, dr, ds, ap, dt, du, dv, dw, aq, ar float64
	var dx, dy, as, dz, dA float64
	at = m.G0
	b = at - 3504
	m.G0 = b
	if 33030144 <= uint32(b+1456) {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(au-(b+1456)) < 131073 {
		goto b
	}
	Fn8678(m, b+1456)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = d
	aw = 0
	e = *(*int32)(unsafe.Add(a, _consts[13]))
	f = Fn10114(m, l1, 4)
	a = m.M
	ax = Fn10113(m, e+4105, f)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	c = f + g
	E = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_convert_i32_u(ax)
	Fn10056(m, f)
	a = m.M
	ay = Fn10113(m, e+4132, aw)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(ay)
	Fn10056(m, f)
	a = m.M
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bx
	F = 2
	Fn9120(m, b+1424, F)
	a = m.M
	dm = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	l = g + base.I32_trunc_sat_f64_u(dm)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(F)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4607182418800017408
	az = 1
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(az)
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	if G != 0 {
		goto c
	}
	aA = Fn10115(m, 484184)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(aA)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = R
	by = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bA
	Fn9394(m, b+1264, b+944, 2295744, b+928)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
d:
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = S
	T = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = T
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = S
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bE
	Fn9304(m, b+1264, b+912, b+896, b+880)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn10113(m, e+4123, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aE == 0 {
		goto e
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bI
	Fn9166(m, b+1440, b+864, 484208, b+848, 4337088, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = U
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bJ
	if base.I32_wrap_i64(U) == 0 {
		goto f
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = n
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = n
	Fn9166(m, b+1264, b+832, 484224, b+816, 4337160, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bN
	V = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = V
	dn = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = dn
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = V
	Fn9166(m, b+1264, b+800, 484240, b+784, 4337376, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bS
	aI = Fn10113(m, e+4116, f)
	a = m.M
	W = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(aI)
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = W
	Fn9166(m, b+1264, b+768, 484256, b+752, 4337448, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = X
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = X
	if base.I32_wrap_i64(B) == 0 {
		goto g
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = o
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = o
	Fn9166(m, b+1376, b+736, 484320, b+720, 4337520, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if aL == 0 {
		goto h
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b1
	Fn9166(m, b+1360, b+704, 484304, b+688, 4337592, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	do = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = Y
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = p
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b2
	Fn9881(m, b+1264, b+672, b+656)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = b4
	aO = Fn10113(m, e+4113, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(aO)
	Z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = Z
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Z
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b7
	Fn9870(m, b+1264, b+640, b+624, b+608)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	dp = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = dp
	if uint32(base.I32_wrap_i64(aa)) < 3 {
		goto i
	}
	Fn10056(m, f)
	a = m.M
i:
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = b9
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	dq = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ab
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = r
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ca
	Fn9881(m, b+1264, b+592, b+576)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cc
	H = 0
	aR = Fn10113(m, e+4114, H)
	a = m.M
	ac = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ac
	an = base.F64_convert_i32_u(aR)
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = an
	aS = Fn10113(m, e+4115, H)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ac
	ao = base.F64_convert_i32_u(aS)
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = ao
	I = 2
	Fn9120(m, b+1328, I)
	a = m.M
	dr = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	k = g + base.I32_trunc_sat_f64_u(dr)
	aT = 1542
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(aT)
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = ao
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = an
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[47])))
	if J != 0 {
		goto j
	}
	aU = Fn10115(m, 484336)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(aU)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ad
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cf
	Fn9394(m, b+1264, b+560, 2295888, b+544)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
k:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = s
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = s
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cj
	Fn9870(m, b+1312, b+528, b+512, b+496)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if aX == 0 {
		goto l
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cn
	Fn9166(m, b+1296, b+480, 484224, b+464, 4337664, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	ds = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ae
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	co = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = co
	Fn9881(m, b+1264, b+448, b+432)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cq
	a0 = Fn10113(m, e+4119, 0)
	a = m.M
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = C
	ap = base.F64_convert_i32_u(a0)
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = ap
	a1 = Fn10113(m, e+4120, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(a1)
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = C
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cr
	Fn9881(m, b+1344, b+416, b+400)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	K = 2
	Fn9120(m, b+1264, K)
	a = m.M
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ct
	dt = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	i = g + base.I32_trunc_sat_f64_u(dt)
	a3 = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(a3)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = ap
	du = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = du
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(cu)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(K)
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	if L != 0 {
		goto m
	}
	a4 = Fn10115(m, 484368)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(a4)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = af
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cx
	Fn9394(m, b+1264, b+384, 2295960, b+368)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
n:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = v
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cB
	Fn9870(m, b+1264, b+352, b+336, b+320)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(ag)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = dv
	if uint32(base.I32_wrap_i64(ag)) < 3 {
		goto o
	}
	Fn10056(m, f)
	a = m.M
o:
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cD
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	dw = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ah
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cE
	Fn9881(m, b+1264, b+304, b+288)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cG
	a8 = Fn10113(m, e+4125, f)
	a = m.M
	ai = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ai
	aq = base.F64_convert_i32_u(a8)
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = aq
	a9 = Fn10113(m, e+4126, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ai
	ar = base.F64_convert_i32_u(a9)
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = ar
	N = 4
	Fn9120(m, b+1264, N)
	a = m.M
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cI
	dx = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	h = g + base.I32_trunc_sat_f64_u(dx)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 101056963
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4692064166708510720
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = aq
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = ar
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(N)
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	if O != 0 {
		goto p
	}
	ba = Fn10115(m, 484400)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(ba)
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cL
	Fn9394(m, b+1264, b+272, 2296032, b+256)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
q:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = x
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cP
	Fn9870(m, b+1264, b+240, b+224, b+208)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cR
	bd = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if bd == 0 {
		goto r
	}
	cS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cV
	Fn9166(m, b+1264, b+192, 484320, b+176, 4338024, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cZ
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	dy = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ak
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	Fn9881(m, b+1264, b+160, b+144)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c2
	bg = Fn10113(m, e+4128, 0)
	a = m.M
	D = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = D
	as = base.F64_convert_i32_u(bg)
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = as
	bh = Fn10113(m, e+4129, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(bh)
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = D
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c3
	Fn9881(m, b+1264, b+128, b+112)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c5
	P = 2
	Fn9120(m, b+1264, P)
	a = m.M
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c7
	dz = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	j = g + base.I32_trunc_sat_f64_u(dz)
	bj = 6
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(bj)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = as
	dA = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = dA
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(c8)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(P)
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
	if Q != 0 {
		goto s
	}
	bk = Fn10115(m, 484448)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(bk)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = db
	Fn9394(m, b+1264, b+96, 2296104, b+80)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
t:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = A
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	de = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = df
	Fn9870(m, b+1264, b+64, b+48, b+32)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dh
	bn = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if bn == 0 {
		goto u
	}
	di = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b))) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dl
	Fn9166(m, b+1264, b+16, 484304, b, 4338096, 1)
	a = m.M
	bo = m.ExcPending
	if bo == 0 {
		am = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
		*(*int64)(unsafe.Add(a, uint32(l0))) = am
		m.G0 = b + 3504
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(G)
	goto d
u:
	Fn10017(m, 42, 96824)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 42, 96824)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn10017(m, 42, 96824)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 96824)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(J)
	goto k
m:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(L)
	goto n
p:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(O)
	goto q
s:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(Q)
	goto t
}
func Fn5706(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var aI, a, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, e, C, p, d int32
	var D, aT, aU, E, aV, q, aW, aX, aY, F, aZ, a0, a1, f, g, a2 int32
	var G, H, r, a3, a4, a5, I, a6, a7, a8, a9, ba, J, s, bb, bc int32
	var bd, K, be, bf, bg, L, bh, N, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, br, O, t, bs, bt, bu, bv, bw, bx int32
	var c, by, bz, bA, bB, bC, bD, u, bE, P, bF, bG, bH, bI, bJ, Q int64
	var R, bK, S, bL, bM, bN, bO, h, bP, bQ, bR, bS, i, T, U, bT int64
	var bU, bV, bW, bX, V, W, X, bY, Y, bZ, b0, v, Z, aa, b1, b2 int64
	var ab, ac, w, ad, l, j, x, ae, b3, b4, af, ag, ah, b5, b6, b7 int64
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ai, aj, ch, ak, ci, cj, ck int64
	var y, al, am, k, cl, z, an, cm, cn, A, ao, ap, co, cp, cq, cr int64
	var aq, ar, cs, ct, cu, cv, cw, cx, as, cy, cz, cA, cB, cC, cD, cE int64
	var cF, cG, cH, n, cI, cJ, cK, cL, cM, cN, cO, at, cP, cQ, cR, cS int64
	var au, av, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int64
	var o, c7, c8, c9, da, db, aw, dc, ax, ay, dd, de, df, dg, dh, di int64
	var dj, dk, dl, dm, az, dn, do, dp, dq, dr int64
	var ds, dt, du, aA, aB, dv, aC, dw, dx, aD, dy, B, dz, dA, aE, aF float64
	var dB, dC, aG, aH float64
	aI = m.G0
	a = aI - 3328
	m.G0 = a
	if 33030144 <= uint32(a+1280) {
		goto n
	}
	aJ = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aJ-(a+1280)) < 131073 {
		goto n
	}
	Fn8678(m, a+1280)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
n:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = c
	by = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bz
	Fn4509(m, a+1264, l1, a+848)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bD
	Fn5730(m, a+1248, l1, a+832, a+816)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = u
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = bE
	if u == 0 {
		goto o
	}
	if u != 7 {
		goto z
	}
	ds = *(*float64)(unsafe.Add(b, uint32(a)+1232))
	if base.I32_trunc_sat_f64_u(ds) == 0 {
		goto o
	}
z:
	aN = *(*int32)(unsafe.Add(b, _consts[13]))
	aO = Fn10113(m, aN+7679, l1)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1216)) = base.F64_convert_i32_u(aO)
	P = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = P
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bH
	Fn9892(m, a+1040, a+800, a+784)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bJ
	Fn10157(m, a+1232, a+768, 677704, 5152560)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = R
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = bK
	S = R & 4294967295
	if S == 72 {
		goto A
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bM
	Fn9115(m, a+1200, a+752)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bO
	Fn10116(m, a+736)
	b = m.M
A:
	aS = 0
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	dt = *(*float64)(unsafe.Add(b, uint32(a)+1216))
	C = base.I32_trunc_sat_f64_u(dt)
	p = e + C
	d = aS
b:
	if S != 72 {
		goto B
	}
	D = *(*int32)(unsafe.Add(b, uint32(p)))
	if D <= d {
		goto e
	}
	if uint32(D) <= uint32(d) {
		goto f
	}
	aT = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if uint32(aT) <= uint32(d) {
		goto f
	}
	aU = *(*int32)(unsafe.Add(b, uint32(p)+4))
	h = *(*int64)(unsafe.Add(b, uint32(e+aU+d<<3)))
	if h == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(h) {
		goto C
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = h
g:
	X = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = X
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = bY
	if base.I32_wrap_i64(X) != 0 {
		goto D
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = base.F64_convert_i32_u(C)
	Y = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = Y
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bZ
	Fn9424(m, a+1168, a+672, d)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
D:
	f = d + 1
h:
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = b0
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = v
	Z = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = Z
	aC = *(*float64)(unsafe.Add(b, uint32(a)+1184))
	g = base.I32_wrap_i64(Z)
	if uint32(g+-80) < 12 {
		x = v
		goto p
	}
	aa = 0
	if g == 72 {
		l = aa
		goto q
	}
	if g == 195 {
		l = aa
		goto q
	}
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = b2
	Fn9115(m, a+1040, a+656)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ab
	Fn10116(m, a+640)
	b = m.M
	dw = *(*float64)(unsafe.Add(b, uint32(a)+1168))
	G = base.I32_trunc_sat_f64_u(dw)
	w = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	ad = w & 4294967295
	if ad != 0 {
		goto r
	}
	if G != 0 {
		goto r
	}
	l = w
q:
	if g != 72 {
		x = l
		goto p
	}
	H = base.I32_trunc_sat_f64_u(aC)
	r = e + H
	a3 = *(*int32)(unsafe.Add(b, uint32(r)))
	if a3 == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(b, uint32(r)+8))
	if a4 == 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(b, uint32(r)+4))
	j = *(*int64)(unsafe.Add(b, uint32(e+a5)))
	if j == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(j) {
		goto E
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = j
j:
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aj
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = ch
	if base.I32_wrap_i64(aj) != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = base.F64_convert_i32_u(H)
	ak = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ak
	ci = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ci
	Fn9424(m, a+1104, a+624, 0)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
F:
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ck
	y = l
s:
	al = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = al
	if g != 72 {
		goto G
	}
	J = base.I32_trunc_sat_f64_u(aC)
	s = e + J
	bb = *(*int32)(unsafe.Add(b, uint32(s)))
	if uint32(bb) < 2 {
		goto d
	}
	bc = *(*int32)(unsafe.Add(b, uint32(s)+8))
	if uint32(bc) < 2 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(b, uint32(s)+4))
	k = *(*int64)(unsafe.Add(b, uint32(e+bd)+8))
	if k == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(k) {
		goto H
	}
	A = 1
	B = base.F64_reinterpret_i64(k)
t:
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = A
	*(*float64)(unsafe.Add(b, uint32(a)+1104)) = B
u:
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = cx
	L = 0
	as = y
I:
	if as != 0 {
		goto J
	}
	if L == 0 {
		goto K
	}
J:
	Fn10117(m)
	b = m.M
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = cz
	Fn9116(m, a+1040, a+432)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
K:
	N = *(*int32)(unsafe.Add(b, uint32(a)+1256))
	if N == 81 {
		goto L
	}
	if N != 72 {
		goto M
	}
	dz = *(*float64)(unsafe.Add(b, uint32(a)+1248))
	bi = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(dz))+12))
	if bi == 0 {
		goto N
	}
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cB
	Fn10157(m, a+1072, a+272, 296120, 5152632)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cH
	Fn9870(m, a+1040, a+256, a+240, a+224)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
O:
	dA = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = cM
	*(*float64)(unsafe.Add(b, uint32(a)+1104)) = dA
v:
	aw = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = aw
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = dc
	if base.I32_wrap_i64(aw) != 7 {
		goto P
	}
	dC = *(*float64)(unsafe.Add(b, uint32(a)+1088))
	if base.I32_trunc_sat_f64_u(dC) == 0 {
		d = f
		goto b
	}
P:
	aG = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	aH = *(*float64)(unsafe.Add(b, uint32(a)+1120))
	ay = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	if ay != 1 {
		goto Q
	}
	if ax != 1 {
		goto c
	}
	if base.F64_eq(aG, aH) != 0 {
		d = f
		goto b
	}
c:
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dm
	Fn10157(m, a+1040, a+32, 183536, 5152776)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = az
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = dn
	if base.I32_wrap_i64(az) == 0 {
		goto w
	}
	do = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a))) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dr
	Fn9166(m, a+1040, a+16, 268120, a, 5152848, 1)
	b = m.M
	bv = m.ExcPending
	if bv == 0 {
		d = f
		goto b
	}
a:
	return
o:
	Fn10017(m, 42, 97192)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn10017(m, 42, 96824)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	W = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = W
	goto g
e:
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	if bV != 0 {
		goto R
	}
	dv = *(*float64)(unsafe.Add(b, uint32(a)+1200))
	if base.I32_trunc_sat_f64_u(dv) == 0 {
		goto S
	}
R:
	Fn10117(m)
	b = m.M
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bX
	Fn9116(m, a+1040, a+688)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
S:
	V = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(b, uint32(l0))) = V
	m.G0 = a + 3328
	return
B:
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bQ
	Fn9207(m, a+1040, a+720)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = bS
	du = *(*float64)(unsafe.Add(b, uint32(a)+1200))
	q = e + base.I32_trunc_sat_f64_u(du)
	aW = *(*int32)(unsafe.Add(b, uint32(q)))
	if uint32(aW) < 3 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if uint32(aX) <= 2 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(b, uint32(q)+4))
	i = *(*int64)(unsafe.Add(b, uint32(e+aY)+16))
	if i == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(i) {
		goto T
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = i
l:
	U = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	if 1 < uint64(U+-1) {
		goto U
	}
	aA = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) != 1 {
		f = d
		goto h
	}
	goto e
C:
	if h&4398046511104 != 0 {
		E = a + 1040
		*(*int64)(unsafe.Add(b, uint32(E)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
k:
	T = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = T
	goto l
T:
	if i&4398046511104 != 0 {
		F = a + 1008
		*(*int64)(unsafe.Add(b, uint32(F)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1008)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto l
U:
	if U == 0 {
		f = d
		goto h
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bU
	aZ = Fn10003(m, a+704)
	b = m.M
	if aZ == 0 {
		f = d
		goto h
	}
	goto e
i:
	ai = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = ai
	goto j
r:
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ca
	Fn9207(m, a+1136, a+608)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ce
	Fn9207(m, a+1040, a+592)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = cg
	L = base.B2i32(ad == 0) | base.B2i32(G != 0)
	as = w
	goto I
p:
	if g&-129 != 67 {
		goto V
	}
	ae = 1
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ae
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = b4
	af = 0
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ae
	Fn9060(m, a+1120, a+544, a+528)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	y = x
	goto s
E:
	if j&4398046511104 != 0 {
		I = a + 1040
		*(*int64)(unsafe.Add(b, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto j
V:
	ag = 0
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ag
	ah = 1
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ah
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ah
	Fn9878(m, a+1040, a+576, a+560)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = b8
	y = x
	goto s
G:
	if g&-129 != 67 {
		goto W
	}
	ao = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = ao
	ap = 1
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ap
	co = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ap
	Fn9060(m, a+1040, a+480, a+464)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = cr
	goto u
d:
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = base.F64_convert_i32_u(J)
	an = 72
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = an
	cm = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = cm
	Fn9424(m, a+1040, a+448, 1)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	dy = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	A = cn
	B = dy
	goto t
H:
	if k&4398046511104 == 0 {
		goto X
	}
	K = a + 1040
	*(*int64)(unsafe.Add(b, uint32(K)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	dx = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	z = cl
	aD = dx
Y:
	if base.I32_wrap_i64(z) != 0 {
		A = z
		B = aD
		goto t
	}
	goto d
X:
	z = int64(uint64(k)>>43) & 255
	aD = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto Y
W:
	aq = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = aq
	ar = 1
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ar
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ar
	Fn9878(m, a+1040, a+512, a+496)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = cv
	goto u
x:
	dB = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	db = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = db
	*(*float64)(unsafe.Add(b, uint32(a)+1104)) = dB
	goto v
m:
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = o
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = da
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = o
	Fn9626(m, a+1040, a+320, a+304, a+288)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto x
M:
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cY
	Fn10157(m, a+1056, a+160, 296120, 6279864)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c4
	Fn9870(m, a+1040, a+144, a+128, a+112)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = c6
	goto v
L:
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cO
	Fn8778(m, a+880, a+416)
	b = m.M
	at = *(*int64)(unsafe.Add(b, uint32(a)+888))
	if 1 < uint64(at+-1) {
		goto Z
	}
	aE = *(*float64)(unsafe.Add(b, uint32(a)+880))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) == 1 {
		goto y
	}
	goto m
N:
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = n
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = n
	Fn8725(m, a+1040, a+208, a+192, a+176)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto O
y:
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = cS
	Fn10157(m, a+1040, a+384, 296120, 5152704)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = au
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cW
	Fn9870(m, a+1040, a+368, a+352, a+336)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto x
Z:
	if at == 0 {
		goto m
	}
	cP = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = cQ
	bm = Fn10003(m, a+400)
	b = m.M
	if bm == 0 {
		goto m
	}
	goto y
Q:
	O = base.I32_wrap_i64(ax)
	t = base.I32_wrap_i64(ay)
	if t&-129 != 67 {
		goto aa
	}
	if O&-129 == 67 {
		goto ab
	}
aa:
	if t != O {
		goto c
	}
	if t != 4 {
		goto ac
	}
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = dg
	bs = Fn10146(m, a+96, a+80)
	b = m.M
	if bs == 0 {
		d = f
		goto b
	}
	goto c
ab:
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = dk
	bt = Fn10130(m, a+64, a+48)
	b = m.M
	if bt != 0 {
		d = f
		goto b
	}
	goto c
ac:
	if base.I32_trunc_sat_f64_u(aG) == base.I32_trunc_sat_f64_u(aH) {
		d = f
		goto b
	}
	goto c
	goto w
}
func Fn5784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var au, a, av, aw, ax, ay, az, aA, aB, aC, aD, x, aE, aF, aG, y int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var h, g, z, n, d, A, aX, aY, B, aZ, o, a0, a1, a2, C, D int32
	var a3, a4, a5, i, j, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj int32
	var c, bk, bl, bm, bn, bo, bp, E, bq, br, bs, F, bt, bu, p, G int64
	var H, I, J, bv, bw, bx, by, k, bz, bA, bB, bC, bD, bE, bF, bG int64
	var bH, bI, K, bJ, bK, L, N, q, r, bL, bM, bN, bO, bP, bQ, O int64
	var P, Q, R, bR, bS, bT, bU, l, bV, bW, bX, bY, bZ, b0, b1, b2 int64
	var b3, b4, b5, b6, S, b7, T, U, b8, b9, ca, cb, e, cc, cd, f int64
	var V, W, ce, cf, cg, ch, ci, X, Y, cj, Z, ck, s, t, aa, cl int64
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int64
	var cC, cD, cE, ab, ac, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, ad int64
	var cP, ae, cQ, cR, af, cS, ag, ah, cT, cU, cV, cW, ai, aj, cX, cY int64
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, ak, c9, u, v, da, db int64
	var dc, dd, de, df, dg, dh, di, dj int64
	var dk, al, am, dl, an, ao, dm, w, dn, ap, aq, do, dp, ar, as, at float64
	var dq, dr float64
	au = m.G0
	a = au - 3312
	m.G0 = a
	if 33030144 <= uint32(a+1264) {
		goto l
	}
	av = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(av-(a+1264)) < 131073 {
		goto l
	}
	Fn8678(m, a+1264)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
l:
	c = 0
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
	bk = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bl
	Fn10157(m, a+1248, a+928, 183536, 5328600)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bn
	Fn5774(m, l0, l1, a+912)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bp
	Fn10157(m, a+1024, a+896, 430584, 5328672)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = E
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = bq
	if base.I32_wrap_i64(E) != 72 {
		goto s
	}
	aA = *(*int32)(unsafe.Add(b, _consts[1]))
	dk = *(*float64)(unsafe.Add(b, uint32(a)+1248))
	aB = *(*int32)(unsafe.Add(b, uint32(aA+base.I32_trunc_sat_f64_u(dk))))
	am = base.F64_convert_i32_u(aB)
t:
	if base.F64_ne(am, float64(0)) != 0 {
		goto b
	}
c:
	m.G0 = a + 3312
	return
a:
	return
b:
	bt = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bu
	Fn10157(m, a+1216, a+864, 430584, 5328744)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	if p == 0 {
		goto m
	}
	dl = *(*float64)(unsafe.Add(b, uint32(a)+1216))
	x = base.I32_trunc_sat_f64_u(dl)
	if p != 7 {
		goto u
	}
	if x == 0 {
		goto m
	}
u:
	aE = 0
	aF = *(*int32)(unsafe.Add(b, _consts[13]))
	aG = Fn10113(m, aF+7868, aE)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1200)) = base.F64_convert_i32_u(aG)
	y = base.I32_wrap_i64(p)
	if y == 81 {
		goto v
	}
	if y != 72 {
		goto w
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(b, _consts[1]))
	aJ = *(*int32)(unsafe.Add(b, uint32(aI+x)+12))
	if aJ == aH {
		goto x
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = G
	Fn10157(m, a+1136, a+704, 266656, 5328888)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = I
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = by
	Fn9870(m, a+1168, a+688, a+672, a+656)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
y:
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = bG
n:
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = b6
	Fn10157(m, a+1024, a+528, 430584, 5329032)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = S
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = b7
	T = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = T
	dm = *(*float64)(unsafe.Add(b, uint32(a)+1216))
	U = S & 4294967295
	if U == 72 {
		goto z
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = b9
	Fn9115(m, a+1200, a+512)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = cb
	Fn10116(m, a+496)
	b = m.M
z:
	aW = 0
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	g = h + l1
	z = base.I32_trunc_sat_f64_u(dm)
	n = h + z
	w = base.F64_convert_i32_u(l1)
	d = aW
o:
	if U != 72 {
		goto A
	}
	A = *(*int32)(unsafe.Add(b, uint32(n)))
	if A <= d {
		goto d
	}
	if uint32(A) <= uint32(d) {
		goto e
	}
	aX = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if uint32(aX) <= uint32(d) {
		goto e
	}
	aY = *(*int32)(unsafe.Add(b, uint32(n)+4))
	e = *(*int64)(unsafe.Add(b, uint32(h+aY+d<<3)))
	if e == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(e) {
		goto B
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = e
f:
	Y = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = Y
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = cj
	if base.I32_wrap_i64(Y) != 0 {
		goto C
	}
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = base.F64_convert_i32_u(z)
	Z = 72
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = Z
	ck = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ck
	Fn9424(m, a+1152, a+432, d)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
C:
	i = a + 1152
	j = d + 1
g:
	s = *(*int64)(unsafe.Add(b, uint32(i)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = s
	t = *(*int64)(unsafe.Add(b, uint32(i)))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = s
	Fn10157(m, a+1024, a+416, 111688, 5329104)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aa
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = w
	cm = int64(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[51]))))
	dp = *(*float64)(unsafe.Add(b, uint32(g)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(b, uint32(a)+1088)) = dp
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = cm
	if aa&4294967167 != 67 {
		goto D
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = co
	Fn10157(m, a+1072, a+320, 183536, 5329176)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cq
	Fn10157(m, a+1056, a+304, 111688, 5329248)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cw
	Fn9870(m, a+1024, a+288, a+272, a+256)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cy
E:
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cO
	Fn10157(m, a+1024, a+240, 111688, 5329464)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ad
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = 2
	if ad&4294967167 != 67 {
		goto F
	}
	ar = float64(0)
G:
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = ar
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	if 1 < uint64(ae+-1) {
		goto H
	}
	as = *(*float64)(unsafe.Add(b, uint32(a)+1232))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) == 1 {
		goto h
	}
p:
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1152)) = w
	ak = int64(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[51]))))
	dr = *(*float64)(unsafe.Add(b, uint32(g)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(b, uint32(a)+1136)) = dr
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ak
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c9
	Fn10157(m, a+1024, a+80, 185856, 5329680)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = u
	da = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = db
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	dc = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a))) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dh
	Fn9933(m, a+1024, a+64, a+48, a+32, a+16, a)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(l0))) = dj
	d = j
	goto o
I:
	if base.I32_wrap_i64(F) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(al) == 0 {
		goto c
	}
	goto b
s:
	br = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bs
	Fn9872(m, a+1024, a+880)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	F = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	if F != 1 {
		goto I
	}
	am = al
	goto t
q:
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = b2
	goto n
i:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = l
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = l
	Fn9629(m, a+1024, a+752, a+736, a+720)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = b0
	goto q
m:
	Fn10017(m, 42, 97192)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	O = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = O
	Fn10157(m, a+1088, a+592, 266656, 6285912)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = Q
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bU
	Fn9870(m, a+1184, a+576, a+560, a+544)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto n
v:
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bI
	Fn8778(m, a+992, a+848)
	b = m.M
	K = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	if 1 < uint64(K+-1) {
		goto J
	}
	an = *(*float64)(unsafe.Add(b, uint32(a)+992))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) == 1 {
		goto r
	}
	goto i
x:
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = k
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = k
	Fn9195(m, a+1024, a+640, a+624, a+608)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = bE
	goto y
r:
	L = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = L
	Fn10157(m, a+1024, a+816, 266656, 5328960)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = q
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bO
	Fn9870(m, a+1024, a+800, a+784, a+768)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = bQ
	goto q
J:
	if K == 0 {
		goto i
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bK
	aN = Fn10003(m, a+832)
	b = m.M
	if aN == 0 {
		goto i
	}
	goto r
e:
	X = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = X
	goto f
d:
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	if cg != 0 {
		goto K
	}
	do = *(*float64)(unsafe.Add(b, uint32(a)+1200))
	if base.I32_trunc_sat_f64_u(do) == 0 {
		goto c
	}
K:
	Fn10117(m)
	b = m.M
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ci
	Fn9116(m, a+1024, a+448)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto c
A:
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = cd
	Fn9207(m, a+1120, a+480)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	dn = *(*float64)(unsafe.Add(b, uint32(a)+1200))
	o = h + base.I32_trunc_sat_f64_u(dn)
	a0 = *(*int32)(unsafe.Add(b, uint32(o)))
	if uint32(a0) < 3 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if uint32(a1) <= 2 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(o)+4))
	f = *(*int64)(unsafe.Add(b, uint32(h+a2)+16))
	if f == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(f) {
		goto L
	}
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = f
k:
	W = *(*int64)(unsafe.Add(b, uint32(a)+952))
	if 1 < uint64(W+-1) {
		goto M
	}
	ap = *(*float64)(unsafe.Add(b, uint32(a)+944))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) != 1 {
		i = a + 1120
		j = d
		goto g
	}
	goto d
B:
	if e&4398046511104 != 0 {
		B = a + 1024
		*(*int64)(unsafe.Add(b, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto f
j:
	V = 0
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = V
	goto k
L:
	if f&4398046511104 != 0 {
		C = a + 944
		*(*int64)(unsafe.Add(b, uint32(C)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto k
M:
	D = a + 1120
	if W == 0 {
		i = D
		j = d
		goto g
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = cf
	a3 = Fn10003(m, a+464)
	b = m.M
	if a3 == 0 {
		i = D
		j = d
		goto g
	}
	goto d
D:
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = cA
	Fn10157(m, a+1024, a+400, 186552, 5329320)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = cE
	Fn10157(m, a+1024, a+384, 111688, 5329392)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = ac
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ab
	Fn9870(m, a+1024, a+368, a+352, a+336)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cK
	goto E
F:
	ar = float64(1)
	goto G
h:
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1152)) = w
	af = int64(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[51]))))
	dq = *(*float64)(unsafe.Add(b, uint32(g)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(b, uint32(a)+1136)) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = af
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cS
	Fn10157(m, a+1024, a+208, 187624, 5329536)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = ag
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cW
	Fn10157(m, a+1024, a+192, 128088, 5329608)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = aj
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aj
	Fn9924(m, a+1024, a+176, a+160, a+144, a+128, a+112, a+96)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(l0))) = c8
	d = j
	goto o
H:
	if ae == 0 {
		goto p
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cR
	be = Fn10003(m, a+224)
	b = m.M
	if be == 0 {
		goto p
	}
	goto h
	goto h
}
func Fn7124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aa, b, ab, ac, i, j, d, f, ad, h, g, ae, af, ag, k, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, l, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, n, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, o, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var c, p, q, bd, be, r, bf, bg, s, bh, bi, bj, bk, t, u, bl int64
	var bm, bn, bo, bp, bq, br, bs, bt, bu, v, bv, bw, bx, by, bz, bA int64
	var bB, bC, bD, bE, bF, w, bG, bH, x, bI, bJ, bK, bL, y, z, bM int64
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, A, bW, bX, bY, bZ, b0, b1 int64
	var b2, b3, b4, b5, b6, B, b7, b8, C, b9, ca, cb, cc, cd, ce, cf int64
	var cg, ch, ci, cj, D, E, F, ck, cl, cm, cn, co, cp, cq, cr, cs int64
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, G, cC, cD, cE, cF, cG, cH int64
	var cI, H, I, cJ, cK, J, cL, cM, K, L, e, cN, cO, cP, N, O int64
	var cQ, cR, P, cS, cT, Q, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int64
	var c4, c5, c6, c7, R, c8, c9, da, db, dc, dd, de, df, dg, S, T int64
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, U, dr, ds, dt, du, dv int64
	var dw, dx, dy, dz, dA, dB, dC, dD, V int64
	var dE, dF, dG, W, X, Y, Z float64
	aa = m.G0
	b = aa - 3600
	m.G0 = b
	if 33030144 <= uint32(b+1552) {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ab-(b+1552)) < 131073 {
		goto d
	}
	Fn8678(m, b+1552)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
d:
	c = 0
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
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = 3
	d = Fn10114(m, l2, j)
	a = m.M
	f = i + d
	dE = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = dE
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < uint32(j) {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	dF = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = dF
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	bd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = be
	Fn10157(m, b+1536, b+1152, 139696, 5442864)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+1544))
	if h|128 != 195 {
		goto b
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	g = i + base.I32_trunc_sat_f64_u(dG)
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	switch ae + -17 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	case 4:
		goto l
	}
b:
	aR = *(*int32)(unsafe.Add(a, _consts[13]))
	aS = Fn10113(m, aR+7316, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(aS)
	L = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = L
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = e
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cP
	Fn6148(m, b+1424, b+224, aT, b+208, b+192, b+176)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = N
	O = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cR
	Fn9888(m, b+1392, b+160, b+144)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = W
	P = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(P)
	o = base.I32_wrap_i64(P)
	if uint32(o) < 3 {
		goto e
	}
	Fn10056(m, d)
	a = m.M
	if o != 72 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 1
	aW = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(W))))
	X = base.F64_convert_i32_u(aW)
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = X
	Z = X
m:
	if base.F64_eq(Z, float64(1)) != 0 {
		goto f
	}
g:
	c4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c7
	Fn10157(m, b+1488, b+112, 711616, 5445240)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[13]))
	a2 = Fn10113(m, a1+7287, d)
	a = m.M
	R = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(a2)
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	db = *(*int64)(unsafe.Add(a, uint32(l5)))
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = da
	Fn9870(m, b+1296, b+96, b+80, b+64)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
c:
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bc == 0 {
		goto n
	}
	dC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dD
o:
	m.G0 = b + 3600
	return
a:
	return
p:
	dd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dg
	Fn10157(m, b+1504, b+816, 711600, 5444160)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = S
	T = 4693622174685069312
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = T
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	dk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dj
	Fn9870(m, b+1296, b+800, b+784, b+768)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = do
	Fn10157(m, b+1296, b+752, 711616, 5444232)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dq
	a7 = *(*int32)(unsafe.Add(a, _consts[13]))
	a8 = Fn10113(m, a7+7283, d)
	a = m.M
	U = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(a8)
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	du = *(*int64)(unsafe.Add(a, uint32(l5)))
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dt
	Fn9870(m, b+1296, b+736, b+720, b+704)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dx
	Fn10157(m, b+1520, b+688, 444216, 5444664)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dB
	Fn9881(m, b+1296, b+672, b+656)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto c
k:
	if h != 195 {
		goto q
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	n = aB
r:
	switch n&65535 + -79 {
	case 0:
		goto s
	default:
		goto b
	case 4:
		goto t
	}
j:
	if h != 195 {
		goto u
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	l = aq
v:
	if l != 76 {
		goto b
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = w
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bH
	x = 4681479168267911168
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = w
	as = Fn10130(m, b+640, b+624)
	a = m.M
	if as == 0 {
		goto b
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bL
	Fn10157(m, b+1504, b+608, 711600, 5443656)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = y
	z = 4694360221865213952
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = z
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bO
	Fn9870(m, b+1296, b+592, b+576, b+560)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bT
	Fn10157(m, b+1296, b+544, 711616, 5443728)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bV
	aw = *(*int32)(unsafe.Add(a, _consts[13]))
	ax = Fn10113(m, aw+7282, d)
	a = m.M
	A = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(ax)
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bY
	Fn9870(m, b+1296, b+528, b+512, b+496)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b2
	Fn10157(m, b+1520, b+480, 444216, 5444088)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b6
	Fn9881(m, b+1296, b+464, b+448)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
l:
	if h != 195 {
		goto w
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	k = af
x:
	if k != 67 {
		goto b
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = r
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bg
	s = 4681570977488830464
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	ah = Fn10130(m, b+432, b+416)
	a = m.M
	if ah == 0 {
		goto b
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bk
	Fn10157(m, b+1504, b+400, 711600, 5442936)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = t
	u = 4693622380843499520
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = u
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bn
	Fn9870(m, b+1296, b+384, b+368, b+352)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bs
	Fn10157(m, b+1296, b+336, 711616, 5443008)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bu
	al = *(*int32)(unsafe.Add(a, _consts[13]))
	am = Fn10113(m, al+7279, d)
	a = m.M
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(am)
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	by = *(*int64)(unsafe.Add(a, uint32(l5)))
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bx
	Fn9870(m, b+1296, b+320, b+304, b+288)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bB
	Fn10157(m, b+1520, b+272, 444216, 5443584)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bF
	Fn9881(m, b+1296, b+256, b+240)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
w:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	k = ag
	goto x
u:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	l = ar
	goto v
q:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	n = aC
	goto r
t:
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = J
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cM
	K = 4681756794953924608
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = J
	aQ = Fn10130(m, b+848, b+832)
	a = m.M
	if aQ != 0 {
		goto p
	}
	goto b
s:
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = B
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = b8
	C = 4693597023356583936
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = B
	aD = Fn10130(m, b+1136, b+1120)
	a = m.M
	if aD == 0 {
		goto b
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cc
	Fn10157(m, b+1504, b+1104, 441920, 5444736)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ce
	Fn10157(m, b+1472, b+1088, 128088, 5444808)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	if cf&4294967167 != 67 {
		goto y
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ch
z:
	D = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = 4694360634182074368
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = 0
	Fn10143(m, b+1440, 3, b+1216)
	a = m.M
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cn = *(*int64)(unsafe.Add(a, uint32(l5)))
	co = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cm
	Fn9870(m, b+1296, b+1056, b+1040, b+1024)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cr
	Fn10157(m, b+1520, b+1008, 444216, 5444880)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cv
	Fn9881(m, b+1296, b+992, b+976)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cz
	Fn10157(m, b+1296, b+960, 711616, 5444952)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cB
	aL = *(*int32)(unsafe.Add(a, _consts[13]))
	aM = Fn10113(m, aL+7286, d)
	a = m.M
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(aM)
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cF = *(*int64)(unsafe.Add(a, uint32(l5)))
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cE
	Fn9870(m, b+1296, b+944, b+928, b+912)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cI
	Fn10157(m, b+1296, b+896, 444216, 5445096)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = H
	cJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cK
	Fn9881(m, b+1296, b+880, b+864)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto c
y:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cj
	Fn9072(m, b+1296, b+1072)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto z
f:
	cU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cX
	Fn10157(m, b+1488, b+48, 711600, 5445168)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	c1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b))) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c0
	Fn9870(m, b+1296, b+32, b+16, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto c
A:
	if base.I32_wrap_i64(Q) != 1 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(Y) != 1 {
		goto g
	}
	goto f
e:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cT
	Fn9872(m, b+1520, b+128)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	if Q != 1 {
		goto A
	}
	Z = Y
	goto m
n:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto o
}
func Fn7795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ad, b, ae, af, ag, g, h, d, ah, ai, aj, r, ak, al, am, an int32
	var s, ao, t, ap, aq, ar, as, u, at, v, au, av, aw, ax, w, x int32
	var ay, y, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, z, aS, aT, aU, aV, aW, aX, aY int32
	var c, aZ, a0, A, a1, a2, B, C, D, a3, a4, E, a5, a6, F, a7 int64
	var a8, a9, i, ba, bb, bc, bd, be, bf, bg, G, bh, bi, H, bj, bk int64
	var bl, j, bm, bn, bo, bp, bq, br, bs, I, bt, bu, J, bv, bw, bx int64
	var k, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int64
	var bN, bO, bP, K, L, n, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int64
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, N, O, o, b9, ca, cb, cc int64
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, P int64
	var Q, p, R, cs, ct, cu, cv, cw, cx, cy, cz, S, cA, cB, T, cC int64
	var cD, U, cE, cF, cG, cH, V, W, X, f, Y, Z, aa, cI, cJ, cK int64
	var cL, cM, cN, cO, l, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int64
	var c0, c1, e, c2, c3, c4, c5, c6, c7, c8, ab, ac, q, c9, da, db int64
	var dc, dd, de, df, dg int64
	var dh, di, dj, dk, dl, dm float64
	ad = m.G0
	b = ad - 3792
	m.G0 = b
	if 33030144 <= uint32(b+1728) {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+1728)) < 131073 {
		goto d
	}
	Fn8678(m, b+1728)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	c = 0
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
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a0
	Fn10157(m, b+1712, b+928, 97528, 4389432)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+1720))
	if g|128 != 195 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	dh = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	d = h + base.I32_trunc_sat_f64_u(dh)
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	switch ah + -3 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	case 3:
		goto j
	case 6:
		goto k
	}
b:
	cC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cD
	Fn10157(m, b+3776, b+96, 97528, 4390080)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	U = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = dl
	if U&4294967167 != 67 {
		goto l
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cF
m:
	V = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = W
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = 4692462189917765632
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = X
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = f
	Fn10143(m, b+1680, 3, b+1008)
	a = m.M
	Y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = f
	Z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = f
	aa = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cJ
	Fn9118(m, b+992, b+64, b+48, b+32, b+16)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b))) = cL
	Fn10015(m, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	m.G0 = b + 3792
	return
n:
	z = h + l2
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(z)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cM
	dm = *(*float64)(unsafe.Add(a, uint32(z)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = dm
	cN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cO
	Fn10157(m, b+1680, b+880, 317016, 4389936)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = l
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cS
	Fn9870(m, b+1664, b+864, b+848, b+832)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if cT&4294967167 != 67 {
		goto o
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = cV
p:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c1
	Fn10157(m, b+1632, b+800, 368, 4390008)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c3
	Fn8818(m, b+1616, b+784, b+768, b+752)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if c4&4294967167 != 67 {
		goto q
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = c6
r:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ac
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = 0
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = 4672772685443366912
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = 4672774884466622464
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = q
	Fn10143(m, b+1584, 5, b+1072)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aY == 0 {
		goto s
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = de
	Fn10004(m, l0, b+720, b+704)
	a = m.M
	goto c
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
u:
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = S
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cB
	T = 4684398371639656448
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = S
	aN = Fn10130(m, b+912, b+896)
	a = m.M
	if aN != 0 {
		goto n
	}
	goto b
e:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cm
	Fn10157(m, b+1632, b+576, 368, 4389864)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if cn&4294967167 != 67 {
		goto v
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = cp
w:
	P = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = Q
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = p
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = R
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = p
	Fn10143(m, b+1600, 5, b+1200)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM == 0 {
		goto x
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cx
	Fn10004(m, l0, b+544, b+528)
	a = m.M
	goto c
y:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ci
	Fn9072(m, b+3776, b+592)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto e
f:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b3
	Fn10157(m, b+1632, b+400, 45288, 4389720)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if b4&4294967167 != 67 {
		goto z
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = b6
A:
	N = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = O
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = 0
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = 4692461915039858688
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4672774884466622464
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = o
	Fn10143(m, b+1600, 5, b+1296)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI == 0 {
		goto B
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ce
	Fn10004(m, l0, b+368, b+352)
	a = m.M
	goto c
C:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bZ
	Fn9072(m, b+3776, b+416)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto f
g:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bK
	Fn10157(m, b+1632, b+224, 368, 4389576)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if bL&4294967167 != 67 {
		goto D
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = bN
E:
	K = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = L
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = 0
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = 4692461502722998272
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = 4692461777600905216
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = n
	Fn10143(m, b+1600, 5, b+1392)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aE == 0 {
		goto F
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bV
	Fn10004(m, l0, b+192, b+176)
	a = m.M
	goto c
G:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bG
	Fn9072(m, b+3776, b+240)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto g
j:
	if g != 195 {
		goto H
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	w = aw
I:
	x = w & 65535
	if x == 97 {
		goto u
	}
	if x != 111 {
		goto b
	}
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = I
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bu
	J = 4692461227845091328
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = I
	ay = Fn10130(m, b+688, b+672)
	a = m.M
	if ay == 0 {
		goto b
	}
	y = h + l2
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(y)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bv
	dk = *(*float64)(unsafe.Add(a, uint32(y)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = dk
	bw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bx
	Fn10157(m, b+1680, b+656, 317016, 4389792)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = k
	by = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bB
	Fn9870(m, b+1664, b+640, b+624, b+608)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if bC&4294967167 != 67 {
		goto y
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = bE
	goto e
k:
	if g != 195 {
		goto J
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	u = ar
K:
	if u != 111 {
		goto b
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = G
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bi
	H = 4692460952967184384
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = G
	at = Fn10130(m, b+512, b+496)
	a = m.M
	if at == 0 {
		goto b
	}
	v = h + l2
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(v)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bj
	dj = *(*float64)(unsafe.Add(a, uint32(v)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = dj
	bk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bl
	Fn10157(m, b+1680, b+480, 317016, 4389648)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bp
	Fn9870(m, b+1664, b+464, b+448, b+432)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if bq&4294967167 != 67 {
		goto C
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = bs
	goto f
h:
	if g != 195 {
		goto L
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	s = am
M:
	if s != 101 {
		goto b
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = E
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a6
	F = 4689173275761180672
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = E
	ao = Fn10130(m, b+336, b+320)
	a = m.M
	if ao == 0 {
		goto b
	}
	t = h + l2
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(t)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = a7
	di = *(*float64)(unsafe.Add(a, uint32(t)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = di
	a8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a9
	Fn10157(m, b+1680, b+304, 317016, 4389504)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bd
	Fn9870(m, b+1664, b+288, b+272, b+256)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if be&4294967167 != 67 {
		goto G
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = bg
	goto g
i:
	if g != 195 {
		goto N
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	r = ai
O:
	if r != 114 {
		goto b
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = A
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a2
	B = 4692012352223051776
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	ak = Fn10130(m, b+160, b+144)
	a = m.M
	if ak == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al == 0 {
		goto t
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = C
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	Fn10004(m, l0, b+128, b+112)
	a = m.M
	goto c
N:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	r = aj
	goto O
L:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	s = an
	goto M
J:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	u = as
	goto K
H:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	w = ax
	goto I
D:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bP
	Fn9072(m, b+3776, b+208)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto E
F:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bX
	goto c
z:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b8
	Fn9072(m, b+3776, b+384)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto A
B:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cg
	goto c
v:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cr
	Fn9072(m, b+3776, b+560)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto w
x:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cz
	goto c
l:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cH
	Fn9072(m, b+1056, b+80)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto m
o:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cX
	Fn9072(m, b+3776, b+816)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto p
q:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c8
	Fn9072(m, b+3776, b+736)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto r
s:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dg
	goto c
}
func Fn9005(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	x = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = y
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	Fn8774(m, b+672, b+464, b+448)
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
	A = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = A
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = z
	Fn9303(m, b+656, b+432, b+416, 344506837)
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
	bb = Fn9235(m, b+368)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = C
	D = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = D
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(bb+i)+16)))
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = D
	Fn8774(m, b+672, b+352, b+336)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_eq(bG, float64(0)) != 0 {
		goto b
	}
	E = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = F
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = F
	Fn9303(m, b+672, b+320, b+304, 378559351)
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
	Fn10017(m, 42, 3936)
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
	Fn10017(m, 42, 3936)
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
	bA = Fn9235(m, b)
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
	Fn10017(m, 42, 3936)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn10017(m, 42, 3936)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn10017(m, 42, 3936)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 45, 3248)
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
	Fn9062(m, b+672, b+400)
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
	Fn9062(m, b+672, b+384)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	d = ag
	goto g
b:
	G = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = H
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	Fn8774(m, b+672, b+272, b+256)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_eq(bH, float64(0)) != 0 {
		goto d
	}
	I = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = I
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = J
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	Fn9303(m, b+672, b+240, b+224, -2091850227)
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
	bf = Fn10003(m, b+288)
	a = m.M
	if bf != 0 {
		goto p
	}
	goto b
d:
	K = 4659079367631044608
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = L
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	Fn8774(m, b+672, b+192, b+176)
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
	N = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = N
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = O
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	Fn8774(m, b+528, b+160, b+144)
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
	P = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = P
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Q
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	Fn8774(m, b+672, b+128, b+112)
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
	j = *(*int32)(unsafe.Add(a, _consts[1]))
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
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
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
	bi = Fn10003(m, b+208)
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
	R = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = S
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	Fn9303(m, b+672, b+96, b+80, 1217607948)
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
	bn = Fn10003(m, b+64)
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
	Fn9322(m, b+672, b+48, b+32)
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
	bs = Fn9235(m, b+16)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = o & 7
	*(*uint8)(unsafe.Add(a, uint32(i+bs)+16)) = uint8(bu)
N:
	Fn10017(m, 42, 3976)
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
