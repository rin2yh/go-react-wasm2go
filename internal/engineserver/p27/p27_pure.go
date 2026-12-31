package p27

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p26"
	"math"
	"unsafe"
)

func Fn84(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aR, b, aS, aT, o, h, aU, aV, c, Q, s, aW, aX, aY, R, S int32
	var T, U, t, aZ, u, v, a0, a1, a2, a3, a4, a5, j, a6, a7, V int32
	var W, X, w, a8, x, y, a9, ba, bb, bc, bd, be, k, bf, bg, bh int32
	var bi, Y, Z, aa, z, bj, A, B, bk, bl, bm, bn, bo, bp, l, ab int32
	var ac, ad, C, bq, D, E, br, bs, i, ae, F, bt, G, af, bu, bv int32
	var bw, bx, by, ag, bz, bA, bB, ah, bC, bD, bE, ai, aj, bF, ak, al int32
	var H, p, bG, bH, bI, bJ, q, bK, bL, r, am, an, ao, d, bM, ap int32
	var bN, bO, e, bP, n, I, aq, J, bQ, bR, bS, K, L, N, bT, bU int32
	var ar, as, bV, bW, bX, at, bY, bZ, b0, b1 int32
	var f, b2, O, b3, b4, au, g, av, aw, b5, b6, b7, b8, b9, ax, ca int64
	var cb, ay, cc, cd, ce, cf, az, cg, ch, ci, cj, ck, cl, aA, cm, cn int64
	var aB, co, cp, aC, cq, cr, cs, ct, aD, cu, aE, aF, cv, cw, cx, cy int64
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, aG, aH, cK, aI, cL int64
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, aJ, cW, cX, cY, cZ, c0 int64
	var c1, c2, c3, c4, c5, c6, aK int64
	var c7, c8, c9, aL, da, db, dc, dd, de, df, aM, P, dg, dh, aN, aO float64
	var di, aP, dj, aQ, dk, dl, dm float64
	aR = m.G0
	b = aR - 4656
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aS-(b+560)) < 131073 {
		goto h
	}
	Fn465(m, b+560)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
	b2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if b2&4294967167 != 67 {
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	o = base.I32_wrap_i64(O)
	if o != 33 {
		goto o
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b4
	h = b + 480
	aU = 0
	aV = m.G0
	c = aV - 48
	m.G0 = c
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	c7 = *(*float64)(unsafe.Add(a, uint32(b+432)))
	s = Q + base.I32_trunc_sat_f64_u(c7)
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if aW == aU {
		goto p
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aX != 0 {
		goto q
	}
p:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = au
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = au
c:
	aw = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aw
	b5 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b5
	R = base.I32_wrap_i64(aw)
	if R == 33 {
		goto r
	}
	if R != 6 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665131079630323712
i:
	m.G0 = c + 48
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b9
	S = b + 416
	T = 7664
	U = 6
	ax = *(*int64)(unsafe.Add(a, uint32(S)+8))
	if ax&-129 == 67 {
		goto t
	}
	j = 0
d:
	aL = base.F64_convert_i32_s(j)
u:
	if base.F64_eq(aL, float64(0)) != 0 {
		goto v
	}
	if o != 7 {
		goto w
	}
	da = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(da) == 0 {
		goto j
	}
w:
	ca = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cb
	Fn2092(m, b+2608, b+400, 76824, 1082376)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if ay == 0 {
		goto k
	}
	if ay != 7 {
		goto x
	}
	db = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	if base.I32_trunc_sat_f64_u(db) == 0 {
		goto k
	}
x:
	cc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cd
	Fn2092(m, b+544, b+384, 76824, 1082448)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cf
	V = b + 368
	W = 76952
	X = 6
	az = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if az&-129 == 67 {
		goto y
	}
	k = 0
e:
	if k == 0 {
		goto b
	}
k:
	cg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ch
	Fn2092(m, b+2608, b+352, 76824, 1082520)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cl
	Fn2092(m, b+528, b+336, 76752, 1082592)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+536))
	dd = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if 33030144 <= uint32(b+2608) {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bh-(b+2608)) < 131073 {
		goto l
	}
	Fn465(m, b+2608)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
l:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cn
	Y = b + 320
	Z = 76832
	aa = 4
	aB = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if aB&-129 == 67 {
		goto z
	}
	l = 0
f:
	if l == 0 {
		goto A
	}
	F = 195
	P = float64(0)
m:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 37
	bt = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	af = G + l1
	dg = *(*float64)(unsafe.Add(a, uint32(af)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = dg
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(af)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aD
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cu
	Fn2092(m, b+464, b+288, 76336, 1082664)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	Fn2092(m, b+512, b+272, 76240, 1082736)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cw
	Fn2092(m, b+464, b+256, 76840, 1082808)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if cx&4294967167 != 67 {
		ag = 0
		aN = float64(0)
		goto B
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cz
	Fn2092(m, b+464, b+240, 76840, 1082880)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	dh = *(*float64)(unsafe.Add(a, uint32(b)+464))
	ag = by
	aN = dh
B:
	cA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cB
	Fn2092(m, b+464, b+224, 76968, 1082952)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aO = float64(0)
	cC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if cC&4294967167 != 67 {
		ah = bt
		aP = aO
		goto C
	}
	cD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cE
	Fn2092(m, b+464, b+208, 76968, 1083024)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	di = *(*float64)(unsafe.Add(a, uint32(b)+464))
	ah = bB
	aP = di
C:
	cF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cG
	Fn2092(m, b+464, b+192, 76856, 1083096)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if cH&4294967167 != 67 {
		aQ = aO
		ai = 0
		goto D
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cJ
	Fn2092(m, b+464, b+176, 76856, 1083168)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	dj = *(*float64)(unsafe.Add(a, uint32(b)+464))
	aQ = dj
	ai = bE
D:
	aj = b + 496
	bF = 4
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[3]))))
	H = ak * 12
	p = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[4])))
	bG = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[5])))
	if uint32(bG) <= uint32(p) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[4]))) = p + al
	bH = *(*int32)(unsafe.Add(a, _consts[6]))
	bI = 7
	*(*uint8)(unsafe.Add(a, uint32(bH+int32(uint32(p)>>4)))) = uint8(bI)
	q = p
F:
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_convert_i32_u(q)
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[0]))
	r = bL + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(bF)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(bK)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	am = q + 16
	an = 2147483647
	if uint32(am) < uint32(an) {
		goto G
	}
	ao = an
H:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ao
	dk = *(*float64)(unsafe.Add(a, uint32(b)+496))
	d = G + base.I32_trunc_sat_f64_u(dk)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(ai)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = aN
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = P
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aP
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = aQ
	bM = 4
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bM)
	ap = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[7])))
	if ap != 0 {
		goto I
	}
	bN = 0
	bO = m.G0
	e = bO - 32
	m.G0 = e
	bP = *(*int32)(unsafe.Add(a, _consts[0]))
	n = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[8])))
	I = Fn2053(m, n, n)
	a = m.M
	aq = n << 3
	if aq == bN {
		goto J
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	bQ = *(*int32)(unsafe.Add(a, uint32(J+I)+4))
	base.MemoryCopy(m, J+bQ, J+77072, aq)
J:
	if n < 1 {
		goto K
	}
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	K = 77072
	L = bR
	N = bS
L:
	aG = *(*int64)(unsafe.Add(a, uint32(N+K)))
	if aG&-8796093022208 != -1618481116086272 {
		ar = N
		goto M
	}
	bT = Fn2062(m, base.I32_wrap_i64(aG))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(bT)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aH
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aH
	cK = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = cK
	Fn2059(m, I, L, e)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = bU
M:
	as = L + 1
	if n != as {
		K = K + 8
		L = as
		N = ar
		goto L
	}
K:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(I)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aI
	cL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cN
	Fn994(m, b+464, b+160, 1054512, b+144)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
N:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cT = *(*int64)(unsafe.Add(a, uint32(l4)))
	cU = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cS
	Fn1298(m, b+464, b+128, b+112, b+96, b+80)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
b:
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b1 == 0 {
		goto O
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c6
P:
	m.G0 = b + 4656
	return
a:
	return
o:
	aL = base.F64_convert_i32_u(base.B2i32(2 < uint32(o&-5)) & base.B2i32(o&-129 != 67))
	goto u
q:
	aY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g = *(*int64)(unsafe.Add(a, uint32(Q+aY)))
	if g == 0 {
		av = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = av
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = av
		goto c
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
		goto c
	}
	if g&4398046511104 != 0 {
		Fn1964(m, c+32, g)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
s:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665148671816368128
	goto i
r:
	b6 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b7
	Fn1036(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	c8 = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(c8))
	goto i
t:
	c9 = *(*float64)(unsafe.Add(a, uint32(S)))
	t = base.I32_trunc_sat_f64_u(c9)
	if T == t {
		j = 1
		goto d
	}
	aZ = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = u + t
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if a0 != U {
		goto Q
	}
	if ax == 195 {
		goto R
	}
	a1 = Fn2073(m, T, t, U)
	a = m.M
	j = a1
	goto d
Q:
	j = aZ
	goto d
R:
	a2 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
	a4 = *(*int32)(unsafe.Add(a, uint32(v+6)))
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10])))
	j = base.B2i32(a2 == a3) & base.B2i32(a4 == a5)
	goto d
n:
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	at = bX + l1
	dm = *(*float64)(unsafe.Add(a, uint32(at)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = dm
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(at)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cW
	Fn2092(m, b+528, b+64, 76336, 1083240)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cY
	Fn2092(m, b+512, b+48, 76240, 1083312)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c4
	Fn1291(m, b+464, b+32, b+16, b)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto b
j:
	if O != 7 {
		goto b
	}
	dl = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(dl) != 0 {
		goto b
	}
	goto n
v:
	if O == 0 {
		goto n
	}
	goto j
y:
	dc = *(*float64)(unsafe.Add(a, uint32(V)))
	w = base.I32_trunc_sat_f64_u(dc)
	if W == w {
		k = 1
		goto e
	}
	a8 = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	y = x + w
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a9 != X {
		goto S
	}
	if az == 195 {
		goto T
	}
	ba = Fn2073(m, W, w, X)
	a = m.M
	k = ba
	goto e
S:
	k = a8
	goto e
T:
	bb = *(*int32)(unsafe.Add(a, uint32(y+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[11])))
	bd = *(*int32)(unsafe.Add(a, uint32(y+6)))
	be = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[12])))
	k = base.B2i32(bb == bc) & base.B2i32(bd == be)
	goto e
A:
	if aA&4294967167 == 67 {
		goto U
	}
	F = 0
	P = float64(0)
	goto m
z:
	de = *(*float64)(unsafe.Add(a, uint32(Y)))
	z = base.I32_trunc_sat_f64_u(de)
	if Z == z {
		l = 1
		goto f
	}
	bj = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	B = A + z
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	if bk != aa {
		goto V
	}
	if aB == 195 {
		goto W
	}
	bl = Fn2073(m, Z, z, aa)
	a = m.M
	l = bl
	goto f
V:
	l = bj
	goto f
W:
	bm = *(*int32)(unsafe.Add(a, uint32(B+4)))
	bn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[13])))
	bo = *(*int32)(unsafe.Add(a, uint32(B+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[13])))
	l = base.B2i32(bm == bn) & base.B2i32(bo == bp)
	goto f
U:
	co = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cp
	ab = b + 304
	ac = 76768
	ad = 15
	aC = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	if aC&-129 == 67 {
		goto X
	}
	i = 0
g:
	if i != 0 {
		goto Y
	}
	ae = -61
Z:
	if i != 0 {
		goto aa
	}
	aM = float64(0)
ab:
	F = ae
	P = aM
	goto m
X:
	df = *(*float64)(unsafe.Add(a, uint32(ab)))
	C = base.I32_trunc_sat_f64_u(df)
	if ac == C {
		i = 1
		goto g
	}
	bq = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	E = D + C
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if br != ad {
		goto ac
	}
	if aC == 195 {
		goto ad
	}
	bs = Fn2073(m, ac, C, ad)
	a = m.M
	i = bs
	goto g
ac:
	i = bq
	goto g
ad:
	cq = *(*int64)(unsafe.Add(a, uint32(E+4)))
	cr = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[14])))
	cs = *(*int64)(unsafe.Add(a, uint32(E+11)))
	ct = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[15])))
	i = base.B2i32(cq == cr) & base.B2i32(cs == ct)
	goto g
Y:
	ae = base.I32_wrap_i64(aA)
	goto Z
aa:
	aM = dd
	goto ab
E:
	bJ = Fn1985(m, al, 7)
	a = m.M
	q = bJ
	goto F
G:
	ao = am
	goto H
I:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(ap)
	goto N
O:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto P
}
func Fn86(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aM, b, aN, aO, o, aP, aQ, aR, j, aS, aT, aU, aV, L, N, O int32
	var p, aW, q, r, aX, aY, aZ, a0, a1, a2, g, P, Q, R, s, a3 int32
	var t, u, a4, a5, f, S, v, a6, w, T, a7, a8, a9, ba, U, V int32
	var W, x, bb, y, z, bc, bd, be, bf, bg, bh, h, bi, X, bj, Y int32
	var bk, bl, Z, bm, bn, bo, aa, bp, bq, br, ab, ac, bs, ad, ae, A int32
	var k, bt, bu, bv, bw, l, bx, by, n, af, ag, ah, c, bz, ai, bA int32
	var bB, e, bC, i, B, aj, C, bD, bE, bF, D, E, F, bG, bH, ak int32
	var al, bI, bJ, bK, am, bL, bM, bN, bO int32
	var d, bP, an, bQ, bR, G, bS, bT, bU, bV, bW, ao, bX, bY, ap, bZ int64
	var b0, aq, b1, b2, b3, b4, ar, b5, H, I, b6, b7, b8, b9, ca, cb int64
	var cc, cd, ce, as, cf, cg, at, au, ch, ci, cj, ck, cl, cm, cn, co int64
	var cp, cq, cr, cs, ct, cu, cv, av, aw, cw, ax, cx, cy, cz, cA, cB int64
	var cC, cD, cE, cF, cG, cH, ay, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int64
	var cR, cS, az int64
	var aA, aB, aC, aD, J, cT, cU, aE, cV, cW, aF, K, cX, cY, aG, aH float64
	var aI, cZ, aJ, c0, aK, c1, aL, c2, c3 float64
	aM = m.G0
	b = aM - 4672
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aN-(b+576)) < 131073 {
		goto f
	}
	Fn465(m, b+576)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	bP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bP&4294967167 != 67 {
		goto g
	}
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(an+-1) {
		goto m
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l5)))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto h
	}
i:
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	am = bK + l1
	c3 = *(*float64)(unsafe.Add(a, uint32(am)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = c3
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(am)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	cI = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cI
	Fn2092(m, b+544, b+64, 76336, 1085976)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cK
	Fn2092(m, b+528, b+48, 76224, 1086048)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cQ
	Fn1291(m, b+2624, b+32, b+16, b)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
g:
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bO == 0 {
		goto n
	}
	cR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cS
o:
	m.G0 = b + 4672
	return
a:
	return
h:
	bS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bT
	Fn2092(m, b+2624, b+416, 76824, 1085040)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bU
	cT = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = cT
	bV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bW
	Fn2092(m, b+544, b+400, 76752, 1085112)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+552))
	cU = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if 33030144 <= uint32(b+2624) {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aU-(b+2624)) < 131073 {
		goto j
	}
	Fn465(m, b+2624)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
j:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bY
	aE = float64(0)
	L = b + 384
	N = 76832
	O = 4
	ap = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if ap&-129 == 67 {
		goto p
	}
	g = 0
b:
	if g == 0 {
		goto q
	}
	K = aE
	v = 195
k:
	a6 = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	T = w + l1
	cX = *(*float64)(unsafe.Add(a, uint32(T)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = cX
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(T)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ar
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b5
	Fn2092(m, b+512, b+352, 76336, 1085184)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = H
	Fn2092(m, b+528, b+336, 76224, 1085256)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b9
	Fn2092(m, b+464, b+320, 76824, 1085328)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if ca&4294967167 != 67 {
		goto l
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cc
	Fn2092(m, b+496, b+304, 76824, 1085400)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ce
	U = b + 288
	V = 76952
	W = 6
	as = *(*int64)(unsafe.Add(a, uint32(U)+8))
	if as&-129 == 67 {
		goto r
	}
	h = 0
c:
	if h != 0 {
		goto l
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cg
	Fn2092(m, b+464, b+272, 76824, 1085472)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = at
	aG = *(*float64)(unsafe.Add(a, uint32(b)+464))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aG
	X = base.I32_wrap_i64(at)
	aH = aG
s:
	ch = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ci
	Fn2092(m, b+464, b+256, 76840, 1085544)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aI = float64(0)
	Y = 0
	cj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if cj&4294967167 != 67 {
		Z = Y
		aJ = aI
		goto t
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cl
	Fn2092(m, b+464, b+240, 76840, 1085616)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+464))
	Z = bl
	aJ = cZ
t:
	cm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cn
	Fn2092(m, b+464, b+224, 76968, 1085688)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if co&4294967167 != 67 {
		aa = Y
		aK = aI
		goto u
	}
	cp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cq
	Fn2092(m, b+464, b+208, 76968, 1085760)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	aa = bo
	aK = c0
u:
	cr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cs
	Fn2092(m, b+464, b+192, 76856, 1085832)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if ct&4294967167 == 67 {
		goto v
	}
	ab = 0
	aL = float64(0)
w:
	ac = b + 480
	bs = 5
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1)+uint32(_consts[3]))))
	A = ad * 12
	k = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	bt = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	if uint32(bt) <= uint32(k) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4]))) = k + ae
	bu = *(*int32)(unsafe.Add(a, _consts[6]))
	bv = 7
	*(*uint8)(unsafe.Add(a, uint32(bu+int32(uint32(k)>>4)))) = uint8(bv)
	l = k
y:
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_convert_i32_u(l)
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	n = by + l
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(bs)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(bx)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 65536
	af = l + 16
	ag = 2147483647
	if uint32(af) < uint32(ag) {
		goto z
	}
	ah = ag
A:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ah
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	c = w + base.I32_trunc_sat_f64_u(c2)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = K
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aH
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aJ
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aK
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = aL
	bz = 5
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bz)
	ai = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[17])))
	if ai != 0 {
		goto B
	}
	bA = 0
	bB = m.G0
	e = bB - 32
	m.G0 = e
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[18])))
	B = Fn2053(m, i, i)
	a = m.M
	aj = i << 3
	if aj == bA {
		goto C
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	bD = *(*int32)(unsafe.Add(a, uint32(C+B)+4))
	base.MemoryCopy(m, C+bD, C+77320, aj)
C:
	if i < 1 {
		goto D
	}
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	D = 77320
	E = bE
	F = bF
E:
	av = *(*int64)(unsafe.Add(a, uint32(F+D)))
	if av&-8796093022208 != -1618481116086272 {
		ak = F
		goto F
	}
	bG = Fn2062(m, base.I32_wrap_i64(av))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(bG)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aw
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aw
	cw = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = cw
	Fn2059(m, B, E, e)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = bH
F:
	al = E + 1
	if i != al {
		D = D + 8
		E = al
		F = ak
		goto E
	}
D:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(B)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	cx = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cz
	Fn994(m, b+464, b+160, 1054656, b+144)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
G:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cH
	Fn1298(m, b+464, b+128, b+112, b+96, b+80)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto g
m:
	if an == 0 {
		goto i
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bR
	o = b + 432
	G = *(*int64)(unsafe.Add(a, uint32(o)+8))
	if G != 1 {
		goto H
	}
	aC = *(*float64)(unsafe.Add(a, uint32(o)))
	aD = float64(0)
	j = base.F64_gt(aC, aD) | base.F64_lt(aC, aD)
e:
	if j == 0 {
		goto i
	}
	goto h
H:
	J = *(*float64)(unsafe.Add(a, uint32(o)))
	if G&-129 == 67 {
		aP = 0
		aQ = *(*int32)(unsafe.Add(a, _consts[0]))
		aR = *(*int32)(unsafe.Add(a, uint32(aQ+base.I32_trunc_sat_f64_u(J))))
		j = base.B2i32(aR != aP)
		goto e
	}
	if G == 4 {
		j = base.F64_ne(J, float64(0))
		goto e
	}
	j = base.B2i32(base.I32_trunc_sat_f64_u(J) != 0)
	goto e
q:
	if ao&4294967167 == 67 {
		goto I
	}
	K = aE
	v = 0
	goto k
p:
	cV = *(*float64)(unsafe.Add(a, uint32(L)))
	p = base.I32_trunc_sat_f64_u(cV)
	if N == p {
		g = 1
		goto b
	}
	aW = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	r = q + p
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if aX != O {
		goto J
	}
	if ap == 195 {
		goto K
	}
	aY = Fn2073(m, N, p, O)
	a = m.M
	g = aY
	goto b
J:
	g = aW
	goto b
K:
	aZ = *(*int32)(unsafe.Add(a, uint32(r+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[13])))
	a1 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[13])))
	g = base.B2i32(aZ == a0) & base.B2i32(a1 == a2)
	goto b
I:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b0
	P = b + 368
	Q = 76768
	R = 15
	aq = *(*int64)(unsafe.Add(a, uint32(P)+8))
	if aq&-129 == 67 {
		goto L
	}
	f = 0
d:
	if f != 0 {
		goto M
	}
	S = -61
N:
	if f != 0 {
		goto O
	}
	aF = float64(0)
P:
	K = aF
	v = S
	goto k
L:
	cW = *(*float64)(unsafe.Add(a, uint32(P)))
	s = base.I32_trunc_sat_f64_u(cW)
	if Q == s {
		f = 1
		goto d
	}
	a3 = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	u = t + s
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a4 != R {
		goto Q
	}
	if aq == 195 {
		goto R
	}
	a5 = Fn2073(m, Q, s, R)
	a = m.M
	f = a5
	goto d
Q:
	f = a3
	goto d
R:
	b1 = *(*int64)(unsafe.Add(a, uint32(u+4)))
	b2 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[14])))
	b3 = *(*int64)(unsafe.Add(a, uint32(u+11)))
	b4 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[15])))
	f = base.B2i32(b1 == b2) & base.B2i32(b3 == b4)
	goto d
M:
	S = base.I32_wrap_i64(ao)
	goto N
O:
	aF = cU
	goto P
l:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = au
	X = a6
	aH = float64(0)
	goto s
r:
	cY = *(*float64)(unsafe.Add(a, uint32(U)))
	x = base.I32_trunc_sat_f64_u(cY)
	if V == x {
		h = 1
		goto c
	}
	bb = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	z = y + x
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if bc != W {
		goto S
	}
	if as == 195 {
		goto T
	}
	bd = Fn2073(m, V, x, W)
	a = m.M
	h = bd
	goto c
S:
	h = bb
	goto c
T:
	be = *(*int32)(unsafe.Add(a, uint32(z+4)))
	bf = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[11])))
	bg = *(*int32)(unsafe.Add(a, uint32(z+6)))
	bh = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[12])))
	h = base.B2i32(be == bf) & base.B2i32(bg == bh)
	goto c
v:
	cu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cv
	Fn2092(m, b+464, b+176, 76856, 1085904)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	ab = br
	aL = c1
	goto w
x:
	bw = Fn1985(m, ae, 7)
	a = m.M
	l = bw
	goto y
z:
	ah = af
	goto A
B:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(ai)
	goto G
n:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	goto o
}
func Fn104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, H, I, n, J, o, p, h, e, K, L, N, O, d int32
	var q, P, f, r, s, t, Q, u, R, i, v, w, S, x, T, j int32
	var k, l int32
	var U, c, V float64
	var y, W, z, A, B, C, D, g, E, X, Y, Z, aa, ab, ac, ad int64
	var ae int64
	F = m.G0
	b = F - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+80)) < 131073 {
		goto b
	}
	Fn465(m, b+80)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
b:
	Fn96(m, b+64, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	J = 2
	o = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[3]))))
	h = o * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	K = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[5])))
	if uint32(K) <= uint32(e) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4]))) = e + p
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	N = 72
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(e)>>4)))) = uint8(N)
	d = e
h:
	q = 0
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	f = P + d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	r = n + d
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = -2234207627640832
	s = n + l1
	U = *(*float64)(unsafe.Add(a, uint32(s)+2664))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = U
	y = int64(*(*uint8)(unsafe.Add(a, uint32(s)+2672)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	W = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	t = b + 32
	c = *(*float64)(unsafe.Add(a, uint32(t)))
	z = *(*int64)(unsafe.Add(a, uint32(t)+8))
	A = z + -1
	if 3 < uint64(A) {
		goto a
	}
	switch base.I32_wrap_i64(A) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto i
	}
	B = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(B) {
		goto j
	}
	C = B
k:
	g = C
d:
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	x = S + d
	*(*int32)(unsafe.Add(a, uint32(x))) = 2
	if g == 0 {
		goto l
	}
	E = g
m:
	*(*int64)(unsafe.Add(a, uint32(x+8)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(d)
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto n
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	j = b + 16
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k < 6 {
		goto e
	}
	if k&2147483519 == 67 {
		goto e
	}
	V = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(V) != 0) != 0 {
		l = j
		goto o
	}
e:
	l = b
o:
	ab = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
p:
	m.G0 = b + 2128
	return
c:
	return
g:
	O = Fn1985(m, p, 72)
	a = m.M
	d = O
	goto h
a:
	g = z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
i:
	if base.F64_ge(c, float64(0)) == 0 {
		goto q
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto a
	}
q:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto f
	}
	w = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
r:
	g = base.I64_extend_i32_u(w) | -2212217395085312
	goto d
j:
	C = 9221120237041090560
	goto k
f:
	Q = 0
	u = Fn1963(m, Q, 4)
	a = m.M
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	i = u + R
	D = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(i))) = base.F64_lt(c, float64(0))
	if uint64(D) < 4294967296 {
		goto s
	}
	v = 2
t:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	w = u
	goto r
s:
	v = 1
	goto t
l:
	E = -2243003720663040
	goto m
n:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	goto p
}
func Fn169(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aS, b, aT, aU, S, c, g, o, aV, p, x, aW, T, U, V, aX int32
	var aY, y, aZ, a0, a1, q, W, r, a2, s, z, a3, X, Y, Z, a4 int32
	var a5, aa, t, a6, u, A, a7, ab, ac, ad, a8, a9, B, ae, ba, C int32
	var bb, bc, af, e, ag, bd, be, D, E, ah, F, f, ai, bf, bg, aj int32
	var bh, bi, bj, bk, bl, ak, G, bm, bn, bo, v, l, bp, bq, br, bs int32
	var bt, d, al, H, bu, bv, bw, bx, by int32
	var am, an, bz, bA, bB, ao, ap, I, bC, bD, J, aq, bE, bF, bG, ar int64
	var bH, as, at, bI, bJ, au, bK, bL, bM, av, bN, bO, bP, bQ, bR, aw int64
	var bS, bT, bU, bV, bW, bX, ax, bY, bZ, b0, h, b1, K, ay, b2, b3 int64
	var az, b4, b5, L, i, aA, aB, b6, b7, N, k, w, b8, b9, aC, j int64
	var aD, ca, cb, cc, cd, aE int64
	var aF, ce, O, aG, aH, aI, P, aJ, cf, aK, cg, aL, ch, ci, cj, aM float64
	var ck, aN, Q, aO, aP, aQ, aR, R, n, cl float64
	_, _, _ = bb, bs, bx
	aS = m.G0
	b = aS - 2448
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aT-(b+384)) < 131073 {
		goto l
	}
	Fn465(m, b+384)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
l:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = am
	S = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	g = c + l1
	an = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = an
	aF = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aF
	if an == 7 {
		goto q
	}
	o = S
r:
	if o == 0 {
		p = S
		goto s
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aV
s:
	if p == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[20])))
	if int32(uint32(x)>>16) != p {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	T = c + aW
	U = x & 65535
	V = U << 3
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bz
	ce = *(*float64)(unsafe.Add(a, uint32(T+V+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = ce
t:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ao
	Fn2092(m, b+2432, b+240, 100776, 1245096)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	I = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = O
	if 1 < uint64(I+-1) {
		goto u
	}
	aG = float64(0)
	if base.F64_gt(O, aG)|base.F64_lt(O, aG) != 1 {
		goto e
	}
f:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	m.G0 = b + 2448
	return
a:
	return
q:
	o = base.I32_trunc_sat_f64_u(aF)
	goto r
m:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bB
	Fn716(m, b+2432, b+256, 106528, 1245024)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto t
e:
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aq
	aJ = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aJ
	W = 0
	if aq == 7 {
		goto v
	}
	r = W
w:
	if r == 0 {
		s = W
		goto x
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = a2
x:
	if s == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[21])))
	if int32(uint32(z)>>16) != s {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	X = c + a3
	Y = z & 65535
	Z = Y << 3
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bE
	cf = *(*float64)(unsafe.Add(a, uint32(X+Z+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = cf
y:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ar
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bH
	if base.I32_wrap_i64(ar) == 0 {
		goto z
	}
	as = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = as
	at = 2
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = at
	bI = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = at
	Fn718(m, b+2432, b+192, 100776, b+176, 1245240, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	au = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = au
	aK = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aK
	aa = 0
	if au == 7 {
		goto A
	}
	t = aa
B:
	if t == 0 {
		u = aa
		goto C
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = a6
C:
	if u == 0 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[22])))
	if int32(uint32(A)>>16) != u {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ab = c + a7
	ac = A & 65535
	ad = ac << 3
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bK
	cg = *(*float64)(unsafe.Add(a, uint32(ab+ad+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = cg
D:
	av = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = av
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bN
	if base.I32_wrap_i64(av) == 0 {
		goto E
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bR
	Fn718(m, b+2432, b+144, 73824, b+128, 1245384, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	aL = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aL
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = base.I64_extend_i32_u(B)
	ae = 0
	if B == 72 {
		D = ae
		goto F
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bT
	Fn694(m, b+352, b+112)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bV
	C = b + 96
	bb = 0
	bc = m.G0
	af = 48
	e = bc - af
	m.G0 = e
	ch = *(*float64)(unsafe.Add(a, uint32(C)))
	bW = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bX
	ag = base.I32_trunc_sat_f64_u(ch)
	Fn2059(m, ag, 4, e+16)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, _consts[25]))
	be = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_s(bd - be)
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ax
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ax
	bY = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = bY
	Fn2059(m, ag, 5, e)
	a = m.M
	bZ = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, _consts[23])) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, _consts[24])) = b0
	m.G0 = e + af
	ci = *(*float64)(unsafe.Add(a, uint32(b)+352))
	D = base.I32_trunc_sat_f64_u(ci)
F:
	E = c + D
	ah = base.I32_trunc_sat_f64_u(aL)
	F = c + ah
	f = ae
G:
	if B != 72 {
		goto H
	}
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	if ai <= f {
		goto g
	}
	if uint32(ai) <= uint32(f) {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(bf) <= uint32(f) {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)+4))
	h = *(*int64)(unsafe.Add(a, uint32(c+bg+f<<3)))
	if h == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(h) {
		goto I
	}
	l = f + 1
	k = 1
	n = base.F64_reinterpret_i64(h)
c:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b8
	Fn1302(m, b+2432, b+16, b)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	f = l
	goto G
u:
	if I == 0 {
		goto e
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bD
	y = b + 224
	J = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if J != 1 {
		goto J
	}
	aH = *(*float64)(unsafe.Add(a, uint32(y)))
	aI = float64(0)
	q = base.F64_gt(aH, aI) | base.F64_lt(aH, aI)
h:
	if q != 0 {
		goto f
	}
	goto e
J:
	P = *(*float64)(unsafe.Add(a, uint32(y)))
	if J&-129 == 67 {
		aZ = 0
		a0 = *(*int32)(unsafe.Add(a, _consts[0]))
		a1 = *(*int32)(unsafe.Add(a, uint32(a0+base.I32_trunc_sat_f64_u(P))))
		q = base.B2i32(a1 != aZ)
		goto h
	}
	if J == 4 {
		q = base.F64_ne(P, float64(0))
		goto h
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(P) != 0)
	goto h
v:
	r = base.I32_trunc_sat_f64_u(aJ)
	goto w
n:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bG
	Fn716(m, b+2432, b+208, 106528, 1245168)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto y
g:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if b9 != 0 {
		goto K
	}
	if D == 0 {
		goto f
	}
K:
	bs = 0
	bt = m.G0
	d = bt - 16
	m.G0 = d
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	cl = *(*float64)(unsafe.Add(a, _consts[24]))
	H = al + base.I32_trunc_sat_f64_u(cl)
	bu = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(bu) < 5 {
		goto L
	}
	bv = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if 4 < uint32(bv) {
		goto M
	}
L:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(d))) = aC
d:
	bx = 0
	ca = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, _consts[23])) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, _consts[24])) = cb
	m.G0 = d + 16
	cc = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cd
	Fn841(m, b+2432, b+48)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto f
z:
	Fn1983(m, 42, 72808)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	t = base.I32_trunc_sat_f64_u(aK)
	goto B
o:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bM
	Fn716(m, b+2432, b+160, 106528, 1245312)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto D
E:
	Fn1983(m, 42, 72808)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b5
	Fn1126(m, b+2432, b+80)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	Q = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(bj) < 3 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(bk) <= 2 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i = *(*int64)(unsafe.Add(a, uint32(c+bl)+16))
	if i == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(i) {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
j:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(aB+-1) {
		goto O
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+288))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) != 1 {
		l = f
		k = L
		n = Q
		goto c
	}
	goto g
p:
	l = f + 1
	k = az
	n = aN
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(ah)
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b2
	Fn1086(m, b+2432, b+32, f)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	ck = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	az = b3
	aN = ck
	goto p
I:
	if h&4398046511104 == 0 {
		goto P
	}
	aj = b + 2432
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	cj = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	K = b1
	aM = cj
Q:
	if base.I32_wrap_i64(K) != 0 {
		az = K
		aN = aM
		goto p
	}
	goto b
P:
	K = int64(uint64(h)>>43) & 255
	aM = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto Q
i:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	goto j
N:
	if i&4398046511104 != 0 {
		ak = b + 288
		*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto j
O:
	if aB == 0 {
		l = f
		k = L
		n = Q
		goto c
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	G = b + 64
	N = *(*int64)(unsafe.Add(a, uint32(G)+8))
	if N != 1 {
		goto R
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(G)))
	aR = float64(0)
	v = base.F64_gt(aQ, aR) | base.F64_lt(aQ, aR)
k:
	if v != 0 {
		goto g
	}
	l = f
	k = L
	n = Q
	goto c
R:
	R = *(*float64)(unsafe.Add(a, uint32(G)))
	if N&-129 == 67 {
		bm = 0
		bn = *(*int32)(unsafe.Add(a, _consts[0]))
		bo = *(*int32)(unsafe.Add(a, uint32(bn+base.I32_trunc_sat_f64_u(R))))
		v = base.B2i32(bo != bm)
		goto k
	}
	if N == 4 {
		v = base.F64_ne(R, float64(0))
		goto k
	}
	v = base.B2i32(base.I32_trunc_sat_f64_u(R) != 0)
	goto k
M:
	bw = *(*int32)(unsafe.Add(a, uint32(H)+4))
	j = *(*int64)(unsafe.Add(a, uint32(al+bw)+32))
	if j == 0 {
		aD = 0
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = aD
		*(*int64)(unsafe.Add(a, uint32(d))) = aD
		goto d
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(d))) = j
		goto d
	}
	if j&4398046511104 != 0 {
		Fn1964(m, d, j)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto d
}
func Fn218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aK, b, aL, aM, aN, aO, z, A, B, aP, aQ, aR, C, D, E, aS int32
	var F, h, aT, r, aU, aV, s, aW, aX, aY, aZ, a0, a1, a2, G, H int32
	var I, t, k, a3, a4, a5, g, l, J, a6, K, a7, u, L, N, a8 int32
	var a9, O, P, ba, Q, bb, v, R, S, bc, T, U, bd, V, be, w int32
	var W, X, bf, Y, bg, bh, bi, bj, bk int32
	var c, bl, bm, bn, bo, bp, Z, aa, bq, br, bs, bt, bu, ab, bv, bw int64
	var bx, n, by, bz, bA, bB, ac, bC, bD, ad, bE, bF, ae, af, bG, bH int64
	var ag, bI, bJ, ah, bK, bL, ai, bM, bN, aj, bO, bP, ak, bQ, bR, bS int64
	var bT, bU, bV, bW, bX, al, bY, bZ, am, an, ao, ap, aq, o, ar, b0 int64
	var b1, as, at, au, av, aw, p, ax, b2, b3, ay, az, aA, aB, aC, q int64
	var aD, aE, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int64
	var ci, aF int64
	var i, aG, x, aH, j, aI, y, aJ, cj, ck, cl, cm, cn, co, d, e float64
	var f float64
	aK = m.G0
	b = aK - 4944
	m.G0 = b
	if 33030144 <= uint32(b+816) {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aL-(b+816)) < 131073 {
		goto g
	}
	Fn465(m, b+816)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
g:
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
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bm
	Fn2092(m, b+800, b+496, 88488, 1159992)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if bn == 1 {
		z = b + 800
		goto q
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bp
	Fn773(m, b+2896, b+480)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	z = b + 2896
q:
	i = *(*float64)(unsafe.Add(a, uint32(z)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto r
	}
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
s:
	if B&32 != 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP == 0 {
		goto t
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Z
	aa = 4680817262267990016
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aa
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Z
	Fn662(m, b+784, b+464, b+448, 2012170045)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if bs == 1 {
		C = b + 784
		goto u
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bu
	Fn773(m, b+2880, b+432)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	C = b + 2880
u:
	j = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
w:
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_s(E | 32)
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ab
	Fn718(m, b+2896, b+416, 88488, b+400, 1160064, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = n
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = by
	if n == 0 {
		goto i
	}
	if n != 7 {
		goto x
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.I32_trunc_sat_f64_u(cj) == 0 {
		goto i
	}
x:
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	h = F + l1
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1712)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bz
	ck = *(*float64)(unsafe.Add(a, uint32(h)+1704))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = ck
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bB
	Fn2092(m, b+752, b+384, 89896, 1160136)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if r < 6 {
		goto b
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.B2i32(r == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cl) == 0) != 0 {
		goto b
	}
	if r|128 == 195 {
		goto b
	}
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ac
	bC = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bD
	ad = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ac
	Fn651(m, b+736, b+368, b+352)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
y:
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ae
	af = 4680913469535420416
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ae
	bG = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bH
	Fn888(m, b+720, b+336, b+320)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if s < 6 {
		goto c
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.B2i32(s == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cm) == 0) != 0 {
		goto c
	}
	if s|128 == 195 {
		goto c
	}
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ag
	bI = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bJ
	ah = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ag
	Fn651(m, b+704, b+304, b+288)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
z:
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ai
	bM = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bN
	aj = 4680915118802862080
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	Fn888(m, b+688, b+272, b+256)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bP
	Fn363(m, b+672, l1, b+240)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if 33030144 <= uint32(b+2896) {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aZ-(b+2896)) < 131073 {
		goto j
	}
	Fn465(m, b+2896)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
j:
	cn = *(*float64)(unsafe.Add(a, uint32(h)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = cn
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(h)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ak
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bQ
	Fn2092(m, b+2864, b+224, 86240, 1089504)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bW
	Fn1291(m, b+656, b+208, b+192, b+176)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(h)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bX
	co = *(*float64)(unsafe.Add(a, uint32(h)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = co
	if base.I32_wrap_i64(n) != 72 {
		goto A
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	H = 72
	I = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[3]))))
	t = G * 12
	k = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4])))
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
	if uint32(a3) <= uint32(k) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4]))) = k + I
	a4 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(a4+int32(uint32(k)>>4)))) = uint8(H)
	g = k
C:
	l = F + g
	al = 3
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	bY = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bZ
	J = b + 64
	d = *(*float64)(unsafe.Add(a, uint32(J)))
	am = *(*int64)(unsafe.Add(a, uint32(J)+8))
	an = am + -1
	if uint64(al) < uint64(an) {
		goto d
	}
	switch base.I32_wrap_i64(an) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto D
	}
	ao = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(ao) {
		goto E
	}
	ap = ao
F:
	o = ap
k:
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	O = a9 + g
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	if o == 0 {
		goto G
	}
	ar = o
H:
	*(*int64)(unsafe.Add(a, uint32(O+a8)+16)) = ar
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b1
	P = b + 48
	e = *(*float64)(unsafe.Add(a, uint32(P)))
	as = *(*int64)(unsafe.Add(a, uint32(P)+8))
	at = as + -1
	if 3 < uint64(at) {
		goto e
	}
	switch base.I32_wrap_i64(at) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto I
	}
	au = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(au) {
		goto J
	}
	av = au
K:
	p = av
l:
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	T = bc + g
	*(*int32)(unsafe.Add(a, uint32(T))) = 2
	if p == 0 {
		goto L
	}
	ax = p
M:
	*(*int64)(unsafe.Add(a, uint32(T+8)+16)) = ax
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b3
	U = b + 32
	f = *(*float64)(unsafe.Add(a, uint32(U)))
	ay = *(*int64)(unsafe.Add(a, uint32(U)+8))
	az = ay + -1
	if 3 < uint64(az) {
		goto f
	}
	switch base.I32_wrap_i64(az) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto N
	}
	aA = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aA) {
		goto O
	}
	aB = aA
P:
	q = aB
m:
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = bf + g
	*(*int32)(unsafe.Add(a, uint32(Y))) = 3
	if q == 0 {
		goto Q
	}
	aD = q
R:
	*(*int64)(unsafe.Add(a, uint32(Y+16)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(l))) = 3
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(g)
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b4
	Fn660(m, b+2896, b+16, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
h:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	m.G0 = b + 4944
	return
a:
	return
r:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		A = 0
		goto S
	}
	aG = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aG)), i)
	if base.F64_lt(x, float64(0)) != 0 {
		goto T
	}
	aH = x
U:
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aH))
S:
	B = A
	goto s
T:
	aH = base.F64_add(x, aG)
	goto U
i:
	Fn1983(m, 42, 73624)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn1983(m, 42, 72808)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		D = 0
		goto V
	}
	aI = float64(4.294967296e+09)
	y = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), aI)), j)
	if base.F64_lt(y, float64(0)) != 0 {
		goto W
	}
	aJ = y
X:
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aJ))
V:
	E = D
	goto w
W:
	aJ = base.F64_add(y, aI)
	goto X
b:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bF
	goto y
c:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bL
	goto z
A:
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b8
	Fn2092(m, b+624, b+160, 108416, 1259136)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	cd = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cb
	ch = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ci
	Fn1921(m, b+2896, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto h
B:
	a5 = Fn1985(m, I, H)
	a = m.M
	g = a5
	goto C
d:
	o = am<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto k
D:
	if base.F64_ge(d, float64(0)) == 0 {
		goto Y
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
Y:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto n
	}
	N = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
Z:
	o = base.I64_extend_i32_u(N) | -2212217395085312
	goto k
E:
	ap = 9221120237041090560
	goto F
n:
	a6 = 0
	K = Fn1963(m, a6, 4)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	u = K + a7
	aq = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(u))) = base.F64_lt(d, float64(0))
	if uint64(aq) < 4294967296 {
		goto aa
	}
	L = 2
ab:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = L
	N = K
	goto Z
aa:
	L = 1
	goto ab
G:
	ar = -2243003720663040
	goto H
e:
	p = as<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto l
I:
	if base.F64_ge(e, float64(0)) == 0 {
		goto ac
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto e
	}
ac:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto o
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto o
	}
	S = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
ad:
	p = base.I64_extend_i32_u(S) | -2212217395085312
	goto l
J:
	av = 9221120237041090560
	goto K
o:
	ba = 0
	Q = Fn1963(m, ba, 4)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	v = Q + bb
	aw = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(v))) = base.F64_lt(e, float64(0))
	if uint64(aw) < 4294967296 {
		goto ae
	}
	R = 2
af:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = R
	S = Q
	goto ad
ae:
	R = 1
	goto af
L:
	ax = -2243003720663040
	goto M
f:
	q = ay<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto m
N:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto f
	}
ag:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto p
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto p
	}
	X = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ah:
	q = base.I64_extend_i32_u(X) | -2212217395085312
	goto m
O:
	aB = 9221120237041090560
	goto P
p:
	bd = 0
	V = Fn1963(m, bd, 4)
	a = m.M
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	w = V + be
	aC = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(w))) = base.F64_lt(f, float64(0))
	if uint64(aC) < 4294967296 {
		goto ai
	}
	W = 2
aj:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = W
	X = V
	goto ah
ai:
	W = 1
	goto aj
Q:
	aD = -2243003720663040
	goto R
}
func Fn221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bY, b, bZ, b0, B, s, b1, b2, c, Y, C, b3, b4, b5, Z, aa int32
	var ab, ac, D, b6, E, F, b7, b8, t, ad, ae, e, af, b9, ca, cb int32
	var cc, cd, ag, ce, cf, cg, ch, ci, ah, ai, aj, ak, G, u, cj, ck int32
	var cl, i, v, al, cm, am, cn, H, an, ao, co, cp, ap, aq, cq, ar int32
	var cr, I, as, at, cs, au, av, ct, aw, cu, J, ax, ay, cv, az, aA int32
	var cw, aB, cx, K, aC, aD, cy, aE, aF, cz, aG, cA, L, aH, aI, cB int32
	var aJ, cC, cD, cE, aK, cF, N, aL, aM, cG, aN, cH, O, aO, aP, cI int32
	var aQ, cJ, P, aR, aS, cK, aT, cL, Q, aU, aV, cM, aW, cN, R, aX int32
	var aY, cO, cP int32
	var d, cQ, cR, aZ, r, a0, a1, cS, cT, cU, cV, cW, a2, cX, cY, cZ int64
	var c0, S, a3, a4, c1, c2, c3, c4, c5, c6, c7, a5, c8, c9, a6, da int64
	var db, dc, dd, de, df, dg, a7, dh, di, a8, a9, ba, bb, bc, w, bd int64
	var dj, dk, be, bf, bg, bh, bi, x, bj, dl, dm, bk, bl, bm, bn, bo int64
	var y, bp, dn, do, bq, br, bs, bt, bu, z, bv, dp, dq, bw, bx, by int64
	var bz, bA, A, bB, bC, dr, ds, dt, du, dv, bD, bE, bF, bG, T, bH int64
	var bI, bJ, bK, bL, U, bM, bN, bO, V, bP, bQ, bR, bS, bT, W, bU int64
	var bV, bW, X, dw, dx, dy, dz, dA, dB, bX int64
	var dC, dD, dE, dF, f, dG, g, dH, h, j, k, l, n, o, p, q float64
	_ = b9
	bY = m.G0
	b = bY - 4688
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bZ-(b+560)) < 131073 {
		goto l
	}
	Fn465(m, b+560)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
l:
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
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	B = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if B != 33 {
		goto K
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cR
	s = b + 432
	b1 = 0
	b2 = m.G0
	c = b2 - 48
	m.G0 = c
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	dC = *(*float64)(unsafe.Add(a, uint32(b+344)))
	C = Y + base.I32_trunc_sat_f64_u(dC)
	b3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if b3 == b1 {
		goto L
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if b4 != 0 {
		goto M
	}
L:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aZ
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aZ
b:
	a1 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a1
	cS = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cS
	Z = base.I32_wrap_i64(a1)
	if Z == 33 {
		goto N
	}
	if Z != 6 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(s))) = 4665131079630323712
m:
	m.G0 = c + 48
	cV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cW
	aa = b + 328
	ab = 7648
	ac = 8
	a2 = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	if a2&-129 == 67 {
		goto P
	}
	t = 0
c:
	ad = base.B2i32(t == 0)
Q:
	if ad == 0 {
		goto d
	}
	switch B + -2 {
	case 0, 3:
		goto d
	default:
	}
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if S == 0 {
		goto n
	}
	if S != 7 {
		goto R
	}
	dF = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(dF) == 0 {
		goto n
	}
R:
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	e = ae + l1
	f = *(*float64)(unsafe.Add(a, uint32(e)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = f
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+640)))
	a3 = base.I64_extend_i32_u(af)
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a3
	b9 = base.B2i32(33030144 <= uint32(b+2640))
	if 33030144 <= uint32(b+2640) {
		goto o
	}
	ca = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ca-(b+2640)) < 131073 {
		goto o
	}
	Fn465(m, b+2640)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
o:
	dG = *(*float64)(unsafe.Add(a, uint32(e)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = dG
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a4
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c1
	Fn2092(m, b+2608, b+312, 86240, 1089504)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c7
	Fn1291(m, b+528, b+296, b+280, b+264)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(e)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = g
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+672)))
	a5 = base.I64_extend_i32_u(ag)
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a5
	c8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c9
	Fn363(m, b+496, l1, b+248)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if 33030144 <= uint32(b+2640) {
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cf-(b+2640)) < 131073 {
		goto p
	}
	Fn465(m, b+2640)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
p:
	dH = *(*float64)(unsafe.Add(a, uint32(e)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = dH
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a6
	da = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = da
	Fn2092(m, b+2608, b+232, 86240, 1089504)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dg
	Fn1291(m, b+480, b+216, b+200, b+184)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(e)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = h
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+416)))
	a7 = base.I64_extend_i32_u(ah)
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a7
	if base.I32_wrap_i64(S) != 72 {
		goto S
	}
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	aj = 72
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[3]))))
	G = ai * 12
	u = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4])))
	cj = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[5])))
	if uint32(cj) <= uint32(u) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4]))) = u + ak
	ck = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(ck+int32(uint32(u)>>4)))) = uint8(aj)
	i = u
U:
	v = ae + i
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 5
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	dh = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = di
	al = b + 104
	j = *(*float64)(unsafe.Add(a, uint32(al)))
	a8 = *(*int64)(unsafe.Add(a, uint32(al)+8))
	a9 = a8 + -1
	if 3 < uint64(a9) {
		goto e
	}
	switch base.I32_wrap_i64(a9) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto V
	}
	ba = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(ba) {
		goto W
	}
	bb = ba
X:
	w = bb
q:
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = cp + i
	*(*int32)(unsafe.Add(a, uint32(ap))) = 1
	if w == 0 {
		goto Y
	}
	bd = w
Z:
	*(*int64)(unsafe.Add(a, uint32(ap+co)+16)) = bd
	dj = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dk
	aq = b + 88
	k = *(*float64)(unsafe.Add(a, uint32(aq)))
	be = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	bf = be + -1
	if 3 < uint64(bf) {
		goto f
	}
	switch base.I32_wrap_i64(bf) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto aa
	}
	bg = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(bg) {
		goto ab
	}
	bh = bg
ac:
	x = bh
r:
	cs = *(*int32)(unsafe.Add(a, _consts[0]))
	au = cs + i
	*(*int32)(unsafe.Add(a, uint32(au))) = 2
	if x == 0 {
		goto ad
	}
	bj = x
ae:
	*(*int64)(unsafe.Add(a, uint32(au+8)+16)) = bj
	dl = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dm
	av = b + 72
	l = *(*float64)(unsafe.Add(a, uint32(av)))
	bk = *(*int64)(unsafe.Add(a, uint32(av)+8))
	bl = bk + -1
	if 3 < uint64(bl) {
		goto g
	}
	switch base.I32_wrap_i64(bl) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto af
	}
	bm = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(bm) {
		goto ag
	}
	bn = bm
ah:
	y = bn
s:
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	az = cv + i
	*(*int32)(unsafe.Add(a, uint32(az))) = 3
	if y == 0 {
		goto ai
	}
	bp = y
aj:
	*(*int64)(unsafe.Add(a, uint32(az+16)+16)) = bp
	dn = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = do
	aA = b + 56
	n = *(*float64)(unsafe.Add(a, uint32(aA)))
	bq = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	br = bq + -1
	if 3 < uint64(br) {
		goto h
	}
	switch base.I32_wrap_i64(br) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto ak
	}
	bs = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(bs) {
		goto al
	}
	bt = bs
am:
	z = bt
t:
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = cy + i
	*(*int32)(unsafe.Add(a, uint32(aE))) = 4
	if z == 0 {
		goto an
	}
	bv = z
ao:
	*(*int64)(unsafe.Add(a, uint32(aE+24)+16)) = bv
	dp = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dq
	aF = b + 40
	o = *(*float64)(unsafe.Add(a, uint32(aF)))
	bw = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	bx = bw + -1
	if 3 < uint64(bx) {
		goto i
	}
	switch base.I32_wrap_i64(bx) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto ap
	}
	by = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(by) {
		goto aq
	}
	bz = by
ar:
	A = bz
u:
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = cB + i
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 5
	if A == 0 {
		goto as
	}
	bB = A
at:
	*(*int64)(unsafe.Add(a, uint32(aJ+32)+16)) = bB
	*(*int32)(unsafe.Add(a, uint32(v))) = 5
	bC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bC
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(i)
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ds = *(*int64)(unsafe.Add(a, uint32(l2)))
	dt = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dr
	Fn660(m, b+2640, b+24, b+8)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
d:
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bX
	*(*int64)(unsafe.Add(a, uint32(l0))) = bX
	m.G0 = b + 4688
	return
a:
	return
K:
	ad = base.B2i32(B != 6)
	goto Q
M:
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	r = *(*int64)(unsafe.Add(a, uint32(Y+b5)))
	if r == 0 {
		a0 = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = a0
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = a0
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
O:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(s))) = 4665148671816368128
	goto m
N:
	cT = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cU
	Fn1036(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 195
	dD = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dD))
	goto m
P:
	dE = *(*float64)(unsafe.Add(a, uint32(aa)))
	D = base.I32_trunc_sat_f64_u(dE)
	if ab == D {
		t = 1
		goto c
	}
	b6 = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	F = E + D
	b7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if b7 != ac {
		goto au
	}
	if a2 == 195 {
		goto av
	}
	b8 = Fn2073(m, ab, D, ac)
	a = m.M
	t = b8
	goto c
au:
	t = b6
	goto c
av:
	cX = *(*int64)(unsafe.Add(a, uint32(F+4)))
	cY = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[28])))
	cZ = *(*int64)(unsafe.Add(a, uint32(F+4)))
	c0 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[28])))
	t = base.B2i32(cX == cY) & base.B2i32(cZ == c0)
	goto c
n:
	Fn1983(m, 42, 73624)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dv
	Fn2092(m, b+448, b+168, 108416, 1251504)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bD
	switch af + -1 {
	case 0:
		goto aw
	default:
	case 3:
		goto ax
	}
ay:
	T = a3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
v:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = T
	p = *(*float64)(unsafe.Add(a, uint32(b)+528))
	bH = *(*int64)(unsafe.Add(a, uint32(b)+536))
	bI = bH + -1
	if 3 < uint64(bI) {
		goto j
	}
	switch base.I32_wrap_i64(bI) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto az
	}
	bJ = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(bJ) {
		goto aA
	}
	bK = bJ
aB:
	U = bK
w:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = U
	switch ag + -1 {
	case 0:
		goto aC
	default:
	case 3:
		goto aD
	}
aE:
	V = a5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
x:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = V
	q = *(*float64)(unsafe.Add(a, uint32(b)+480))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+488))
	bQ = bP + -1
	if 3 < uint64(bQ) {
		goto k
	}
	switch base.I32_wrap_i64(bQ) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aF
	}
	bR = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(bR) {
		goto aG
	}
	bS = bR
aH:
	W = bS
y:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = W
	switch ah + -1 {
	case 0:
		goto aI
	default:
	case 3:
		goto aJ
	}
aK:
	X = a7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
z:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = X
	dx = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	dA = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dy
	Fn1327(m, b+2640, b+152, b+136, b+120, 5, b+360)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto d
T:
	cl = Fn1985(m, ak, aj)
	a = m.M
	i = cl
	goto U
e:
	w = a8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto q
V:
	if base.F64_ge(j, float64(0)) == 0 {
		goto aL
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto e
	}
aL:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto A
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto A
	}
	ao = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
aM:
	w = base.I64_extend_i32_u(ao) | -2212217395085312
	goto q
W:
	bb = 9221120237041090560
	goto X
A:
	cm = 0
	am = Fn1963(m, cm, 4)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, _consts[0]))
	H = am + cn
	bc = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(H))) = base.F64_lt(j, float64(0))
	if uint64(bc) < 4294967296 {
		goto aN
	}
	an = 2
aO:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = an
	ao = am
	goto aM
aN:
	an = 1
	goto aO
Y:
	bd = -2243003720663040
	goto Z
f:
	x = be<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto r
aa:
	if base.F64_ge(k, float64(0)) == 0 {
		goto aP
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto f
	}
aP:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto B
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto B
	}
	at = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
aQ:
	x = base.I64_extend_i32_u(at) | -2212217395085312
	goto r
ab:
	bh = 9221120237041090560
	goto ac
B:
	cq = 0
	ar = Fn1963(m, cq, 4)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, _consts[0]))
	I = ar + cr
	bi = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(I))) = base.F64_lt(k, float64(0))
	if uint64(bi) < 4294967296 {
		goto aR
	}
	as = 2
aS:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = as
	at = ar
	goto aQ
aR:
	as = 1
	goto aS
ad:
	bj = -2243003720663040
	goto ae
g:
	y = bk<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto s
af:
	if base.F64_ge(l, float64(0)) == 0 {
		goto aT
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto g
	}
aT:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto C
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto C
	}
	ay = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
aU:
	y = base.I64_extend_i32_u(ay) | -2212217395085312
	goto s
ag:
	bn = 9221120237041090560
	goto ah
C:
	ct = 0
	aw = Fn1963(m, ct, 4)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, _consts[0]))
	J = aw + cu
	bo = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(J))) = base.F64_lt(l, float64(0))
	if uint64(bo) < 4294967296 {
		goto aV
	}
	ax = 2
aW:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ax
	ay = aw
	goto aU
aV:
	ax = 1
	goto aW
ai:
	bp = -2243003720663040
	goto aj
h:
	z = bq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto t
ak:
	if base.F64_ge(n, float64(0)) == 0 {
		goto aX
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto h
	}
aX:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto D
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto D
	}
	aD = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
aY:
	z = base.I64_extend_i32_u(aD) | -2212217395085312
	goto t
al:
	bt = 9221120237041090560
	goto am
D:
	cw = 0
	aB = Fn1963(m, cw, 4)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, _consts[0]))
	K = aB + cx
	bu = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(K))) = base.F64_lt(n, float64(0))
	if uint64(bu) < 4294967296 {
		goto aZ
	}
	aC = 2
a0:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aC
	aD = aB
	goto aY
aZ:
	aC = 1
	goto a0
an:
	bv = -2243003720663040
	goto ao
i:
	A = bw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto u
ap:
	if base.F64_ge(o, float64(0)) == 0 {
		goto a1
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto i
	}
a1:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto E
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto E
	}
	aI = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
a2:
	A = base.I64_extend_i32_u(aI) | -2212217395085312
	goto u
aq:
	bz = 9221120237041090560
	goto ar
E:
	cz = 0
	aG = Fn1963(m, cz, 4)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, _consts[0]))
	L = aG + cA
	bA = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(L))) = base.F64_lt(o, float64(0))
	if uint64(bA) < 4294967296 {
		goto a3
	}
	aH = 2
a4:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aH
	aI = aG
	goto a2
a3:
	aH = 1
	goto a4
as:
	bB = -2243003720663040
	goto at
ax:
	if base.F64_ge(f, float64(0)) == 0 {
		goto a5
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto ay
	}
a5:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto F
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto F
	}
	aM = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
a6:
	T = base.I64_extend_i32_u(aM) | -2212217395085312
	goto v
aw:
	bE = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bE) {
		goto a7
	}
	bF = bE
a8:
	T = bF
	goto v
a7:
	bF = 9221120237041090560
	goto a8
F:
	cE = 0
	aK = Fn1963(m, cE, 4)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, _consts[0]))
	N = aK + cF
	bG = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(N))) = base.F64_lt(f, float64(0))
	if uint64(bG) < 4294967296 {
		goto a9
	}
	aL = 2
ba:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aL
	aM = aK
	goto a6
a9:
	aL = 1
	goto ba
j:
	U = bH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto w
az:
	if base.F64_ge(p, float64(0)) == 0 {
		goto bb
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto j
	}
bb:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto G
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto G
	}
	aP = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
bc:
	U = base.I64_extend_i32_u(aP) | -2212217395085312
	goto w
aA:
	bK = 9221120237041090560
	goto aB
G:
	cG = 0
	aN = Fn1963(m, cG, 4)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, _consts[0]))
	O = aN + cH
	bL = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(O))) = base.F64_lt(p, float64(0))
	if uint64(bL) < 4294967296 {
		goto bd
	}
	aO = 2
be:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aO
	aP = aN
	goto bc
bd:
	aO = 1
	goto be
aD:
	if base.F64_ge(g, float64(0)) == 0 {
		goto bf
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto aE
	}
bf:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto H
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto H
	}
	aS = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
bg:
	V = base.I64_extend_i32_u(aS) | -2212217395085312
	goto x
aC:
	bM = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bM) {
		goto bh
	}
	bN = bM
bi:
	V = bN
	goto x
bh:
	bN = 9221120237041090560
	goto bi
H:
	cI = 0
	aQ = Fn1963(m, cI, 4)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, _consts[0]))
	P = aQ + cJ
	bO = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(P))) = base.F64_lt(g, float64(0))
	if uint64(bO) < 4294967296 {
		goto bj
	}
	aR = 2
bk:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aR
	aS = aQ
	goto bg
bj:
	aR = 1
	goto bk
k:
	W = bP<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto y
aF:
	if base.F64_ge(q, float64(0)) == 0 {
		goto bl
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto k
	}
bl:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto I
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto I
	}
	aV = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
bm:
	W = base.I64_extend_i32_u(aV) | -2212217395085312
	goto y
aG:
	bS = 9221120237041090560
	goto aH
I:
	cK = 0
	aT = Fn1963(m, cK, 4)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = aT + cL
	bT = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(Q))) = base.F64_lt(q, float64(0))
	if uint64(bT) < 4294967296 {
		goto bn
	}
	aU = 2
bo:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aU
	aV = aT
	goto bm
bn:
	aU = 1
	goto bo
aJ:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bp
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto aK
	}
bp:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto J
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto J
	}
	aY = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
bq:
	X = base.I64_extend_i32_u(aY) | -2212217395085312
	goto z
aI:
	bU = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(bU) {
		goto br
	}
	bV = bU
bs:
	X = bV
	goto z
br:
	bV = 9221120237041090560
	goto bs
J:
	cM = 0
	aW = Fn1963(m, cM, 4)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, _consts[0]))
	R = aW + cN
	bW = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(R))) = base.F64_lt(h, float64(0))
	if uint64(bW) < 4294967296 {
		goto bt
	}
	aX = 2
bu:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aX
	aY = aW
	goto bq
bt:
	aX = 1
	goto bu
}
func Fn240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aC, b, aD, aE, x, y, aF, aG, aH, aI, aJ, aK, aL, aM, aN, z int32
	var A, B, t, l, aO, aP, aQ, j, n, C, aR, D, aS, u, E, F int32
	var aT, aU, G, aV, aW, aX, aY, aZ, a0, a1, H, a2, a3, a4, a5, a6 int32
	var a7, a8, I, J, K, v, o, a9, ba, bb, k, p, L, bc, N, bd int32
	var w, O, P, be, bf, Q, bg, bh, bi, bj int32
	var q, R, S, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, T, U, by, bz, V, bA, W, X, Y, Z, aa, ab, ac, ad, r int64
	var ae, g, af, ag, ah, bB, ai, aj, c, bC, bD, h, bE, bF, bG, bH int64
	var bI, bJ, bK, bL, ak, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var al, am, an, ao, ap, aq, ar, as, s, at, i, au, av, aw, bX, ax int64
	var ay, d, bY, bZ int64
	var az, aA, aB, b0, e, f float64
	aC = m.G0
	b = aC - 3024
	m.G0 = b
	if 33030144 <= uint32(b+976) {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aD-(b+976)) < 131073 {
		goto f
	}
	Fn465(m, b+976)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
f:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = q
	az = *(*float64)(unsafe.Add(a, uint32(l5)))
	R = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	aA = *(*float64)(unsafe.Add(a, uint32(l6)))
	S = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if S != 1 {
		goto m
	}
	if R != 1 {
		goto b
	}
	if base.F64_ne(az, aA) != 0 {
		goto b
	}
c:
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a6 == 0 {
		goto n
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bW
o:
	m.G0 = b + 3024
	return
a:
	return
p:
	Fn1983(m, 42, 72808)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	I = 72
	J = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[3]))))
	v = J * 12
	o = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4])))
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[5])))
	if uint32(a9) <= uint32(o) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4]))) = o + K
	ba = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(o)>>4)))) = uint8(I)
	k = o
s:
	p = a8 + k
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k + 16
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	am = 4645762082795421696
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = am
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = am
	L = b + 368
	f = *(*float64)(unsafe.Add(a, uint32(L)))
	ao = *(*int64)(unsafe.Add(a, uint32(L)+8))
	ap = ao + -1
	if 3 < uint64(ap) {
		goto d
	}
	switch base.I32_wrap_i64(ap) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto t
	}
	aq = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aq) {
		goto u
	}
	ar = aq
v:
	s = ar
g:
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = bf + k
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	if s == 0 {
		goto w
	}
	at = s
x:
	*(*int64)(unsafe.Add(a, uint32(Q+be)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = i
	au = 4645762082795421696
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = au
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = av
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(k)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aw
	bX = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bX
	Fn232(m, b+928, b+352, b+336, b+320, b+304)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ay
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	Fn742(m, b+688, b+288, b+272, b+256, b+240)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bZ
	Fn1981(m, b+224)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn1983(m, 42, 72808)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bp
	Fn2092(m, b+960, b+544, 72848, 1145880)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = br
	aH = *(*int32)(unsafe.Add(a, uint32(b)+968))
	Fn2092(m, b+944, b+528, 101216, 1145952)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto y
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bv
	Fn718(m, b+928, b+512, 74768, b+496, 1146024, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bx
	Fn2092(m, b+928, b+480, 101200, 1146096)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = U
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l5))) = U
	by = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bz
	Fn2092(m, b+928, b+464, 101200, 1146168)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = V
	bA = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bA
	W = V & 4294967295
	aB = *(*float64)(unsafe.Add(a, uint32(b)+960))
	aM = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aM != 7 {
		goto h
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(b0) != 0 {
		goto h
	}
	if W != 7 {
		goto z
	}
	if base.I32_trunc_sat_f64_u(aB) == 0 {
		goto i
	}
z:
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	z = 72
	A = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[3]))))
	t = A * 12
	l = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4])))
	aO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
	if uint32(aO) <= uint32(l) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4]))) = l + B
	aP = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aP+int32(uint32(l)>>4)))) = uint8(z)
	j = l
B:
	n = aN + j
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	X = 4645762082795421696
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = X
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	C = b + 208
	e = *(*float64)(unsafe.Add(a, uint32(C)))
	Z = *(*int64)(unsafe.Add(a, uint32(C)+8))
	aa = Z + -1
	if 3 < uint64(aa) {
		goto e
	}
	switch base.I32_wrap_i64(aa) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto C
	}
	ab = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ab) {
		goto D
	}
	ac = ab
E:
	r = ac
j:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	G = aU + j
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	if r == 0 {
		goto F
	}
	ae = r
G:
	*(*int64)(unsafe.Add(a, uint32(G+aT)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = g
	af = 4645762082795421696
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = af
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(j)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	bB = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bB
	Fn232(m, b+928, b+192, b+176, b+160, b+144)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aj
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	Fn742(m, b+832, b+128, b+112, b+96, b+80)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	Fn1981(m, b+64)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	x = base.I32_wrap_i64(R)
	y = base.I32_wrap_i64(S)
	if y&-129 != 67 {
		goto H
	}
	if x&-129 == 67 {
		goto I
	}
H:
	if y != x {
		goto b
	}
	if base.I32_trunc_sat_f64_u(az) != base.I32_trunc_sat_f64_u(aA) {
		goto b
	}
	goto c
I:
	bk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bn
	aF = Fn2075(m, b+576, b+560)
	a = m.M
	if aF != 0 {
		goto c
	}
	goto b
i:
	bK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	Fn2092(m, b+592, b+48, 72848, 1146240)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ak
	bM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bO
	Fn2092(m, b+592, b+32, 4392, 1146312)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bQ
	if base.I32_wrap_i64(ak) == 0 {
		goto p
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b))) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bU
	Fn718(m, b+592, b+16, 74768, b, 1146384, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto c
h:
	if W != 7 {
		goto J
	}
	if base.I32_trunc_sat_f64_u(aB) == 0 {
		goto q
	}
J:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[29]))
	a0 = Fn1963(m, aY, 6)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	H = a0 + a1
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(H))) = aZ + 190
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	bE = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bJ
	Fn240(m, b+592, b+448, l2, b+432, b+416, b+400, b+384)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto i
A:
	aQ = Fn1985(m, B, z)
	a = m.M
	j = aQ
	goto B
e:
	r = Z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto j
C:
	if base.F64_ge(e, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto e
	}
K:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto k
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto k
	}
	F = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
L:
	r = base.I64_extend_i32_u(F) | -2212217395085312
	goto j
D:
	ac = 9221120237041090560
	goto E
k:
	aR = 0
	D = Fn1963(m, aR, 4)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	u = D + aS
	ad = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(u))) = base.F64_lt(e, float64(0))
	if uint64(ad) < 4294967296 {
		goto M
	}
	E = 2
N:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = E
	F = D
	goto L
M:
	E = 1
	goto N
F:
	ae = -2243003720663040
	goto G
n:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	goto o
r:
	bb = Fn1985(m, K, I)
	a = m.M
	k = bb
	goto s
d:
	s = ao<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
t:
	if base.F64_ge(f, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
O:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto l
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto l
	}
	P = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
P:
	s = base.I64_extend_i32_u(P) | -2212217395085312
	goto g
u:
	ar = 9221120237041090560
	goto v
l:
	bc = 0
	N = Fn1963(m, bc, 4)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	w = N + bd
	as = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(w))) = base.F64_lt(f, float64(0))
	if uint64(as) < 4294967296 {
		goto Q
	}
	O = 2
R:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = O
	P = N
	goto P
Q:
	O = 1
	goto R
w:
	at = -2243003720663040
	goto x
}
func Fn248(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, bi, b, p, aj, u, l, ak, bj, bk, bl, al, n, bm, bn, c int32
	var am, K, bo, bp, bq, an, ao, ap, aq, L, br, N, O, bs, bt, q int32
	var P, bu, ar, as, bv, bw, at, Q, R, r, au, bx, by, av, bz, aw int32
	var bA, ax, ay, v, w, az, bB, bC, bD, bE, bF, d, e, aA, aB, aC int32
	var S, x, bG, bH, bI, y, o, z, bJ, bK, aD, bL, aE, aF, T, A int32
	var bM, bN, bO, bP, B, bQ, bR, C, aG, aH, aI, D, bS, aJ, bT, bU int32
	var f, bV, s, U, aK, V, bW, bX, bY, W, X, Y, bZ, b0, aL, aM int32
	var b1, b2, aN, aO, b3, aP, aQ, Z, E, b4, b5, b6, b7, F, b8, b9 int32
	var G, aR, aS, aT, H, ca, cb, aU, cc, cd, g, ce, t, aa, aV, ab int32
	var cf, cg, ch, ac, ad, ae, ci, cj, aW, aX, ck, cl, cm, aY, aZ, af int32
	var a0, a1, cn, ag, co, cp, cq int32
	var h, cr, cs, a2, ct, cu, cv, a3, k, a4, a5, cw, cx, cy, cz, cA int64
	var a6, cB, cC, cD, cE, I, cF, cG, cH, cI, a7, cJ, cK, ah, i, a8 int64
	var a9, cL, cM, cN, ba, cO, cP, cQ, bb, bc, cR, bd, cS, cT, cU, cV int64
	var cW, j, cX, cY, cZ, c0, c1, c2, c3, c4, c5, be, bf, c6, bg, c7 int64
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di int64
	var dj, dk, dl, bh, ai, dm, dn, do, dp, dq, dr float64
	_, _, _, _, _ = bu, bw, bx, bC, bE
	J = 0
	bi = m.G0
	b = bi - 2768
	m.G0 = b
	p = l2 + 8
	aj = -1
	u = J
	l = J
	ak = J
k:
	if aj == 1 {
		v = u
		w = l
		az = ak
		goto e
	}
	if 33030144 <= uint32(b+704) {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bj-(b+704)) < 131073 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = l
	Fn465(m, b+704)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
f:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = h
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cs
	Fn2092(m, b+688, b+312, 76536, 1136592)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = a2
	ct = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ct
	al = base.I32_wrap_i64(a2)
	if al != 33 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = l
	cu = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cv
	n = b + 608
	bm = 0
	bn = m.G0
	c = bn - 48
	m.G0 = c
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	dj = *(*float64)(unsafe.Add(a, uint32(b+296)))
	K = am + base.I32_trunc_sat_f64_u(dj)
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	if bo == bm {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if bp != 0 {
		goto n
	}
m:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a3
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a3
b:
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a5
	cw = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cw
	an = base.I32_wrap_i64(a5)
	if an == 33 {
		goto o
	}
	if an != 6 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665131079630323712
g:
	m.G0 = c + 48
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = l
	cz = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cA
	ao = b + 280
	ap = 7648
	aq = 8
	a6 = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	if a6&-129 == 67 {
		goto q
	}
	q = 0
c:
	ai = base.F64_convert_i32_s(q)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = ai
	P = b + 696
	if base.F64_eq(ai, float64(0)) != 0 {
		goto s
	}
	bu = 0
	ar = *(*int32)(unsafe.Add(a, _consts[25]))
	as = ar + 1
	*(*int32)(unsafe.Add(a, _consts[25])) = as
	bv = *(*int32)(unsafe.Add(a, _consts[30]))
	if ar < bv {
		aw = as
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = P
	bw = 0
	at = *(*int32)(unsafe.Add(a, _consts[25]))
	Q = *(*int32)(unsafe.Add(a, _consts[30]))
	if at <= Q {
		au = Q
		goto t
	}
	R = Q
u:
	if R != 0 {
		goto v
	}
	r = 8
w:
	if r < at {
		R = r
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = r
	au = r
t:
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[31]))
	av = Fn461(m, by, au*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[31])) = av
	if av != 0 {
		goto x
	}
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = di
	m.G0 = b + 2768
	return
a:
	cm = int32(m.ExcTag)
	dg = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cm == 0 {
		goto z
	}
	m.ExcPending = 1
A:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = e
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	aB = 72
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<1)+uint32(_consts[3]))))
	S = aA * 12
	x = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4])))
	bG = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[5])))
	if uint32(bG) <= uint32(x) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4]))) = x + aC
	bH = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bH+int32(uint32(x)>>4)))) = uint8(aB)
	y = x
C:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	z = o + y
	ah = 4648515259911372800
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = ah
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = y + 16
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = i
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ah
	a9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(y)
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a8
	cL = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a9
	Fn232(m, b+544, b+232, b+216, b+200, b+184)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cN
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if bK != 0 {
		goto i
	}
	dn = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(dn) != 0 {
		goto i
	}
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ba
D:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	cX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c0
	Fn742(m, b+432, b+136, b+120, b+104, b+88)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c2
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(l1)
	aN = o + l1
	dq = *(*float64)(unsafe.Add(a, uint32(aN)+2344))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = dq
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(aN)+2352)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = d
	aO = b + 384
	b3 = 2
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[3]))))
	Z = aP * 12
	E = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[4])))
	b4 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[5])))
	if uint32(b4) <= uint32(E) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[4]))) = E + aQ
	b5 = *(*int32)(unsafe.Add(a, _consts[6]))
	b6 = 7
	*(*uint8)(unsafe.Add(a, uint32(b5+int32(uint32(E)>>4)))) = uint8(b6)
	F = E
F:
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aO))) = base.F64_convert_i32_u(F)
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	G = b9 + F
	*(*uint16)(unsafe.Add(a, uint32(G)+2)) = uint16(b3)
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(b8)
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = 65536
	aR = F + 16
	aS = 2147483647
	if uint32(aR) < uint32(aS) {
		goto G
	}
	aT = aS
H:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aT
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c5
	dr = *(*float64)(unsafe.Add(a, uint32(b)+640))
	H = o + base.I32_trunc_sat_f64_u(dr)
	ca = 2
	*(*uint8)(unsafe.Add(a, uint32(H)+16)) = uint8(ca)
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = 4607182418800017408
	cb = 1
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(cb)
	aU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	if aU != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = e
	cc = 0
	cd = m.G0
	g = cd - 32
	m.G0 = g
	ce = *(*int32)(unsafe.Add(a, _consts[0]))
	t = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[33])))
	aa = Fn2053(m, t, t)
	a = m.M
	aV = t << 3
	if aV == cc {
		goto J
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	cf = *(*int32)(unsafe.Add(a, uint32(ab+aa)+4))
	base.MemoryCopy(m, ab+cf, ab+99776, aV)
J:
	if t < 1 {
		goto K
	}
	cg = 0
	ch = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = 99776
	ad = cg
	ae = ch
L:
	be = *(*int64)(unsafe.Add(a, uint32(ae+ac)))
	if be&-8796093022208 != -1618481116086272 {
		aW = ae
		goto M
	}
	ci = Fn2062(m, base.I32_wrap_i64(be))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(ci)
	bf = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bf
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bf
	c6 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = c6
	Fn2059(m, aa, ad, g)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = cj
M:
	aX = ad + 1
	if t != aX {
		ac = ac + 8
		ad = aX
		ae = aW
		goto L
	}
K:
	m.G0 = g + 32
	bg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bg
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = d
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	Fn994(m, b+352, b+72, 1056672, b+56)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = d
	da = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = df
	Fn663(m, b+336, b+40, b+24, b+8)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto y
s:
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cK
	d = p
	e = P
	goto d
e:
	if az != 0 {
		goto O
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = v
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	Fn1302(m, b+592, b+264, b+248)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = bD + -1
	cH = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cI
	d = v
	e = w
	goto d
l:
	if al == 6 {
		goto P
	}
	bh = float64(0)
Q:
	ai = bh
	goto r
n:
	bq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	k = *(*int64)(unsafe.Add(a, uint32(am+bq)))
	if k == 0 {
		a4 = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = a4
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = a4
		goto b
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
		goto b
	}
	if k&4398046511104 != 0 {
		Fn1964(m, c+32, k)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665148671816368128
	goto g
o:
	cx = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cy
	Fn1036(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	dk = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dk))
	goto g
q:
	dl = *(*float64)(unsafe.Add(a, uint32(ao)))
	L = base.I32_trunc_sat_f64_u(dl)
	if ap == L {
		q = 1
		goto c
	}
	br = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	O = N + L
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	if bs != aq {
		goto R
	}
	if a6 == 195 {
		goto S
	}
	bt = Fn2073(m, ap, L, aq)
	a = m.M
	q = bt
	goto c
R:
	q = br
	goto c
S:
	cB = *(*int64)(unsafe.Add(a, uint32(O+4)))
	cC = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[28])))
	cD = *(*int64)(unsafe.Add(a, uint32(O+4)))
	cE = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[28])))
	q = base.B2i32(cB == cC) & base.B2i32(cD == cE)
	goto c
P:
	bh = float64(1)
	goto Q
h:
	bA = *(*int32)(unsafe.Add(a, _consts[31]))
	ax = bA + aw*164 + -164
	ay = b + 332
	if ay == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	v = p
	w = P
	az = 0
	goto e
x:
	bz = *(*int32)(unsafe.Add(a, _consts[25]))
	aw = bz
	goto h
v:
	r = R << 1
	goto w
T:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = bF + -1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 4681583621872549888
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a7
	dm = *(*float64)(unsafe.Add(a, uint32(b)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a7
	d = v
	e = w
	goto d
B:
	bI = Fn1985(m, aC, aB)
	a = m.M
	y = bI
	goto C
i:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = d
	aD = b + 624
	bL = 2
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<1)+uint32(_consts[3]))))
	T = aE * 12
	A = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[4])))
	bM = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[5])))
	if uint32(bM) <= uint32(A) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[4]))) = A + aF
	bN = *(*int32)(unsafe.Add(a, _consts[6]))
	bO = 7
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(A)>>4)))) = uint8(bO)
	B = A
V:
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_convert_i32_u(B)
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	C = bR + B
	*(*uint16)(unsafe.Add(a, uint32(C)+2)) = uint16(bL)
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(bQ)
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = 65536
	aG = B + 16
	aH = 2147483647
	if uint32(aG) < uint32(aH) {
		goto W
	}
	aI = aH
X:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aI
	do = *(*float64)(unsafe.Add(a, uint32(b)+624))
	D = o + base.I32_trunc_sat_f64_u(do)
	dp = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(D)+24)) = dp
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*uint8)(unsafe.Add(a, uint32(D)+16)) = uint8(cQ)
	bS = 1
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(bS)
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34])))
	if aJ != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = e
	bT = 0
	bU = m.G0
	f = bU - 32
	m.G0 = f
	bV = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[35])))
	U = Fn2053(m, s, s)
	a = m.M
	aK = s << 3
	if aK == bT {
		goto Z
	}
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	bW = *(*int32)(unsafe.Add(a, uint32(V+U)+4))
	base.MemoryCopy(m, V+bW, V+99752, aK)
Z:
	if s < 1 {
		goto aa
	}
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
	W = 99752
	X = bX
	Y = bY
ab:
	bb = *(*int64)(unsafe.Add(a, uint32(Y+W)))
	if bb&-8796093022208 != -1618481116086272 {
		aL = Y
		goto ac
	}
	bZ = Fn2062(m, base.I32_wrap_i64(bb))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(bZ)
	bc = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bc
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bc
	cR = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = cR
	Fn2059(m, U, X, f)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = b0
ac:
	aM = X + 1
	if s != aM {
		W = W + 8
		X = aM
		Y = aL
		goto ab
	}
aa:
	m.G0 = f + 32
	bd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bd
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(U)
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = d
	cS = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bd
	Fn994(m, b+448, b+168, 1056600, b+152)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
ad:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cW
	goto D
U:
	bP = Fn1985(m, aF, 7)
	a = m.M
	B = bP
	goto V
W:
	aI = aG
	goto X
Y:
	*(*uint16)(unsafe.Add(a, uint32(D)+6)) = uint16(aJ)
	goto ad
E:
	b7 = Fn1985(m, aQ, 7)
	a = m.M
	F = b7
	goto F
G:
	aT = aR
	goto H
I:
	*(*uint16)(unsafe.Add(a, uint32(H)+6)) = uint16(aU)
	goto N
z:
	aY = int32(dg)
	m.G0 = b
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	af = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = b + 332
	a1 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if a1 == 0 {
		goto j
	}
	if a0 == 0 {
		goto j
	}
	cn = *(*int32)(unsafe.Add(a, uint32(af)))
	if cn == a0 {
		goto ae
	}
	ag = 0
af:
	if ag != 0 {
		co = *(*int32)(unsafe.Add(a, uint32(b)+2764))
		cp = *(*int32)(unsafe.Add(a, uint32(b)+2760))
		aj = ag
		u = co
		l = cp
		ak = aZ
		goto k
	}
	Fn23(m, af, aZ)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	ag = a1
	goto af
}
func Fn264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aF, b, aG, aH, aI, aJ, aK, aL, C, D, E, w, k, aM, aN, aO int32
	var h, l, F, aP, G, aQ, x, H, I, aR, aS, J, aT, aU, aV, aW int32
	var aX, aY, K, aZ, L, N, y, n, a0, a1, a2, a3, e, O, a4, o int32
	var a5, a6, a7, a8, P, Q, z, p, a9, ba, bb, bc, i, bd, R, q int32
	var S, be, bf, bg, bh, bi, bj, T, bk, bl, bm, U, V, W, A, r int32
	var bn, bo, bp, j, s, X, bq, Y, br, B, Z, aa, bs, bt, ab, bu int32
	var bv, bw, bx int32
	var f, by, bz, bA, bB, ac, ad, ae, af, ag, t, ah, ai, bC, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, aj, ak, bP, bQ, al, am int64
	var bR, bS, bT, bU, an, ao, bV, bW, bX, bY, u, bZ, ap, aq, b0, b1 int64
	var b2, b3, b4, ar, as, b5, b6, g, b7, b8, b9, ca, cb, cc, cd, ce int64
	var at, au, cf, cg, av, ch, ci, cj, aw, ax, ay, az, aA, v, aB, aC int64
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, aD int64
	var cx, c, cy, aE, d float64
	aF = m.G0
	b = aF - 2976
	m.G0 = b
	if 33030144 <= uint32(b+928) {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aG-(b+928)) < 131073 {
		goto e
	}
	Fn465(m, b+928)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = f
	aI = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if aI != 7 {
		goto f
	}
	cx = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(cx) != 0 {
		goto f
	}
	by = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bz
	Fn2092(m, b+912, b+112, 89656, 1108800)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if aK != 72 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	D = 72
	E = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[3]))))
	w = C * 12
	k = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	aM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5])))
	if uint32(aM) <= uint32(k) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4]))) = k + E
	aN = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aN+int32(uint32(k)>>4)))) = uint8(D)
	h = k
n:
	l = aL + h
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	bA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bB
	F = b + 32
	c = *(*float64)(unsafe.Add(a, uint32(F)))
	ac = *(*int64)(unsafe.Add(a, uint32(F)+8))
	ad = ac + -1
	if 3 < uint64(ad) {
		goto b
	}
	switch base.I32_wrap_i64(ad) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	ae = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ae) {
		goto p
	}
	af = ae
q:
	t = af
g:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	J = aS + h
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	if t == 0 {
		goto r
	}
	ah = t
s:
	*(*int64)(unsafe.Add(a, uint32(J+aR)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(h)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	bC = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b))) = bE
	Fn660(m, b+896, b+16, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
c:
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bx == 0 {
		goto t
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cw
u:
	m.G0 = b + 2976
	return
a:
	return
f:
	bN = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bO
	Fn2092(m, b+912, b+608, 89640, 1108872)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ak
	bP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bQ
	Fn1289(m, b+864, b+592, b+576)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if aY == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = 0
h:
	at = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = at
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = au
	cf = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	Fn1292(m, b+656, b+256, b+240)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = av
	ch = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ch
	if base.I32_wrap_i64(av) != 72 {
		goto w
	}
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	V = 72
	W = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[3]))))
	A = U * 12
	r = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	bn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	if uint32(bn) <= uint32(r) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4]))) = r + W
	bo = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bo+int32(uint32(r)>>4)))) = uint8(V)
	j = r
y:
	s = bm + j
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	ci = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cj
	X = b + 160
	d = *(*float64)(unsafe.Add(a, uint32(X)))
	aw = *(*int64)(unsafe.Add(a, uint32(X)+8))
	ax = aw + -1
	if 3 < uint64(ax) {
		goto d
	}
	switch base.I32_wrap_i64(ax) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto z
	}
	ay = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(ay) {
		goto A
	}
	az = ay
B:
	v = az
i:
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = bt + j
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1
	if v == 0 {
		goto C
	}
	aB = v
D:
	*(*int64)(unsafe.Add(a, uint32(ab+bs)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(j)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	ck = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cm
	Fn660(m, b+656, b+144, b+128)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto c
l:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bG
	Fn2092(m, b+832, b+96, 108416, 1253592)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bM
	Fn1291(m, b+896, b+80, b+64, b+48)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto c
m:
	aO = Fn1985(m, E, D)
	a = m.M
	h = aO
	goto n
b:
	t = ac<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto g
o:
	if base.F64_ge(c, float64(0)) == 0 {
		goto E
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
E:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto j
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto j
	}
	I = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
F:
	t = base.I64_extend_i32_u(I) | -2212217395085312
	goto g
p:
	af = 9221120237041090560
	goto q
j:
	aP = 0
	G = Fn1963(m, aP, 4)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	x = G + aQ
	ag = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(x))) = base.F64_lt(c, float64(0))
	if uint64(ag) < 4294967296 {
		goto G
	}
	H = 2
H:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = H
	I = G
	goto F
G:
	H = 1
	goto H
r:
	ah = -2243003720663040
	goto s
v:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 2
	cy = *(*float64)(unsafe.Add(a, uint32(b)+864))
	K = base.I32_trunc_sat_f64_u(cy)
	if K != 0 {
		goto I
	}
	aE = float64(1)
J:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aE
	if K != 0 {
		goto h
	}
	aZ = 4
	L = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[3]))))
	y = L * 12
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4])))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	if uint32(a0) <= uint32(n) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4]))) = n + N
	a1 = *(*int32)(unsafe.Add(a, _consts[6]))
	a2 = 72
	*(*uint8)(unsafe.Add(a, uint32(a1+int32(uint32(n)>>4)))) = uint8(a2)
	e = n
L:
	O = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	o = a4 + e
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = al
	am = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = am
	bR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = al
	Fn1292(m, b+800, b+560, b+544)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bU
	Fn2059(m, e, 0, b+528)
	a = m.M
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = an
	ao = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ao
	bV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = an
	Fn1292(m, b+768, b+512, b+496)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bY
	Fn2059(m, e, 1, b+480)
	a = m.M
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	P = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[3]))))
	z = P * 12
	p = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	if uint32(a9) <= uint32(p) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4]))) = p + Q
	ba = *(*int32)(unsafe.Add(a, _consts[6]))
	bb = 72
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(p)>>4)))) = uint8(bb)
	i = p
N:
	bd = 0
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	q = R + i
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 4
	S = i + 16
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(q))) = a7
	base.MemoryFill(m, R+S, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(a8+i))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(i)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bZ
	Fn2059(m, e, 2, b+464)
	a = m.M
	ap = 7
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ap
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ap
	Fn2059(m, e, 3, b+448)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(e)
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	b3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b2
	Fn1296(m, b+848, b+432, b+416, b+400)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ar
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = as
	b5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	b6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b5
	Fn1292(m, b+896, b+384, b+368)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[29]))
	bi = Fn1963(m, bg, 6)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	T = bi + bj
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(T))) = bh + 335
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ce
	Fn264(m, b+656, b+352, l2, b+336, b+320, b+304, b+288, b+272)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto h
I:
	aE = float64(0)
	goto J
K:
	a3 = Fn1985(m, N, 72)
	a = m.M
	e = a3
	goto L
M:
	bc = Fn1985(m, Q, 72)
	a = m.M
	i = bc
	goto N
w:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = co
	Fn2092(m, b+832, b+224, 108416, 1253664)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cu
	Fn1291(m, b+656, b+208, b+192, b+176)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto c
x:
	bp = Fn1985(m, W, V)
	a = m.M
	j = bp
	goto y
d:
	v = aw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto i
z:
	if base.F64_ge(d, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
O:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto k
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto k
	}
	aa = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
P:
	v = base.I64_extend_i32_u(aa) | -2212217395085312
	goto i
A:
	az = 9221120237041090560
	goto B
k:
	bq = 0
	Y = Fn1963(m, bq, 4)
	a = m.M
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	B = Y + br
	aA = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(B))) = base.F64_lt(d, float64(0))
	if uint64(aA) < 4294967296 {
		goto Q
	}
	Z = 2
R:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = Z
	aa = Y
	goto P
Q:
	Z = 1
	goto R
C:
	aB = -2243003720663040
	goto D
t:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	goto u
}
func Fn293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bo, b, bp, bq, E, n, br, bs, c, ae, F, bt, bu, bv, af, ag int32
	var ah, ai, G, bw, H, I, bx, by, bz, bA, bB, bC, r, bD, aj, o int32
	var bE, bF, d, ak, J, bG, bH, bI, al, am, an, ao, K, bJ, L, N int32
	var bK, bL, s, bM, bN, O, P, Q, bO, bP, u, v, ap, bQ, bR, w int32
	var aq, bS, bT, bU, R, S, T, ar, as, at, au, U, x, bV, bW, bX int32
	var t, y, av, bY, aw, bZ, V, ax, ay, b0, b1, az, b2, aA, aB, aC int32
	var W, z, b3, b4, b5, p, A, aD, b6, aE, b7, X, aF, aG, b8, b9 int32
	var aH, aI, ca, aJ, cb, Y, aK, aL, cc, aM, cd, ce, cf, cg, ch int32
	var q, aN, ci, cj, aO, k, aP, aQ, ck, cl, cm, cn, co, aR, cp, cq int64
	var cr, cs, aS, l, aT, aU, ct, cu, cv, cw, cx, aV, cy, cz, cA, cB int64
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, Z, cM, cN, cO, cP, cQ int64
	var cR, cS, aa, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int64
	var c6, c7, c8, c9, da, db, aW, aX, aY, aZ, a0, B, a1, i, a2, dc int64
	var dd, de, df, dg, a3, a4, a5, a6, a7, a8, a9, C, ba, dh, di, bb int64
	var bc, bd, be, bf, D, bg, j, bh, bi, bj, dj, e, dk, dl, dm, dn int64
	var do, dp, dq, dr int64
	var ds, dt, du, dv, ab, dw, dx, dy, bk, bl, dz, ac, bm, ad, bn, dA float64
	var f, g, h float64
	bo = m.G0
	b = bo - 2912
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bp-(b+848)) < 131073 {
		goto m
	}
	Fn465(m, b+848)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
m:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = q
	aN = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if aN != 7 {
		goto y
	}
	ds = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(ds) == 0 {
		goto b
	}
y:
	E = base.I32_wrap_i64(aN)
	if E != 33 {
		goto z
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cj
	n = b + 784
	br = 0
	bs = m.G0
	c = bs - 48
	m.G0 = c
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	dt = *(*float64)(unsafe.Add(a, uint32(b+544)))
	F = ae + base.I32_trunc_sat_f64_u(dt)
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if bt == br {
		goto A
	}
	bu = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bu != 0 {
		goto B
	}
A:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aO
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aO
c:
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aQ
	ck = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ck
	af = base.I32_wrap_i64(aQ)
	if af == 33 {
		goto C
	}
	if af != 6 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665131079630323712
n:
	m.G0 = c + 48
	cn = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = co
	ag = b + 528
	ah = 7664
	ai = 6
	aR = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	if aR&-129 == 67 {
		goto E
	}
	r = 0
d:
	ab = base.F64_convert_i32_s(r)
F:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = ab
	if base.F64_eq(ab, float64(0)) != 0 {
		goto b
	}
	cp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cq
	Fn2092(m, b+832, b+512, 31320, 1135440)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if aj != 33 {
		goto G
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cs
	o = b + 768
	bE = 0
	bF = m.G0
	d = bF - 48
	m.G0 = d
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	dw = *(*float64)(unsafe.Add(a, uint32(b+496)))
	J = ak + base.I32_trunc_sat_f64_u(dw)
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	if bG == bE {
		goto H
	}
	bH = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if bH != 0 {
		goto I
	}
H:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aS
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aS
e:
	aU = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aU
	ct = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ct
	al = base.I32_wrap_i64(aU)
	if al == 33 {
		goto J
	}
	if al != 6 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(o))) = 4665131079630323712
o:
	m.G0 = d + 48
	cw = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cx
	am = b + 480
	an = 7648
	ao = 8
	aV = *(*int64)(unsafe.Add(a, uint32(am)+8))
	if aV&-129 == 67 {
		goto L
	}
	s = 0
f:
	bl = base.F64_convert_i32_s(s)
M:
	if base.F64_eq(bl, float64(0)) != 0 {
		goto N
	}
	cC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cD
	Fn292(m, b+800, l1, b+288)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bN == 0 {
		goto O
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cH
	O = b + 272
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if P < 6 {
		goto p
	}
	if P&2147483519 == 67 {
		goto p
	}
	dz = *(*float64)(unsafe.Add(a, uint32(O)))
	if base.B2i32(P != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dz) != 0) != 0 {
		Q = O
		goto P
	}
p:
	Q = b + 256
P:
	cI = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cJ
h:
	m.G0 = b + 2912
	return
a:
	return
i:
	do = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dp
	Fn248(m, b+752, l1, b+416)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dr
	Fn1981(m, b+400)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	as = 72
	at = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(at<<1)+uint32(_consts[3]))))
	U = at * 12
	x = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[4])))
	bV = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[5])))
	if uint32(bV) <= uint32(x) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[4]))) = x + au
	bW = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bW+int32(uint32(x)>>4)))) = uint8(as)
	t = x
R:
	y = ar + t
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = t + 16
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	da = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = db
	av = b + 240
	f = *(*float64)(unsafe.Add(a, uint32(av)))
	aW = *(*int64)(unsafe.Add(a, uint32(av)+8))
	aX = aW + -1
	if 3 < uint64(aX) {
		goto j
	}
	switch base.I32_wrap_i64(aX) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto S
	}
	aY = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aY) {
		goto T
	}
	aZ = aY
U:
	B = aZ
q:
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	az = b1 + t
	*(*int32)(unsafe.Add(a, uint32(az))) = 1
	if B == 0 {
		goto V
	}
	a1 = B
W:
	*(*int64)(unsafe.Add(a, uint32(az+b0)+16)) = a1
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(t)
	a2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	dc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a2
	de = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dc
	Fn750(m, b+2896, b+224, b+208, b+192, b+176)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dg
	aA = 72
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1)+uint32(_consts[3]))))
	W = aB * 12
	z = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[4])))
	b3 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[5])))
	if uint32(b3) <= uint32(z) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[4]))) = z + aC
	b4 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(b4+int32(uint32(z)>>4)))) = uint8(aA)
	p = z
Y:
	A = ar + p
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = p + 16
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	a3 = 4646412993679065088
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a3
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a3
	aD = b + 160
	g = *(*float64)(unsafe.Add(a, uint32(aD)))
	a5 = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	a6 = a5 + -1
	if 3 < uint64(a6) {
		goto k
	}
	switch base.I32_wrap_i64(a6) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto Z
	}
	a7 = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(a7) {
		goto aa
	}
	a8 = a7
ab:
	C = a8
r:
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = b9 + p
	*(*int32)(unsafe.Add(a, uint32(aH))) = 1
	if C == 0 {
		goto ac
	}
	ba = C
ad:
	*(*int64)(unsafe.Add(a, uint32(aH+b8)+16)) = ba
	dh = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = di
	aI = b + 144
	h = *(*float64)(unsafe.Add(a, uint32(aI)))
	bb = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	bc = bb + -1
	if 3 < uint64(bc) {
		goto l
	}
	switch base.I32_wrap_i64(bc) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto ae
	}
	bd = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(bd) {
		goto af
	}
	be = bd
ag:
	D = be
s:
	cc = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = cc + p
	*(*int32)(unsafe.Add(a, uint32(aM))) = 2
	if D == 0 {
		goto ah
	}
	bg = D
ai:
	*(*int64)(unsafe.Add(a, uint32(aM+8)+16)) = bg
	*(*int32)(unsafe.Add(a, uint32(A))) = 2
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = j
	bh = 4646412993679065088
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = j
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bi
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(p)
	bj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bj
	dj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dj
	Fn232(m, b+816, b+128, b+112, b+96, b+80)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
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
	dk = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dl
	Fn742(m, b+608, b+64, b+48, b+32, b+16)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b))) = dn
	Fn1981(m, b)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ab = base.F64_convert_i32_u(base.B2i32(2 < uint32(E&-5)) & base.B2i32(E&-129 != 67))
	goto F
B:
	bv = *(*int32)(unsafe.Add(a, uint32(F)+4))
	k = *(*int64)(unsafe.Add(a, uint32(ae+bv)))
	if k == 0 {
		aP = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = aP
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = aP
		goto c
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
		goto c
	}
	if k&4398046511104 != 0 {
		Fn1964(m, c+32, k)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto c
D:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665148671816368128
	goto n
C:
	cl = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cm
	Fn1036(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	du = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(du))
	goto n
E:
	dv = *(*float64)(unsafe.Add(a, uint32(ag)))
	G = base.I32_trunc_sat_f64_u(dv)
	if ah == G {
		r = 1
		goto d
	}
	bw = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	I = H + G
	bx = *(*int32)(unsafe.Add(a, uint32(I)))
	if bx != ai {
		goto aj
	}
	if aR == 195 {
		goto ak
	}
	by = Fn2073(m, ah, G, ai)
	a = m.M
	r = by
	goto d
aj:
	r = bw
	goto d
ak:
	bz = *(*int32)(unsafe.Add(a, uint32(I+4)))
	bA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[9])))
	bB = *(*int32)(unsafe.Add(a, uint32(I+6)))
	bC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[10])))
	r = base.B2i32(bz == bA) & base.B2i32(bB == bC)
	goto d
G:
	if aj == 6 {
		goto al
	}
	bk = float64(0)
am:
	bl = bk
	goto M
I:
	bI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	l = *(*int64)(unsafe.Add(a, uint32(ak+bI)))
	if l == 0 {
		aT = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = aT
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aT
		goto e
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = l
		goto e
	}
	if l&4398046511104 != 0 {
		Fn1964(m, d+32, l)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto e
K:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(o))) = 4665148671816368128
	goto o
J:
	cu = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cv
	Fn1036(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	dx = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dx))
	goto o
L:
	dy = *(*float64)(unsafe.Add(a, uint32(am)))
	K = base.I32_trunc_sat_f64_u(dy)
	if an == K {
		s = 1
		goto f
	}
	bJ = 0
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	N = L + K
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	if bK != ao {
		goto an
	}
	if aV == 195 {
		goto ao
	}
	bL = Fn2073(m, an, K, ao)
	a = m.M
	s = bL
	goto f
an:
	s = bJ
	goto f
ao:
	cy = *(*int64)(unsafe.Add(a, uint32(N+4)))
	cz = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[28])))
	cA = *(*int64)(unsafe.Add(a, uint32(N+4)))
	cB = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[28])))
	s = base.B2i32(cy == cz) & base.B2i32(cA == cB)
	goto f
al:
	bk = float64(1)
	goto am
O:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c9
	goto h
N:
	cK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cL
	Fn2092(m, b+2896, b+464, 73488, 1136520)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Z
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cM
	bP = *(*int32)(unsafe.Add(a, _consts[0]))
	u = bP + l1
	ac = *(*float64)(unsafe.Add(a, uint32(u)+2344))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2352)))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = base.I64_extend_i32_u(v)
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = ac
	bm = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if Z != 1 {
		goto ap
	}
	if v != 1 {
		goto g
	}
	if base.F64_eq(bm, ac) != 0 {
		goto i
	}
g:
	cR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cS
	Fn2092(m, b+2896, b+384, 73488, 1136664)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aa
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cT
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 37
	ad = *(*float64)(unsafe.Add(a, uint32(u)+2056))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2064)))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = base.I64_extend_i32_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = ad
	bn = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if aa != 1 {
		goto aq
	}
	if w != 1 {
		goto b
	}
	if base.F64_ne(bn, ad) != 0 {
		goto b
	}
t:
	cY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cZ
	Fn2092(m, b+800, b+336, 74768, 1136736)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bU == 0 {
		goto ar
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c3
	R = b + 320
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if S < 6 {
		goto u
	}
	if S&2147483519 == 67 {
		goto u
	}
	dA = *(*float64)(unsafe.Add(a, uint32(R)))
	if base.B2i32(S != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dA) != 0) != 0 {
		T = R
		goto as
	}
u:
	T = b + 304
as:
	c4 = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c5
	goto h
ap:
	ap = base.I32_wrap_i64(Z)
	if ap&-129 != 67 {
		goto at
	}
	if v&127 == 67 {
		goto au
	}
at:
	if ap != v {
		goto g
	}
	if base.I32_trunc_sat_f64_u(bm) != base.I32_trunc_sat_f64_u(ac) {
		goto g
	}
	goto i
au:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cQ
	bQ = Fn2075(m, b+448, b+432)
	a = m.M
	if bQ != 0 {
		goto i
	}
	goto g
aq:
	aq = base.I32_wrap_i64(aa)
	if aq&-129 != 67 {
		goto av
	}
	if w&127 == 67 {
		goto aw
	}
av:
	if aq != w {
		goto b
	}
	if base.I32_trunc_sat_f64_u(bn) == base.I32_trunc_sat_f64_u(ad) {
		goto t
	}
	goto b
aw:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cX
	bS = Fn2075(m, b+368, b+352)
	a = m.M
	if bS == 0 {
		goto b
	}
	goto t
ar:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c7
	goto h
Q:
	bX = Fn1985(m, au, as)
	a = m.M
	t = bX
	goto R
j:
	B = aW<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto q
S:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ax
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto j
	}
ax:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto v
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto v
	}
	ay = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ay:
	B = base.I64_extend_i32_u(ay) | -2212217395085312
	goto q
T:
	aZ = 9221120237041090560
	goto U
v:
	bY = 0
	aw = Fn1963(m, bY, 4)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	V = aw + bZ
	a0 = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(V))) = base.F64_lt(f, float64(0))
	if uint64(a0) < 4294967296 {
		goto az
	}
	ax = 2
aA:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = ax
	ay = aw
	goto ay
az:
	ax = 1
	goto aA
V:
	a1 = -2243003720663040
	goto W
X:
	b5 = Fn1985(m, aC, aA)
	a = m.M
	p = b5
	goto Y
k:
	C = a5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto r
Z:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aB
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto k
	}
aB:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto w
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto w
	}
	aG = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
aC:
	C = base.I64_extend_i32_u(aG) | -2212217395085312
	goto r
aa:
	a8 = 9221120237041090560
	goto ab
w:
	b6 = 0
	aE = Fn1963(m, b6, 4)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	X = aE + b7
	a9 = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(X))) = base.F64_lt(g, float64(0))
	if uint64(a9) < 4294967296 {
		goto aD
	}
	aF = 2
aE:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aF
	aG = aE
	goto aC
aD:
	aF = 1
	goto aE
ac:
	ba = -2243003720663040
	goto ad
l:
	D = bb<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto s
ae:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aF
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto l
	}
aF:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto x
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto x
	}
	aL = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
aG:
	D = base.I64_extend_i32_u(aL) | -2212217395085312
	goto s
af:
	be = 9221120237041090560
	goto ag
x:
	ca = 0
	aJ = Fn1963(m, ca, 4)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = aJ + cb
	bf = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(Y))) = base.F64_lt(h, float64(0))
	if uint64(bf) < 4294967296 {
		goto aH
	}
	aK = 2
aI:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aK
	aL = aJ
	goto aG
aH:
	aK = 1
	goto aI
ah:
	bg = -2243003720663040
	goto ai
}
func Fn408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ay, b, az, aA, aB, j, C, D, t, k, aC, aD, aE, aF, g, aG int32
	var E, l, F, aH, aI, G, aJ, H, I, u, n, aK, aL, aM, aN, o int32
	var aO, aP, p, J, K, L, c, aQ, N, aR, O, aS, aT, e, aU, h int32
	var v, P, w, aV, aW, aX, x, y, z, aY, aZ, Q, R, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, S, T, U, A, q, bd int32
	var be, bf, i, r, V, bg, W, bh, B, X, Y, bi, bj, Z, bk, bl int32
	var bm, bn, aa, bo, bp, bq, br int32
	var ab, bs, bt, bu, bv, bw, bx, by, bz, f, bA, bB, bC, bD, ac, ad int64
	var bE, ae, bF, bG, bH, bI, bJ, bK, bL, af, bM, bN, bO, bP, bQ, ag int64
	var bR, bS, bT, bU, bV, bW, ah, bX, ai, bY, bZ, aj, b0, b1, b2, b3 int64
	var b4, ak, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, al, ch int64
	var ci, cj, ck, cl, cm, cn, am, an, ao, ap, aq, s, ar, as, co, cp int64
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, at, cB, cC, au, av int64
	var cD, cE, cF, cG int64
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, d, aw float64
	var ax float64
	ay = m.G0
	b = ay - 2624
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(az-(b+560)) < 131073 {
		goto c
	}
	Fn465(m, b+560)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
c:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ab
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cH = *(*float64)(unsafe.Add(a, uint32(l3)))
	aB = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[3]))))
	t = C * 12
	k = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4])))
	aC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
	if uint32(aC) <= uint32(k) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4]))) = k + D
	aD = *(*int32)(unsafe.Add(a, _consts[6]))
	aE = 72
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(k)>>4)))) = uint8(aE)
	g = k
i:
	aG = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	l = E + g
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 4
	F = g + 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	base.MemoryFill(m, E+F, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(j+g))) = 0
	bt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bw
	Fn399(m, b+2608)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	cI = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	Fn399(m, b+512)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bz
	G = b + 480
	aJ = 16
	H = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[3]))))
	u = H * 12
	n = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	aK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	if uint32(aK) <= uint32(n) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4]))) = n + I
	aL = *(*int32)(unsafe.Add(a, _consts[6]))
	aM = 7
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(n)>>4)))) = uint8(aM)
	o = n
k:
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_convert_i32_u(o)
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	p = aP + o
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(aJ)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(aO)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 65536
	J = o + 16
	K = 2147483647
	if uint32(J) < uint32(K) {
		goto l
	}
	L = K
m:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = L
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+480))
	c = j + base.I32_trunc_sat_f64_u(cJ)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = -4616189618054758400
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = cH
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16908545
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_u(g)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(bs)
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = f
	aQ = 328
	*(*uint16)(unsafe.Add(a, uint32(c)+21)) = uint16(aQ)
	cK = *(*float64)(unsafe.Add(a, uint32(b)+544))
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = cK
	bA = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = f
	bB = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(bB)
	cL = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = cL
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(bA)
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = cI
	N = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+89)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(c)+90)) = uint8(bx)
	cM = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = cM
	bC = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(c)+91)) = uint8(bC)
	cN = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = cN
	bD = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(bD)
	*(*uint8)(unsafe.Add(a, uint32(c)+93)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = f
	aR = 14
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aR)
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38])))
	if O != 0 {
		goto n
	}
	aS = 0
	aT = m.G0
	e = aT - 32
	m.G0 = e
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[39])))
	v = Fn2053(m, h, h)
	a = m.M
	P = h << 3
	if P == aS {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = *(*int32)(unsafe.Add(a, uint32(w+v)+4))
	base.MemoryCopy(m, w+aV, w+103832, P)
o:
	if h < 1 {
		goto p
	}
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	x = 103832
	y = aW
	z = aX
q:
	ac = *(*int64)(unsafe.Add(a, uint32(z+x)))
	if ac&-8796093022208 != -1618481116086272 {
		Q = z
		goto r
	}
	aY = Fn2062(m, base.I32_wrap_i64(ac))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(aY)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ad
	bE = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = bE
	Fn2059(m, v, y, e)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = aZ
r:
	R = y + 1
	if h != R {
		x = x + 8
		y = R
		z = Q
		goto q
	}
p:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(v)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ae
	bF = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bH
	Fn994(m, b+2608, b+400, 1059480, b+384)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
s:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l4))) = bJ
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a1 != 7 {
		goto t
	}
	cO = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(cO) == 0 {
		goto d
	}
t:
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bL
	Fn2092(m, b+2608, b+368, 88688, 1185984)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	af = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = cP
	if base.I32_wrap_i64(af) != 1 {
		goto u
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bN
v:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_add(cQ, float64(1))
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bQ
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ag
	if base.I32_wrap_i64(ag) == 0 {
		goto w
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bU
	Fn718(m, b+2608, b+336, 88688, b+320, 1186056, 1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bW
	Fn2092(m, b+544, b+304, 88784, 1186128)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = ah
	bX = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l5))) = bX
	ai = ah & 4294967295
	if ai != 7 {
		goto x
	}
	cR = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(cR) == 0 {
		goto e
	}
x:
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bZ
	Fn2092(m, b+2608, b+288, 88832, 1186200)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = cS
	if base.I32_wrap_i64(aj) != 1 {
		goto y
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b1
z:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	cT = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_add(cT, float64(1))
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b4
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ak
	if base.I32_wrap_i64(ak) == 0 {
		goto A
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b8
	Fn718(m, b+2608, b+256, 88832, b+240, 1186272, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cc
	Fn2092(m, b+512, b+224, 88688, 1059552)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if ba != 1 {
		goto B
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ce
C:
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = al
	cU = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_add(cU, float64(1))
	ch = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	Fn718(m, b+2608, b+192, 88688, b+176, 1059624, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if ai != 72 {
		goto D
	}
	S = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	T = 72
	U = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[3]))))
	A = S * 12
	q = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	bd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	if uint32(bd) <= uint32(q) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4]))) = q + U
	be = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(be+int32(uint32(q)>>4)))) = uint8(T)
	i = q
F:
	r = j + i
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	cm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cn
	V = b + 96
	d = *(*float64)(unsafe.Add(a, uint32(V)))
	am = *(*int64)(unsafe.Add(a, uint32(V)+8))
	an = am + -1
	if 3 < uint64(an) {
		goto b
	}
	switch base.I32_wrap_i64(an) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto G
	}
	ao = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(ao) {
		goto H
	}
	ap = ao
I:
	s = ap
f:
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = bj + i
	*(*int32)(unsafe.Add(a, uint32(Z))) = 1
	if s == 0 {
		goto J
	}
	ar = s
K:
	*(*int64)(unsafe.Add(a, uint32(Z+bi)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(i)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	co = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cq
	Fn660(m, b+496, b+80, b+64)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
e:
	cz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cA
	Fn2092(m, b+2608, b+48, 88760, 1186344)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	at = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = at
	*(*float64)(unsafe.Add(a, uint32(l2))) = aw
	if base.I32_wrap_i64(at) == 7 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4607182418800017408
M:
	cB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cC
	Fn2092(m, b+2608, b+32, 88800, 1059696)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cE
	Fn403(m, b+512, l1, b+16, b)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
d:
	cF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cG
	m.G0 = b + 2624
	return
a:
	return
h:
	aF = Fn1985(m, D, 72)
	a = m.M
	g = aF
	goto i
j:
	aN = Fn1985(m, I, 7)
	a = m.M
	o = aN
	goto k
l:
	L = J
	goto m
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(O)
	goto s
A:
	Fn1983(m, 42, 72808)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn1983(m, 42, 72808)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bP
	Fn740(m, b+432, b+352)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto v
y:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b3
	Fn740(m, b+432, b+272)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto z
B:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cg
	Fn740(m, b+2608, b+208)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto C
D:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cs
	Fn2092(m, b+464, b+160, 108416, 1264824)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cy
	Fn1291(m, b+496, b+144, b+128, b+112)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto e
E:
	bf = Fn1985(m, U, T)
	a = m.M
	i = bf
	goto F
b:
	s = am<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto f
G:
	if base.F64_ge(d, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
N:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto g
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto g
	}
	Y = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
O:
	s = base.I64_extend_i32_u(Y) | -2212217395085312
	goto f
H:
	ap = 9221120237041090560
	goto I
g:
	bg = 0
	W = Fn1963(m, bg, 4)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	B = W + bh
	aq = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(B))) = base.F64_lt(d, float64(0))
	if uint64(aq) < 4294967296 {
		goto P
	}
	X = 2
Q:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = X
	Y = W
	goto O
P:
	X = 1
	goto Q
J:
	ar = -2243003720663040
	goto K
L:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 2
	aa = base.I32_trunc_sat_f64_u(aw)
	if aa != 0 {
		goto R
	}
	ax = float64(0)
S:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ax
	if aa == 0 {
		goto d
	}
	goto M
R:
	ax = float64(1)
	goto S
}
func Fn486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ah, b, ai, aj, i, ak, j, al, am, an, c, t, u, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, v, ay, az, w, x, aA, aB, aC, y int32
	var z, aD, aE, aF, aG, k, aH, aI, aJ, d, aK, l, aL, aM, aN, e int32
	var aO, aP int32
	var f, aQ, aR, aS, aT, A, aU, aV, n, B, C, aW, aX, aY, aZ, g int64
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int64
	var bg, bh, D, E, bi, bj, bk, bl, bm, bn, bo, bp, F, bq, G, H int64
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int64
	var I, bH, bI, o, J, K, bJ, bK, L, bL, bM, p, h, N, O, bN int64
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int64
	var P, Q, R, S, q, T, U, bZ, V, W, b0, X, Y, Z, aa, ab float64
	var ac, r, ad, ae, af, ag, s float64
	_, _ = aq, ar
	ah = m.G0
	b = ah - 4800
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ai-(b+688)) < 131073 {
		goto k
	}
	Fn465(m, b+688)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
k:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i == 5 {
		goto f
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aT
	Fn479(m, b+2752, b+576, b+560)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if 1 < uint64(A+-1) {
		goto r
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto f
	}
l:
	V = *(*float64)(unsafe.Add(a, uint32(l5)))
	D = *(*int64)(unsafe.Add(a, _consts[40]))
	W = *(*float64)(unsafe.Add(a, _consts[41]))
	E = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if E != 1 {
		goto s
	}
	if D != 1 {
		goto c
	}
	if base.F64_ne(V, W) != 0 {
		goto c
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = 0
t:
	F = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = F
	bq = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bq
	if base.I32_wrap_i64(F) != 0 {
		goto u
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.I32_trunc_sat_f64_u(b0) == 0 {
		goto g
	}
u:
	X = *(*float64)(unsafe.Add(a, uint32(l5)))
	G = *(*int64)(unsafe.Add(a, _consts[40]))
	Y = *(*float64)(unsafe.Add(a, _consts[41]))
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if H != 1 {
		goto v
	}
	if G != 1 {
		goto b
	}
	if base.F64_ne(X, Y) != 0 {
		goto b
	}
n:
	if i != 1 {
		goto w
	}
	bv = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bv
	bw = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = by
	Fn647(m, b+2752, b+400, b+384)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bA
x:
	I = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(I+-1) {
		goto y
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+672))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto b
	}
o:
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = J
	K = 4679508843430936576
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = K
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	Fn1293(m, b+624, b+352, b+336)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(L+-1) {
		goto z
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+624))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto b
	}
g:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = h
	N = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = N
	O = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O
	bN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bS
	Fn1921(m, b+2752, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	m.G0 = b + 4800
	return
a:
	return
f:
	T = *(*float64)(unsafe.Add(a, uint32(l5)))
	B = *(*int64)(unsafe.Add(a, _consts[40]))
	U = *(*float64)(unsafe.Add(a, _consts[41]))
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if C != 1 {
		goto A
	}
	if B != 1 {
		goto d
	}
	if base.F64_ne(T, U) != 0 {
		goto d
	}
p:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	aq = 8
	a0 = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	ar = 0
	a1 = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a1
	a2 = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a2
	a3 = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a7
	Fn1921(m, b+2752, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto e
r:
	if A == 0 {
		goto l
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aV
	j = b + 544
	n = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if n != 1 {
		goto B
	}
	R = *(*float64)(unsafe.Add(a, uint32(j)))
	S = float64(0)
	c = base.F64_gt(R, S) | base.F64_lt(R, S)
h:
	if c == 0 {
		goto l
	}
	goto f
B:
	q = *(*float64)(unsafe.Add(a, uint32(j)))
	if n&-129 == 67 {
		al = 0
		am = *(*int32)(unsafe.Add(a, _consts[0]))
		an = *(*int32)(unsafe.Add(a, uint32(am+base.I32_trunc_sat_f64_u(q))))
		c = base.B2i32(an != al)
		goto h
	}
	if n == 4 {
		c = base.F64_ne(q, float64(0))
		goto h
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(q) != 0)
	goto h
d:
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bd
	Fn1294(m, b+2752, b+64, b+48, b+32)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if i&-129 != 67 {
		goto e
	}
	if 33030144 <= uint32(b+2752) {
		goto q
	}
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(au-(b+2752)) < 131073 {
		goto q
	}
	Fn465(m, b+2752)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
q:
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	Fn647(m, b+2736, b+16, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, _consts[48]))
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	v = ax + base.I32_trunc_sat_f64_u(bZ)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	az = ay | 1
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(az)
	goto e
A:
	t = base.I32_wrap_i64(B)
	u = base.I32_wrap_i64(C)
	if u&-129 != 67 {
		goto C
	}
	if t&-129 == 67 {
		goto D
	}
C:
	if u != t {
		goto d
	}
	if base.I32_trunc_sat_f64_u(T) == base.I32_trunc_sat_f64_u(U) {
		goto p
	}
	goto d
D:
	aW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aX
	ao = 0
	aY = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	aZ = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aZ
	ap = Fn2075(m, b+176, b+160)
	a = m.M
	if ap == ao {
		goto d
	}
	goto p
c:
	bm = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bm
	bn = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bp
	Fn1289(m, b+672, b+496, b+480)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto t
s:
	w = base.I32_wrap_i64(D)
	x = base.I32_wrap_i64(E)
	if x&-129 != 67 {
		goto E
	}
	if w&-129 == 67 {
		goto F
	}
E:
	if x != w {
		goto c
	}
	if base.I32_trunc_sat_f64_u(V) == base.I32_trunc_sat_f64_u(W) {
		goto m
	}
	goto c
F:
	bi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bj
	aA = 0
	bk = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bk
	bl = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bl
	aB = Fn2075(m, b+528, b+512)
	a = m.M
	if aB == aA {
		goto c
	}
	goto m
b:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bY
	Fn470(m, b+2752, b+304, b+288, b+272)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto e
v:
	y = base.I32_wrap_i64(G)
	z = base.I32_wrap_i64(H)
	if z&-129 != 67 {
		goto G
	}
	if y&-129 == 67 {
		goto H
	}
G:
	if z != y {
		goto b
	}
	if base.I32_trunc_sat_f64_u(X) == base.I32_trunc_sat_f64_u(Y) {
		goto n
	}
	goto b
H:
	br = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bs
	aD = 0
	bt = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bt
	bu = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bu
	aE = Fn2075(m, b+464, b+448)
	a = m.M
	if aE == aD {
		goto b
	}
	goto n
w:
	bB = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bB
	bC = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bE
	Fn647(m, b+2752, b+432, b+416)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bG
	goto x
y:
	if I == 0 {
		goto o
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bI
	k = b + 368
	o = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if o != 1 {
		goto I
	}
	ab = *(*float64)(unsafe.Add(a, uint32(k)))
	ac = float64(0)
	d = base.F64_gt(ab, ac) | base.F64_lt(ab, ac)
i:
	if d != 0 {
		goto b
	}
	goto o
I:
	r = *(*float64)(unsafe.Add(a, uint32(k)))
	if o&-129 == 67 {
		aH = 0
		aI = *(*int32)(unsafe.Add(a, _consts[0]))
		aJ = *(*int32)(unsafe.Add(a, uint32(aI+base.I32_trunc_sat_f64_u(r))))
		d = base.B2i32(aJ != aH)
		goto i
	}
	if o == 4 {
		d = base.F64_ne(r, float64(0))
		goto i
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(r) != 0)
	goto i
z:
	if L == 0 {
		goto g
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bM
	l = b + 320
	p = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if p != 1 {
		goto J
	}
	af = *(*float64)(unsafe.Add(a, uint32(l)))
	ag = float64(0)
	e = base.F64_gt(af, ag) | base.F64_lt(af, ag)
j:
	if e != 0 {
		goto b
	}
	goto g
J:
	s = *(*float64)(unsafe.Add(a, uint32(l)))
	if p&-129 == 67 {
		aL = 0
		aM = *(*int32)(unsafe.Add(a, _consts[0]))
		aN = *(*int32)(unsafe.Add(a, uint32(aM+base.I32_trunc_sat_f64_u(s))))
		e = base.B2i32(aN != aL)
		goto j
	}
	if p == 4 {
		e = base.F64_ne(s, float64(0))
		goto j
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(s) != 0)
	goto j
}
func Fn507(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bE, b, bF, bG, g, k, bH, bI, c, af, x, bJ, bK, bL, ag, ah int32
	var ai, aj, y, bM, z, A, bN, bO, bP, bQ, bR, bS, n, ak, bT, bU int32
	var al, bV, am, B, bW, bX, an, ao, bY, ap, aq, C, bZ, b0, ar, as int32
	var at, D, b1, E, F, b2, b3, b4, b5, b6, b7, o, b8, au, G, b9 int32
	var ca, av, aw, cb, ax, ay, H, cc, cd, az, aA, aB, I, ce, J, K int32
	var cf, cg, ch, ci, cj, ck, p, L, cl, cm, cn, s, co, aC, N, cp int32
	var cq, aD, aE, cr, aF, aG, O, cs, ct, aH, aI, aJ, P, cu, cv, aK int32
	var aL, cw, aM, aN, Q, cx, cy, q, l, cz, f, aO, aP, cA, t, cB int32
	var aQ, R, cC, cD, aR, aS, cE, aT, aU, S, cF, cG, cH, aV, aW, aX int32
	var T, cI, U, V, cJ, cK, cL, cM, cN, cO, r, cP, cQ, aY, cR, cS int32
	var W, cT, aZ, X, cU, cV, a0, a1, cW, a2, a3, Y, cX, cY, cZ, c0 int32
	var a4, h, e, a5, Z, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db int32
	var a6, aa, dc, dd, a7, a8, de, a9, ba, ab, df, dg int32
	var u, bb, dh, di, bc, i, bd, be, dj, dk, dl, dm, dn, bf, do, dp int64
	var bg, dq, dr, bh, bi, ds, dt, ac, bj, bk, du, dv, bl, dw, dx, dy int64
	var dz, dA, dB, dC, bm, dD, dE, bn, dF, dG, bo, dH, ad, bp, dI, dJ int64
	var dK, dL, bq, j, br, bs, bt, dM, dN, bu, dO, dP, dQ, dR, dS, dT int64
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, bv, bw int64
	var d8, d9, ea, eb, ec, ed, bx int64
	var ee, ef, eg, eh, ei, ej, ek, by, bz, bA, bB, ae, v, bC, el, em float64
	var en, eo, ep, eq, bD, er, w, d, es, et, eu float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bT, bX, bZ, ca, cc, cq, cs, cv, cx, cD, cF, cV, cX, dd, df
	bE = m.G0
	b = bE - 2544
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bF-(b+464)) < 131073 {
		goto o
	}
	Fn465(m, b+464)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
o:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = u
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	g = base.I32_wrap_i64(bb)
	switch g {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto z
	case 5:
		goto A
	case 6:
		goto B
	case 33:
		goto C
	case 67:
		goto p
	default:
	}
	if g == 195 {
		goto p
	}
z:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4665148671816368128
c:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dn
	ah = b + 352
	ai = 240
	aj = 6
	bf = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	if bf&-129 == 67 {
		goto D
	}
	n = 0
d:
	if n == 0 {
		goto E
	}
	if g == 195 {
		goto F
	}
	ak = 5
G:
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	eh = *(*float64)(unsafe.Add(a, uint32(l1)))
	al = bU + base.I32_trunc_sat_f64_u(eh)
	bV = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, _consts[51]))
	B = *(*int32)(unsafe.Add(a, _consts[52]))
	bW = *(*int32)(unsafe.Add(a, _consts[53]))
	if B != bW {
		ap = am
		aq = B
		goto H
	}
	bX = 0
	an = B<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[53])) = an
	ao = Fn461(m, am, an<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[51])) = ao
	bY = *(*int32)(unsafe.Add(a, _consts[52]))
	ap = ao
	aq = bY
H:
	C = ap + aq<<4
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(C))) = ak
	*(*float64)(unsafe.Add(a, uint32(C)+8)) = base.F64_convert_i32_u(al + 4)
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = b0 + 1
b:
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
	m.G0 = b + 2544
	return
a:
	return
p:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4642648265865560064
	goto c
C:
	dh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = di
	k = b + 448
	bH = 0
	bI = m.G0
	c = bI - 48
	m.G0 = c
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	ee = *(*float64)(unsafe.Add(a, uint32(b+368)))
	x = af + base.I32_trunc_sat_f64_u(ee)
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if bJ == bH {
		goto I
	}
	bK = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bK != 0 {
		goto J
	}
I:
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bc
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bc
e:
	be = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = be
	dj = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dj
	ag = base.I32_wrap_i64(be)
	if ag == 33 {
		goto K
	}
	if ag != 6 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665131079630323712
q:
	m.G0 = c + 48
	goto c
A:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4679515440500703232
	goto c
B:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4679514340989075456
	goto c
w:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4657900691166068736
	goto c
y:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4679513241477447680
	goto c
x:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4658340495817179136
	goto c
J:
	bL = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i = *(*int64)(unsafe.Add(a, uint32(af+bL)))
	if i == 0 {
		bd = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = bd
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = bd
		goto e
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
		goto e
	}
	if i&4398046511104 != 0 {
		Fn1964(m, c+32, i)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
L:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665148671816368128
	goto q
K:
	dk = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dl
	Fn1036(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	ef = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ef))
	goto q
E:
	do = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dp
	ar = b + 336
	as = 2784
	at = 6
	bg = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	if bg&-129 == 67 {
		goto M
	}
	o = 0
f:
	if o == 0 {
		goto N
	}
	b8 = 0
	ej = *(*float64)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, _consts[51]))
	G = *(*int32)(unsafe.Add(a, _consts[52]))
	b9 = *(*int32)(unsafe.Add(a, _consts[53]))
	if G != b9 {
		ax = au
		ay = G
		goto O
	}
	ca = 0
	av = G<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[53])) = av
	aw = Fn461(m, au, av<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[51])) = aw
	cb = *(*int32)(unsafe.Add(a, _consts[52]))
	ax = aw
	ay = cb
O:
	H = ax + ay<<4
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(H))) = 3
	*(*float64)(unsafe.Add(a, uint32(H)+8)) = ej
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = cd + 1
	goto b
D:
	eg = *(*float64)(unsafe.Add(a, uint32(ah)))
	y = base.I32_trunc_sat_f64_u(eg)
	if ai == y {
		n = 1
		goto d
	}
	bM = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	A = z + y
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	if bN != aj {
		goto P
	}
	if bf == 195 {
		goto Q
	}
	bO = Fn2073(m, ai, y, aj)
	a = m.M
	n = bO
	goto d
P:
	n = bM
	goto d
Q:
	bP = *(*int32)(unsafe.Add(a, uint32(A+4)))
	bQ = *(*int32)(unsafe.Add(a, uint32(z+244)))
	bR = *(*int32)(unsafe.Add(a, uint32(A+6)))
	bS = *(*int32)(unsafe.Add(a, uint32(z+246)))
	n = base.B2i32(bP == bQ) & base.B2i32(bR == bS)
	goto d
F:
	ak = 4
	goto G
N:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dr
	az = b + 320
	aA = 69512
	aB = 7
	bh = *(*int64)(unsafe.Add(a, uint32(az)+8))
	if bh&-129 == 67 {
		goto R
	}
	p = 0
g:
	if p == 0 {
		goto S
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(bi+-1) {
		goto T
	}
	by = *(*float64)(unsafe.Add(a, uint32(l1)))
	bz = float64(0)
	if base.F64_gt(by, bz)|base.F64_lt(by, bz) != 1 {
		goto j
	}
	v = float64(1)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = v
	co = 0
	aC = *(*int32)(unsafe.Add(a, _consts[51]))
	N = *(*int32)(unsafe.Add(a, _consts[52]))
	cp = *(*int32)(unsafe.Add(a, _consts[53]))
	if N != cp {
		aF = aC
		aG = N
		goto U
	}
	cq = 0
	aD = N<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[53])) = aD
	aE = Fn461(m, aC, aD<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[51])) = aE
	cr = *(*int32)(unsafe.Add(a, _consts[52]))
	aF = aE
	aG = cr
U:
	O = aF + aG<<4
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(O))) = 2
	*(*float64)(unsafe.Add(a, uint32(O)+8)) = v
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = ct + 1
	goto b
M:
	ei = *(*float64)(unsafe.Add(a, uint32(ar)))
	D = base.I32_trunc_sat_f64_u(ei)
	if as == D {
		o = 1
		goto f
	}
	b1 = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	F = E + D
	b2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if b2 != at {
		goto V
	}
	if bg == 195 {
		goto W
	}
	b3 = Fn2073(m, as, D, at)
	a = m.M
	o = b3
	goto f
V:
	o = b1
	goto f
W:
	b4 = *(*int32)(unsafe.Add(a, uint32(F+4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(E+2788)))
	b6 = *(*int32)(unsafe.Add(a, uint32(F+6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(E+2790)))
	o = base.B2i32(b4 == b5) & base.B2i32(b6 == b7)
	goto f
S:
	bC = *(*float64)(unsafe.Add(a, uint32(l1)))
	aH = base.I32_trunc_sat_f64_u(bC)
	if bb&4294967295 != 0 {
		goto s
	}
	if aH != 0 {
		goto s
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[51]))
	P = *(*int32)(unsafe.Add(a, _consts[52]))
	cu = *(*int32)(unsafe.Add(a, _consts[53]))
	if P != cu {
		aM = aJ
		aN = P
		goto X
	}
	cv = 0
	aK = P<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[53])) = aK
	aL = Fn461(m, aJ, aK<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[51])) = aL
	cw = *(*int32)(unsafe.Add(a, _consts[52]))
	aM = aL
	aN = cw
X:
	Q = aM + aN<<4
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(Q))) = aI
	*(*float64)(unsafe.Add(a, uint32(Q)+8)) = float64(0)
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = cy + 1
	goto b
R:
	ek = *(*float64)(unsafe.Add(a, uint32(az)))
	I = base.I32_trunc_sat_f64_u(ek)
	if aA == I {
		p = 1
		goto g
	}
	ce = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	K = J + I
	cf = *(*int32)(unsafe.Add(a, uint32(K)))
	if cf != aB {
		goto Y
	}
	if bh == 195 {
		goto Z
	}
	cg = Fn2073(m, aA, I, aB)
	a = m.M
	p = cg
	goto g
Y:
	p = ce
	goto g
Z:
	ch = *(*int32)(unsafe.Add(a, uint32(K+4)))
	ci = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[54])))
	cj = *(*int32)(unsafe.Add(a, uint32(K+7)))
	ck = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[55])))
	p = base.B2i32(ch == ci) & base.B2i32(cj == ck)
	goto g
j:
	v = float64(0)
	goto r
T:
	if bi == 0 {
		goto j
	}
	ds = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dt
	L = b + 304
	ac = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if ac != 1 {
		goto aa
	}
	bA = *(*float64)(unsafe.Add(a, uint32(L)))
	bB = float64(0)
	s = base.F64_gt(bA, bB) | base.F64_lt(bA, bB)
k:
	if s == 0 {
		goto j
	}
	v = float64(1)
	goto r
aa:
	ae = *(*float64)(unsafe.Add(a, uint32(L)))
	if ac&-129 == 67 {
		cl = 0
		cm = *(*int32)(unsafe.Add(a, _consts[0]))
		cn = *(*int32)(unsafe.Add(a, uint32(cm+base.I32_trunc_sat_f64_u(ae))))
		s = base.B2i32(cn != cl)
		goto k
	}
	if ac == 4 {
		s = base.F64_ne(ae, float64(0))
		goto k
	}
	s = base.B2i32(base.I32_trunc_sat_f64_u(ae) != 0)
	goto k
s:
	bj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bj
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bk
	du = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bj
	q = b + 288
	l = b + 272
	cz = m.G0
	f = cz - 32
	m.G0 = f
	bl = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if bl != 1 {
		goto ab
	}
	dw = *(*int64)(unsafe.Add(a, uint32(l)+8))
	el = *(*float64)(unsafe.Add(a, uint32(q)))
	em = *(*float64)(unsafe.Add(a, uint32(l)))
	t = base.B2i32(dw == 1) & base.F64_eq(el, em)
l:
	m.G0 = f + 32
	if t == 0 {
		goto ac
	}
	cB = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[51]))
	R = *(*int32)(unsafe.Add(a, _consts[52]))
	cC = *(*int32)(unsafe.Add(a, _consts[53]))
	if R != cC {
		aT = aQ
		aU = R
		goto ad
	}
	cD = 0
	aR = R<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[53])) = aR
	aS = Fn461(m, aQ, aR<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[51])) = aS
	cE = *(*int32)(unsafe.Add(a, _consts[52]))
	aT = aS
	aU = cE
ad:
	S = aT + aU<<4
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(S))) = 1
	*(*float64)(unsafe.Add(a, uint32(S)+8)) = float64(0)
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = cG + 1
	goto b
ac:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dC
	cH = *(*int32)(unsafe.Add(a, _consts[56]))
	aV = b + 256
	aW = 7664
	aX = 6
	bm = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	if bm&-129 == 67 {
		goto ae
	}
	r = 0
h:
	if r == 0 {
		goto m
	}
	if cH == g {
		goto m
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dE
	Fn885(m, b+2528, b+240)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	eq = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.F64_eq(eq, float64(0)) != 0 {
		goto af
	}
	if g != 72 {
		goto ag
	}
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bn
	cQ = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = base.I32_trunc_sat_f64_u(bC)
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+aY)))
	bD = base.F64_convert_i32_u(cR)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bD
	ad = bn
	W = aY
	w = bD
ah:
	cT = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[51]))
	X = *(*int32)(unsafe.Add(a, _consts[52]))
	cU = *(*int32)(unsafe.Add(a, _consts[53]))
	if X != cU {
		a2 = aZ
		a3 = X
		goto ai
	}
	cV = 0
	a0 = X<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[53])) = a0
	a1 = Fn461(m, aZ, a0<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[51])) = a1
	cW = *(*int32)(unsafe.Add(a, _consts[52]))
	a2 = a1
	a3 = cW
ai:
	Y = a2 + a3<<4
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(Y))) = 12
	*(*float64)(unsafe.Add(a, uint32(Y)+8)) = w
	cX = 0
	cY = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = cY + 1
	d = float64(0)
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = w
	bp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ad
	if ad != bp {
		goto ak
	}
	if base.F64_lt(d, w) != 0 {
		goto t
	}
	goto b
ab:
	aO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aP = base.I32_wrap_i64(bl)
	if aP&-129 != 67 {
		goto al
	}
	if aO&-129 == 67 {
		dx = *(*int64)(unsafe.Add(a, uint32(q)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = dx
		dy = *(*int64)(unsafe.Add(a, uint32(q)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = dy
		dz = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(f))) = dz
		dA = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = dA
		cA = Fn2075(m, f+16, f)
		a = m.M
		t = cA
		goto l
	}
al:
	if aP != aO {
		t = 0
		goto l
	}
	en = *(*float64)(unsafe.Add(a, uint32(q)))
	eo = *(*float64)(unsafe.Add(a, uint32(l)))
	t = base.B2i32(base.I32_trunc_sat_f64_u(en) == base.I32_trunc_sat_f64_u(eo))
	goto l
m:
	ec = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ed
	Fn2113(m, b)
	a = m.M
	goto b
ae:
	ep = *(*float64)(unsafe.Add(a, uint32(aV)))
	T = base.I32_trunc_sat_f64_u(ep)
	if aW == T {
		r = 1
		goto h
	}
	cI = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	V = U + T
	cJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if cJ != aX {
		goto am
	}
	if bm == 195 {
		goto an
	}
	cK = Fn2073(m, aW, T, aX)
	a = m.M
	r = cK
	goto h
am:
	r = cI
	goto h
an:
	cL = *(*int32)(unsafe.Add(a, uint32(V+4)))
	cM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[9])))
	cN = *(*int32)(unsafe.Add(a, uint32(V+6)))
	cO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[10])))
	r = base.B2i32(cL == cM) & base.B2i32(cN == cO)
	goto h
af:
	d6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d7
	bv = 4682462681418956800
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bv
	bw = 6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bw
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bw
	Fn800(m, b+2528, b+224, b+208)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	et = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.F64_eq(et, float64(0)) != 0 {
		goto m
	}
	ea = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eb
	Fn2092(m, b+432, b+192, 70224, 1051264)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = 0
	eu = *(*float64)(unsafe.Add(a, uint32(b)+432))
	a6 = *(*int32)(unsafe.Add(a, _consts[51]))
	aa = *(*int32)(unsafe.Add(a, _consts[52]))
	dc = *(*int32)(unsafe.Add(a, _consts[53]))
	if aa != dc {
		a9 = a6
		ba = aa
		goto ao
	}
	dd = 0
	a7 = aa<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[53])) = a7
	a8 = Fn461(m, a6, a7<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[51])) = a8
	de = *(*int32)(unsafe.Add(a, _consts[52]))
	a9 = a8
	ba = de
ao:
	ab = a9 + ba<<4
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(ab))) = 16
	*(*float64)(unsafe.Add(a, uint32(ab)+8)) = eu
	df = 0
	dg = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = dg + 1
	goto b
ag:
	dF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dG
	Fn1299(m, b+2528, b+176)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bo
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dH
	er = *(*float64)(unsafe.Add(a, uint32(b)+448))
	ad = bo
	W = aH
	w = er
	goto ah
t:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = d
	if g != 72 {
		goto ap
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto u
	}
	h = base.I32_trunc_sat_f64_u(d)
aq:
	if 2147483646 < uint32(h) {
		goto v
	}
	if base.F64_ne(d, base.F64_convert_i32_u(h)) != 0 {
		goto v
	}
	e = b + 2528
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = a5 + W
	c1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(c1) <= uint32(h) {
		goto ar
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if uint32(h) < uint32(c2) {
		goto as
	}
ar:
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bq
	*(*int64)(unsafe.Add(a, uint32(e))) = bq
i:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	if base.I32_wrap_i64(bs) != 0 {
		bu = bs
		goto at
	}
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(W)
	bt = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bt
	dM = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dM
	Fn1086(m, b+2528, b+32, h)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	bu = dN
at:
	es = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bu
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = es
n:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d5
	Fn507(m, b+2528, b+16)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	d = base.F64_add(d, float64(1))
	goto aj
ak:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dL
	cZ = Fn2087(m, b+160, b+144)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if cZ != -1 {
		goto b
	}
	goto t
ap:
	if g&-129 != 67 {
		goto au
	}
	dS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dV
	Fn688(m, b+2528, b+96, b+80)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dX
	goto n
u:
	if base.F64_gt(d, float64(0)) != 0 {
		goto av
	}
	a4 = 0
aw:
	h = a4
	goto aq
av:
	a4 = -1
	goto aw
v:
	dO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dR
	Fn1292(m, b+432, b+64, b+48)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto n
as:
	c3 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	j = *(*int64)(unsafe.Add(a, uint32(a5+c3+h<<3)))
	if j == 0 {
		br = 0
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = br
		*(*int64)(unsafe.Add(a, uint32(e))) = br
		goto i
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(e))) = j
		goto i
	}
	if j&4398046511104 != 0 {
		Fn1964(m, e, j)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto i
au:
	dY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d1
	Fn1292(m, b+2528, b+128, b+112)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d3
	goto n
}
func Fn569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, aF, g, L, N, O, x, P, d, h, aG, aH, Q, R, S, T float64
	var y, aI, aJ, U, aK, aL, aM, aN, aO, aP, V, W, X, Y, Z, z float64
	var aQ float64
	var i, aR, aS, aT, aU, j, aV, aW, A, B, aa, ab, aX, aY, ac, aZ int64
	var a0, C, ad, ae, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, af, be, bf, ag, ah, bg, bh, ai, aj, bi, bj, ak, bk, bl, bm int64
	var bn, bo, bp, bq, al, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int64
	var am, bC, bD, D, an, ao, bE, bF, bG, bH, bI, bJ int64
	var bK, b, k, bL, E, bM, bN, bO, l, ap, n, bP, bQ, bR, F, bS int32
	var bT, bU, o, bV, G, aq, bW, f, bX, bY, ar, as, bZ, at, H, au int32
	var b0, av, c, e, aw, b1, p, ax, b2, q, ay, b3, r, az, b4, s int32
	var aA, b5, t, aB, b6, u, aC, b7, I, b8, b9, ca, cb, cc, cd, ce int32
	var aD, cf, cg, J, ch, ci, cj, v, ck, K, aE, cl int32
	w = float64(0)
	i = 0
	bK = m.G0
	b = bK - 544
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k&-129 == 67 {
		d = w
		goto c
	}
	if k < 6 {
		d = w
		goto c
	}
	aF = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aF) == 0) != 0 {
		d = w
		goto c
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aS
	aT = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aT
	aU = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aU
	Fn570(m, b+528, b+368, b+352)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+528))
	j = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if base.I32_wrap_i64(j) != 0 {
		goto r
	}
	if base.I32_trunc_sat_f64_u(g) == 0 {
		goto s
	}
r:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	if 1 < uint64(j+-1) {
		goto t
	}
	L = float64(0)
	d = base.F64_convert_i32_s(base.F64_gt(g, L) | base.F64_lt(g, L))
c:
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	B = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if B == 0 {
		goto u
	}
	f = base.F64_ne(d, float64(0))
d:
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bc
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bX != 9 {
		goto v
	}
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	ar = bY + base.I32_trunc_sat_f64_u(aJ)
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as != 0 {
		goto w
	}
	U = float64(0)
	af = 195
x:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = U
	bZ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bZ != 0 {
		goto e
	}
	aK = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(aK) != 0 {
		goto e
	}
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bf
	at = b + 448
	H = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	av = Fn1963(m, b0, 195)
	a = m.M
	c = au + av
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	aL = *(*float64)(unsafe.Add(a, uint32(b+224)))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(au+base.I32_trunc_sat_f64_u(aL))+4)))
	if e&64 == H {
		p = H
		goto y
	}
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	b1 = 100
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(b1)
	p = aw
y:
	if e&1 != 0 {
		goto z
	}
	q = p
A:
	if e&2 != 0 {
		goto B
	}
	r = q
C:
	if e&4 != 0 {
		goto D
	}
	s = r
E:
	if e&8 != 0 {
		goto F
	}
	t = s
G:
	if e&16 != 0 {
		goto H
	}
	u = t
I:
	if e&128 != 0 {
		goto J
	}
	I = u
K:
	if e&32 == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
	b8 = 121
	*(*uint8)(unsafe.Add(a, uint32(c+I)+4)) = uint8(b8)
L:
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(at))) = base.F64_convert_i32_u(av)
e:
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(b)+472)))
	if ak != 0 {
		goto k
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.I32_trunc_sat_f64_u(aN) != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 0
l:
	al = int64(*(*uint32)(unsafe.Add(a, uint32(b)+456)))
	if al != 0 {
		goto m
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.I32_trunc_sat_f64_u(aO) != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 0
n:
	by = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bB
	Fn686(m, b+528, b+176, b+160)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aD = base.I32_trunc_sat_f64_u(aP)
	if B != 0 {
		goto M
	}
	if base.I32_trunc_sat_f64_u(h) != 0 {
		goto g
	}
o:
	V = base.F64_convert_i32_u(aD)
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(am+-1) {
		goto N
	}
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto p
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 9
	*(*float64)(unsafe.Add(a, uint32(l0))) = V
O:
	m.G0 = b + 544
	return
a:
	return
s:
	if k == 9 {
		goto P
	}
	P = float64(0)
Q:
	d = P
	goto c
t:
	if base.B2i32(j == 0) != 0 {
		d = base.F64_convert_i32_s(int32(0))
		goto c
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aW
	E = b + 336
	A = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if A != 1 {
		goto R
	}
	N = *(*float64)(unsafe.Add(a, uint32(E)))
	O = float64(0)
	l = base.F64_gt(N, O) | base.F64_lt(N, O)
h:
	d = base.F64_convert_i32_s(l)
	goto c
R:
	x = *(*float64)(unsafe.Add(a, uint32(E)))
	if A&-129 == 67 {
		bM = 0
		bN = *(*int32)(unsafe.Add(a, _consts[0]))
		bO = *(*int32)(unsafe.Add(a, uint32(bN+base.I32_trunc_sat_f64_u(x))))
		l = base.B2i32(bO != bM)
		goto h
	}
	if A == 4 {
		l = base.F64_ne(x, float64(0))
		goto h
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(x) != 0)
	goto h
P:
	P = float64(1)
	goto Q
u:
	ap = base.F64_ne(d, float64(0))
	if base.I32_trunc_sat_f64_u(h) != 0 {
		f = ap
		goto d
	}
	if base.F64_eq(d, float64(0)) != 0 {
		f = ap
		goto d
	}
	n = 1
	bP = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bP != 0 {
		f = n
		goto d
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(aG) != 0 {
		f = n
		goto d
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aa
	ab = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ab
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aa
	Fn570(m, b+432, b+320, b+304)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if bR != 6 {
		f = n
		goto d
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.I32_trunc_sat_f64_u(aH) != 62408 {
		f = n
		goto d
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(ac+-1) {
		goto S
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		goto q
	}
f:
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a8
	goto O
q:
	ad = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ae
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	Fn662(m, b+528, b+48, b+32, 132808088)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if G&-129 == 67 {
		goto f
	}
	if G < 6 {
		goto f
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aq = 0
	if base.B2i32(G != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aI) != aq) == aq {
		goto f
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	Fn672(m, b+496, b+16, b)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto f
S:
	if ac == 0 {
		goto f
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	F = b + 64
	C = *(*int64)(unsafe.Add(a, uint32(F)+8))
	if C != 1 {
		goto T
	}
	S = *(*float64)(unsafe.Add(a, uint32(F)))
	T = float64(0)
	o = base.F64_gt(S, T) | base.F64_lt(S, T)
i:
	if o == 0 {
		goto f
	}
	goto q
T:
	y = *(*float64)(unsafe.Add(a, uint32(F)))
	if C&-129 == 67 {
		bS = 0
		bT = *(*int32)(unsafe.Add(a, _consts[0]))
		bU = *(*int32)(unsafe.Add(a, uint32(bT+base.I32_trunc_sat_f64_u(y))))
		o = base.B2i32(bU != bS)
		goto i
	}
	if C == 4 {
		o = base.F64_ne(y, float64(0))
		goto i
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(y) != 0)
	goto i
v:
	if f == 0 {
		goto e
	}
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ag
	ah = 4674750706861735936
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	Fn570(m, b+464, b+288, b+272)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ca != 0 {
		goto e
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(aM) != 0 {
		goto e
	}
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ai
	aj = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aj
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	Fn570(m, b+448, b+256, b+240)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto e
w:
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(ar)+22)))
	U = base.F64_convert_i32_s(as)
	af = bd
	goto x
z:
	ax = p + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	b2 = 103
	*(*uint8)(unsafe.Add(a, uint32(c+p)+4)) = uint8(b2)
	q = ax
	goto A
B:
	ay = q + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	b3 = 105
	*(*uint8)(unsafe.Add(a, uint32(c+q)+4)) = uint8(b3)
	r = ay
	goto C
D:
	az = r + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	b4 = 109
	*(*uint8)(unsafe.Add(a, uint32(c+r)+4)) = uint8(b4)
	s = az
	goto E
F:
	aA = s + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	b5 = 115
	*(*uint8)(unsafe.Add(a, uint32(c+s)+4)) = uint8(b5)
	t = aA
	goto G
H:
	aB = t + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	b6 = 117
	*(*uint8)(unsafe.Add(a, uint32(c+t)+4)) = uint8(b6)
	u = aB
	goto I
J:
	aC = u + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	b7 = 118
	*(*uint8)(unsafe.Add(a, uint32(c+u)+4)) = uint8(b7)
	I = aC
	goto K
k:
	if ak&4294967167 == 67 {
		goto l
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if bk&4294967167 != 67 {
		goto U
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bm
V:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bq
	goto l
U:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bo
	Fn566(m, b+528, b+208)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto V
m:
	if al&4294967167 == 67 {
		goto n
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if br&4294967167 != 67 {
		goto W
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bt
X:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bx
	goto n
W:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bv
	Fn566(m, b+528, b+192)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto X
g:
	cf = *(*int32)(unsafe.Add(a, _consts[0]))
	cg = 1
	*(*uint8)(unsafe.Add(a, uint32(cf+aD)+23)) = uint8(cg)
	goto o
M:
	if B != 6 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(h) == 62408 {
		goto o
	}
	goto g
p:
	if base.I32_trunc_sat_f64_u(h) == 62408 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 9
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = V
	an = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ao
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	Fn662(m, b+528, b+128, b+112, 132808088)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if K&-129 == 67 {
		goto b
	}
	if K < 6 {
		goto b
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aE = 0
	if base.B2i32(K != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aQ) != aE) == aE {
		goto b
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bJ
	Fn672(m, b+496, b+96, b+80)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto b
N:
	if am == 0 {
		goto b
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bD
	J = b + 144
	D = *(*int64)(unsafe.Add(a, uint32(J)+8))
	if D != 1 {
		goto Y
	}
	Y = *(*float64)(unsafe.Add(a, uint32(J)))
	Z = float64(0)
	v = base.F64_gt(Y, Z) | base.F64_lt(Y, Z)
j:
	if v == 0 {
		goto b
	}
	goto p
Y:
	z = *(*float64)(unsafe.Add(a, uint32(J)))
	if D&-129 == 67 {
		ch = 0
		ci = *(*int32)(unsafe.Add(a, _consts[0]))
		cj = *(*int32)(unsafe.Add(a, uint32(ci+base.I32_trunc_sat_f64_u(z))))
		v = base.B2i32(cj != ch)
		goto j
	}
	if D == 4 {
		v = base.F64_ne(z, float64(0))
		goto j
	}
	v = base.B2i32(base.I32_trunc_sat_f64_u(z) != 0)
	goto j
}
func Fn603(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, J, K, aH, aI, L, N, aJ, aK, O, aL, aM, aN, aO, aP, aQ int64
	var aR, P, Q, aS, aT, R, S, aU, aV, o, aW, aX, aY, p, T, U int64
	var aZ, a0, V, W, a1, a2, q, a3, a4, a5, r, X, Y, a6, a7, Z int64
	var aa, a8, a9, ab, ac, ba, bb, ad, ae, bc, bd, s, be, bf, bg, t int64
	var af, bh, bi, bj, bk, bl, bm, bn, ag int64
	var bo, b, bp, bq, br, bs, bt, bu, i, u, bv, bw, v, bx, by, bz int32
	var j, bA, bB, w, bC, bD, bE, k, bF, ah, ai, aj, bG, ak, al, am int32
	var x, bH, bI, y, bJ, bK, bL, l, z, A, bM, an, e, n, B, C int32
	var D, ao, ap, bN, bO, E, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2 int32
	var aq, ar, b3, as, d, c, b4, at, au, av, aw, F, b5, ax, ay, az float64
	var aA, G, f, g, b6, aB, aC, aD, aE, H, aF, h, b7, aG, b8 float64
	I = 0
	bo = m.G0
	b = bo - 688
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = I
	J = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = K
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = K
	Fn604(m, b+672, b+464, b+448)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aq = float64(0)
	ar = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_eq(ar, aq) != 0 {
		c = aq
		goto p
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = L
	N = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = N
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = L
	Fn662(m, b+656, b+432, b+416, 344506837)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	O = int64(*(*uint32)(unsafe.Add(a, uint32(b)+664)))
	if O != 1 {
		goto q
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aL
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	d = b3
j:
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
p:
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aR
	bt = Fn605(m, b+368)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = P
	Q = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = Q
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(bt+i)+16)))
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Q
	Fn604(m, b+672, b+352, b+336)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_eq(b4, float64(0)) != 0 {
		goto b
	}
	R = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = S
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = S
	Fn662(m, b+672, b+320, b+304, 378559351)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = o
	aW = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aW
	if 1 < uint64(o+-1) {
		goto r
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+656))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) != 1 {
		goto b
	}
s:
	Fn1983(m, 42, 6464)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
k:
	Fn1983(m, 42, 6464)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if base.F64_ne(h, float64(0)) != 0 {
		goto t
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bn
	bY = Fn605(m, b)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = u & 7
	*(*uint8)(unsafe.Add(a, uint32(i+bY)+16)) = uint8(b0)
t:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	m.G0 = b + 688
	return
u:
	Fn1983(m, 42, 6464)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn1983(m, 42, 6464)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn1983(m, 42, 6464)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn1983(m, 45, 3064)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aN
	Fn740(m, b+672, b+400)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if O != 7 {
		d = as
		goto j
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aP
	Fn740(m, b+672, b+384)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	d = as
	goto j
b:
	T = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = U
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = U
	Fn604(m, b+672, b+272, b+256)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_eq(b5, float64(0)) != 0 {
		goto d
	}
	V = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = V
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = W
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	Fn662(m, b+672, b+240, b+224, -2091850227)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = q
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a3
	if 1 < uint64(q+-1) {
		goto x
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) != 1 {
		goto d
	}
	goto k
r:
	if o == 0 {
		goto b
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aY
	v = b + 288
	p = *(*int64)(unsafe.Add(a, uint32(v)+8))
	if p != 1 {
		goto y
	}
	av = *(*float64)(unsafe.Add(a, uint32(v)))
	aw = float64(0)
	j = base.F64_gt(av, aw) | base.F64_lt(av, aw)
f:
	if j != 0 {
		goto s
	}
	goto b
y:
	F = *(*float64)(unsafe.Add(a, uint32(v)))
	if p&-129 == 67 {
		bx = 0
		by = *(*int32)(unsafe.Add(a, _consts[0]))
		bz = *(*int32)(unsafe.Add(a, uint32(by+base.I32_trunc_sat_f64_u(F))))
		j = base.B2i32(bz != bx)
		goto f
	}
	if p == 4 {
		j = base.F64_ne(F, float64(0))
		goto f
	}
	j = base.B2i32(base.I32_trunc_sat_f64_u(F) != 0)
	goto f
d:
	X = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Y
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	Fn604(m, b+672, b+192, b+176)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto l
	}
	aj = base.I32_trunc_sat_f64_s(f)
z:
	Z = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aa
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	Fn604(m, b+528, b+160, b+144)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto m
	}
	am = base.I32_trunc_sat_f64_s(g)
A:
	if am|aj != 0 {
		goto w
	}
	x = int32(uint32(u)>>3) & 1
	ab = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ac
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	Fn604(m, b+672, b+128, b+112)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_ne(b6, float64(0)) != 0 {
		goto B
	}
	h = base.F64_convert_i32_u(x)
g:
	if base.F64_eq(ar, float64(0)) != 0 {
		goto c
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = base.I32_trunc_sat_f64_u(b7)
	bM = *(*int32)(unsafe.Add(a, uint32(i+A)))
	aG = base.F64_convert_i32_u(bM)
	if base.F64_eq(c, aG) != 0 {
		goto c
	}
	if x == 0 {
		goto u
	}
	if base.F64_gt(c, aG) == 0 {
		goto C
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto n
	}
	e = base.I32_trunc_sat_f64_u(c)
D:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	B = n + A
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(C) <= uint32(e) {
		E = n
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(D) <= uint32(e) {
		E = n
		goto o
	}
	if uint32(C) < uint32(D) {
		goto E
	}
	ao = D
F:
	ap = (ao - e) << 3
	if ap == 0 {
		goto G
	}
	bN = *(*int32)(unsafe.Add(a, uint32(B)+4))
	base.MemoryFill(m, n+bN+e<<3, int32(0), ap)
G:
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	E = bO
o:
	*(*int32)(unsafe.Add(a, uint32(E+A))) = e
	goto c
x:
	if q == 0 {
		goto d
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a5
	w = b + 208
	r = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if r != 1 {
		goto H
	}
	az = *(*float64)(unsafe.Add(a, uint32(w)))
	aA = float64(0)
	k = base.F64_gt(az, aA) | base.F64_lt(az, aA)
h:
	if k != 0 {
		goto k
	}
	goto d
H:
	G = *(*float64)(unsafe.Add(a, uint32(w)))
	if r&-129 == 67 {
		bC = 0
		bD = *(*int32)(unsafe.Add(a, _consts[0]))
		bE = *(*int32)(unsafe.Add(a, uint32(bD+base.I32_trunc_sat_f64_u(G))))
		k = base.B2i32(bE != bC)
		goto h
	}
	if r == 4 {
		k = base.F64_ne(G, float64(0))
		goto h
	}
	k = base.B2i32(base.I32_trunc_sat_f64_u(G) != 0)
	goto h
l:
	if base.F64_lt(f, float64(0)) != 0 {
		goto I
	}
	ah = 2147483647
J:
	if base.F64_ne(f, f) != 0 {
		goto K
	}
	ai = ah
L:
	aj = ai
	goto z
I:
	ah = -2147483648
	goto J
K:
	ai = 0
	goto L
m:
	if base.F64_lt(g, float64(0)) != 0 {
		goto M
	}
	ak = 2147483647
N:
	if base.F64_ne(g, g) != 0 {
		goto O
	}
	al = ak
P:
	am = al
	goto A
M:
	ak = -2147483648
	goto N
O:
	al = 0
	goto P
B:
	ad = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ae
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	Fn662(m, b+672, b+96, b+80, 1217607948)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = s
	be = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = be
	if 1 < uint64(s+-1) {
		goto Q
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+656))
	aC = float64(0)
	z = base.F64_gt(aB, aC) | base.F64_lt(aB, aC)
R:
	aF = base.F64_convert_i32_s(z)
	if x != 0 {
		h = aF
		goto g
	}
	if z&1 != 0 {
		goto v
	}
	h = aF
	goto g
Q:
	if base.B2i32(s == 0) != 0 {
		h = float64(0)
		goto g
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	y = b + 64
	t = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if t != 1 {
		goto S
	}
	aD = *(*float64)(unsafe.Add(a, uint32(y)))
	aE = float64(0)
	l = base.F64_gt(aD, aE) | base.F64_lt(aD, aE)
i:
	z = l
	goto R
S:
	H = *(*float64)(unsafe.Add(a, uint32(y)))
	if t&-129 == 67 {
		bJ = 0
		bK = *(*int32)(unsafe.Add(a, _consts[0]))
		bL = *(*int32)(unsafe.Add(a, uint32(bK+base.I32_trunc_sat_f64_u(H))))
		l = base.B2i32(bL != bJ)
		goto i
	}
	if t == 4 {
		l = base.F64_ne(H, float64(0))
		goto i
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(H) != 0)
	goto i
C:
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = c
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	Fn681(m, b+672, b+48, b+32)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_eq(b8, c) != 0 {
		goto c
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto T
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bl
	bQ = Fn605(m, b+16)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = u & 7
	*(*uint8)(unsafe.Add(a, uint32(i+bQ)+16)) = uint8(bS)
T:
	Fn1983(m, 42, 6504)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if base.F64_gt(c, float64(0)) != 0 {
		goto U
	}
	an = 0
V:
	e = an
	goto D
U:
	an = -1
	goto V
E:
	ao = C
	goto F
}
func Fn623(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bs, b, H, bt, bu, t, I, ag, g, u, J, ah, ai, aj, ak, K int32
	var al, L, k, am, an, ao, ap, v, N, l, aq, ar, as, O, P, at int32
	var au, av, aw, ax, w, bv, ay, Q, bw, bx, by, R, x, az, aA, bz int32
	var aB, y, S, bA, aC, T, aD, aE, n, aF, aG, e, aH, c, h, z int32
	var bB, U, o, aI, aJ, aK, aL, A, aM, bC, bD, aN, aO, p, V, bE int32
	var aP, bF, aQ, aR, bG, aS, B, bH, W, X, C, aT, aU, bI, D, Y int32
	var E, bJ, aV, q, aW, aX, bK, aY, aZ, bL, a0, Z, bM, bN, a1, aa int32
	var a2, a3, r, a4, bO, bP, ab, ac, ad, bQ, a5, bR, i, bS, a6, bT int32
	var bU, F, a7, bV, bW, a8, a9, ba, bb, bc, G, bX, ae, af, bY, bd int32
	var be, bZ, bf, bg, b0, bh, bi, b1, bj, bk, bl, b2 int32
	var bm, b3, b4, b5, b6, f, b7, b8, b9, bn, ca, cb, cc, cd, bo, bp int64
	var ce, cf, bq, cg, ch, ci, cj, ck, cl int64
	var cm, d, br, cn, co, s, j float64
	bs = m.G0
	b = bs - 256
	m.G0 = b
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	H = base.I32_wrap_i64(bm)
	if H == 7 {
		goto n
	}
	if H == 72 {
		goto o
	}
	if H != 33 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b6
	Fn809(m, b+192, b+48, b+32)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bu != 0 {
		goto p
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(cm) == 0 {
		goto a
	}
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
f:
	m.G0 = b + 256
	return
a:
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cl
	Fn604(m, l0, b+16, b)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto e
	}
	goto f
g:
	aH = base.I32_trunc_sat_f64_u(br)
	if aH == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = c + aH
	z = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if z != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bm
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = br
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	U = bB * 20
	o = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aI = U + o
	if t != 5 {
		goto r
	}
	if U < 1 {
		goto a
	}
	aJ = base.I32_trunc_sat_f64_u(d)
	aK = 2147483647
	if uint32(aJ) < uint32(aK) {
		goto s
	}
	aL = aK
t:
	A = o
u:
	aM = c + A
	bC = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	if bC != aL {
		goto v
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aM+18))))
	if bD&255 == 5 {
		i = A
		goto b
	}
v:
	aN = A + 20
	if aN < aI {
		A = aN
		goto u
	}
	goto a
c:
	aF = (int32(uint32(n)>>15) ^ n) * -2048144777
	aG = (int32(uint32(aF)>>13) ^ aF) * -1028477379
	e = int32(uint32(aG)>>16) ^ aG
	goto g
w:
	R = J + g
	if J < 4 {
		y = g
		S = 374761393
		goto x
	}
	x = g
	az = 374761393
y:
	aA = x + 4
	bz = *(*int32)(unsafe.Add(a, uint32(u+4+x)))
	aB = base.I32_rotl(bz*-1028477379+az, int32(17)) * 668265263
	if x+8 <= R {
		x = aA
		az = aB
		goto y
	}
	y = aA
	S = aB
x:
	if R == y {
		T = S
		goto z
	}
	bA = *(*int32)(unsafe.Add(a, uint32(u+y)+4))
	aC = -1
	T = base.I32_rotl(bA&int32(int64(aC<<(uint((R-y)<<3)%32))^int64(aC))*-1028477379+S, int32(17)) * 668265263
z:
	aD = (int32(uint32(T)>>15) ^ T) * -2048144777
	aE = (int32(uint32(aD)>>13) ^ aD) * -1028477379
	e = int32(uint32(aE)>>16) ^ aE
	goto g
o:
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b8
	w = Fn793(m, b+176)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto e
	}
	if w == -1 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	cn = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = ay + base.I32_trunc_sat_f64_u(cn)
	bw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(bw) <= uint32(w) {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(bx) <= uint32(w) {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	b9 = *(*int64)(unsafe.Add(a, uint32(ay+by+w<<3)))
	if b9 == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto f
n:
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	br = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	t = base.I32_wrap_i64(f)
	if t == 5 {
		e = 0
		goto g
	}
	I = base.I32_trunc_sat_f64_u(d)
	ag = 2147483647
	if uint32(I) < uint32(ag) {
		goto A
	}
	g = ag
B:
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(u+I)))
	if t != 67 {
		goto w
	}
	ah = 1
	ai = J << (uint(ah) % 32)
	if ah <= ai {
		goto C
	}
	n = 374761393
	goto c
e:
	return
A:
	g = I
	goto B
C:
	aj = ai + g
	ak = 0
	K = ak
	al = ak
	L = 374761393
	k = g + 2
D:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(u+k+2))))
	an = int32(int64(am&255<<(uint(K)%32)) | int64(al))
	ao = K + 8
	if ao != 32 {
		v = ao
		N = an
		l = L
		goto E
	}
	ap = 0
	v = ap
	N = ap
	l = base.I32_rotl(an*-1028477379+L, int32(17)) * 668265263
E:
	aq = int32(uint32(am) >> 8)
	if aq == 0 {
		O = v
		P = N
		goto F
	}
	ar = int32(int64(aq<<(uint(v)%32)) | int64(N))
	as = v + 8
	if as == 32 {
		goto G
	}
	O = as
	P = ar
F:
	if aj <= k {
		goto H
	}
	av = O
	aw = P
	ax = l
I:
	K = av
	al = aw
	L = ax
	k = k + 2
	goto D
H:
	if O == 0 {
		n = l
		goto c
	}
	n = base.I32_rotl(P*-1028477379+l, int32(17)) * 668265263
	goto c
G:
	at = base.I32_rotl(ar*-1028477379+l, int32(17)) * 668265263
	au = 0
	if k < aj {
		av = au
		aw = au
		ax = at
		goto I
	}
	n = at
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto f
h:
	if bl == 0 {
		goto a
	}
	goto d
i:
	if base.F64_lt(j, float64(0)) != 0 {
		goto J
	}
	bj = 2147483647
K:
	if base.F64_ne(j, j) != 0 {
		goto L
	}
	bk = bj
M:
	bl = bk
	goto h
q:
	if t != 5 {
		goto N
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if a6 == 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, _consts[60]))
	bU = *(*int32)(unsafe.Add(a, uint32(c+bT+z*24)+8))
	F = bU + c + 17
	a7 = a6
O:
	bV = *(*int32)(unsafe.Add(a, uint32(F+-5)))
	if bV != base.I32_trunc_sat_f64_u(d) {
		goto P
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bW&255 == 5 {
		goto d
	}
P:
	a8 = a7 + -1
	if a8 == 0 {
		goto a
	}
	F = F + 12
	a7 = a8
	goto O
b:
	if i == 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	j = base.F64_add(base.F64_div(base.F64_convert_i32_s(i-bS), float64(20)), float64(1))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto i
	}
	bl = base.I32_trunc_sat_f64_s(j)
	goto h
r:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aO&8 != 0 {
		goto Q
	}
	if U < 1 {
		goto a
	}
	p = o
R:
	V = c + p
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	if bE != e {
		goto S
	}
	aP = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if aP == base.I32_trunc_sat_f64_u(d) {
		i = p
		goto b
	}
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(V+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(aP)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bn
	ca = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	bF = Fn2075(m, b+80, b+64)
	a = m.M
	if bF != 0 {
		i = p
		goto b
	}
S:
	aQ = p + 20
	if aQ < aI {
		p = aQ
		goto R
	}
	goto a
s:
	aL = aJ
	goto t
Q:
	if aO&32 == 0 {
		goto T
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cd
	aR = b + 240
	bG = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	co = *(*float64)(unsafe.Add(a, uint32(b+128)))
	B = aS + base.I32_trunc_sat_f64_u(co)
	bH = *(*int32)(unsafe.Add(a, uint32(B)+12))
	W = aS + bH
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+19)))
	C = X & 31
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	aU = int32(1) << (uint(X) % 32)
	if aU < 16 {
		D = bG
		goto j
	}
	if 15 < uint32(C) {
		goto U
	}
	s = base.F64_convert_i32_u(int32(5) << (uint(C) % 32))
V:
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto k
	}
	D = base.I32_trunc_sat_f64_s(s)
j:
	Y = int32(int64(W) + int64(int32(20)<<(uint(X)%32)))
	if D == 0 {
		goto W
	}
	base.MemoryFill(m, Y, int32(0), D)
W:
	if aT < 1 {
		goto X
	}
	E = 0
Y:
	bJ = *(*int32)(unsafe.Add(a, uint32(W+E*20)))
	aV = bJ
Z:
	q = aV & int32(int64(int32(2)<<(uint(C)%32))+int64(int32(-1)))
	if aU < 32769 {
		goto aa
	}
	aW = 2
	aX = Y + int32(uint32(q)>>(uint(aW)%32))*20 + q<<(uint(aW)%32)&12
	bK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if bK != 0 {
		goto l
	}
	aY = E + 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	Z = aY
ab:
	if Z != aT {
		E = Z
		goto Y
	}
X:
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(aR))) = bo
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = bo
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	bN = bM & 223
	*(*uint8)(unsafe.Add(a, uint32(B)+4)) = uint8(bN)
T:
	a1 = c + o
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+19)))
	a2 = int32(int64(a1) + int64(int32(20)<<(uint(aa)%32)))
	a3 = e
ac:
	r = a3 & int32(int64(int32(2)<<(uint(aa)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aa)%32) < 32769 {
		goto ad
	}
	a4 = 2
	bO = *(*int32)(unsafe.Add(a, uint32(a2+int32(uint32(r)>>(uint(a4)%32))*20+r<<(uint(a4)%32)&12)))
	ab = bO
ae:
	if ab == 0 {
		goto a
	}
	ac = o + -20 + ab*20
	ad = c + ac
	bQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bQ != e {
		goto af
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if a5 == base.I32_trunc_sat_f64_u(d) {
		i = ac
		goto b
	}
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(a5)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bp
	ce = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cf
	bR = Fn2075(m, b+112, b+96)
	a = m.M
	if bR != 0 {
		i = ac
		goto b
	}
af:
	a3 = r + 1
	goto ac
k:
	bI = Fn1972(m, s)
	a = m.M
	D = bI
	goto j
U:
	s = base.F64_convert_i32_s(int32(10) << (uint(C) % 32))
	goto V
ag:
	a0 = E + 1
	*(*uint16)(unsafe.Add(a, uint32(aZ))) = uint16(a0)
	Z = a0
	goto ab
l:
	aV = q + 1
	goto Z
aa:
	aZ = Y + q>>3*20 + q<<1&14
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	if bL == 0 {
		goto ag
	}
	goto l
ad:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(a2+r>>3*20+r<<1&14))))
	ab = bP
	goto ae
N:
	if z == 1 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[60]))
	ba = z * 24
	bb = a9 + ba
	bc = c + bb
	G = int32(*(*uint16)(unsafe.Add(a, uint32(bc)+6)))
	if 11 < uint32(G) {
		goto ah
	}
	if G == 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	ae = c + bX + 8
	af = 0
ai:
	bY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bY == e {
		goto aj
	}
	bd = af + 1
	if G != bd {
		ae = ae + 12
		af = bd
		goto ai
	}
	goto a
m:
	b0 = *(*int32)(unsafe.Add(a, uint32(c+bg+ba)+8))
	bh = c + b0 + bf*12
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bi == base.I32_trunc_sat_f64_u(d) {
		goto d
	}
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(bh+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(bi)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bq
	cg = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ch
	b1 = Fn2075(m, b+160, b+144)
	a = m.M
	if b1 == 0 {
		goto a
	}
	goto d
aj:
	bf = af + 1
	bg = a9
	goto m
ah:
	be = Fn1179(m, bb, G, e)
	a = m.M
	if be == 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[60]))
	bf = be
	bg = bZ
	goto m
J:
	bj = -2147483648
	goto K
L:
	bk = 0
	goto M
}
func Fn642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aZ, b, a0, d, a1, k, c, a2, y, z, ae, af, ag, u, L, ah int32
	var ai, N, A, a3, a4, aj, ak, al, am, an, n, a5, B, C, ao, ap int32
	var aq, v, O, ar, as, P, Q, at, au, av, aw, ax, ay, R, D, a6 int32
	var a7, a8, E, w, a9, az, aA, S, aB, aC, e, aD, o, ba, bb, bc int32
	var aE, bd, aF, F, aG, be, G, H, T, aH, aI, aJ, aK, U, bf, bg int32
	var bh, bi, V, W, bj, aL, bk, bl int32
	var aM, bm, bn, bo, aN, X, aO, aP, bp, aQ, Y, l, aR, bq, br, bs int64
	var aS, bt, bu, bv, aT, bw, bx, by, bz, j, bA, bB, bC, bD int64
	var bE, p, I, bF, bG, q, Z, aU, aV, f, aa, r, J, s, g, t float64
	var aW, ab, ac, aX, K, h, bH, i, aY, ad, x float64
	aZ = m.G0
	b = aZ - 240
	m.G0 = b
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a0 != 0 {
		goto A
	}
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(l3))) = aM
A:
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = base.I32_wrap_i64(bm)
	if uint32(d+-92) <= 4294967283 {
		goto B
	}
	a1 = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = k + base.I32_trunc_sat_f64_u(bE)
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(k+(a2-y)+-4)))
	if z < a1 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < ae {
		A = ae
		goto i
	}
	if 83 <= uint32(d) {
		goto C
	}
	u = 1
j:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < L {
		goto D
	}
	if z < y {
		goto h
	}
	p = base.F64_floor(base.F64_div(base.F64_convert_i32_s(z-y), base.F64_convert_i32_u(u)))
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto o
	}
	N = base.I32_trunc_sat_f64_s(p)
E:
	if -1 < N {
		A = N
		goto i
	}
h:
	Fn1983(m, 42, 36816)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn1983(m, 42, 36784)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	I = float64(-1)
	if A == 0 {
		x = I
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a3 != 1 {
		goto F
	}
	bF = *(*float64)(unsafe.Add(a, uint32(l3)))
	q = bF
G:
	Z = float64(0)
	if base.F64_gt(q, Z)|base.F64_lt(q, Z) != 1 {
		f = Z
		goto k
	}
	if base.F64_ne(base.F64_abs(q), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto H
	}
	f = q
k:
	aa = base.F64_convert_i32_u(A)
	if base.F64_ge(f, aa) != 0 {
		x = I
		goto d
	}
	if base.F64_ge(f, float64(0)) == 0 {
		goto I
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto J
	}
	n = base.I32_trunc_sat_f64_s(f)
e:
	J = float64(0)
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(k+(a5-B)+-4)))
	if C < 0 {
		g = J
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < ao {
		Q = ao
		goto p
	}
	if 83 <= uint32(d) {
		goto K
	}
	v = 1
l:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < O {
		goto L
	}
	if C < B {
		g = J
		goto f
	}
	s = base.F64_floor(base.F64_div(base.F64_convert_i32_s(C-B), base.F64_convert_i32_u(v)))
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto q
	}
	P = base.I32_trunc_sat_f64_s(s)
M:
	if P < 0 {
		g = J
		goto f
	}
	Q = P
p:
	g = base.F64_convert_i32_u(Q)
f:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto r
	}
	av = base.I32_trunc_sat_f64_s(g)
N:
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	ax = 72
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[3]))))
	R = aw * 12
	D = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4])))
	a6 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[5])))
	if uint32(a6) <= uint32(D) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4]))) = D + ay
	a7 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(a7+int32(uint32(D)>>4)))) = uint8(ax)
	E = D
P:
	w = k + E
	*(*float64)(unsafe.Add(a, uint32(w)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = E + 16
	*(*int32)(unsafe.Add(a, uint32(w))) = 2
	aN = base.I64_reinterpret_f64(base.F64_convert_i32_s(av))
	if 18444492273895866367 < uint64(aN) {
		goto Q
	}
	X = aN
R:
	if X == 0 {
		goto S
	}
	aO = X
T:
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = aO
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(E)
	aP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	bp = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bp
	Fn595(m, b+224, b+128)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto s
	}
	S = base.I32_trunc_sat_f64_s(t)
U:
	if S <= n {
		x = I
		goto d
	}
	aW = *(*float64)(unsafe.Add(a, uint32(l2)))
	aB = d & 255
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aC = base.I32_wrap_i64(aQ)
	e = n
V:
	switch aB + -67 {
	case 0:
		goto t
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto W
	case 5:
		goto X
	case 14:
		goto Y
	default:
	}
	if aB == 195 {
		goto t
	}
W:
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(e)
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bt
	Fn647(m, b+224, b+48, b+32)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
m:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+232))
	bH = *(*float64)(unsafe.Add(a, uint32(b)+224))
	i = bH
	j = bz
b:
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	if j != 1 {
		goto Z
	}
	aY = i
aa:
	if aQ != 1 {
		goto c
	}
	if base.F64_ne(aY, aW) != 0 {
		goto c
	}
u:
	x = base.F64_convert_i32_s(e)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 240
	return
C:
	if !(85 <= uint32(d)) {
		u = 2
		goto j
	}
	if !(87 <= uint32(d)) {
		u = 4
		goto j
	}
	if d == 90 {
		goto ab
	}
	af = 8
ac:
	if d == 89 {
		goto ad
	}
	ag = af
ae:
	u = ag
	goto j
ab:
	af = 4
	goto ac
ad:
	ag = 2
	goto ae
D:
	if z < L*u+y {
		goto h
	}
	A = L
	goto i
o:
	if base.F64_lt(p, float64(0)) != 0 {
		goto af
	}
	ah = 2147483647
ag:
	if base.F64_ne(p, p) != 0 {
		goto ah
	}
	ai = ah
ai:
	N = ai
	goto E
af:
	ah = -2147483648
	goto ag
ah:
	ai = 0
	goto ai
F:
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bo
	Fn740(m, b+224, b+144)
	a = m.M
	a4 = m.ExcPending
	if a4 == 0 {
		bG = *(*float64)(unsafe.Add(a, uint32(b)+224))
		q = bG
		goto G
	}
a:
	return
H:
	aU = float64(0)
	aV = base.F64_trunc(q)
	if base.F64_eq(aV, aU) != 0 {
		f = aU
		goto k
	}
	f = aV
	goto k
I:
	al = 0
	r = base.F64_add(f, aa)
	if base.F64_gt(r, float64(0)) == al {
		n = al
		goto e
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto aj
	}
	n = base.I32_trunc_sat_f64_s(r)
	goto e
J:
	if base.F64_lt(f, float64(0)) != 0 {
		goto ak
	}
	aj = 2147483647
al:
	if base.F64_ne(f, f) != 0 {
		goto am
	}
	ak = aj
an:
	n = ak
	goto e
ak:
	aj = -2147483648
	goto al
am:
	ak = 0
	goto an
aj:
	if base.F64_lt(r, float64(0)) != 0 {
		goto ao
	}
	am = 2147483647
ap:
	if base.F64_ne(r, r) != 0 {
		goto aq
	}
	an = am
ar:
	n = an
	goto e
ao:
	am = -2147483648
	goto ap
aq:
	an = 0
	goto ar
K:
	if !(85 <= uint32(d)) {
		v = 2
		goto l
	}
	if !(87 <= uint32(d)) {
		v = 4
		goto l
	}
	if d == 90 {
		goto as
	}
	ap = 8
at:
	if d == 89 {
		goto au
	}
	aq = ap
av:
	v = aq
	goto l
as:
	ap = 4
	goto at
au:
	aq = 2
	goto av
q:
	if base.F64_lt(s, float64(0)) != 0 {
		goto aw
	}
	ar = 2147483647
ax:
	if base.F64_ne(s, s) != 0 {
		goto ay
	}
	as = ar
az:
	P = as
	goto M
L:
	if O*v+B <= C {
		Q = O
		goto p
	}
	g = J
	goto f
aw:
	ar = -2147483648
	goto ax
ay:
	as = 0
	goto az
r:
	if base.F64_lt(g, float64(0)) != 0 {
		goto aA
	}
	at = 2147483647
aB:
	if base.F64_ne(g, g) != 0 {
		goto aC
	}
	au = at
aD:
	av = au
	goto N
aA:
	at = -2147483648
	goto aB
aC:
	au = 0
	goto aD
O:
	a8 = Fn1985(m, ay, ax)
	a = m.M
	E = a8
	goto P
Q:
	X = 9221120237041090560
	goto R
S:
	aO = -2243003720663040
	goto T
s:
	if base.F64_lt(t, float64(0)) != 0 {
		goto aE
	}
	az = 2147483647
aF:
	if base.F64_ne(t, t) != 0 {
		goto aG
	}
	aA = az
aH:
	S = aA
	goto U
aE:
	az = -2147483648
	goto aF
aG:
	aA = 0
	goto aH
aI:
	x = I
	goto d
c:
	aL = e + 1
	if S != aL {
		e = aL
		goto V
	}
	goto aI
aJ:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bD
	bj = Fn2075(m, b+16, b)
	a = m.M
	if bj == 0 {
		goto c
	}
	goto u
n:
	if W != aC {
		goto c
	}
	if base.I32_trunc_sat_f64_u(ad) == base.I32_trunc_sat_f64_u(aW) {
		goto u
	}
	goto c
Z:
	V = base.I32_wrap_i64(j)
	if V&-129 != 67 {
		W = V
		ad = i
		goto n
	}
	if aC&-129 == 67 {
		goto aJ
	}
	W = V
	ad = i
	goto n
t:
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aT
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_s(e)
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	by = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bw
	Fn688(m, b+224, b+112, b+96)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto m
Y:
	aX = base.F64_convert_i32_s(e)
	if -1 < e {
		F = e
		goto aK
	}
	if base.F64_gt(aX, float64(0)) != 0 {
		goto aL
	}
	aF = 0
aM:
	F = aF
aK:
	if base.F64_ne(aX, base.F64_convert_i32_u(F)) != 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG != -1 {
		U = aG
		goto w
	}
	K = float64(0)
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(k+(be-G)+-4)))
	if H < 0 {
		h = K
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < T {
		goto aN
	}
	if H < G {
		h = K
		goto g
	}
	aH = H - G
	if 0 <= aH {
		aI = aH
		goto x
	}
	h = K
g:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto y
	}
	U = base.I32_trunc_sat_f64_s(h)
w:
	if uint32(U) <= uint32(F) {
		goto v
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(k+bf+F)+4)))
	aY = base.F64_convert_i32_u(bg)
	goto aa
X:
	ab = base.F64_convert_i32_s(e)
	if -1 < e {
		o = e
		goto aO
	}
	if base.F64_gt(ab, float64(0)) != 0 {
		goto aP
	}
	aD = 0
aQ:
	o = aD
aO:
	if 2147483646 < uint32(o) {
		goto z
	}
	if base.F64_ne(ab, base.F64_convert_i32_u(o)) != 0 {
		goto z
	}
	ac = float64(0)
	Y = 0
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(ba) <= uint32(o) {
		i = ac
		j = Y
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bb) <= uint32(o) {
		i = ac
		j = Y
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int64)(unsafe.Add(a, uint32(k+bc+o<<3)))
	if l == 0 {
		i = ac
		j = Y
		goto b
	}
	if 18444492273895866367 < uint64(l) {
		goto aR
	}
	i = base.F64_reinterpret_i64(l)
	j = 1
	goto b
aP:
	aD = -1
	goto aQ
z:
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = ab
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	Fn647(m, b+224, b+80, b+64)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto m
aR:
	if l&4398046511104 != 0 {
		aE = b + 224
		*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto m
	}
	i = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	j = int64(uint64(l)>>43) & 255
	goto b
aL:
	aF = -1
	goto aM
v:
	W = 0
	ad = float64(0)
	goto n
x:
	h = base.F64_convert_i32_u(aI)
	goto g
aN:
	if H < T+G {
		h = K
		goto g
	}
	aI = T
	goto x
y:
	if base.F64_lt(h, float64(0)) != 0 {
		goto aS
	}
	aJ = 2147483647
aT:
	if base.F64_ne(h, h) != 0 {
		goto aU
	}
	aK = aJ
aV:
	U = aK
	goto w
aS:
	aJ = -2147483648
	goto aT
aU:
	aK = 0
	goto aV
}
func Fn656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, X, i, t, e, u, Y, Z, v, w, aa, ab, k, x, ac int64
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, au, l, av, aw, n, ax, ay, az, aA, y, z, aB, aC, A, B int64
	var aD, aE, C, D, aF, aG, E, F, aH, aI, G, aJ, aK, H, aL, aM int64
	var aN, aO, I, J, aP, aQ int64
	var aR, b, o, f, aS, aT, aU, K, aV, aW, aX, L, aY, aZ, a0, p int32
	var a1, a2, a3, j, a4, a5, a6, a7, a8, a9, ba, N, O, P, bb, Q int32
	var R, S, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, q, T, r, U, V, W, s, bm, bn, g, h, bo, bp, bq float64
	c = 0
	aR = m.G0
	b = aR - 688
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = o + base.I32_trunc_sat_f64_u(bk)
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(aS) < 2 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(aT) < 2 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(o+aU)+8))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
m:
	aW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aW != 0 {
		goto n
	}
o:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = t
d:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = Z
	v = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = w
	aa = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	Fn1182(m, b+672, b+448, b+432)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+672))
	k = *(*int64)(unsafe.Add(a, uint32(b)+680))
	x = k & 4294967295
	if x != 0 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(T) != 0 {
		goto f
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	Fn804(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
g:
	m.G0 = b + 688
	return
p:
	Fn1983(m, 42, 51072)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	Fn664(m, b+560, b+304, b+288)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if a7 != 0 {
		goto q
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.I32_trunc_sat_f64_u(bm) == 0 {
		goto b
	}
q:
	y = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = z
	aB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	Fn662(m, b+672, b+272, b+256, 378559351)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if a9 != 2 {
		goto b
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.I32_trunc_sat_f64_u(bn) != 0 {
		goto b
	}
	A = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = B
	aD = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	Fn604(m, b+672, b+240, b+224)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto i
	}
	P = base.I32_trunc_sat_f64_s(g)
r:
	C = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = D
	aF = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	Fn604(m, b+640, b+208, b+192)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto j
	}
	S = base.I32_trunc_sat_f64_s(h)
s:
	if S|P == 0 {
		goto t
	}
	E = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = F
	aH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	Fn662(m, b+672, b+176, b+160, 1217607948)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if bd != 2 {
		goto b
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.I32_trunc_sat_f64_u(bo) != 0 {
		goto b
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = G
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	H = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	Fn662(m, b+544, b+144, b+128, 344506837)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	Fn597(m, b+672, b+112, b+96)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_ne(bp, float64(0)) != 0 {
		goto b
	}
	Fn1983(m, 42, 50984)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn1983(m, 42, 50912)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn1983(m, 42, 7248)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = *(*int64)(unsafe.Add(a, uint32(o+aX)))
	if e != 0 {
		goto v
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = u
	goto d
l:
	if d&4398046511104 == 0 {
		goto w
	}
	K = b + 672
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	X = *(*int64)(unsafe.Add(a, uint32(b)+680))
	bl = *(*float64)(unsafe.Add(a, uint32(b)+672))
	i = X
	q = bl
x:
	if i == 0 {
		goto c
	}
	if i != 7 {
		goto y
	}
	if base.I32_trunc_sat_f64_u(q) == 0 {
		goto c
	}
y:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = q
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if aV == 0 {
		goto o
	}
	goto m
w:
	i = int64(uint64(d)>>43) & 255
	q = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto x
v:
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
		goto d
	}
	if e&4398046511104 != 0 {
		L = b + 672
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
a:
	return
f:
	if x != 6 {
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = k
	ak = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	am = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = au
	Fn1922(m, b+672, b+416, b+400, b+384, b+368, b+352, b+336)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+672))
	l = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = r
	if 1 < uint64(l+-1) {
		goto z
	}
	U = float64(0)
	if base.F64_gt(r, U)|base.F64_lt(r, U) == 1 {
		goto h
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto g
z:
	if l == 0 {
		goto k
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aw
	p = b + 320
	n = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if n != 1 {
		goto A
	}
	V = *(*float64)(unsafe.Add(a, uint32(p)))
	W = float64(0)
	j = base.F64_gt(V, W) | base.F64_lt(V, W)
e:
	if j != 0 {
		goto h
	}
	goto k
A:
	s = *(*float64)(unsafe.Add(a, uint32(p)))
	if n&-129 == 67 {
		a1 = 0
		a2 = *(*int32)(unsafe.Add(a, _consts[0]))
		a3 = *(*int32)(unsafe.Add(a, uint32(a2+base.I32_trunc_sat_f64_u(s))))
		j = base.B2i32(a3 != a1)
		goto e
	}
	if n == 4 {
		j = base.F64_ne(s, float64(0))
		goto e
	}
	j = base.B2i32(base.I32_trunc_sat_f64_u(s) != 0)
	goto e
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto g
i:
	if base.F64_lt(g, float64(0)) != 0 {
		goto B
	}
	N = 2147483647
C:
	if base.F64_ne(g, g) != 0 {
		goto D
	}
	O = N
E:
	P = O
	goto r
B:
	N = -2147483648
	goto C
D:
	O = 0
	goto E
j:
	if base.F64_lt(h, float64(0)) != 0 {
		goto F
	}
	Q = 2147483647
G:
	if base.F64_ne(h, h) != 0 {
		goto H
	}
	R = Q
I:
	S = R
	goto s
F:
	Q = -2147483648
	goto G
H:
	R = 0
	goto I
t:
	I = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = I
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = J
	aP = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	Fn662(m, b+672, b+80, b+64, 1512546099)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if bi != 0 {
		goto b
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.I32_trunc_sat_f64_u(bq) == 0 {
		goto p
	}
	goto b
	goto b
}
func Fn687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bj, b, c, f, O, P, bk, bl, bm, ao, v, ap, bn, w, x, Q int32
	var aq, ar, as, at, R, bo, bp, S, T, bq, br, bs, au, y, av, bt int32
	var z, A, U, aw, ax, ay, az, V, bu, bv, W, bw, bx, aA, aB, aC int32
	var by, aD, B, bz, C, aE, bA, D, aF, r, aG, aH, s, X, bB, Y int32
	var Z, bC, aI, aJ, aK, bD, aL, aM, bE, aa, bF, bG, aN, aO, aP, bH int32
	var aQ, E, bI, F, aR, bJ, G, aS, t, aT, aU, u, ab, bK, ac, ad int32
	var bL, aV, aW, aX, bM, aY, aZ, bN, bO, bP, bQ, bR int32
	var ae, af, H, d, bS, n, a0, ag, ah, I, e, bT, o, a1, ai, bU float64
	var bV, i, bW, J, K, g, a2, aj, a3, ak, bX, bY, j, bZ, L, N float64
	var h, a4, al, a5 float64
	var am, k, a6, a7, b0, b1, a8, a9, b2, b3, b4, p, an, l, ba, bb int64
	var b5, b6, bc, bd, b7, b8, b9, q, ca, cb, cc, cd, ce, cf, cg, ch int64
	var ci, cj, be, bf, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int64
	var cw, cx, bg, bh, cy, cz, cA, cB, bi int64
	bj = m.G0
	b = bj - 448
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = c + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = ae
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = base.I64_extend_i32_u(O)
	switch O + -67 {
	case 0:
		goto n
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto F
	case 5:
		goto G
	case 14:
		goto H
	default:
	}
	if O == 195 {
		goto n
	}
F:
	a6 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a6
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a7
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a7
	Fn647(m, b+416, b+272, b+256)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
o:
	b4 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	bS = *(*float64)(unsafe.Add(a, uint32(b)+416))
	n = bS
	p = b4
b:
	if base.I32_wrap_i64(p) != 0 {
		goto h
	}
	a0 = n
I:
	if base.I32_trunc_sat_f64_u(a0) != 0 {
		goto h
	}
	ag = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = ag
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = base.I64_extend_i32_u(S)
	switch S + -67 {
	case 0:
		goto p
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto J
	case 5:
		goto K
	case 14:
		goto L
	default:
	}
	if S == 195 {
		goto p
	}
J:
	ba = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ba
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bb
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bb
	Fn647(m, b+416, b+208, b+192)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
q:
	b9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	bT = *(*float64)(unsafe.Add(a, uint32(b)+416))
	o = bT
	q = b9
c:
	if base.I32_wrap_i64(q) != 0 {
		goto i
	}
	a1 = o
M:
	if base.I32_trunc_sat_f64_u(a1) != 0 {
		goto i
	}
	ai = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = ai
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = base.I64_extend_i32_u(W)
	switch W + -72 {
	case 0:
		goto N
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto O
	case 9:
		goto P
	default:
	}
	if W == 0 {
		goto Q
	}
O:
	be = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = be
	bf = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bf
	ck = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = be
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cn
	Fn650(m, b+416, b+128, b+112, b+96)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
j:
	ak = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = ak
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = base.I64_extend_i32_u(aa)
	switch aa + -72 {
	case 0:
		goto R
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto S
	case 9:
		goto T
	default:
	}
	if aa == 0 {
		goto U
	}
S:
	bg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bg
	bh = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bh
	cy = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	cA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cB
	Fn650(m, b+416, b+32, b+16, b)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
k:
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
	m.G0 = b + 448
	return
h:
	Fn1983(m, 42, 31384)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a8 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a8
	a9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a9
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a9
	Fn688(m, b+416, b+304, b+288)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto o
H:
	v = c + base.I32_trunc_sat_f64_u(ae)
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if ap != -1 {
		R = ap
		goto r
	}
	H = float64(0)
	bn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c+(bn-w)+-4)))
	if x < 0 {
		d = H
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if -1 < Q {
		goto V
	}
	if x < w {
		d = H
		goto d
	}
	aq = x - w
	if 0 <= aq {
		ar = aq
		goto s
	}
	d = H
d:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto t
	}
	R = base.I32_trunc_sat_f64_s(d)
r:
	if uint32(R) <= 1 {
		a0 = float64(0)
		goto I
	}
	goto h
G:
	af = float64(0)
	am = 0
	P = c + base.I32_trunc_sat_f64_u(ae)
	bk = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(bk) < 2 {
		n = af
		p = am
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(bl) < 2 {
		n = af
		p = am
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(P)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+bm)+8))
	if k == 0 {
		n = af
		p = am
		goto b
	}
	if !(18444492273895866367 < uint64(k)) {
		n = base.F64_reinterpret_i64(k)
		p = 1
		goto b
	}
	if k&4398046511104 != 0 {
		ao = b + 416
		*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto o
	}
	n = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	p = int64(uint64(k)>>43) & 255
	goto b
s:
	d = base.F64_convert_i32_u(ar)
	goto d
V:
	if x < Q+w {
		d = H
		goto d
	}
	ar = Q
	goto s
t:
	if base.F64_lt(d, float64(0)) != 0 {
		goto W
	}
	as = 2147483647
X:
	if base.F64_ne(d, d) != 0 {
		goto Y
	}
	at = as
Z:
	R = at
	goto r
W:
	as = -2147483648
	goto X
Y:
	at = 0
	goto Z
a:
	return
i:
	Fn1983(m, 42, 31432)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bc = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bc
	bd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bd
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bd
	Fn688(m, b+416, b+240, b+224)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto q
L:
	y = c + base.I32_trunc_sat_f64_u(ag)
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if av != -1 {
		V = av
		goto u
	}
	I = float64(0)
	bt = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c+(bt-z)+-4)))
	if A < 0 {
		e = I
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if -1 < U {
		goto aa
	}
	if A < z {
		e = I
		goto e
	}
	aw = A - z
	if 0 <= aw {
		ax = aw
		goto v
	}
	e = I
e:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto w
	}
	V = base.I32_trunc_sat_f64_s(e)
u:
	if uint32(V) <= 2 {
		a1 = float64(0)
		goto M
	}
	goto i
K:
	ah = float64(0)
	an = 0
	T = c + base.I32_trunc_sat_f64_u(ag)
	bq = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(bq) < 3 {
		o = ah
		q = an
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(br) < 3 {
		o = ah
		q = an
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+bs)+16))
	if l == 0 {
		o = ah
		q = an
		goto c
	}
	if !(18444492273895866367 < uint64(l)) {
		o = base.F64_reinterpret_i64(l)
		q = 1
		goto c
	}
	if l&4398046511104 != 0 {
		au = b + 416
		*(*int64)(unsafe.Add(a, uint32(au)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto q
	}
	o = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	q = int64(uint64(l)>>43) & 255
	goto c
v:
	e = base.F64_convert_i32_u(ax)
	goto e
aa:
	if A < U+z {
		e = I
		goto e
	}
	ax = U
	goto v
w:
	if base.F64_lt(e, float64(0)) != 0 {
		goto ab
	}
	ay = 2147483647
ac:
	if base.F64_ne(e, e) != 0 {
		goto ad
	}
	az = ay
ae:
	V = az
	goto u
ab:
	ay = -2147483648
	goto ac
ad:
	az = 0
	goto ae
Q:
	Fn1983(m, 42, 46216)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cc != 1 {
		goto af
	}
	bU = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = bU
ag:
	aA = c + base.I32_trunc_sat_f64_u(ai)
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aB != -1 {
		aK = aB
		goto ah
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ci
	aC = b + 160
	by = 0
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	bW = *(*float64)(unsafe.Add(a, uint32(aC)))
	B = aD + base.I32_trunc_sat_f64_u(bW)
	bz = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aE = bz - C + aD
	bA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bA&2147483647 == 2147483646 {
		aI = by
		goto x
	}
	J = float64(0)
	D = *(*int32)(unsafe.Add(a, uint32(aE+-4)))
	if D < 0 {
		g = J
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if -1 < aF {
		Z = aF
		goto y
	}
	cj = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	r = base.I32_wrap_i64(cj)
	if 83 <= r {
		goto ai
	}
	s = 1
l:
	X = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if -1 < X {
		goto aj
	}
	if D < C {
		g = J
		goto f
	}
	K = base.F64_floor(base.F64_div(base.F64_convert_i32_s(D-C), base.F64_convert_i32_u(s)))
	if base.F64_gt(K, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(K, float64(2.147483648e+09)) == 0 {
		goto z
	}
	Y = base.I32_trunc_sat_f64_s(K)
ak:
	if Y < 0 {
		g = J
		goto f
	}
	Z = Y
y:
	g = base.F64_convert_i32_u(Z)
f:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto A
	}
	aJ = base.I32_trunc_sat_f64_s(g)
al:
	aK = aJ
ah:
	if uint32(aK) < 2 {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto am
	}
	aM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
an:
	*(*uint8)(unsafe.Add(a, uint32(c+bD+5))) = uint8(aM)
	goto j
N:
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cb
	Fn2059(m, base.I32_trunc_sat_f64_u(ai), 1, b+144)
	a = m.M
	goto j
af:
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bw != 1 {
		goto ao
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ce
ap:
	bV = *(*float64)(unsafe.Add(a, uint32(b)+416))
	i = bV
	goto ag
ao:
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cg
	Fn740(m, b+416, b+176)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto ap
x:
	aJ = aI
	goto al
ai:
	if !(85 <= uint32(r)) {
		s = 2
		goto l
	}
	if !(87 <= uint32(r)) {
		s = 4
		goto l
	}
	if r == 90 {
		goto aq
	}
	aG = 8
ar:
	if r == 89 {
		goto as
	}
	aH = aG
at:
	s = aH
	goto l
aq:
	aG = 4
	goto ar
as:
	aH = 2
	goto at
z:
	bB = Fn1972(m, K)
	a = m.M
	Y = bB
	goto ak
aj:
	if X*s+C <= D {
		Z = X
		goto y
	}
	g = J
	goto f
A:
	bC = Fn1972(m, g)
	a = m.M
	aI = bC
	goto x
am:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		aL = 0
		goto au
	}
	a2 = float64(4.294967296e+09)
	aj = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), a2)), i)
	if base.F64_lt(aj, float64(0)) != 0 {
		goto av
	}
	a3 = aj
aw:
	aL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a3))
au:
	aM = aL
	goto an
av:
	a3 = base.F64_add(aj, a2)
	goto aw
U:
	Fn1983(m, 42, 46216)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cq != 1 {
		goto ax
	}
	bX = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = bX
ay:
	aN = c + base.I32_trunc_sat_f64_u(ak)
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO != -1 {
		aX = aO
		goto az
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	aP = b + 64
	bH = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	bZ = *(*float64)(unsafe.Add(a, uint32(aP)))
	E = aQ + base.I32_trunc_sat_f64_u(bZ)
	bI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aR = bI - F + aQ
	bJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if bJ&2147483647 == 2147483646 {
		aV = bH
		goto B
	}
	L = float64(0)
	G = *(*int32)(unsafe.Add(a, uint32(aR+-4)))
	if G < 0 {
		h = L
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	if -1 < aS {
		ad = aS
		goto C
	}
	cx = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	t = base.I32_wrap_i64(cx)
	if 83 <= t {
		goto aA
	}
	u = 1
m:
	ab = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if -1 < ab {
		goto aB
	}
	if G < F {
		h = L
		goto g
	}
	N = base.F64_floor(base.F64_div(base.F64_convert_i32_s(G-F), base.F64_convert_i32_u(u)))
	if base.F64_gt(N, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(N, float64(2.147483648e+09)) == 0 {
		goto D
	}
	ac = base.I32_trunc_sat_f64_s(N)
aC:
	if ac < 0 {
		h = L
		goto g
	}
	ad = ac
C:
	h = base.F64_convert_i32_u(ad)
g:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto E
	}
	aW = base.I32_trunc_sat_f64_s(h)
aD:
	aX = aW
az:
	if uint32(aX) < 3 {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto aE
	}
	aZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
aF:
	*(*uint8)(unsafe.Add(a, uint32(c+bM+6))) = uint8(aZ)
	goto k
R:
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cp
	Fn2059(m, base.I32_trunc_sat_f64_u(ak), 2, b+48)
	a = m.M
	goto k
ax:
	bF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bF != 1 {
		goto aG
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cs
aH:
	bY = *(*float64)(unsafe.Add(a, uint32(b)+416))
	j = bY
	goto ay
aG:
	ct = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cu
	Fn740(m, b+416, b+80)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto aH
B:
	aW = aV
	goto aD
aA:
	if !(85 <= uint32(t)) {
		u = 2
		goto m
	}
	if !(87 <= uint32(t)) {
		u = 4
		goto m
	}
	if t == 90 {
		goto aI
	}
	aT = 8
aJ:
	if t == 89 {
		goto aK
	}
	aU = aT
aL:
	u = aU
	goto m
aI:
	aT = 4
	goto aJ
aK:
	aU = 2
	goto aL
D:
	bK = Fn1972(m, N)
	a = m.M
	ac = bK
	goto aC
aB:
	if ab*u+F <= G {
		ad = ab
		goto C
	}
	h = L
	goto g
E:
	bL = Fn1972(m, h)
	a = m.M
	aV = bL
	goto B
aE:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		aY = 0
		goto aM
	}
	a4 = float64(4.294967296e+09)
	al = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), a4)), j)
	if base.F64_lt(al, float64(0)) != 0 {
		goto aN
	}
	a5 = al
aO:
	aY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a5))
aM:
	aZ = aY
	goto aF
aN:
	a5 = base.F64_add(al, a4)
	goto aO
}
func Fn795(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, a5, cH, cI, cJ, a6, cK, cL, a7, a8, a9, cM, cN, cO, cP, r int64
	var cQ, cR, cS, cT, cU, ba, ak, bb, y, cV, cW, bc, k, bd, be, bf int64
	var bg, bh, cX, cY, cZ, c0, c1, c2, c3, c4, bi, bj, bk, bl, bm, B int64
	var bn, bo, bp, bq, br, c5, c6 int64
	var c7, b, c8, bs, bt, al, am, an, C, bu, D, E, bv, c9, bw, bx int32
	var ao, F, da, db, dc, dd, l, by, bz, G, bA, bB, s, H, ap, aq int32
	var ar, bC, bD, de, df, as, z, dg, dh, di, dj, dk, bE, bF, at, au int32
	var av, I, bG, J, K, bH, dl, bI, bJ, aw, L, dm, dn, do, dp, n int32
	var bK, bL, N, bM, bN, t, O, ax, ay, az, bO, bP, dq, dr, aA, ds int32
	var dt, bQ, bR, bS, aB, aC, aD, P, bT, Q, R, bU, du, bV, bW, aE int32
	var S, dv, dw, dx, dy, o, bX, bY, T, bZ, b0, u, U, aF, aG, aH int32
	var b1, b2, dz, dA, aI, b3, b4, dB, dC, dD, dE, b5, b6, aJ, aK, aL int32
	var V, b7, W, X, b8, dF, b9, ca, aM, Y, dG, dH, dI, dJ, p, cb int32
	var cc, Z, cd, ce, v, aa, aN, aO, aP, cf, cg, dK, dL, aQ, dM, ch int32
	var ci, aR, aS, aT, ab, cj, ac, ad, ck, dN, cl, cm, aU, ae, dO, dP int32
	var dQ, dR, q, cn, co, af, cp, cq, w, ag, aV, aW, aX, cr, cs, dS int32
	var dT, aY, A, aZ, dU, c, ct, dV, cu, a0, dW, dX, dY, dZ, d0, d1 int32
	var cv, cw, cx, a1, ah, d2, d3, d4, ai, a2, cy, cz, cA, d5, d6, cB int32
	var d7, cC, d8, a3, cD, cE, cF, d9, ea, eb int32
	var d, ec, e, aj, f, a4, x, g, cG, h, ed, ee, ef, i float64
	j = 0
	c7 = m.G0
	b = c7 - 432
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c8 == 72 {
		goto G
	}
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto H
	}
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto g
	}
	al = base.I32_trunc_sat_f64_s(d)
I:
	am = 0
	if 65536 < al {
		goto J
	}
	an = al
K:
	if am < an {
		goto L
	}
	C = am
M:
	bu = 4
	if bu < C {
		goto N
	}
	D = bu
O:
	if 16777217 <= C {
		goto P
	}
	E = D << 3
	bv = E + 16
	if uint32(bv) < 8193 {
		goto Q
	}
	c9 = Fn1985(m, bv, 72)
	a = m.M
	l = c9
h:
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	G = bz + l
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	bA = l + 16
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(G))) = am
	if E == by {
		goto R
	}
	base.MemoryFill(m, bz+bA, int32(0), E)
R:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto i
	}
	s = base.I32_trunc_sat_f64_u(d)
S:
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = H + l
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(aq) <= uint32(s) {
		as = H
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if uint32(ar) <= uint32(s) {
		as = H
		goto j
	}
	if uint32(aq) < uint32(ar) {
		goto T
	}
	bC = ar
U:
	bD = (bC - s) << 3
	if bD == 0 {
		goto V
	}
	de = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	base.MemoryFill(m, H+de+s<<3, int32(0), bD)
V:
	df = *(*int32)(unsafe.Add(a, _consts[0]))
	as = df
j:
	*(*int32)(unsafe.Add(a, uint32(as+l))) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
b:
	m.G0 = b + 432
	return
W:
	Fn1983(m, 42, 5984)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn1983(m, 45, 5936)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cW
	A = b + 416
	aZ = b + 144
	dU = m.G0
	c = dU - 48
	m.G0 = c
	ct = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if ct == 6 {
		goto Y
	}
	if ct != 33 {
		goto Z
	}
	dV = 0
	cu = *(*int32)(unsafe.Add(a, _consts[0]))
	ed = *(*float64)(unsafe.Add(a, uint32(aZ)))
	a0 = cu + base.I32_trunc_sat_f64_u(ed)
	dW = *(*int32)(unsafe.Add(a, uint32(a0)))
	if dW == dV {
		goto aa
	}
	dX = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if dX != 0 {
		goto ab
	}
aa:
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bc
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bc
d:
	be = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bf
	*(*int64)(unsafe.Add(a, uint32(c))) = bf
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = be
	Fn1031(m, A, c)
	a = m.M
k:
	m.G0 = c + 48
	ef = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_eq(ef, float64(0)) != 0 {
		goto W
	}
	cv = 7
	cw = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(cw<<1)+uint32(_consts[3]))))
	a1 = cw * 12
	ah = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[4])))
	d2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[5])))
	if uint32(d2) <= uint32(ah) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[4]))) = ah + cx
	d3 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(d3+int32(uint32(ah)>>4)))) = uint8(cv)
	ai = ah
ad:
	a2 = z + ai
	*(*int64)(unsafe.Add(a, uint32(a2))) = 281474976972800
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = 0
	cy = ai + 16
	cz = 2147483647
	if uint32(cy) < uint32(cz) {
		goto ae
	}
	cA = cz
af:
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = cA
	bg = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bg
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ai)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bh
	cX = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bg
	Fn662(m, b+352, b+128, b+112, 132808088)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c2
	Fn672(m, b+416, b+96, b+80)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[62]))) = 2
	*(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[63]))) = 4503668346847232
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c4
	cB = b + 64
	i = *(*float64)(unsafe.Add(a, uint32(cB)))
	bi = *(*int64)(unsafe.Add(a, uint32(cB)+8))
	bj = bi + -1
	if 3 < uint64(bj) {
		goto f
	}
	switch base.I32_wrap_i64(bj) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto ag
	}
	bk = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(bk) {
		goto ah
	}
	bl = bk
ai:
	B = bl
l:
	cF = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[63]))) = 1
	if B == 0 {
		goto aj
	}
	bn = B
ak:
	*(*int64)(unsafe.Add(a, uint32(cF)+uint32(_consts[64]))) = bn
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[63]))) = 1
	bo = 4697254411347427328
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bo
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = br
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	Fn1928(m, l0, b+48, b+32, b+16, b)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto b
m:
	if base.I32_trunc_sat_f64_u(cG) != 0 {
		goto e
	}
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(h, float64(2.147483647e+09)) != 0 {
		goto X
	}
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto n
	}
	aR = base.I32_trunc_sat_f64_s(h)
al:
	aS = 0
	if 65536 < aR {
		goto am
	}
	aT = aR
an:
	if aS < aT {
		goto ao
	}
	ab = aS
ap:
	cj = 4
	if cj < ab {
		goto aq
	}
	ac = cj
ar:
	if 16777217 <= ab {
		goto as
	}
	ad = ac << 3
	ck = ad + 16
	if uint32(ck) < 8193 {
		goto at
	}
	dN = Fn1985(m, ck, 72)
	a = m.M
	q = dN
o:
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	af = co + q
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = cn
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ac
	cp = q + 16
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(af))) = aS
	if ad == cn {
		goto au
	}
	base.MemoryFill(m, co+cp, int32(0), ad)
au:
	if base.F64_gt(h, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto p
	}
	w = base.I32_trunc_sat_f64_u(h)
av:
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = ag + q
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if uint32(aW) <= uint32(w) {
		aY = ag
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if uint32(aX) <= uint32(w) {
		aY = ag
		goto q
	}
	if uint32(aW) < uint32(aX) {
		goto aw
	}
	cr = aX
ax:
	cs = (cr - w) << 3
	if cs == 0 {
		goto ay
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	base.MemoryFill(m, ag+dS+w<<3, int32(0), cs)
ay:
	dT = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = dT
q:
	*(*int32)(unsafe.Add(a, uint32(aY+q))) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(q)
	goto b
c:
	switch base.I32_wrap_i64(y) {
	case 0:
		cG = x
		goto m
	default:
		goto e
	case 6:
		goto az
	}
aA:
	Fn1983(m, 45, 5936)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn1983(m, 45, 5936)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn1983(m, 45, 5936)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	ec = *(*float64)(unsafe.Add(a, uint32(l1)))
	dg = *(*int32)(unsafe.Add(a, uint32(z+base.I32_trunc_sat_f64_u(ec))+12))
	if dg != 0 {
		goto aC
	}
	Fn1030(m, b+384, 72)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = Fn966(m)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(di)
	a5 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a5
	cH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cJ
	dk = Fn2088(m, b+240, b+224)
	a = m.M
	switch dk {
	case 0, 2:
		goto aD
	default:
	}
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(e, float64(2.147483647e+09)) != 0 {
		goto aB
	}
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto r
	}
	at = base.I32_trunc_sat_f64_s(e)
aE:
	au = 0
	if 65536 < at {
		goto aF
	}
	av = at
aG:
	if au < av {
		goto aH
	}
	I = au
aI:
	bG = 4
	if bG < I {
		goto aJ
	}
	J = bG
aK:
	if 16777217 <= I {
		goto aL
	}
	K = J << 3
	bH = K + 16
	if uint32(bH) < 8193 {
		goto aM
	}
	dl = Fn1985(m, bH, 72)
	a = m.M
	n = dl
s:
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[0]))
	N = bL + n
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = J
	bM = n + 16
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(N))) = au
	if K == bK {
		goto aN
	}
	base.MemoryFill(m, bL+bM, int32(0), K)
aN:
	if base.F64_gt(e, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto t
	}
	t = base.I32_trunc_sat_f64_u(e)
aO:
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = O + n
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(ay) <= uint32(t) {
		aA = O
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if uint32(az) <= uint32(t) {
		aA = O
		goto u
	}
	if uint32(ay) < uint32(az) {
		goto aP
	}
	bO = az
aQ:
	bP = (bO - t) << 3
	if bP == 0 {
		goto aR
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	base.MemoryFill(m, O+dq+t<<3, int32(0), bP)
aR:
	dr = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = dr
u:
	*(*int32)(unsafe.Add(a, uint32(aA+n))) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(n)
	goto b
g:
	if base.F64_lt(d, float64(0)) != 0 {
		goto aS
	}
	bs = 2147483647
aT:
	if base.F64_ne(d, d) != 0 {
		goto aU
	}
	bt = bs
aV:
	al = bt
	goto I
aS:
	bs = -2147483648
	goto aT
aU:
	bt = 0
	goto aV
J:
	an = 4
	goto K
L:
	C = an
	goto M
N:
	D = C
	goto O
P:
	Fn2052(m, base.I64_extend_i32_u(D))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E+23)>>3))+uint32(_consts[65]))))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(bw<<1)+uint32(_consts[3]))))
	ao = bw * 12
	F = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[4])))
	da = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[5])))
	if !(uint32(da) <= uint32(F)) {
		*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[4]))) = F + bx
		db = *(*int32)(unsafe.Add(a, _consts[6]))
		dc = 72
		*(*uint8)(unsafe.Add(a, uint32(db+int32(uint32(F)>>4)))) = uint8(dc)
		l = F
		goto h
	}
	dd = Fn1985(m, bx, 72)
	a = m.M
	l = dd
	goto h
i:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aW
	}
	bB = 0
aX:
	s = bB
	goto S
aW:
	bB = -1
	goto aX
T:
	bC = aq
	goto U
v:
	aj = *(*float64)(unsafe.Add(a, uint32(b)+400))
	bQ = base.I32_trunc_sat_f64_u(aj)
	r = int64(*(*uint32)(unsafe.Add(a, uint32(b)+408)))
	if r != 6 {
		goto w
	}
	if bQ != 62296 {
		goto w
	}
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(f, float64(2.147483647e+09)) != 0 {
		goto aA
	}
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto x
	}
	aB = base.I32_trunc_sat_f64_s(f)
aY:
	aC = 0
	if 65536 < aB {
		goto aZ
	}
	aD = aB
a0:
	if aC < aD {
		goto a1
	}
	P = aC
a2:
	bT = 4
	if bT < P {
		goto a3
	}
	Q = bT
a4:
	if 16777217 <= P {
		goto a5
	}
	R = Q << 3
	bU = R + 16
	if uint32(bU) < 8193 {
		goto a6
	}
	du = Fn1985(m, bU, 72)
	a = m.M
	o = du
y:
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
	T = bY + o
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = Q
	bZ = o + 16
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(T))) = aC
	if R == bX {
		goto a7
	}
	base.MemoryFill(m, bY+bZ, int32(0), R)
a7:
	if base.F64_gt(f, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto z
	}
	u = base.I32_trunc_sat_f64_u(f)
a8:
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = U + o
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if uint32(aG) <= uint32(u) {
		aI = U
		goto A
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if uint32(aH) <= uint32(u) {
		aI = U
		goto A
	}
	if uint32(aG) < uint32(aH) {
		goto a9
	}
	b1 = aH
ba:
	b2 = (b1 - u) << 3
	if b2 == 0 {
		goto bb
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	base.MemoryFill(m, U+dz+u<<3, int32(0), b2)
bb:
	dA = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = dA
A:
	*(*int32)(unsafe.Add(a, uint32(aI+o))) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(o)
	goto b
aC:
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a8
	a9 = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a9
	cM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cM
	Fn647(m, b+416, b+272, b+256)
	a = m.M
	dt = m.ExcPending
	if dt == 0 {
		cO = *(*int64)(unsafe.Add(a, uint32(b)+424))
		*(*int64)(unsafe.Add(a, uint32(b)+408)) = cO
		cP = *(*int64)(unsafe.Add(a, uint32(b)+416))
		*(*int64)(unsafe.Add(a, uint32(b)+400)) = cP
		goto v
	}
a:
	return
aD:
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a6
	cK = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cL
	a7 = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a6
	Fn647(m, b+400, b+208, b+192)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto v
r:
	if base.F64_lt(e, float64(0)) != 0 {
		goto bc
	}
	bE = 2147483647
bd:
	if base.F64_ne(e, e) != 0 {
		goto be
	}
	bF = bE
bf:
	at = bF
	goto aE
bc:
	bE = -2147483648
	goto bd
be:
	bF = 0
	goto bf
aF:
	av = 4
	goto aG
aH:
	I = av
	goto aI
aJ:
	J = I
	goto aK
aL:
	Fn2052(m, base.I64_extend_i32_u(J))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+23)>>3))+uint32(_consts[65]))))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(bI<<1)+uint32(_consts[3]))))
	aw = bI * 12
	L = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[4])))
	dm = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[5])))
	if !(uint32(dm) <= uint32(L)) {
		*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[4]))) = L + bJ
		dn = *(*int32)(unsafe.Add(a, _consts[6]))
		do = 72
		*(*uint8)(unsafe.Add(a, uint32(dn+int32(uint32(L)>>4)))) = uint8(do)
		n = L
		goto s
	}
	dp = Fn1985(m, bJ, 72)
	a = m.M
	n = dp
	goto s
t:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bg
	}
	bN = 0
bh:
	t = bN
	goto aO
bg:
	bN = -1
	goto bh
aP:
	bO = ay
	goto aQ
w:
	b3 = base.I32_wrap_i64(r)
	if b3&-129 == 67 {
		x = aj
		y = r
		goto c
	}
	if b3 < 6 {
		x = aj
		y = r
		goto c
	}
	b4 = 0
	if base.B2i32(r != 7)|base.B2i32(bQ != b4) == b4 {
		x = aj
		y = r
		goto c
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cR
	cS = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cS
	cT = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cT
	Fn647(m, b+368, b+176, b+160)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cU
	ba = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ba
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+400))
	ak = ba & 4294967295
	if ak != 7 {
		x = a4
		y = ak
		goto c
	}
	if base.I32_trunc_sat_f64_u(a4) != 0 {
		x = a4
		y = ak
		goto c
	}
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bb
	cG = float64(0)
	goto m
x:
	if base.F64_lt(f, float64(0)) != 0 {
		goto bi
	}
	bR = 2147483647
bj:
	if base.F64_ne(f, f) != 0 {
		goto bk
	}
	bS = bR
bl:
	aB = bS
	goto aY
bi:
	bR = -2147483648
	goto bj
bk:
	bS = 0
	goto bl
aZ:
	aD = 4
	goto a0
a1:
	P = aD
	goto a2
a3:
	Q = P
	goto a4
a5:
	Fn2052(m, base.I64_extend_i32_u(Q))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R+23)>>3))+uint32(_consts[65]))))
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(bV<<1)+uint32(_consts[3]))))
	aE = bV * 12
	S = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[4])))
	dv = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[5])))
	if !(uint32(dv) <= uint32(S)) {
		*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[4]))) = S + bW
		dw = *(*int32)(unsafe.Add(a, _consts[6]))
		dx = 72
		*(*uint8)(unsafe.Add(a, uint32(dw+int32(uint32(S)>>4)))) = uint8(dx)
		o = S
		goto y
	}
	dy = Fn1985(m, bW, 72)
	a = m.M
	o = dy
	goto y
z:
	if base.F64_gt(f, float64(0)) != 0 {
		goto bm
	}
	b0 = 0
bn:
	u = b0
	goto a8
bm:
	b0 = -1
	goto bn
a9:
	b1 = aG
	goto ba
az:
	if base.I32_trunc_sat_f64_u(x) != 62296 {
		goto e
	}
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(g, float64(2.147483647e+09)) != 0 {
		goto bo
	}
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto B
	}
	aJ = base.I32_trunc_sat_f64_s(g)
bp:
	aK = 0
	if 65536 < aJ {
		goto bq
	}
	aL = aJ
br:
	if aK < aL {
		goto bs
	}
	V = aK
bt:
	b7 = 4
	if b7 < V {
		goto bu
	}
	W = b7
bv:
	if 16777217 <= V {
		goto bw
	}
	X = W << 3
	b8 = X + 16
	if uint32(b8) < 8193 {
		goto bx
	}
	dF = Fn1985(m, b8, 72)
	a = m.M
	p = dF
C:
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = cc + p
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = W
	cd = p + 16
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(Z))) = aK
	if X == cb {
		goto by
	}
	base.MemoryFill(m, cc+cd, int32(0), X)
by:
	if base.F64_gt(g, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto D
	}
	v = base.I32_trunc_sat_f64_u(g)
bz:
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = aa + p
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if uint32(aO) <= uint32(v) {
		aQ = aa
		goto E
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if uint32(aP) <= uint32(v) {
		aQ = aa
		goto E
	}
	if uint32(aO) < uint32(aP) {
		goto bA
	}
	cf = aP
bB:
	cg = (cf - v) << 3
	if cg == 0 {
		goto bC
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	base.MemoryFill(m, aa+dK+v<<3, int32(0), cg)
bC:
	dL = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = dL
E:
	*(*int32)(unsafe.Add(a, uint32(aQ+p))) = v
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(p)
	goto b
bo:
	Fn1983(m, 45, 5936)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if base.F64_lt(g, float64(0)) != 0 {
		goto bD
	}
	b5 = 2147483647
bE:
	if base.F64_ne(g, g) != 0 {
		goto bF
	}
	b6 = b5
bG:
	aJ = b6
	goto bp
bD:
	b5 = -2147483648
	goto bE
bF:
	b6 = 0
	goto bG
bq:
	aL = 4
	goto br
bs:
	V = aL
	goto bt
bu:
	W = V
	goto bv
bw:
	Fn2052(m, base.I64_extend_i32_u(W))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(X+23)>>3))+uint32(_consts[65]))))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(b9<<1)+uint32(_consts[3]))))
	aM = b9 * 12
	Y = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[4])))
	dG = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[5])))
	if !(uint32(dG) <= uint32(Y)) {
		*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[4]))) = Y + ca
		dH = *(*int32)(unsafe.Add(a, _consts[6]))
		dI = 72
		*(*uint8)(unsafe.Add(a, uint32(dH+int32(uint32(Y)>>4)))) = uint8(dI)
		p = Y
		goto C
	}
	dJ = Fn1985(m, ca, 72)
	a = m.M
	p = dJ
	goto C
D:
	if base.F64_gt(g, float64(0)) != 0 {
		goto bH
	}
	ce = 0
bI:
	v = ce
	goto bz
bH:
	ce = -1
	goto bI
bA:
	cf = aO
	goto bB
n:
	if base.F64_lt(h, float64(0)) != 0 {
		goto bJ
	}
	ch = 2147483647
bK:
	if base.F64_ne(h, h) != 0 {
		goto bL
	}
	ci = ch
bM:
	aR = ci
	goto al
bJ:
	ch = -2147483648
	goto bK
bL:
	ci = 0
	goto bM
am:
	aT = 4
	goto an
ao:
	ab = aT
	goto ap
aq:
	ac = ab
	goto ar
as:
	Fn2052(m, base.I64_extend_i32_u(ac))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ad+23)>>3))+uint32(_consts[65]))))
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(cl<<1)+uint32(_consts[3]))))
	aU = cl * 12
	ae = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[4])))
	dO = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[5])))
	if !(uint32(dO) <= uint32(ae)) {
		*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[4]))) = ae + cm
		dP = *(*int32)(unsafe.Add(a, _consts[6]))
		dQ = 72
		*(*uint8)(unsafe.Add(a, uint32(dP+int32(uint32(ae)>>4)))) = uint8(dQ)
		q = ae
		goto o
	}
	dR = Fn1985(m, cm, 72)
	a = m.M
	q = dR
	goto o
p:
	if base.F64_gt(h, float64(0)) != 0 {
		goto bN
	}
	cq = 0
bO:
	w = cq
	goto av
bN:
	cq = -1
	goto bO
aw:
	cr = aW
	goto ax
Y:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	dZ = *(*int32)(unsafe.Add(a, _consts[0]))
	ee = *(*float64)(unsafe.Add(a, uint32(aZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ+base.I32_trunc_sat_f64_u(ee))))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d0)+uint32(_consts[61]))))
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_convert_i32_u(int32(uint32(d1)>>4) & 1)
	goto k
Z:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(A))) = 0
	goto k
ab:
	dY = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	k = *(*int64)(unsafe.Add(a, uint32(cu+dY)))
	if k == 0 {
		bd = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = bd
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = bd
		goto d
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
		goto d
	}
	if k&4398046511104 != 0 {
		Fn1964(m, c+32, k)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto d
ac:
	d4 = Fn1985(m, cx, cv)
	a = m.M
	ai = d4
	goto ad
ae:
	cA = cy
	goto af
f:
	B = bi<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
ag:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bP
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto f
	}
bP:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto F
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto F
	}
	cE = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
bQ:
	B = base.I64_extend_i32_u(cE) | -2212217395085312
	goto l
ah:
	bl = 9221120237041090560
	goto ai
F:
	d7 = 0
	cC = Fn1963(m, d7, 4)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = cC + d8
	bm = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(a3))) = base.F64_lt(i, float64(0))
	if uint64(bm) < 4294967296 {
		goto bR
	}
	cD = 2
bS:
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = cD
	cE = cC
	goto bQ
bR:
	cD = 1
	goto bS
aj:
	bn = -2243003720663040
	goto ak
}
func Fn874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	F = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn1145(m, b+432, b+96, b+80, b+64)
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
	Fn2067(m, b+496, N, b+48)
	a = m.M
	ce = *(*float64)(unsafe.Add(a, uint32(b)+496))
	a8 = base.I32_trunc_sat_f64_s(ce)
	a9 = 0
	if a9 < a8 {
		goto y
	}
	l = a9
z:
	O = *(*int32)(unsafe.Add(a, _consts[0]))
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
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn857(m, b+496, b+416, b+400, 2, aQ)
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
	t = *(*int32)(unsafe.Add(a, _consts[68]))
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
	Fn857(m, b+496, b+32, b+16, 2, 0)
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
	J = *(*int32)(unsafe.Add(a, _consts[0]))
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
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn2067(m, b+496, s, b)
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
	Fn1145(m, b+432, b+336, b+320, b+304)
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
	Fn2067(m, b+496, f, b+288)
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
	b2 = *(*int32)(unsafe.Add(a, _consts[69]))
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
	Fn1145(m, b+432, b+208, b+192, b+176)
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
	Fn2067(m, b+496, f, b+160)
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
	Fn1186(m, b+432, b+384, b+368, b+352)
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
	K = *(*int32)(unsafe.Add(a, _consts[0]))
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
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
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
	L = *(*int32)(unsafe.Add(a, _consts[0]))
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
	b6 = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn2067(m, b+496, f, b+272)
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
	Fn1186(m, b+432, b+256, b+240, b+224)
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
	Fn1186(m, b+432, b+144, b+128, b+112)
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
func Fn958(m *base.Module) int32 {
	b := m.M
	var ah, a, l, ai, n, o, p, j, d, aj, ak, al, c, k, q, r int32
	var s, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, t int32
	var u, v, w, x, y, aE, z, A, e, f, aF, aG, B, C, g, h int64
	var aH, aI, D, E, F, G, aJ, aK, H, I, J, K, aL, aM, L, N int64
	var O, P, aN, aO, Q, R, aP, aQ, aR, aS, S, T, U, V, aT, aU int64
	var W, X, Y, Z, aV, aW, aa, i, ab, aX, aY, ac, ad, ae, aZ, a0 int64
	var a1, a2, a3, af, ag, a4, a5, a6, a7 int64
	ah = m.G0
	a = ah - 1088
	m.G0 = a
	l = *(*int32)(unsafe.Add(b, _consts[70]))
	if l != 0 {
		t = l
		goto b
	}
	ai = *(*int32)(unsafe.Add(b, _consts[0]))
	n = int32(*(*uint8)(unsafe.Add(b, _consts[37])))
	o = 7
	p = int32(*(*uint16)(unsafe.Add(b, uint32(n<<1)+uint32(_consts[3]))))
	j = n * 12
	d = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[4])))
	aj = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[5])))
	if uint32(aj) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[4]))) = d + p
	ak = *(*int32)(unsafe.Add(b, _consts[6]))
	*(*uint8)(unsafe.Add(b, uint32(ak+int32(uint32(d)>>4)))) = uint8(o)
	c = d
d:
	k = ai + c
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(k))) = 281474977759232
	q = c + 16
	r = 2147483647
	if uint32(q) < uint32(r) {
		goto e
	}
	s = r
f:
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = s
	*(*int32)(unsafe.Add(b, _consts[70])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = base.F64_convert_i32_u(c)
	u = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = u
	v = 4678902462768218112
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = v
	w = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = x
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = y
	aE = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = v
	Fn946(m, a+1072, a+608, a+592, a+576, 10)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	z = 4676538512768499712
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = A
	e = 4678900263744962560
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = f
	aF = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aG
	Fn949(m, a+1072, a+560, a+544, a+528, a+512, 3)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	B = 4676540711791755264
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = B
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = C
	g = 4678900263744962560
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = g
	h = 6
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = h
	aH = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aI
	Fn949(m, a+1072, a+496, a+480, a+464, a+448, 3)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	D = 4676448352815022080
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = D
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = E
	F = 4678901363256590336
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = F
	G = 6
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = G
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aK
	Fn946(m, a+1072, a+432, a+416, a+400, 10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	H = 4665016730421035008
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = H
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = I
	J = 4678896965210079232
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = J
	K = 6
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = K
	aL = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aM
	Fn946(m, a+1072, a+384, a+368, a+352, 10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	L = 4676552806419660800
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = N
	O = 4678899164233334784
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = O
	P = 6
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = P
	aN = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aO
	Fn946(m, a+1072, a+336, a+320, a+304, 10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Q = 4678895865698451456
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = Q
	R = 6
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = R
	aP = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aQ
	as = 0
	aR = *(*int64)(unsafe.Add(b, _consts[71]))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aR
	aS = *(*int64)(unsafe.Add(b, _consts[72]))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aS
	Fn946(m, a+1072, a+288, a+272, a+256, as)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	S = 4676557204466171904
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = S
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = T
	U = 4678898064721707008
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = U
	V = 6
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = V
	aT = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aU
	Fn946(m, a+1072, a+240, a+224, a+208, 10)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	W = 4644055640749113344
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = W
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = X
	Y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = Y
	Z = 1
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = Z
	aV = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aW
	Fn946(m, a+1072, a+192, a+176, a+160, 2)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aa = 4644337115725824000
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aa
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = i
	ab = 0
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = i
	aX = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aY
	Fn946(m, a+1072, a+144, a+128, a+112, 2)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = 4625196817309499392
	ax = *(*int32)(unsafe.Add(b, _consts[73]))
	if ax != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, _consts[73])) = 1
	ac = 4678800208186834944
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = ac
	ad = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ad
	Fn653(m, a+1072, a+96)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = 4644477853214179328
	az = Fn958(m)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = base.F64_convert_i32_u(az)
	ae = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ae
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = a3
	Fn715(m, a+1008, a+80, a+64, a+48, 0)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
g:
	af = 6
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = af
	ag = 4678800208186834944
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ag
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = a7
	*(*int64)(unsafe.Add(b, uint32(a))) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = af
	Fn946(m, a+1072, a+32, a+16, a, 10)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(b, _consts[70]))
	t = aD
b:
	m.G0 = a + 1088
	return t
c:
	al = Fn1985(m, p, o)
	b = m.M
	c = al
	goto d
e:
	s = q
	goto f
a:
	return 0
}
func Fn966(m *base.Module) int32 {
	b := m.M
	var ap, a, h, aq, i, j, k, g, e, ar, as, at, d, c, l, n int32
	var o, p, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, q int32
	var r, s, t, u, v, aN, w, x, y, z, aO, aP, A, B, C, f int64
	var D, aQ, aR, E, F, G, H, aS, aT, I, J, K, L, aU, aV, N int64
	var O, P, Q, aW, aX, R, S, T, U, aY, aZ, V, W, X, Y, a0 int64
	var a1, Z, aa, ab, ac, a2, a3, ad, ae, af, ag, a4, a5, ah, ai, aj int64
	var ak, a6, a7, al, am, a8, a9, an, ao, ba, bb, bc, bd int64
	_ = aJ
	ap = m.G0
	a = ap - 1072
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, _consts[74]))
	if h != 0 {
		q = h
		goto b
	}
	aq = *(*int32)(unsafe.Add(b, _consts[0]))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[37])))
	j = 7
	k = int32(*(*uint16)(unsafe.Add(b, uint32(i<<1)+uint32(_consts[3]))))
	g = i * 12
	e = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[4])))
	ar = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[5])))
	if uint32(ar) <= uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[4]))) = e + k
	as = *(*int32)(unsafe.Add(b, _consts[6]))
	*(*uint8)(unsafe.Add(b, uint32(as+int32(uint32(e)>>4)))) = uint8(j)
	d = e
d:
	c = aq + d
	l = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l
	*(*uint8)(unsafe.Add(b, uint32(c)+5)) = uint8(l)
	n = d + 16
	o = 2147483647
	if uint32(n) < uint32(o) {
		goto e
	}
	p = o
f:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(b, _consts[74])) = d
	au = 1
	*(*uint16)(unsafe.Add(b, uint32(c)+6)) = uint16(au)
	*(*int32)(unsafe.Add(b, uint32(c))) = 1048576
	av = 2
	*(*uint8)(unsafe.Add(b, uint32(c)+4)) = uint8(av)
	r = 4678991523210067968
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = r
	s = 4676413168442933248
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = s
	t = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = t
	*(*float64)(unsafe.Add(b, uint32(a)+1056)) = base.F64_convert_i32_u(d)
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = u
	v = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = t
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aN
	Fn946(m, a+1008, a+608, a+592, a+576, 10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	w = 4676421964535955456
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = x
	y = 4678993722233323520
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = y
	z = 6
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = z
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aP
	Fn946(m, a+1008, a+560, a+544, a+528, 10)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	A = 4645040803167600640
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = A
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = B
	C = 4678989324186812416
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = C
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = f
	D = 4678990423698440192
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = f
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aR
	Fn949(m, a+1008, a+512, a+496, a+480, a+464, 3)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = 4676436258187116544
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = E
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = F
	G = 4678992622721695744
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = G
	H = 6
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = H
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aT
	Fn946(m, a+1008, a+448, a+432, a+416, 10)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	I = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = I
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = J
	K = 4678995921256579072
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = K
	L = 6
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = L
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aV
	Fn946(m, a+1008, a+400, a+384, a+368, 10)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	N = 4676448352815022080
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = O
	P = 4678994821744951296
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = P
	Q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = Q
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aX
	Fn946(m, a+1008, a+352, a+336, a+320, 10)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	R = 4657584031817269248
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = R
	S = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = S
	T = 4678997020768206848
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = T
	U = 6
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = U
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aZ
	Fn946(m, a+1008, a+304, a+288, a+272, 10)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	V = 4676460447442927616
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = V
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = W
	X = 4678984926140301312
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = X
	Y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = Y
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = a1
	Fn946(m, a+1008, a+256, a+240, a+224, 10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Z = 4676463745977810944
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = Z
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aa
	ab = 4678986025651929088
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ab
	ac = 6
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ac
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = a3
	Fn946(m, a+1008, a+208, a+192, a+176, 10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	ad = 4676467044512694272
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = ad
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ae
	af = 4678987125163556864
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = af
	ag = 6
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ag
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = a5
	Fn946(m, a+1008, a+160, a+144, a+128, 10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ah = 4676470343047577600
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ah
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ai
	aj = 4678988224675184640
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aj
	ak = 6
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ak
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = a7
	Fn946(m, a+1008, a+112, a+96, a+80, 10)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	al = 0
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = al
	am = 7
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = am
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = a9
	Fn672(m, a+1008, a+64, a+48)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = 4625196817309499392
	aI = *(*int32)(unsafe.Add(b, _consts[75]))
	if aI != 0 {
		goto g
	}
	aJ = Fn965(m)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
g:
	an = 6
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = an
	ao = 4678804606233346048
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ao
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bd
	*(*int64)(unsafe.Add(b, uint32(a))) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = an
	Fn946(m, a+1008, a+32, a+16, a, 10)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(b, _consts[74]))
	q = aM
b:
	m.G0 = a + 1072
	return q
c:
	at = Fn1985(m, k, j)
	b = m.M
	d = at
	goto d
e:
	p = n
	goto f
a:
	return 0
}
func Fn973(m *base.Module) int32 {
	b := m.M
	var at, a, g, au, h, i, j, e, d, av, aw, ax, c, f, k, l int32
	var n, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var o int32
	var p, q, r, s, t, aN, u, v, w, x, aO, aP, y, z, A, B int64
	var aQ, aR, C, D, E, F, aS, aT, G, H, I, J, aU, aV, K, L int64
	var N, O, aW, aX, P, Q, R, S, aY, aZ, T, U, V, W, a0, a1 int64
	var X, Y, Z, aa, a2, a3, ab, ac, ad, ae, a4, a5, af, ag, ah, ai int64
	var a6, a7, aj, ak, al, am, a8, a9, an, ao, ap, aq, ba, bb, ar, as int64
	var bc, bd, be, bf int64
	at = m.G0
	a = at - 1136
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[76]))
	if g != 0 {
		o = g
		goto b
	}
	au = *(*int32)(unsafe.Add(b, _consts[0]))
	h = int32(*(*uint8)(unsafe.Add(b, _consts[37])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(b, uint32(h<<1)+uint32(_consts[3]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[4])))
	av = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[5])))
	if uint32(av) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[4]))) = d + j
	aw = *(*int32)(unsafe.Add(b, _consts[6]))
	*(*uint8)(unsafe.Add(b, uint32(aw+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = au + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474977759232
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(b, _consts[76])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = base.F64_convert_i32_u(c)
	p = 4663626947723526144
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = p
	q = 4679390096175136768
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = q
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = t
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = q
	Fn946(m, a+1072, a+656, a+640, a+624, 10)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	u = 4663635743816548352
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = v
	w = 4679393944465833984
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = w
	x = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = x
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aP
	Fn946(m, a+1072, a+608, a+592, a+576, 10)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	y = 4675756760001150976
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = z
	A = 4679391745442578432
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = B
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aR
	Fn946(m, a+1072, a+560, a+544, a+528, 10)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	C = 4675757859512778752
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = D
	E = 4679388996663508992
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = E
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = F
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aT
	Fn946(m, a+1072, a+512, a+496, a+480, 10)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	G = 4675765556094173184
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = H
	I = 4679389546419322880
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = I
	J = 6
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = J
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aV
	Fn946(m, a+1072, a+464, a+448, a+432, 10)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	K = 4675768854629056512
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = L
	N = 4679390645930950656
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = N
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = O
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aX
	Fn946(m, a+1072, a+416, a+400, a+384, 10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	P = 4675777650722078720
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = Q
	R = 4679392295198392320
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = R
	S = 6
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = S
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aZ
	Fn946(m, a+1072, a+368, a+352, a+336, 10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	T = 4675784247791845376
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = T
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = U
	V = 4679393394710020096
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = V
	W = 6
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = W
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = a1
	Fn946(m, a+1072, a+320, a+304, a+288, 10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	X = 4675791944373239808
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = X
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = Y
	Z = 4679391195686764544
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = Z
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aa
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = a3
	Fn946(m, a+1072, a+272, a+256, a+240, 10)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ab = 4675806238024400896
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ab
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ac
	ad = 4679394494221647872
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ad
	ae = 6
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ae
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = a5
	Fn946(m, a+1072, a+224, a+208, a+192, 10)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	af = 4675809536559284224
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = af
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ag
	ah = 4679392844954206208
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ah
	ai = 6
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ai
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = a7
	Fn946(m, a+1072, a+176, a+160, a+144, 10)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aj = 4665016730421035008
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aj
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ak
	al = 4679387897151881216
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = al
	am = 6
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = am
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = a9
	Fn946(m, a+1072, a+128, a+112, a+96, 10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	an = 4664867196839657472
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ao
	ap = 4679388446907695104
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ap
	aq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aq
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bb
	Fn946(m, a+1072, a+80, a+64, a+48, 10)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ar = 4675821631187189760
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ar
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = as
	*(*int64)(unsafe.Add(b, uint32(a))) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = as
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bd
	be = *(*int64)(unsafe.Add(b, _consts[77]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = be
	bf = *(*int64)(unsafe.Add(b, _consts[78]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bf
	Fn946(m, a+1072, a+32, a+16, a, 2)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(b, _consts[76]))
	o = aM
b:
	m.G0 = a + 1136
	return o
c:
	ax = Fn1985(m, j, i)
	b = m.M
	c = ax
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bt, bu, b, c, e, bv, n, af, ag, i, bw, bx, by, ah, bz, ai int32
	var C, aj, j, D, ak, al, am, an, E, o, ao, F, ap, aq, ar, as int32
	var u, G, p, at, au, av, H, I, aw, ax, ay, az, aA, J, aB, v int32
	var aC, bA, aD, K, w, bB, aE, L, aF, aG, q, aH, aI, N, O, bC int32
	var aJ, P, bD, Q, d, aK, bE, k, bF, bG, bH, aL, aM, R, aN, l int32
	var S, aO, aP, aQ, aR, T, r, aS, U, aT, aU, aV, aW, x, V, s int32
	var aX, aY, aZ, W, X, a0, a1, a2, a3, a4, Y, a5, y, a6, bI, a7 int32
	var Z, z, bJ, a8, aa, a9, ba, t, bb, bc, ab, A, bd, be, bf, bK int32
	var bg, bL, bh, bi, bM, bj, bk, bN, bO, bP, bl, bQ, bR, ac, bS, bT int32
	var bU, ad, bV, bW, bm, bX, bY, bZ int32
	var bn, f, bo, b0, b1, b2, bp, b3, b4, b5, b6, b7, b8, g, bq, ae int64
	var b9, ca, cb, br int64
	var cc, B, cd, bs, ce, cf, h float64
	bt = 0
	bn = 0
	bu = m.G0
	b = bu - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bn
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cc = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = c + base.I32_trunc_sat_f64_u(cc)
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if bv != 0 {
		goto o
	}
	Q = 1
p:
	*(*int32)(unsafe.Add(a, uint32(c+l2))) = Q
	ce = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ce))+6)) = uint16(Q)
a:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
	m.G0 = b + 112
	return
q:
	cf = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(cf)
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c+d))))
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b8
	bE = Fn714(m, b)
	a = m.M
	if aK == 0 {
		goto r
	}
	k = 0
s:
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(bF) <= uint32(k) {
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(bG) <= uint32(k) {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+bH+k<<3)))
	if g == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(g) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
d:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b9
	h = *(*float64)(unsafe.Add(a, uint32(b)+96))
	aM = base.I32_wrap_i64(ae)
	if aM == 5 {
		ab = 0
		goto i
	}
	R = base.I32_trunc_sat_f64_u(h)
	aN = 2147483647
	if uint32(R) < uint32(aN) {
		goto u
	}
	l = aN
v:
	S = *(*int32)(unsafe.Add(a, uint32(c+R)))
	if aM != 67 {
		goto w
	}
	aO = 1
	aP = S << (uint(aO) % 32)
	if aO <= aP {
		goto x
	}
	t = 374761393
e:
	bb = (int32(uint32(t)>>15) ^ t) * -2048144777
	bc = (int32(uint32(bb)>>13) ^ bb) * -1028477379
	ab = int32(uint32(bc)>>16) ^ bc
i:
	A = c + bE + k*20
	*(*int32)(unsafe.Add(a, uint32(A))) = ab
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto j
	}
	bf = base.I32_trunc_sat_f64_s(h)
y:
	*(*uint8)(unsafe.Add(a, uint32(A)+18)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bf
	bK = 14
	*(*uint8)(unsafe.Add(a, uint32(A)+16)) = uint8(bK)
	bg = k + 1
	if bg != aK {
		k = bg
		goto s
	}
r:
	if d == 0 {
		goto a
	}
	bL = 0
	bh = *(*int32)(unsafe.Add(a, _consts[79]))
	if bh == bL {
		goto a
	}
	bi = int32(uint32(d) >> 4)
	if uint32(d) < uint32(bh) {
		goto z
	}
	bM = *(*int32)(unsafe.Add(a, _consts[80]))
	bj = int32(uint32(d) >> 5)
	bk = bM + bj&134217472 + bj&224
	ca = *(*int64)(unsafe.Add(a, uint32(bk)))
	cb = *(*int64)(unsafe.Add(a, uint32(bk)+16))
	if ca&(int64(1)<<(uint(base.I64_extend_i32_u(bi))%64))&(cb^-1) == 0 {
		goto A
	}
z:
	bN = *(*int32)(unsafe.Add(a, _consts[81]))
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(d)>>9)))) = uint8(bO)
A:
	bP = *(*int32)(unsafe.Add(a, _consts[6]))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bP+bi))))
	if bl == 7 {
		goto a
	}
	if bl == 246 {
		goto a
	}
	bQ = 7
	bR = *(*int32)(unsafe.Add(a, _consts[82]))
	ac = int32(uint32(d) >> 13)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR+ac))))
	switch bS + -1 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
b:
	goto a
o:
	n = bt
	af = 1
	B = float64(0)
D:
	if -1 < n {
		i = n
		goto E
	}
	if base.F64_gt(B, float64(0)) != 0 {
		goto F
	}
	ag = 0
G:
	i = ag
E:
	if 2147483646 < uint32(i) {
		goto k
	}
	if base.F64_ne(B, base.F64_convert_i32_u(i)) != 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(bw) <= uint32(i) {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(bx) <= uint32(i) {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int64)(unsafe.Add(a, uint32(c+by+i<<3)))
	if f == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(f) {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
g:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b4
I:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ai == 5 {
		N = 0
		goto l
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+96))
	C = base.I32_trunc_sat_f64_u(cd)
	aj = 2147483647
	if uint32(C) < uint32(aj) {
		goto J
	}
	j = aj
K:
	D = *(*int32)(unsafe.Add(a, uint32(c+C)))
	if ai != 67 {
		goto L
	}
	ak = 1
	al = D << (uint(ak) % 32)
	if ak <= al {
		goto M
	}
	q = 374761393
h:
	aH = (int32(uint32(q)>>15) ^ q) * -2048144777
	aI = (int32(uint32(aH)>>13) ^ aH) * -1028477379
	N = int32(uint32(aI)>>16) ^ aI
l:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b6
	O = Fn675(m, af, b+16, N, 14)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto m
	}
	if O == 0 {
		goto q
	}
	aJ = n + 1
	if aJ < n {
		goto N
	}
	P = aJ
O:
	bs = base.F64_convert_i32_s(P)
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(bs, base.F64_convert_i32_u(bD)) != 0 {
		n = P
		af = O
		B = bs
		goto D
	}
	Q = O
	goto p
F:
	ag = -1
	goto G
f:
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	goto g
k:
	bo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bo
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = B
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	Fn647(m, b+96, b+48, b+32)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto m
	}
	goto I
H:
	if f&4398046511104 != 0 {
		ah = b + 80
		*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto g
m:
	return
J:
	j = C
	goto K
L:
	J = j + D
	if D < 4 {
		K = 374761393
		w = j
		goto P
	}
	aB = 374761393
	v = j
Q:
	aC = v + 4
	bA = *(*int32)(unsafe.Add(a, uint32(c+4+v)))
	aD = base.I32_rotl(bA*-1028477379+aB, int32(17)) * 668265263
	if v+8 <= J {
		aB = aD
		v = aC
		goto Q
	}
	K = aD
	w = aC
P:
	if J == w {
		L = K
		goto R
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c+w)+4))
	aE = -1
	L = base.I32_rotl(bB&int32(int64(aE<<(uint((J-w)<<3)%32))^int64(aE))*-1028477379+K, int32(17)) * 668265263
R:
	aF = (int32(uint32(L)>>15) ^ L) * -2048144777
	aG = (int32(uint32(aF)>>13) ^ aF) * -1028477379
	N = int32(uint32(aG)>>16) ^ aG
	goto l
M:
	am = j + al
	an = 0
	E = an
	o = j + 2
	ao = an
	F = 374761393
S:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c+o+2))))
	aq = int32(int64(ap&255<<(uint(E)%32)) | int64(ao))
	ar = E + 8
	if ar != 32 {
		u = ar
		G = aq
		p = F
		goto T
	}
	as = 0
	u = as
	G = as
	p = base.I32_rotl(aq*-1028477379+F, int32(17)) * 668265263
T:
	at = int32(uint32(ap) >> 8)
	if at == 0 {
		H = u
		I = G
		goto U
	}
	au = int32(int64(at<<(uint(u)%32)) | int64(G))
	av = u + 8
	if av == 32 {
		goto V
	}
	H = av
	I = au
U:
	if am <= o {
		goto W
	}
	ay = H
	az = I
	aA = p
X:
	E = ay
	o = o + 2
	ao = az
	F = aA
	goto S
W:
	if H == 0 {
		q = p
		goto h
	}
	q = base.I32_rotl(I*-1028477379+p, int32(17)) * 668265263
	goto h
V:
	aw = base.I32_rotl(au*-1028477379+p, int32(17)) * 668265263
	ax = 0
	if o < am {
		ay = ax
		az = ax
		aA = aw
		goto X
	}
	q = aw
	goto h
N:
	P = 2147483647
	goto O
c:
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bq
	goto d
t:
	if g&4398046511104 != 0 {
		aL = b + 80
		*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
u:
	l = R
	goto v
w:
	Y = S + l
	if S < 4 {
		Z = 374761393
		z = l
		goto Y
	}
	a5 = 374761393
	y = l
Z:
	a6 = y + 4
	bI = *(*int32)(unsafe.Add(a, uint32(c+4+y)))
	a7 = base.I32_rotl(bI*-1028477379+a5, int32(17)) * 668265263
	if y+8 <= Y {
		a5 = a7
		y = a6
		goto Z
	}
	Z = a7
	z = a6
Y:
	if Y == z {
		aa = Z
		goto aa
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c+z)+4))
	a8 = -1
	aa = base.I32_rotl(bJ&int32(int64(a8<<(uint((Y-z)<<3)%32))^int64(a8))*-1028477379+Z, int32(17)) * 668265263
aa:
	a9 = (int32(uint32(aa)>>15) ^ aa) * -2048144777
	ba = (int32(uint32(a9)>>13) ^ a9) * -1028477379
	ab = int32(uint32(ba)>>16) ^ ba
	goto i
x:
	aQ = aP + l
	aR = 0
	T = aR
	r = l + 2
	aS = aR
	U = 374761393
ab:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c+r+2))))
	aU = int32(int64(aT&255<<(uint(T)%32)) | int64(aS))
	aV = T + 8
	if aV != 32 {
		x = aV
		V = aU
		s = U
		goto ac
	}
	aW = 0
	x = aW
	V = aW
	s = base.I32_rotl(aU*-1028477379+U, int32(17)) * 668265263
ac:
	aX = int32(uint32(aT) >> 8)
	if aX == 0 {
		W = x
		X = V
		goto ad
	}
	aY = int32(int64(aX<<(uint(x)%32)) | int64(V))
	aZ = x + 8
	if aZ == 32 {
		goto ae
	}
	W = aZ
	X = aY
ad:
	if aQ <= r {
		goto af
	}
	a2 = W
	a3 = X
	a4 = s
ag:
	T = a2
	r = r + 2
	aS = a3
	U = a4
	goto ab
af:
	if W == 0 {
		t = s
		goto e
	}
	t = base.I32_rotl(X*-1028477379+s, int32(17)) * 668265263
	goto e
ae:
	a0 = base.I32_rotl(aY*-1028477379+s, int32(17)) * 668265263
	a1 = 0
	if r < aQ {
		a2 = a1
		a3 = a1
		a4 = a0
		goto ag
	}
	t = a0
	goto e
j:
	if base.F64_lt(h, float64(0)) != 0 {
		goto ah
	}
	bd = 2147483647
ai:
	if base.F64_ne(h, h) != 0 {
		goto aj
	}
	be = bd
ak:
	bf = be
	goto y
ah:
	bd = -2147483648
	goto ai
aj:
	be = 0
	goto ak
n:
	bZ = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(d)>>4)))) = uint8(bQ)
	goto b
C:
	if d&8191 != 0 {
		goto b
	}
	goto n
B:
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[83]))
	ad = bU + ac*12
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	if bV&8 == bT {
		bm = ac
		goto al
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	bm = bW
al:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	bY = base.I32_rem_u_s(d-bm<<13, bX)
	if bY == 0 {
		goto n
	}
	goto b
	goto b
}
func Fn1124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, u, S, bb, bc, v, T, U, bd, be, bf, bg, bh, bi, bj, bk int64
	var V, W, X, Y, Z, i, aa, ab, ac, ad, ae, af, bl, bm, bn, ag int64
	var bo, bp, w, ah, ai, bq, br, bs, bt, bu, bv, aj, ak, al, am, bw int64
	var bx, an, by, bz, x, ao, ap, bA, bB, bC, bD, bE, bF, aq, ar, bG int64
	var bH, bI, bJ, as, bK, bL, y, bM, bN, bO, bP, at, bQ, bR, z, bS int64
	var bT, bU, bV, bW, bX int64
	var bY, b, bZ, au, av, aw, A, j, b0, b1, b2, k, B, ax, ay, az int32
	var aA, C, b3, b4, b5, l, e, b6, D, aB, b7, aC, b8, aD, aE, aF int32
	var E, n, b9, ca, cb, f, o, aG, cc, aH, cd, F, aI, aJ, ce, cf int32
	var aK, cg, aL, G, ch, ci, cj, p, g, ck, H, aM, cl, cm, aN, I int32
	var cn, co, cp, q, h, cq, J, aO, cr, cs, aP, K, ct, cu, cv, r int32
	var aQ, cw, L, cx, cy, cz, s, cA, c int32
	var cB, aR, aS, aT, aU, N, cC, cD, d, aV, aW, aX, aY, O, cE, cF float64
	var aZ, a0, a1, a2, P, cG, cH, a3, a4, a5, a6, Q, cI, a7, a8, a9 float64
	var ba, R, cJ float64
	t = 0
	bY = m.G0
	b = bY - 688
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if u == t {
		goto p
	}
	if u != 7 {
		goto i
	}
	cB = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(cB) != 0 {
		goto i
	}
p:
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	au = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	av = 7
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[3]))))
	A = au * 12
	j = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	if uint32(b0) <= uint32(j) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4]))) = j + aw
	b1 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(j)>>4)))) = uint8(av)
	k = j
r:
	B = bZ + k
	*(*int64)(unsafe.Add(a, uint32(B))) = 281474976710656
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	ax = k + 16
	ay = 2147483647
	if uint32(ax) < uint32(ay) {
		goto s
	}
	az = ay
t:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(k)
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(S+-1) {
		goto u
	}
	aR = *(*float64)(unsafe.Add(a, uint32(l1)))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) == 1 {
		goto j
	}
	c = b + 624
a:
	bW = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bX
	m.G0 = b + 688
	return
i:
	aC = base.I32_wrap_i64(u)
	if aC&-129 != 67 {
		goto v
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	aE = 72
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<1)+uint32(_consts[3]))))
	E = aD * 12
	n = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4])))
	b9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[5])))
	if uint32(b9) <= uint32(n) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4]))) = n + aF
	ca = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(ca+int32(uint32(n)>>4)))) = uint8(aE)
	f = n
x:
	o = b8 + f
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bk
	aG = b + 224
	d = *(*float64)(unsafe.Add(a, uint32(aG)))
	V = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	W = V + -1
	if 3 < uint64(W) {
		goto c
	}
	switch base.I32_wrap_i64(W) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto y
	}
	X = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(X) {
		goto z
	}
	Y = X
A:
	i = Y
k:
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = cf + f
	*(*int32)(unsafe.Add(a, uint32(aK))) = 1
	if i == 0 {
		goto B
	}
	aa = i
C:
	*(*int64)(unsafe.Add(a, uint32(aK+ce)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	ab = 4678812302814740480
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ab
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ac
	ad = 6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ad
	ae = 7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(f)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bl
	Fn750(m, b+624, b+208, b+192, b+176, b+160)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(ag+-1) {
		goto D
	}
	aV = *(*float64)(unsafe.Add(a, uint32(l1)))
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) == 1 {
		goto l
	}
	c = b + 624
	goto a
q:
	b2 = Fn1985(m, aw, av)
	a = m.M
	k = b2
	goto r
s:
	az = ax
	goto t
j:
	e = b + 624
	cC = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cC) == 62368 {
		c = e
		goto a
	}
	T = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = U
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	Fn662(m, b+672, b+48, b+32, 132808088)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if D&-129 == 67 {
		c = e
		goto a
	}
	if D < 6 {
		c = e
		goto a
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+672))
	aB = 0
	if base.B2i32(D != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cD) != aB) == aB {
		c = e
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bi
	Fn672(m, b+640, b+16, b)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	c = e
	goto a
u:
	aA = b + 624
	if S == 0 {
		c = aA
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	C = b + 64
	v = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if v != 1 {
		goto E
	}
	aT = *(*float64)(unsafe.Add(a, uint32(C)))
	aU = float64(0)
	l = base.F64_gt(aT, aU) | base.F64_lt(aT, aU)
d:
	if l == 0 {
		c = aA
		goto a
	}
	goto j
E:
	N = *(*float64)(unsafe.Add(a, uint32(C)))
	if v&-129 == 67 {
		b3 = 0
		b4 = *(*int32)(unsafe.Add(a, _consts[0]))
		b5 = *(*int32)(unsafe.Add(a, uint32(b4+base.I32_trunc_sat_f64_u(N))))
		l = base.B2i32(b5 != b3)
		goto d
	}
	if v == 4 {
		l = base.F64_ne(N, float64(0))
		goto d
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(N) != 0)
	goto d
b:
	return
v:
	switch aC + -1 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(at+-1) {
		goto H
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) == 1 {
		goto m
	}
	c = l3
	goto a
w:
	cb = Fn1985(m, aF, aE)
	a = m.M
	f = cb
	goto x
c:
	i = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto k
y:
	if base.F64_ge(d, float64(0)) == 0 {
		goto I
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
I:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto n
	}
	aJ = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
J:
	i = base.I64_extend_i32_u(aJ) | -2212217395085312
	goto k
z:
	Y = 9221120237041090560
	goto A
n:
	cc = 0
	aH = Fn1963(m, cc, 4)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, _consts[0]))
	F = aH + cd
	Z = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(F))) = base.F64_lt(d, float64(0))
	if uint64(Z) < 4294967296 {
		goto K
	}
	aI = 2
L:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aI
	aJ = aH
	goto J
K:
	aI = 1
	goto L
B:
	aa = -2243003720663040
	goto C
l:
	g = b + 624
	cE = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cE) == 62368 {
		c = g
		goto a
	}
	ah = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ai
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	Fn662(m, b+672, b+128, b+112, 132808088)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if H&-129 == 67 {
		c = g
		goto a
	}
	if H < 6 {
		c = g
		goto a
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+672))
	aM = 0
	if base.B2i32(H != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cF) != aM) == aM {
		c = g
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	Fn672(m, b+640, b+96, b+80)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	c = g
	goto a
D:
	aL = b + 624
	if ag == 0 {
		c = aL
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bp
	G = b + 144
	w = *(*int64)(unsafe.Add(a, uint32(G)+8))
	if w != 1 {
		goto M
	}
	aX = *(*float64)(unsafe.Add(a, uint32(G)))
	aY = float64(0)
	p = base.F64_gt(aX, aY) | base.F64_lt(aX, aY)
e:
	if p == 0 {
		c = aL
		goto a
	}
	goto l
M:
	O = *(*float64)(unsafe.Add(a, uint32(G)))
	if w&-129 == 67 {
		ch = 0
		ci = *(*int32)(unsafe.Add(a, _consts[0]))
		cj = *(*int32)(unsafe.Add(a, uint32(ci+base.I32_trunc_sat_f64_u(O))))
		p = base.B2i32(cj != ch)
		goto e
	}
	if w == 4 {
		p = base.F64_ne(O, float64(0))
		goto e
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(O) != 0)
	goto e
G:
	aq = 6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aq
	ar = 4678796909651951616
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aq
	bG = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bJ
	Fn1123(m, b+624, b+496, b+480, b+464)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(as+-1) {
		goto N
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) == 1 {
		goto o
	}
	c = b + 624
	goto a
F:
	aj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aj
	ak = 6
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ak
	al = 4678803506721718272
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = al
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aj
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bx
	Fn747(m, b+624, b+400, b+384, b+368)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(an+-1) {
		goto O
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) != 1 {
		c = b + 624
		goto a
	}
P:
	h = b + 624
	cG = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cG) == 62368 {
		c = h
		goto a
	}
	ao = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ap
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ap
	Fn662(m, b+672, b+336, b+320, 132808088)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if J&-129 == 67 {
		c = h
		goto a
	}
	if J < 6 {
		c = h
		goto a
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+672))
	aO = 0
	if base.B2i32(J != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cH) != aO) == aO {
		c = h
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bF
	Fn672(m, b+640, b+304, b+288)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto b
	}
	c = h
	goto a
O:
	aN = b + 624
	if an == 0 {
		c = aN
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bz
	I = b + 352
	x = *(*int64)(unsafe.Add(a, uint32(I)+8))
	if x != 1 {
		goto Q
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(I)))
	a2 = float64(0)
	q = base.F64_gt(a1, a2) | base.F64_lt(a1, a2)
f:
	if q == 0 {
		c = aN
		goto a
	}
	goto P
Q:
	P = *(*float64)(unsafe.Add(a, uint32(I)))
	if x&-129 == 67 {
		cn = 0
		co = *(*int32)(unsafe.Add(a, _consts[0]))
		cp = *(*int32)(unsafe.Add(a, uint32(co+base.I32_trunc_sat_f64_u(P))))
		q = base.B2i32(cp != cn)
		goto f
	}
	if x == 4 {
		q = base.F64_ne(P, float64(0))
		goto f
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(P) != 0)
	goto f
o:
	aQ = b + 624
	cI = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cI) == 62368 {
		c = aQ
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bP
	Fn738(m, b+672, b+432, b+416)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	c = aQ
	goto a
N:
	aP = b + 624
	if as == 0 {
		c = aP
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bL
	K = b + 448
	y = *(*int64)(unsafe.Add(a, uint32(K)+8))
	if y != 1 {
		goto R
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(K)))
	a6 = float64(0)
	r = base.F64_gt(a5, a6) | base.F64_lt(a5, a6)
g:
	if r == 0 {
		c = aP
		goto a
	}
	goto o
R:
	Q = *(*float64)(unsafe.Add(a, uint32(K)))
	if y&-129 == 67 {
		ct = 0
		cu = *(*int32)(unsafe.Add(a, _consts[0]))
		cv = *(*int32)(unsafe.Add(a, uint32(cu+base.I32_trunc_sat_f64_u(Q))))
		r = base.B2i32(cv != ct)
		goto g
	}
	if y == 4 {
		r = base.F64_ne(Q, float64(0))
		goto g
	}
	r = base.B2i32(base.I32_trunc_sat_f64_u(Q) != 0)
	goto g
m:
	cJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cJ) == 62368 {
		c = l3
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bV
	Fn738(m, b+672, b+256, b+240)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
	c = l3
	goto a
H:
	if at == 0 {
		c = l3
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bR
	L = b + 272
	z = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if z != 1 {
		goto S
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(L)))
	ba = float64(0)
	s = base.F64_gt(a9, ba) | base.F64_lt(a9, ba)
h:
	if s == 0 {
		c = l3
		goto a
	}
	goto m
S:
	R = *(*float64)(unsafe.Add(a, uint32(L)))
	if z&-129 == 67 {
		cx = 0
		cy = *(*int32)(unsafe.Add(a, _consts[0]))
		cz = *(*int32)(unsafe.Add(a, uint32(cy+base.I32_trunc_sat_f64_u(R))))
		s = base.B2i32(cz != cx)
		goto h
	}
	if z == 4 {
		s = base.F64_ne(R, float64(0))
		goto h
	}
	s = base.B2i32(base.I32_trunc_sat_f64_u(R) != 0)
	goto h
}
func Fn1125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, Q, R, aS, aT, S, aU, aV, T, U, aW, aX, aY, aZ, a0, a1 int64
	var V, W, a2, a3, w, X, a4, Y, Z, a5, a6, a7, a8, a9, ba, aa int64
	var bb, bc, bd, be, h, bf, bg, i, ab, ac, bh, bi, x, bj, ad, j int64
	var ae, bk, bl, bm, bn, af, bo, bp, bq, br, p, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, bB, bC, ag, bD, bE, y, ah, ai, bF, bG, bH, bI int64
	var bJ, bK int64
	var bL, b, aj, ak, z, q, bM, bN, bO, bP, k, bQ, al, r, am, an int32
	var s, A, l, bR, bS, bT, bU, bV, bW, ao, d, ap, aq, ar, as, n int32
	var t, bX, at, au, bY, av, aw, bZ, b0, b1, ax, b2, b3, B, b4, b5 int32
	var b6, C, b7, b8, ay, b9, ca, cb, cc, D, az, cd, ce, aA, cf, E int32
	var cg, ch, aB, f, aC, ci, cj, F, G, H, g, aD, ck, cl, aE, cm int32
	var cn, co, cp, aF, I, cq, cr, cs, u, ct, cu, c, aG, J, cv, cw int32
	var cx, cy, cz, o, cA, cB, cC, cD, cE, K, cF, cG, cH, v, cI, L int32
	var aH, cJ int32
	var N, aI, cK, cL, cM, aJ, cN, cO, cP, aK, aL, aM, aN, O, cQ, aO float64
	var aP, aQ, aR, P, cR, cS float64
	_, _, _ = cg, ct, cy
	e = 0
	bL = m.G0
	b = bL - 512
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if Q == e {
		goto s
	}
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[3]))))
	z = aj * 12
	q = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
	bM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	if uint32(bM) <= uint32(q) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4]))) = q + ak
	bN = *(*int32)(unsafe.Add(a, _consts[6]))
	bO = 72
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(q)>>4)))) = uint8(bO)
	k = q
u:
	bQ = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	r = al + k
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 4
	am = k + 16
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	base.MemoryFill(m, al+am, int32(0), int32(32))
	an = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[3]))))
	A = an * 12
	l = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	bR = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	if uint32(bR) <= uint32(l) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4]))) = l + s
	bS = *(*int32)(unsafe.Add(a, _consts[6]))
	bT = -2
	*(*uint8)(unsafe.Add(a, uint32(bS+int32(uint32(l)>>4)))) = uint8(bT)
	if s == 0 {
		ao = l
		goto o
	}
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bV+l, bU, s)
	d = l
w:
	if -1 < k {
		ar = k
		goto x
	}
	N = base.F64_convert_i32_u(k)
	if base.F64_lt(N, float64(0)) != 0 {
		goto y
	}
	ap = 2147483647
z:
	if base.F64_ne(N, N) != 0 {
		goto A
	}
	aq = ap
B:
	ar = aq
x:
	as = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	t = n + d
	R = 0
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 11
	aI = base.F64_convert_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aI
	if d == as {
		goto b
	}
	bX = 0
	at = *(*int32)(unsafe.Add(a, _consts[79]))
	if at == bX {
		goto b
	}
	au = int32(uint32(d) >> 4)
	if uint32(d) < uint32(at) {
		goto C
	}
	bY = *(*int32)(unsafe.Add(a, _consts[80]))
	av = int32(uint32(d) >> 5)
	aw = bY + av&134217472 + av&224
	aS = *(*int64)(unsafe.Add(a, uint32(aw)))
	aT = *(*int64)(unsafe.Add(a, uint32(aw)+16))
	if aS&(int64(1)<<(uint(base.I64_extend_i32_u(au))%64))&(aT^-1) == 0 {
		goto D
	}
C:
	bZ = *(*int32)(unsafe.Add(a, _consts[81]))
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(d)>>9)))) = uint8(b0)
D:
	b1 = *(*int32)(unsafe.Add(a, _consts[6]))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b1+au))))
	if ax == 11 {
		goto b
	}
	if ax == 246 {
		goto b
	}
	b2 = 11
	b3 = *(*int32)(unsafe.Add(a, _consts[82]))
	B = int32(uint32(d) >> 13)
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3+B))))
	switch b4 + -1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
b:
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if S == 0 {
		goto d
	}
	if S != 7 {
		goto G
	}
	cK = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(cK) == 0 {
		goto d
	}
G:
	if Q != 6 {
		goto H
	}
	cL = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cL) == 62416 {
		goto e
	}
H:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aV
	T = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = U
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = U
	Fn662(m, b+496, b+336, b+320, 132808088)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if D&-129 == 67 {
		goto e
	}
	if D < 6 {
		goto e
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+496))
	az = 0
	if base.B2i32(D != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cM) != az) == az {
		goto e
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a1
	Fn672(m, b+464, b+304, b+288)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
e:
	V = 4674871653140791296
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = V
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = W
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	Fn647(m, b+496, b+272, b+256)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if base.I32_wrap_i64(w) != 6 {
		goto I
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+496))
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Y
	aA = 0
	Z = X & 4294967295
	if Z == 72 {
		F = aA
		goto J
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a6
	Fn694(m, b+432, b+240)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a8
	E = b + 224
	cg = 0
	ch = m.G0
	aB = 48
	f = ch - aB
	m.G0 = f
	cN = *(*float64)(unsafe.Add(a, uint32(E)))
	a9 = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ba
	aC = base.I32_trunc_sat_f64_u(cN)
	Fn2059(m, aC, 4, f+16)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, _consts[25]))
	cj = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_s(ci - cj)
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aa
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aa
	bb = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = bb
	Fn2059(m, aC, 5, f)
	a = m.M
	bc = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, _consts[23])) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, _consts[24])) = bd
	m.G0 = f + aB
	cO = *(*float64)(unsafe.Add(a, uint32(b)+432))
	F = base.I32_trunc_sat_f64_u(cO)
J:
	G = n + F
	cP = *(*float64)(unsafe.Add(a, uint32(l0)))
	H = n + base.I32_trunc_sat_f64_u(cP)
	be = int64(*(*uint32)(unsafe.Add(a, uint32(b)+456)))
	g = aA
p:
	if Z != 72 {
		goto K
	}
	aD = *(*int32)(unsafe.Add(a, uint32(H)))
	if aD <= g {
		goto g
	}
	if uint32(aD) <= uint32(g) {
		goto h
	}
	ck = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(ck) <= uint32(g) {
		goto h
	}
	cl = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h = *(*int64)(unsafe.Add(a, uint32(n+cl+g<<3)))
	if h == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(h) {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h
i:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bp
	o = g + 1
j:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = br
	if base.I32_trunc_sat_f64_u(aJ) != 68088 {
		goto M
	}
	if be != 11 {
		goto N
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = p
	bs = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	Fn845(m, b+480, b+112, b+96, b+80)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	g = o
	goto p
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 11
	*(*float64)(unsafe.Add(a, uint32(l0))) = aI
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(ag+-1) {
		goto O
	}
	aO = *(*float64)(unsafe.Add(a, uint32(l1)))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) == 1 {
		goto q
	}
c:
	m.G0 = b + 512
	return
s:
	Fn1983(m, 42, 33712)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bP = Fn1985(m, ak, 72)
	a = m.M
	k = bP
	goto u
o:
	d = ao
	goto w
v:
	bW = Fn1985(m, s, 0)
	a = m.M
	ao = bW
	goto o
y:
	ap = -2147483648
	goto z
A:
	aq = 0
	goto B
r:
	cb = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(cb+int32(uint32(d)>>4)))) = uint8(b2)
	goto b
F:
	if d&8191 != 0 {
		goto b
	}
	goto r
E:
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[83]))
	C = b6 + B*12
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	if b7&8 == b5 {
		ay = B
		goto P
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ay = b8
P:
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	ca = base.I32_rem_u_s(d-ay<<13, b9)
	if ca == 0 {
		goto r
	}
	goto b
a:
	return
I:
	Fn1983(m, 42, 33760)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn1983(m, 42, 33800)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = af
	goto i
g:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if bj != 0 {
		goto Q
	}
	if F == 0 {
		goto d
	}
Q:
	ct = 0
	cu = m.G0
	c = cu - 16
	m.G0 = c
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	cQ = *(*float64)(unsafe.Add(a, _consts[24]))
	J = aG + base.I32_trunc_sat_f64_u(cQ)
	cv = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(cv) < 5 {
		goto R
	}
	cw = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if 4 < uint32(cw) {
		goto S
	}
R:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(c))) = ad
f:
	cy = 0
	bk = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, _consts[23])) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, _consts[24])) = bl
	m.G0 = c + 16
	bm = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bn
	Fn841(m, b+496, b+176)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto d
K:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bg
	Fn1126(m, b+400, b+208)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(cn) < 3 {
		goto k
	}
	co = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(co) <= 2 {
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(G)+4))
	i = *(*int64)(unsafe.Add(a, uint32(n+cp)+16))
	if i == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(i) {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
l:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(ac+-1) {
		goto U
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+352))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) != 1 {
		o = g
		goto j
	}
	goto g
L:
	if h&4398046511104 != 0 {
		aE = b + 496
		*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto i
k:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ab
	goto l
T:
	if i&4398046511104 != 0 {
		aF = b + 352
		*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto l
U:
	if ac == 0 {
		o = g
		goto j
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bi
	I = b + 192
	x = *(*int64)(unsafe.Add(a, uint32(I)+8))
	if x != 1 {
		goto V
	}
	aM = *(*float64)(unsafe.Add(a, uint32(I)))
	aN = float64(0)
	u = base.F64_gt(aM, aN) | base.F64_lt(aM, aN)
m:
	if u == 0 {
		o = g
		goto j
	}
	goto g
V:
	O = *(*float64)(unsafe.Add(a, uint32(I)))
	if x&-129 == 67 {
		cq = 0
		cr = *(*int32)(unsafe.Add(a, _consts[0]))
		cs = *(*int32)(unsafe.Add(a, uint32(cr+base.I32_trunc_sat_f64_u(O))))
		u = base.B2i32(cs != cq)
		goto m
	}
	if x == 4 {
		u = base.F64_ne(O, float64(0))
		goto m
	}
	u = base.B2i32(base.I32_trunc_sat_f64_u(O) != 0)
	goto m
S:
	cx = *(*int32)(unsafe.Add(a, uint32(J)+4))
	j = *(*int64)(unsafe.Add(a, uint32(aG+cx)+32))
	if j == 0 {
		ae = 0
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = ae
		*(*int64)(unsafe.Add(a, uint32(c))) = ae
		goto f
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(c))) = j
		goto f
	}
	if j&4398046511104 != 0 {
		Fn1964(m, c, j)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto f
M:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	bw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bA
	Fn1291(m, b+496, b+160, b+144, b+128)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bC
	g = o
	goto p
q:
	cR = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cR) == 62416 {
		goto c
	}
	ah = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ai
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	Fn662(m, b+496, b+48, b+32, 132808088)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if L&-129 == 67 {
		goto c
	}
	if L < 6 {
		goto c
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+496))
	aH = 0
	if base.B2i32(L != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cS) != aH) == aH {
		goto c
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bK
	Fn672(m, b+464, b+16, b)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto c
O:
	if ag == 0 {
		goto c
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	K = b + 64
	y = *(*int64)(unsafe.Add(a, uint32(K)+8))
	if y != 1 {
		goto W
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(K)))
	aR = float64(0)
	v = base.F64_gt(aQ, aR) | base.F64_lt(aQ, aR)
n:
	if v == 0 {
		goto c
	}
	goto q
W:
	P = *(*float64)(unsafe.Add(a, uint32(K)))
	if y&-129 == 67 {
		cF = 0
		cG = *(*int32)(unsafe.Add(a, _consts[0]))
		cH = *(*int32)(unsafe.Add(a, uint32(cG+base.I32_trunc_sat_f64_u(P))))
		v = base.B2i32(cH != cF)
		goto n
	}
	if y == 4 {
		v = base.F64_ne(P, float64(0))
		goto n
	}
	v = base.B2i32(base.I32_trunc_sat_f64_u(P) != 0)
	goto n
}
func Fn1194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bX, d, bY, c, F, G, aI, bZ, H, I, w, aJ, aK, x, ab, aL int32
	var aM, ac, aN, aO, aP, g, aQ, J, o, K, ad, ae, af, ag, aR, y int32
	var ah, b0, aS, k, f, aT, aU, aV, aW, aX, b1, p, z, b2, b3, b4 int32
	var ai, b5, aY, aj, L, b6, b7, aZ, b8, b9, ca, cb, a0, a1, ak, N int32
	var cc, cd, ce, a2, cf, q, A, cg, ch, ci, al, cj, a3, am, O, ck int32
	var cl, a4, cm, cn, co, cp, r, a5, s, a6, an, a7, ao, P, Q, R int32
	var cq, a8, cr, a9, cs, ct, ap, aq, ba, ar, as, bb, cu, bc, bd, be int32
	var e, h, i, cv, cw, bf, bg, b, bh, at, bi, bj, l, cx, cy, cz int32
	var cA, S, cB, cC, cD, cE, bk, bl, au, bm, bn, av, bo, bp, aw, cF int32
	var cG, bq, br, B, t, T, U, u, V, W, ax, cH, cI, cJ, bs, ay int32
	var cK, bt, cL, cM, bu, az, cN, bv, cO, cP, bw, aA, cQ, bx, cR, cS int32
	var X, C, D, by, aB, bz, bA, bB, bC, bD int32
	var cT, cU, cV, cW, cX, cY, cZ, E, c0, c1, bE, aC, c2, c3, bF, bG int64
	var aD, bH, aE, bI, bJ, Y, bK, bL, bM, c4, c5, c6, bN, aF, c7, c8 int64
	var bO, bP, aG, bQ, aH, bR, bS, Z, bT, bU, bV, c9 int64
	var da, aa, v, j, bW, n float64
	_, _, _, _, _, _ = b3, b8, cb, ch, cm, cp
	bX = m.G0
	d = bX - 32
	m.G0 = d
	cT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cT&4294967167 != 67 {
		goto x
	}
	cU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cV
y:
	cY = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = cZ
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	da = *(*float64)(unsafe.Add(a, uint32(l1)))
	F = base.I32_trunc_sat_f64_u(da)
	G = c + F
	aI = *(*int32)(unsafe.Add(a, uint32(G)))
	if aI != -1 {
		g = aI
		goto i
	}
	aa = float64(0)
	bZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c+(bZ-H)+-4)))
	if I < 0 {
		j = aa
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 83 <= w {
		goto z
	}
	x = 1
d:
	ab = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if -1 < ab {
		goto A
	}
	if I < H {
		j = aa
		goto b
	}
	v = base.F64_floor(base.F64_div(base.F64_convert_i32_s(I-H), base.F64_convert_i32_u(x)))
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto j
	}
	ac = base.I32_trunc_sat_f64_s(v)
B:
	if ac < 0 {
		j = aa
		goto b
	}
	aN = ac
C:
	j = base.F64_convert_i32_u(aN)
b:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto k
	}
	g = base.I32_trunc_sat_f64_s(j)
i:
	aQ = 2147483647
	if uint32(F) < uint32(aQ) {
		goto D
	}
	J = aQ
E:
	o = c + J
	E = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if E != 67 {
		goto F
	}
	if 1 <= g {
		goto G
	}
	f = 0
l:
	bW = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_ne(bW, float64(0)) != 0 {
		goto H
	}
	aT = 9
I:
	if E != 67 {
		goto J
	}
	aU = aT
K:
	aV = f + aU*(g-f)
	aW = aV + 6
	if uint32(aW) < 8193 {
		goto L
	}
	aX = 195
	b1 = m.G0
	p = b1 - 32
	m.G0 = p
	z = aW
m:
	b2 = *(*int32)(unsafe.Add(a, _consts[79]))
	if b2 != 0 {
		goto M
	}
	Fn1987(m)
	a = m.M
	goto m
x:
	cW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = cX
	Fn566(m, d+16, d)
	a = m.M
	bY = m.ExcPending
	if bY == 0 {
		goto y
	}
n:
	return
z:
	if !(85 <= uint32(w)) {
		x = 2
		goto d
	}
	if !(87 <= uint32(w)) {
		x = 4
		goto d
	}
	if w == 90 {
		goto N
	}
	aJ = 8
O:
	if w == 89 {
		goto P
	}
	aK = aJ
Q:
	x = aK
	goto d
N:
	aJ = 4
	goto O
P:
	aK = 2
	goto Q
j:
	if base.F64_lt(v, float64(0)) != 0 {
		goto R
	}
	aL = 2147483647
S:
	if base.F64_ne(v, v) != 0 {
		goto T
	}
	aM = aL
U:
	ac = aM
	goto B
A:
	if ab*x+H <= I {
		aN = ab
		goto C
	}
	j = aa
	goto b
R:
	aL = -2147483648
	goto S
T:
	aM = 0
	goto U
k:
	if base.F64_lt(j, float64(0)) != 0 {
		goto V
	}
	aO = 2147483647
W:
	if base.F64_ne(j, j) != 0 {
		goto X
	}
	aP = aO
Y:
	g = aP
	goto i
V:
	aO = -2147483648
	goto W
X:
	aP = 0
	goto Y
D:
	J = F
	goto E
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(bD)
	m.G0 = d + 32
	return
a:
	if E == 67 {
		f = k
		goto l
	}
	if k == g {
		bD = F
		goto o
	}
	f = k
	goto l
F:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l2
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aR
	if g < 1 {
		k = aR
		goto a
	}
	y = 0
Z:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(o+4+y))))
	if ah < 0 {
		k = y
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d+16+int32(uint32(ah)>>3)&536870908)))
	if int32(uint32(b0)>>(uint(ah)%32))&1 == 0 {
		k = y
		goto a
	}
	aS = y + 1
	if g != aS {
		y = aS
		goto Z
	}
	k = g
	goto a
G:
	K = 0
	ad = o + 4
aa:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if uint32((ae+-128)&65535) < 65440 {
		k = K
		goto a
	}
	switch int32(uint32(ae+-32)>>5) + -1 {
	case 0:
		af = l3
		goto p
	case 1:
		goto ab
	default:
	}
	af = l2
p:
	if int32(uint32(af)>>(uint(ae)%32))&1 == 0 {
		k = K
		goto a
	}
	ag = K + 1
	if ag < g {
		K = ag
		ad = ad + 2
		goto aa
	}
	k = ag
	goto a
ab:
	af = l4
	goto p
e:
	a5 = 2147483647
	if uint32(r) < uint32(a5) {
		goto ac
	}
	s = a5
ad:
	if E != 67 {
		goto ae
	}
	if f < 1 {
		goto c
	}
	a6 = f & 3
	if uint32(f) < 4 {
		aq = 0
		goto af
	}
	an = s
	a7 = 0
	ao = J
ag:
	P = c + an
	Q = 4
	R = c + ao
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(R+Q))))
	*(*uint8)(unsafe.Add(a, uint32(P+Q))) = uint8(cq)
	a8 = 6
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(R+a8))))
	*(*uint8)(unsafe.Add(a, uint32(P+5))) = uint8(cr)
	a9 = 8
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(R+a9))))
	*(*uint8)(unsafe.Add(a, uint32(P+a8))) = uint8(cs)
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(R+10))))
	*(*uint8)(unsafe.Add(a, uint32(P+7))) = uint8(ct)
	ap = a7 + Q
	if f&2147483644 != ap {
		an = an + Q
		a7 = ap
		ao = ao + a9
		goto ag
	}
	if a6 == 0 {
		goto c
	}
	aq = ap
af:
	ba = 4
	ar = aq + s + c + ba
	as = J + aq<<1 + c + ba
	bb = a6
ah:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(cu)
	bc = bb + -1
	if bc != 0 {
		ar = ar + 1
		as = as + 2
		bb = bc
		goto ah
	}
c:
	be = s + f
	if g <= f {
		bz = be
		goto ai
	}
	e = c + 33632
	h = f
	i = be
aj:
	if E != 67 {
		goto ak
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(o+h<<1)+4)))
	n = base.F64_convert_i32_u(cv)
al:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto q
	}
	b = base.I32_trunc_sat_f64_s(n)
am:
	bh = b + -32
	if 95 < uint32(bh) {
		goto r
	}
	switch int32(uint32(bh)>>5) + -1 {
	case 0:
		at = l3
		goto s
	case 1:
		goto an
	default:
	}
	at = l2
s:
	if int32(uint32(at)>>(uint(b)%32))&1 == 0 {
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(c+i)+4)) = uint8(b)
	bi = i + 1
	if bi < i {
		goto ao
	}
	bj = bi
ap:
	C = h
	D = bj
f:
	by = C + 1
	if by < C {
		goto aq
	}
	aB = by
ar:
	if aB < g {
		h = aB
		i = D
		goto aj
	}
	bz = D
ai:
	bA = bz - s
	bB = 0
	if bB < bA {
		goto as
	}
	bC = bB
at:
	*(*int32)(unsafe.Add(a, uint32(c+r))) = bC
	bD = r
	goto o
L:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aV+13)>>3))+uint32(_consts[65]))))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(a0<<1)+uint32(_consts[3]))))
	ak = a0 * 12
	N = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[4])))
	cc = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[5])))
	if uint32(cc) <= uint32(N) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[4]))) = N + a1
	cd = *(*int32)(unsafe.Add(a, _consts[6]))
	ce = 195
	*(*uint8)(unsafe.Add(a, uint32(cd+int32(uint32(N)>>4)))) = uint8(ce)
	r = N
	goto e
H:
	aT = 6
	goto I
J:
	aU = 3
	goto K
av:
	r = aZ
	goto e
aw:
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(p+16))) = b9
	*(*int32)(unsafe.Add(a, uint32(p))) = z
	c4 = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(c4) >> 20)
	ca = *(*int32)(unsafe.Add(a, _consts[87]))
	cb = Fn1957(m, ca, 33561946, p)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = p + 32
	goto av
ax:
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[4]))) = L + aY
	b7 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(b7+int32(uint32(L)>>4)))) = uint8(aX)
	aZ = L
	goto t
M:
	b3 = 0
	c0 = *(*int64)(unsafe.Add(a, _consts[88]))
	c1 = *(*int64)(unsafe.Add(a, _consts[89]))
	bE = c0 + c1
	aC = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	c2 = *(*int64)(unsafe.Add(a, _consts[91]))
	if c2 < 51 {
		aE = aC
		goto ay
	}
	c3 = *(*int64)(unsafe.Add(a, _consts[92]))
	bF = c3 << 1
	bG = 134217728
	if bF < bG {
		goto az
	}
	aD = bG
aA:
	if aC < aD {
		goto aB
	}
	bH = aC
aC:
	aE = bH
ay:
	bI = 134217728
	bJ = int64(*(*uint32)(unsafe.Add(a, _consts[85])))
	if uint64(bJ) < uint64(bI) {
		goto aD
	}
	Y = 0
aE:
	bK = 1048576
	if uint64(bK) < uint64(Y) {
		goto aF
	}
	bL = bK
aG:
	if uint64(Y) < uint64(aE) {
		goto aH
	}
	bM = aE
aI:
	if bE < bM {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, _consts[88])) = 0
	Fn2006(m, bE)
	a = m.M
aJ:
	if uint32(z) < 8193 {
		goto aK
	}
	b4 = Fn2007(m, z, aX)
	a = m.M
	aZ = b4
	goto t
az:
	aD = bF
	goto aA
aB:
	bH = aD
	goto aC
aD:
	Y = int64(uint64(bI-bJ) >> 2)
	goto aE
aF:
	bL = Y
	goto aG
aH:
	bM = bL
	goto aI
aK:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z+7)>>3))+uint32(_consts[65]))))
	b5 = Fn2005(m, ai)
	a = m.M
	if b5 == 0 {
		goto aw
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[3]))))
	aj = ai * 12
	L = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[4])))
	b6 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[5])))
	if uint32(b6) <= uint32(L) {
		z = aY
		goto m
	}
	goto ax
au:
	a2 = 195
	cf = m.G0
	q = cf - 32
	m.G0 = q
	A = a1
u:
	cg = *(*int32)(unsafe.Add(a, _consts[79]))
	if cg != 0 {
		goto aL
	}
	Fn1987(m)
	a = m.M
	goto u
aM:
	r = a4
	goto e
aN:
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(q+16))) = cn
	*(*int32)(unsafe.Add(a, uint32(q))) = A
	c9 = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = int64(uint64(c9) >> 20)
	co = *(*int32)(unsafe.Add(a, _consts[87]))
	cp = Fn1957(m, co, 33561946, q)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = q + 32
	goto aM
aO:
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[4]))) = O + a3
	cl = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(cl+int32(uint32(O)>>4)))) = uint8(a2)
	a4 = O
	goto v
aL:
	ch = 0
	c5 = *(*int64)(unsafe.Add(a, _consts[88]))
	c6 = *(*int64)(unsafe.Add(a, _consts[89]))
	bN = c5 + c6
	aF = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	c7 = *(*int64)(unsafe.Add(a, _consts[91]))
	if c7 < 51 {
		aH = aF
		goto aP
	}
	c8 = *(*int64)(unsafe.Add(a, _consts[92]))
	bO = c8 << 1
	bP = 134217728
	if bO < bP {
		goto aQ
	}
	aG = bP
aR:
	if aF < aG {
		goto aS
	}
	bQ = aF
aT:
	aH = bQ
aP:
	bR = 134217728
	bS = int64(*(*uint32)(unsafe.Add(a, _consts[85])))
	if uint64(bS) < uint64(bR) {
		goto aU
	}
	Z = 0
aV:
	bT = 1048576
	if uint64(bT) < uint64(Z) {
		goto aW
	}
	bU = bT
aX:
	if uint64(Z) < uint64(aH) {
		goto aY
	}
	bV = aH
aZ:
	if bN < bV {
		goto a0
	}
	*(*int64)(unsafe.Add(a, _consts[88])) = 0
	Fn2006(m, bN)
	a = m.M
a0:
	if uint32(A) < 8193 {
		goto a1
	}
	ci = Fn2007(m, A, a2)
	a = m.M
	a4 = ci
	goto v
aQ:
	aG = bO
	goto aR
aS:
	bQ = aG
	goto aT
aU:
	Z = int64(uint64(bR-bS) >> 2)
	goto aV
aW:
	bU = Z
	goto aX
aY:
	bV = bU
	goto aZ
a1:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A+7)>>3))+uint32(_consts[65]))))
	cj = Fn2005(m, al)
	a = m.M
	if cj == 0 {
		goto aN
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[3]))))
	am = al * 12
	O = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[4])))
	ck = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[5])))
	if uint32(ck) <= uint32(O) {
		A = a3
		goto u
	}
	goto aO
ac:
	s = r
	goto ad
ae:
	if f == 0 {
		goto c
	}
	bd = 4
	base.MemoryCopy(m, c+s+bd, o+bd, f)
	goto c
ak:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(o+h)+4)))
	n = base.F64_convert_i32_u(cw)
	goto al
q:
	if base.F64_lt(n, float64(0)) != 0 {
		goto a2
	}
	bf = 2147483647
a3:
	if base.F64_ne(n, n) != 0 {
		goto a4
	}
	bg = bf
a5:
	b = bg
	goto am
a2:
	bf = -2147483648
	goto a3
a4:
	bg = 0
	goto a5
r:
	if base.F64_eq(bW, float64(0)) != 0 {
		goto a6
	}
	l = c + i
	cx = 37
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(cx)
	if 255 < b {
		goto a7
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(e+b>>4)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l)+5)) = uint8(cy)
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(e+b&15)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l)+6)) = uint8(cz)
	C = h
	D = i + 3
	goto f
an:
	at = l4
	goto s
ao:
	bj = 2147483647
	goto ap
a6:
	if b&-2048 != 55296 {
		goto a8
	}
	if 56319 < uint32(b) {
		goto w
	}
	bk = h + 1
	if bk == g {
		goto w
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(o+h<<1+6))))
	if uint32((bl+8192)&65535) <= 64511 {
		goto a9
	}
	av = b<<10 + bl + -56613888
	bo = bk
ba:
	bp = 18
	aw = 1
	B = int32(uint32(av)>>(uint(bp)%32)) | 240
	t = av
	T = aw
	U = bo
	u = bp
	V = aw
	W = aw
g:
	ax = c + i
	cH = 37
	*(*uint8)(unsafe.Add(a, uint32(ax)+4)) = uint8(cH)
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(e+B>>4)+4)))
	*(*uint8)(unsafe.Add(a, uint32(ax)+5)) = uint8(cI)
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+B&15)+4)))
	*(*uint8)(unsafe.Add(a, uint32(ax)+6)) = uint8(cJ)
	bs = i + 3
	if V != 0 {
		goto bb
	}
	X = bs
h:
	C = U
	D = X
	goto f
a7:
	cA = 117
	*(*uint8)(unsafe.Add(a, uint32(l)+5)) = uint8(cA)
	S = 15
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(b)>>12)&S)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l)+6)) = uint8(cB)
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(b)>>8)&S)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l)+7)) = uint8(cC)
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(b)>>4)&S)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(cD)
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(e+b&S)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l)+9)) = uint8(cE)
	C = h
	D = i + 6
	goto f
bc:
	bq = 12
	br = 1
	B = int32(uint32(b)>>(uint(bq)%32)) | 224
	t = b
	T = br
	U = h
	u = bq
	V = br
	W = 0
	goto g
a9:
	Fn1983(m, 47, 33656)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn1983(m, 47, 33656)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	if !(128 <= b) {
		au = 0
		B = b
		t = b
		T = au
		U = h
		u = au
		V = 0
		W = au
		goto g
	}
	if !(2047 < uint32(b)) {
		bm = 6
		bn = 0
		B = int32(uint32(b)>>(uint(bm)%32)) | 192
		t = b
		T = bn
		U = h
		u = bm
		V = 1
		W = bn
		goto g
	}
	if uint32(b) <= 65535 {
		goto bc
	}
	av = b
	bo = h
	goto ba
bb:
	ay = c + bs
	cK = 37
	*(*uint8)(unsafe.Add(a, uint32(ay)+4)) = uint8(cK)
	bt = int32(uint32(t) >> (uint(u+-6) % 32))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(bt)>>4)&3)+12)))
	*(*uint8)(unsafe.Add(a, uint32(ay)+5)) = uint8(cL)
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(e+bt&15)+4)))
	*(*uint8)(unsafe.Add(a, uint32(ay)+6)) = uint8(cM)
	bu = i + 6
	if T == 0 {
		X = bu
		goto h
	}
	az = c + bu
	cN = 37
	*(*uint8)(unsafe.Add(a, uint32(az)+4)) = uint8(cN)
	bv = int32(uint32(t) >> (uint(u+-12) % 32))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(bv)>>4)&3)+12)))
	*(*uint8)(unsafe.Add(a, uint32(az)+5)) = uint8(cO)
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(e+bv&15)+4)))
	*(*uint8)(unsafe.Add(a, uint32(az)+6)) = uint8(cP)
	bw = i + 9
	if W == 0 {
		X = bw
		goto h
	}
	aA = c + bw
	cQ = 37
	*(*uint8)(unsafe.Add(a, uint32(aA)+4)) = uint8(cQ)
	bx = int32(uint32(t) >> (uint(u+-18) % 32))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(bx)>>4)&3)+12)))
	*(*uint8)(unsafe.Add(a, uint32(aA)+5)) = uint8(cR)
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(e+bx&15)+4)))
	*(*uint8)(unsafe.Add(a, uint32(aA)+6)) = uint8(cS)
	X = i + 12
	goto h
aq:
	aB = 2147483647
	goto ar
as:
	bC = bA
	goto at
}
func Fn1271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var fk, b, aF, fl, fm, bL, bM, aG, fn, fo, aH, bN, J, aI, aJ, bO int32
	var bP, aK, as, aL, fp, fq, bQ, bR, aM, fr, fs, aN, bS, K, aO, aP int32
	var bT, bU, bV, L, aQ, ft, fu, bW, bX, aR, fv, fw, aS, bY, N, aT int32
	var aU, bZ, b0, b1, aV, fx, fy, b2, b3, aW, fz, fA, aX, b4, O, aY int32
	var aZ, b5, b6, a0, a1, fB, fC, b7, b8, a2, fD, fE, a3, b9, P, a4 int32
	var a5, ca, cb, a6, cc, cd, ce, cf, a7, a8, a9, q, h, B, at, x int32
	var cg, ch, ci, z, cj, fF, Q, ck, cl, cm, cn, ba, fG, R, co, fH int32
	var cp, S, T, U, bb, bc, bd, be, bf, fI, fJ, cq, cr, bg, fK, fL int32
	var bh, cs, V, bi, bj, ct, cu, bk, fM, fN, fO, cv, fP, W, cw, cx int32
	var cy, cz, C, fQ, fR, fS, fT, cA, fU, X, cB, cC, fV, Y, cD, cE int32
	var cF, cG, cH, cI, fW, cJ, Z, cK, cL, cM, cN, cO, D, au, cP, fX int32
	var fY, cQ, aa, cR, cS, bl, cT, cU, cV, av, cW, fZ, ab, cX, cY, cZ int32
	var c0, c1, i, c2, c3, c4, c5, ac, f0, ad, c6, c7, f1, ae, c8, c9 int32
	var da, db, dc, dd, de, df, dg, dh, E, di, bm, bn, f2, af, dj, dk int32
	var f3, dl, ag, dm, f4, dn, ah, do, f5, dp, ai, dq, dr, ds, dt, du int32
	var F, dv, dw, j, f6, c, dx, dy, dz, dA, aj, dB, f7, ak, dC, dD int32
	var dE, dF int32
	var f8, bo, dG, dH, dI, dJ, f9, bp, dK, dL, dM, dN, ga, bq, dO, dP int64
	var dQ, dR, gb, br, dS, dT, dU, dV, dW, gc, bs, dX, dY, dZ, d0, d1 int64
	var bt, aw, ax, r, l, n, s, d, d2, d3, gd, d4, ge, d5, d6, gf int64
	var gg, d7, d8, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, al int64
	var am, an, ao, bu, bv, bw, bx, by, bz, gu, bA, d9, ea, eb, ec, gv int64
	var ed, t, ee, gw, gx, ay, az, gy, gz, ef, eg, eh, ei, ej, ek, el int64
	var em, en, eo, gA, ep, eq, gB, bB, er, u, es, gC, gD, aA, aB, gE int64
	var gF, et, aC, eu, ev, gG, ew, gH, ex, ey, gI, gJ, ez, eA, gK, gL int64
	var gM, gN, o, g, eB, gO, gP, G, A, bC, eC, eD, gQ, eE, gR, eF int64
	var gS, gT, eG, eH, eI, y, p, bD, eJ, eK, eL, gU, eM, gV, eN, eO int64
	var eP, gW, gX, eQ, v, eR, gY, gZ, aD, aE, eS, eT, g0, eU, g1, eV int64
	var eW, g2, eX, g3, g4, bE, bF, bG, bH, e, bI, eY, eZ, e0, g5, g6 int64
	var e1, e2, g7, g8, g9, ha, hb, hc, e3, e4, hd, he, hf, hg, hh, hi int64
	var hj, hk, hl, hm, w, k, f, bJ, e5, e6, e7, e8, hn, ho, e9, fa int64
	var hp, hq, ap, aq, hr, hs, ht, hu, fb, fc, hv, fd, hw, fe, ff, hx int64
	var hy, fg, fh, hz, hA, hB, hC, H, I int64
	var bK, fi, fj, ar float64
	fk = m.G0
	b = fk - 416
	m.G0 = b
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if aF == fl {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aF + 1
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	aK = fm
D:
	as = 0
	switch aK + -46 {
	case 0:
		b1 = as
		goto l
	default:
		a7 = aK
		a8 = as
		a9 = as
		bt = 0
	case 2:
		goto E
	}
m:
	aw = 0
	q = a7
	h = as
	B = a8
	at = a9
	ax = bt
	r = 4611404543450677248
	l = aw
	n = aw
	s = aw
	x = 0
	d = aw
n:
	cg = q + -48
	if uint32(cg) < 10 {
		ci = q
		goto o
	}
	ch = q | 32
	if q == 46 {
		goto F
	}
	if 5 < uint32(ch+-97) {
		goto p
	}
F:
	if q != 46 {
		ci = ch
		goto o
	}
	if B != 0 {
		goto p
	}
	bb = h
	bc = 1
	bd = at
	bu = d
	bv = r
	bw = l
	bx = n
	by = s
	be = x
	bz = d
G:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if bf == fI {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bf + 1
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	q = fJ
	h = bb
	B = bc
	at = bd
	ax = bu
	r = bv
	l = bw
	n = bx
	s = by
	x = be
	d = bz
	goto n
C:
	f8 = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bo = f8 + base.I64_extend_i32_s(bL-bM)
	dG = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dG == 0 {
		goto I
	}
	if dG <= bo {
		aH = bL
		bN = bM
		goto J
	}
I:
	aG = Fn1265(m, l1)
	a = m.M
	if -1 < aG {
		goto K
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aH = fn
	bN = fo
J:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aH
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = bo + base.I64_extend_i32_s(bN-aH)
	bP = -1
L:
	aK = bP
	goto D
K:
	dH = bo + 1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dI = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dI == 0 {
		aJ = aI
		goto q
	}
	dJ = dI - dH
	if base.I64_extend_i32_s(aI-J) <= dJ {
		aJ = aI
		goto q
	}
	aJ = J + base.I32_wrap_i64(dJ)
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aJ
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = dH + base.I64_extend_i32_s(bO-J)
	if uint32(bO) < uint32(J) {
		goto M
	}
	*(*uint8)(unsafe.Add(a, uint32(J+-1))) = uint8(aG)
M:
	bP = aG
	goto L
r:
	a7 = cd
	a8 = ce
	a9 = cf
	bt = 0
	goto m
l:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if aV == fx {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aV + 1
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	a0 = fy
O:
	if a0 == 48 {
		goto P
	}
	cd = a0
	ce = 1
	cf = b1
	goto r
E:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if aL == fp {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aL + 1
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	bV = fq
R:
	L = bV
s:
	if L == 48 {
		goto S
	}
	if L != 46 {
		goto T
	}
	b1 = 1
	goto l
Q:
	f9 = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bp = f9 + base.I64_extend_i32_s(bQ-bR)
	dK = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dK == 0 {
		goto U
	}
	if dK <= bp {
		aN = bQ
		bS = bR
		goto V
	}
U:
	aM = Fn1265(m, l1)
	a = m.M
	if -1 < aM {
		goto W
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aN = fr
	bS = fs
V:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aN
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = bp + base.I64_extend_i32_s(bS-aN)
	bU = -1
X:
	bV = bU
	goto R
W:
	dL = bp + 1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dM = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dM == 0 {
		aP = aO
		goto t
	}
	dN = dM - dL
	if base.I64_extend_i32_s(aO-K) <= dN {
		aP = aO
		goto t
	}
	aP = K + base.I32_wrap_i64(dN)
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aP
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = dL + base.I64_extend_i32_s(bT-K)
	if uint32(bT) < uint32(K) {
		goto Y
	}
	*(*uint8)(unsafe.Add(a, uint32(K+-1))) = uint8(aM)
Y:
	bU = aM
	goto X
T:
	cd = L
	ce = 0
	cf = 1
	goto r
S:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if aQ != ft {
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aQ + 1
		fu = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
		L = fu
		goto s
	}
	ga = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bq = ga + base.I64_extend_i32_s(bW-bX)
	dO = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dO == 0 {
		goto Z
	}
	if dO <= bq {
		aS = bW
		bY = bX
		goto aa
	}
Z:
	aR = Fn1265(m, l1)
	a = m.M
	if -1 < aR {
		goto ab
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aS = fv
	bY = fw
aa:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aS
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = bq + base.I64_extend_i32_s(bY-aS)
	b0 = -1
ac:
	L = b0
	goto s
ab:
	dP = bq + 1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dQ = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dQ == 0 {
		aU = aT
		goto u
	}
	dR = dQ - dP
	if base.I64_extend_i32_s(aT-N) <= dR {
		aU = aT
		goto u
	}
	aU = N + base.I32_wrap_i64(dR)
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aU
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = dP + base.I64_extend_i32_s(bZ-N)
	if uint32(bZ) < uint32(N) {
		goto ad
	}
	*(*uint8)(unsafe.Add(a, uint32(N+-1))) = uint8(aR)
ad:
	b0 = aR
	goto ac
N:
	gb = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	br = gb + base.I64_extend_i32_s(b2-b3)
	dS = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dS == 0 {
		goto ae
	}
	if dS <= br {
		aX = b2
		b4 = b3
		goto af
	}
ae:
	aW = Fn1265(m, l1)
	a = m.M
	if -1 < aW {
		goto ag
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aX = fz
	b4 = fA
af:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aX
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = br + base.I64_extend_i32_s(b4-aX)
	b6 = -1
ah:
	a0 = b6
	goto O
ag:
	dT = br + 1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dU = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dU == 0 {
		aZ = aY
		goto v
	}
	dV = dU - dT
	if base.I64_extend_i32_s(aY-O) <= dV {
		aZ = aY
		goto v
	}
	aZ = O + base.I32_wrap_i64(dV)
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aZ
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = dT + base.I64_extend_i32_s(b5-O)
	if uint32(b5) < uint32(O) {
		goto ai
	}
	*(*uint8)(unsafe.Add(a, uint32(O+-1))) = uint8(aW)
ai:
	b6 = aW
	goto ah
P:
	dW = 0
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if a1 == fB {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a1 + 1
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	a6 = fC
al:
	d1 = dW + -1
	if a6 == 48 {
		dW = d1
		goto aj
	}
	cc = 1
	a7 = a6
	a8 = cc
	a9 = cc
	bt = d1
	goto m
ak:
	gc = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bs = gc + base.I64_extend_i32_s(b7-b8)
	dX = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dX == 0 {
		goto am
	}
	if dX <= bs {
		a3 = b7
		b9 = b8
		goto an
	}
am:
	a2 = Fn1265(m, l1)
	a = m.M
	if -1 < a2 {
		goto ao
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	a3 = fD
	b9 = fE
an:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = a3
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = bs + base.I64_extend_i32_s(b9-a3)
	cb = -1
ap:
	a6 = cb
	goto al
ao:
	dY = bs + 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dZ == 0 {
		a5 = a4
		goto w
	}
	d0 = dZ - dY
	if base.I64_extend_i32_s(a4-P) <= d0 {
		a5 = a4
		goto w
	}
	a5 = P + base.I32_wrap_i64(d0)
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = a5
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = dY + base.I64_extend_i32_s(ca-P)
	if uint32(ca) < uint32(P) {
		goto aq
	}
	*(*uint8)(unsafe.Add(a, uint32(P+-1))) = uint8(a2)
aq:
	cb = a2
	goto ap
p:
	if at != 0 {
		goto ar
	}
	gv = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gv < 0 {
		goto as
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bk + -1
	if l5 == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bk + -2
	if B == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bk + -3
h:
	cv = b + 96
	fP = m.G0
	W = fP - 16
	m.G0 = W
	ed = base.I64_reinterpret_f64(base.F64_copysign(float64(0), base.F64_convert_i32_s(l4)))
	t = ed & 9223372036854775807
	if 9214364837600034815 < uint64(t+-4503599627370496) {
		goto at
	}
	ay = int64(uint64(t)>>4) + 4323455642275676160
	az = t << 60
i:
	*(*int64)(unsafe.Add(a, uint32(cv))) = az
	*(*int64)(unsafe.Add(a, uint32(cv)+8)) = ay | ed&int64(-9223372036854775807-1)
	m.G0 = W + 16
	gy = *(*int64)(unsafe.Add(a, uint32(b)+104))
	gz = *(*int64)(unsafe.Add(a, uint32(b)+96))
	H = gz
	I = gy
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	m.G0 = b + 416
	return
o:
	if 57 < q {
		goto au
	}
	z = cg
av:
	if 7 < d {
		goto aw
	}
	T = z + h<<4
	al = r
	am = l
	an = n
	ao = s
	U = x
e:
	bb = T
	bc = B
	bd = 1
	bu = ax
	bv = al
	bw = am
	bx = an
	by = ao
	be = U
	bz = d + 1
	goto G
au:
	z = ci + -87
	goto av
aw:
	if 29 < uint64(d) {
		goto ax
	}
	cj = b + 48
	fF = m.G0
	Q = fF - 16
	m.G0 = Q
	if z != 0 {
		goto ay
	}
	d2 = 0
	d5 = d2
	d6 = d2
az:
	*(*int64)(unsafe.Add(a, uint32(cj))) = d5
	*(*int64)(unsafe.Add(a, uint32(cj)+8)) = d6
	m.G0 = Q + 16
	Fn2133(m, b+32, s, r, 0, 4610278643543834624)
	a = m.M
	ba = 16
	gf = *(*int64)(unsafe.Add(a, uint32(b)+48))
	gg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	Fn2133(m, b+ba, gf, gg, d7, d8)
	a = m.M
	gh = *(*int64)(unsafe.Add(a, uint32(b)+16))
	gi = *(*int64)(unsafe.Add(a, uint32(b)+24))
	fG = m.G0
	R = fG - ba
	m.G0 = R
	Fn2135(m, R, gh, gi, l, n)
	a = m.M
	gj = *(*int64)(unsafe.Add(a, uint32(R)+8))
	gk = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gj
	m.G0 = R + ba
	gl = *(*int64)(unsafe.Add(a, uint32(b)+8))
	gm = *(*int64)(unsafe.Add(a, uint32(b)))
	T = h
	al = d8
	am = gm
	an = gl
	ao = d7
	U = x
	goto e
ax:
	if z == 0 {
		T = h
		al = r
		am = l
		an = n
		ao = s
		U = x
		goto e
	}
	if x != 0 {
		T = h
		al = r
		am = l
		an = n
		ao = s
		U = x
		goto e
	}
	Fn2133(m, b+80, s, r, 0, 4611123068473966592)
	a = m.M
	co = b + 64
	gn = *(*int64)(unsafe.Add(a, uint32(b)+80))
	gp = *(*int64)(unsafe.Add(a, uint32(b)+88))
	fH = m.G0
	cp = 16
	S = fH - cp
	m.G0 = S
	Fn2135(m, S, gn, gp, l, n)
	a = m.M
	gq = *(*int64)(unsafe.Add(a, uint32(S)+8))
	gr = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(co))) = gr
	*(*int64)(unsafe.Add(a, uint32(co)+8)) = gq
	m.G0 = S + cp
	gs = *(*int64)(unsafe.Add(a, uint32(b)+72))
	gt = *(*int64)(unsafe.Add(a, uint32(b)+64))
	T = h
	al = r
	am = gt
	an = gs
	ao = s
	U = 1
	goto e
ay:
	ck = 31
	cl = z >> (uint(ck) % 32)
	cm = z ^ cl - cl
	d3 = 0
	cn = base.I32_clz(cm) ^ ck
	Fn2150(m, Q, base.I64_extend_i32_u(cm), d3, 112-cn)
	a = m.M
	gd = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	if z < 0 {
		goto aA
	}
	d4 = d3
aB:
	ge = *(*int64)(unsafe.Add(a, uint32(Q)))
	d5 = ge
	d6 = base.I64_extend_i32_u(cn)<<48 + (gd ^ 281474976710656) + 4611404543450677248 | d4
	goto az
aA:
	d4 = int64(-9223372036854775807 - 1)
	goto aB
H:
	gu = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bA = gu + base.I64_extend_i32_s(cq-cr)
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if d9 == 0 {
		goto aC
	}
	if d9 <= bA {
		bh = cq
		cs = cr
		goto aD
	}
aC:
	bg = Fn1265(m, l1)
	a = m.M
	if -1 < bg {
		goto aE
	}
	fK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bh = fK
	cs = fL
aD:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = bh
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = bA + base.I64_extend_i32_s(cs-bh)
	cu = -1
aF:
	q = cu
	h = bb
	B = bc
	at = bd
	ax = bu
	r = bv
	l = bw
	n = bx
	s = by
	x = be
	d = bz
	goto n
aE:
	ea = bA + 1
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eb = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if eb == 0 {
		bj = bi
		goto y
	}
	ec = eb - ea
	if base.I64_extend_i32_s(bi-V) <= ec {
		bj = bi
		goto y
	}
	bj = V + base.I32_wrap_i64(ec)
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = bj
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = ea + base.I64_extend_i32_s(ct-V)
	if uint32(ct) < uint32(V) {
		goto aG
	}
	*(*uint8)(unsafe.Add(a, uint32(V+-1))) = uint8(bg)
aG:
	cu = bg
	goto aF
ar:
	if 7 < d {
		C = h
		goto z
	}
	ef = 0
	eg = (ef - d) & 7
	if base.B2i32(eg == ef) == 0 {
		goto aH
	}
	cz = h
	el = d
aI:
	if uint64(d+-1) < 7 {
		C = cz
		goto z
	}
	em = el + -8
aJ:
	en = em + 8
	if en != 0 {
		em = en
		goto aJ
	}
	C = 0
z:
	if q&-33 != 80 {
		goto aK
	}
	eo = Fn1272(m, l1, l5)
	a = m.M
	if eo != int64(-9223372036854775807-1) {
		bB = eo
		goto A
	}
	if l5 == 0 {
		goto aL
	}
	gA = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if -1 < gA {
		goto B
	}
aM:
	bB = 0
A:
	if C != 0 {
		goto aN
	}
	cA = b + 112
	fU = m.G0
	X = fU - 16
	m.G0 = X
	er = base.I64_reinterpret_f64(base.F64_copysign(float64(0), base.F64_convert_i32_s(l4)))
	u = er & 9223372036854775807
	if 9214364837600034815 < uint64(u+-4503599627370496) {
		goto aO
	}
	aA = int64(uint64(u)>>4) + 4323455642275676160
	aB = u << 60
j:
	*(*int64)(unsafe.Add(a, uint32(cA))) = aB
	*(*int64)(unsafe.Add(a, uint32(cA)+8)) = aA | er&int64(-9223372036854775807-1)
	m.G0 = X + 16
	gE = *(*int64)(unsafe.Add(a, uint32(b)+120))
	gF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	H = gF
	I = gE
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = 0
	fM = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	fN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = base.I64_extend_i32_s(fM - fN)
	fO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = fO
	goto h
as:
	if l5 != 0 {
		goto h
	}
	goto x
at:
	if !(uint64(t) < 9218868437227405312) {
		ay = int64(uint64(t)>>4) | 9223090561878065152
		az = t << 60
		goto i
	}
	if base.B2i32(t == 0) != 0 {
		ee = 0
		ay = ee
		az = ee
		goto i
	}
	cw = base.I32_wrap_i64(base.I64_clz(t))
	Fn2150(m, W, t, 0, cw+49)
	a = m.M
	gw = *(*int64)(unsafe.Add(a, uint32(W)+8))
	gx = *(*int64)(unsafe.Add(a, uint32(W)))
	ay = base.I64_extend_i32_u(15361-(cw+117)&127)<<48 | (gw ^ 281474976710656)
	az = gx
	goto i
aH:
	cx = h
	eh = d
	ei = eg
aP:
	ej = eh + 1
	cy = cx << 4
	ek = ei + -1
	if ek != 0 {
		cx = cy
		eh = ej
		ei = ek
		goto aP
	}
	cz = cy
	el = ej
	goto aI
B:
	fT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = fT + -1
	goto aM
aK:
	eq = 0
	gB = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gB < eq {
		bB = eq
		goto A
	}
	goto B
aL:
	ep = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = ep
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	fR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = base.I64_extend_i32_s(fQ - fR)
	fS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = fS
	H = ep
	I = 0
	goto a
aN:
	if B != 0 {
		goto aQ
	}
	et = d
aR:
	aC = et<<2 + bB + -32
	if aC <= base.I64_extend_i32_u(0-l3) {
		goto aS
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = 68
	cC = b + 160
	fV = m.G0
	Y = fV - 16
	m.G0 = Y
	if l4 != 0 {
		goto aT
	}
	eu = 0
	ex = eu
	ey = eu
aU:
	*(*int64)(unsafe.Add(a, uint32(cC))) = ex
	*(*int64)(unsafe.Add(a, uint32(cC)+8)) = ey
	m.G0 = Y + 16
	gI = *(*int64)(unsafe.Add(a, uint32(b)+160))
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ez = -1
	eA = 9223090561878065151
	Fn2133(m, b+144, gI, gJ, ez, eA)
	a = m.M
	gK = *(*int64)(unsafe.Add(a, uint32(b)+144))
	gL = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn2133(m, b+128, gK, gL, ez, eA)
	a = m.M
	gM = *(*int64)(unsafe.Add(a, uint32(b)+136))
	gN = *(*int64)(unsafe.Add(a, uint32(b)+128))
	H = gN
	I = gM
	goto a
aO:
	if !(uint64(u) < 9218868437227405312) {
		aA = int64(uint64(u)>>4) | 9223090561878065152
		aB = u << 60
		goto j
	}
	if base.B2i32(u == 0) != 0 {
		es = 0
		aA = es
		aB = es
		goto j
	}
	cB = base.I32_wrap_i64(base.I64_clz(u))
	Fn2150(m, X, u, 0, cB+49)
	a = m.M
	gC = *(*int64)(unsafe.Add(a, uint32(X)+8))
	gD = *(*int64)(unsafe.Add(a, uint32(X)))
	aA = base.I64_extend_i32_u(15361-(cB+117)&127)<<48 | (gC ^ 281474976710656)
	aB = gD
	goto j
aS:
	if aC < base.I64_extend_i32_s(l3+-226) {
		goto aV
	}
	if C < 0 {
		bl = C
		y = l
		p = n
		bD = aC
		goto aW
	}
	cH = C
	o = l
	g = n
	eB = aC
aX:
	cI = b + 400
	fW = m.G0
	cJ = 16
	Z = fW - cJ
	m.G0 = Z
	Fn2135(m, Z, o, g, 0, -4611967493404098560)
	a = m.M
	gO = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	gP = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(cI))) = gP
	*(*int64)(unsafe.Add(a, uint32(cI)+8)) = gO
	m.G0 = Z + cJ
	G = 0
	A = 4611123068473966592
	bC = g & 9223372036854775807
	eC = 9223090561878065152
	if bC == eC {
		goto aY
	}
	cK = base.B2i32(uint64(eC) < uint64(bC))
aZ:
	if cK != 0 {
		D = 33739456
		goto b
	}
	if base.B2i32(G|o|(4611123068473966592|bC) == 0) == 0 {
		goto a0
	}
	D = 33739464
b:
	eD = *(*int64)(unsafe.Add(a, uint32(D)))
	if eD&4294967296 == 0 {
		goto a1
	}
	au = base.I32_wrap_i64(eD)
a2:
	cP = b + 384
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	fX = base.B2i32(-1 < au)
	if -1 < au {
		goto a3
	}
	eE = o
a4:
	gR = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if -1 < au {
		goto a5
	}
	eF = g
a6:
	fY = m.G0
	cQ = 16
	aa = fY - cQ
	m.G0 = aa
	Fn2135(m, aa, o, g, eE, eF)
	a = m.M
	gS = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	gT = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(cP))) = gT
	*(*int64)(unsafe.Add(a, uint32(cP)+8)) = gS
	m.G0 = aa + cQ
	cR = cH << 1
	cS = cR | fX
	eG = eB + -1
	eH = *(*int64)(unsafe.Add(a, uint32(b)+392))
	eI = *(*int64)(unsafe.Add(a, uint32(b)+384))
	if -1 < cR {
		cH = cS
		o = eI
		g = eH
		eB = eG
		goto aX
	}
	bl = cS
	y = eI
	p = eH
	bD = eG
aW:
	eJ = bD + base.I64_extend_i32_u(32-l3)
	cT = base.I32_wrap_i64(eJ)
	cU = 0
	if cU < cT {
		goto a7
	}
	cV = cU
a8:
	if eJ < base.I64_extend_i32_u(l2) {
		goto a9
	}
	av = l2
ba:
	if uint32(av) < 113 {
		goto bb
	}
	cW = b + 368
	fZ = m.G0
	ab = fZ - 16
	m.G0 = ab
	if l4 != 0 {
		goto bc
	}
	eK = 0
	eN = eK
	eO = eK
bd:
	*(*int64)(unsafe.Add(a, uint32(cW))) = eN
	*(*int64)(unsafe.Add(a, uint32(cW)+8)) = eO
	m.G0 = ab + 16
	eP = 0
	gW = *(*int64)(unsafe.Add(a, uint32(b)+376))
	gX = *(*int64)(unsafe.Add(a, uint32(b)+368))
	bE = eP
	bF = gW
	bG = gX
	bH = eP
be:
	dc = b + 320
	e = 0
	bI = p & 9223372036854775807
	eY = 9223090561878065152
	if bI == eY {
		goto bf
	}
	dd = base.B2i32(uint64(eY) < uint64(bI))
bg:
	if dd != 0 {
		E = 33739456
		goto c
	}
	if base.B2i32(e|y|(0|bI) == 0) == 0 {
		goto bh
	}
	E = 33739464
c:
	eZ = *(*int64)(unsafe.Add(a, uint32(E)))
	if eZ&4294967296 == 0 {
		goto bi
	}
	di = base.I32_wrap_i64(eZ)
bj:
	bm = base.B2i32(bl&1 == 0) & (base.B2i32(uint32(av) < 32) & base.B2i32(di != 0))
	bn = bl | bm
	f2 = m.G0
	af = f2 - 16
	m.G0 = af
	if bn != 0 {
		goto bk
	}
	e0 = 0
	e1 = e0
	e2 = e0
bl:
	*(*int64)(unsafe.Add(a, uint32(dc))) = e1
	*(*int64)(unsafe.Add(a, uint32(dc)+8)) = e2
	m.G0 = af + 16
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	Fn2133(m, b+304, bG, bF, g7, g8)
	a = m.M
	dk = b + 272
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	ha = *(*int64)(unsafe.Add(a, uint32(b)+312))
	f3 = m.G0
	dl = 16
	ag = f3 - dl
	m.G0 = ag
	Fn2135(m, ag, g9, ha, bE, bH)
	a = m.M
	hb = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	hc = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(dk))) = hc
	*(*int64)(unsafe.Add(a, uint32(dk)+8)) = hb
	m.G0 = ag + dl
	if bm != 0 {
		goto bm
	}
	e3 = y
bn:
	if bm != 0 {
		goto bo
	}
	e4 = p
bp:
	Fn2133(m, b+288, bG, bF, e3, e4)
	a = m.M
	dm = b + 256
	hd = *(*int64)(unsafe.Add(a, uint32(b)+288))
	he = *(*int64)(unsafe.Add(a, uint32(b)+296))
	hf = *(*int64)(unsafe.Add(a, uint32(b)+272))
	hg = *(*int64)(unsafe.Add(a, uint32(b)+280))
	f4 = m.G0
	dn = 16
	ah = f4 - dn
	m.G0 = ah
	Fn2135(m, ah, hd, he, hf, hg)
	a = m.M
	hh = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	hi = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(dm))) = hi
	*(*int64)(unsafe.Add(a, uint32(dm)+8)) = hh
	m.G0 = ah + dn
	do = b + 240
	hj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	hk = *(*int64)(unsafe.Add(a, uint32(b)+264))
	f5 = m.G0
	dp = 16
	ai = f5 - dp
	m.G0 = ai
	Fn2135(m, ai, hj, hk, bE, bH^int64(-9223372036854775807-1))
	a = m.M
	hl = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	hm = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(do))) = hm
	*(*int64)(unsafe.Add(a, uint32(do)+8)) = hl
	m.G0 = ai + dp
	w = *(*int64)(unsafe.Add(a, uint32(b)+240))
	k = *(*int64)(unsafe.Add(a, uint32(b)+248))
	f = 0
	bJ = k & 9223372036854775807
	e5 = 9223090561878065152
	if bJ == e5 {
		goto bq
	}
	dq = base.B2i32(uint64(e5) < uint64(bJ))
br:
	if dq != 0 {
		F = 33739456
		goto d
	}
	if base.B2i32(f|w|(0|bJ) == 0) == 0 {
		goto bs
	}
	F = 33739464
d:
	e6 = *(*int64)(unsafe.Add(a, uint32(F)))
	if e6&4294967296 == 0 {
		goto bt
	}
	dv = base.I32_wrap_i64(e6)
bu:
	if dv != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = 68
bv:
	dw = b + 224
	j = base.I32_wrap_i64(bD)
	f6 = m.G0
	c = f6 - 80
	m.G0 = c
	if j < 16384 {
		goto bw
	}
	Fn2133(m, c+32, w, k, 0, 9222809086901354496)
	a = m.M
	e7 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	e8 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if 32767 <= uint32(j) {
		goto bx
	}
	ap = e8
	aq = e7
	aj = j + -16383
f:
	Fn2133(m, c, ap, aq, 0, base.I64_extend_i32_u(aj+16383)<<48)
	a = m.M
	hr = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(dw)+8)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(dw))) = hs
	m.G0 = c + 80
	ht = *(*int64)(unsafe.Add(a, uint32(b)+232))
	hu = *(*int64)(unsafe.Add(a, uint32(b)+224))
	H = hu
	I = ht
	goto a
aQ:
	et = ax
	goto aR
aT:
	cD = 31
	cE = l4 >> (uint(cD) % 32)
	cF = l4 ^ cE - cE
	ev = 0
	cG = base.I32_clz(cF) ^ cD
	Fn2150(m, Y, base.I64_extend_i32_u(cF), ev, 112-cG)
	a = m.M
	gG = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if l4 < 0 {
		goto by
	}
	ew = ev
bz:
	gH = *(*int64)(unsafe.Add(a, uint32(Y)))
	ex = gH
	ey = base.I64_extend_i32_u(cG)<<48 + (gG ^ 281474976710656) + 4611404543450677248 | ew
	goto aU
by:
	ew = int64(-9223372036854775807 - 1)
	goto bz
aV:
	*(*int32)(unsafe.Add(a, _consts[93])) = 68
	dB = b + 208
	f7 = m.G0
	ak = f7 - 16
	m.G0 = ak
	if l4 != 0 {
		goto bA
	}
	fb = 0
	fe = fb
	ff = fb
bB:
	*(*int64)(unsafe.Add(a, uint32(dB))) = fe
	*(*int64)(unsafe.Add(a, uint32(dB)+8)) = ff
	m.G0 = ak + 16
	hx = *(*int64)(unsafe.Add(a, uint32(b)+208))
	hy = *(*int64)(unsafe.Add(a, uint32(b)+216))
	fg = 0
	fh = 281474976710656
	Fn2133(m, b+192, hx, hy, fg, fh)
	a = m.M
	hz = *(*int64)(unsafe.Add(a, uint32(b)+192))
	hA = *(*int64)(unsafe.Add(a, uint32(b)+200))
	Fn2133(m, b+176, hz, hA, fg, fh)
	a = m.M
	hB = *(*int64)(unsafe.Add(a, uint32(b)+184))
	hC = *(*int64)(unsafe.Add(a, uint32(b)+176))
	H = hC
	I = hB
	goto a
aY:
	cK = base.B2i32(o != G)
	goto aZ
a0:
	if A&g < 0 {
		goto bC
	}
	if g == A {
		goto bD
	}
	cL = base.B2i32(g < A)
bE:
	if cL == 0 {
		goto bF
	}
	D = 33739472
	goto b
bG:
	if o^G|(g^A) == 0 {
		goto bH
	}
	cO = 33739480
bI:
	D = cO
	goto b
bF:
	if o^G|(g^A) == 0 {
		goto bJ
	}
	cN = 33739480
bK:
	D = cN
	goto b
bC:
	if g == A {
		goto bL
	}
	cM = base.B2i32(A < g)
bM:
	if cM == 0 {
		goto bG
	}
	D = 33739472
	goto b
bD:
	cL = base.B2i32(uint64(o) < uint64(G))
	goto bE
bL:
	cM = base.B2i32(uint64(G) < uint64(o))
	goto bM
bJ:
	cN = 33739464
	goto bK
bH:
	cO = 33739464
	goto bI
a1:
	au = -1
	goto a2
a3:
	eE = gQ
	goto a4
a5:
	eF = gR
	goto a6
bb:
	c1 = b + 352
	bK = float64(1)
	i = 144 - av
	if i < 1024 {
		goto bN
	}
	fi = base.F64_mul(bK, float64(8.98846567431158e+307))
	if 2047 <= uint32(i) {
		goto bO
	}
	ar = fi
	ac = i + -1023
g:
	f0 = m.G0
	ad = f0 - 16
	m.G0 = ad
	eQ = base.I64_reinterpret_f64(base.F64_mul(ar, base.F64_reinterpret_i64(base.I64_extend_i32_u(ac+1023)<<52)))
	v = eQ & 9223372036854775807
	if 9214364837600034815 < uint64(v+-4503599627370496) {
		goto bP
	}
	aD = int64(uint64(v)>>4) + 4323455642275676160
	aE = v << 60
k:
	*(*int64)(unsafe.Add(a, uint32(c1))) = aE
	*(*int64)(unsafe.Add(a, uint32(c1)+8)) = aD | eQ&int64(-9223372036854775807-1)
	m.G0 = ad + 16
	c7 = b + 336
	f1 = m.G0
	ae = f1 - 16
	m.G0 = ae
	if l4 != 0 {
		goto bQ
	}
	eS = 0
	eV = eS
	eW = eS
bR:
	*(*int64)(unsafe.Add(a, uint32(c7))) = eV
	*(*int64)(unsafe.Add(a, uint32(c7)+8)) = eW
	m.G0 = ae + 16
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	eX = *(*int64)(unsafe.Add(a, uint32(b)+344))
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	bE = g4
	bF = eX
	bG = g3
	bH = g2&9223372036854775807 | eX&int64(-9223372036854775807-1)
	goto be
a7:
	cV = cT
	goto a8
a9:
	av = cV
	goto ba
bc:
	cX = 31
	cY = l4 >> (uint(cX) % 32)
	cZ = l4 ^ cY - cY
	eL = 0
	c0 = base.I32_clz(cZ) ^ cX
	Fn2150(m, ab, base.I64_extend_i32_u(cZ), eL, 112-c0)
	a = m.M
	gU = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	if l4 < 0 {
		goto bS
	}
	eM = eL
bT:
	gV = *(*int64)(unsafe.Add(a, uint32(ab)))
	eN = gV
	eO = base.I64_extend_i32_u(c0)<<48 + (gU ^ 281474976710656) + 4611404543450677248 | eM
	goto bd
bS:
	eM = int64(-9223372036854775807 - 1)
	goto bT
bN:
	if -1023 < i {
		ar = bK
		ac = i
		goto g
	}
	fj = base.F64_mul(bK, float64(2.004168360008973e-292))
	if uint32(i) <= 4294965304 {
		goto bU
	}
	ar = fj
	ac = i + 969
	goto g
bO:
	c2 = 3069
	if uint32(i) < uint32(c2) {
		goto bV
	}
	c3 = c2
bW:
	ar = base.F64_mul(fi, float64(8.98846567431158e+307))
	ac = c3 + -2046
	goto g
bV:
	c3 = i
	goto bW
bU:
	c4 = -2960
	if uint32(c4) < uint32(i) {
		goto bX
	}
	c5 = c4
bY:
	ar = base.F64_mul(fj, float64(2.004168360008973e-292))
	ac = c5 + 1938
	goto g
bX:
	c5 = i
	goto bY
bP:
	if !(uint64(v) < 9218868437227405312) {
		aD = int64(uint64(v)>>4) | 9223090561878065152
		aE = v << 60
		goto k
	}
	if base.B2i32(v == 0) != 0 {
		eR = 0
		aD = eR
		aE = eR
		goto k
	}
	c6 = base.I32_wrap_i64(base.I64_clz(v))
	Fn2150(m, ad, v, 0, c6+49)
	a = m.M
	gY = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	gZ = *(*int64)(unsafe.Add(a, uint32(ad)))
	aD = base.I64_extend_i32_u(15361-(c6+117)&127)<<48 | (gY ^ 281474976710656)
	aE = gZ
	goto k
bQ:
	c8 = 31
	c9 = l4 >> (uint(c8) % 32)
	da = l4 ^ c9 - c9
	eT = 0
	db = base.I32_clz(da) ^ c8
	Fn2150(m, ae, base.I64_extend_i32_u(da), eT, 112-db)
	a = m.M
	g0 = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	if l4 < 0 {
		goto bZ
	}
	eU = eT
b0:
	g1 = *(*int64)(unsafe.Add(a, uint32(ae)))
	eV = g1
	eW = base.I64_extend_i32_u(db)<<48 + (g0 ^ 281474976710656) + 4611404543450677248 | eU
	goto bR
bZ:
	eU = int64(-9223372036854775807 - 1)
	goto b0
bf:
	dd = base.B2i32(y != e)
	goto bg
bh:
	if e&p < 0 {
		goto b1
	}
	if p == e {
		goto b2
	}
	de = base.B2i32(p < e)
b3:
	if de == 0 {
		goto b4
	}
	E = 33739472
	goto c
b5:
	if y^e|(p^e) == 0 {
		goto b6
	}
	dh = 33739480
b7:
	E = dh
	goto c
b4:
	if y^e|(p^e) == 0 {
		goto b8
	}
	dg = 33739480
b9:
	E = dg
	goto c
b1:
	if p == e {
		goto ca
	}
	df = base.B2i32(e < p)
cb:
	if df == 0 {
		goto b5
	}
	E = 33739472
	goto c
b2:
	de = base.B2i32(uint64(y) < uint64(e))
	goto b3
ca:
	df = base.B2i32(uint64(e) < uint64(y))
	goto cb
b8:
	dg = 33739464
	goto b9
b6:
	dh = 33739464
	goto b7
bi:
	di = 1
	goto bj
bk:
	dj = base.I32_clz(bn) ^ 31
	Fn2150(m, af, base.I64_extend_i32_u(bn), 0, 112-dj)
	a = m.M
	g5 = *(*int64)(unsafe.Add(a, uint32(af)+8))
	g6 = *(*int64)(unsafe.Add(a, uint32(af)))
	e1 = g6
	e2 = base.I64_extend_i32_u(dj)<<48 + (g5 ^ 281474976710656) + 4611404543450677248
	goto bl
bm:
	e3 = 0
	goto bn
bo:
	e4 = 0
	goto bp
bq:
	dq = base.B2i32(w != f)
	goto br
bs:
	if f&k < 0 {
		goto cc
	}
	if k == f {
		goto cd
	}
	dr = base.B2i32(k < f)
ce:
	if dr == 0 {
		goto cf
	}
	F = 33739472
	goto d
cg:
	if w^f|(k^f) == 0 {
		goto ch
	}
	du = 33739480
ci:
	F = du
	goto d
cf:
	if w^f|(k^f) == 0 {
		goto cj
	}
	dt = 33739480
ck:
	F = dt
	goto d
cc:
	if k == f {
		goto cl
	}
	ds = base.B2i32(f < k)
cm:
	if ds == 0 {
		goto cg
	}
	F = 33739472
	goto d
cd:
	dr = base.B2i32(uint64(w) < uint64(f))
	goto ce
cl:
	ds = base.B2i32(uint64(f) < uint64(w))
	goto cm
cj:
	dt = 33739464
	goto ck
ch:
	du = 33739464
	goto ci
bt:
	dv = 1
	goto bu
bw:
	if -16383 < j {
		ap = w
		aq = k
		aj = j
		goto f
	}
	Fn2133(m, c+64, w, k, 0, 32088147345014784)
	a = m.M
	e9 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	fa = *(*int64)(unsafe.Add(a, uint32(c)+64))
	if uint32(j) <= 4294934644 {
		goto cn
	}
	ap = fa
	aq = e9
	aj = j + 16269
	goto f
bx:
	Fn2133(m, c+16, e8, e7, 0, 9222809086901354496)
	a = m.M
	dx = 49149
	if uint32(j) < uint32(dx) {
		goto co
	}
	dy = dx
cp:
	hn = *(*int64)(unsafe.Add(a, uint32(c)+24))
	ho = *(*int64)(unsafe.Add(a, uint32(c)+16))
	ap = ho
	aq = hn
	aj = dy + -32766
	goto f
co:
	dy = j
	goto cp
cn:
	Fn2133(m, c+48, fa, e9, 0, 32088147345014784)
	a = m.M
	dz = -48920
	if uint32(dz) < uint32(j) {
		goto cq
	}
	dA = dz
cr:
	hp = *(*int64)(unsafe.Add(a, uint32(c)+56))
	hq = *(*int64)(unsafe.Add(a, uint32(c)+48))
	ap = hq
	aq = hp
	aj = dA + 32538
	goto f
cq:
	dA = j
	goto cr
bA:
	dC = 31
	dD = l4 >> (uint(dC) % 32)
	dE = l4 ^ dD - dD
	fc = 0
	dF = base.I32_clz(dE) ^ dC
	Fn2150(m, ak, base.I64_extend_i32_u(dE), fc, 112-dF)
	a = m.M
	hv = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	if l4 < 0 {
		goto cs
	}
	fd = fc
ct:
	hw = *(*int64)(unsafe.Add(a, uint32(ak)))
	fe = hw
	ff = base.I64_extend_i32_u(dF)<<48 + (hv ^ 281474976710656) + 4611404543450677248 | fd
	goto bB
cs:
	fd = int64(-9223372036854775807 - 1)
	goto ct
}
func Fn1296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, K, L, s, l, N, O, P, g, Q, R, S, T, t, u int32
	var U, V, W, X, Y, Z, aa, v, w, ab, ac, ad, h, ae, af, ag int32
	var i, ah, ai, n, aj, ak, al, j, am, an, ao, ap, x, y, aq, ar int32
	var as, k, at, au, av, aw int32
	var c, ax, ay, z, az, aA, o, aB, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, d, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, e, bd int64
	var be, bf, bg, bh, bi, bj, bk, bl, bm, A, bn, bo, p, bp, bq, br int64
	var bs, bt, bu, bv, bw, bx, by, f, bz, bA, bB, bC, bD, bE, bF, bG int64
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var B, C, D, E, q, bX, bY, F, G, H, I, r, bZ float64
	_, _, _ = af, ai, au
	J = m.G0
	b = J - 2864
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+784)) < 131073 {
		goto f
	}
	Fn465(m, b+784)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch s + -12 {
	case 0:
		goto k
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto l
	case 19:
		goto m
	default:
	}
	if s == 81 {
		goto n
	}
l:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a2
	Fn2092(m, b+752, b+144, 6288, 1271520)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a4
	Y = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if Y == 6 {
		goto o
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	Fn1297(m, b+704, b+128, b+112, b+96, b+80)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
p:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
b:
	m.G0 = b + 2864
	return
a:
	return
g:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bW
	goto b
c:
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bU
	Fn746(m, b+768, b+192, b+176, b+160)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto g
n:
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bm
	Fn572(m, b+688, b+672)
	a = m.M
	A = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(A+-1) {
		goto q
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+688))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto h
	}
i:
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bM
	Fn732(m, b+768, b+480, b+464, b+448)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
r:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bO
	goto b
s:
	ag = m.G0
	i = ag - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(i))) = 33561770
	ah = *(*int32)(unsafe.Add(a, _consts[87]))
	ai = Fn1957(m, ah, 33561788, i)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ad = m.G0
	h = ad - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(h))) = 33561770
	ae = *(*int32)(unsafe.Add(a, _consts[87]))
	af = Fn1957(m, ae, 33561788, h)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aY
	Fn756(m, l0, b+432, b+416, b+400)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
k:
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ay
	Fn572(m, b+720, b+384)
	a = m.M
	z = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(z+-1) {
		goto u
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+720))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) != 1 {
		goto c
	}
v:
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aC
	Fn2092(m, b+736, b+352, 6288, 1271376)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if R == 6 {
		goto w
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aK
	Fn1297(m, b+704, b+336, b+320, b+304, b+288)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
x:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aS
	goto g
u:
	if z == 0 {
		goto c
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aA
	l = b + 368
	o = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if o != 1 {
		goto y
	}
	D = *(*float64)(unsafe.Add(a, uint32(l)))
	E = float64(0)
	g = base.F64_gt(D, E) | base.F64_lt(D, E)
d:
	if g == 0 {
		goto c
	}
	goto v
y:
	q = *(*float64)(unsafe.Add(a, uint32(l)))
	if o&-129 == 67 {
		N = 0
		O = *(*int32)(unsafe.Add(a, _consts[0]))
		P = *(*int32)(unsafe.Add(a, uint32(O+base.I32_trunc_sat_f64_u(q))))
		g = base.B2i32(P != N)
		goto d
	}
	if o == 4 {
		g = base.F64_ne(q, float64(0))
		goto d
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(q) != 0)
	goto d
w:
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	bX = *(*float64)(unsafe.Add(a, uint32(b)+736))
	t = base.I32_trunc_sat_f64_u(bX)
	u = *(*int32)(unsafe.Add(a, uint32(T+t)))
	if 1422 <= uint32(u) {
		goto t
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = d
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	U = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[94])))
	m.T0[U].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+704, base.I64_extend_i32_u(t)|8589934592, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto x
o:
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = *(*float64)(unsafe.Add(a, uint32(b)+752))
	v = base.I32_trunc_sat_f64_u(bY)
	w = *(*int32)(unsafe.Add(a, uint32(aa+v)))
	if 1422 <= uint32(w) {
		goto s
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = e
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	ab = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[94])))
	m.T0[ab].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+704, base.I64_extend_i32_u(v)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto p
h:
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bq
	Fn2092(m, b+736, b+640, 6288, 1271448)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if an == 6 {
		goto z
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = by
	Fn1297(m, b+704, b+624, b+608, b+592, b+576)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
j:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bG
	goto r
q:
	if A == 0 {
		goto i
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bo
	n = b + 656
	p = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if p != 1 {
		goto A
	}
	H = *(*float64)(unsafe.Add(a, uint32(n)))
	I = float64(0)
	j = base.F64_gt(H, I) | base.F64_lt(H, I)
e:
	if j == 0 {
		goto i
	}
	goto h
A:
	r = *(*float64)(unsafe.Add(a, uint32(n)))
	if p&-129 == 67 {
		aj = 0
		ak = *(*int32)(unsafe.Add(a, _consts[0]))
		al = *(*int32)(unsafe.Add(a, uint32(ak+base.I32_trunc_sat_f64_u(r))))
		j = base.B2i32(al != aj)
		goto e
	}
	if p == 4 {
		j = base.F64_ne(r, float64(0))
		goto e
	}
	j = base.B2i32(base.I32_trunc_sat_f64_u(r) != 0)
	goto e
B:
	as = m.G0
	k = as - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(k))) = 33561770
	at = *(*int32)(unsafe.Add(a, _consts[87]))
	au = Fn1957(m, at, 33561788, k)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+736))
	x = base.I32_trunc_sat_f64_u(bZ)
	y = *(*int32)(unsafe.Add(a, uint32(ap+x)))
	if 1422 <= uint32(y) {
		goto B
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = f
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
	aq = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[94])))
	m.T0[aq].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+704, base.I64_extend_i32_u(x)|8589934592, b+560, b+544, b+528, b+512, b+496)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto j
	goto j
}
