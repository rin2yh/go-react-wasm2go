package p59

import (
	base "github.com/rin2yh/goreact/internal/enginedev/base"
	_ "github.com/rin2yh/goreact/internal/enginedev/p58"
	"math"
	"unsafe"
)

func Fn227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bl, b, bm, bn, bo, c, v, bp, w, bq, br, bs, bt, bu, bv, bw int32
	var U, V, bx, by, W, X, Y, Z, aa, bz, ab, ac, bA, ad, ae, af int32
	var bB, ag, ah, p, ai, x, aj, ak, al, bC, bD, am, bE, bF, q, an int32
	var bG, bH, bI, bJ, r, ao, bK, s, bL, bM, ap, aq, ar, bN, bO, bP int32
	var bQ, as, bR, bS, bT, bU int32
	var d, bV, bW, bX, bY, at, au, bZ, b0, av, b1, b2, y, aw, b3, b4 int64
	var ax, ay, b5, b6, az, aA, b7, b8, b9, aB, t, ca, cb, cc, cd, ce int64
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, aC, cp, cq, aD, aE, cr int64
	var cs, aF, aG, ct, cu, cv, cw, aH, cx, aI, cy, cz, cA, cB, cC, cD int64
	var cE, cF, cG, cH, cI, cJ, z, cK, cL, cM, cN, cO, cP, cQ, cR, cS int64
	var cT, cU, cV, cW, cX, cY, cZ, c0, A, c1, c2, aJ, c3, c4, aK, aL int64
	var c5, c6, c7, c8, c9, da, B, aM, aN int64
	var C, aO, D, aP, u, aQ, g, aR, aS, aT, E, db, dc, h, aU, F float64
	var aV, dd, k, aW, G, aX, i, aY, H, aZ, de, j, a0, I, a1, l float64
	var a2, J, a3, n, a4, K, a5, f, a6, L, a7, a8, N, a9, ba, df float64
	var bb, bc, dg, dh, O, bd, di, P, be, Q, R, o, bf, S, bg, T float64
	var bh, bi, bj, dj, e, dk, bk float64
	bl = m.G0
	b = bl - 2832
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bm-(b+736)) < 131073 {
		goto l
	}
	Fn1428(m, b+736)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
l:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	bo = *(*int32)(unsafe.Add(a, _consts[1]))
	c = bo + l1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))))
	C = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = base.I64_extend_i32_u(v) & 255
	if 1 < uint32((v+-1)&255) {
		goto s
	}
	aO = float64(0)
	if base.F64_gt(C, aO)|base.F64_lt(C, aO) != 1 {
		goto g
	}
d:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	m.G0 = b + 2832
	return
a:
	return
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
	D = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = base.I64_extend_i32_u(w) & 255
	if 1 < uint32((w+-1)&255) {
		goto t
	}
	aP = float64(0)
	if base.F64_gt(D, aP)|base.F64_lt(D, aP) == 1 {
		goto m
	}
	goto d
s:
	if v&255 == 0 {
		goto g
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bW
	bp = Fn3682(m, b+560)
	a = m.M
	if bp != 0 {
		goto d
	}
	goto g
m:
	u = base.F64_convert_i32_u(l1)
	br = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(br)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = 4607182418800017408
u:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = u
	at = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = at
	aQ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = aQ
	if at != 7 {
		goto v
	}
	if base.I32_trunc_sat_f64_u(aQ) == 0 {
		goto w
	}
v:
	g = float64(0)
n:
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(au+-1) {
		goto x
	}
	aR = *(*float64)(unsafe.Add(a, uint32(l3)))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) != 1 {
		goto h
	}
	e = g
b:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b))) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = da
	Fn3808(m, b+2816, b, 5336, 1189736)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = B
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = B
	dk = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.I32_wrap_i64(B) != 7 {
		g = e
		goto n
	}
	if base.I32_trunc_sat_f64_u(dk) != 0 {
		g = e
		goto n
	}
	bk = float64(0)
	if base.F64_gt(e, bk)|base.F64_lt(e, bk) != 0 {
		goto u
	}
w:
	bU = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(bU)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = 0
	goto d
t:
	if w&255 == 0 {
		goto d
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bY
	bq = Fn3682(m, b+544)
	a = m.M
	if bq == 0 {
		goto d
	}
	goto m
h:
	aT = *(*float64)(unsafe.Add(a, uint32(l2)))
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if av != 1 {
		goto y
	}
	if base.F64_eq(aT, float64(0)) != 0 {
		goto z
	}
y:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b2
	Fn3808(m, b+720, b+240, 140600, 1186280)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+720))
	y = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if y != 1 {
		goto o
	}
	if base.F64_ne(E, float64(0)) != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aw
	e = g
	goto b
x:
	if au == 0 {
		goto h
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b0
	bs = Fn3682(m, b+528)
	a = m.M
	if bs != 0 {
		e = g
		goto b
	}
	goto h
c:
	e = float64(1)
	goto b
z:
	aH = 37
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = u
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))))
	dh = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = u
	O = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = base.I64_extend_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = O
	bd = *(*float64)(unsafe.Add(a, uint32(b)+704))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if aI != 1 {
		goto A
	}
	if q != 1 {
		goto e
	}
	if base.F64_ne(bd, O) != 0 {
		goto e
	}
p:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cD
B:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cH
	Fn3808(m, b+2816, b+480, 147456, 1189592)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 2
	bI = *(*int32)(unsafe.Add(a, uint32(b)+2824))
	di = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	P = base.F64_convert_i32_u(base.B2i32(bI != 7) | base.B2i32(base.I32_trunc_sat_f64_u(di) != 0))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = P
	be = float64(0)
	if base.F64_gt(P, be)|base.F64_lt(P, be) != 0 {
		goto C
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cJ
	Fn3808(m, b+2816, b+464, 147480, 1189664)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	R = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	z = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = base.I64_extend_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = R
	if z != 1 {
		goto D
	}
	s = base.B2i32(r != 1) | base.F64_ne(Q, R)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(s)
C:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cT
	Fn1216(m, b+688, l1, b+416, b+400, b+384)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if cU == 1 {
		ap = b + 688
		goto E
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cW
	Fn1524(m, b+2816, b+368)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ap = b + 2816
E:
	o = *(*float64)(unsafe.Add(a, uint32(ap)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto F
	}
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
G:
	if ar&3 == 0 {
		e = g
		goto b
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c0
	Fn224(m, b+2816, b+352, b+336)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	A = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = T
	if 1 < uint64(A+-1) {
		goto H
	}
	bh = float64(0)
	if base.F64_gt(T, bh)|base.F64_lt(T, bh) != 1 {
		goto j
	}
	e = g
	goto b
o:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b4
	Fn3808(m, b+2816, b+224, 147280, 1186352)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ax
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b6
	Fn3808(m, b+2816, b+208, 147304, 1186424)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = az
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1088)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b7
	db = *(*float64)(unsafe.Add(a, uint32(c)+1080))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = db
	if av == 1 {
		h = aT
		goto I
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b9
	Fn1524(m, b+2816, b+192)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	dc = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	h = dc
I:
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto J
	}
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
K:
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_s(V | 42)
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aB
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = t
	ca = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	cc = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cc
	Fn2465(m, b+608, b+176, b+160, b+144)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if cd == 1 {
		W = b + 608
		goto L
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cf
	Fn1524(m, b+2816, b+128)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	W = b + 2816
L:
	dd = *(*float64)(unsafe.Add(a, uint32(W)))
	k = base.F64_add(base.F64_sub(float64(31), dd), float64(1))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto M
	}
	Y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
N:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	i = base.F64_add(base.F64_convert_i32_s(int32(1)<<(uint(Y)%32)), float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = E
	cg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ch
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto O
	}
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
P:
	if y == 1 {
		j = E
		goto Q
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cj
	Fn1524(m, b+2816, b+112)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	de = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	j = de
Q:
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto R
	}
	ac = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
S:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if ck == 1 {
		ad = b + 640
		goto T
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cm
	Fn1524(m, b+2800, b+96)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ad = b + 2800
T:
	l = *(*float64)(unsafe.Add(a, uint32(ad)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto U
	}
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
V:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = co
	Fn1524(m, b+2784, b+80)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto W
	}
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
X:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	p = ac & aa & (ah | (af ^ -1))
	f = base.F64_convert_i32_s(p)
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = f
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto Y
	}
	if p&201326741 != 0 {
		aj = p
		goto q
	}
	if p != 0 {
		ak = p
		goto r
	}
	ba = float64(0)
Z:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = ba
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aC
	cp = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cp
aa:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cq
	aD = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 2
	df = *(*float64)(unsafe.Add(a, uint32(b)+688))
	al = base.B2i32(aD != 1) | base.F64_ne(df, float64(0))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(al)
	if al != 1 {
		e = g
		goto b
	}
	Fn507(m, b+2816, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	if 1 < uint64(aE+-1) {
		goto ab
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) != 1 {
		goto k
	}
	goto c
J:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		U = 0
		goto ac
	}
	aU = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aU)), h)
	if base.F64_lt(F, float64(0)) != 0 {
		goto ad
	}
	aV = F
ae:
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aV))
ac:
	V = U
	goto K
ad:
	aV = base.F64_add(F, aU)
	goto ae
M:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		X = 0
		goto af
	}
	aW = float64(4.294967296e+09)
	G = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), aW)), k)
	if base.F64_lt(G, float64(0)) != 0 {
		goto ag
	}
	aX = G
ah:
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aX))
af:
	Y = X
	goto N
ag:
	aX = base.F64_add(G, aW)
	goto ah
O:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		Z = 0
		goto ai
	}
	aY = float64(4.294967296e+09)
	H = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aY)), i)
	if base.F64_lt(H, float64(0)) != 0 {
		goto aj
	}
	aZ = H
ak:
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aZ))
ai:
	aa = Z
	goto P
aj:
	aZ = base.F64_add(H, aY)
	goto ak
R:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		ab = 0
		goto al
	}
	a0 = float64(4.294967296e+09)
	I = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), a0)), j)
	if base.F64_lt(I, float64(0)) != 0 {
		goto am
	}
	a1 = I
an:
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a1))
al:
	ac = ab
	goto S
am:
	a1 = base.F64_add(I, a0)
	goto an
U:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		ae = 0
		goto ao
	}
	a2 = float64(4.294967296e+09)
	J = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), a2)), l)
	if base.F64_lt(J, float64(0)) != 0 {
		goto ap
	}
	a3 = J
aq:
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a3))
ao:
	af = ae
	goto V
ap:
	a3 = base.F64_add(J, a2)
	goto aq
W:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		ag = 0
		goto ar
	}
	a4 = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), a4)), n)
	if base.F64_lt(K, float64(0)) != 0 {
		goto as
	}
	a5 = K
at:
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a5))
ar:
	ah = ag
	goto X
as:
	a5 = base.F64_add(K, a4)
	goto at
r:
	ba = base.F64_convert_i32_s(ak | 2)
	goto Z
q:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(aj&201326740 | 1)
	goto aa
Y:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		ai = 0
		goto au
	}
	a6 = float64(4.294967296e+09)
	L = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), a6)), f)
	if base.F64_lt(L, float64(0)) != 0 {
		goto av
	}
	a7 = L
aw:
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a7))
au:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		x = 0
		goto ax
	}
	a8 = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), a8)), f)
	if base.F64_lt(N, float64(0)) != 0 {
		goto ay
	}
	a9 = N
az:
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a9))
ax:
	if ai&201326741 == 0 {
		ak = x
		goto r
	}
	aj = x
	goto q
av:
	a7 = base.F64_add(L, a6)
	goto aw
ay:
	a9 = base.F64_add(N, a8)
	goto az
k:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = uint8(am)
	dg = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = dg
	if uint32(am) < 3 {
		goto aA
	}
	Fn3725(m, l1)
	a = m.M
aA:
	bE = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = uint8(bE)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = 0
	aF = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = aF
	aG = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	ct = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cw
	Fn225(m, b+2784, l1, b+48, b+32, b+16)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto c
ab:
	if aE == 0 {
		goto k
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cs
	bD = Fn3682(m, b+64)
	a = m.M
	if bD != 0 {
		goto c
	}
	goto k
e:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = 0
	goto B
A:
	an = base.I32_wrap_i64(aI)
	if an&-129 != 67 {
		goto aB
	}
	if q&127 == 67 {
		goto aC
	}
aB:
	if an != q {
		goto e
	}
	if base.I32_trunc_sat_f64_u(bd) == base.I32_trunc_sat_f64_u(O) {
		goto p
	}
	goto e
aC:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cB
	bG = Fn3789(m, b+512, b+496)
	a = m.M
	if bG == 0 {
		goto e
	}
	goto p
D:
	ao = base.I32_wrap_i64(z)
	if ao&-129 != 67 {
		goto aD
	}
	if r&127 == 67 {
		cK = *(*int64)(unsafe.Add(a, uint32(b)+2808))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = cK
		cL = *(*int64)(unsafe.Add(a, uint32(b)+2800))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = cL
		cM = *(*int64)(unsafe.Add(a, uint32(b)+2816))
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = cM
		cN = *(*int64)(unsafe.Add(a, uint32(b)+2824))
		*(*int64)(unsafe.Add(a, uint32(b)+440)) = cN
		bK = Fn3789(m, b+448, b+432)
		a = m.M
		s = base.B2i32(bK == 0)
		goto i
	}
aD:
	if ao != r {
		s = 1
		goto i
	}
	s = base.B2i32(base.I32_trunc_sat_f64_u(Q) != base.I32_trunc_sat_f64_u(R))
	goto i
F:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		aq = 0
		goto aE
	}
	bf = float64(4.294967296e+09)
	S = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), bf)), o)
	if base.F64_lt(S, float64(0)) != 0 {
		goto aF
	}
	bg = S
aG:
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bg))
aE:
	ar = aq
	goto G
aF:
	bg = base.F64_add(S, bf)
	goto aG
j:
	Fn507(m, b+2816, l1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	if 1 < uint64(aJ+-1) {
		goto aH
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	bj = float64(0)
	if base.F64_gt(bi, bj)|base.F64_lt(bi, bj) != 1 {
		goto f
	}
	goto c
H:
	if A == 0 {
		goto j
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c2
	bO = Fn3682(m, b+320)
	a = m.M
	if bO != 0 {
		e = g
		goto b
	}
	goto j
f:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = uint8(as)
	dj = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = dj
	if uint32(as) < 3 {
		goto aI
	}
	Fn3725(m, l1)
	a = m.M
aI:
	bR = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = uint8(bR)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = 0
	aK = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = aK
	aL = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aL
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c8
	Fn225(m, b+2784, l1, b+288, b+272, b+256)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto c
aH:
	if aJ == 0 {
		goto f
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c4
	bQ = Fn3682(m, b+304)
	a = m.M
	if bQ != 0 {
		goto c
	}
	goto f
	goto f
}
func Fn285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bu, b, bv, bw, bx, by, bz, S, T, U, bA, V, W, X, bB, Y int32
	var Z, A, bC, w, aa, B, bD, bE, ab, ac, ad, bF, bG, ae, af, ag int32
	var y, ah, e, ai, C, bH, bI, bJ, aj, bK, bL, bM, bN, bO, ak, al int32
	var am, an, bP, ao, ap, aq, ar, bQ, as, f, D, E, bR, bS, bT, at int32
	var bU, bV, bW, au, av, aw, bX, ax, ay, az, bY, bZ, b0, b1, aA, aB int32
	var aC, b2, aD, aE, aF, b3, b4, b5, b6, aG, aH, aI, b7, aJ, aK, aL int32
	var aM, b8 int32
	var d, aN, aO, b9, ca, cb, cc, cd, g, ce, cf, aP, cg, ch, ci, cj int64
	var ck, aQ, aR, aS, z, aT, cl, cm, cn, co, cp, cq, cr, x, h, cs int64
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int64
	var cJ, aU, aV, cK, aW, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, i int64
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, aX, c6, c7, c8, c9 int64
	var da, db, dc, aY, aZ, dd, de, a0, df, dg, dh, di, dj, a1, dk, dl int64
	var dm, dn, do, a2, a3, dp, dq, dr, ds, dt, a4, du, dv, dw, a5 int64
	var j, a6, F, a7, k, a8, G, a9, l, dx, dy, c, ba, H, bb, n float64
	var bc, I, bd, dz, o, be, J, bf, p, bg, K, bh, dA, q, bi, L float64
	var bj, r, bk, N, bl, dB, s, bm, O, bn, t, bo, P, bp, u, bq float64
	var Q, br, v, bs, R, bt float64
	_ = bF
	bu = m.G0
	b = bu - 2960
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bv-(b+912)) < 131073 {
		goto h
	}
	Fn1428(m, b+912)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
h:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bx == 0 {
		goto q
	}
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aN
	aO = 4684696614168690688
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aO
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aN
	Fn1778(m, b+880, b+624, b+608, -30831259)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if cb == 1 {
		S = b + 880
		goto r
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cd
	Fn1524(m, b+752, b+592)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	S = b + 752
r:
	j = *(*float64)(unsafe.Add(a, uint32(S)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
t:
	g = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if g == 1 {
		V = l3
		goto u
	}
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cf
	Fn1524(m, b+736, b+576)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	V = b + 736
u:
	k = *(*float64)(unsafe.Add(a, uint32(V)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
w:
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(X | U)
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aP
	Fn1560(m, b+896, b+560, 158808, b+544, 1391768, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto i
	}
	A = base.I32_trunc_sat_f64_s(l)
x:
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ck
	Fn3808(m, b+752, b+528, 158832, 1391840)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aR
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(l2))) = aR
	if A == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = w + l1
	B = A
y:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_s(B)
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(aa)+1088)))
	dx = *(*float64)(unsafe.Add(a, uint32(aa)+1080))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = dx
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = z
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aT
	cl = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cm
	Fn2465(m, b+864, b+512, b+496, b+480)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if cn == 1 {
		ab = b + 864
		goto z
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cp
	Fn1524(m, b+752, b+464)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ab = b + 752
z:
	dy = *(*float64)(unsafe.Add(a, uint32(ab)))
	c = base.F64_sub(float64(31), dy)
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto A
	}
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
B:
	bF = base.B2i32(g == 1)
	if g == 1 {
		ae = l3
		goto C
	}
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cr
	Fn1524(m, b+752, b+448)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ae = b + 752
C:
	n = *(*float64)(unsafe.Add(a, uint32(ae)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto D
	}
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
E:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	y = base.I32_wrap_i64(x)
	if y != 72 {
		goto F
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto k
	}
	e = base.I32_trunc_sat_f64_u(c)
G:
	if 2147483646 < uint32(e) {
		goto l
	}
	if base.F64_ne(c, base.F64_convert_i32_u(e)) != 0 {
		goto l
	}
	dz = *(*float64)(unsafe.Add(a, uint32(l2)))
	ai = base.I32_trunc_sat_f64_u(dz)
	C = w + ai
	bH = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(bH) <= uint32(e) {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(bI) <= uint32(e) {
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	h = *(*int64)(unsafe.Add(a, uint32(w+bJ+e<<3)))
	if h == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(h) {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = h
e:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aV
	cK = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cK
	if base.I32_wrap_i64(aV) != 0 {
		goto I
	}
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(ai)
	aW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aW
	cL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cL
	Fn2158(m, b+752, b+336, e)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cN
I:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cP
f:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if cQ == 1 {
		ak = b + 880
		goto J
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cS
	Fn1524(m, b+752, b+320)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	ak = b + 752
J:
	o = *(*float64)(unsafe.Add(a, uint32(ak)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto K
	}
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
L:
	an = int32(1) << (uint(ad) % 32)
	if g == 1 {
		ao = l3
		goto M
	}
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cU
	Fn1524(m, b+736, b+304)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ao = b + 736
M:
	p = *(*float64)(unsafe.Add(a, uint32(ao)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto N
	}
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
O:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	ar = aq&am | ag&an
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_s(ar)
	if ar == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = c
	if y == 72 {
		goto P
	}
	if y != 0 {
		goto Q
	}
	Fn3696(m, 42, 84208)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
q:
	Fn3696(m, 42, 84208)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		T = 0
		goto R
	}
	a6 = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), a6)), j)
	if base.F64_lt(F, float64(0)) != 0 {
		goto S
	}
	a7 = F
T:
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a7))
R:
	U = T
	goto t
S:
	a7 = base.F64_add(F, a6)
	goto T
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		W = 0
		goto U
	}
	a8 = float64(4.294967296e+09)
	G = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), a8)), k)
	if base.F64_lt(G, float64(0)) != 0 {
		goto V
	}
	a9 = G
W:
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a9))
U:
	X = W
	goto w
V:
	a9 = base.F64_add(G, a8)
	goto W
i:
	if base.F64_lt(l, float64(0)) != 0 {
		goto X
	}
	Y = 2147483647
Y:
	if base.F64_ne(l, l) != 0 {
		goto Z
	}
	Z = Y
aa:
	A = Z
	goto x
X:
	Y = -2147483648
	goto Y
Z:
	Z = 0
	goto aa
j:
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 2960
	return
A:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		ac = 0
		goto ab
	}
	ba = float64(4.294967296e+09)
	H = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), ba)), c)
	if base.F64_lt(H, float64(0)) != 0 {
		goto ac
	}
	bb = H
ad:
	ac = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bb))
ab:
	ad = ac
	goto B
ac:
	bb = base.F64_add(H, ba)
	goto ad
D:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		af = 0
		goto ae
	}
	bc = float64(4.294967296e+09)
	I = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), bc)), n)
	if base.F64_lt(I, float64(0)) != 0 {
		goto af
	}
	bd = I
ag:
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bd))
ae:
	ag = af
	goto E
af:
	bd = base.F64_add(I, bc)
	goto ag
d:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aU
	goto e
F:
	if y&-129 != 67 {
		goto ah
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cB
	Fn1680(m, b+752, b+400, b+384)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cD
	goto f
k:
	if base.F64_gt(c, float64(0)) != 0 {
		goto ai
	}
	ah = 0
aj:
	e = ah
	goto G
ai:
	ah = -1
	goto aj
l:
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cv
	Fn2472(m, b+752, b+368, b+352)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cx
	goto f
H:
	if h&4398046511104 != 0 {
		aj = b + 752
		*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto e
ah:
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cH
	Fn2472(m, b+752, b+432, b+416)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cJ
	goto f
K:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		al = 0
		goto ak
	}
	be = float64(4.294967296e+09)
	J = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), be)), o)
	if base.F64_lt(J, float64(0)) != 0 {
		goto al
	}
	bf = J
am:
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bf))
ak:
	am = al
	goto L
al:
	bf = base.F64_add(J, be)
	goto am
N:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		ap = 0
		goto an
	}
	bg = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), bg)), p)
	if base.F64_lt(K, float64(0)) != 0 {
		goto ao
	}
	bh = K
ap:
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bh))
an:
	aq = ap
	goto O
ao:
	bh = base.F64_add(K, bg)
	goto ap
b:
	aM = B & int32(int64(an)^int64(int32(-1)))
	if aM != 0 {
		B = aM
		goto y
	}
	goto j
c:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a3
	dp = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dp
	if a3 == 1 {
		aG = b + 816
		goto aq
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dr
	Fn1524(m, b+752, b+160)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aG = b + 752
aq:
	u = *(*float64)(unsafe.Add(a, uint32(aG)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto ar
	}
	aI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
as:
	if g == 1 {
		aJ = l3
		goto at
	}
	ds = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dt
	Fn1524(m, b+736, b+144)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aJ = b + 736
at:
	v = *(*float64)(unsafe.Add(a, uint32(aJ)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto au
	}
	aL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
av:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(aL | aI)
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	du = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = du
	Fn3773(m, D, f, b+128)
	a = m.M
	dv = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dw
	goto b
g:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a2
	goto c
m:
	Fn3696(m, 42, 159744)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn3696(m, 42, 159744)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if x == 0 {
		goto m
	}
	if x != 7 {
		goto aw
	}
	dB = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(dB) == 0 {
		goto m
	}
aw:
	db = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dc
	Fn1540(m, b+752, b+112)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aZ
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	Fn1760(m, b+752, b+96, b+80)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a0
	df = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = df
	if a0 == 1 {
		aA = b + 816
		goto ax
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dh
	Fn1524(m, b+736, b+64)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aA = b + 736
ax:
	s = *(*float64)(unsafe.Add(a, uint32(aA)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto ay
	}
	aC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
az:
	if g == 1 {
		aD = l3
		goto aA
	}
	di = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dj
	Fn1524(m, b+640, b+48)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aD = b + 640
aA:
	t = *(*float64)(unsafe.Add(a, uint32(aD)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto aB
	}
	aF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
aC:
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_s(aF | aC)
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = do
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn1765(m, b+752, b+32, b+16, b)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto b
P:
	dA = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto o
	}
	f = base.I32_trunc_sat_f64_u(c)
aD:
	D = base.I32_trunc_sat_f64_u(dA)
	if 2147483646 < uint32(f) {
		goto p
	}
	if base.F64_ne(c, base.F64_convert_i32_u(f)) != 0 {
		goto p
	}
	E = w + D
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(bR) <= uint32(f) {
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(bS) <= uint32(f) {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i = *(*int64)(unsafe.Add(a, uint32(w+bT+f<<3)))
	if i == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(i) {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = i
	goto c
o:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aF
	}
	as = 0
aG:
	f = as
	goto aD
aF:
	as = -1
	goto aG
p:
	if x == 0 {
		goto n
	}
	if x != 7 {
		goto aH
	}
	if D == 0 {
		goto n
	}
aH:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cW
	Fn1540(m, b+816, b+288)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c0
	Fn1760(m, b+800, b+272, b+256)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if c1 == 1 {
		au = b + 800
		goto aI
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c3
	Fn1524(m, b+752, b+240)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	au = b + 752
aI:
	q = *(*float64)(unsafe.Add(a, uint32(au)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto aJ
	}
	aw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
aK:
	if g == 1 {
		ax = l3
		goto aL
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c5
	Fn1524(m, b+736, b+224)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ax = b + 736
aL:
	r = *(*float64)(unsafe.Add(a, uint32(ax)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto aM
	}
	az = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
aN:
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aX
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_s(az | aw)
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	Fn1765(m, b+832, b+208, b+192, b+176)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto b
aE:
	if i&4398046511104 != 0 {
		at = b + 752
		*(*int64)(unsafe.Add(a, uint32(at)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(at))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto c
aJ:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		av = 0
		goto aO
	}
	bi = float64(4.294967296e+09)
	L = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), bi)), q)
	if base.F64_lt(L, float64(0)) != 0 {
		goto aP
	}
	bj = L
aQ:
	av = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bj))
aO:
	aw = av
	goto aK
aP:
	bj = base.F64_add(L, bi)
	goto aQ
aM:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		ay = 0
		goto aR
	}
	bk = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), bk)), r)
	if base.F64_lt(N, float64(0)) != 0 {
		goto aS
	}
	bl = N
aT:
	ay = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bl))
aR:
	az = ay
	goto aN
aS:
	bl = base.F64_add(N, bk)
	goto aT
ay:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		aB = 0
		goto aU
	}
	bm = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), bm)), s)
	if base.F64_lt(O, float64(0)) != 0 {
		goto aV
	}
	bn = O
aW:
	aB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bn))
aU:
	aC = aB
	goto az
aV:
	bn = base.F64_add(O, bm)
	goto aW
aB:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		aE = 0
		goto aX
	}
	bo = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), bo)), t)
	if base.F64_lt(P, float64(0)) != 0 {
		goto aY
	}
	bp = P
aZ:
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bp))
aX:
	aF = aE
	goto aC
aY:
	bp = base.F64_add(P, bo)
	goto aZ
ar:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		aH = 0
		goto a0
	}
	bq = float64(4.294967296e+09)
	Q = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), bq)), u)
	if base.F64_lt(Q, float64(0)) != 0 {
		goto a1
	}
	br = Q
a2:
	aH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(br))
a0:
	aI = aH
	goto as
a1:
	br = base.F64_add(Q, bq)
	goto a2
au:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		aK = 0
		goto a3
	}
	bs = float64(4.294967296e+09)
	R = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), bs)), v)
	if base.F64_lt(R, float64(0)) != 0 {
		goto a4
	}
	bt = R
a5:
	aK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bt))
a3:
	aL = aK
	goto av
a4:
	bt = base.F64_add(R, bs)
	goto a5
}
func Fn363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var at, b, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, z int32
	var aH, aI, aJ, A, aK, B, aL, aM, aN, h, aO, aP, aQ, aR, aS, aT int32
	var aU, l, aV, aW, aX, aY, aZ, a0, C, a1, a2, a3, i, a4, a5, a6 int32
	var a7, a8, a9 int32
	var c, n, ba, bb, bc, bd, be, bf, o, bg, bh, bi, bj, D, bk, bl int64
	var bm, bn, p, bo, bp, bq, br, bs, bt, bu, q, bv, bw, bx, E, F int64
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, d, G, bK, bL int64
	var bM, H, bN, bO, bP, bQ, I, bR, bS, bT, r, bU, bV, bW, bX, bY int64
	var J, K, L, N, O, P, bZ, b0, b1, b2, Q, R, S, b3, b4, b5 int64
	var b6, b7, b8, b9, T, ca, cb, cc, cd, ce, cf, cg, ch, U, e, ci int64
	var cj, ck, cl, f, cm, cn, s, V, co, cp, cq, t, cr, cs, ct, cu int64
	var cv, u, v, W, X, cw, cx, cy, cz, cA, cB, Y, Z, aa, cC, cD int64
	var cE, ab int64
	var ac, ad, ae, cF, j, af, cG, cH, ag, ah, ai, aj, ak, w, al, am float64
	var cI, an, ao, cJ, x, cK, k, ap, g, aq, y, cL, ar, as, cM float64
	at = m.G0
	b = at - 3280
	m.G0 = b
	if 33030144 <= uint32(b+1216) {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(au-(b+1216)) < 131073 {
		goto k
	}
	Fn1428(m, b+1216)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
k:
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
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = n
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ba
	if 1 < uint64(n+-1) {
		goto s
	}
	ac = *(*float64)(unsafe.Add(a, uint32(l3)))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto l
	}
m:
	cF = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	j = cF
t:
	o = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = j
	if 1 < uint64(o+-1) {
		goto u
	}
	af = float64(0)
	if base.F64_gt(j, af)|base.F64_lt(j, af) == 1 {
		goto n
	}
c:
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bF
	Fn3808(m, b+1200, b+640, 220184, 1633544)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	if z != 33 {
		goto v
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bH
	Fn1897(m, b+1008, b+624)
	a = m.M
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bJ
	aH = Fn3788(m, b+608, 26696, 8)
	a = m.M
	w = base.F64_convert_i32_s(aH)
w:
	if base.F64_eq(w, float64(0)) != 0 {
		goto d
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[18]))
	A = Fn3676(m, aI, 6)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	B = A + aK
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(B))) = aJ + 209
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(A)
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bM
	Fn355(m, b+1184, b+592, l1, b+576, b+560, b+544)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if 1 < uint64(H+-1) {
		goto x
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) != 1 {
		goto e
	}
o:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bQ
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	h = aN + l1
	cI = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = cI
	I = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[20]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = I
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bT
	Fn2472(m, b+3264, b+512, b+496)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = r
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bU
	if 1 < uint64(r+-1) {
		goto y
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) != 1 {
		goto f
	}
d:
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b9
	Fn3808(m, b+3264, b+320, 219632, 1633760)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = T
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ca
	l = base.I32_wrap_i64(T)
	if l != 33 {
		goto z
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cc
	Fn1897(m, b+928, b+304)
	a = m.M
	cd = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ce
	aV = Fn3788(m, b+288, 26712, 6)
	a = m.M
	x = base.F64_convert_i32_s(aV)
A:
	if base.F64_eq(x, float64(0)) != 0 {
		k = x
		goto B
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cg
	Fn3808(m, b+3264, b+272, 219632, 1633832)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ch
	U = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = U
	cK = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	k = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(U) != 7) | base.B2i32(base.I32_trunc_sat_f64_u(cK) != 0))
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = k
	ap = float64(0)
	if base.F64_gt(k, ap)|base.F64_lt(k, ap) != 1 {
		goto g
	}
	if base.F64_ne(w, float64(0)) == 0 {
		aX = 0
		aY = *(*int32)(unsafe.Add(a, _consts[18]))
		aZ = Fn3676(m, aX, 6)
		a = m.M
		a0 = *(*int32)(unsafe.Add(a, _consts[1]))
		C = aZ + a0
		*(*int32)(unsafe.Add(a, uint32(C)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(C))) = aY + 209
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cl
	Fn355(m, b+3264, b+256, l1, b+240, b+224, b+208)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	f = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = g
	if 1 < uint64(f+-1) {
		goto C
	}
	aq = float64(0)
	if base.F64_gt(g, aq)|base.F64_lt(g, aq) != 1 {
		goto h
	}
	s = f
	y = g
p:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = s
	*(*float64)(unsafe.Add(a, uint32(l3))) = y
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	i = a3 + l1
	V = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[21]))))
	cL = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	co = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cq
	Fn2472(m, b+3264, b+176, b+160)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = t
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cr
	if 1 < uint64(t+-1) {
		goto D
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) != 1 {
		goto b
	}
g:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	m.G0 = b + 3280
	return
a:
	return
l:
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = be
	Fn3808(m, b+3264, b+832, 144336, 1633184)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bf
	ae = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = ae
	j = ae
	goto t
s:
	if n == 0 {
		goto m
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bc
	aw = Fn3682(m, b+848)
	a = m.M
	if aw == 0 {
		goto m
	}
	goto l
n:
	bi = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bi
	bj = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bj
	Fn3808(m, b+3264, b+800, 84800, 1633256)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = cG
	D = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = D
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bk
	Fn3808(m, b+3264, b+784, 84816, 1633328)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bl
	cH = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = cH
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bn
	Fn3808(m, b+1152, b+768, 85752, 1633400)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = p
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bo
	if 1 < uint64(p+-1) {
		goto E
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) != 1 {
		goto i
	}
q:
	q = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = q
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bv
	if 1 < uint64(q+-1) {
		goto F
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) != 1 {
		goto j
	}
r:
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = E
	F = 4686978925430046720
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = F
	by = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = E
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bD
	Fn2470(m, b+3264, b+704, b+688, b+672, b+656)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto c
u:
	if o == 0 {
		goto c
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bh
	ay = Fn3682(m, b+816)
	a = m.M
	if ay == 0 {
		goto c
	}
	goto n
i:
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bs
	Fn3808(m, b+1120, b+736, 368, 1633472)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bu
	goto q
E:
	if p == 0 {
		goto i
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bq
	aC = Fn3682(m, b+752)
	a = m.M
	if aC != 0 {
		goto q
	}
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = 4680935459767975936
	goto r
F:
	if q == 0 {
		goto j
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bx
	aE = Fn3682(m, b+720)
	a = m.M
	if aE != 0 {
		goto r
	}
	goto j
v:
	if z == 6 {
		goto G
	}
	ak = float64(0)
H:
	w = ak
	goto w
G:
	ak = float64(1)
	goto H
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = 4681094339198189568
	goto o
x:
	if H == 0 {
		goto e
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bO
	aM = Fn3682(m, b+528)
	a = m.M
	if aM != 0 {
		goto o
	}
	goto e
f:
	bX = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bX
	bY = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bY
	Fn3808(m, b+1136, b+464, 84800, 1633616)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = J
	Fn3808(m, b+1088, b+448, 84816, 1633688)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	L = 4686982223964930048
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = L
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = O
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b2
	Fn2470(m, b+3264, b+432, b+416, b+400, b+384)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = cJ
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[20]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = Q
	R = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = R
	S = 2
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Q
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = S
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b5
	Fn2467(m, b+3264, b+368, b+352, b+336)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = b7
	goto d
y:
	if r == 0 {
		goto f
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bW
	aP = Fn3682(m, b+480)
	a = m.M
	if aP != 0 {
		goto d
	}
	goto f
z:
	x = base.F64_convert_i32_u(base.B2i32(2 < uint32(l&-5)) & base.B2i32(l&-129 != 67))
	goto A
h:
	s = 195
	y = float64(92520)
	goto p
C:
	if f == 0 {
		goto h
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cn
	a2 = Fn3682(m, b+192)
	a = m.M
	if a2 != 0 {
		s = f
		y = g
		goto p
	}
	goto h
b:
	cu = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cu
	cv = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cv
	Fn3808(m, b+3264, b+128, 84800, 1633904)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	Fn3808(m, b+1072, b+112, 84816, 1633976)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = W
	X = 4686984697866092544
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cB
	Fn2470(m, b+3264, b+96, b+80, b+64, b+48)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cM = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = cM
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[21]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Y
	Z = 2
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = Z
	aa = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cD
	Fn2467(m, b+3264, b+32, b+16, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto g
D:
	if t == 0 {
		goto b
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ct
	a5 = Fn3682(m, b+144)
	a = m.M
	if a5 != 0 {
		goto g
	}
	goto b
	goto b
}
func Fn452(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var al, b, am, an, ao, ap, aq, E, ar, k, F, p, as, at, au, av int32
	var aw, G, e, H, t, ax, ay, az, I, aA, aB, aC, aD, aE, aF, aG int32
	var aH, J, K, aI, aJ, aK, aL, aM, aN, L, q, aO, aP, aQ, r, aR int32
	var aS, aT, l, N, s, O, aU, u, h, aV, P, aW, aX, aY, v, i int32
	var aZ, Q, a0, a1, R, j, S, a2, a3, n int32
	var c, a4, a5, a6, a7, a8, a9, ba, o, bb, bc, bd, w, T, be, bf int64
	var bg, x, bh, bi, bj, bk, bl, f, bm, bn, bo, bp, bq, br, bs, bt int64
	var bu, bv, bw, bx, by, bz, bA, bB, U, V, bC, W, bD, bE, bF, X int64
	var Y, Z, bG, bH, bI, bJ, bK, aa, y, bL, bM, bN, bO, bP, bQ, bR int64
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int64
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn int64
	var co, cp, cq, cr, cs, ct, z, cu, cv, cw, cx, ab, ac, cy, ad, cz int64
	var cA, cB, cC, cD, cE, ae, af, cF, ag, cG, cH, cI, ah, ai, cJ, cK int64
	var cL, aj, cM, cN, cO, cP, cQ int64
	var cR, A, d, cS, cT, B, cU, cV, cW, ak, g, cX, C, D, cY, cZ float64
	var c0, c1, c2, c3, c4 float64
	_ = as
	al = m.G0
	b = al - 5072
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(am-(b+960)) < 131073 {
		goto i
	}
	Fn1428(m, b+960)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
i:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a5
	Fn3808(m, b+3008, b+672, 95904, 1539944)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	if a6 != 1 {
		goto j
	}
	cR = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	if base.F64_ne(cR, float64(1)) != 0 {
		goto j
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a8
	Fn3808(m, b+928, b+656, 155192, 1540016)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ba
	Fn2481(m, b+944, b+640)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	E = b + 3008
	Fn1512(m, E, 2)
	a = m.M
	o = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = o
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bb
	A = *(*float64)(unsafe.Add(a, uint32(b)+928))
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bd
	Fn3808(m, E, b+624, 161016, 1540088)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = w
	T = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = T
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	F = base.I32_wrap_i64(o)
	p = base.I32_wrap_i64(w)
	as = base.B2i32(p != 72)
	d = float64(0)
t:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = d
	if p != 72 {
		goto u
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+912))
	at = *(*int32)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(cS))))
	x = 1
	B = base.F64_convert_i32_u(at)
v:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = B
	bh = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if bh != 1 {
		goto k
	}
	if x != 1 {
		goto k
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if base.F64_lt(cU, B) != 0 {
		goto l
	}
w:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cK
	R = 2
	Fn1512(m, b+880, R)
	a = m.M
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	j = k + base.I32_trunc_sat_f64_u(c3)
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = c4
	cL = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(cL)
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = A
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(R)
	S = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[25])))
	if S != 0 {
		goto x
	}
	a2 = Fn3776(m, 212072)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(a2)
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aj
	cM = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cO
	Fn2021(m, b+3008, b+560, 1083176, b+544)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	n = b + 880
c:
	cP = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cQ
	m.G0 = b + 5072
	return
a:
	return
j:
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cq
	Fn3808(m, b+3008, b+128, 95904, 1541024)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	if cr != 1 {
		goto m
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	if base.F64_ne(cX, float64(8)) != 0 {
		goto m
	}
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ct
	Fn3808(m, b+3008, b+112, 100296, 1541096)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	N = l + l1
	D = *(*float64)(unsafe.Add(a, uint32(N)+uint32(_consts[26])))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[27]))))
	z = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = base.I64_extend_i32_u(s)
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = D
	if z != 1 {
		goto y
	}
	if s != 1 {
		goto b
	}
	if base.F64_ne(C, D) != 0 {
		goto b
	}
n:
	u = 2
	Fn1512(m, b+3008, u)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ab
	Fn1512(m, b+816, u)
	a = m.M
	cY = *(*float64)(unsafe.Add(a, uint32(b)+816))
	h = l + base.I32_trunc_sat_f64_u(cY)
	aV = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aV)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4680745794012184576
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = cZ
	cy = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(cy)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(u)
	P = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	if P != 0 {
		goto z
	}
	aW = Fn3776(m, 212104)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(aW)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	cz = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cB
	Fn2021(m, b+3008, b+64, 1083248, b+48)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
d:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ah
	n = b + 928
	goto c
A:
	Fn3696(m, 42, 84208)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	be = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bf
	Fn2466(m, b+3008, b+608)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	cT = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	x = bg
	B = cT
	goto v
l:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = d
	if p != 72 {
		goto B
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto o
	}
	e = base.I32_trunc_sat_f64_u(d)
C:
	if 2147483646 < uint32(e) {
		goto p
	}
	if base.F64_ne(d, base.F64_convert_i32_u(e)) != 0 {
		goto p
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+912))
	H = base.I32_trunc_sat_f64_u(cV)
	t = k + H
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(ax) <= uint32(e) {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(ay) <= uint32(e) {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f = *(*int64)(unsafe.Add(a, uint32(k+az+e<<3)))
	if f == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(f) {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = f
f:
	V = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = V
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bC
	if base.I32_wrap_i64(V) != 0 {
		goto E
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(H)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = W
	bD = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bD
	Fn2158(m, b+848, b+432, e)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
E:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bF
g:
	X = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = X
	Fn3808(m, b+3008, b+416, 368, 1540160)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = Z
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bG
	cW = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if 33030144 <= uint32(b+3008) {
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aF-(b+3008)) < 131073 {
		goto q
	}
	Fn1428(m, b+3008)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
q:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bI
	aH = Fn3788(m, b+400, 124008, 5)
	a = m.M
	if aH == 0 {
		goto F
	}
	y = 195
	g = float64(119480)
G:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = g
	bL = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bM
	K = 368
	Fn3808(m, b+832, b+K, K, 1540232)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bO
	Fn2481(m, b+736, b+352)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bQ
	aK = Fn3788(m, b+336, 98008, 5)
	a = m.M
	if aK == 0 {
		goto H
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bS
	Fn453(m, b+816, b, b+320)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
I:
	if base.I32_wrap_i64(y) != 1 {
		goto J
	}
	if F == 72 {
		goto K
	}
	if F != 0 {
		goto L
	}
	Fn3696(m, 42, 84208)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bl
	av = Fn3802(m, b+592, b+576)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != -1 {
		goto w
	}
	goto l
e:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = U
	goto f
B:
	if p&-129 != 67 {
		goto M
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bt
	Fn1680(m, b+3008, b+496, b+480)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bv
	goto g
o:
	if base.F64_gt(d, float64(0)) != 0 {
		goto N
	}
	G = 0
O:
	e = G
	goto C
N:
	G = -1
	goto O
p:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bp
	Fn2472(m, b+864, b+464, b+448)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto g
D:
	if f&4398046511104 != 0 {
		I = b + 3008
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto f
M:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bz
	Fn2472(m, b+3008, b+528, b+512)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bB
	goto g
F:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bK
	J = Fn3788(m, b+384, 113048, 3)
	a = m.M
	if J != 0 {
		goto P
	}
	aa = Z
Q:
	if J != 0 {
		goto R
	}
	ak = cW
S:
	y = aa
	g = ak
	goto G
P:
	aa = 195
	goto Q
R:
	ak = float64(113032)
	goto S
H:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bU
	Fn3808(m, b+800, b+304, 3152, 1540952)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bW
	goto I
h:
	cn = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = co
	d = base.F64_add(d, float64(1))
	goto t
J:
	if o&4294967295 == 0 {
		goto A
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ck
	Fn1765(m, b+3008, b+288, b+272, b+256)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cm
	r = b + 768
	goto h
L:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ce
	Fn1765(m, b+784, b+176, b+160, b+144)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	r = b + 784
	goto h
K:
	if base.F64_gt(g, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto r
	}
	q = base.I32_trunc_sat_f64_u(g)
T:
	if 2147483646 < uint32(q) {
		goto s
	}
	if base.F64_ne(g, base.F64_convert_i32_u(q)) != 0 {
		goto s
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bY
	Fn3773(m, base.I32_trunc_sat_f64_u(A), q, b+192)
	a = m.M
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b0
U:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b8
	r = b + 784
	goto h
r:
	if base.F64_gt(g, float64(0)) != 0 {
		goto V
	}
	L = 0
W:
	q = L
	goto T
V:
	L = -1
	goto W
s:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b6
	Fn1765(m, b+768, b+240, b+224, b+208)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto U
b:
	v = 2
	Fn1512(m, b+3008, v)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ae
	Fn1512(m, b+816, v)
	a = m.M
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+816))
	i = l + base.I32_trunc_sat_f64_u(c1)
	aZ = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(aZ)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4680743594988929024
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = c2
	cF = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(cF)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(v)
	Q = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[31])))
	if Q != 0 {
		goto X
	}
	a0 = Fn3776(m, 212136)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(a0)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	cG = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cI
	Fn2021(m, b+3008, b+32, 1083320, b+16)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto d
m:
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cD
	Fn3808(m, b+3008, b, 149840, 1541168)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cE
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = c0
	n = b + 928
	goto c
y:
	O = base.I32_wrap_i64(z)
	if O&-129 != 67 {
		goto Y
	}
	if s&127 == 67 {
		goto Z
	}
Y:
	if O != s {
		goto b
	}
	if base.I32_trunc_sat_f64_u(C) == base.I32_trunc_sat_f64_u(D) {
		goto n
	}
	goto b
Z:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cx
	aU = Fn3789(m, b+96, b+80)
	a = m.M
	if aU == 0 {
		goto b
	}
	goto n
z:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(P)
	goto d
X:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(Q)
	goto d
x:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(S)
	n = b + 880
	goto c
}
func Fn480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, bc, b, ah, r, s, t, u, v, w, ai, bd, be, bf, aj, ak int32
	var bg, bh, al, K, L, G, am, bi, bj, an, bk, ao, bl, ap, aq, ar int32
	var bm, bn, bo, bp, bq, j, d, c, e, h, l, x, br, bs, as, N int32
	var f, at, au, bt, av, O, aw, i, bu, bv, ax, bw, bx, by, ay, az int32
	var P, y, aA, bz, Q, aB, B, bA, bB, bC, aC, R, H, aD, bD, S int32
	var aE, T, bE, bF, n, o, p, q, bG, aF, aG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, aH, aI, U, aJ, aK, bP, V, bQ, bR, bS, bT, bU, bV int32
	var bW int32
	var g, bX, bY, aL, bZ, b0, b1, b2, b3, b4, b5, W, X, b6, b7, aM int64
	var b8, b9, ca, aN, cb, cc, cd, ce, Y, Z, aa, aO, I, cf, cg, ch int64
	var ci, z, aP, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int64
	var J, aQ, aR, cw, cx, cy, cz, cA, cB, cC, cD, aS, aT, cE, cF, cG int64
	var cH, cI, aU int64
	var cJ, cK, E, aV, ab, aW, F, aX, ac, aY, k, cL, aZ, a0, a1, ad float64
	var a2, cM, C, a3, ae, a4, cN, cO, a5, a6, af, a7, cP, D, a8, ag float64
	var a9, cQ, ba, bb float64
	_, _, _, _, _ = bf, bh, bi, bI, bK
	A = 0
	bc = m.G0
	b = bc - 2928
	m.G0 = b
	ah = -1
	r = A
	s = A
	t = A
	u = A
	v = A
	w = A
	ai = A
j:
	if ah == 1 {
		ar = ai
		goto e
	}
	if 33030144 <= uint32(b+848) {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bd-(b+848)) < 131073 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2920)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2924)) = w
	Fn1428(m, b+848)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
f:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = g
	bf = 0
	aj = *(*int32)(unsafe.Add(a, _consts[32]))
	ak = aj + 1
	*(*int32)(unsafe.Add(a, _consts[32])) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g
	bg = *(*int32)(unsafe.Add(a, _consts[33]))
	if aj < bg {
		ao = ak
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2920)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2924)) = w
	bh = 0
	al = *(*int32)(unsafe.Add(a, _consts[32]))
	K = *(*int32)(unsafe.Add(a, _consts[33]))
	if al <= K {
		am = K
		goto k
	}
	L = K
l:
	if L != 0 {
		goto m
	}
	G = 8
n:
	if G < al {
		L = G
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = G
	am = G
k:
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[34]))
	an = Fn1424(m, bj, am*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[34])) = an
	if an != 0 {
		goto o
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	m.G0 = b + 2928
	return
h:
	goto p
a:
	bO = int32(m.ExcTag)
	cI = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bO == 0 {
		goto q
	}
	m.ExcPending = 1
r:
	return
e:
	if ar != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2920)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2924)) = w
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bY
	Fn3808(m, b+816, b+344, 146216, 1234520)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aL
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bZ
	if base.I32_wrap_i64(aL) != 7 {
		goto t
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.I32_trunc_sat_f64_u(cJ) == 0 {
		goto u
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2920)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2924)) = w
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b1
	Fn3808(m, b+800, b+328, 161136, 1234592)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b3
v:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if bo != 7 {
		goto w
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.I32_trunc_sat_f64_u(cK) == 0 {
		goto d
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2920)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2924)) = w
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b5
	Fn3808(m, b+672, b+312, 5336, 1234664)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = W
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
	j = bq + l1
	d = r
	c = s
	e = t
	h = u
	l = v
	x = w
b:
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2920)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2924)) = x
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b7
	Fn3808(m, b+656, b+296, 87488, 1234736)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aM
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b8
	if aM != 1 {
		goto x
	}
	as = b + 816
y:
	E = *(*float64)(unsafe.Add(a, uint32(as)))
	if base.F64_lt(base.F64_abs(E), float64(9.223372036854776e+18)) == 0 {
		goto z
	}
	f = x
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(E))
A:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aN == 1 {
		av = l2
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2920)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2924)) = f
	au = b + 624
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cc
	Fn1524(m, au, b+264)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	av = au
B:
	F = *(*float64)(unsafe.Add(a, uint32(av)))
	if base.F64_lt(base.F64_abs(F), float64(9.223372036854776e+18)) == 0 {
		goto C
	}
	aw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(F))
	i = l
D:
	if aN != 1 {
		n = d
		o = c
		p = e
		q = h
		goto c
	}
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ne(k, base.F64_convert_i32_s(aw&at)) != 0 {
		n = d
		o = c
		p = e
		q = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2920)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2924)) = f
	cd = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ce
	Fn3808(m, b+608, b+248, 161152, 1234808)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2920)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2924)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	Fn3808(m, b+592, b+232, 161160, 1234880)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aa
	aO = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aa
	if base.I32_wrap_i64(aa) == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = 4607182418800017408
F:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if bw != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2920)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2924)) = f
	Fn3696(m, 42, 84208)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bl = *(*int32)(unsafe.Add(a, _consts[34]))
	ap = bl + ao*164 + -164
	aq = b + 428
	if aq == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	ar = 0
	goto e
o:
	bk = *(*int32)(unsafe.Add(a, _consts[32]))
	ao = bk
	goto g
m:
	G = L << 1
	goto n
H:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = bL + -1
	cA = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cA
	cB = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2920)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2924)) = w
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cD
	Fn3808(m, b+448, b+408, 5712, 1235096)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2920)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2924)) = w
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aS
	cG = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cH
	Fn1394(m, b+432, l1, b+392, b+376, b+360)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto h
u:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = 0
	goto v
d:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = bJ + -1
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2920)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2924)) = x
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ca
	Fn1524(m, b+640, b+280)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	as = b + 640
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2920)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2924)) = x
	if 9218868437227405311 < base.I64_reinterpret_f64(E)&9223372036854775807 {
		N = 0
		goto I
	}
	aV = float64(4.294967296e+09)
	ab = base.F64_copysign(base.F64_sub(E, base.F64_mul(base.F64_trunc(base.F64_mul(E, float64(2.3283064365386963e-10))), aV)), E)
	if base.F64_lt(ab, float64(0)) != 0 {
		goto J
	}
	aW = ab
K:
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aW))
I:
	f = N
	at = N
	goto A
J:
	aW = base.F64_add(ab, aV)
	goto K
C:
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2920)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2924)) = f
	if 9218868437227405311 < base.I64_reinterpret_f64(F)&9223372036854775807 {
		O = 0
		goto L
	}
	aX = float64(4.294967296e+09)
	ac = base.F64_copysign(base.F64_sub(F, base.F64_mul(base.F64_trunc(base.F64_mul(F, float64(2.3283064365386963e-10))), aX)), F)
	if base.F64_lt(ac, float64(0)) != 0 {
		goto M
	}
	aY = ac
N:
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aY))
L:
	aw = O
	i = O
	goto D
M:
	aY = base.F64_add(ac, aX)
	goto N
c:
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2920)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2924)) = f
	cu = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cv
	Fn3808(m, b+464, b+40, 5336, 1235024)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = J
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = J
	aR = *(*int64)(unsafe.Add(a, uint32(b)+792))
	ba = *(*float64)(unsafe.Add(a, uint32(b)+784))
	bb = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if J != 1 {
		goto O
	}
	if aR != 1 {
		d = n
		c = o
		e = p
		h = q
		l = i
		x = f
		goto b
	}
	if base.F64_ne(bb, ba) != 0 {
		d = n
		c = o
		e = p
		h = q
		l = i
		x = f
		goto b
	}
	goto d
E:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 2
	cL = *(*float64)(unsafe.Add(a, uint32(b)+752))
	ax = base.I32_trunc_sat_f64_u(cL)
	if ax != 0 {
		goto P
	}
	aZ = float64(0)
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = aZ
	if ax == 0 {
		n = d
		o = c
		p = e
		q = h
		goto c
	}
	goto F
P:
	aZ = float64(1)
	goto Q
G:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2920)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2924)) = f
	cf = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	Fn1560(m, b+576, b+216, 161160, b+200, 1234952, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = a0
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[38]))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = base.I64_extend_i32_u(ay) & 255
	az = base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18))
	if az == 0 {
		goto R
	}
	y = h
	aA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
S:
	if ay&255 == 1 {
		C = a0
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2920)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2924)) = f
	ch = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ci
	Fn1524(m, b+544, b+184)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+544))
	C = cM
T:
	if base.F64_lt(base.F64_abs(C), float64(9.223372036854776e+18)) == 0 {
		goto U
	}
	aB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
	B = e
V:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[39]))))
	if bA != 1 {
		goto W
	}
	cN = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[40])))
	if base.F64_eq(cN, base.F64_convert_i32_s(aB&aA)) != 0 {
		goto X
	}
W:
	bB = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[41]))) = uint8(bB)
	*(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[42]))) = 4607182418800017408
X:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = z
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[43]))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aP
	cO = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2920)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2924)) = f
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	cl = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cj
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	Fn467(m, b+496, l1, b+168, b+152, b+136, b+120, b+104, b+88, b+72)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = a5
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[38]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = base.I64_extend_i32_u(aC) & 255
	if az == 0 {
		goto Y
	}
	H = d
	aD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
Z:
	if aC&255 == 1 {
		D = a5
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2920)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2924)) = f
	cs = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ct
	Fn1524(m, b+480, b+56)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+480))
	D = cP
aa:
	if base.F64_lt(base.F64_abs(D), float64(9.223372036854776e+18)) == 0 {
		goto ab
	}
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
	T = c
ac:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[39]))))
	if bE != 1 {
		goto ad
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[40])))
	if base.F64_eq(cQ, base.F64_convert_i32_s(aE&aD)) != 0 {
		n = H
		o = T
		p = B
		q = y
		goto c
	}
ad:
	bF = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[41]))) = uint8(bF)
	*(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[42]))) = 0
	n = H
	o = T
	p = B
	q = y
	goto c
R:
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2920)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2924)) = f
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		P = 0
		goto ae
	}
	a1 = float64(4.294967296e+09)
	ad = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), a1)), k)
	if base.F64_lt(ad, float64(0)) != 0 {
		goto af
	}
	a2 = ad
ag:
	P = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a2))
ae:
	y = P
	aA = P
	goto S
af:
	a2 = base.F64_add(ad, a1)
	goto ag
U:
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2920)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2924)) = f
	if 9218868437227405311 < base.I64_reinterpret_f64(C)&9223372036854775807 {
		Q = 0
		goto ah
	}
	a3 = float64(4.294967296e+09)
	ae = base.F64_copysign(base.F64_sub(C, base.F64_mul(base.F64_trunc(base.F64_mul(C, float64(2.3283064365386963e-10))), a3)), C)
	if base.F64_lt(ae, float64(0)) != 0 {
		goto ai
	}
	a4 = ae
aj:
	Q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a4))
ah:
	aB = Q
	B = Q
	goto V
ai:
	a4 = base.F64_add(ae, a3)
	goto aj
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2920)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2924)) = f
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		R = 0
		goto ak
	}
	a6 = float64(4.294967296e+09)
	af = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), a6)), k)
	if base.F64_lt(af, float64(0)) != 0 {
		goto al
	}
	a7 = af
am:
	R = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a7))
ak:
	H = R
	aD = R
	goto Z
al:
	a7 = base.F64_add(af, a6)
	goto am
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2920)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2924)) = f
	if 9218868437227405311 < base.I64_reinterpret_f64(D)&9223372036854775807 {
		S = 0
		goto an
	}
	a8 = float64(4.294967296e+09)
	ag = base.F64_copysign(base.F64_sub(D, base.F64_mul(base.F64_trunc(base.F64_mul(D, float64(2.3283064365386963e-10))), a8)), D)
	if base.F64_lt(ag, float64(0)) != 0 {
		goto ao
	}
	a9 = ag
ap:
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a9))
an:
	aE = S
	T = S
	goto ac
ao:
	a9 = base.F64_add(ag, a8)
	goto ap
O:
	aF = base.I32_wrap_i64(aR)
	aG = base.I32_wrap_i64(J)
	if aG&-129 != 67 {
		goto aq
	}
	if aF&-129 == 67 {
		goto ar
	}
aq:
	if aG != aF {
		d = n
		c = o
		e = p
		h = q
		l = i
		x = f
		goto b
	}
	if base.I32_trunc_sat_f64_u(bb) != base.I32_trunc_sat_f64_u(ba) {
		d = n
		c = o
		e = p
		h = q
		l = i
		x = f
		goto b
	}
	goto d
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2920)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2924)) = f
	cw = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cz
	bH = Fn3789(m, b+24, b+8)
	a = m.M
	if bH == 0 {
		d = n
		c = o
		e = p
		h = q
		l = i
		x = f
		goto b
	}
	goto d
q:
	aH = int32(cI)
	m.G0 = b
	aI = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	U = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = b + 428
	aK = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if aK == 0 {
		goto i
	}
	if aJ == 0 {
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(U)))
	if bP == aJ {
		goto as
	}
	V = 0
at:
	if V != 0 {
		bQ = *(*int32)(unsafe.Add(a, uint32(b)+2924))
		bR = *(*int32)(unsafe.Add(a, uint32(b)+2920))
		bS = *(*int32)(unsafe.Add(a, uint32(b)+2916))
		bT = *(*int32)(unsafe.Add(a, uint32(b)+2912))
		bU = *(*int32)(unsafe.Add(a, uint32(b)+2908))
		bV = *(*int32)(unsafe.Add(a, uint32(b)+2904))
		ah = V
		r = bU
		s = bV
		t = bT
		u = bS
		v = bR
		w = bQ
		ai = aI
		goto j
	}
	Fn21(m, U, aI)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	V = aK
	goto at
}
func Fn481(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aI, b, u, v, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, w int32
	var aU, aV, aW, x, y, aX, aY, aZ, a0, a1, z, a2, A, a3, a4, a5 int32
	var h, a6, a7, B, C, D, a8, E, a9, ba, bb, bc, F, bd, G, be int32
	var bf, bg, bh, H, I, bi, bj, J, n, o, g, K, bk, bl, L, bm int32
	var N, bn, O, P, Q, bo, R, bp, bq, br, bs, bt, bu, bv, bw, S int32
	var T, p, U, V, bx, q, by int32
	var c, bz, bA, W, bB, bC, bD, X, Y, bE, bF, Z, aa, r, bG, bH int64
	var bI, bJ, bK, ab, ac, bL, bM, s, bN, bO, bP, bQ, ad, i, bR, bS int64
	var bT, bU, bV, bW, ae, af, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int64
	var ag, e, b7, b8, b9, ah, ca, cb, ai, aj, cc, cd, ce, cf, cg, ch int64
	var ci, cj, ck, cl, cm, cn, t, co, ak, cp, cq, cr, cs, ct, cu, al int64
	var am, f, cv, cw, cx, cy, an, cz, cA, ao, ap, cB, cC, cD, cE, cF int64
	var cG, d, aq, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int64
	var ar, as, cU, cV, cW, cX, cY, at int64
	var cZ, au, av, aw, ax, c0, ay, j, az, aA, aB, aC, aD, k, l, aE float64
	var aF, aG, aH, c1 float64
	_, _, _, _, _, _ = a8, bh, bj, bk, bq, bs
	aI = m.G0
	b = aI - 3456
	m.G0 = b
	u = -1
	v = 0
t:
	if u == 1 {
		Q = v
		goto k
	}
	if 33030144 <= uint32(b+1392) {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aJ-(b+1392)) < 131073 {
		goto l
	}
	Fn1428(m, b+1392)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
l:
	c = 0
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
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bA
	Fn3808(m, b+1360, b+808, 146216, 1297880)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = W
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bB
	if base.I32_wrap_i64(W) != 7 {
		goto u
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	if base.I32_trunc_sat_f64_u(cZ) == 0 {
		goto e
	}
u:
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bD
	Fn3808(m, b+1120, b+792, 146200, 1297952)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = X
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bF
	Fn3808(m, b+1104, b+776, 87728, 1298024)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aa
	Fn3808(m, b+1328, b+760, 92232, 1298096)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = r
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bG
	if 1 < uint64(r+-1) {
		goto v
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) != 1 {
		goto f
	}
m:
	s = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = s
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bN
	if 1 < uint64(s+-1) {
		goto w
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) == 1 {
		goto n
	}
o:
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	w = aT + l1
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[45]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ad
	ay = *(*float64)(unsafe.Add(a, uint32(w)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = ay
	i = ad
	j = ay
x:
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = i
	if 1 < uint64(i+-1) {
		goto y
	}
	az = float64(0)
	if base.F64_gt(j, az)|base.F64_lt(j, az) != 1 {
		goto g
	}
b:
	bh = 0
	H = *(*int32)(unsafe.Add(a, _consts[32]))
	I = H + 1
	*(*int32)(unsafe.Add(a, _consts[32])) = I
	bi = *(*int32)(unsafe.Add(a, _consts[33]))
	if H < bi {
		N = I
		goto p
	}
	bj = 0
	J = *(*int32)(unsafe.Add(a, _consts[32]))
	n = *(*int32)(unsafe.Add(a, _consts[33]))
	if J <= n {
		K = n
		goto z
	}
	o = n
A:
	if o != 0 {
		goto B
	}
	g = 8
C:
	if g < J {
		o = g
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = g
	K = g
z:
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[34]))
	L = Fn1424(m, bl, K*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[34])) = L
	if L != 0 {
		goto D
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	m.G0 = b + 3456
	return
e:
	goto E
a:
	bw = int32(m.ExcTag)
	cY = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bw == 0 {
		goto F
	}
	m.ExcPending = 1
G:
	return
k:
	if Q != 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(l1)
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	bo = *(*int32)(unsafe.Add(a, _consts[1]))
	R = bo + l1
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aq
	c1 = *(*float64)(unsafe.Add(a, uint32(R)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = c1
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	Fn467(m, b+864, l1, b+104, b+88, b+72, b+56, b+40, b+24, b+8)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = br + -1
	goto e
f:
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bK
	Fn3808(m, b+1296, b+728, 158616, 1298168)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ab
	ac = 4680854095907520512
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ac
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ab
	Fn1879(m, b+1312, b+712, b+696)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto m
v:
	if r == 0 {
		goto f
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bI
	aP = Fn3682(m, b+744)
	a = m.M
	if aP != 0 {
		goto m
	}
	goto f
n:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	i = bQ
	j = c0
	goto x
w:
	if s == 0 {
		goto o
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bP
	aS = Fn3682(m, b+680)
	a = m.M
	if aS == 0 {
		goto o
	}
	goto n
g:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bU
	Fn3808(m, b+1280, b+648, 86232, 1298240)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bW
	Fn3808(m, b+1264, b+632, 158616, 1298312)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	aB = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	af = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if af != 1 {
		goto I
	}
	if ae != 1 {
		goto c
	}
	if base.F64_ne(aA, aB) != 0 {
		goto c
	}
	h = 0
h:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cj
	Fn3808(m, b+1008, b+408, 161200, 1298528)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cn
	Fn3808(m, b+992, b+392, 148144, 1298600)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = t
	co = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = co
	k = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	l = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if ak != 1 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 2
	B = base.B2i32(t != 1) | base.F64_ne(k, l)
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(B)
	if B != 0 {
		goto d
	}
	goto b
y:
	if i == 0 {
		goto g
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bS
	aU = Fn3682(m, b+664)
	a = m.M
	if aU != 0 {
		goto b
	}
	goto g
c:
	b1 = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b1
	b2 = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b2
	Fn3808(m, b+1248, b+584, 84800, 1298384)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b4
	Fn3808(m, b+1232, b+568, 84816, 1298456)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = b6
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[18]))
	z = Fn3676(m, a0, 6)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, _consts[1]))
	A = z + a2
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1 + 211
	ag = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ag
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(z)
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ag
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b9
	Fn66(m, b+1184, b+552, l1, b+536, b+520, b+504)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if 1 < uint64(ah+-1) {
		goto K
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) != 1 {
		goto i
	}
q:
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ai
	aj = 4685182873186074624
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aj
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ai
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ch
	Fn2470(m, b+1040, b+472, b+456, b+440, b+424)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	h = 1
	goto h
I:
	x = base.I32_wrap_i64(ae)
	y = base.I32_wrap_i64(af)
	if y&-129 != 67 {
		goto L
	}
	if x&-129 == 67 {
		goto M
	}
L:
	if y != x {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aA) != base.I32_trunc_sat_f64_u(aB) {
		goto c
	}
	h = 0
	goto h
M:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b0
	aX = Fn3789(m, b+616, b+600)
	a = m.M
	if aX == 0 {
		goto c
	}
	h = 0
	goto h
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = 4684338998011756544
	goto q
K:
	if ah == 0 {
		goto i
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cb
	a4 = Fn3682(m, b+488)
	a = m.M
	if a4 != 0 {
		goto q
	}
	goto i
d:
	ct = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ct
	cu = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cu
	Fn3808(m, b+976, b+344, 84800, 1298672)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = am
	Fn3808(m, b+1168, b+328, 84816, 1298744)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if h != 0 {
		goto N
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[18]))
	F = Fn3676(m, bb, 6)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	G = F + bd
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(G))) = bc + 211
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(F)
N:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cy
	Fn66(m, b+1152, b+312, l1, b+296, b+280, b+264)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if 1 < uint64(an+-1) {
		goto O
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) != 1 {
		goto j
	}
r:
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ao
	ap = 4685190020011655168
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ap
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ao
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cG
	Fn2470(m, b+1216, b+232, b+216, b+200, b+184)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
J:
	C = base.I32_wrap_i64(t)
	D = base.I32_wrap_i64(ak)
	if D&-129 != 67 {
		goto P
	}
	if C&-129 == 67 {
		goto Q
	}
P:
	if D == C {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = 4607182418800017408
	goto d
Q:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cs
	E = Fn3789(m, b+376, b+360)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 2
	if E != 0 {
		goto S
	}
	aF = float64(1)
T:
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = aF
	if E != 0 {
		goto b
	}
	goto d
R:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 2
	a8 = base.B2i32(base.I32_trunc_sat_f64_u(k) != base.I32_trunc_sat_f64_u(l))
	if base.I32_trunc_sat_f64_u(k) != base.I32_trunc_sat_f64_u(l) {
		goto U
	}
	aE = float64(0)
V:
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = aE
	if base.I32_trunc_sat_f64_u(k) != base.I32_trunc_sat_f64_u(l) {
		goto d
	}
	goto b
U:
	aE = float64(1)
	goto V
S:
	aF = float64(0)
	goto T
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = 4684338998011756544
	goto r
O:
	if an == 0 {
		goto j
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cA
	bf = Fn3682(m, b+248)
	a = m.M
	if bf != 0 {
		goto r
	}
	goto j
p:
	bn = *(*int32)(unsafe.Add(a, _consts[34]))
	O = bn + N*164 + -164
	P = b + 828
	if P == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	Q = 0
	goto k
D:
	bm = *(*int32)(unsafe.Add(a, _consts[32]))
	N = bm
	goto p
B:
	g = o << 1
	goto C
W:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = bt + -1
	cO = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cO
	cP = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cT
	Fn3808(m, b+848, b+168, 5712, 1299032)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = as
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cX
	Fn1394(m, b+832, l1, b+152, b+136, b+120)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto e
F:
	S = int32(cY)
	m.G0 = b
	T = *(*int32)(unsafe.Add(a, uint32(S+4)))
	p = *(*int32)(unsafe.Add(a, uint32(S)))
	U = b + 828
	V = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if V == 0 {
		goto s
	}
	if U == 0 {
		goto s
	}
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	if bx == U {
		goto X
	}
	q = 0
Y:
	if q != 0 {
		goto Z
	}
	Fn21(m, p, T)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	u = q
	v = T
	goto t
s:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	q = V
	goto Y
}
func Fn578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aB, b, aC, aD, aE, aF, w, x, h, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, y, aP, aQ, aR, aS, aT, aU, aV, aW, z, A, B, C, aX int32
	var aY, aZ, D, a0, a1, a2, a3, a4, a5, E, a6, F, a7, a8, a9, ba int32
	var G, H, I, J, bb, bc, bd, be, bf, bg, bh int32
	var c, bi, bj, K, L, N, n, l, d, bk, bl, bm, bn, bo, bp, bq int64
	var br, bs, p, q, bt, bu, bv, bw, O, P, bx, by, bz, bA, bB, bC int64
	var Q, bD, bE, bF, bG, r, R, bH, bI, S, T, U, bJ, bK, bL, bM int64
	var bN, V, o, bO, bP, bQ, bR, bS, bT, bU, W, X, Y, Z, bV, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, aa, b5, b6, b7, i, b8, b9, ca int64
	var cb, cc, cd, ce, cf, ab, ac, ad, ae, cg, ch, ci, cj, ck, cl, cm int64
	var cn, af, ag, e, ah, co, cp, cq, cr, cs, ct, ai, aj, cu, cv, cw int64
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int64
	var s, cN, ak, cO, cP, al, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int64
	var f, g, c0, c1, am, t, c2, c3, an int64
	var ao, c4, ap, aq, ar, c5, c6, c7, c8, j, as, u, at, k, au, v float64
	var av, aw, ax, ay, az, aA float64
	_ = aF
	aB = m.G0
	b = aB - 3264
	m.G0 = b
	if 33030144 <= uint32(b+1216) {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aC-(b+1216)) < 131073 {
		goto d
	}
	Fn1428(m, b+1216)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
d:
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
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	bi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bj
	Fn3808(m, b+960, b+832, 145080, 1500200)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+960))
	K = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = K
	*(*float64)(unsafe.Add(a, uint32(l5))) = ao
	L = K & 4294967295
	if L != 7 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(ao) == 0 {
		goto m
	}
l:
	aF = 0
	w = *(*int32)(unsafe.Add(a, _consts[18]))
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	h = x + l2
	N = 0
	n = L
	l = N
	d = N
e:
	bk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bl
	Fn3808(m, b+960, b+816, 87488, 1500272)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if bm != 1 {
		goto f
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+960))
	if base.F64_ne(c4, float64(30)) != 0 {
		goto f
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bo
	Fn3808(m, b+1184, b+800, 158616, 1500344)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bs
	Fn3808(m, b+960, b+784, 146200, 1500416)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = p
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = p
	Fn561(m, b+1152, l2, b+768, b+752)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bw
	Fn3808(m, b+960, b+736, 6328, 1500488)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = O
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = by
	Fn3808(m, b+1104, b+720, 171656, 1500560)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bC
	Fn563(m, b+1136, l2, b+704, b+688)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(Q+-1) {
		goto n
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l6)))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto g
	}
h:
	ce = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cf
	Fn3808(m, b+960, b+464, 148144, 1501208)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ab
	if n == 0 {
		goto o
	}
	ad = 7
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ad
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ae
	cg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ch = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cg
	Fn1560(m, b+960, b+448, 148144, b+432, 1501280, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cj
p:
	ck = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cn
	Fn3808(m, b+960, b+416, 145080, 1501352)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(l2)
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[49]))) = uint8(a4)
	*(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[50]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = af
	if l == 6 {
		goto q
	}
	a5 = 0
	E = Fn3676(m, a5, 6)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	F = E + a6
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(F))) = w + 771
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(E)
q:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e
	ah = 2
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e
	co = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	cq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ct
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aj
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	Fn610(m, b+960, b+400, l2, b+384, b+368, b+352, b+336, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cz
	if n != 9 {
		goto r
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cB
	Fn1997(m, b+960, b+224)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cD
s:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if cI == 1 {
		G = b + 1184
		goto t
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cK
	Fn1524(m, b+960, b+208)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	G = b + 960
t:
	k = *(*float64)(unsafe.Add(a, uint32(G)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 2
	J = int32(uint32(I)>>2) & 1
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(J)
	if J == 0 {
		goto w
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cM
w:
	s = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = s
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cN
	if 1 < uint64(s+-1) {
		goto x
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) == 1 {
		goto i
	}
	f = 6
	g = d
b:
	c0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c1
	Fn3808(m, b+960, b, 148128, 1504376)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+960))
	am = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = am
	*(*float64)(unsafe.Add(a, uint32(l5))) = aA
	t = am & 4294967295
	if t != 7 {
		n = t
		l = f
		d = g
		goto e
	}
	if base.I32_trunc_sat_f64_u(aA) != 0 {
		n = t
		l = f
		d = g
		goto e
	}
m:
	bg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bg == 0 {
		goto y
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c3
z:
	m.G0 = b + 3264
	return
a:
	return
o:
	Fn3696(m, 42, 84208)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b4
	Fn3808(m, b+960, b+112, 147848, 1504304)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aa
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = b5
	if aa == 1 {
		z = b + 1184
		goto A
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b7
	Fn1524(m, b+960, b+96)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	z = b + 960
A:
	j = *(*float64)(unsafe.Add(a, uint32(z)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 2
	C = int32(uint32(B)>>25) & 1
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(C)
	if C == 0 {
		f = l
		g = d
		goto b
	}
	if d != 6 {
		aX = 0
		aY = Fn3676(m, aX, 6)
		a = m.M
		aZ = *(*int32)(unsafe.Add(a, _consts[1]))
		D = aY + aZ
		*(*int32)(unsafe.Add(a, uint32(D)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(D))) = w + 772
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = i
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	ca = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cd
	Fn578(m, b+960, b+80, l2, b+64, b+48, b+32, b+16)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	f = l
	g = 6
	goto b
g:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bG
	Fn3808(m, b+960, b+656, 182016, 1500632)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = r
	R = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = r
	ar = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	y = base.I32_wrap_i64(r)
	if y == 72 {
		goto D
	}
	if y != 7 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(ar) != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = 0
E:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b2
	goto p
n:
	if Q == 0 {
		goto h
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bE
	aN = Fn3682(m, b+672)
	a = m.M
	if aN == 0 {
		goto h
	}
	goto g
k:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = b0
	goto E
j:
	W = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = W
	Fn3808(m, b+960, b+528, 90072, 1694888)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = c7
	Y = *(*int64)(unsafe.Add(a, uint32(b)+968))
	c8 = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Y
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[52]))))
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Y
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = Z
	bY = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bY
	Fn2465(m, b+1120, b+512, b+496, b+480)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto k
D:
	aP = *(*int32)(unsafe.Add(a, uint32(x+base.I32_trunc_sat_f64_u(ar))+12))
	if aP == 0 {
		goto F
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bI
	Fn3808(m, b+1072, b+640, 90072, 1500704)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = T
	c5 = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = c5
	U = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[52]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = S
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = U
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bL
	Fn2465(m, b+960, b+624, b+608, b+592)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bN
G:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bU
	goto k
F:
	V = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[52]))))
	c6 = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = V
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = o
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = o
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bQ
	Fn1925(m, b+960, b+576, b+560, b+544)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bS
	goto G
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		A = 0
		goto H
	}
	as = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), as)), j)
	if base.F64_lt(u, float64(0)) != 0 {
		goto I
	}
	at = u
J:
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(at))
H:
	B = A
	goto C
I:
	at = base.F64_add(u, as)
	goto J
r:
	cE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cF
	Fn3808(m, b+960, b+240, 48576, 1504160)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cH
	goto s
u:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		H = 0
		goto K
	}
	au = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), au)), k)
	if base.F64_lt(v, float64(0)) != 0 {
		goto L
	}
	av = v
M:
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(av))
K:
	I = H
	goto v
L:
	av = base.F64_add(v, au)
	goto M
i:
	al = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(al+-1) {
		goto N
	}
	ay = *(*float64)(unsafe.Add(a, uint32(l6)))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) != 1 {
		goto c
	}
	f = 6
	g = d
	goto b
x:
	ak = 6
	if s == 0 {
		f = ak
		g = d
		goto b
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cP
	bb = Fn3682(m, b+192)
	a = m.M
	if bb == 0 {
		f = ak
		g = d
		goto b
	}
	goto i
c:
	cS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cV
	Fn3808(m, b+1056, b+160, 209064, 1504232)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cZ
	Fn570(m, b+960, l2, b+144, b+128)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	f = 6
	g = d
	goto b
N:
	if al == 0 {
		goto c
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cR
	bc = Fn3682(m, b+176)
	a = m.M
	if bc == 0 {
		goto c
	}
	f = 6
	g = d
	goto b
y:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto z
}
func Fn817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, b, B, C, D, h, E, F, o, f, g, G, H, I, J, K int32
	var p, d, L, N, O, q, P, Q, R, S, T, U, V int32
	var r, W, X, Y, s, t, u, v, Z, aa, w, ab, ac, ad, ae, i int64
	var af, ag, ah, ai, e, aj, j, x, ak, al, k, am, an, ao, ap, aq int64
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, y int64
	var aK, c, aL, l, aM, z, aN, n, aO float64
	_ = G
	A = m.G0
	b = A - 2384
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(B-(b+320)) < 131073 {
		goto d
	}
	Fn1428(m, b+320)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = X
	Fn3808(m, b+288, b+224, 163048, 1298816)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Y
	s = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	aK = *(*float64)(unsafe.Add(a, uint32(b)+304))
	h = base.I32_trunc_sat_f64_u(aK)
	t = s & 4294967295
	if t != 7 {
		goto j
	}
	if h == 0 {
		goto e
	}
j:
	E = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if E == 0 {
		goto k
	}
	u = 7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	Fn1560(m, b+2368, b+208, 163048, b+192, 1298888, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	f = o + h
	g = base.I32_wrap_i64(t)
	G = base.B2i32(g != 72)
	c = float64(0)
l:
	*(*float64)(unsafe.Add(a, uint32(l4))) = c
	w = 1
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ab
	if g != 72 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	i = 1
	l = base.F64_convert_i32_u(H)
n:
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = i
	if i != 1 {
		goto o
	}
	if base.F64_lt(c, l) != 0 {
		goto f
	}
e:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto p
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
q:
	m.G0 = b + 2384
	return
a:
	return
k:
	Fn3696(m, 42, 84208)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	Fn2466(m, b+2368, b+176)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	aL = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	i = ae
	l = aL
	goto n
f:
	if g != 72 {
		goto r
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto g
	}
	d = base.I32_trunc_sat_f64_u(c)
s:
	if 2147483646 < uint32(d) {
		goto h
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(L) <= uint32(d) {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(N) <= uint32(d) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = *(*int64)(unsafe.Add(a, uint32(o+O+d<<3)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto t
	}
	k = 1
	n = base.F64_reinterpret_i64(e)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = n
c:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	Fn815(m, b+2368, b+16, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aH
	aO = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = base.F64_add(aO, float64(1))
	goto l
o:
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	J = Fn3802(m, b+160, b+144)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != -1 {
		goto e
	}
	goto f
r:
	if g&-129 != 67 {
		goto u
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	Fn1680(m, b+2368, b+96, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = av
	goto c
g:
	if base.F64_gt(c, float64(0)) != 0 {
		goto v
	}
	p = 0
w:
	d = p
	goto s
v:
	p = -1
	goto w
h:
	am = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	Fn2472(m, b+272, b+64, b+48)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(h)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	ak = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	Fn2158(m, b+2368, b+32, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	aN = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	k = al
	n = aN
	goto i
t:
	if e&4398046511104 == 0 {
		goto x
	}
	q = b + 2368
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	aM = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	j = aj
	z = aM
y:
	if base.I32_wrap_i64(j) != 0 {
		k = j
		n = z
		goto i
	}
	goto b
x:
	j = int64(uint64(e)>>43) & 255
	z = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto y
u:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	Fn2472(m, b+2368, b+128, b+112)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aB
	goto c
p:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto q
}
func Fn1034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a1, b, a2, a3, Z, e, aa, ab, A, r, a4, a5, a6, a7, n, a8 int32
	var ac, s, ad, t, ae, o, af, u, a9, ba, bb, bc, bd, be, v, bf int32
	var ag, bg, bh, bi, bj, bk, bl, ah, ai, B, w, C, bm, D, aj, E int32
	var F, ak, G, f, g, H, bn, bo, bp, al, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, k, bA, d, am, an, bB, I, bC, ao, ap, aq, h int32
	var bD, bE, bF, ar, bG, bH, bI, bJ, bK, bL, bM, bN, bO, as, at, J int32
	var x, bP, bQ, bR, p, y, au, bS, av, aw, bT, ax, bU, ay, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, K, b3, b4, b5, b6, b7, b8 int32
	var c, az, b9, aA, ca, cb, cc, cd, i, aB, aC, ce, cf, cg, ch, ci int64
	var cj, aD, ck, cl, cm, cn, L, co, cp, q, aE, cq, cr, cs, j, ct int64
	var N, aF, cu, cv, O, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, P int64
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, aG, c9, da int64
	var db, aH, aI, aJ, aK, dc, dd, de, df, dg, dh, di, dj, z, dk, dl int64
	var dm, dn, do, dp, aL, dq, dr, aM, ds, dt, aN, aO, du, dv, dw, dx int64
	var dy, dz, dA, dB, Q, R, S, T, aP, aQ, dC, dD, dE, dF, dG, dH int64
	var dI, dJ, U, V, W, X, aR, aS, dK, dL, dM, dN, dO, dP, aT int64
	var dQ, dR, dS, aU, aV, l, dT, aW, dU, dV, aX, dW, Y, aY, aZ, a0 float64
	_, _ = bb, bi
	a1 = m.G0
	b = a1 - 3200
	m.G0 = b
	if 33030144 <= uint32(b+1152) {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a2-(b+1152)) < 131073 {
		goto k
	}
	Fn1428(m, b+1152)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
k:
	c = 0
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
	Z = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[54]))))
	A = aa * 12
	r = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[55])))
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[56])))
	if uint32(a4) <= uint32(r) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[55]))) = r + ab
	a5 = *(*int32)(unsafe.Add(a, _consts[57]))
	a6 = 72
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(r)>>4)))) = uint8(a6)
	n = r
r:
	a8 = 0
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	s = ac + n
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 4
	ad = n + 16
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(s))) = Z
	base.MemoryFill(m, ac+ad, int32(0), int32(32))
	t = e + n
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(n)
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = az
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b9
	aA = az & 4294967295
	if aA != 7 {
		v = ae
		goto g
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	o = base.I32_trunc_sat_f64_u(dQ)
	af = e + o
	u = int32(*(*uint16)(unsafe.Add(a, uint32(af)+6)))
	if u == 0 {
		v = o
		goto g
	}
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cb
	a9 = Fn1797(m, b+832)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		v = o
		goto g
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	bd = *(*int32)(unsafe.Add(a, _consts[58]))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bc+bd+u*24)+22)))
	if be == 0 {
		goto s
	}
	v = o
g:
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cd
	Fn1595(m, b+1104, b+816)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	dR = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	ag = base.I32_trunc_sat_f64_u(dR)
	bg = *(*int32)(unsafe.Add(a, uint32(e+ag)))
	ah = Z
	ai = ag
	B = v
	w = 65536
	C = bg
t:
	bm = *(*int32)(unsafe.Add(a, _consts[59]))
	if C == 0 {
		goto u
	}
	D = e + ai
	aj = e + B
	dS = *(*float64)(unsafe.Add(a, uint32(l3)))
	E = base.I32_trunc_sat_f64_u(dS)
	F = e + E
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	f = 0
	g = ah + e + 9
	H = e
v:
	if w != 65536 {
		goto w
	}
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(bn) <= uint32(f) {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(bo) <= uint32(f) {
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	i = *(*int64)(unsafe.Add(a, uint32(H+bp)))
	if i == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(i) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = i
i:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cf
y:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+6)))
	if w == bs {
		goto d
	}
	if aA != 7 {
		goto z
	}
	bt = *(*int32)(unsafe.Add(a, _consts[59]))
	if bt == bm {
		goto d
	}
z:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cj
	Fn1878(m, b+976, b+800, b+784)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if 1 < uint64(aD+-1) {
		goto A
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+976))
	aV = float64(0)
	if base.F64_gt(aU, aV)|base.F64_lt(aU, aV) == 1 {
		goto d
	}
b:
	av = f + 1
	if C != av {
		f = av
		g = g + 12
		H = H + 8
		goto v
	}
u:
	aw = 0
	bT = *(*int32)(unsafe.Add(a, _consts[18]))
	ax = Fn3676(m, aw, 6)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = ax + bU
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(ay))) = bT + 345
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(ax)
	bV = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if bV == 0 {
		goto B
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aI
	aJ = 4680926113919139840
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aK
	Fn1778(m, b+1072, b+432, b+416, -2005222134)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dh
	Fn2465(m, b+992, b+400, b+384, b+368)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dj
C:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if bZ != 72 {
		goto D
	}
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aL
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dr
	aM = 4680914019291234304
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	Fn1661(m, b+1088, b+240, b+224)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
E:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(l3))) = dz
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if K != 1 {
		goto F
	}
	dA = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dA
	dB = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dB
	Fn3808(m, b+992, b+96, 84800, 1255256)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	Fn3808(m, b+992, b+80, 84816, 1255328)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = T
	aP = 4684936582581452800
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aP
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dH
	Fn3635(m, b+1120, b+64, b+48, b+32, b+16, b)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
l:
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
	m.G0 = b + 3200
	return
a:
	return
q:
	a7 = Fn3698(m, ab, 72)
	a = m.M
	n = a7
	goto r
s:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	bk = *(*int32)(unsafe.Add(a, _consts[58]))
	bl = *(*int32)(unsafe.Add(a, uint32(bj+bk+u*24)+8))
	ah = bl + 8
	ai = 0
	B = o
	w = u
	C = bh
	goto t
h:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aC
	goto i
w:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(g+-1))))
	if bq&4 == 0 {
		goto b
	}
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aB == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aB
	br = *(*int32)(unsafe.Add(a, uint32(g+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(br)
	goto y
x:
	if i&4398046511104 != 0 {
		al = b + 992
		*(*int64)(unsafe.Add(a, uint32(al)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto i
d:
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cn
	L = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	l = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if G == 72 {
		goto G
	}
	if G != 7 {
		goto H
	}
	if B != E {
		goto c
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+6)))
	if w != bw {
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g+-5)))
	if bx != base.I32_trunc_sat_f64_u(l) {
		goto c
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.I32_wrap_i64(L) != by {
		goto c
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(g+-1))))
	if bz&1 != 0 {
		goto c
	}
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cp
	k = b + 1056
	bA = m.G0
	d = bA - 48
	m.G0 = d
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	dT = *(*float64)(unsafe.Add(a, uint32(b+704)))
	an = am + base.I32_trunc_sat_f64_u(dT)
	bB = *(*int32)(unsafe.Add(a, uint32(an)+12))
	I = am + bB
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(an)+6)))
	if bC != 0 {
		goto I
	}
	ao = I + f*20
	aW = *(*float64)(unsafe.Add(a, uint32(ao)+8))
	q = int64(*(*uint8)(unsafe.Add(a, uint32(ao)+17)))
	if q != 58 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = q
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = aW
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = q
	aE = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aE
	*(*int64)(unsafe.Add(a, uint32(d))) = aE
	Fn3786(m, d+32, d)
	a = m.M
	cq = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(k))) = cr
m:
	m.G0 = d + 48
K:
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cV
	Fn1033(m, b+992, l1, b+624, b+608, b+592, b+576)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = P
	cW = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cW
	if 1 < uint64(P+-1) {
		goto L
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) != 1 {
		goto j
	}
	goto b
A:
	if aD == 0 {
		goto b
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cl
	bv = Fn3682(m, b+768)
	a = m.M
	if bv == 0 {
		goto b
	}
	goto d
e:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cN
	goto K
c:
	cG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cJ
	Fn2472(m, b+992, b+688, b+672)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cL
	goto e
H:
	if G&-129 != 67 {
		goto c
	}
	if L != 1 {
		goto c
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cD
	Fn1680(m, b+992, b+656, b+640)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cF
	goto e
G:
	if L != 1 {
		goto c
	}
	if base.F64_gt(l, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto n
	}
	h = base.I32_trunc_sat_f64_u(l)
M:
	if 2147483646 < uint32(h) {
		goto o
	}
	if base.F64_ne(l, base.F64_convert_i32_u(h)) != 0 {
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(bD) <= uint32(h) {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(bE) <= uint32(h) {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(F)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+bF+h<<3)))
	if j == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(j) {
		goto N
	}
	O = 1
	Y = base.F64_reinterpret_i64(j)
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = Y
	goto e
I:
	ap = f << 3
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(I+f+ap&-64))))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cs
	dU = *(*float64)(unsafe.Add(a, uint32(I+ap+f&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(k))) = dU
	goto m
J:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = q
	*(*float64)(unsafe.Add(a, uint32(k))) = aW
	goto m
n:
	if base.F64_gt(l, float64(0)) != 0 {
		goto O
	}
	aq = 0
P:
	h = aq
	goto M
O:
	aq = -1
	goto P
o:
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cz
	Fn2472(m, b+1040, b+752, b+736)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto e
f:
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(E)
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aF
	cu = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cu
	Fn2158(m, b+992, b+720, h)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	dW = *(*float64)(unsafe.Add(a, uint32(b)+992))
	O = cv
	Y = dW
	goto p
N:
	if j&4398046511104 == 0 {
		goto Q
	}
	ar = b + 992
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	dV = *(*float64)(unsafe.Add(a, uint32(b)+992))
	N = ct
	aX = dV
R:
	if base.I32_wrap_i64(N) != 0 {
		O = N
		Y = aX
		goto p
	}
	goto f
Q:
	N = int64(uint64(j)>>43) & 255
	aX = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto R
j:
	bM = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if bM == 0 {
		goto S
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c0
	Fn3808(m, b+1024, b+544, 84400, 1255184)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c6
	Fn2465(m, b+992, b+528, b+512, b+496)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
L:
	if P == 0 {
		goto j
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cY
	bL = Fn3682(m, b+560)
	a = m.M
	if bL != 0 {
		goto b
	}
	goto j
S:
	as = 72
	at = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[54]))))
	J = ak * 12
	x = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[55])))
	bP = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[56])))
	if uint32(bP) <= uint32(x) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[55]))) = x + at
	bQ = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*uint8)(unsafe.Add(a, uint32(bQ+int32(uint32(x)>>4)))) = uint8(as)
	p = x
U:
	y = e + p
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = p + 16
	au = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = au
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c8
	Fn3770(m, p, au, b+480)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(p)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aG
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = db
	Fn1775(m, b+992, b+464, b+448)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
T:
	bR = Fn3698(m, at, as)
	a = m.M
	p = bR
	goto U
B:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = z
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	Fn1925(m, b+992, b+352, b+336, b+320)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dp
	goto C
D:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dt
	Fn3808(m, b+1008, b+304, 48952, 1681352)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aN
	aO = 4680914019291234304
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aN
	du = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dx
	Fn2465(m, b+1088, b+288, b+272, b+256)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto E
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 2
	if K != 0 {
		goto V
	}
	a0 = float64(0)
W:
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = a0
	if K == 0 {
		goto l
	}
	dI = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dI
	dJ = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dJ
	Fn3808(m, b+992, b+208, 84800, 1255400)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	Fn3808(m, b+992, b+192, 84816, 1255472)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = W
	aR = 4684943454529126400
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aR
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aR
	dM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dP
	Fn3635(m, b+992, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto l
V:
	a0 = float64(1)
	goto W
}
func Fn1283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var R, b, S, T, U, f, d, q, r, h, s, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, t, u, aj, ak, al, am, i int32
	var an, ao, ap, v, w, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, x, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, y, a1, a2, a3 int32
	var c, a4, a5, e, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int64
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int64
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, j, bI, bJ, k, bK, bL int64
	var bM, bN, bO, bP, bQ, bR, z, bS, bT, bU, bV, bW, bX, A, B, bY int64
	var bZ, b0, b1, C, D, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int64
	var cd, ce, cf, cg, ch, E, ci, F, G, cj, ck, H, I, cl, cm, cn int64
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD int64
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, J, cP, cQ, cR, cS int64
	var cT, K, L, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int64
	var c7, c8, c9, da, db, N, dc, dd, de, df, dg int64
	var g, l, dh, O, n, o, P, Q, p, di, dj, dk, dl, dm float64
	R = m.G0
	b = R - 3312
	m.G0 = b
	if 33030144 <= uint32(b+1200) {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(S-(b+1200)) < 131073 {
		goto g
	}
	Fn1428(m, b+1200)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
g:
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
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = a5
	Fn3808(m, b+3296, b+1024, 87728, 1371968)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	e = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	d = f + l1
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = g
	r = f + q
	l = *(*float64)(unsafe.Add(a, uint32(r)+264))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(r)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = base.I64_extend_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = l
	if e != 1 {
		goto m
	}
	if h != 1 {
		goto b
	}
	if base.F64_ne(g, l) != 0 {
		goto b
	}
h:
	ba = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bb
	Fn3808(m, b+1120, b+976, 86232, 1372688)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bd
	Fn3808(m, b+1104, b+960, 91744, 1372760)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bf
	Fn3808(m, b+1088, b+944, 88760, 1372832)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bi
	bm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bp
	Fn1378(m, b+3296, l1, b+928, b+912, b+896, b+880, b+864)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(l3))) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bt
	Fn3808(m, b+3296, b+848, 86232, 1366496)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bv
	Fn3808(m, b+3280, b+832, 89024, 1366568)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = bx
	ac = *(*int32)(unsafe.Add(a, uint32(b)+3288))
	if ac != 0 {
		goto i
	}
	dh = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	if base.I32_trunc_sat_f64_u(dh) != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = 0
i:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+3304))
	if ad == 0 {
		goto n
	}
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bB
	Fn1560(m, b+3264, b+816, 89024, b+800, 1366640, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	bC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bH
	Fn1281(m, b+3296, af, b+784, b+768, b+752)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
j:
	df = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dg
	m.G0 = b + 3312
	return
a:
	return
o:
	Fn3696(m, 42, 84208)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn3696(m, 42, 84208)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	O = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(j) != 7 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(O) == 0 {
		goto c
	}
q:
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bJ
	Fn3808(m, b+3296, b+736, 156384, 1372904)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	k = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = n
	if k != 1 {
		goto r
	}
	if e != 1 {
		goto d
	}
	if base.F64_ne(n, g) != 0 {
		goto d
	}
e:
	cd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ce
	Fn3808(m, b+1168, b+464, 86232, 1373120)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = j
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ch
	Fn1161(m, b+3296, aw, b+448, b+432)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = E
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ci
	if base.I32_wrap_i64(E) == 0 {
		goto s
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = F
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = G
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = G
	Fn1560(m, b+3296, b+416, 46744, b+400, 1366208, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = H
	I = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = I
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cm
	Fn1560(m, b+3296, b+384, 148128, b+368, 1366280, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(l3))) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cq
	Fn3808(m, b+3296, b+352, 86232, 1366496)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cs
	Fn3808(m, b+3280, b+336, 89024, 1366568)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = cu
	aC = *(*int32)(unsafe.Add(a, uint32(b)+3288))
	if aC != 0 {
		goto k
	}
	dj = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	if base.I32_trunc_sat_f64_u(dj) != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = 0
k:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+3304))
	if aD == 0 {
		goto t
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cy
	Fn1560(m, b+3264, b+320, 89024, b+304, 1366640, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF == 0 {
		goto u
	}
	cz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cC
	Fn1560(m, b+3296, b+288, 5712, b+272, 1373192, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cI
	Fn3808(m, b+3296, b+256, 89032, 1373264)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cK
	aI = *(*int32)(unsafe.Add(a, uint32(b)+1144))
	if aI == 0 {
		goto v
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cO
	Fn1560(m, b+1104, b+240, 144488, b+224, 1373336, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	x = f + aK
	J = int64(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[61]))))
	dk = *(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[62])))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = J
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	Fn1560(m, b+3296, b+208, 89392, b+192, 1373408, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto j
m:
	s = base.I32_wrap_i64(e)
	if s&-129 != 67 {
		goto w
	}
	if h&127 == 67 {
		goto x
	}
w:
	if s != h {
		goto b
	}
	if base.I32_trunc_sat_f64_u(g) == base.I32_trunc_sat_f64_u(l) {
		goto h
	}
	goto b
x:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a9
	V = Fn3789(m, b+1008, b+992)
	a = m.M
	if V == 0 {
		goto b
	}
	goto h
n:
	Fn3696(m, 42, 84208)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cT
	Fn3808(m, b+3296, b+176, 122232, 1373480)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = L
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	cU = *(*int64)(unsafe.Add(a, uint32(l4)))
	cV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	cW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cX
	Fn1278(m, l3, aR, b+160, b+144, b+128)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cZ
	Fn3808(m, b+3296, b+112, 86232, 1366496)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c1
	Fn3808(m, b+3280, b+96, 89024, 1366568)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = c3
	aV = *(*int32)(unsafe.Add(a, uint32(b)+3288))
	if aV != 0 {
		goto l
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	if base.I32_trunc_sat_f64_u(dl) != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = 0
l:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+3304))
	if aW == 0 {
		goto p
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c7
	Fn1560(m, b+3264, b+80, 89024, b+64, 1366640, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aY == 0 {
		goto o
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = db
	Fn1560(m, b+3296, b+48, 5712, b+32, 1373552, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	y = f + a0
	N = int64(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[61]))))
	dm = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[62])))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = N
	dc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b))) = de
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn1560(m, b+3296, b+16, 89392, b, 1373624, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 37
	o = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = o
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bR
	Fn1277(m, b+3296, ak, b+688, b+672)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	if 1 < uint64(z+-1) {
		goto y
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) != 1 {
		goto f
	}
	goto e
r:
	t = base.I32_wrap_i64(e)
	u = base.I32_wrap_i64(k)
	if u&-129 != 67 {
		goto z
	}
	if t&-129 == 67 {
		goto A
	}
z:
	if u != t {
		goto d
	}
	if base.I32_trunc_sat_f64_u(n) != base.I32_trunc_sat_f64_u(g) {
		goto d
	}
	goto e
A:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bN
	aj = Fn3789(m, b+720, b+704)
	a = m.M
	if aj != 0 {
		goto e
	}
	goto d
f:
	i = base.I32_wrap_i64(e)
	if i != 33 {
		goto B
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bV
	Fn1897(m, b+1072, b+640)
	a = m.M
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bX
	an = Fn3788(m, b+624, 26712, 6)
	a = m.M
	p = base.F64_convert_i32_s(an)
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = p
	if base.F64_eq(p, float64(0)) != 0 {
		goto c
	}
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = A
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = A
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bZ
	ao = Fn3806(m, b+608, b+592)
	a = m.M
	if ao != 0 {
		goto c
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b1
	Fn3808(m, b+1152, b+576, 87336, 1372976)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = o
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(v)
	C = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = C
	w = f + v
	di = *(*float64)(unsafe.Add(a, uint32(w)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = di
	D = int64(*(*uint8)(unsafe.Add(a, uint32(w)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = D
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = D
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b4
	aq = Fn3806(m, b+560, b+544)
	a = m.M
	if aq == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = o
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b6
	Fn1280(m, b+1136, ar, b+528)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b8
	Fn3808(m, b+1120, b+512, 87728, 1373048)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cc
	au = Fn3806(m, b+496, b+480)
	a = m.M
	if au == 0 {
		goto c
	}
	goto e
y:
	if z == 0 {
		goto f
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bT
	am = Fn3682(m, b+656)
	a = m.M
	if am != 0 {
		goto e
	}
	goto f
B:
	p = base.F64_convert_i32_u(base.B2i32(2 < uint32(i&-5)) & base.B2i32(i&-129 != 67))
	goto C
v:
	Fn3696(m, 42, 84208)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn3696(m, 42, 84208)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn3696(m, 42, 84208)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn3696(m, 42, 84208)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, cB, b, V, aF, aG, aH, W, cC, cD, cE, cF, cG, aI, X, aJ int32
	var cH, cI, cJ, B, Y, aK, l, C, Z, aL, aM, aN, aO, aa, ab, r int32
	var aP, aQ, aR, aS, aT, D, s, ac, aU, aV, aW, ad, ae, aX, aY, aZ int32
	var a0, a1, af, a2, E, a3, cK, a4, ag, F, cL, a5, ah, a6, a7, t int32
	var a8, a9, g, e, c, f, G, cM, ai, u, ba, bb, bc, bd, H, be int32
	var cN, cO, bf, bg, v, aj, cP, bh, cQ, bi, bj, cR, bk, I, cS, ak int32
	var al, J, bl, bm, cT, K, am, L, cU, bn, w, bo, bp, cV, bq, br int32
	var cW, bs, an, cX, cY, bt, ao, bu, bv, x, bw, cZ, c0, ap, aq, ar int32
	var c1, bx, c2, n, c3, by, c4, c5, c6, as, N, c7, c8, bz, bA, bB int32
	var bC, bD, O, c9, at, au, da, bE, bF, db, P, bG, dc, bH, bI, dd int32
	var bJ, bK, av, bL, de, df, dg, dh, di, dj, dk, dl, dm, Q, dn, o int32
	var bM, do, h, bN, aw, bO, R, dp, d, dq, bP, bQ, bR, dr, ds, dt int32
	var ax, bS, du, dv, dw, dx, dy, dz, dA, y, p, bT, bU, dB, bV, bW int32
	var bX, dC, bY, bZ, dD, b0, b1, dE, dF, dG, b2, dH, dI, ay, dJ, dK int32
	var dL, az, dM, dN, b3, dO, dP, dQ, b4, dR, dS, dT, dU int32
	var b5, b6, b7, dV, dW, b8, b9, ca, dX, dY, cb, cc, dZ, d0, cd, d1 int64
	var d2, ce, cf, S, cg, d3, d4, d5, d6, d7, d8, d9, T, ea, eb, ec int64
	var ed, aA, ee, aB, k, ch, ef, eg, eh, ei, ci, cj, ej, ek, ck, el int64
	var em, en, cl, eo, ep, cm, eq, er, es, et, eu, ev, ew, ex, z, cn int64
	var ey, ez, eA, co, cp, eB, eC, cq, eD, eE, eF, eG, aC, eH, eI, cr int64
	var cs, eJ, ct, aD, eK, eL, cu, i, aE, eM, A, q, cv, cw, eN, U float64
	var cx, eO, cy, cz, cA float64
	_ = dy
	j = l4
	b5 = 0
	cB = m.G0
	b = cB - 528
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	V = base.I32_wrap_i64(b6)
	if V == 7 {
		aB = b6
		goto o
	}
	if V != 36 {
		goto p
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cs = *(*float64)(unsafe.Add(a, uint32(l2)))
	eJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 0
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = base.I32_trunc_sat_f64_u(eJ)
	aH = *(*int32)(unsafe.Add(a, uint32(aF+aG)))
	dV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dW
	W = Fn1677(m, b+432)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
	if W == -1 {
		goto C
	}
	if W < aH {
		goto D
	}
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b8
g:
	aD = *(*float64)(unsafe.Add(a, uint32(b)+496))
	S = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if S == 1 {
		goto E
	}
	aI = base.I32_trunc_sat_f64_u(aD)
	X = base.I32_wrap_i64(S)
	if X != 0 {
		goto F
	}
	if aI == 0 {
		goto p
	}
F:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aD
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cg
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d3
	aJ = base.I32_wrap_i64(cg)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = S
	if X&-129 != 67 {
		goto q
	}
	if aJ&-129 != 67 {
		goto q
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d7
	cH = Fn3789(m, b+320, b+304)
	a = m.M
	if cH != 0 {
		goto j
	}
d:
	Fn3696(m, 42, 4648)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn3696(m, 42, 4648)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn3696(m, 42, 4680)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cr
	*(*int64)(unsafe.Add(a, uint32(l0))) = cr
	m.G0 = b + 528
	return
o:
	i = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	B = base.I32_wrap_i64(k)
	if B == 5 {
		g = 0
		goto r
	}
	Y = base.I32_trunc_sat_f64_u(i)
	aK = 2147483647
	if uint32(Y) < uint32(aK) {
		goto H
	}
	l = aK
I:
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*int32)(unsafe.Add(a, uint32(C+Y)))
	if B != 67 {
		goto J
	}
	aL = 1
	aM = Z << (uint(aL) % 32)
	if aL <= aM {
		goto K
	}
	t = 374761393
k:
	a8 = (int32(uint32(t)>>15) ^ t) * -2048144777
	a9 = (int32(uint32(a8)>>13) ^ a8) * -1028477379
	g = int32(uint32(a9)>>16) ^ a9
r:
	aE = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(aE)
	if e == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	f = c + e
	G = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if G != 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aE
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = cM * 20
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ba = ai + u
	if B != 5 {
		goto M
	}
	if ai < 1 {
		goto a
	}
	bb = base.I32_trunc_sat_f64_u(i)
	bc = 2147483647
	if uint32(bb) < uint32(bc) {
		goto N
	}
	bd = bc
O:
	H = u
P:
	be = c + H
	cN = *(*int32)(unsafe.Add(a, uint32(be+4)))
	if cN != bd {
		goto Q
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(be+18))))
	if cO&255 == 5 {
		n = H
		goto f
	}
Q:
	bf = H + 20
	if bf < ba {
		H = bf
		goto P
	}
a:
	en = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = en
	cl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cl
	bL = base.I32_wrap_i64(cl)
	if bL == 7 {
		goto s
	}
	if bL != 33 {
		goto R
	}
	eo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ep
	Fn1818(m, b+512, b+64)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto b
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(cm+-1) {
		goto S
	}
	cv = *(*float64)(unsafe.Add(a, uint32(b)+512))
	cw = float64(0)
	U = base.F64_convert_i32_u(base.F64_gt(cv, cw) | base.F64_lt(cv, cw) ^ 1)
l:
	if base.F64_ne(U, float64(0)) != 0 {
		goto G
	}
T:
	eu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ex
	dk = *(*int32)(unsafe.Add(a, _consts[1]))
	dl = Fn1533(m, b+16, b, g, j)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto b
	}
	y = dk
	p = dl
t:
	bT = y + e
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cA = *(*float64)(unsafe.Add(a, uint32(l3)))
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(bT)+6)))
	if dB != 0 {
		goto U
	}
	bV = y + bU + p*20
	*(*uint8)(unsafe.Add(a, uint32(bV)+17)) = uint8(aC)
	*(*float64)(unsafe.Add(a, uint32(bV)+8)) = cA
V:
	if uint32(base.I32_wrap_i64(aC)) < 3 {
		goto c
	}
	if e == 0 {
		goto c
	}
	dC = 0
	bY = *(*int32)(unsafe.Add(a, _consts[63]))
	if bY == dC {
		goto c
	}
	bZ = int32(uint32(e) >> 4)
	if uint32(e) < uint32(bY) {
		goto W
	}
	dD = *(*int32)(unsafe.Add(a, _consts[64]))
	b0 = int32(uint32(e) >> 5)
	b1 = dD + b0&134217472 + b0&224
	eH = *(*int64)(unsafe.Add(a, uint32(b1)))
	eI = *(*int64)(unsafe.Add(a, uint32(b1)+16))
	if eH&(int64(1)<<(uint(base.I64_extend_i32_u(bZ))%64))&(eI^-1) == 0 {
		goto X
	}
W:
	dE = *(*int32)(unsafe.Add(a, _consts[65]))
	dF = 1
	*(*uint8)(unsafe.Add(a, uint32(dE+int32(uint32(e)>>9)))) = uint8(dF)
X:
	dG = *(*int32)(unsafe.Add(a, _consts[57]))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(dG+bZ))))
	if b2 == 7 {
		goto c
	}
	if b2 == 246 {
		goto c
	}
	dH = 7
	dI = *(*int32)(unsafe.Add(a, _consts[66]))
	ay = int32(uint32(e) >> 13)
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI+ay))))
	switch dJ + -1 {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
c:
	if j&8 != 0 {
		goto h
	}
	b4 = int32(uint32(g)>>3) & 252
	dR = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[67]))) = int32(int64(dR) | int64(int32(1)<<(uint(g)%32)))
	goto h
p:
	ec = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ed
	Fn1768(m, b+512, b+256)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto b
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aA
	ee = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ee
	if base.I32_wrap_i64(aA) != 7 {
		goto h
	}
	aB = aA
	goto o
C:
	if base.I32_wrap_i64(b7) != 195 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b7
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = cs
	cF = *(*int32)(unsafe.Add(a, uint32(aF+base.I32_trunc_sat_f64_u(cs))))
	if cF != 6 {
		goto m
	}
	cd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cd
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d2
	ce = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cd
	cG = Fn3789(m, b+352, b+336)
	a = m.M
	if cG == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_s(aH)
	goto g
b:
	return
D:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(aG)
	ct = base.F64_convert_i32_s(W)
	if V != 195 {
		goto aa
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ct
	b9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b9
	ca = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ca
	dX = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ca
	dY = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dY
	Fn1680(m, b+496, b+384, b+368)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	goto g
aa:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ct
	cb = 67
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cb
	cc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cc
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cc
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d0
	Fn1680(m, b+496, b+416, b+400)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto b
	}
	goto g
m:
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cf
	goto g
j:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_s(j)
	if base.I32_wrap_i64(S) == 1 {
		goto ab
	}
	cu = float64(4)
ac:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = cu
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = T
	ea = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eb
	cI = Fn3803(m, b+288, b+272)
	a = m.M
	switch cI {
	case 0, 2:
		goto d
	default:
		goto h
	}
q:
	if X != aJ {
		goto d
	}
	eL = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if aI != base.I32_trunc_sat_f64_u(eL) {
		goto d
	}
	goto j
E:
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if d9 != 1 {
		goto d
	}
	eK = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_ne(aD, eK) != 0 {
		goto d
	}
	goto j
ab:
	cu = float64(0)
	goto ac
H:
	l = Y
	goto I
J:
	af = Z + l
	if Z < 4 {
		ag = 374761393
		F = l
		goto ad
	}
	a2 = 374761393
	E = l
ae:
	a3 = E + 4
	cK = *(*int32)(unsafe.Add(a, uint32(C+4+E)))
	a4 = base.I32_rotl(cK*-1028477379+a2, int32(17)) * 668265263
	if E+8 <= af {
		a2 = a4
		E = a3
		goto ae
	}
	ag = a4
	F = a3
ad:
	if af == F {
		ah = ag
		goto af
	}
	cL = *(*int32)(unsafe.Add(a, uint32(C+F)+4))
	a5 = -1
	ah = base.I32_rotl(cL&int32(int64(a5<<(uint((af-F)<<3)%32))^int64(a5))*-1028477379+ag, int32(17)) * 668265263
af:
	a6 = (int32(uint32(ah)>>15) ^ ah) * -2048144777
	a7 = (int32(uint32(a6)>>13) ^ a6) * -1028477379
	g = int32(uint32(a7)>>16) ^ a7
	goto r
K:
	aN = aM + l
	aO = 0
	aa = aO
	ab = 374761393
	r = l + 2
	aP = aO
ag:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(C+r+2))))
	aR = int32(int64(aQ&255<<(uint(aa)%32)) | int64(aP))
	aS = aa + 8
	if aS != 32 {
		D = aS
		s = ab
		ac = aR
		goto ah
	}
	aT = 0
	D = aT
	s = base.I32_rotl(aR*-1028477379+ab, int32(17)) * 668265263
	ac = aT
ah:
	aU = int32(uint32(aQ) >> 8)
	if aU == 0 {
		ad = D
		ae = ac
		goto ai
	}
	aV = int32(int64(aU<<(uint(D)%32)) | int64(ac))
	aW = D + 8
	if aW == 32 {
		goto aj
	}
	ad = aW
	ae = aV
ai:
	if aN <= r {
		goto ak
	}
	aZ = ad
	a0 = s
	a1 = ae
al:
	aa = aZ
	ab = a0
	r = r + 2
	aP = a1
	goto ag
ak:
	if ad == 0 {
		t = s
		goto k
	}
	t = base.I32_rotl(ae*-1028477379+s, int32(17)) * 668265263
	goto k
aj:
	aX = base.I32_rotl(aV*-1028477379+s, int32(17)) * 668265263
	aY = 0
	if r < aN {
		aZ = aY
		a0 = aX
		a1 = aY
		goto al
	}
	t = aX
	goto k
i:
	dn = *(*int32)(unsafe.Add(a, _consts[58]))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if o != 0 {
		goto am
	}
	bM = f + 12
an:
	do = *(*int32)(unsafe.Add(a, uint32(bM)))
	h = Q + -1
	if o != 0 {
		goto ao
	}
	bN = 20
ap:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c+do+h*bN+16))))
	if aw&2 != 0 {
		ax = o
		goto n
	}
	if aw&5 != j&7 {
		goto e
	}
	if aw&8 != 0 {
		ax = o
		goto n
	}
	if j&8 != 0 {
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o != 0 {
		goto aq
	}
	R = b + 512
	dp = m.G0
	d = dp - 48
	m.G0 = d
	dq = *(*int32)(unsafe.Add(a, _consts[1]))
	bP = dq + (bO + h*20)
	cx = *(*float64)(unsafe.Add(a, uint32(bP)+8))
	z = int64(*(*uint8)(unsafe.Add(a, uint32(bP)+17)))
	if z != 58 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = z
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = cx
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = z
	cn = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cn
	*(*int64)(unsafe.Add(a, uint32(d))) = cn
	Fn3786(m, d+32, d)
	a = m.M
	ey = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(R))) = ez
as:
	m.G0 = d + 48
at:
	co = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = co
	eB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eC
	Fn1676(m, b+448, b+128, b+112)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto b
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(cq+-1) {
		goto au
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+448))
	cz = float64(0)
	if base.F64_gt(cy, cz)|base.F64_lt(cy, cz) == 1 {
		goto u
	}
	goto e
av:
	Q = as + 1
	goto i
v:
	if av != 0 {
		Q = av
		goto i
	}
	goto a
w:
	if base.F64_lt(q, float64(0)) != 0 {
		goto aw
	}
	bJ = 2147483647
ax:
	if base.F64_ne(q, q) != 0 {
		goto ay
	}
	bK = bJ
az:
	av = bK
	goto v
L:
	if B != 5 {
		goto aA
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if by == 0 {
		goto a
	}
	c4 = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[58]))
	c6 = *(*int32)(unsafe.Add(a, uint32(c+c5+G*24)+8))
	as = c4
	N = c6 + c + 17
aB:
	c7 = *(*int32)(unsafe.Add(a, uint32(N+-5)))
	if c7 != base.I32_trunc_sat_f64_u(i) {
		goto aC
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if c8&255 == 5 {
		goto av
	}
aC:
	bz = as + 1
	if by != bz {
		as = bz
		N = N + 12
		goto aB
	}
	goto a
f:
	if n == 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	q = base.F64_add(base.F64_div(base.F64_convert_i32_s(n-c3), float64(20)), float64(1))
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto w
	}
	av = base.I32_trunc_sat_f64_s(q)
	goto v
M:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bg&8 != 0 {
		goto aD
	}
	if ai < 1 {
		goto a
	}
	v = u
aE:
	aj = c + v
	cP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cP != g {
		goto aF
	}
	bh = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if bh == base.I32_trunc_sat_f64_u(i) {
		n = v
		goto f
	}
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(aj+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_s(bh)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ch
	ef = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eg
	cQ = Fn3789(m, b+160, b+144)
	a = m.M
	if cQ != 0 {
		n = v
		goto f
	}
aF:
	bi = v + 20
	if bi < ba {
		v = bi
		goto aE
	}
	goto a
N:
	bd = bb
	goto O
aD:
	if bg&32 == 0 {
		goto aG
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ei
	bj = b + 512
	cR = 0
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
	eM = *(*float64)(unsafe.Add(a, uint32(b+208)))
	I = bk + base.I32_trunc_sat_f64_u(eM)
	cS = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ak = bk + cS
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+19)))
	J = al & 31
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	bm = int32(1) << (uint(al) % 32)
	if bm < 16 {
		K = cR
		goto x
	}
	if 15 < uint32(J) {
		goto aH
	}
	A = base.F64_convert_i32_u(int32(5) << (uint(J) % 32))
aI:
	if base.F64_gt(A, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto y
	}
	K = base.I32_trunc_sat_f64_s(A)
x:
	am = int32(int64(ak) + int64(int32(20)<<(uint(al)%32)))
	if K == 0 {
		goto aJ
	}
	base.MemoryFill(m, am, int32(0), K)
aJ:
	if bl < 1 {
		goto aK
	}
	L = 0
aL:
	cU = *(*int32)(unsafe.Add(a, uint32(ak+L*20)))
	bn = cU
aM:
	w = bn & int32(int64(int32(2)<<(uint(J)%32))+int64(int32(-1)))
	if bm < 32769 {
		goto aN
	}
	bo = 2
	bp = am + int32(uint32(w)>>(uint(bo)%32))*20 + w<<(uint(bo)%32)&12
	cV = *(*int32)(unsafe.Add(a, uint32(bp)))
	if cV != 0 {
		goto z
	}
	bq = L + 1
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	an = bq
aO:
	if an != bl {
		L = an
		goto aL
	}
aK:
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(bj))) = ci
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = ci
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	cY = cX & 223
	*(*uint8)(unsafe.Add(a, uint32(I)+4)) = uint8(cY)
aG:
	bt = c + u
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+19)))
	bu = int32(int64(bt) + int64(int32(20)<<(uint(ao)%32)))
	bv = g
aP:
	x = bv & int32(int64(int32(2)<<(uint(ao)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ao)%32) < 32769 {
		goto aQ
	}
	bw = 2
	cZ = *(*int32)(unsafe.Add(a, uint32(bu+int32(uint32(x)>>(uint(bw)%32))*20+x<<(uint(bw)%32)&12)))
	ap = cZ
aR:
	if ap == 0 {
		goto a
	}
	aq = u + -20 + ap*20
	ar = c + aq
	c1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if c1 != g {
		goto aS
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if bx == base.I32_trunc_sat_f64_u(i) {
		n = aq
		goto f
	}
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(ar)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_s(bx)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cj
	ej = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ek
	c2 = Fn3789(m, b+192, b+176)
	a = m.M
	if c2 != 0 {
		n = aq
		goto f
	}
aS:
	bv = x + 1
	goto aP
y:
	cT = Fn3685(m, A)
	a = m.M
	K = cT
	goto x
aH:
	A = base.F64_convert_i32_s(int32(10) << (uint(J) % 32))
	goto aI
aT:
	bs = L + 1
	*(*uint16)(unsafe.Add(a, uint32(br))) = uint16(bs)
	an = bs
	goto aO
z:
	bn = w + 1
	goto aM
aN:
	br = am + w>>3*20 + w<<1&14
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(br))))
	if cW == 0 {
		goto aT
	}
	goto z
aQ:
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(bu+x>>3*20+x<<1&14))))
	ap = c0
	goto aR
aA:
	if G == 1 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, _consts[58]))
	bB = G * 24
	bC = bA + bB
	bD = c + bC
	O = int32(*(*uint16)(unsafe.Add(a, uint32(bD)+6)))
	if 11 < uint32(O) {
		goto aU
	}
	if O == 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	at = 0
	au = c + c9 + 8
aV:
	da = *(*int32)(unsafe.Add(a, uint32(au)))
	if da == g {
		goto aW
	}
	bE = at + 1
	if O != bE {
		at = bE
		au = au + 12
		goto aV
	}
	goto a
A:
	dc = *(*int32)(unsafe.Add(a, uint32(c+bG+bB)+8))
	bH = c + dc + P*12
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if bI == base.I32_trunc_sat_f64_u(i) {
		Q = P
		goto i
	}
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(bH+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_s(bI)
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ck
	el = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = em
	dd = Fn3789(m, b+240, b+224)
	a = m.M
	if dd == 0 {
		goto a
	}
	Q = P
	goto i
aW:
	P = at + 1
	bG = bA
	goto A
aU:
	bF = Fn2051(m, bC, O, g)
	a = m.M
	if bF == 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, _consts[58]))
	P = bF
	bG = db
	goto A
aw:
	bJ = -2147483648
	goto ax
ay:
	bK = 0
	goto az
s:
	di = *(*int32)(unsafe.Add(a, _consts[1]))
	eN = *(*float64)(unsafe.Add(a, uint32(b)+496))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(di+base.I32_trunc_sat_f64_u(eN))+4)))
	U = base.F64_convert_i32_u(dj & 1)
	goto l
R:
	es = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = et
	Fn1768(m, b+496, b+32)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if dh != 7 {
		goto T
	}
	goto s
S:
	if base.B2i32(cm == 0) != 0 {
		U = base.F64_convert_i32_u(int32(1))
		goto l
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = er
	df = Fn3682(m, b+48)
	a = m.M
	U = base.F64_convert_i32_u(base.B2i32(df == 0))
	goto l
n:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aE
	bS = ax & 65535
	if bS == 0 {
		goto aX
	}
	du = *(*int32)(unsafe.Add(a, _consts[58]))
	dv = *(*int32)(unsafe.Add(a, uint32(c+du+bS*24)+8))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(c+dv+h*12+16))))
	if j == dw {
		y = c
		p = h
		goto t
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eG
	Fn1534(m, b+512, b+80)
	a = m.M
aX:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dx&16 == 0 {
		goto aY
	}
	dy = 0
	dz = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = dz + 1
aY:
	dA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(c+dA+h*20)+16)) = uint8(j)
	y = c
	p = h
	goto t
am:
	bM = c + dn + o*24 + 8
	goto an
ao:
	bN = 12
	goto ap
aq:
	bQ = c + bO
	bR = h << 3
	eA = int64(*(*uint8)(unsafe.Add(a, uint32(bQ+h+bR&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eA
	eO = *(*float64)(unsafe.Add(a, uint32(bQ+bR+h&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = eO
	goto at
ar:
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = z
	*(*float64)(unsafe.Add(a, uint32(R))) = cx
	goto as
u:
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	ax = dt
	goto n
au:
	if cq == 0 {
		goto e
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eE
	ds = Fn3682(m, b+96)
	a = m.M
	if ds == 0 {
		goto e
	}
	goto u
U:
	bW = y + bU
	bX = p << 3
	*(*float64)(unsafe.Add(a, uint32(bW+bX+p&-8+8))) = cA
	*(*uint8)(unsafe.Add(a, uint32(bW+p+bX&-64))) = uint8(aC)
	goto V
B:
	dQ = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*uint8)(unsafe.Add(a, uint32(dQ+int32(uint32(e)>>4)))) = uint8(dH)
	goto c
Z:
	if e&8191 != 0 {
		goto c
	}
	goto B
Y:
	dK = 0
	dL = *(*int32)(unsafe.Add(a, _consts[69]))
	az = dL + ay*12
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(az)+2)))
	if dM&8 == dK {
		b3 = ay
		goto aZ
	}
	dN = *(*int32)(unsafe.Add(a, uint32(az)+8))
	b3 = dN
aZ:
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	dP = base.I32_rem_u_s(e-b3<<13, dO)
	if dP == 0 {
		goto B
	}
	goto c
	goto c
}
func Fn1585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aY, ce, cf, cg, ch, k, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int64
	var cs, ct, cu, Z, aZ, cv, cw, cx, cy, a0, a1, cz, cA, cB, a2, a3 int64
	var a4, aa, cC, cD, cE, cF, B, cG, cH, cI, cJ, a5, cK, cL, cM, cN int64
	var cO, cP, cQ, cR, cS, a6, cT, cU, cV, C, cW, cX, cY, cZ, a7, c0 int64
	var D, c1, c2, c3, c4, a8, c5, c6, c7, a9, ba, c8, c9, da, db, l int64
	var bb, dc, dd, bc, de, df, dg, E, dh, di, dj, dk, bd, dl, F, dm int64
	var dn, do, dp, be, dq int64
	var dr, b, n, bf, ds, bg, dt, bh, du, bi, bj, ab, G, dv, dw, dx int32
	var dy, c, dz, bk, H, bl, bm, dA, I, J, ac, ad, ae, bn, bo, dB int32
	var bp, dC, af, K, L, ag, ah, ai, bq, br, dD, dE, aj, dF, bs, dG int32
	var ak, bt, bu, bv, dH, dI, N, O, al, am, an, bw, bx, dJ, by, dK int32
	var ao, P, ap, h, i, bz, dL, Q, R, u, bA, bB, v, aq, bC, bD int32
	var ar, bE, bF, bG, e, bH, bI, as, at, au, dM, bJ, av, bK, dN, dO int32
	var dP, dQ, dR, bL, bM, bN, aw, w, ax, x, dS, dT, bO, o, S, ay int32
	var az, aA, bP, bQ, dU, dV, aB, dW, aC, aD, bR, aE, dX, aF, aG, bS int32
	var bT, bU, bV, bW, y, z, A, p, dY, dZ, d0, d1, bX, bY, bZ, d2 int32
	var b0, b1, aH, d3, b2, q, T, aI, aJ, aK, b3, b4, d4, d5, aL, d6 int32
	var b5, aM, b6, aN, U, aO, d7, f, b7, r, V, aP, aQ, aR, b8, b9 int32
	var d8, d9, aS, ea int32
	var eb, aT, aU, aV, ca, aW, cb, aX, cc, W, g, s, ec, ed, X, t float64
	var d, ee, ef, eg, j, eh, ei, cd, ej, ek, el, em, Y, en, eo, ep float64
	var eq float64
	aY = 0
	dr = m.G0
	b = dr - 960
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aY
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n&-129 == 67 {
		goto c
	}
	if n < 6 {
		goto c
	}
	eb = *(*float64)(unsafe.Add(a, uint32(l2)))
	bf = 0
	if base.B2i32(n != 7)|base.B2i32(base.I32_trunc_sat_f64_u(eb) != bf) == bf {
		goto c
	}
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cf
	cg = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cg
	ch = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ch
	Fn1803(m, b+944, b+688, b+672)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+944))
	k = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if k == 1 {
		goto g
	}
	if base.I32_wrap_i64(k) != 6 {
		goto F
	}
	bg = base.I32_trunc_sat_f64_u(aT)
	if bg != 79624 {
		bh = bg
		goto n
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cn
	Fn1756(m, l0, b+96, b+80, b+64)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
h:
	m.G0 = b + 960
	return
G:
	Fn3696(m, 42, 50296)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(bi<<1)+uint32(_consts[54]))))
	ab = bi * 12
	G = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[55])))
	dv = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[56])))
	if uint32(dv) <= uint32(G) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[55]))) = G + bj
	dw = *(*int32)(unsafe.Add(a, _consts[57]))
	dx = 72
	*(*uint8)(unsafe.Add(a, uint32(dw+int32(uint32(G)>>4)))) = uint8(dx)
	c = G
I:
	dz = 0
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
	H = bk + c
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = dz
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 4
	bl = c + 16
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	base.MemoryFill(m, bk+bl, int32(0), int32(32))
	aU = base.F64_convert_i32_u(c)
	aV = *(*float64)(unsafe.Add(a, uint32(l3)))
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aZ = Z & 4294967295
	if aZ != 0 {
		goto J
	}
	bm = base.I32_trunc_sat_f64_u(aV)
	if bm == 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = aV
	if bm == 0 {
		goto L
	}
M:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cy
	Fn1515(m, b+944, b+656)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
N:
	ca = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if 9218868437227405311 < base.I64_reinterpret_f64(ca)&9223372036854775807 {
		W = float64(0)
		goto O
	}
	aW = base.F64_trunc(ca)
	cb = float64(4.294967296e+09)
	aX = base.F64_copysign(base.F64_sub(aW, base.F64_mul(base.F64_trunc(base.F64_mul(aW, float64(2.3283064365386963e-10))), cb)), aW)
	if base.F64_lt(aX, float64(0)) != 0 {
		goto P
	}
	cc = aX
Q:
	W = cc
O:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = W
	if n != 0 {
		s = W
		goto o
	}
	if base.F64_ne(W, float64(0)) != 0 {
		goto i
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = J + c
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(ad) <= uint32(I) {
		af = J
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if uint32(ae) <= uint32(I) {
		af = J
		goto p
	}
	if uint32(ad) < uint32(ae) {
		goto R
	}
	bn = ae
S:
	bo = (bn - I) << 3
	if bo == 0 {
		goto T
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bp = 0
	base.MemoryFill(m, J+dB+bp, bp, bo)
T:
	dC = *(*int32)(unsafe.Add(a, _consts[1]))
	af = dC
p:
	*(*int32)(unsafe.Add(a, uint32(af+c))) = I
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
d:
	*(*float64)(unsafe.Add(a, uint32(l0))) = aU
	goto h
a:
	return
g:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = k
	co = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cu
	Fn2470(m, l0, b+48, b+32, b+16, b)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto h
n:
	if k != 7 {
		goto g
	}
	if bh == 0 {
		goto c
	}
	goto g
F:
	if k == 0 {
		goto c
	}
	bh = base.I32_trunc_sat_f64_u(aT)
	goto n
H:
	dy = Fn3698(m, bj, 72)
	a = m.M
	c = dy
	goto I
q:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cF
	if base.F64_ne(s, float64(0)) != 0 {
		goto U
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	al = O + c
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(am) <= uint32(N) {
		ao = O
		goto r
	}
	an = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if uint32(an) <= uint32(N) {
		ao = O
		goto r
	}
	if uint32(am) < uint32(an) {
		goto V
	}
	bw = an
W:
	bx = (bw - N) << 3
	if bx == 0 {
		goto X
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	by = 0
	base.MemoryFill(m, O+dJ+by, by, bx)
X:
	dK = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = dK
r:
	*(*int32)(unsafe.Add(a, uint32(ao+c))) = N
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
Y:
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cD
	Fn1507(m, b+944, b+640)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto q
j:
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	dH = *(*int32)(unsafe.Add(a, uint32(bv+c)+4))
	*(*int64)(unsafe.Add(a, uint32(bv+dH))) = aa
	*(*float64)(unsafe.Add(a, uint32(l0))) = aU
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto h
k:
	aa = a0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto j
Z:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aa
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto k
	}
aa:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto s
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto s
	}
	bu = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
ab:
	aa = base.I64_extend_i32_u(bu) | -2212217395085312
	goto j
ac:
	a2 = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(a2) {
		goto ad
	}
	a3 = a2
ae:
	aa = a3
	goto j
o:
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cz&4294967167 != 67 {
		goto Y
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cB
	goto q
i:
	K = 1
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = L + c
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(ah) <= uint32(K) {
		aj = L
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(ai) <= uint32(K) {
		aj = L
		goto t
	}
	if uint32(ah) < uint32(ai) {
		goto af
	}
	bq = ai
ag:
	br = (bq - K) << 3
	if br == 0 {
		goto ah
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	base.MemoryFill(m, L+dD+8, int32(0), br)
ah:
	dE = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = dE
t:
	*(*int32)(unsafe.Add(a, uint32(aj+c))) = K
	g = *(*float64)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a1 = a0 + -1
	if 3 < uint64(a1) {
		goto k
	}
	switch base.I32_wrap_i64(a1) {
	default:
		goto ac
	case 1, 2:
		goto k
	case 3:
		goto Z
	}
u:
	s = float64(4.294967295e+09)
	goto o
K:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4751297606873776128
	if n == 0 {
		goto i
	}
	goto u
L:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4751297606873776128
	if n != 0 {
		goto u
	}
	goto i
J:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = aV
	if aZ != 1 {
		goto M
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cw
	goto N
P:
	cc = base.F64_add(aX, cb)
	goto Q
R:
	bn = ad
	goto S
af:
	bq = ah
	goto ag
ad:
	a3 = 9221120237041090560
	goto ae
s:
	dF = 0
	bs = Fn3676(m, dF, 4)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = bs + dG
	a4 = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(ak))) = base.F64_lt(g, float64(0))
	if uint64(a4) < 4294967296 {
		goto ai
	}
	bt = 2
aj:
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = bt
	bu = bs
	goto ab
ai:
	bt = 1
	goto aj
U:
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	ec = *(*float64)(unsafe.Add(a, uint32(l1)))
	ap = P + base.I32_trunc_sat_f64_u(ec)
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	ed = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = P + base.I32_trunc_sat_f64_u(ed)
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if bz != -1 {
		e = bz
		goto v
	}
	X = float64(0)
	dL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	R = *(*int32)(unsafe.Add(a, uint32(P+(dL-Q)+-4)))
	if R < 0 {
		d = X
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 83 <= u {
		goto ak
	}
	v = 1
l:
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if -1 < aq {
		goto al
	}
	if R < Q {
		d = X
		goto e
	}
	t = base.F64_floor(base.F64_div(base.F64_convert_i32_s(R-Q), base.F64_convert_i32_u(v)))
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto w
	}
	ar = base.I32_trunc_sat_f64_s(t)
am:
	if ar < 0 {
		d = X
		goto e
	}
	bE = ar
an:
	d = base.F64_convert_i32_u(bE)
e:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto x
	}
	e = base.I32_trunc_sat_f64_s(d)
v:
	switch e {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
	}
	if e <= h {
		goto aq
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c7
	Fn3781(m, b+944, c, b+112)
	a = m.M
	el = *(*float64)(unsafe.Add(a, uint32(b)+944))
	f = base.I32_trunc_sat_f64_s(el)
b:
	b7 = 0
	if b7 < f {
		goto ar
	}
	r = b7
as:
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	aP = V + c
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(aQ) <= uint32(r) {
		aS = V
		goto y
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if uint32(aR) <= uint32(r) {
		aS = V
		goto y
	}
	if uint32(aQ) < uint32(aR) {
		goto at
	}
	b8 = aR
au:
	b9 = (b8 - r) << 3
	if b9 == 0 {
		goto av
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	base.MemoryFill(m, V+d8+r<<3, int32(0), b9)
av:
	d9 = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = d9
y:
	*(*int32)(unsafe.Add(a, uint32(aS+c))) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
V:
	bw = am
	goto W
ak:
	if !(85 <= uint32(u)) {
		v = 2
		goto l
	}
	if !(87 <= uint32(u)) {
		v = 4
		goto l
	}
	if u == 90 {
		goto aw
	}
	bA = 8
ax:
	if u == 89 {
		goto ay
	}
	bB = bA
az:
	v = bB
	goto l
aw:
	bA = 4
	goto ax
ay:
	bB = 2
	goto az
w:
	if base.F64_lt(t, float64(0)) != 0 {
		goto aA
	}
	bC = 2147483647
aB:
	if base.F64_ne(t, t) != 0 {
		goto aC
	}
	bD = bC
aD:
	ar = bD
	goto am
al:
	if aq*v+Q <= R {
		bE = aq
		goto an
	}
	d = X
	goto e
aA:
	bC = -2147483648
	goto aB
aC:
	bD = 0
	goto aD
x:
	if base.F64_lt(d, float64(0)) != 0 {
		goto aE
	}
	bF = 2147483647
aF:
	if base.F64_ne(d, d) != 0 {
		goto aG
	}
	bG = bF
aH:
	e = bG
	goto v
aE:
	bF = -2147483648
	goto aF
aG:
	bG = 0
	goto aH
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = 0
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bK == 67 {
		goto aI
	}
	if bK != 195 {
		goto aJ
	}
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	if dN < 1 {
		goto aK
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	j = base.F64_convert_i32_u(dO)
aL:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto z
	}
	bN = base.I32_trunc_sat_f64_s(j)
aM:
	if 1 <= h {
		goto aN
	}
	cd = float64(0)
	aE = 0
aO:
	if base.F64_gt(s, base.F64_convert_i32_s(aE)) == 0 {
		f = aE
		goto b
	}
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(h)
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = D
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c1
	Fn2109(m, b+944, b+400, b+384, b+368)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	ej = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a8
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c5
	Fn3781(m, b+944, c, b+352)
	a = m.M
	ek = *(*float64)(unsafe.Add(a, uint32(b)+944))
	f = base.I32_trunc_sat_f64_s(ek)
	goto b
ao:
	bH = 0
	if h < 1 {
		f = bH
		goto b
	}
	if base.F64_gt(s, float64(0)) == 0 {
		f = bH
		goto b
	}
	bI = 0
	as = bI
	at = bI
aP:
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(at)
	au = at + 1
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(au)
	cG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = B
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = B
	Fn2109(m, b+944, b+624, b+608, b+592)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	ee = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a5
	cK = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cK
	Fn3781(m, b+944, c, b+576)
	a = m.M
	if h <= au {
		goto aQ
	}
	bJ = as + 1
	if bJ < as {
		goto aR
	}
	av = bJ
aS:
	if base.F64_gt(s, base.F64_convert_i32_s(av)) != 0 {
		as = av
		at = au
		goto aP
	}
aQ:
	ef = *(*float64)(unsafe.Add(a, uint32(b)+944))
	f = base.I32_trunc_sat_f64_s(ef)
	goto b
aR:
	av = 2147483647
	goto aS
A:
	eg = *(*float64)(unsafe.Add(a, uint32(b)+944))
	j = eg
	goto aL
aI:
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cS
	Fn1655(m, b+944, b+560, b+544)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto A
aJ:
	Fn3696(m, 42, 50296)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cO
	Fn1942(m, b+944, b+528, b+512)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto A
z:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aT
	}
	bL = 2147483647
aU:
	if base.F64_ne(j, j) != 0 {
		goto aV
	}
	bM = bL
aW:
	bN = bM
	goto aM
aT:
	bL = -2147483648
	goto aU
aV:
	bM = 0
	goto aW
aN:
	aw = 0
	w = aw
	ax = aw
	x = aw
aX:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(ap+4+w))))
	if bN != dS {
		aC = ax
		aD = x
		goto B
	}
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(x)
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a6
	cT = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cV
	dT = Fn3801(m, b+496, b+480)
	a = m.M
	if 1 < uint32(dT) {
		goto aY
	}
	bO = 0
	if bO < x {
		goto aZ
	}
	o = bO
a0:
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = S + c
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(az) <= uint32(o) {
		aB = S
		goto C
	}
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if uint32(aA) <= uint32(o) {
		aB = S
		goto C
	}
	if uint32(az) < uint32(aA) {
		goto a1
	}
	bP = aA
a2:
	bQ = (bP - o) << 3
	if bQ == 0 {
		goto a3
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	base.MemoryFill(m, S+dU+o<<3, int32(0), bQ)
a3:
	dV = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = dV
C:
	*(*int32)(unsafe.Add(a, uint32(aB+c))) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
a4:
	cd = base.F64_convert_i32_s(aC)
	aE = aD
	goto aO
B:
	bR = w + 1
	if bR < h {
		w = bR
		ax = aC
		x = aD
		goto aX
	}
	goto a4
aY:
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_s(ax)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(w)
	cW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cX = *(*int64)(unsafe.Add(a, uint32(l1)))
	cY = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = C
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cW
	Fn2109(m, b+944, b+464, b+448, b+432)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	eh = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a7
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c0
	Fn3781(m, b+944, c, b+416)
	a = m.M
	ei = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aC = w + 1
	aD = base.I32_trunc_sat_f64_s(ei)
	goto B
aZ:
	o = x
	goto a0
a1:
	bP = az
	goto a2
aq:
	aF = 0
	aG = h - e
	if aG < aF {
		U = aF
		aO = aF
		goto m
	}
	bS = 1
	if bS < e {
		goto a5
	}
	bT = bS
a6:
	bU = 4
	bV = 0
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	y = bV
	z = bV
a7:
	A = z
a8:
	if 1 <= e {
		goto a9
	}
	aH = z
ba:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(y)
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bc
	de = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dg
	d3 = Fn3801(m, b+272, b+256)
	a = m.M
	if 1 < uint32(d3) {
		goto bb
	}
	b2 = 0
	if b2 < y {
		goto bc
	}
	q = b2
bd:
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	aI = T + c
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if uint32(aJ) <= uint32(q) {
		aL = T
		goto D
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if uint32(aK) <= uint32(q) {
		aL = T
		goto D
	}
	if uint32(aJ) < uint32(aK) {
		goto be
	}
	b3 = aK
bf:
	b4 = (b3 - q) << 3
	if b4 == 0 {
		goto bg
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	base.MemoryFill(m, T+d4+q<<3, int32(0), b4)
bg:
	d5 = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = d5
D:
	*(*int32)(unsafe.Add(a, uint32(aL+c))) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
m:
	if base.F64_gt(s, base.F64_convert_i32_s(U)) == 0 {
		f = U
		goto b
	}
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_s(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_s(h)
	dm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dn = *(*int64)(unsafe.Add(a, uint32(l1)))
	do = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	dp = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dm
	Fn2109(m, b+944, b+176, b+160, b+144)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+952))
	ep = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = be
	dq = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dq
	Fn3781(m, b+944, c, b+128)
	a = m.M
	eq = *(*float64)(unsafe.Add(a, uint32(b)+944))
	f = base.I32_trunc_sat_f64_s(eq)
	goto b
a5:
	bT = e
	goto a6
bh:
	U = y
	aO = z
	goto m
f:
	b6 = A + 1
	if b6 < A {
		goto bi
	}
	aN = b6
bj:
	if aN <= aG {
		A = aN
		goto a8
	}
	goto bh
a9:
	if base.B2i32(bW|128 == 195) == 0 {
		goto G
	}
	p = 0
bk:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(ap+bU+A+p))))
	if bW != 195 {
		goto bl
	}
	a9 = 1
	dZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if dZ <= p {
		Y = math.Float64frombits(uint64(0x7ff8000000000000))
		l = a9
		goto E
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(i+bU+p))))
	Y = base.F64_convert_i32_u(d0)
	l = a9
E:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = Y
	bX = dY & 255
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(bX)
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bb
	dc = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dd
	bY = Fn3803(m, b+304, b+288)
	a = m.M
	if bY != 2 {
		b0 = bY
		goto bm
	}
	if base.I32_wrap_i64(l) == 2 {
		goto f
	}
	if l&4294967167 != 67 {
		goto f
	}
	if bX != 0 {
		goto f
	}
	bZ = base.I32_trunc_sat_f64_u(Y)
	if bZ == 0 {
		goto bn
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(P+bZ)))
	b0 = base.B2i32(d2 == 0)
bm:
	if b0 == 0 {
		goto f
	}
bn:
	b1 = p + 1
	if bT != b1 {
		p = b1
		goto bk
	}
	aH = A
	goto ba
bl:
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(p)
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	da = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c8
	Fn1655(m, b+944, b+336, b+320)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+952))
	em = *(*float64)(unsafe.Add(a, uint32(b)+944))
	Y = em
	l = db
	goto E
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aU
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(z)
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_s(aH)
	dh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	dk = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	Fn2109(m, b+944, b+240, b+224, b+208)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+952))
	en = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bd
	dl = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dl
	Fn3781(m, b+944, c, b+192)
	a = m.M
	eo = *(*float64)(unsafe.Add(a, uint32(b)+944))
	b5 = base.I32_trunc_sat_f64_s(eo)
	aM = aH + e
	if aM <= aG {
		y = b5
		z = aM
		goto a7
	}
	U = b5
	aO = aM
	goto m
bc:
	q = y
	goto bd
be:
	b3 = aJ
	goto bf
bi:
	aN = 2147483647
	goto bj
ar:
	r = f
	goto as
at:
	b8 = aQ
	goto au
}
func Fn1894(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, bu, b, ak, G, H, I, e, h, f, al, bv, am, an, ao, bw int32
	var bx, by, ap, aq, bz, bA, ar, W, X, z, as, bB, bC, at, bD, au int32
	var bE, av, aw, j, k, ax, bF, bG, bH, bI, bJ, bK, bL, ay, az, aA int32
	var aB, A, bM, c, bN, J, bO, aC, bP, bQ, p, q, aD, aE, bR, bS int32
	var g, bT, K, L, Y, aF, Z, aG, bU, bV, bW, aH, aI, aa, bX, bY int32
	var aJ, ab, ac, B, aK, bZ, b0, aL, b1, aM, b2, aN, aO, t, N, aP int32
	var C, b3, b4, b5, b6, b7, ad, b8, b9, ca, aQ, cb, cc, aR, aS, cd int32
	var ce, aT, ae, af, D, aU, cf, cg, aV, ch, aW, ci, aX, aY, O, P int32
	var aZ, cj, ck, cl, cm, cn, l, i, co, a0, E, n, a1, ag, cp, cq int32
	var cr, cs, ct, cu, cv, cw, cx, cy, a2, a3, ah, a4, a5, cz, ai, cA int32
	var cB, cC, cD int32
	var d, u, cE, cF, v, cG, cH, w, cI, cJ, cK, cL, cM, a6, cN, a7 int64
	var o, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, x, a8, a9, y, ba int64
	var bb, bc, cY, cZ, c0, c1, c2, c3, bd, Q, c4, c5, R, c6, c7, c8 int64
	var c9, da, db, dc, dd, r, de, df, be, bf, bg, S, dg, dh, di, dj int64
	var bh, bi, bj, bk, bl, s, bm, dk, dl, dm, dn, do, dp, dq, dr, ds int64
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, T, dG, dH int64
	var dI, dJ, bn, bo, bp, U, dK, dL, dM, bq int64
	var dN, br, dO, bs, dP, dQ, dR, aj, dS, dT, bt, V, dU float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = by, bA, bB, bG, bJ, bP, bW, bY, bZ, b4, b6, cc, ce, cf, ck, cm
	F = 0
	bu = m.G0
	b = bu - 1072
	m.G0 = b
	ak = -1
	G = F
	H = F
	I = F
	e = F
x:
	switch ak + -1 {
	case 0:
		j = G
		k = H
		ax = I
		goto h
	case 1:
		t = G
		N = H
		aP = I
		C = e
		goto i
	case 2:
		O = G
		P = H
		aZ = I
		goto j
	default:
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	f = h + l1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	if al != 11 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = h
	Fn3681(m, l1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
b:
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	*(*int64)(unsafe.Add(a, uint32(l0))) = bq
	m.G0 = b + 1072
	return
a:
	cy = int32(m.ExcTag)
	dM = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cy == 0 {
		goto z
	}
	m.ExcPending = 1
A:
	return
e:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bp
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	dK = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dL
	Fn2465(m, b+640, b+104, b+88, b+72)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto b
f:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bn
	goto e
g:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(i)+33)))
	bt = *(*float64)(unsafe.Add(a, uint32(b)+904))
	if co != 1 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	if base.F64_ne(bt, float64(0)) != 0 {
		goto C
	}
	V = float64(2)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = V
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	switch a0 + -67 {
	case 0:
		goto k
	case 1, 2, 3, 4:
		goto E
	case 5:
		goto F
	default:
	}
	if a0 == 195 {
		goto k
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = l
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dt
	Fn1760(m, b+864, b+328, b+312)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
l:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = l
	dG = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	dI = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dJ
	Fn2465(m, b+560, b+296, b+280, b+264)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto b
j:
	if aZ != 0 {
		goto G
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bg
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = S
	dg = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dh
	Fn2465(m, b+624, b+504, b+488, b+472)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = cl + -1
	di = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = 4607182418800017408
	bh = 2
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bh
	dS = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(b)+904)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bh
	l = O
	i = P
	goto g
H:
	de = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = df
	if al != 0 {
		goto I
	}
	aj = float64(1)
J:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = aj
	be = 2
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = be
	*(*float64)(unsafe.Add(a, uint32(b)+904)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = be
	cb = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if cb != 6 {
		l = h
		i = f
		goto g
	}
	cc = 0
	aR = *(*int32)(unsafe.Add(a, _consts[32]))
	aS = aR + 1
	*(*int32)(unsafe.Add(a, _consts[32])) = aS
	cd = *(*int32)(unsafe.Add(a, _consts[33]))
	if aR < cd {
		aW = aS
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = h
	ce = 0
	aT = *(*int32)(unsafe.Add(a, _consts[32]))
	ae = *(*int32)(unsafe.Add(a, _consts[33]))
	if aT <= ae {
		aU = ae
		goto K
	}
	af = ae
L:
	if af != 0 {
		goto M
	}
	D = 8
N:
	if D < aT {
		af = D
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = D
	aU = D
K:
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[34]))
	aV = Fn1424(m, cg, aU*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[34])) = aV
	if aV != 0 {
		goto O
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if aP != 0 {
		goto P
	}
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = t
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	da = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = db
	Fn3641(m, b+688, b+56, b+40, b+24, b+8)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = b5 + -1
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = p
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c3
	aD = b + 720
	aE = b + 120
	bR = 0
	bS = m.G0
	g = bS - 48
	m.G0 = g
	bT = *(*int32)(unsafe.Add(a, _consts[1]))
	K = Fn3775(m, bR, 2)
	a = m.M
	L = bT + K
	dQ = *(*float64)(unsafe.Add(a, uint32(aE)))
	*(*float64)(unsafe.Add(a, uint32(L)+24)) = dQ
	bd = *(*int64)(unsafe.Add(a, uint32(aE)+8))
	*(*uint8)(unsafe.Add(a, uint32(L)+32)) = uint8(bd)
	if uint32(base.I32_wrap_i64(bd)) < 3 {
		goto Q
	}
	Fn3725(m, K)
	a = m.M
Q:
	Y = 2
	*(*uint8)(unsafe.Add(a, uint32(L)+16)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 0
	aF = 0
	Z = Fn3767(m, aF, Y)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, _consts[72]))
	bU = Fn3774(m, aG+Y, K)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(bU)
	Q = 6
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = Q
	c4 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = c4
	Fn3773(m, Z, aF, g+16)
	a = m.M
	bV = Fn3774(m, aG+3, K)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(bV)
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Q
	c5 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = c5
	Fn3773(m, Z, 1, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_convert_i32_u(Z)
	m.G0 = g + 48
	bW = 0
	aH = *(*int32)(unsafe.Add(a, _consts[32]))
	aI = aH + 1
	*(*int32)(unsafe.Add(a, _consts[32])) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 72
	dR = *(*float64)(unsafe.Add(a, uint32(b)+720))
	aa = base.I32_trunc_sat_f64_u(dR)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(aa)
	bX = *(*int32)(unsafe.Add(a, _consts[33]))
	if aH < bX {
		aM = aI
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = p
	bY = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[32]))
	ab = *(*int32)(unsafe.Add(a, _consts[33]))
	if aJ <= ab {
		aK = ab
		goto R
	}
	ac = ab
S:
	if ac != 0 {
		goto T
	}
	B = 8
U:
	if B < aJ {
		ac = B
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = B
	aK = B
R:
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[34]))
	aL = Fn1424(m, b0, aK*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[34])) = aL
	if aL != 0 {
		goto V
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if ax != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = j
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cM
	Fn1563(m, b+784, b+216)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = bH + -1
	br = *(*float64)(unsafe.Add(a, uint32(b)+784))
	*(*float64)(unsafe.Add(a, uint32(b)+984)) = br
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = a6
	bI = *(*int32)(unsafe.Add(a, _consts[73]))
	if bI != 0 {
		a7 = a6
		bs = br
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = j
	bJ = Fn1832(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	cN = int64(*(*uint32)(unsafe.Add(a, uint32(b)+976)))
	dO = *(*float64)(unsafe.Add(a, uint32(b)+984))
	a7 = cN
	bs = dO
X:
	if base.I32_wrap_i64(a7) != 6 {
		p = j
		q = k
		goto c
	}
	if base.I32_trunc_sat_f64_u(bs) != 73768 {
		p = j
		q = k
		goto c
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cP
	bL = 0
	ay = Fn1893(m, b+200, b+184, bL)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cR
	az = 1
	aA = Fn1893(m, b+168, b+152, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = j
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cT
	aB = b + 736
	A = b + 136
	bM = m.G0
	c = bM - 96
	m.G0 = c
	bN = *(*int32)(unsafe.Add(a, _consts[1]))
	dP = *(*float64)(unsafe.Add(a, uint32(A)))
	J = bN + base.I32_trunc_sat_f64_u(dP)
	*(*uint8)(unsafe.Add(a, uint32(J)+34)) = uint8(az)
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(J)+32)))
	switch bO {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
	y = *(*int64)(unsafe.Add(a, uint32(J)))
	if 18444492273895866367 < uint64(y) {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = y
o:
	ba = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = bb
	*(*int64)(unsafe.Add(a, uint32(c))) = bb
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ba
	Fn2054(m, c+64, aA, c)
	a = m.M
p:
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(aB))) = bc
	m.G0 = c + 96
	goto b
y:
	u = *(*int64)(unsafe.Add(a, uint32(f)))
	if 18444492273895866367 < uint64(u) {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = u
q:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cF
	v = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if 18444492273895866367 < uint64(v) {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = v
r:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cH
	w = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if 18444492273895866367 < uint64(w) {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = w
s:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cJ
	bw = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if bw != 1 {
		goto H
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if bx != 6 {
		p = h
		q = f
		goto c
	}
	dN = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	if base.I32_trunc_sat_f64_u(dN) != 79312 {
		p = h
		q = f
		goto c
	}
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1000)))
	if cK != 32 {
		p = h
		q = f
		goto c
	}
	by = 0
	ap = *(*int32)(unsafe.Add(a, _consts[32]))
	aq = ap + 1
	*(*int32)(unsafe.Add(a, _consts[32])) = aq
	bz = *(*int32)(unsafe.Add(a, _consts[33]))
	if ap < bz {
		au = aq
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = h
	bA = 0
	ar = *(*int32)(unsafe.Add(a, _consts[32]))
	W = *(*int32)(unsafe.Add(a, _consts[33]))
	if ar <= W {
		as = W
		goto ae
	}
	X = W
af:
	if X != 0 {
		goto ag
	}
	z = 8
ah:
	if z < ar {
		X = z
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = z
	as = z
ae:
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[34]))
	at = Fn1424(m, bC, as*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[34])) = at
	if at != 0 {
		goto ai
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	if u&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1064)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+1068)) = h
		am = b + 832
		*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto q
ac:
	if v&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1064)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+1068)) = h
		an = b + 816
		*(*int64)(unsafe.Add(a, uint32(an)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto r
ad:
	if w&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1064)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+1068)) = h
		ao = b + 800
		*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto s
t:
	bE = *(*int32)(unsafe.Add(a, _consts[34]))
	av = bE + au*164 + -164
	aw = b + 524
	if aw == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	j = h
	k = f
	ax = 0
	goto h
ai:
	bD = *(*int32)(unsafe.Add(a, _consts[32]))
	au = bD
	goto t
ag:
	z = X << 1
	goto ah
aj:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = j
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cZ
	c0 = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c0
	c1 = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c1
	Fn1631(m, b+1040, b+248, b+232)
	a = m.M
	goto b
Z:
	x = *(*int64)(unsafe.Add(a, uint32(J)))
	if 18444492273895866367 < uint64(x) {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = x
u:
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = a9
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = a9
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = a8
	Fn2054(m, c+64, ay, c+48)
	a = m.M
	goto p
Y:
	cU = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cV
	aC = c + 80
	Fn2162(m, aC, c+32, ay)
	a = m.M
	cW = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cX
	Fn2052(m, aC, c+16, aA)
	a = m.M
	goto p
ak:
	if x&4398046511104 != 0 {
		Fn3677(m, c+64, x)
		a = m.M
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto u
aa:
	if y&4398046511104 != 0 {
		Fn3677(m, c+64, y)
		a = m.M
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto o
n:
	b2 = *(*int32)(unsafe.Add(a, _consts[34]))
	aN = b2 + aM*164 + -164
	aO = b + 524
	if aO == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	t = p
	N = q
	aP = 0
	C = aa
	goto i
V:
	b1 = *(*int32)(unsafe.Add(a, _consts[32]))
	aM = b1
	goto n
T:
	B = ac << 1
	goto U
al:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = b7 + -1
	dc = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dc
	dd = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dd
	ad = t + C
	b8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(b8) < 2 {
		goto f
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if uint32(b9) <= 1 {
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	r = *(*int64)(unsafe.Add(a, uint32(t+ca)+8))
	if r == 0 {
		goto f
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = r
		goto e
	}
	if r&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1064)) = N
		*(*int32)(unsafe.Add(a, uint32(b)+1060)) = C
		*(*int32)(unsafe.Add(a, uint32(b)+1068)) = t
		aQ = b + 672
		*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto e
I:
	aj = float64(0)
	goto J
m:
	ci = *(*int32)(unsafe.Add(a, _consts[34]))
	aX = ci + aW*164 + -164
	aY = b + 524
	if aY == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	O = h
	P = f
	aZ = 0
	goto j
O:
	ch = *(*int32)(unsafe.Add(a, _consts[32]))
	aW = ch
	goto m
M:
	D = af << 1
	goto N
am:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = cn + -1
	bi = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bi
	bj = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 0
	bk = 2
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bk
	dT = *(*float64)(unsafe.Add(a, uint32(b)+600))
	*(*float64)(unsafe.Add(a, uint32(b)+904)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bk
	l = O
	i = P
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = l
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dF
	Fn1680(m, b+864, b+392, b+376)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto l
B:
	if base.F64_eq(bt, float64(0)) != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = l
	du = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dx
	Fn1562(m, b+544, b+424, b+408)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto b
C:
	V = float64(1)
	goto D
F:
	E = base.I32_trunc_sat_f64_u(V)
	if 2147483646 < uint32(E) {
		goto v
	}
	if base.F64_ne(V, base.F64_convert_i32_u(E)) != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = l
	n = b + 848
	dU = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = a1 + base.I32_trunc_sat_f64_u(dU)
	cp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(cp) <= uint32(E) {
		goto ao
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(E) < uint32(cq) {
		goto ap
	}
ao:
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(n))) = bl
d:
	do = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dp
	goto l
v:
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = l
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dn
	Fn1760(m, b+848, b+360, b+344)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto d
ap:
	cr = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	s = *(*int64)(unsafe.Add(a, uint32(a1+cr+E<<3)))
	if s == 0 {
		bm = 0
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = bm
		*(*int64)(unsafe.Add(a, uint32(n))) = bm
		goto d
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(n))) = s
		goto d
	}
	if s&4398046511104 != 0 {
		Fn3677(m, n, s)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto d
an:
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = l
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dB
	Fn1631(m, b+528, b+456, b+440)
	a = m.M
	goto b
z:
	a2 = int32(dM)
	m.G0 = b
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = b + 524
	a5 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if a5 == 0 {
		goto w
	}
	if a4 == 0 {
		goto w
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cz == a4 {
		goto aq
	}
	ai = 0
ar:
	if ai != 0 {
		cA = *(*int32)(unsafe.Add(a, uint32(b)+1068))
		cB = *(*int32)(unsafe.Add(a, uint32(b)+1064))
		cC = *(*int32)(unsafe.Add(a, uint32(b)+1060))
		ak = ai
		G = cA
		H = cB
		I = a3
		e = cC
		goto x
	}
	Fn21(m, ah, a3)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	ai = a5
	goto ar
}
func Fn2053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aj, b1, b2, b3, b4, b5, b6, d, ak, n, al, am, an, Z, o, b7 int64
	var t, ao, ap, b8, b9, ca, cb, cc, aq, F, ar, cd, ce, cf, cg, u int64
	var G, as, H, ch, ci, cj, at, p, au, av, aw, ax, ay, ck, cl, az int64
	var aA, aB, aC, aD, q, aE, cm, cn, aF, aG, co, cp, cq, cr, cs, aH int64
	var I, aI, ct, cu, cv, cw, aJ, aK, aL, aM, cx, cy, cz, cA, cB, aN int64
	var J, aO, cC, cD, cE, cF, aP, r, aQ, aR, aS, aT, aU, aV, aW, cG int64
	var cH, cI, cJ, cK, aX, K, aY, cL, cM, cN, cO, aZ int64
	var cP, b, cQ, cR, v, w, A, cS, cT, a0, cU, B, cV, cW, a1, cX int32
	var cY, a2, a3, cZ, c, a4, x, c0, c1, c2, a5, a6, a7, L, c3, c4 int32
	var c5, c6, a8, a9, ba, bb, aa, N, c7, c8, c9, da, C, db, bc, O int32
	var bd, be, bf, ab, P, dc, dd, de, df, e, dg, Q, bg, bh, dh, bi int32
	var di, bj, bk, dj, f, bl, dk, dl, dm, bm, dn, bn, ac, do, dp, dq int32
	var bo, dr, ds, bp, bq, dt, D, br, bs, ad, R, du, dv, dw, dx, g int32
	var dy, S, bt, bu, dz, bv, dA, bw, bx, dB, h, dC, by, dD, dE, dF int32
	var bz, bA, dG, bB, bC, bD, ae, T, dH, dI, dJ, dK, i, dL, U, bE int32
	var bF, dM, bG, dN, bH, bI, dO, j, bJ, dP, dQ, bK, dR, bL, dS, dT int32
	var bM, bN, dU, af, dV, dW, dX, bO, bP, bQ, ag, V, dY, dZ, d0, d1 int32
	var k, d2, W, bR, bS, d3, bT, d4, bU, bV, d5, l, bW, d6, d7, d8 int32
	var bX, d9, bY, ea, eb, bZ, b0, ec, ed, ee, ef, eg, eh int32
	var X, ei, ah, ej, y, ai, E, ek, z, s, Y, el, em float64
	_ = dC
	aj = 0
	cP = m.G0
	b = cP - 928
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aj
	cQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cQ != 6 {
		goto j
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b6
	Fn2465(m, b+912, b+672, b+656, b+640)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+920))
	X = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if l7 != 3 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	ei = *(*float64)(unsafe.Add(a, uint32(l2)))
	w = v + base.I32_trunc_sat_f64_u(ei)
	A = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(A) < 2 {
		goto l
	}
	cS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if 1 < uint32(cS) {
		goto m
	}
l:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ak
	B = A
d:
	am = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = am
	ah = float64(0)
	Z = 0
	if uint32(B) < 3 {
		t = Z
		y = ah
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(cV) < 3 {
		t = Z
		y = ah
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(w)+4))
	o = *(*int64)(unsafe.Add(a, uint32(v+cW)+16))
	if o == 0 {
		t = Z
		y = ah
		goto b
	}
	if 18444492273895866367 < uint64(o) {
		goto n
	}
	t = 1
	y = base.F64_reinterpret_i64(o)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	ao = 4676708937070804992
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ap
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b8
	Fn1760(m, b+912, b+112, b+96)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if cY != 6 {
		goto o
	}
	a2 = 2
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[74]))) = a2
	*(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[75]))) = 4506417125916672
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ca
	a3 = 1049216
	Fn3770(m, a3, 0, b+80)
	a = m.M
	cb = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cc
	Fn3770(m, a3, 1, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[75]))) = a2
	aq = 4697257160126496768
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aq
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = F
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	cd = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cg
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	Fn3641(m, b+784, b+48, b+32, b+16, b)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
h:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
	m.G0 = b + 928
	return
p:
	Fn3696(m, 42, 51720)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn3696(m, 42, 51720)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn3696(m, 42, 51720)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn3696(m, 42, 51720)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn3696(m, 42, 53480)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
k:
	ai = float64(0)
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*float64)(unsafe.Add(a, uint32(l5)))
	a4 = base.I32_trunc_sat_f64_u(E)
	x = c + a4
	c0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(c0) < 2 {
		z = ai
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(c1) < 2 {
		z = ai
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	u = *(*int64)(unsafe.Add(a, uint32(c+c2)+8))
	if u == 0 {
		z = ai
		goto c
	}
	if 18444492273895866367 < uint64(u) {
		goto s
	}
	z = base.F64_reinterpret_i64(u)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 72
	a6 = base.I32_trunc_sat_f64_u(z)
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(a6)
	s = base.F64_convert_i32_s(l6)
	if -1 < l6 {
		L = l6
		goto t
	}
	if base.F64_gt(s, float64(0)) != 0 {
		goto u
	}
	a7 = 0
v:
	L = a7
t:
	if 2147483646 < uint32(L) {
		goto i
	}
	if base.F64_ne(s, base.F64_convert_i32_u(L)) != 0 {
		goto i
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = G
	Fn3773(m, a6, L, b+576)
	a = m.M
w:
	c4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if c4 == 0 {
		goto x
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if c5 != 0 {
		goto y
	}
x:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = at
e:
	av = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aw
	ax = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ax
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ay
	Fn3800(m, b+800, b+560, b+544)
	a = m.M
	ck = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cl
	a9 = 0
	Fn3773(m, a4, a9, b+528)
	a = m.M
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ba<<1)+uint32(_consts[54]))))
	aa = ba * 12
	N = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[55])))
	c7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[56])))
	if uint32(c7) <= uint32(N) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[55]))) = N + bb
	c8 = *(*int32)(unsafe.Add(a, _consts[57]))
	c9 = 72
	*(*uint8)(unsafe.Add(a, uint32(c8+int32(uint32(N)>>4)))) = uint8(c9)
	C = N
A:
	db = 0
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	O = bc + C
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = db
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 4
	bd = C + 16
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(O))) = a9
	base.MemoryFill(m, bc+bd, int32(0), int32(32))
	az = 2
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = az
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = az
	Fn3773(m, C, 0, b+512)
	a = m.M
	Y = base.F64_convert_i32_u(C)
	switch l7 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	em = *(*float64)(unsafe.Add(a, uint32(l2)))
	af = c + base.I32_trunc_sat_f64_u(em)
	dV = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(dV) < 2 {
		goto D
	}
	dW = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if 1 < uint32(dW) {
		goto E
	}
D:
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aP
f:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aR
	aT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bP = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(bP<<1)+uint32(_consts[54]))))
	ag = bP * 12
	V = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[55])))
	dY = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[56])))
	if uint32(dY) <= uint32(V) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[55]))) = V + bQ
	dZ = *(*int32)(unsafe.Add(a, _consts[57]))
	d0 = 37
	*(*uint8)(unsafe.Add(a, uint32(dZ+int32(uint32(V)>>4)))) = uint8(d0)
	k = V
G:
	d2 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(d2+k))) = 0
	W = k + 32
	bR = 0
H:
	bS = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[1]))
	bT = d3 + W
	*(*uint8)(unsafe.Add(a, uint32(bT+-16))) = uint8(bS)
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(bT+-24))) = aU
	d4 = *(*int32)(unsafe.Add(a, _consts[1]))
	bU = d4 + W
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(bS)
	*(*int64)(unsafe.Add(a, uint32(bU+-8))) = aU
	bV = bR + 2
	if 4 != bV {
		W = W + 32
		bR = bV
		goto H
	}
	d5 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(d5+k)+4)) = 4
	l = c + k
	*(*uint8)(unsafe.Add(a, uint32(l)+48)) = uint8(aT)
	*(*float64)(unsafe.Add(a, uint32(l)+40)) = E
	if uint32(base.I32_wrap_i64(aT)) < 3 {
		goto I
	}
	Fn3725(m, k)
	a = m.M
I:
	bW = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+64)) = uint8(bW)
	*(*float64)(unsafe.Add(a, uint32(l)+56)) = s
	*(*uint8)(unsafe.Add(a, uint32(l)+32)) = uint8(bW)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4613937818241073152
	d6 = 72
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(d6)
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = Y
	Fn3725(m, k)
	a = m.M
	d7 = 0
	d8 = *(*int32)(unsafe.Add(a, _consts[72]))
	bX = Fn3676(m, d7, 6)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, _consts[1]))
	bY = bX + d9
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(bY))) = d8 + 9
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = X
	aV = 4676708937070804992
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(bX)
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aW
	cG = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aV
	Fn1760(m, b+912, b+240, b+224)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if eb != 6 {
		goto p
	}
	bZ = 2
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))) = bZ
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = 4506417125916672
	cH = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cI
	b0 = 1049216
	Fn3770(m, b0, 0, b+208)
	a = m.M
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cK
	Fn3770(m, b0, 1, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = bZ
	aX = 4697257160126496768
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aX
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = K
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aY
	cL = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aX
	Fn3641(m, b+688, b+176, b+160, b+144, b+128)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto h
m:
	cT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	n = *(*int64)(unsafe.Add(a, uint32(v+cT)+8))
	if n == 0 {
		al = 0
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = al
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = al
		B = A
		goto d
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = n
		B = A
		goto d
	}
	if n&4398046511104 != 0 {
		a0 = b + 912
		*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		cU = *(*int32)(unsafe.Add(a, uint32(w)))
		B = cU
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	B = A
	goto d
n:
	if o&4398046511104 != 0 {
		a1 = b + 912
		*(*int64)(unsafe.Add(a, uint32(a1)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a1))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		b7 = *(*int64)(unsafe.Add(a, uint32(b)+920))
		ej = *(*float64)(unsafe.Add(a, uint32(b)+912))
		t = b7
		y = ej
		goto b
	}
	t = int64(uint64(o)>>43) & 255
	y = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto b
s:
	if u&4398046511104 != 0 {
		a5 = b + 912
		*(*int64)(unsafe.Add(a, uint32(a5)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a5))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		ek = *(*float64)(unsafe.Add(a, uint32(b)+912))
		z = ek
		goto c
	}
	z = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto c
u:
	a7 = -1
	goto v
i:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = s
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = as
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = H
	ch = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = H
	cj = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cj
	Fn1765(m, b+912, b+624, b+608, b+592)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto w
y:
	c6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	p = *(*int64)(unsafe.Add(a, uint32(c+c6)))
	if p == 0 {
		au = 0
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = au
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = au
		goto e
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = p
		goto e
	}
	if p&4398046511104 != 0 {
		a8 = b + 912
		*(*int64)(unsafe.Add(a, uint32(a8)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a8))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto e
z:
	da = Fn3698(m, bb, 72)
	a = m.M
	C = da
	goto A
C:
	D = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	br = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br<<1)+uint32(_consts[54]))))
	ad = br * 12
	R = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[55])))
	du = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[56])))
	if uint32(du) <= uint32(R) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[55]))) = R + bs
	dv = *(*int32)(unsafe.Add(a, _consts[57]))
	dw = 37
	*(*uint8)(unsafe.Add(a, uint32(dv+int32(uint32(R)>>4)))) = uint8(dw)
	g = R
K:
	dy = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(dy+g))) = 0
	S = g + 32
	bt = 0
L:
	bu = 0
	dz = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = dz + S
	*(*uint8)(unsafe.Add(a, uint32(bv+-16))) = uint8(bu)
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(bv+-24))) = aJ
	dA = *(*int32)(unsafe.Add(a, _consts[1]))
	bw = dA + S
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(bu)
	*(*int64)(unsafe.Add(a, uint32(bw+-8))) = aJ
	bx = bt + 2
	if 4 != bx {
		S = S + 32
		bt = bx
		goto L
	}
	dB = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(dB+g)+4)) = 4
	h = c + g
	*(*uint8)(unsafe.Add(a, uint32(h)+48)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = E
	dC = base.B2i32(uint32(D) < 3)
	if uint32(D) < 3 {
		goto M
	}
	Fn3725(m, g)
	a = m.M
M:
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+64)) = uint8(by)
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = s
	*(*uint8)(unsafe.Add(a, uint32(h)+32)) = uint8(by)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	dD = 72
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(dD)
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = Y
	Fn3725(m, g)
	a = m.M
	dE = 0
	dF = *(*int32)(unsafe.Add(a, _consts[72]))
	bz = dF + 9
	bA = Fn3676(m, dE, 6)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, _consts[1]))
	bB = bA + dG
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(bB))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(bA)
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(bC<<1)+uint32(_consts[54]))))
	ae = bC * 12
	T = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[55])))
	dH = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[56])))
	if uint32(dH) <= uint32(T) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[55]))) = T + bD
	dI = *(*int32)(unsafe.Add(a, _consts[57]))
	dJ = 37
	*(*uint8)(unsafe.Add(a, uint32(dI+int32(uint32(T)>>4)))) = uint8(dJ)
	i = T
O:
	dL = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(dL+i))) = 0
	U = i + 32
	bE = 0
P:
	bF = 0
	dM = *(*int32)(unsafe.Add(a, _consts[1]))
	bG = dM + U
	*(*uint8)(unsafe.Add(a, uint32(bG+-16))) = uint8(bF)
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(bG+-24))) = aK
	dN = *(*int32)(unsafe.Add(a, _consts[1]))
	bH = dN + U
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(bF)
	*(*int64)(unsafe.Add(a, uint32(bH+-8))) = aK
	bI = bE + 2
	if 4 != bI {
		U = U + 32
		bE = bI
		goto P
	}
	dO = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(dO+i)+4)) = 4
	j = c + i
	*(*uint8)(unsafe.Add(a, uint32(j)+48)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = E
	if uint32(D) < 3 {
		goto Q
	}
	Fn3725(m, i)
	a = m.M
Q:
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+64)) = uint8(bJ)
	*(*float64)(unsafe.Add(a, uint32(j)+56)) = s
	*(*uint8)(unsafe.Add(a, uint32(j)+32)) = uint8(bJ)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4611686018427387904
	dP = 72
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(dP)
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = Y
	Fn3725(m, i)
	a = m.M
	dQ = 0
	bK = Fn3676(m, dQ, 6)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, _consts[1]))
	bL = bK + dR
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(bL))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(bK)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = X
	aL = 4676708937070804992
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aM
	cx = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aL
	Fn1760(m, b+912, b+496, b+480)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if dT != 6 {
		goto q
	}
	bM = 2
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))) = bM
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = 4506417125916672
	cy = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cz
	bN = 1049216
	Fn3770(m, bN, 0, b+464)
	a = m.M
	cA = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cB
	Fn3770(m, bN, 1, b+448)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = bM
	aN = 4697257160126496768
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aN
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = J
	aO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aO
	cC = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aN
	Fn3641(m, b+832, b+432, b+416, b+400, b+384)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto h
B:
	aB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	be = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(be<<1)+uint32(_consts[54]))))
	ab = be * 12
	P = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[55])))
	dc = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[56])))
	if uint32(dc) <= uint32(P) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[55]))) = P + bf
	dd = *(*int32)(unsafe.Add(a, _consts[57]))
	de = 37
	*(*uint8)(unsafe.Add(a, uint32(dd+int32(uint32(P)>>4)))) = uint8(de)
	e = P
S:
	dg = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(dg+e))) = 0
	Q = e + 32
	bg = 0
T:
	bh = 0
	dh = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = dh + Q
	*(*uint8)(unsafe.Add(a, uint32(bi+-16))) = uint8(bh)
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(bi+-24))) = aC
	di = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = di + Q
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(bh)
	*(*int64)(unsafe.Add(a, uint32(bj+-8))) = aC
	bk = bg + 2
	if 4 != bk {
		Q = Q + 32
		bg = bk
		goto T
	}
	dj = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(dj+e)+4)) = 4
	f = c + e
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = E
	if uint32(base.I32_wrap_i64(aB)) < 3 {
		goto U
	}
	Fn3725(m, e)
	a = m.M
U:
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(bl)
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = s
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(bl)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 0
	dk = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(dk)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = Y
	Fn3725(m, e)
	a = m.M
	dl = 0
	dm = *(*int32)(unsafe.Add(a, _consts[72]))
	bm = Fn3676(m, dl, 6)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, _consts[1]))
	bn = bm + dn
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(bn))) = dm + 9
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(bm)
	el = *(*float64)(unsafe.Add(a, uint32(l2)))
	ac = c + base.I32_trunc_sat_f64_u(el)
	do = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(do) < 3 {
		goto V
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if 2 < uint32(dp) {
		goto W
	}
V:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aD
g:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cn
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	aF = 4676708937070804992
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aF
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aG
	co = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aF
	Fn1760(m, b+912, b+368, b+352)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if ds != 6 {
		goto r
	}
	bp = 2
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))) = bp
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = 4506417125916672
	cp = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cq
	bq = 1049216
	Fn3770(m, bq, 0, b+336)
	a = m.M
	cr = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cs
	Fn3770(m, bq, 1, b+320)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = bp
	aH = 4697257160126496768
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aH
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = I
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aI
	ct = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aH
	Fn3641(m, b+832, b+304, b+288, b+272, b+256)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto h
R:
	df = Fn3698(m, bf, 37)
	a = m.M
	e = df
	goto S
W:
	dq = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	q = *(*int64)(unsafe.Add(a, uint32(c+dq)+16))
	if q == 0 {
		aE = 0
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = aE
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = aE
		goto g
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = q
		goto g
	}
	if q&4398046511104 != 0 {
		bo = b + 912
		*(*int64)(unsafe.Add(a, uint32(bo)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bo))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto g
J:
	dx = Fn3698(m, bs, 37)
	a = m.M
	g = dx
	goto K
N:
	dK = Fn3698(m, bD, 37)
	a = m.M
	i = dK
	goto O
E:
	dX = *(*int32)(unsafe.Add(a, uint32(af)+4))
	r = *(*int64)(unsafe.Add(a, uint32(c+dX)+8))
	if r == 0 {
		aQ = 0
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = aQ
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = aQ
		goto f
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = r
		goto f
	}
	if r&4398046511104 != 0 {
		bO = b + 912
		*(*int64)(unsafe.Add(a, uint32(bO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto f
F:
	d1 = Fn3698(m, bQ, 37)
	a = m.M
	k = d1
	goto G
}
func Fn2153(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, bI, b, aO, w, X, Y, Z, az, bJ, bK, d, g, c, bL, bM int32
	var bN, aP, aQ, aA, x, aR, aa, bO, bP, aS, bQ, ab, bR, bS, aT, bT int32
	var aU, aV, bU, bV, aW, aB, aC, P, aX, bW, bX, aY, bY, aZ, bZ, a0 int32
	var a1, o, e, h, i, a2, b0, b1, b2, a3, b3, b4, a4, a5, b5, b6 int32
	var a6, aD, aE, Q, a7, b7, b8, a8, b9, a9, ca, ba, bb, D, E, F int32
	var G, bc, cb, cc, cd, ac, ad, ae, af, ce, cf, cg, ch, ci, cj, ck int32
	var cl, cm, ag, ah, ai, R, cn, co, aj, ak, S, al, bd, be, bf, aF int32
	var am, cp, cq, cr, an, aG, bg, bh, bi, cs, ct, cu, bj, bk, aH, bl int32
	var bm, cv, aI, cw, cx, cy, cz, cA int32
	var bn, j, p, aJ, cB, cC, bo, f, bp, aK, cD, y, cE, t, k, q float64
	var aL, cF, T, H, I, ao, U, ap, aq, ar, as, bq, cG, cH float64
	var br, l, r, u, cI, cJ, z, bs, cK, aM, A, cL, B, C, cM, v int64
	var n, s, aN, J, cN, V, bt, K, cO, cP, L, N, cQ, cR, at, W int64
	var cS, cT, bu, bv, au, cU, cV, cW, cX, cY, cZ, bw, bx, by, bz, c0 int64
	var c1, av, aw, bA, bB, ax, ay, bC, bD, bE, bF, c2, c3, c4, bG, bH int64
	var c5, c6, c7, c8, c9, da, db int64
	_, _, _, _, _, _, _, _ = bT, bV, bW, b4, b6, b7, cc, cf
	O = 0
	bn = float64(0)
	br = 0
	bI = m.G0
	b = bI - 816
	m.G0 = b
	aO = -1
	j = bn
	l = br
	p = bn
	r = br
	w = O
	X = O
	Y = O
	Z = O
	az = O
r:
	switch aO + -1 {
	case 0:
		k = j
		n = l
		q = p
		s = r
		o = w
		e = X
		h = Y
		i = Z
		a2 = az
		goto h
	case 1:
		H = j
		L = l
		I = p
		N = r
		D = w
		E = X
		F = Y
		G = Z
		bc = az
		goto i
	default:
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+800)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = Z
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cJ
	Fn2152(m, b+576, b+312)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aJ = float64(0)
	bK = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	cB = *(*float64)(unsafe.Add(a, uint32(b)+576))
	g = base.I32_trunc_sat_f64_u(cB)
	c = d + g
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if bL == bK {
		f = aJ
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bM == 0 {
		f = aJ
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int64)(unsafe.Add(a, uint32(d+bN)))
	if z == 0 {
		f = aJ
		goto b
	}
	if 18444492273895866367 < uint64(z) {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = z
	f = base.F64_reinterpret_i64(z)
b:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto j
	}
	x = w
	aR = base.I32_trunc_sat_f64_s(f)
t:
	switch aR {
	case 0:
		bp = float64(3)
		goto u
	default:
	case 3:
		ar = j
		ax = l
		as = p
		ay = r
		aj = x
		ak = c
		S = d
		al = g
		goto k
	}
	bp = float64(2)
u:
	bs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bs
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bp
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+800)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bs
	cK = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cK
	Fn3773(m, g, 0, b+296)
	a = m.M
	aK = float64(0)
	aM = 0
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aa) < 3 {
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bO) < 3 {
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int64)(unsafe.Add(a, uint32(d+bP)+16))
	if A == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(A) {
		goto v
	}
	y = base.F64_reinterpret_i64(A)
	B = 1
	ab = aa
f:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = y
	if uint32(ab) < 6 {
		t = aK
		v = aM
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bR) < 6 {
		t = aK
		v = aM
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int64)(unsafe.Add(a, uint32(d+bS)+40))
	if C == 0 {
		t = aK
		v = aM
		goto c
	}
	if 18444492273895866367 < uint64(C) {
		goto w
	}
	t = base.F64_reinterpret_i64(C)
	v = 1
c:
	bT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[32]))
	aV = aU + 1
	*(*int32)(unsafe.Add(a, _consts[32])) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = t
	bU = *(*int32)(unsafe.Add(a, _consts[33]))
	if aU < bU {
		aZ = aV
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+800)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = g
	bV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[32]))
	aB = *(*int32)(unsafe.Add(a, _consts[33]))
	if aW <= aB {
		aX = aB
		goto x
	}
	aC = aB
y:
	if aC != 0 {
		goto z
	}
	P = 8
A:
	if P < aW {
		aC = P
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = P
	aX = P
x:
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[34]))
	aY = Fn1424(m, bX, aX*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[34])) = aY
	if aY != 0 {
		goto B
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = bq
	m.G0 = b + 816
	return
a:
	cu = int32(m.ExcTag)
	c9 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cu == 0 {
		goto D
	}
	m.ExcPending = 1
E:
	return
k:
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+800)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = al
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	be = 7
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(bd<<1)+uint32(_consts[54]))))
	aF = bd * 12
	am = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[55])))
	cp = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[56])))
	if uint32(cp) <= uint32(am) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[55]))) = am + bf
	cq = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*uint8)(unsafe.Add(a, uint32(cq+int32(uint32(am)>>4)))) = uint8(be)
	an = am
G:
	aG = S + an
	*(*int64)(unsafe.Add(a, uint32(aG))) = 281474976841728
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = 0
	bg = an + 16
	bh = 2147483647
	if uint32(bg) < uint32(bh) {
		goto H
	}
	bi = bh
I:
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bi
	bD = 7
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bD
	bq = base.F64_convert_i32_u(an)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bq
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bE
	bF = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+800)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bD
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c4
	Fn1781(m, b+720, b+88, b+72, b+56, 344506837)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	bG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bG
	bH = 4662782522793394176
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bH
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+800)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = al
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c8
	Fn1781(m, b+688, b+40, b+24, b+8, 931225541)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto C
g:
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = co + -1
	bA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bA
	bB = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bB
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = av
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+800)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bB
	Fn3773(m, R, cn, b+104)
	a = m.M
	ar = ap
	ax = av
	as = aq
	ay = aw
	aj = ag
	ak = ah
	S = ai
	al = R
	goto k
m:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = cl + -1
	bw = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bw
	bx = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bx
	by = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = by
	bz = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bz
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+800)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bz
	Fn3773(m, i, ck, b+280)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+800)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = i
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c1
	Fn3694(m, b+264)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto m
K:
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = cg + -1
	bu = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bu
	bv = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bv
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+800)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = G
	cU = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	ch = Fn3806(m, b+200, b+184)
	a = m.M
	if ch != 0 {
		goto L
	}
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+800)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = G
	cW = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cX
	Fn2119(m, b+400, b+168)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
L:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+800)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = G
	cY = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cZ
	Fn3694(m, b+152)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto m
n:
	if base.I32_wrap_i64(W) != 0 {
		goto M
	}
	if base.I32_trunc_sat_f64_u(U) == 0 {
		ap = ao
		av = at
		aq = U
		aw = W
		ag = ac
		ah = ad
		ai = ae
		R = af
		goto g
	}
M:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = at
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+800)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = af
	cS = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cT
	Fn1590(m, b+384, b+120)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ap = ao
	av = at
	aq = U
	aw = W
	ag = ac
	ah = ad
	ai = ae
	R = af
	goto g
i:
	if bc != 0 {
		goto K
	}
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+800)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = G
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cR
	Fn1590(m, b+448, b+136)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = cd + -1
	ao = H
	at = L
	U = I
	W = N
	ac = D
	ad = E
	ae = F
	af = G
	goto n
h:
	if a2 != 0 {
		goto J
	}
	aL = float64(0)
	aN = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(b0) < 7 {
		T = aL
		V = aN
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(b1) < 7 {
		T = aL
		V = aN
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = *(*int64)(unsafe.Add(a, uint32(h+b2)+48))
	if J == 0 {
		T = aL
		V = aN
		goto d
	}
	if uint64(J) <= 18444492273895866367 {
		goto o
	}
	if J&4398046511104 == 0 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+800)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = i
	a3 = b + 512
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(a3))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
	cN = int64(*(*uint32)(unsafe.Add(a, uint32(b)+520)))
	cF = *(*float64)(unsafe.Add(a, uint32(b)+512))
	T = cF
	V = cN
d:
	if V != 0 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(T) == 0 {
		goto O
	}
o:
	bt = 2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bt
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+800)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = i
	cO = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	Fn2154(m, b+464, b+248, b+232, b+216)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ap = k
	av = n
	aq = q
	aw = s
	ag = o
	ah = e
	ai = h
	R = i
	goto g
s:
	if z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = l
		*(*float64)(unsafe.Add(a, uint32(b)+768)) = j
		*(*float64)(unsafe.Add(a, uint32(b)+784)) = p
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = r
		*(*int32)(unsafe.Add(a, uint32(b)+800)) = w
		*(*int32)(unsafe.Add(a, uint32(b)+804)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+808)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+812)) = g
		aP = b + 560
		*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		cC = *(*float64)(unsafe.Add(a, uint32(b)+560))
		f = cC
		goto b
	}
	bo = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bo
	f = bo
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+800)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = g
	if base.F64_lt(f, float64(0)) != 0 {
		goto P
	}
	aQ = 2147483647
Q:
	if base.F64_ne(f, f) != 0 {
		goto R
	}
	aA = aQ
S:
	x = aA
	aR = aA
	goto t
P:
	aQ = -2147483648
	goto Q
R:
	aA = 0
	goto S
e:
	y = float64(0)
	B = 0
	ab = aa
	goto f
v:
	if A&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = l
		*(*float64)(unsafe.Add(a, uint32(b)+768)) = j
		*(*float64)(unsafe.Add(a, uint32(b)+784)) = p
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = r
		*(*int32)(unsafe.Add(a, uint32(b)+800)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+804)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+808)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+812)) = g
		aS = b + 544
		*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		bQ = *(*int32)(unsafe.Add(a, uint32(c)))
		cL = *(*int64)(unsafe.Add(a, uint32(b)+552))
		cD = *(*float64)(unsafe.Add(a, uint32(b)+544))
		y = cD
		B = cL
		ab = bQ
		goto f
	}
	y = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	B = int64(uint64(A)>>43) & 255
	ab = aa
	goto f
w:
	if C&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = l
		*(*float64)(unsafe.Add(a, uint32(b)+768)) = j
		*(*float64)(unsafe.Add(a, uint32(b)+784)) = y
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = B
		*(*int32)(unsafe.Add(a, uint32(b)+800)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+804)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+808)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+812)) = g
		aT = b + 528
		*(*int64)(unsafe.Add(a, uint32(aT)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		cM = *(*int64)(unsafe.Add(a, uint32(b)+536))
		cE = *(*float64)(unsafe.Add(a, uint32(b)+528))
		t = cE
		v = cM
		goto c
	}
	t = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	v = int64(uint64(C)>>43) & 255
	goto c
l:
	bZ = *(*int32)(unsafe.Add(a, _consts[34]))
	a0 = bZ + aZ*164 + -164
	a1 = b + 332
	if a1 == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	k = t
	n = v
	q = y
	s = B
	o = x
	e = c
	h = d
	i = g
	a2 = 0
	goto h
B:
	bY = *(*int32)(unsafe.Add(a, _consts[32]))
	aZ = bY
	goto l
z:
	P = aC << 1
	goto A
T:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if base.I32_wrap_i64(n) != 0 {
		goto U
	}
	if base.I32_trunc_sat_f64_u(k) == 0 {
		ao = k
		at = n
		U = q
		W = s
		ac = o
		ad = e
		ae = h
		af = i
		goto n
	}
U:
	b4 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[32]))
	a5 = a4 + 1
	*(*int32)(unsafe.Add(a, _consts[32])) = a5
	b5 = *(*int32)(unsafe.Add(a, _consts[33]))
	if a4 < b5 {
		a9 = a5
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+800)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = i
	b6 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[32]))
	aD = *(*int32)(unsafe.Add(a, _consts[33]))
	if a6 <= aD {
		a7 = aD
		goto V
	}
	aE = aD
W:
	if aE != 0 {
		goto X
	}
	Q = 8
Y:
	if Q < a6 {
		aE = Q
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = Q
	a7 = Q
V:
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[34]))
	a8 = Fn1424(m, b8, a7*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[34])) = a8
	if a8 != 0 {
		goto Z
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	T = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	V = int64(uint64(J)>>43) & 255
	goto d
p:
	ca = *(*int32)(unsafe.Add(a, _consts[34]))
	ba = ca + a9*164 + -164
	bb = b + 332
	if bb == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	H = k
	L = n
	I = q
	N = s
	D = o
	E = e
	F = h
	G = i
	bc = 0
	goto i
Z:
	b9 = *(*int32)(unsafe.Add(a, _consts[32]))
	a9 = b9
	goto p
X:
	Q = aE << 1
	goto Y
aa:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cr = Fn3698(m, bf, be)
	a = m.M
	an = cr
	goto G
H:
	bi = bg
	goto I
D:
	bj = int32(c9)
	m.G0 = b
	bk = *(*int32)(unsafe.Add(a, uint32(bj+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = b + 332
	bm = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if bm == 0 {
		goto q
	}
	if bl == 0 {
		goto q
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cv == bl {
		goto ab
	}
	aI = 0
ac:
	if aI != 0 {
		cw = *(*int32)(unsafe.Add(a, uint32(b)+812))
		cx = *(*int32)(unsafe.Add(a, uint32(b)+808))
		cy = *(*int32)(unsafe.Add(a, uint32(b)+804))
		cz = *(*int32)(unsafe.Add(a, uint32(b)+800))
		da = *(*int64)(unsafe.Add(a, uint32(b)+792))
		cG = *(*float64)(unsafe.Add(a, uint32(b)+784))
		db = *(*int64)(unsafe.Add(a, uint32(b)+776))
		cH = *(*float64)(unsafe.Add(a, uint32(b)+768))
		aO = aI
		j = cH
		l = db
		p = cG
		r = da
		w = cz
		X = cy
		Y = cx
		Z = cw
		az = bk
		goto r
	}
	Fn21(m, aH, bk)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aI = bm
	goto ac
}
func Fn2375(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var at, b, au, av, d, p, aw, ax, ay, az, aA, s, aB, aC, w, f int32
	var x, t, aD, aE, aF, y, aG, aH, aI, aJ, aK, aL, q, z, u, aM int32
	var aN, aO, A, aP, aQ, aR, aS, v, k, aT, aU, aV, B, aW, aX, aY int32
	var aZ, C, a0, a1, a2, a3, a4, D, l, E, a5, a6, F, n, a7, G int32
	var a8, a9, o int32
	var c, ba, bb, H, bc, bd, be, bf, bg, bh, bi, I, J, bj, bk, bl int64
	var bm, K, bn, bo, L, g, bp, bq, br, bs, bt, bu, bv, bw, bx, by int64
	var bz, bA, bB, bC, bD, bE, N, O, bF, P, bG, bH, bI, bJ, bK, bL int64
	var bM, bN, bO, bP, bQ, r, bR, bS, bT, bU, h, Q, bV, bW, R, S int64
	var T, bX, bY, bZ, b0, U, V, b1, W, b2, b3, b4, b5, b6, X, i int64
	var Y, Z, b7, aa, b8, b9, ca, cb, cc, ab, j, ac, ad, cd, ae, ce int64
	var cf, cg, ch, ci, af, ag, cj, ck, ah, ai, aj, ak, cl, cm, al, am int64
	var cn, co, an, ao, ap, aq, cp, cq, cr, cs, ct, cu, cv, cw, ar, cx int64
	var cy, cz, cA, cB, cC, as, cD, cE, cF, cG, cH int64
	var e, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV float64
	_ = aw
	at = m.G0
	b = at - 3040
	m.G0 = b
	if 33030144 <= uint32(b+976) {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(au-(b+976)) < 131073 {
		goto l
	}
	Fn1428(m, b+976)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
l:
	c = 0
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
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aw = base.B2i32(p != 72)
	e = float64(0)
r:
	if p != 72 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	cI = *(*float64)(unsafe.Add(a, uint32(l2)))
	ax = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(cI))))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(ax)
t:
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = e
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = H
	bc = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if bc != H {
		goto u
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+960))
	if base.F64_lt(e, cJ) != 0 {
		goto m
	}
v:
	cU = *(*float64)(unsafe.Add(a, _consts[78]))
	cA = *(*int64)(unsafe.Add(a, _consts[79]))
	F = 2
	Fn1512(m, b+3024, F)
	a = m.M
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cC
	cV = *(*float64)(unsafe.Add(a, uint32(b)+960))
	n = d + base.I32_trunc_sat_f64_u(cV)
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(cA)
	a7 = 195
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(a7)
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = cU
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	if G != 0 {
		goto w
	}
	a8 = Fn3776(m, 457768)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(a8)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = as
	cD = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cF
	Fn2021(m, b+3024, b+544, 1701944, b+528)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	o = b + 960
d:
	cG = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cH
	m.G0 = b + 3040
	return
a:
	return
e:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cs
	D = 2
	Fn1512(m, b+3024, D)
	a = m.M
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cu
	cR = *(*float64)(unsafe.Add(a, uint32(b)+848))
	l = d + base.I32_trunc_sat_f64_u(cR)
	cS = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = cS
	cv = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(cv)
	cT = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = cT
	cw = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(cw)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(D)
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	if E != 0 {
		goto x
	}
	a5 = Fn3776(m, 457736)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(a5)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	cx = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b))) = cz
	Fn2021(m, b+3024, b+16, 1701872, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	o = b + 848
	goto d
y:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = al
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = am
	cn = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	Fn1680(m, b+3024, b+112, b+96)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ao
	ap = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ap
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = an
	cp = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cq
	Fn1680(m, b+880, b+80, b+64)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto e
s:
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bb
	Fn2466(m, b+960, b+592)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto t
m:
	bh = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bh
	bi = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bi
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s < 6 {
		goto f
	}
	cK = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(s == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cK) == 0) != 0 {
		goto f
	}
	if s|128 == 195 {
		goto f
	}
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = I
	J = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = J
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = I
	Fn1766(m, b+912, b+512, b+496)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
z:
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = K
	bn = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bo
	L = 4690154315011063808
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = K
	Fn1711(m, b+896, b+480, b+464)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = e
	if p != 72 {
		goto A
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto n
	}
	f = base.I32_trunc_sat_f64_u(e)
B:
	if 2147483646 < uint32(f) {
		goto o
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto o
	}
	cL = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = base.I32_trunc_sat_f64_u(cL)
	t = d + x
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(aD) <= uint32(f) {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(aE) <= uint32(f) {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = *(*int64)(unsafe.Add(a, uint32(d+aF+f<<3)))
	if g == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(g) {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = g
h:
	O = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = O
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bF
	if base.I32_wrap_i64(O) != 0 {
		goto D
	}
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(x)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = P
	bG = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bG
	Fn2158(m, b+848, b+352, f)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
D:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bI
i:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if bJ != 1 {
		goto p
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if bK != 1 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	cM = *(*float64)(unsafe.Add(a, uint32(b)+896))
	cN = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_add(cM, cN)
E:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = r
	bR = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	bT = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bU
	Fn2465(m, b+944, b+304, b+288, b+272)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if q != 72 {
		goto F
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+944))
	z = base.I32_trunc_sat_f64_u(cO)
	u = d + z
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if aM == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aN == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+aO)))
	if h == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(h) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = h
k:
	V = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = V
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b1
	if base.I32_wrap_i64(V) != 0 {
		goto H
	}
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(z)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b2
	Fn2158(m, b+3024, b+192, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b4
H:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b6
q:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+936))
	if aS != 0 {
		goto I
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if base.I32_trunc_sat_f64_u(cP) == 0 {
		goto J
	}
I:
	if q != 72 {
		goto K
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+944))
	v = base.I32_trunc_sat_f64_u(cQ)
	k = d + v
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if aT == 0 {
		goto L
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aU != 0 {
		goto M
	}
L:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = X
b:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = Z
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b7
	if base.I32_wrap_i64(Z) != 0 {
		goto N
	}
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(v)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b8
	Fn2158(m, b+3024, b+48, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ca
N:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cc
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(aX) < 2 {
		goto O
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 1 < uint32(aY) {
		goto P
	}
O:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = ab
c:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ad
	cd = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cd
	if base.I32_wrap_i64(ad) != 0 {
		goto Q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(v)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	ce = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ce
	Fn2158(m, b+3024, b+32, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cg
Q:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ci
	goto e
u:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bg
	az = Fn3802(m, b+576, b+560)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != -1 {
		goto v
	}
	goto m
f:
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bm
	goto z
g:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = N
	goto h
A:
	if p&-129 != 67 {
		goto R
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bw
	Fn1680(m, b+3024, b+416, b+400)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = by
	goto i
n:
	if base.F64_gt(e, float64(0)) != 0 {
		goto S
	}
	w = 0
T:
	f = w
	goto B
S:
	w = -1
	goto T
o:
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bs
	Fn2472(m, b+864, b+384, b+368)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto i
C:
	if g&4398046511104 != 0 {
		y = b + 3024
		*(*int64)(unsafe.Add(a, uint32(y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto h
R:
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bC
	Fn2472(m, b+3024, b+448, b+432)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bE
	goto i
p:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bO
	Fn1975(m, b+3024, b+336, b+320)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bQ
	goto E
j:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = U
	goto k
F:
	if q&-129 != 67 {
		goto U
	}
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Q
	bV = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bW
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	Fn1680(m, b+928, b+224, b+208)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto q
G:
	if h&4398046511104 != 0 {
		A = b + 3024
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto k
U:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = S
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = T
	bX = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	Fn2472(m, b+3024, b+256, b+240)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b0
	goto q
J:
	e = base.F64_add(e, float64(1))
	goto r
K:
	if q&-129 == 67 {
		goto y
	}
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = af
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ag
	cj = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	Fn2472(m, b+3024, b+176, b+160)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ai
	aj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aj
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ah
	cl = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cm
	Fn2472(m, b+880, b+144, b+128)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto e
M:
	aV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+aV)))
	if i == 0 {
		Y = 0
		*(*int64)(unsafe.Add(a, uint32(b)+3032)) = Y
		*(*int64)(unsafe.Add(a, uint32(b)+3024)) = Y
		goto b
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3024)) = i
		goto b
	}
	if i&4398046511104 != 0 {
		B = b + 3024
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto b
P:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+aZ)+8))
	if j == 0 {
		ac = 0
		*(*int64)(unsafe.Add(a, uint32(b)+3032)) = ac
		*(*int64)(unsafe.Add(a, uint32(b)+3024)) = ac
		goto c
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3024)) = j
		goto c
	}
	if j&4398046511104 != 0 {
		C = b + 3024
		*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto c
x:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(E)
	o = b + 848
	goto d
w:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(G)
	o = b + 960
	goto d
}
func Fn2382(m *base.Module, l0 int32) {
	b := m.M
	var af, a, ag, ah, ai, aj, f, e, ak, al, am, an, ao, ap, v, g int32
	var w, q, aq, ar, as, x, at, au, av, aw, ax, y, h, z, r, ay int32
	var az, aA, A, aB, aC, aD, aE, aF, aG, B, i, C, s, aH, aI, aJ int32
	var D, aK, aL, aM, aN, aO, aP, aQ, aR, E, aS, F, o, aT, aU int32
	var c, G, aV, aW, p, H, I, aX, aY, aZ, t, a0, a1, a2, a3, j int64
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int64
	var J, K, bk, L, bl, bm, bn, N, bo, bp, O, bq, br, k, bs, bt int64
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int64
	var P, Q, bK, R, bL, bM, bN, S, T, bO, bP, bQ, bR, U, V, W int64
	var X, l, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int64
	var b6, b7, Y, Z, b8, aa, b9, ca, cb, cc, ab, ac, cd, ce, cf, cg int64
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ad, ct, cu, cv int64
	var cw, cx, ae, cy, cz, cA, cB, cC int64
	var d, cD, cE, u, cF, cG, n, cH, cI, cJ float64
	_, _ = ak, al
	af = m.G0
	a = af - 3232
	m.G0 = a
	if 33030144 <= uint32(a+1168) {
		goto l
	}
	ag = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(ag-(a+1168)) < 131073 {
		goto l
	}
	Fn1428(m, a+1168)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
l:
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
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = c
	G = 7
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = c
	aV = *(*int64)(unsafe.Add(b, _consts[84]))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aV
	aW = *(*int64)(unsafe.Add(b, _consts[85]))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c
	Fn2465(m, l0, a+752, a+736, a+720)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = p
	H = 4690020724348289024
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = p
	I = 4691586841223102464
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = p
	Fn2241(m, a+1136, a+704, a+688)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	e = *(*int32)(unsafe.Add(b, uint32(a)+1144))
	ak = base.B2i32(e != 72)
	al = base.B2i32(e&-129 != 67)
	d = float64(0)
b:
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1152)) = d
	if e != 72 {
		goto v
	}
	cD = *(*float64)(unsafe.Add(b, uint32(a)+1136))
	am = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(cD))))
	u = base.F64_convert_i32_u(am)
	t = 1
w:
	*(*float64)(unsafe.Add(b, uint32(a)+3216)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = t
	if t != 1 {
		goto x
	}
	if base.F64_lt(d, u) != 0 {
		goto m
	}
y:
	m.G0 = a + 3232
	return
a:
	return
v:
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aY
	Fn2466(m, a+3216, a+672)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	cE = *(*float64)(unsafe.Add(b, uint32(a)+3216))
	u = cE
	t = aZ
	goto w
m:
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1104)) = d
	if e != 72 {
		goto z
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto n
	}
	g = base.I32_trunc_sat_f64_u(d)
A:
	if 2147483646 < uint32(g) {
		goto o
	}
	if base.F64_ne(d, base.F64_convert_i32_u(g)) != 0 {
		goto o
	}
	cF = *(*float64)(unsafe.Add(b, uint32(a)+1136))
	w = base.I32_trunc_sat_f64_u(cF)
	q = f + w
	aq = *(*int32)(unsafe.Add(b, uint32(q)))
	if uint32(aq) <= uint32(g) {
		goto c
	}
	ar = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if uint32(ar) <= uint32(g) {
		goto c
	}
	as = *(*int32)(unsafe.Add(b, uint32(q)+4))
	j = *(*int64)(unsafe.Add(b, uint32(f+as+g<<3)))
	if j == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(j) {
		goto B
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = j
d:
	K = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = K
	bk = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bk
	if base.I32_wrap_i64(K) != 0 {
		goto C
	}
	*(*float64)(unsafe.Add(b, uint32(a)+896)) = base.F64_convert_i32_u(w)
	L = 72
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = L
	bl = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bl
	Fn2158(m, a+1072, a+528, g)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
C:
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bn
e:
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = N
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bp
	O = 4689990075461664768
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = N
	Fn2473(m, a+1120, a+512, a+496)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1088)) = d
	bq = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = br
	if e != 72 {
		goto D
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto p
	}
	h = base.I32_trunc_sat_f64_u(d)
E:
	if 2147483646 < uint32(h) {
		goto q
	}
	if base.F64_ne(d, base.F64_convert_i32_u(h)) != 0 {
		goto q
	}
	cG = *(*float64)(unsafe.Add(b, uint32(a)+1136))
	z = base.I32_trunc_sat_f64_u(cG)
	r = f + z
	ay = *(*int32)(unsafe.Add(b, uint32(r)))
	if uint32(ay) <= uint32(h) {
		goto f
	}
	az = *(*int32)(unsafe.Add(b, uint32(r)+8))
	if uint32(az) <= uint32(h) {
		goto f
	}
	aA = *(*int32)(unsafe.Add(b, uint32(r)+4))
	k = *(*int64)(unsafe.Add(b, uint32(f+aA+h<<3)))
	if k == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(k) {
		goto F
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = k
g:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = Q
	bK = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bK
	if base.I32_wrap_i64(Q) != 0 {
		goto G
	}
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = base.F64_convert_i32_u(z)
	R = 72
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = R
	bL = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bL
	Fn2158(m, a+1056, a+384, h)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
G:
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bN
h:
	S = 0
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = S
	T = 1
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = T
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = T
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bR
	Fn2468(m, a+3216, a+368, a+352, a+336)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = V
	W = 4630263366890291200
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = W
	X = 1
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = U
	n = Fn2237(m, a+320, a+304)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = d
	if e != 72 {
		goto H
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto r
	}
	i = base.I32_trunc_sat_f64_u(d)
I:
	if 2147483646 < uint32(i) {
		goto s
	}
	if base.F64_ne(d, base.F64_convert_i32_u(i)) != 0 {
		goto s
	}
	cH = *(*float64)(unsafe.Add(b, uint32(a)+1136))
	C = base.I32_trunc_sat_f64_u(cH)
	s = f + C
	aH = *(*int32)(unsafe.Add(b, uint32(s)))
	if uint32(aH) <= uint32(i) {
		goto i
	}
	aI = *(*int32)(unsafe.Add(b, uint32(s)+8))
	if uint32(aI) <= uint32(i) {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(s)+4))
	l = *(*int64)(unsafe.Add(b, uint32(f+aJ+i<<3)))
	if l == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(l) {
		goto J
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = l
j:
	Z = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = Z
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = b8
	if base.I32_wrap_i64(Z) != 0 {
		goto K
	}
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = base.F64_convert_i32_u(C)
	aa = 72
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aa
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = b9
	Fn2158(m, a+1008, a+192, i)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
K:
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cb
k:
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	if cc != 1 {
		goto L
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = 1
	cI = *(*float64)(unsafe.Add(b, uint32(a)+1120))
	*(*float64)(unsafe.Add(b, uint32(a)+1008)) = base.F64_add(cI, float64(1))
M:
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ck
	Fn2471(m, a+992, a+144, a+128)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(b, uint32(a)+1000))
	if aQ != 1 {
		goto N
	}
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = cm
O:
	cp = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cq
	E = *(*int32)(unsafe.Add(b, uint32(a)+1112))
	if E == 72 {
		goto P
	}
	if E != 0 {
		goto Q
	}
	Fn3696(m, 42, 363600)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = a3
	ao = Fn3802(m, a+656, a+640)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != -1 {
		goto y
	}
	goto m
c:
	J = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = J
	goto d
z:
	if e&-129 != 67 {
		goto R
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bb
	Fn1680(m, a+3216, a+592, a+576)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bd
	goto e
n:
	if base.F64_gt(d, float64(0)) != 0 {
		goto S
	}
	v = 0
T:
	g = v
	goto A
S:
	v = -1
	goto T
o:
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = a7
	Fn2472(m, a+1088, a+560, a+544)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto e
B:
	if j&4398046511104 != 0 {
		x = a + 3216
		*(*int64)(unsafe.Add(b, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3216)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto d
R:
	be = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bh
	Fn2472(m, a+3216, a+624, a+608)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bj
	goto e
f:
	P = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = P
	goto g
D:
	if e&-129 != 67 {
		goto U
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bB
	Fn1680(m, a+3216, a+448, a+432)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bD
	goto h
p:
	if base.F64_gt(d, float64(0)) != 0 {
		goto V
	}
	y = 0
W:
	h = y
	goto E
V:
	y = -1
	goto W
q:
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bv
	Fn2472(m, a+3216, a+416, a+400)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bx
	goto h
F:
	if k&4398046511104 != 0 {
		A = a + 3216
		*(*int64)(unsafe.Add(b, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3216)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto g
U:
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bH
	Fn2472(m, a+3216, a+480, a+464)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bJ
	goto h
i:
	Y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = Y
	goto j
H:
	if e&-129 != 67 {
		goto X
	}
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bZ
	Fn1680(m, a+3216, a+256, a+240)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = b1
	goto k
r:
	if base.F64_gt(d, float64(0)) != 0 {
		goto Y
	}
	B = 0
Z:
	i = B
	goto I
Y:
	B = -1
	goto Z
s:
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bV
	Fn2472(m, a+1024, a+224, a+208)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto k
J:
	if l&4398046511104 != 0 {
		D = a + 3216
		*(*int64)(unsafe.Add(b, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3216)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto j
X:
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = b5
	Fn2472(m, a+3216, a+288, a+272)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = b7
	goto k
L:
	ab = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ab
	ac = 1
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ac
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ac
	Fn1975(m, a+3216, a+176, a+160)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cg
	goto M
N:
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = co
	Fn1515(m, a+3216, a+112)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto O
Q:
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = n
	ae = 1
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ae
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ae
	cA = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a))) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cC
	Fn1765(m, a+3216, a+32, a+16, a)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	d = base.F64_add(d, float64(1))
	goto b
P:
	cJ = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	if base.F64_gt(n, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(n, float64(4.294967296e+09)) == 0 {
		goto t
	}
	o = base.I32_trunc_sat_f64_u(n)
aa:
	if 2147483646 < uint32(o) {
		goto u
	}
	if base.F64_ne(n, base.F64_convert_i32_u(o)) != 0 {
		goto u
	}
	cr = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cs
	Fn3773(m, base.I32_trunc_sat_f64_u(cJ), o, a+48)
	b = m.M
	d = base.F64_add(d, float64(1))
	goto b
t:
	if base.F64_gt(n, float64(0)) != 0 {
		goto ab
	}
	F = 0
ac:
	o = F
	goto aa
ab:
	F = -1
	goto ac
u:
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = n
	ad = 1
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ad
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ad
	cv = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cx
	Fn1765(m, a+3216, a+96, a+80, a+64)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	d = base.F64_add(d, float64(1))
	goto b
}
func Fn3822(m *base.Module) int32 {
	return 34237536
}
