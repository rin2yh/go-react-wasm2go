package p33

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/engine/p32"
	"math"
	"unsafe"
)

func Fn99(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var bd, a, be, bf, bg, d, t, bh, u, bi, bj, bk, bl, bm, bn, bo int32
	var bp, P, Q, bq, br, R, S, T, U, V, bs, W, X, bt, Y, Z int32
	var aa, bu, ab, ac, p, ad, v, ae, af, ag, bv, bw, bx, by, bz, q int32
	var ah, bA, bB, bC, bD, bE, bF, ai, aj, ak, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO int32
	var c, bP, bQ, bR, bS, al, am, bT, bU, an, bV, bW, w, ao, bX, bY int64
	var ap, aq, bZ, b0, ar, as, b1, b2, b3, at, r, b4, b5, b6, b7, b8 int64
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, au, cj, ck, av, aw, cl int64
	var cm, ax, ay, cn, co, cp, cq, az, cr, aA, cs, ct, cu, cv, cw, cx int64
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int64
	var cO, cP, cQ, cR, x, cS, cT, aB, cU, cV, aC, aD, cW, cX, cY, cZ int64
	var c0, c1, y, aE, aF int64
	var z, aG, A, aH, s, aI, g, aJ, aK, aL, B, c2, c3, h, aM, C float64
	var aN, c4, k, aO, D, aP, i, aQ, E, aR, c5, j, aS, F, aT, l float64
	var aU, G, aV, n, aW, H, aX, f, aY, I, aZ, a0, J, a1, a2, c6 float64
	var a3, a4, c7, K, a5, c8, L, a6, c9, o, a7, N, a8, O, a9, ba float64
	var bb, e, da, bc float64
	_ = bk
	bd = m.G0
	a = bd - 4848
	m.G0 = a
	if 33030144 <= uint32(a+704) {
		goto k
	}
	be = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(be-(a+704)) < 131073 {
		goto k
	}
	Fn935(m, a+704)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c
	bg = *(*int32)(unsafe.Add(b, _consts[1]))
	d = bg + l1
	t = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[2]))))
	z = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(b, uint32(a)+2800)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = base.I64_extend_i32_u(t) & 255
	if 1 < uint32((t+-1)&255) {
		goto t
	}
	aG = float64(0)
	if base.F64_gt(z, aG)|base.F64_lt(z, aG) != 1 {
		goto g
	}
d:
	aF = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aF
	*(*int64)(unsafe.Add(b, uint32(l0))) = aF
	m.G0 = a + 4848
	return
a:
	return
g:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[4]))))
	A = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(b, uint32(a)+2800)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = base.I64_extend_i32_u(u) & 255
	if 1 < uint32((u+-1)&255) {
		goto u
	}
	aH = float64(0)
	if base.F64_gt(A, aH)|base.F64_lt(A, aH) == 1 {
		goto l
	}
	goto d
t:
	if t&255 == 0 {
		goto g
	}
	bP = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bQ
	bh = Fn2518(m, a+528)
	b = m.M
	if bh != 0 {
		goto d
	}
	goto g
l:
	s = base.F64_convert_i32_u(l1)
	bj = 2
	*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[2]))) = uint8(bj)
	*(*int64)(unsafe.Add(b, uint32(d)+uint32(_consts[3]))) = 4607182418800017408
	bk = base.B2i32(33030144 <= uint32(a+2800))
v:
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+688)) = s
	al = int64(*(*uint8)(unsafe.Add(b, uint32(d)+2352)))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = al
	aI = *(*float64)(unsafe.Add(b, uint32(d)+2344))
	*(*float64)(unsafe.Add(b, uint32(a)+672)) = aI
	if al != 7 {
		goto w
	}
	if base.I32_trunc_sat_f64_u(aI) == 0 {
		goto x
	}
w:
	g = float64(0)
m:
	am = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if 1 < uint64(am+-1) {
		goto y
	}
	aJ = *(*float64)(unsafe.Add(b, uint32(l3)))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) != 1 {
		goto h
	}
	e = g
b:
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a))) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c1
	Fn2643(m, a+2800, a, 4208, 1161728)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = y
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = y
	da = *(*float64)(unsafe.Add(b, uint32(a)+672))
	if base.I32_wrap_i64(y) != 7 {
		g = e
		goto m
	}
	if base.I32_trunc_sat_f64_u(da) != 0 {
		g = e
		goto m
	}
	bc = float64(0)
	if base.F64_gt(e, bc)|base.F64_lt(e, bc) != 0 {
		goto v
	}
x:
	bO = 2
	*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[2]))) = uint8(bO)
	*(*int64)(unsafe.Add(b, uint32(d)+uint32(_consts[3]))) = 0
	goto d
u:
	if u&255 == 0 {
		goto d
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bS
	bi = Fn2518(m, a+512)
	b = m.M
	if bi == 0 {
		goto d
	}
	goto l
h:
	aL = *(*float64)(unsafe.Add(b, uint32(l2)))
	an = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if an != 1 {
		goto z
	}
	if base.F64_eq(aL, float64(0)) != 0 {
		goto A
	}
z:
	bV = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bW
	Fn2643(m, a+688, a+240, 87720, 1160360)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(b, uint32(a)+688))
	w = *(*int64)(unsafe.Add(b, uint32(a)+696))
	if w != 1 {
		goto n
	}
	if base.F64_ne(B, float64(0)) != 0 {
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = 1
	ao = 0
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ao
	e = g
	goto b
y:
	if am == 0 {
		goto h
	}
	bT = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bU
	bl = Fn2518(m, a+496)
	b = m.M
	if bl != 0 {
		e = g
		goto b
	}
	goto h
c:
	e = float64(1)
	goto b
A:
	az = 37
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = az
	*(*float64)(unsafe.Add(b, uint32(a)+688)) = s
	cr = int64(*(*uint8)(unsafe.Add(b, uint32(d)+2592)))
	c7 = *(*float64)(unsafe.Add(b, uint32(d)+2584))
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = c7
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = az
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = s
	K = *(*float64)(unsafe.Add(b, uint32(d)+2392))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2400)))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = base.I64_extend_i32_u(q)
	*(*float64)(unsafe.Add(b, uint32(a)+2800)) = K
	a5 = *(*float64)(unsafe.Add(b, uint32(a)+672))
	aA = *(*int64)(unsafe.Add(b, uint32(a)+680))
	if aA != 1 {
		goto B
	}
	if q != 1 {
		goto e
	}
	if base.F64_ne(a5, K) != 0 {
		goto e
	}
o:
	cw = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = cx
C:
	cy = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = cB
	Fn2643(m, a+2800, a+448, 90520, 1161584)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = 2
	bC = *(*int32)(unsafe.Add(b, uint32(a)+2808))
	c8 = *(*float64)(unsafe.Add(b, uint32(a)+2800))
	L = base.F64_convert_i32_u(base.B2i32(bC != 7) | base.B2i32(base.I32_trunc_sat_f64_u(c8) != 0))
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = L
	a6 = float64(0)
	if base.F64_gt(L, a6)|base.F64_lt(L, a6) != 0 {
		goto D
	}
	cC = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = cD
	Fn2643(m, a+2800, a+432, 90544, 1161656)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = 2
	cE = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	c9 = *(*float64)(unsafe.Add(b, uint32(a)+2800))
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = base.F64_convert_i32_u(base.B2i32(cE != 1) | base.F64_ne(c9, float64(-1)))
D:
	cF = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = cK
	Fn425(m, a+656, l1, a+416, a+400, a+384)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(b, uint32(a)+664))
	if cL == 1 {
		ai = a + 656
		goto E
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cN
	Fn1032(m, a+2800, a+368)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ai = a + 2800
E:
	o = *(*float64)(unsafe.Add(b, uint32(ai)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto F
	}
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
G:
	if ak&3 == 0 {
		e = g
		goto b
	}
	cO = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cR
	Fn78(m, a+2800, a+352, a+336)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(b, uint32(a)+2800))
	x = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = x
	*(*float64)(unsafe.Add(b, uint32(a)+2800)) = O
	if 1 < uint64(x+-1) {
		goto H
	}
	a9 = float64(0)
	if base.F64_gt(O, a9)|base.F64_lt(O, a9) != 1 {
		goto i
	}
	e = g
	goto b
n:
	bX = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bY
	Fn2643(m, a+2800, a+224, 90568, 1160432)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ap
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = b0
	Fn2643(m, a+2800, a+208, 90592, 1160504)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+688)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ar
	b1 = int64(*(*uint8)(unsafe.Add(b, uint32(d)+640)))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = b1
	c2 = *(*float64)(unsafe.Add(b, uint32(d)+632))
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = c2
	if an == 1 {
		h = aL
		goto I
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = b3
	Fn1032(m, a+2800, a+192)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	c3 = *(*float64)(unsafe.Add(b, uint32(a)+2800))
	h = c3
I:
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto J
	}
	Q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
K:
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = base.F64_convert_i32_s(Q | 42)
	at = 1
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = at
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = r
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = at
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = b6
	Fn1713(m, a+576, a+176, a+160, a+144)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+584))
	if b7 == 1 {
		R = a + 576
		goto L
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = b9
	Fn1032(m, a+2800, a+128)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	R = a + 2800
L:
	c4 = *(*float64)(unsafe.Add(b, uint32(R)))
	k = base.F64_add(base.F64_sub(float64(31), c4), float64(1))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto M
	}
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
N:
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = 1
	i = base.F64_add(base.F64_convert_i32_s(int32(1)<<(uint(T)%32)), float64(-1))
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = w
	*(*float64)(unsafe.Add(b, uint32(a)+688)) = B
	ca = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cb
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto O
	}
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
P:
	if w == 1 {
		j = B
		goto Q
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cd
	Fn1032(m, a+2800, a+112)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	c5 = *(*float64)(unsafe.Add(b, uint32(a)+2800))
	j = c5
Q:
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto R
	}
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
S:
	ce = *(*int64)(unsafe.Add(b, uint32(a)+616))
	if ce == 1 {
		Y = a + 608
		goto T
	}
	cf = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cg
	Fn1032(m, a+2784, a+96)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Y = a + 2784
T:
	l = *(*float64)(unsafe.Add(b, uint32(Y)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto U
	}
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
V:
	ch = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ci
	Fn1032(m, a+2768, a+80)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(b, uint32(a)+2768))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto W
	}
	ac = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
X:
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = 1
	p = X & V & (ac | (aa ^ -1))
	f = base.F64_convert_i32_s(p)
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = f
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto Y
	}
	if p&201326741 != 0 {
		ae = p
		goto p
	}
	if p != 0 {
		af = p
		goto q
	}
	a2 = float64(0)
Z:
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = a2
	au = 1
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = au
	cj = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = cj
aa:
	ck = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ck
	av = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = 2
	c6 = *(*float64)(unsafe.Add(b, uint32(a)+656))
	ag = base.B2i32(av != 1) | base.F64_ne(c6, float64(0))
	*(*float64)(unsafe.Add(b, uint32(a)+688)) = base.F64_convert_i32_u(ag)
	if ag != 1 {
		e = g
		goto b
	}
	if 33030144 <= uint32(a+2800) {
		goto r
	}
	bv = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bv-(a+2800)) < 131073 {
		goto r
	}
	Fn935(m, a+2800)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
r:
	Fn96(m, a+2784, l1)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	if 1 < uint64(aw+-1) {
		goto ab
	}
	a3 = *(*float64)(unsafe.Add(b, uint32(a)+2784))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) != 1 {
		goto j
	}
	goto c
J:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		P = 0
		goto ac
	}
	aM = float64(4.294967296e+09)
	C = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aM)), h)
	if base.F64_lt(C, float64(0)) != 0 {
		goto ad
	}
	aN = C
ae:
	P = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aN))
ac:
	Q = P
	goto K
ad:
	aN = base.F64_add(C, aM)
	goto ae
M:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		S = 0
		goto af
	}
	aO = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), aO)), k)
	if base.F64_lt(D, float64(0)) != 0 {
		goto ag
	}
	aP = D
ah:
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aP))
af:
	T = S
	goto N
ag:
	aP = base.F64_add(D, aO)
	goto ah
O:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		U = 0
		goto ai
	}
	aQ = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aQ)), i)
	if base.F64_lt(E, float64(0)) != 0 {
		goto aj
	}
	aR = E
ak:
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aR))
ai:
	V = U
	goto P
aj:
	aR = base.F64_add(E, aQ)
	goto ak
R:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		W = 0
		goto al
	}
	aS = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), aS)), j)
	if base.F64_lt(F, float64(0)) != 0 {
		goto am
	}
	aT = F
an:
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aT))
al:
	X = W
	goto S
am:
	aT = base.F64_add(F, aS)
	goto an
U:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		Z = 0
		goto ao
	}
	aU = float64(4.294967296e+09)
	G = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), aU)), l)
	if base.F64_lt(G, float64(0)) != 0 {
		goto ap
	}
	aV = G
aq:
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aV))
ao:
	aa = Z
	goto V
ap:
	aV = base.F64_add(G, aU)
	goto aq
W:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		ab = 0
		goto ar
	}
	aW = float64(4.294967296e+09)
	H = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), aW)), n)
	if base.F64_lt(H, float64(0)) != 0 {
		goto as
	}
	aX = H
at:
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aX))
ar:
	ac = ab
	goto X
as:
	aX = base.F64_add(H, aW)
	goto at
q:
	a2 = base.F64_convert_i32_s(af | 2)
	goto Z
p:
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+688)) = base.F64_convert_i32_u(ae&201326740 | 1)
	goto aa
Y:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		ad = 0
		goto au
	}
	aY = float64(4.294967296e+09)
	I = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), aY)), f)
	if base.F64_lt(I, float64(0)) != 0 {
		goto av
	}
	aZ = I
aw:
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aZ))
au:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		v = 0
		goto ax
	}
	a0 = float64(4.294967296e+09)
	J = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), a0)), f)
	if base.F64_lt(J, float64(0)) != 0 {
		goto ay
	}
	a1 = J
az:
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a1))
ax:
	if ad&201326741 == 0 {
		af = v
		goto q
	}
	ae = v
	goto p
av:
	aZ = base.F64_add(I, aY)
	goto aw
ay:
	a1 = base.F64_add(J, a0)
	goto az
j:
	ax = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = ax
	ay = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = ay
	cn = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ax
	Fn86(m, a+2752, l1, a+48, a+32, a+16)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto c
ab:
	if aw == 0 {
		goto j
	}
	cl = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cm
	by = Fn2518(m, a+64)
	b = m.M
	if by != 0 {
		goto c
	}
	goto j
e:
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = 0
	goto C
B:
	ah = base.I32_wrap_i64(aA)
	if ah&-129 != 67 {
		goto aA
	}
	if q&127 == 67 {
		goto aB
	}
aA:
	if ah != q {
		goto e
	}
	if base.I32_trunc_sat_f64_u(a5) == base.I32_trunc_sat_f64_u(K) {
		goto o
	}
	goto e
aB:
	cs = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = cv
	bA = Fn2625(m, a+480, a+464)
	b = m.M
	if bA == 0 {
		goto e
	}
	goto o
F:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		aj = 0
		goto aC
	}
	a7 = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), a7)), o)
	if base.F64_lt(N, float64(0)) != 0 {
		goto aD
	}
	a8 = N
aE:
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a8))
aC:
	ak = aj
	goto G
aD:
	a8 = base.F64_add(N, a7)
	goto aE
i:
	if 33030144 <= uint32(a+2800) {
		goto s
	}
	bI = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bI-(a+2800)) < 131073 {
		goto s
	}
	Fn935(m, a+2800)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
s:
	Fn96(m, a+2784, l1)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	if 1 < uint64(aB+-1) {
		goto aF
	}
	ba = *(*float64)(unsafe.Add(b, uint32(a)+2784))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) != 1 {
		goto f
	}
	goto c
H:
	if x == 0 {
		goto i
	}
	cS = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cT
	bH = Fn2518(m, a+320)
	b = m.M
	if bH != 0 {
		e = g
		goto b
	}
	goto i
f:
	aC = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = aC
	aD = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = aD
	cW = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aC
	Fn86(m, a+2752, l1, a+288, a+272, a+256)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto c
aF:
	if aB == 0 {
		goto f
	}
	cU = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cV
	bL = Fn2518(m, a+304)
	b = m.M
	if bL != 0 {
		goto c
	}
	goto f
	goto f
}
func Fn134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a3, b, a4, a5, a6, a7, a8, a9, B, o, ba, bb, C, D, bc, E int32
	var F, G, bd, be, bf, H, I, J, bg, K, L, N, bh, bi, bj, O int32
	var P, Q, bk, R, S, T, bl, bm, U, V, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, W, X, Y, s, p, bK, bL, bM, n, q, Z, bN, aa, bO, t int32
	var ab, ac, bP, bQ, ad, bR, bS, bT int32
	var c, bU, bV, bW, bX, bY, bZ, b0, b1, ae, b2, b3, b4, b5, b6, b7 int64
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, af, ag, ah int64
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int64
	var cB, cC, cD, cE, cF, cG, cH, cI, u, cJ, ai, cK, cL, cM, cN, cO int64
	var cP, aj, cQ, cR, cS, ak, al, cT, cU, am, an, cV, cW, cX, cY, cZ int64
	var c0, c1, c2, ao, c3, c4, c5, c6, c7, c8, ap, c9, da, aq, db, dc int64
	var dd, ar, as, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, at int64
	var dq, au, dr, ds, dt, du, av, aw, dv, dw, dx, dy, dz, dA, ax, ay int64
	var az, aA, aB, aC, aD, aE, aF, r, aG, f, aH, aI, aJ, dB, aK, aL int64
	var d, dC, dD int64
	var dE, aM, dF, g, aN, v, aO, h, aP, w, aQ, aR, i, aS, x, aT float64
	var j, aU, y, aV, aW, k, aX, z, aY, l, aZ, A, a0, a1, a2, dG float64
	var dH, e float64
	a3 = m.G0
	b = a3 - 3184
	m.G0 = b
	if 33030144 <= uint32(b+1136) {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a4-(b+1136)) < 131073 {
		goto e
	}
	Fn935(m, b+1136)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
e:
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
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a6 == 7 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = 4607182418800017408
l:
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bX
	Fn2643(m, b+1088, b+800, 87920, 1402640)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if a8 == 0 {
		goto m
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b1
	Fn1562(m, b+1072, b+784, 87920, b+768, 1402712, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(l1)
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	o = B + l1
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(o)+2608)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ae
	aM = *(*float64)(unsafe.Add(a, uint32(o)+2600))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = aM
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b3
	Fn2643(m, b+1008, b+752, 88040, 1402784)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b5
	if ae == 1 {
		g = aM
		goto o
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b7
	Fn1032(m, b+1008, b+736)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	g = dF
o:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
q:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if b8 == 1 {
		E = b + 1088
		goto r
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ca
	Fn1032(m, b+992, b+720)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	E = b + 992
r:
	h = *(*float64)(unsafe.Add(a, uint32(E)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
t:
	aR = base.F64_convert_i32_s(G | D)
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+2608)) = uint8(bd)
	*(*float64)(unsafe.Add(a, uint32(o)+2600)) = aR
	cb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ce
	Fn2643(m, b+1104, b+704, 88024, 1402856)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if cf == 1 {
		H = b + 1120
		goto u
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ch
	Fn1032(m, b+1008, b+688)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	H = b + 1008
u:
	i = *(*float64)(unsafe.Add(a, uint32(H)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
w:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if ci == 1 {
		K = b + 1104
		goto x
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ck
	Fn1032(m, b+992, b+672)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	K = b + 992
x:
	j = *(*float64)(unsafe.Add(a, uint32(K)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto y
	}
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
z:
	af = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	aW = *(*float64)(unsafe.Add(a, uint32(l2)))
	if N&J != 0 {
		goto f
	}
	if af != 7 {
		goto A
	}
	if base.I32_trunc_sat_f64_u(aW) == 0 {
		goto B
	}
A:
	ag = 2
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ag
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ah
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ah
	Fn109(m, b+1008, l1, b+656, b+640, b+624, b+608)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cu
	Fn2643(m, b+1008, b+592, 88024, 1402928)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if cx == 1 {
		O = b + 1088
		goto C
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cz
	Fn1032(m, b+1008, b+576)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	O = b + 1008
C:
	k = *(*float64)(unsafe.Add(a, uint32(O)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto D
	}
	Q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
E:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if cA == 1 {
		R = b + 1072
		goto F
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cC
	Fn1032(m, b+992, b+560)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	R = b + 992
F:
	l = *(*float64)(unsafe.Add(a, uint32(R)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto G
	}
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
H:
	if T&Q != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
g:
	m.G0 = b + 3184
	return
a:
	return
b:
	W = 72
	X = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[7]))))
	s = X * 12
	p = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8])))
	bK = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9])))
	if uint32(bK) <= uint32(p) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8]))) = p + Y
	bL = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(bL+int32(uint32(p)>>4)))) = uint8(W)
	n = p
J:
	q = B + n
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	az = 4639587225493831680
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = az
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = az
	Z = b + 480
	e = *(*float64)(unsafe.Add(a, uint32(Z)))
	aB = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	aC = aB + -1
	if 3 < uint64(aC) {
		goto c
	}
	switch base.I32_wrap_i64(aC) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto K
	}
	aD = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aD) {
		goto L
	}
	aE = aD
M:
	r = aE
h:
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = bQ + n
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1
	if r == 0 {
		goto N
	}
	aG = r
O:
	*(*int64)(unsafe.Add(a, uint32(ad+bP)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = f
	aH = 4639587225493831680
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aH
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aI
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(n)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aJ
	dB = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dB
	Fn798(m, b+1008, b+464, b+448, b+432, b+416)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aL
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	Fn1015(m, b+880, b+400, b+384, b+368, b+352)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dD
	Fn2530(m, b+336)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn2532(m, 42, 67560)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn2532(m, 42, 67560)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn2532(m, 42, 67560)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn2532(m, 42, 67560)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn2532(m, 42, 67560)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2532(m, 42, 67560)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 2
	dE = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(dE) == 0 {
		goto n
	}
	goto l
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		C = 0
		goto U
	}
	aN = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), aN)), g)
	if base.F64_lt(v, float64(0)) != 0 {
		goto V
	}
	aO = v
W:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aO))
U:
	D = C
	goto q
V:
	aO = base.F64_add(v, aN)
	goto W
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		F = 0
		goto X
	}
	aP = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aP)), h)
	if base.F64_lt(w, float64(0)) != 0 {
		goto Y
	}
	aQ = w
Z:
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aQ))
X:
	G = F
	goto t
Y:
	aQ = base.F64_add(w, aP)
	goto Z
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		I = 0
		goto aa
	}
	aS = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aS)), i)
	if base.F64_lt(x, float64(0)) != 0 {
		goto ab
	}
	aT = x
ac:
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aT))
aa:
	J = I
	goto w
ab:
	aT = base.F64_add(x, aS)
	goto ac
y:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		L = 0
		goto ad
	}
	aU = float64(4.294967296e+09)
	y = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), aU)), j)
	if base.F64_lt(y, float64(0)) != 0 {
		goto ae
	}
	aV = y
af:
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aV))
ad:
	N = L
	goto z
ae:
	aV = base.F64_add(y, aU)
	goto af
f:
	if af != 7 {
		goto ag
	}
	if base.I32_trunc_sat_f64_u(aW) == 0 {
		goto d
	}
ag:
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cE
	Fn2643(m, b+1120, b+544, 87840, 1403000)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cI
	Fn2643(m, b+1008, b+528, 87840, 1403072)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = u
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cJ
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if ai != 1 {
		goto ah
	}
	if u != 1 {
		goto b
	}
	if base.F64_ne(a1, a2) != 0 {
		goto b
	}
d:
	cO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cP
	Fn2643(m, b+1008, b+320, 87840, 1403144)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aj
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cQ
	if base.I32_wrap_i64(aj) != 7 {
		goto ai
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.I32_trunc_sat_f64_u(dG) == 0 {
		goto i
	}
ai:
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cS
	Fn2643(m, b+1008, b+304, 87840, 1403216)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = al
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l2))) = al
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cU
	Fn2643(m, b+1008, b+288, 87904, 1403288)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = an
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	Fn108(m, l4, l1, b+272, b+256)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bs == 0 {
		goto T
	}
	cX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c0
	Fn1562(m, b+1008, b+240, 87840, b+224, 1403360, 1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c2
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if ao == 0 {
		goto S
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c6
	Fn1562(m, b+1008, b+208, 4488, b+192, 1403432, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c8
	ap = ao
aj:
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = da
	Fn2643(m, b+1008, b+176, 87808, 1403504)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aq
	db = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = db
	if base.I32_wrap_i64(aq) != 7 {
		goto ak
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.I32_trunc_sat_f64_u(dH) == 0 {
		goto al
	}
ak:
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dd
	Fn2643(m, b+1008, b+160, 87808, 1403576)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = as
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(l2))) = as
	de = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dh
	Fn2643(m, b+1056, b+144, 87904, 1403648)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dl
	Fn108(m, b+1040, l1, b+128, b+112)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if bz == 0 {
		goto R
	}
	dm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dp
	Fn1562(m, b+1024, b+96, 87808, b+80, 1403720, 1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = at
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(l4))) = dq
	au = at & 4294967295
	if au == 0 {
		goto Q
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = du
	Fn1562(m, b+1008, b+64, 4488, b+48, 1403792, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ap = au
	goto aj
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto g
D:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		P = 0
		goto am
	}
	aX = float64(4.294967296e+09)
	z = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), aX)), k)
	if base.F64_lt(z, float64(0)) != 0 {
		goto an
	}
	aY = z
ao:
	P = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aY))
am:
	Q = P
	goto E
an:
	aY = base.F64_add(z, aX)
	goto ao
G:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		S = 0
		goto ap
	}
	aZ = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), aZ)), l)
	if base.F64_lt(A, float64(0)) != 0 {
		goto aq
	}
	a0 = A
ar:
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a0))
ap:
	T = S
	goto H
aq:
	a0 = base.F64_add(A, aZ)
	goto ar
ah:
	U = base.I32_wrap_i64(u)
	V = base.I32_wrap_i64(ai)
	if V&-129 != 67 {
		goto as
	}
	if U&-129 == 67 {
		goto at
	}
as:
	if V != U {
		goto b
	}
	if base.I32_trunc_sat_f64_u(a1) == base.I32_trunc_sat_f64_u(a2) {
		goto d
	}
	goto b
at:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cN
	bn = Fn2625(m, b+512, b+496)
	a = m.M
	if bn == 0 {
		goto b
	}
	goto d
i:
	dz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dA
	Fn2643(m, b+1008, b, 87840, 1403936)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ay
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	goto g
al:
	if base.I32_wrap_i64(ap) == 0 {
		goto P
	}
	av = 7
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = av
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aw
	dv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dv
	Fn1562(m, b+1008, b+32, 87808, b+16, 1403864, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dy
	goto i
I:
	bM = Fn2534(m, Y, W)
	a = m.M
	n = bM
	goto J
c:
	r = aB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto h
K:
	if base.F64_ge(e, float64(0)) == 0 {
		goto au
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
au:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto j
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto j
	}
	ac = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
av:
	r = base.I64_extend_i32_u(ac) | -2212217395085312
	goto h
L:
	aE = 9221120237041090560
	goto M
j:
	bN = 0
	aa = Fn2512(m, bN, 4)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, _consts[1]))
	t = aa + bO
	aF = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(t))) = base.F64_lt(e, float64(0))
	if uint64(aF) < 4294967296 {
		goto aw
	}
	ab = 2
ax:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ab
	ac = aa
	goto av
aw:
	ab = 1
	goto ax
N:
	aG = -2243003720663040
	goto O
}
func Fn508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cY, b, cZ, c0, e, f, W, c1, X, c2, c3, c4, c5, aG, aH, aI int32
	var Y, A, c6, c7, c8, u, B, aJ, c9, aK, da, Z, aL, aM, db, dc int32
	var aN, dd, de, df, aO, aP, aa, C, dg, dh, di, dj, q, dk, aQ, D int32
	var aR, aS, dl, aT, dm, ab, aU, aV, dn, do, aW, dp, dq, aX, dr, aY int32
	var aZ, ds, dt, du, a0, dv, a1, a2, dw, dx, dy, dz, dA, dB, dC, v int32
	var ac, dD, c, a3, dE, a4, ad, dF, dG, dH, dI, dJ, dK, dL, a5, dM int32
	var a6, a7, ae, E, dN, dO, dP, dQ, F, dR, dS, G, a8, a9, ba, dT int32
	var dU, dV, bb, dW, af, bc, bd, dX, be, dY, ag, bf, bg, dZ, d0, d1 int32
	var d2, bh, d3, bi, bj, ah, H, d4, d5, d6, d7, I, d8, d9, J, bk int32
	var bl, bm, r, ea, bn, eb, ec, l, ed, w, ai, bo, aj, ee, ef, eg int32
	var ak, al, am, eh, ei, bp, bq, ej, ek, br, el, bs, bt, an, K, em int32
	var en, eo, ep, L, eq, er, N, bu, bv, bw, s, es, bx, et, eu, n int32
	var ev, x, ao, by, ap, ew, ex, ey, aq, ar, as, ez, eA, bz, bA, eB int32
	var bB, bC, bD, at, O, eC, eD, eE, y, P, bE, eF, bF, eG, au, bG int32
	var bH, eH, eI, bI, eJ, eK, bJ, eL, bK, bL, av, Q, eM, eN, eO, eP int32
	var R, eQ, eR, S, bM, bN, bO, t, eS, bP, eT, eU, o, eV, z, aw int32
	var bQ, ax, eW, eX, eY, ay, az, aA, eZ, e0, bR, bS, e1, e2, e3 int32
	var d, e4, e5, e6, e7, bT, e8, e9, bU, fa, fb, fc, fd, fe, ff, fg int64
	var bV, bW, bX, bY, bZ, T, b0, b1, fh, fi, fj, fk, fl, fm, fn, b2 int64
	var b3, b4, fo, fp, fq, fr, fs, ft, fu, fv, fw, b5, b6, b7, b8, b9 int64
	var U, ca, fx, fy, fz, fA, cb, fB, fC, cc, cd, fD, fE, fF, fG, aB int64
	var fH, fI, ce, cf, fJ, fK, fL, fM, cg, fN, ch, p, ci, cj, ck, cl int64
	var fO, fP, fQ, fR, fS, fT, fU, fV, cm, cn, co, cp, cq, aC, cr, cs int64
	var ct, cu, cv, aD, cw, cx, fW, fX, fY, fZ, f0, f1, f2, f3, f4, cy int64
	var cz, f5, cA, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, cB, cC, gg int64
	var cD, gh, gi, gj, gk, gl, cE, cF, cG, cH, cI, V, cJ, cK, gm, gn int64
	var gp, gq, gr, gs, gt, gu, gv, cL, cM, gw, cN, gx, gy, gz, gA, gB int64
	var gC, gD, gE, gF, cO int64
	var aE, cP, cQ, aF, cR, cS, gG, g, gH, h, cT, gI, gJ, cU, cV, gK float64
	var gL, gM, cW, cX, i, j, gN, gO, gP, gQ, gR, gS, gT, gU, k, gV float64
	var gW, gX, gY float64
	cY = m.G0
	b = cY - 3088
	m.G0 = b
	if 33030144 <= uint32(b+1008) {
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cZ-(b+1008)) < 131073 {
		goto k
	}
	Fn935(m, b+1008)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
k:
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
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1008)))
	aE = *(*float64)(unsafe.Add(a, uint32(f)+1000))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = base.I64_extend_i32_u(W) & 255
	if 1 < uint32((W+-1)&255) {
		goto D
	}
	cP = float64(0)
	if base.F64_gt(aE, cP)|base.F64_lt(aE, cP) == 1 {
		goto l
	}
m:
	gI = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(f)+1000)) = gI
	cb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+1008)) = uint8(cb)
	if uint32(base.I32_wrap_i64(cb)) < 3 {
		goto b
	}
	du = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[11]))
	if a0 == du {
		goto b
	}
	if uint32(l1) < uint32(a0) {
		goto E
	}
	dv = *(*int32)(unsafe.Add(a, _consts[13]))
	a1 = int32(uint32(l1) >> 5)
	a2 = dv + a1&134217472 + a1&224
	fB = *(*int64)(unsafe.Add(a, uint32(a2)))
	fC = *(*int64)(unsafe.Add(a, uint32(a2)+16))
	if fB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(fC^-1) == 0 {
		goto b
	}
E:
	dw = *(*int32)(unsafe.Add(a, _consts[12]))
	dx = 1
	*(*uint8)(unsafe.Add(a, uint32(dw+int32(uint32(l1)>>9)))) = uint8(dx)
b:
	cc = 4681272460081889280
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cc
	cd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cd
	fD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cd
	Fn773(m, b+3072, l1, b+472, b+456)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(l3))) = fG
	aB = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if aB != 72 {
		goto F
	}
	gJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	dz = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(gJ))))
	cV = base.F64_convert_i32_u(dz)
G:
	if base.F64_gt(cV, float64(0)) != 0 {
		goto n
	}
c:
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cO
	*(*int64)(unsafe.Add(a, uint32(l0))) = cO
	m.G0 = b + 3088
	return
a:
	return
l:
	cQ = base.F64_convert_i32_u(l1)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1024)))
	aF = *(*float64)(unsafe.Add(a, uint32(f)+1016))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = base.I64_extend_i32_u(X) & 255
	if 1 < uint32((X+-1)&255) {
		goto H
	}
	cR = float64(0)
	if base.F64_gt(aF, cR)|base.F64_lt(aF, cR) == 1 {
		goto o
	}
p:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = cQ
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<1)+uint32(_consts[7]))))
	aa = aO * 12
	C = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[8])))
	dg = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[9])))
	if uint32(dg) <= uint32(C) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[8]))) = C + aP
	dh = *(*int32)(unsafe.Add(a, _consts[10]))
	di = 72
	*(*uint8)(unsafe.Add(a, uint32(dh+int32(uint32(C)>>4)))) = uint8(di)
	q = C
J:
	dk = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	D = aQ + q
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = dk
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 4
	aR = q + 16
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	base.MemoryFill(m, aQ+aR, int32(0), int32(32))
	fv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fw
	aS = b + 488
	h = *(*float64)(unsafe.Add(a, uint32(aS)))
	b5 = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	b6 = b5 + -1
	if 3 < uint64(b6) {
		goto e
	}
	switch base.I32_wrap_i64(b6) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto K
	}
	b7 = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(b7) {
		goto L
	}
	b8 = b7
M:
	U = b8
q:
	dn = 0
	do = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = do + q
	*(*int32)(unsafe.Add(a, uint32(aW))) = 1
	if U == 0 {
		goto N
	}
	ca = U
O:
	*(*int64)(unsafe.Add(a, uint32(aW+dn)+16)) = ca
	*(*int32)(unsafe.Add(a, uint32(e+q))) = 1
	cT = base.F64_convert_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = cT
	*(*float64)(unsafe.Add(a, uint32(f)+1016)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 72
	dp = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+1024)) = uint8(dp)
	dq = 0
	aX = *(*int32)(unsafe.Add(a, _consts[11]))
	if aX == dq {
		goto r
	}
	if uint32(l1) < uint32(aX) {
		goto P
	}
	dr = *(*int32)(unsafe.Add(a, _consts[13]))
	aY = int32(uint32(l1) >> 5)
	aZ = dr + aY&134217472 + aY&224
	fx = *(*int64)(unsafe.Add(a, uint32(aZ)))
	fy = *(*int64)(unsafe.Add(a, uint32(aZ)+16))
	if fx&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(fy^-1) == 0 {
		goto r
	}
P:
	ds = *(*int32)(unsafe.Add(a, _consts[12]))
	dt = 1
	*(*uint8)(unsafe.Add(a, uint32(ds+int32(uint32(l1)>>9)))) = uint8(dt)
r:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fA
	goto b
D:
	if W&255 == 0 {
		goto m
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e5
	c1 = Fn2518(m, b+696)
	a = m.M
	if c1 == 0 {
		goto m
	}
	goto l
o:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = cQ
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1024)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bT
	cS = *(*float64)(unsafe.Add(a, uint32(f)+1016))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = cS
	if bT != 72 {
		goto Q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(cS))+12))
	if c3 == 0 {
		goto R
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e9
	Fn2643(m, b+3072, b+600, 68512, 1170152)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	gG = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = gG
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bU
	fa = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fe
	Fn1713(m, b+928, b+584, b+568, b+552)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
S:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fn
T:
	ft = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fu
	goto b
H:
	if X&255 == 0 {
		goto p
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e7
	c2 = Fn2518(m, b+680)
	a = m.M
	if c2 == 0 {
		goto p
	}
	goto o
Q:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b2
	Fn2643(m, b+3072, b+664, 68512, 1470104)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	gH = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = gH
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b4
	fo = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fs
	Fn1713(m, b+944, b+648, b+632, b+616)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto T
R:
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	aH = 72
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[7]))))
	Y = aG * 12
	A = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[8])))
	c6 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[9])))
	if uint32(c6) <= uint32(A) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[8]))) = A + aI
	c7 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(c7+int32(uint32(A)>>4)))) = uint8(aH)
	u = A
V:
	B = e + u
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = u + 16
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	ff = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fg
	aJ = b + 536
	g = *(*float64)(unsafe.Add(a, uint32(aJ)))
	bV = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	bW = bV + -1
	if 3 < uint64(bW) {
		goto f
	}
	switch base.I32_wrap_i64(bW) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto W
	}
	bX = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bX) {
		goto X
	}
	bY = bX
Y:
	T = bY
s:
	db = 0
	dc = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = dc + u
	*(*int32)(unsafe.Add(a, uint32(aN))) = 1
	if T == 0 {
		goto Z
	}
	b0 = T
aa:
	*(*int64)(unsafe.Add(a, uint32(aN+db)+16)) = b0
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(u)
	b1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b1
	fh = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fj
	Fn1167(m, b+3072, b+520, b+504)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fl
	goto S
U:
	c8 = Fn2534(m, aI, aH)
	a = m.M
	u = c8
	goto V
f:
	T = bV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto s
W:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ab
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto f
	}
ab:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto t
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto t
	}
	aM = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
ac:
	T = base.I64_extend_i32_u(aM) | -2212217395085312
	goto s
X:
	bY = 9221120237041090560
	goto Y
t:
	c9 = 0
	aK = Fn2512(m, c9, 4)
	a = m.M
	da = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = aK + da
	bZ = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(Z))) = base.F64_lt(g, float64(0))
	if uint64(bZ) < 4294967296 {
		goto ad
	}
	aL = 2
ae:
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aL
	aM = aK
	goto ac
ad:
	aL = 1
	goto ae
Z:
	b0 = -2243003720663040
	goto aa
I:
	dj = Fn2534(m, aP, 72)
	a = m.M
	q = dj
	goto J
e:
	U = b5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto q
K:
	if base.F64_ge(h, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
af:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto u
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto u
	}
	aV = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
ag:
	U = base.I64_extend_i32_u(aV) | -2212217395085312
	goto q
L:
	b8 = 9221120237041090560
	goto M
u:
	dl = 0
	aT = Fn2512(m, dl, 4)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = aT + dm
	b9 = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(ab))) = base.F64_lt(h, float64(0))
	if uint64(b9) < 4294967296 {
		goto ah
	}
	aU = 2
ai:
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aU
	aV = aT
	goto ag
ah:
	aU = 1
	goto ai
N:
	ca = -2243003720663040
	goto O
g:
	Fn2532(m, 42, 68104)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gK = *(*float64)(unsafe.Add(a, uint32(f)+1368))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = gK
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1376)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cg
	fN = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fN
	v = b + 816
	ac = b + 392
	dD = m.G0
	c = dD - 48
	m.G0 = c
	a3 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if a3 == 6 {
		goto aj
	}
	if a3 != 33 {
		goto ak
	}
	dE = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	gL = *(*float64)(unsafe.Add(a, uint32(ac)))
	ad = a4 + base.I32_trunc_sat_f64_u(gL)
	dF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if dF == dE {
		goto al
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if dG != 0 {
		goto am
	}
al:
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ch
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ch
d:
	cj = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ck
	*(*int64)(unsafe.Add(a, uint32(c))) = ck
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cj
	Fn1252(m, v, c)
	a = m.M
v:
	m.G0 = c + 48
	cl = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(cl+-1) {
		goto an
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+816))
	cX = float64(0)
	if base.F64_gt(cW, cX)|base.F64_lt(cW, cX) == 1 {
		goto w
	}
	goto g
ao:
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fM
	dB = Fn2637(m, b+424, b+408)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if dB != -1 {
		goto c
	}
	goto n
F:
	fH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fI
	Fn1721(m, b+3072, b+440)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ce
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = cU
	cf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = cf
	if ce != cf {
		goto ao
	}
	cV = cU
	goto G
aj:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	dI = *(*int32)(unsafe.Add(a, _consts[1]))
	gM = *(*float64)(unsafe.Add(a, uint32(ac)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI+base.I32_trunc_sat_f64_u(gM))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+uint32(_consts[15]))))
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_convert_i32_u(int32(uint32(dK)>>4) & 1)
	goto v
ak:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
	goto v
am:
	dH = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	p = *(*int64)(unsafe.Add(a, uint32(a4+dH)))
	if p == 0 {
		ci = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ci
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ci
		goto d
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
		goto d
	}
	if p&4398046511104 != 0 {
		Fn2513(m, c+32, p)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto d
w:
	a5 = b + 976
	dM = 4
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a6<<1)+uint32(_consts[7]))))
	ae = a6 * 12
	E = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[8])))
	dN = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[9])))
	if uint32(dN) <= uint32(E) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[8]))) = E + a7
	dO = *(*int32)(unsafe.Add(a, _consts[10]))
	dP = 7
	*(*uint8)(unsafe.Add(a, uint32(dO+int32(uint32(E)>>4)))) = uint8(dP)
	F = E
aq:
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(a5))) = base.F64_convert_i32_u(F)
	dR = 0
	dS = *(*int32)(unsafe.Add(a, _consts[1]))
	G = dS + F
	*(*uint16)(unsafe.Add(a, uint32(G)+2)) = uint16(dM)
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(dR)
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = 65536
	a8 = F + 16
	a9 = 2147483647
	if uint32(a8) < uint32(a9) {
		goto ar
	}
	ba = a9
as:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ba
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fR
	Fn2643(m, b+960, b+360, 328, 1170224)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fV
	Fn1179(m, b+3072, b+344, b+328)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = -2190227162529792
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = -536561674265272
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = -536561674259576
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	cm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cn = cm + -1
	if 3 < uint64(cn) {
		goto h
	}
	switch base.I32_wrap_i64(cn) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto at
	}
	co = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(co) {
		goto au
	}
	cp = co
av:
	aC = cp
x:
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aC
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
	cr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cs = cr + -1
	if 3 < uint64(cs) {
		goto i
	}
	switch base.I32_wrap_i64(cs) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aw
	}
	ct = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(ct) {
		goto ax
	}
	cu = ct
ay:
	aD = cu
y:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aD
	cw = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cx
	fW = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cx
	Fn1749(m, l4, b+312, b+296, b+280, 5, b+776)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d0 != 72 {
		goto az
	}
	gN = *(*float64)(unsafe.Add(a, uint32(l2)))
	d1 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(gN))+12))
	if d1 == 0 {
		goto aA
	}
	fY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fZ
	Fn2643(m, b+3072, b+168, 68512, 1170296)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = f0
	gO = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = gO
	f1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = f2
	gP = *(*float64)(unsafe.Add(a, uint32(l4)))
	f3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bh = b + 880
	d3 = 2
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(bi<<1)+uint32(_consts[7]))))
	ah = bi * 12
	H = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[8])))
	d4 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[9])))
	if uint32(d4) <= uint32(H) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[8]))) = H + bj
	d5 = *(*int32)(unsafe.Add(a, _consts[10]))
	d6 = 7
	*(*uint8)(unsafe.Add(a, uint32(d5+int32(uint32(H)>>4)))) = uint8(d6)
	I = H
aC:
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bh))) = base.F64_convert_i32_u(I)
	d8 = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[1]))
	J = d9 + I
	*(*uint16)(unsafe.Add(a, uint32(J)+2)) = uint16(d3)
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(d8)
	*(*int64)(unsafe.Add(a, uint32(J)+4)) = 65536
	bk = I + 16
	bl = 2147483647
	if uint32(bk) < uint32(bl) {
		goto aD
	}
	bm = bl
aE:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bm
	gQ = *(*float64)(unsafe.Add(a, uint32(b)+880))
	r = e + base.I32_trunc_sat_f64_u(gQ)
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(f3)
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*uint8)(unsafe.Add(a, uint32(r)+17)) = uint8(f4)
	*(*float64)(unsafe.Add(a, uint32(r)+24)) = gP
	gR = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(r)+32)) = gR
	ea = 2
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(ea)
	bn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	if bn != 0 {
		goto aF
	}
	eb = 0
	ec = m.G0
	l = ec - 32
	m.G0 = l
	ed = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[19])))
	ai = Fn2603(m, w, w)
	a = m.M
	bo = w << 3
	if bo == eb {
		goto aG
	}
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	ee = *(*int32)(unsafe.Add(a, uint32(aj+ai)+4))
	base.MemoryCopy(m, aj+ee, aj+95144, bo)
aG:
	if w < 1 {
		goto aH
	}
	ef = 0
	eg = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = 95144
	al = ef
	am = eg
aI:
	cy = *(*int64)(unsafe.Add(a, uint32(am+ak)))
	if cy&-8796093022208 != -1618481116086272 {
		bp = am
		goto aJ
	}
	eh = Fn2612(m, base.I32_wrap_i64(cy))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = base.F64_convert_i32_u(eh)
	cz = 72
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = cz
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cz
	f5 = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = f5
	Fn2609(m, ai, al, l)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, _consts[1]))
	bp = ei
aJ:
	bq = al + 1
	if w != bq {
		ak = ak + 8
		al = bq
		am = bp
		goto aI
	}
aH:
	m.G0 = l + 32
	*(*float64)(unsafe.Add(a, uint32(b)+760)) = base.F64_convert_i32_u(ai)
	cA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cA
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f8
	Fn1487(m, b+3072, b+152, 1060928, b+136)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
aK:
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	gd = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gb
	Fn1713(m, b+3072, b+120, b+104, b+88)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto c
an:
	if cl == 0 {
		goto g
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fP
	dL = Fn2518(m, b+376)
	a = m.M
	if dL == 0 {
		goto g
	}
	goto w
ap:
	dQ = Fn2534(m, a7, 7)
	a = m.M
	F = dQ
	goto aq
ar:
	ba = a8
	goto as
h:
	aC = cm<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto x
at:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aL
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto h
	}
aL:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto z
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto z
	}
	bd = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
aM:
	aC = base.I64_extend_i32_u(bd) | -2212217395085312
	goto x
au:
	cp = 9221120237041090560
	goto av
z:
	dV = 0
	bb = Fn2512(m, dV, 4)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, _consts[1]))
	af = bb + dW
	cq = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(af))) = base.F64_lt(i, float64(0))
	if uint64(cq) < 4294967296 {
		goto aN
	}
	bc = 2
aO:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bc
	bd = bb
	goto aM
aN:
	bc = 1
	goto aO
i:
	aD = cr<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto y
aw:
	if base.F64_ge(j, float64(0)) == 0 {
		goto aP
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto i
	}
aP:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto A
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto A
	}
	bg = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
aQ:
	aD = base.I64_extend_i32_u(bg) | -2212217395085312
	goto y
ax:
	cu = 9221120237041090560
	goto ay
A:
	dX = 0
	be = Fn2512(m, dX, 4)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = be + dY
	cv = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(ag))) = base.F64_lt(j, float64(0))
	if uint64(cv) < 4294967296 {
		goto aR
	}
	bf = 2
aS:
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bf
	bg = be
	goto aQ
aR:
	bf = 1
	goto aS
az:
	gq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gr
	Fn2643(m, b+3072, b+264, 68512, 1470176)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gs
	gV = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = gV
	gt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gu
	gW = *(*float64)(unsafe.Add(a, uint32(l3)))
	bJ = b + 864
	eL = 2
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(bK<<1)+uint32(_consts[7]))))
	av = bK * 12
	Q = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[8])))
	eM = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[9])))
	if uint32(eM) <= uint32(Q) {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[8]))) = Q + bL
	eN = *(*int32)(unsafe.Add(a, _consts[10]))
	eO = 7
	*(*uint8)(unsafe.Add(a, uint32(eN+int32(uint32(Q)>>4)))) = uint8(eO)
	R = Q
aU:
	*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bJ))) = base.F64_convert_i32_u(R)
	eQ = 0
	eR = *(*int32)(unsafe.Add(a, _consts[1]))
	S = eR + R
	*(*uint16)(unsafe.Add(a, uint32(S)+2)) = uint16(eL)
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(eQ)
	*(*int64)(unsafe.Add(a, uint32(S)+4)) = 65536
	bM = R + 16
	bN = 2147483647
	if uint32(bM) < uint32(bN) {
		goto aV
	}
	bO = bN
aW:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bO
	gX = *(*float64)(unsafe.Add(a, uint32(b)+864))
	t = e + base.I32_trunc_sat_f64_u(gX)
	gY = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(t)+24)) = gY
	gv = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(gv)
	*(*uint8)(unsafe.Add(a, uint32(t)+17)) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(t)+32)) = gW
	eS = 2
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(eS)
	bP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	if bP != 0 {
		goto aX
	}
	eT = 0
	eU = m.G0
	o = eU - 32
	m.G0 = o
	eV = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[21])))
	aw = Fn2603(m, z, z)
	a = m.M
	bQ = z << 3
	if bQ == eT {
		goto aY
	}
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	eW = *(*int32)(unsafe.Add(a, uint32(ax+aw)+4))
	base.MemoryCopy(m, ax+eW, ax+112072, bQ)
aY:
	if z < 1 {
		goto aZ
	}
	eX = 0
	eY = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = 112072
	az = eX
	aA = eY
a0:
	cL = *(*int64)(unsafe.Add(a, uint32(aA+ay)))
	if cL&-8796093022208 != -1618481116086272 {
		bR = aA
		goto a1
	}
	eZ = Fn2612(m, base.I32_wrap_i64(cL))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o)+16)) = base.F64_convert_i32_u(eZ)
	cM = 72
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = cM
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = cM
	gw = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(o))) = gw
	Fn2609(m, aw, az, o)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, _consts[1]))
	bR = e0
a1:
	bS = az + 1
	if z != bS {
		ay = ay + 8
		az = bS
		aA = bR
		goto a0
	}
aZ:
	m.G0 = o + 32
	*(*float64)(unsafe.Add(a, uint32(b)+712)) = base.F64_convert_i32_u(aw)
	cN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cN
	gx = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gz
	Fn1487(m, b+3072, b+248, 1170368, b+232)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
a2:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gD = *(*int64)(unsafe.Add(a, uint32(l2)))
	gE = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gC
	Fn1713(m, b+3072, b+216, b+200, b+184)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	goto c
aA:
	gS = *(*float64)(unsafe.Add(a, uint32(l4)))
	gT = *(*float64)(unsafe.Add(a, uint32(l3)))
	gf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	br = b + 912
	el = 2
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(bs<<1)+uint32(_consts[7]))))
	an = bs * 12
	K = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[8])))
	em = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[9])))
	if uint32(em) <= uint32(K) {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[8]))) = K + bt
	en = *(*int32)(unsafe.Add(a, _consts[10]))
	eo = 7
	*(*uint8)(unsafe.Add(a, uint32(en+int32(uint32(K)>>4)))) = uint8(eo)
	L = K
a4:
	*(*int64)(unsafe.Add(a, uint32(br)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(br))) = base.F64_convert_i32_u(L)
	eq = 0
	er = *(*int32)(unsafe.Add(a, _consts[1]))
	N = er + L
	*(*uint16)(unsafe.Add(a, uint32(N)+2)) = uint16(el)
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(eq)
	*(*int64)(unsafe.Add(a, uint32(N)+4)) = 65536
	bu = L + 16
	bv = 2147483647
	if uint32(bu) < uint32(bv) {
		goto a5
	}
	bw = bv
a6:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bw
	gU = *(*float64)(unsafe.Add(a, uint32(b)+912))
	s = e + base.I32_trunc_sat_f64_u(gU)
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(gf)
	*(*uint8)(unsafe.Add(a, uint32(s)+17)) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(s)+32)) = gT
	*(*float64)(unsafe.Add(a, uint32(s)+24)) = gS
	es = 2
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(es)
	bx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	if bx != 0 {
		goto a7
	}
	et = 0
	eu = m.G0
	n = eu - 32
	m.G0 = n
	ev = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[23])))
	ao = Fn2603(m, x, x)
	a = m.M
	by = x << 3
	if by == et {
		goto a8
	}
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	ew = *(*int32)(unsafe.Add(a, uint32(ap+ao)+4))
	base.MemoryCopy(m, ap+ew, ap+95176, by)
a8:
	if x < 1 {
		goto a9
	}
	ex = 0
	ey = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = 95176
	ar = ex
	as = ey
ba:
	cB = *(*int64)(unsafe.Add(a, uint32(as+aq)))
	if cB&-8796093022208 != -1618481116086272 {
		bz = as
		goto bb
	}
	ez = Fn2612(m, base.I32_wrap_i64(cB))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(n)+16)) = base.F64_convert_i32_u(ez)
	cC = 72
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = cC
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cC
	gg = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(n))) = gg
	Fn2609(m, ao, ar, n)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, _consts[1]))
	bz = eA
bb:
	bA = ar + 1
	if x != bA {
		aq = aq + 8
		ar = bA
		as = bz
		goto ba
	}
a9:
	m.G0 = n + 32
	*(*float64)(unsafe.Add(a, uint32(b)+744)) = base.F64_convert_i32_u(ao)
	cD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	gh = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gj
	Fn1487(m, b+3072, b+72, 1061000, b+56)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
bc:
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	bC = 72
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(bB<<1)+uint32(_consts[7]))))
	at = bB * 12
	O = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[8])))
	eC = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[9])))
	if uint32(eC) <= uint32(O) {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[8]))) = O + bD
	eD = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(eD+int32(uint32(O)>>4)))) = uint8(bC)
	y = O
be:
	P = e + y
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = y + 16
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	gk = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gl
	bE = b + 40
	k = *(*float64)(unsafe.Add(a, uint32(bE)))
	cE = *(*int64)(unsafe.Add(a, uint32(bE)+8))
	cF = cE + -1
	if 3 < uint64(cF) {
		goto j
	}
	switch base.I32_wrap_i64(cF) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto bf
	}
	cG = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(cG) {
		goto bg
	}
	cH = cG
bh:
	V = cH
B:
	eH = 0
	eI = *(*int32)(unsafe.Add(a, _consts[1]))
	bI = eI + y
	*(*int32)(unsafe.Add(a, uint32(bI))) = 1
	if V == 0 {
		goto bi
	}
	cJ = V
bj:
	*(*int64)(unsafe.Add(a, uint32(bI+eH)+16)) = cJ
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
	cK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cK
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = base.F64_convert_i32_u(y)
	gm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gn = *(*int64)(unsafe.Add(a, uint32(l2)))
	gp = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gm
	Fn1167(m, b+3072, b+24, b+8)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto c
aB:
	d7 = Fn2534(m, bj, 7)
	a = m.M
	I = d7
	goto aC
aD:
	bm = bk
	goto aE
aF:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(bn)
	goto aK
a3:
	ep = Fn2534(m, bt, 7)
	a = m.M
	L = ep
	goto a4
a5:
	bw = bu
	goto a6
a7:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(bx)
	goto bc
bd:
	eE = Fn2534(m, bD, bC)
	a = m.M
	y = eE
	goto be
j:
	V = cE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto B
bf:
	if base.F64_ge(k, float64(0)) == 0 {
		goto bk
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto j
	}
bk:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto C
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto C
	}
	bH = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
bl:
	V = base.I64_extend_i32_u(bH) | -2212217395085312
	goto B
bg:
	cH = 9221120237041090560
	goto bh
C:
	eF = 0
	bF = Fn2512(m, eF, 4)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, _consts[1]))
	au = bF + eG
	cI = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(au))) = base.F64_lt(k, float64(0))
	if uint64(cI) < 4294967296 {
		goto bm
	}
	bG = 2
bn:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bG
	bH = bF
	goto bl
bm:
	bG = 1
	goto bn
bi:
	cJ = -2243003720663040
	goto bj
aT:
	eP = Fn2534(m, bL, 7)
	a = m.M
	R = eP
	goto aU
aV:
	bO = bM
	goto aW
aX:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(bP)
	goto a2
}
func Fn581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aE, b, aF, aG, aH, aI, aJ, aK, aL, aM, aN, O, P, j, aO, Q int32
	var aP, aQ, s, aR, aS, t, aT, u, R, aU, aV, aW, aX, S, aY, T int32
	var U, v, k, aZ, a0, a1, a2, l, a3, a4, n, V, W, X, e, a5 int32
	var Y, a6, a7, f, a8, h, w, Z, x, a9, ba, bb, y, z, A, bc int32
	var bd, aa, ab, be, bf, bg, B, ac, bh, bi, bj, bk, ad, bl, ae, af int32
	var C, o, bm, bn, bo, bp, p, bq, br, q, ag, ah, ai, d, bs, aj int32
	var bt, bu, g, bv, i, D, ak, E, bw, bx, by, F, G, H, bz, bA int32
	var al, am, bB, bC, bD int32
	var c, bE, an, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, I, bP, bQ int64
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, ao, b3, b4, b5 int64
	var ap, b6, b7, b8, b9, ca, cb, cc, cd, ce, aq, ar, as, cf, at, cg int64
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, au, cv int64
	var cw, cx, cy, cz, cA, cB, cC, cD, J, av, aw, cE, ax, cF, cG, cH int64
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, ay int64
	var az, aA, cS, aB, aC, r, cT, K, cU, L, cV, cW, aD, cX, cY, cZ float64
	var N, c0 float64
	aE = m.G0
	b = aE - 4832
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aF-(b+720)) < 131073 {
		goto c
	}
	Fn935(m, b+720)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
c:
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
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	bE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bE&4294967167 != 67 {
		goto b
	}
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(an+-1) {
		goto g
	}
	az = *(*float64)(unsafe.Add(a, uint32(l5)))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) == 1 {
		goto d
	}
b:
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bD == 0 {
		goto h
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cR
i:
	m.G0 = b + 4832
	return
a:
	return
d:
	bH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bI
	Fn2643(m, b+2784, b+496, 72896, 1096136)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if bJ&4294967167 != 67 {
		goto b
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bL
	Fn2643(m, b+2784, b+480, 72896, 1096208)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bM
	cS = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cS
	bN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bO
	Fn2643(m, b+2784, b+464, 72824, 1096280)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	I = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = aB
	if 33030144 <= uint32(b+2784) {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aL-(b+2784)) < 131073 {
		goto e
	}
	Fn935(m, b+2784)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
e:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bQ
	aN = Fn2624(m, b+448, 72904, 4)
	a = m.M
	if aN == 0 {
		goto j
	}
	j = 195
	r = float64(0)
f:
	bT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bU
	Fn2643(m, b+2784, b+416, 72912, 1096352)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Q = 0
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if bV&4294967167 != 67 {
		K = float64(0)
		s = Q
		goto k
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bX
	Fn2643(m, b+688, b+400, 72912, 1096424)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+696)))
	cT = *(*float64)(unsafe.Add(a, uint32(b)+688))
	K = cT
	s = aQ
k:
	bY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bZ
	Fn2643(m, b+2784, b+384, 72928, 1096496)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if b0&4294967167 != 67 {
		L = float64(0)
		t = Q
		goto l
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b2
	Fn2643(m, b+2784, b+368, 72928, 1096568)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ao
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b3
	cU = *(*float64)(unsafe.Add(a, uint32(b)+688))
	L = cU
	t = base.I32_wrap_i64(ao)
l:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b5
	aT = Fn2624(m, b+352, 72952, 5)
	a = m.M
	if aT == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	R = u + l1
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(R)+112)))
	cV = *(*float64)(unsafe.Add(a, uint32(R)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ap
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b6
	Fn2643(m, b+672, b+336, 72408, 1096640)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b8
	Fn2643(m, b+640, b+320, 67856, 1096712)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ca
	Fn2643(m, b+608, b+304, 72968, 1096784)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if cb&4294967167 == 67 {
		goto n
	}
	aq = 0
	aD = float64(0)
o:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aD
	S = b + 576
	aY = 3
	T = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[7]))))
	v = T * 12
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8])))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	if uint32(aZ) <= uint32(k) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8]))) = k + U
	a0 = *(*int32)(unsafe.Add(a, _consts[10]))
	a1 = 7
	*(*uint8)(unsafe.Add(a, uint32(a0+int32(uint32(k)>>4)))) = uint8(a1)
	l = k
q:
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_convert_i32_u(l)
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	n = a4 + l
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(aY)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(a3)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 65536
	V = l + 16
	W = 2147483647
	if uint32(V) < uint32(W) {
		goto r
	}
	X = W
s:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = X
	cX = *(*float64)(unsafe.Add(a, uint32(b)+576))
	e = u + base.I32_trunc_sat_f64_u(cX)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = r
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = K
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = L
	a5 = 3
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(a5)
	Y = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[24])))
	if Y != 0 {
		goto t
	}
	a6 = 0
	a7 = m.G0
	f = a7 - 32
	m.G0 = f
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[25])))
	w = Fn2603(m, h, h)
	a = m.M
	Z = h << 3
	if Z == a6 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	a9 = *(*int32)(unsafe.Add(a, uint32(x+w)+4))
	base.MemoryCopy(m, x+a9, x+73000, Z)
u:
	if h < 1 {
		goto v
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	y = 73000
	z = ba
	A = bb
w:
	ar = *(*int64)(unsafe.Add(a, uint32(A+y)))
	if ar&-8796093022208 != -1618481116086272 {
		aa = A
		goto x
	}
	bc = Fn2612(m, base.I32_wrap_i64(ar))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(bc)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = as
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = as
	cf = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = cf
	Fn2609(m, w, z, f)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = bd
x:
	ab = z + 1
	if h != ab {
		y = y + 8
		z = ab
		A = aa
		goto w
	}
v:
	m.G0 = f + 32
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(w)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = at
	cg = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ci
	Fn1487(m, b+2784, b+272, 1055096, b+256)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
y:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	co = *(*int64)(unsafe.Add(a, uint32(l4)))
	cp = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cn
	cr = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cs
	Fn2470(m, b+2784, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
g:
	if an == 0 {
		goto b
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bG
	aH = Fn2518(m, b+512)
	a = m.M
	if aH == 0 {
		goto b
	}
	goto d
j:
	if I&4294967167 != 67 {
		j = 0
		r = float64(0)
		goto f
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bS
	O = Fn2624(m, b+432, 72840, 15)
	a = m.M
	if O != 0 {
		goto z
	}
	P = -61
A:
	if O != 0 {
		goto B
	}
	aC = float64(0)
C:
	j = P
	r = aC
	goto f
z:
	P = base.I32_wrap_i64(I)
	goto A
B:
	aC = aB
	goto C
m:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cu
	bg = Fn2624(m, b+160, 73024, 6)
	a = m.M
	if bg == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(l1)
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = B + l1
	au = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+112)))
	cY = *(*float64)(unsafe.Add(a, uint32(ac)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	cv = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cv
	Fn2643(m, b+656, b+144, 72408, 1096928)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cx
	Fn2643(m, b+624, b+128, 72304, 1097000)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cz
	Fn2643(m, b+2784, b+112, 73040, 1097072)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if cA&4294967167 == 67 {
		goto D
	}
	J = 0
	N = float64(0)
E:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = N
	ad = b + 560
	bl = 4
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[7]))))
	C = ae * 12
	o = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[8])))
	bm = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[9])))
	if uint32(bm) <= uint32(o) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[8]))) = o + af
	bn = *(*int32)(unsafe.Add(a, _consts[10]))
	bo = 7
	*(*uint8)(unsafe.Add(a, uint32(bn+int32(uint32(o)>>4)))) = uint8(bo)
	p = o
G:
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ad))) = base.F64_convert_i32_u(p)
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	q = br + p
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(bl)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(bq)
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = 65536
	ag = p + 16
	ah = 2147483647
	if uint32(ag) < uint32(ah) {
		goto H
	}
	ai = ah
I:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ai
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	d = B + base.I32_trunc_sat_f64_u(c0)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = K
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = r
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = L
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = N
	bs = 4
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bs)
	aj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[26])))
	if aj != 0 {
		goto J
	}
	bt = 0
	bu = m.G0
	g = bu - 32
	m.G0 = g
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[27])))
	D = Fn2603(m, i, i)
	a = m.M
	ak = i << 3
	if ak == bt {
		goto K
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	bw = *(*int32)(unsafe.Add(a, uint32(E+D)+4))
	base.MemoryCopy(m, E+bw, E+73072, ak)
K:
	if i < 1 {
		goto L
	}
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	F = 73072
	G = bx
	H = by
M:
	av = *(*int64)(unsafe.Add(a, uint32(H+F)))
	if av&-8796093022208 != -1618481116086272 {
		al = H
		goto N
	}
	bz = Fn2612(m, base.I32_wrap_i64(av))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(bz)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aw
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aw
	cE = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = cE
	Fn2609(m, D, G, g)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, _consts[1]))
	al = bA
N:
	am = G + 1
	if i != am {
		F = F + 8
		G = am
		H = al
		goto M
	}
L:
	m.G0 = g + 32
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(D)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	cF = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cH
	Fn1487(m, b+2784, b+80, 1055168, b+64)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
O:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cN = *(*int64)(unsafe.Add(a, uint32(l4)))
	cO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cM
	Fn1720(m, b+2784, b+48, b+32, b+16, b)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
n:
	cc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cd
	Fn2643(m, b+592, b+288, 72968, 1096856)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+600))
	cW = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aq = ce
	aD = cW
	goto o
p:
	a2 = Fn2534(m, U, 7)
	a = m.M
	l = a2
	goto q
r:
	X = V
	goto s
t:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(Y)
	goto y
D:
	cB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cC
	Fn2643(m, b+576, b+96, 73040, 1097144)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+584))
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+576))
	J = cD
	N = cZ
	goto E
F:
	bp = Fn2534(m, af, 7)
	a = m.M
	p = bp
	goto G
H:
	ai = ag
	goto I
J:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aj)
	goto O
h:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	goto i
}
func Fn600(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var aj, a, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, r int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, p, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7 int32
	var c, a8, a9, s, e, ba, bb, h, bc, bd, be, t, bf, bg, u, v int64
	var bh, bi, bj, bk, bl, bm, bn, bo, w, bp, bq, x, br, bs, bt, y int64
	var bu, bv, z, A, bw, bx, by, bz, bA, bB, bC, bD, B, C, bE, bF int64
	var bG, bH, D, E, k, F, bI, bJ, bK, bL, bM, bN, bO, bP, G, H int64
	var bQ, bR, bS, bT, bU, bV, l, I, bW, bX, bY, bZ, b0, b1, b2, b3 int64
	var J, K, L, N, b4, b5, b6, b7, b8, b9, ca, cb, O, P, cc, cd int64
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, Q, cn, co, cp, cq, cr, cs int64
	var ct, cu, cv, q, cw, cx, cy, f, cz, cA, cB, cC, n, R int64
	var d, i, cD, S, T, cE, U, V, W, X, Y, Z, aa, cF, cG, ab float64
	var ac, j, ad, ae, af, ag, ah, g, ai, o float64
	_ = aW
	aj = m.G0
	a = aj - 3024
	m.G0 = a
	if 33030144 <= uint32(a+976) {
		goto i
	}
	ak = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(ak-(a+976)) < 131073 {
		goto i
	}
	Fn935(m, a+976)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
i:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = c
	a8 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(l1))) = c
	a9 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	s = 1
	*(*int64)(unsafe.Add(b, uint32(l1)+8)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = a8
	e = s
	d = float64(0)
j:
	ba = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bb
	Fn2643(m, a+800, a+704, 97008, 1222568)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = h
	i = *(*float64)(unsafe.Add(b, uint32(a)+800))
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = i
	bc = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bd
	Fn2643(m, a+800, a+688, 72672, 1222640)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+808))
	if be != 1 {
		goto k
	}
	cD = *(*float64)(unsafe.Add(b, uint32(a)+800))
	if base.F64_ne(cD, float64(1)) != 0 {
		goto k
	}
	t = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if 1 < uint64(t+-1) {
		goto t
	}
	S = *(*float64)(unsafe.Add(b, uint32(l2)))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto l
	}
m:
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bR
	Fn2643(m, a+928, a+544, 72952, 1223072)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bV
	Fn2643(m, a+800, a+528, 98464, 1223144)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = l
	I = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = l
	if 1 < uint64(l+-1) {
		goto u
	}
	Y = *(*float64)(unsafe.Add(b, uint32(a)+896))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) != 1 {
		goto d
	}
n:
	aP = *(*int32)(unsafe.Add(b, uint32(a)+920))
	if aP == 0 {
		goto v
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = b1
	Fn1562(m, a+800, a+496, 98424, a+480, 1223216, 1)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = b3
	J = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = K
	Fn2643(m, a+832, a+464, 95928, 1223288)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = L
	N = 4679749636477419520
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = L
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = b7
	Fn1713(m, a+768, a+448, a+432, a+416)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = b9
	p = 0
	aT = Fn2624(m, a+400, p, p)
	b = m.M
	if aT == p {
		goto c
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cb
	Fn2643(m, a+816, a+384, 93352, 1223360)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	O = 4679749636477419520
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = O
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = P
	cc = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = cf
	Fn1713(m, a+800, a+368, a+352, a+336)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
c:
	aW = base.B2i32(1 < uint64(h+-1))
	if 1 < uint64(h+-1) {
		goto w
	}
	aa = float64(0)
	if base.F64_gt(i, aa)|base.F64_lt(i, aa) == 1 {
		goto o
	}
	f = e
	g = d
b:
	cz = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cA
	if 1 < uint64(h+-1) {
		goto x
	}
	ai = float64(0)
	if base.F64_gt(i, ai)|base.F64_lt(i, ai) == 1 {
		e = f
		d = g
		goto j
	}
	n = f
	o = g
e:
	*(*int64)(unsafe.Add(b, uint32(l1)+8)) = n
	*(*float64)(unsafe.Add(b, uint32(l1))) = o
	R = 0
	*(*int64)(unsafe.Add(b, uint32(l0))) = R
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = R
	m.G0 = a + 3024
	return
a:
	return
v:
	*(*int64)(unsafe.Add(b, uint32(l1)+8)) = e
	*(*float64)(unsafe.Add(b, uint32(l1))) = d
	Fn2532(m, 42, 67560)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int64)(unsafe.Add(b, uint32(l1)+8)) = e
	*(*float64)(unsafe.Add(b, uint32(l1))) = d
	Fn2532(m, 42, 67560)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	G = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = G
	goto c
f:
	D = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = D
	Fn2643(m, a+800, a+208, 98488, 1223720)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = k
	F = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = k
	if 1 < uint64(k+-1) {
		goto z
	}
	W = *(*float64)(unsafe.Add(b, uint32(a)+880))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) != 1 {
		goto g
	}
q:
	aJ = *(*int32)(unsafe.Add(b, uint32(a)+904))
	if aJ == 0 {
		goto y
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bN
	Fn1562(m, a+800, a+176, 93336, a+160, 1223792, 1)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bP
	goto p
A:
	*(*int64)(unsafe.Add(b, uint32(l1)+8)) = e
	*(*float64)(unsafe.Add(b, uint32(l1))) = d
	Fn2532(m, 42, 67560)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int64)(unsafe.Add(b, uint32(l1)+8)) = e
	*(*float64)(unsafe.Add(b, uint32(l1))) = d
	Fn2532(m, 42, 67560)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int64)(unsafe.Add(b, uint32(l1)+8)) = e
	*(*float64)(unsafe.Add(b, uint32(l1))) = d
	Fn2532(m, 42, 67560)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int64)(unsafe.Add(b, uint32(l1)+8)) = e
	*(*float64)(unsafe.Add(b, uint32(l1))) = d
	Fn2532(m, 42, 67560)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	br = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bs
	Fn2643(m, a+800, a+320, 72672, 1223432)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = 2
	bt = *(*int64)(unsafe.Add(b, uint32(a)+808))
	cE = *(*float64)(unsafe.Add(b, uint32(a)+800))
	r = base.B2i32(bt == 1) & base.F64_eq(cE, float64(3))
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = base.F64_convert_i32_u(r)
	if r != 1 {
		goto c
	}
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if 1 < uint64(y+-1) {
		goto E
	}
	U = *(*float64)(unsafe.Add(b, uint32(l2)))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto r
	}
	goto f
l:
	u = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = u
	Fn2643(m, a+912, a+656, 72952, 1222712)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bi
	Fn2643(m, a+896, a+640, 98424, 1222784)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(b, uint32(a)+936))
	if ar == 0 {
		goto D
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bm
	Fn1562(m, a+880, a+624, 98464, a+608, 1222856, 1)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bo
	Fn2643(m, a+864, a+592, 72952, 1222928)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(b, uint32(a)+872))
	if au == 0 {
		goto C
	}
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = w
	bp = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bq
	x = 4681501158500466688
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = w
	Fn1562(m, a+848, a+576, 98424, a+560, 1223000, 1)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
t:
	if t == 0 {
		goto m
	}
	bf = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bg
	ao = Fn2518(m, a+672)
	b = m.M
	if ao == 0 {
		goto m
	}
	goto l
r:
	z = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = z
	Fn2643(m, a+800, a+288, 93336, 1223504)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bx
	az = *(*int32)(unsafe.Add(b, uint32(a)+904))
	if az == 0 {
		goto B
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bB
	Fn1562(m, a+800, a+272, 98488, a+256, 1223576, 1)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bD
	aB = *(*int32)(unsafe.Add(b, uint32(a)+968))
	if aB == 0 {
		goto A
	}
	B = 0
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = B
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = C
	bE = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = C
	Fn1562(m, a+800, a+240, 93336, a+224, 1223648, 1)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bH
	goto p
E:
	if y == 0 {
		goto f
	}
	bu = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bv
	ax = Fn2518(m, a+304)
	b = m.M
	if ax == 0 {
		goto f
	}
	goto r
g:
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = 0
	goto q
z:
	if k == 0 {
		goto g
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bJ
	aI = Fn2518(m, a+192)
	b = m.M
	if aI != 0 {
		goto q
	}
	goto g
d:
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = 0
	goto n
u:
	if l == 0 {
		goto d
	}
	bW = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bX
	aO = Fn2518(m, a+512)
	b = m.M
	if aO != 0 {
		goto n
	}
	goto d
o:
	ci = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cj
	Fn2643(m, a+800, a+128, 72672, 1223864)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+808))
	if ck != 1 {
		f = e
		g = d
		goto b
	}
	cF = *(*float64)(unsafe.Add(b, uint32(a)+800))
	if base.F64_ne(cF, float64(8)) != 0 {
		f = e
		g = d
		goto b
	}
	cl = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cm
	Fn2643(m, a+800, a+112, 73896, 1223936)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cG = *(*float64)(unsafe.Add(b, uint32(a)+800))
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = cG
	Q = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Q
	cn = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cn
	a0 = Fn2624(m, a+96, 94040, 2)
	b = m.M
	if a0 == 0 {
		goto F
	}
	if base.F64_eq(d, float64(0)) != 0 {
		n = e
		o = d
		goto e
	}
	ah = base.F64_add(d, float64(-1))
G:
	f = 1
	g = ah
	goto b
w:
	if h == 0 {
		f = e
		g = d
		goto b
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ch
	aX = Fn2518(m, a+144)
	b = m.M
	if aX == 0 {
		f = e
		g = d
		goto b
	}
	goto o
F:
	co = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cp
	ab = float64(0)
	a1 = Fn2624(m, a+80, 68368, 1)
	b = m.M
	if a1 != 0 {
		j = ab
		goto s
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cr
	a2 = Fn2624(m, a+64, 94016, 2)
	b = m.M
	if a2 != 0 {
		j = ab
		goto s
	}
	cs = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ct
	a3 = Fn2624(m, a+48, 94024, 2)
	b = m.M
	if a3 != 0 {
		goto H
	}
	ac = float64(1)
I:
	j = ac
s:
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = j
	ad = float64(0)
	if base.F64_gt(j, ad)|base.F64_lt(j, ad) != 1 {
		goto J
	}
	cu = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cv
	a4 = Fn2624(m, a+32, 94008, 2)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = 2
	if a4 != 0 {
		goto K
	}
	ae = float64(1)
L:
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = ae
J:
	q = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = q
	cw = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cw
	if 1 < uint64(q+-1) {
		goto M
	}
	af = *(*float64)(unsafe.Add(b, uint32(a)+928))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) != 1 {
		goto h
	}
	f = e
	g = d
	goto b
H:
	ac = float64(0)
	goto I
K:
	ae = float64(0)
	goto L
h:
	ah = base.F64_add(d, float64(1))
	goto G
M:
	if q == 0 {
		goto h
	}
	cx = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cy
	a5 = Fn2518(m, a+16)
	b = m.M
	if a5 != 0 {
		f = e
		g = d
		goto b
	}
	goto h
x:
	if h == 0 {
		n = f
		o = g
		goto e
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a))) = cC
	a6 = Fn2518(m, a)
	b = m.M
	if a6 != 0 {
		e = f
		d = g
		goto j
	}
	n = f
	o = g
	goto e
}
func Fn797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aU, b, aV, aW, aX, x, q, r, c, s, aY, aZ, a0, a1, a2, F int32
	var j, a3, a4, a5, G, a6, a7, a8, a9, y, ba, t, bb, bc, bd, be int32
	var H, bf, I, J, bg, bh, bi, bj, bk, bl, bm, bn, K, bo, L, N int32
	var bp, bq, br, bs, O, bt, P, Q, bu, bv, bw, bx, by, bz, bA, R int32
	var bB, S, T, bC, bD, bE, bF, U, bG, bH, bI, V, W, X, z, u int32
	var bJ, bK, bL, o, v, Y, bM, Z, bN, A, aa, ab, bO, bP, ac, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, ad, ae, af, bY, bZ, b0 int32
	var d, b1, b2, b3, ag, ah, b4, b5, b6, B, b7, b8, b9, ca, cb, k int64
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int64
	var ai, aj, cs, ak, ct, cu, cv, cw, cx, cy, cz, cA, cB, al, cC, cD int64
	var cE, l, cF, cG, am, an, ao, cH, cI, cJ, cK, cL, cM, cN, cO, cP int64
	var cQ, ap, cR, cS, cT, cU, cV, cW, aq, cX, cY, cZ, c0, c1, c2, c3 int64
	var c4, c5, c6, c7, c8, C, ar, as, at, au, c9, da, db, dc, av, aw int64
	var dd, de, df, dg, ax, ay, az, aA, aB, aC, aD, w, aE, i, aF, aG int64
	var aH, dh, aI, aJ, e, di, dj, dk, dl, dm, dn, do, dp, aK, dq, dr int64
	var ds, dt, du, aL, dv, dw, dx, dy, dz, dA, dB, dC, aM, aN int64
	var dD, f, g, dE, D, dF, dG, p, dH, dI, dJ, aO, dK, dL, aP, h float64
	var n, aQ, E, aR, aS, aT float64
	_, _ = aY, bb
	aU = m.G0
	b = aU - 5136
	m.G0 = b
	if 33030144 <= uint32(b+1040) {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aV-(b+1040)) < 131073 {
		goto l
	}
	Fn935(m, b+1040)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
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
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b2
	Fn2643(m, b+1008, b+688, 87792, 1144952)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = b3
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ag
	dD = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	x = base.I32_trunc_sat_f64_u(dD)
	ah = ag & 4294967295
	if ah != 7 {
		goto C
	}
	if x == 0 {
		goto m
	}
C:
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = q + x
	c = q + l1
	f = base.F64_convert_i32_u(l1)
	s = base.I32_wrap_i64(ah)
	aY = base.B2i32(s != 72)
	g = float64(0)
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = g
	if s != 72 {
		goto E
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	B = 1
	D = base.F64_convert_i32_u(aZ)
F:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = D
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if b7 != 1 {
		goto n
	}
	if B != 1 {
		goto n
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	if base.F64_lt(dF, D) != 0 {
		goto o
	}
m:
	do = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dp
	Fn2643(m, b+3088, b+624, 88008, 1191968)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aK
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dq
	if aK == 1 {
		ad = b + 1008
		goto G
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ds
	Fn1032(m, b+3088, b+608)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ad = b + 3088
G:
	n = *(*float64)(unsafe.Add(a, uint32(ad)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto H
	}
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
I:
	if af&13886 == 0 {
		goto p
	}
	dt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = du
	Fn2643(m, b+3088, b+592, 87840, 1192040)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aL
	*(*float64)(unsafe.Add(a, uint32(l3))) = aS
	if base.I32_wrap_i64(aL) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aS) == 0 {
		goto p
	}
c:
	dv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dA
	Fn396(m, b+3088, l1, b+576, b+560, b+544)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dC
	Fn2643(m, b+3088, b+528, 87808, 1192112)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aM
	*(*float64)(unsafe.Add(a, uint32(l3))) = aT
	if base.I32_wrap_i64(aM) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aT) != 0 {
		goto c
	}
p:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	m.G0 = b + 5136
	return
a:
	return
E:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b5
	Fn1721(m, b+3088, b+672)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	dE = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	B = b6
	D = dE
	goto F
o:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = g
	if s != 72 {
		goto J
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto q
	}
	j = base.I32_trunc_sat_f64_u(g)
K:
	if 2147483646 < uint32(j) {
		goto r
	}
	if base.F64_ne(g, base.F64_convert_i32_u(j)) != 0 {
		goto r
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(a3) <= uint32(j) {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(a4) <= uint32(j) {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	k = *(*int64)(unsafe.Add(a, uint32(q+a5+j<<3)))
	if k == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(k) {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = k
e:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aj
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cs
	if base.I32_wrap_i64(aj) != 0 {
		goto M
	}
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(x)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ak
	ct = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ct
	Fn1614(m, b+944, b+416, j)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
M:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cv
f:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cB
	y = l3
N:
	al = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = al
	cC = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cC
	if base.I32_wrap_i64(al) != 7 {
		goto O
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.I32_trunc_sat_f64_u(dG) == 0 {
		goto s
	}
O:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cE
	Fn2643(m, b+976, b+400, 87784, 1145024)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+976))
	l = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if l != 1 {
		goto P
	}
	if base.F64_eq(p, float64(27)) != 0 {
		goto t
	}
	if base.F64_eq(p, float64(5)) != 0 {
		goto u
	}
	if base.F64_eq(p, float64(3)) != 0 {
		goto b
	}
	if base.F64_eq(p, float64(4)) != 0 {
		goto b
	}
g:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dl
	Fn2643(m, b+3088, b+288, 4488, 1145456)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dn
	y = b + 976
	goto N
n:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cb
	a1 = Fn2637(m, b+656, b+640)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != -1 {
		goto m
	}
	goto o
d:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ai
	goto e
J:
	if s&-129 != 67 {
		goto Q
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cj
	Fn1117(m, b+3088, b+480, b+464)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cl
	goto f
q:
	if base.F64_gt(g, float64(0)) != 0 {
		goto R
	}
	F = 0
S:
	j = F
	goto K
R:
	F = -1
	goto S
r:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cf
	Fn1714(m, b+960, b+448, b+432)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto f
L:
	if k&4398046511104 != 0 {
		G = b + 3088
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto e
Q:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cp
	Fn1714(m, b+3088, b+512, b+496)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cr
	goto f
s:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = f
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4080)))
	if bx != 7 {
		goto T
	}
	dK = *(*float64)(unsafe.Add(a, uint32(c)+4072))
	if base.I32_trunc_sat_f64_u(dK) == 0 {
		goto U
	}
T:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c4
	Fn796(m, b+3088, l1, b+272, b+256, b+240)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = f
	bz = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+4080)) = uint8(bz)
	*(*int64)(unsafe.Add(a, uint32(c)+4072)) = 0
	bA = 0
	R = *(*int32)(unsafe.Add(a, _consts[11]))
	if R == bA {
		goto v
	}
	if uint32(l1) < uint32(R) {
		goto V
	}
	bB = *(*int32)(unsafe.Add(a, _consts[13]))
	S = int32(uint32(l1) >> 5)
	T = bB + S&134217472 + S&224
	c5 = *(*int64)(unsafe.Add(a, uint32(T)))
	c6 = *(*int64)(unsafe.Add(a, uint32(T)+16))
	if c5&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(c6^-1) == 0 {
		goto v
	}
V:
	bC = *(*int32)(unsafe.Add(a, _consts[12]))
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(bC+int32(uint32(l1)>>9)))) = uint8(bD)
v:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = f
	bE = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = uint8(bE)
	*(*int64)(unsafe.Add(a, uint32(c)+4088)) = 0
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c8
	Fn2643(m, b+3088, b+224, 87824, 1191752)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = C
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ar
	as = C & 4294967295
	if as != 7 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 2
	dL = *(*float64)(unsafe.Add(a, uint32(b)+928))
	U = base.I32_trunc_sat_f64_u(dL)
	if U != 0 {
		goto X
	}
	aP = float64(0)
Y:
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = aP
	if U != 0 {
		goto w
	}
Z:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if bH == 0 {
		goto aa
	}
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = av
	aw = 7
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aw
	dd = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aw
	Fn1562(m, b+3088, b+176, 4488, b+160, 1191896, 1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dg
	g = base.F64_add(g, float64(1))
	goto D
x:
	bw = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = uint8(bw)
	*(*float64)(unsafe.Add(a, uint32(c)+4088)) = aO
	goto s
y:
	aO = float64(0)
	goto x
u:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = f
	cT = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cU
	Fn2643(m, b+3088, b+352, 87856, 1145240)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cW
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(c)+4072)) = dJ
	aq = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(c)+4080)) = uint8(aq)
	if uint32(base.I32_wrap_i64(aq)) < 3 {
		goto h
	}
	bs = 0
	O = *(*int32)(unsafe.Add(a, _consts[11]))
	if O == bs {
		goto h
	}
	if uint32(l1) < uint32(O) {
		goto ab
	}
	bt = *(*int32)(unsafe.Add(a, _consts[13]))
	P = int32(uint32(l1) >> 5)
	Q = bt + P&134217472 + P&224
	cX = *(*int64)(unsafe.Add(a, uint32(Q)))
	cY = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	if cX&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(cY^-1) == 0 {
		goto h
	}
ab:
	bu = *(*int32)(unsafe.Add(a, _consts[12]))
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(bu+int32(uint32(l1)>>9)))) = uint8(bv)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = f
	goto y
t:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cK
	Fn2643(m, b+3088, b+336, 68448, 1145096)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cM
	if 33030144 <= uint32(b+3088) {
		goto z
	}
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bj-(b+3088)) < 131073 {
		goto z
	}
	Fn935(m, b+3088)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
z:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cO
	bl = Fn2624(m, b+320, 88264, 4)
	a = m.M
	if bl == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = f
	cP = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cQ
	Fn2643(m, b+3088, b+304, 87856, 1145168)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	dI = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*uint8)(unsafe.Add(a, uint32(c)+4080)) = uint8(ap)
	*(*float64)(unsafe.Add(a, uint32(c)+4072)) = dI
	if uint32(base.I32_wrap_i64(ap)) < 3 {
		goto i
	}
	bn = 0
	K = *(*int32)(unsafe.Add(a, _consts[11]))
	if K == bn {
		goto i
	}
	if uint32(l1) < uint32(K) {
		goto ac
	}
	bo = *(*int32)(unsafe.Add(a, _consts[13]))
	L = int32(uint32(l1) >> 5)
	N = bo + L&134217472 + L&224
	cR = *(*int64)(unsafe.Add(a, uint32(N)))
	cS = *(*int64)(unsafe.Add(a, uint32(N)+16))
	if cR&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(cS^-1) == 0 {
		goto i
	}
ac:
	bp = *(*int32)(unsafe.Add(a, _consts[12]))
	bq = 1
	*(*uint8)(unsafe.Add(a, uint32(bp+int32(uint32(l1)>>9)))) = uint8(bq)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = f
	goto y
b:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = f
	cF = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cG
	Fn2643(m, b+3088, b+384, 87856, 1145312)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = am
	Fn2643(m, b+3088, b+368, 72688, 1145384)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*uint8)(unsafe.Add(a, uint32(c)+4080)) = uint8(ao)
	*(*float64)(unsafe.Add(a, uint32(c)+4072)) = dH
	if uint32(base.I32_wrap_i64(ao)) < 3 {
		goto j
	}
	be = 0
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	if H == be {
		goto j
	}
	if uint32(l1) < uint32(H) {
		goto ad
	}
	bf = *(*int32)(unsafe.Add(a, _consts[13]))
	I = int32(uint32(l1) >> 5)
	J = bf + I&134217472 + I&224
	cH = *(*int64)(unsafe.Add(a, uint32(J)))
	cI = *(*int64)(unsafe.Add(a, uint32(J)+16))
	if cH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(cI^-1) == 0 {
		goto j
	}
ad:
	bg = *(*int32)(unsafe.Add(a, _consts[12]))
	bh = 1
	*(*uint8)(unsafe.Add(a, uint32(bg+int32(uint32(l1)>>9)))) = uint8(bh)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = f
	aO = float64(1)
	goto x
P:
	t = base.I32_trunc_sat_f64_u(p)
	bb = base.B2i32(base.I32_wrap_i64(l) != 1)
	if base.I32_wrap_i64(l) != 1 {
		goto ae
	}
	if t == 27 {
		goto t
	}
ae:
	if base.I32_wrap_i64(l) != 1 {
		goto af
	}
	if t == 5 {
		goto u
	}
af:
	if base.I32_wrap_i64(l) != 1 {
		goto ag
	}
	if t == 3 {
		goto b
	}
ag:
	if base.I32_wrap_i64(l) != 1 {
		goto g
	}
	if t != 4 {
		goto g
	}
	goto b
aa:
	Fn2532(m, 42, 67560)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn2532(m, 42, 67560)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	V = 72
	W = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[7]))))
	z = W * 12
	u = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8])))
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	if uint32(bJ) <= uint32(u) {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8]))) = u + X
	bK = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(bK+int32(uint32(u)>>4)))) = uint8(V)
	o = u
aj:
	v = q + o
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o + 16
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	ax = 4639833516098453504
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ax
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	Y = b + 144
	h = *(*float64)(unsafe.Add(a, uint32(Y)))
	az = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	aA = az + -1
	if 3 < uint64(aA) {
		goto k
	}
	switch base.I32_wrap_i64(aA) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ak
	}
	aB = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aB) {
		goto al
	}
	aC = aB
am:
	w = aC
A:
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = bP + o
	*(*int32)(unsafe.Add(a, uint32(ac))) = 1
	if w == 0 {
		goto an
	}
	aE = w
ao:
	*(*int64)(unsafe.Add(a, uint32(ac+bO)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = i
	aF = 4639833516098453504
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aF
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(o)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	dh = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dh
	Fn798(m, b+3088, b+128, b+112, b+96, b+80)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aJ
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	Fn1015(m, b+784, b+64, b+48, b+32, b+16)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = dj
	Fn2530(m, b)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = at
	au = 7
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = au
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = au
	Fn1562(m, b+3088, b+208, 4488, b+192, 1191824, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dc
	goto Z
W:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = 4607182418800017408
	if as == 0 {
		goto ah
	}
	goto w
X:
	aP = float64(1)
	goto Y
ai:
	bL = Fn2534(m, X, V)
	a = m.M
	o = bL
	goto aj
k:
	w = az<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto A
ak:
	if base.F64_ge(h, float64(0)) == 0 {
		goto ap
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto k
	}
ap:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto B
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto B
	}
	ab = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
aq:
	w = base.I64_extend_i32_u(ab) | -2212217395085312
	goto A
al:
	aC = 9221120237041090560
	goto am
B:
	bM = 0
	Z = Fn2512(m, bM, 4)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, _consts[1]))
	A = Z + bN
	aD = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(A))) = base.F64_lt(h, float64(0))
	if uint64(aD) < 4294967296 {
		goto ar
	}
	aa = 2
as:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aa
	ab = Z
	goto aq
ar:
	aa = 1
	goto as
an:
	aE = -2243003720663040
	goto ao
H:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		ae = 0
		goto at
	}
	aQ = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), aQ)), n)
	if base.F64_lt(E, float64(0)) != 0 {
		goto au
	}
	aR = E
av:
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aR))
at:
	af = ae
	goto I
au:
	aR = base.F64_add(E, aQ)
	goto av
}
func Fn811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bF, b, ai, aj, bG, bH, bI, ak, al, bJ, bK, am, U, V, x, an int32
	var bL, bM, ao, bN, ap, bO, aq, ar, as, bP, W, bQ, at, bR, y, q int32
	var bS, g, au, av, bT, G, z, r, bU, h, aw, ax, bV, H, A, s int32
	var bW, i, ay, az, bX, I, bY, B, t, bZ, j, aA, aB, b0, J, b1 int32
	var K, C, X, b2, e, aC, b3, aD, Y, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, D, u, ce, k, aE, aF, cf, L, cg, ch, E, v, ci int32
	var l, aG, aH, cj, N, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var aI, cv, aJ, aK, Z, O, cw, cx, cy, cz, P, cA, cB, Q, aL, aM int32
	var aN, cC, cD, R, cE, aO, cF, aa, aP, aQ, cG, cH, cI, cJ, cK, cL int32
	var aR, cM, cN, cO, cP, cQ, cR, w, cS, cT, d, aS, ab, cU, cV, cW int32
	var aT, cX, cY, cZ, c0, c1, c2, c3, c4, aU, aV, ac, aW, aX, c5, ad int32
	var c6, c7, c8 int32
	var c, c9, da, aY, db, dc, F, ae, aZ, dd, de, a0, df, dg, dh, di int64
	var dj, af, a1, dk, dl, a2, dm, dn, do, dp, dq, ag, a3, dr, ds, a4 int64
	var dt, du, dv, dw, dx, dy, dz, a5, a6, dA, dB, a7, dC, dD, dE, dF int64
	var dG, a8, dH, a9, o, ba, bb, bc, bd, dI, dJ, dK, dL, dM, dN, be int64
	var bf, dO, dP, dQ, dR, bg, bh, bi, bj, bk, dS, dT, dU, dV, dW, dX int64
	var dY, dZ, d0, d1, d2, d3, d4, bl, d5, d6, d7, d8, d9, ea, eb, ec int64
	var ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es int64
	var et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, bm, bn, bo, bp, bq int64
	var ah, br, bs, eE, eF, eG, eH, eI, eJ, eK, f, bt, eL, eM, eN, eO int64
	var eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4 int64
	var e5, e6, e7, e8, bu, p, bv, bw, e9, fa, fb, fc, fd, bx, by, fe int64
	var ff, S, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, bz int64
	var bA, T, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG float64
	var fH, fI, bB, fJ, fK, fL, bC, bD, fM, fN, fO, fP, fQ, fR, fS, fT float64
	var n, fU, bE, fV, fW, fX float64
	_, _, _, _, _, _ = bI, bK, bL, bR, cs, c7
	bF = m.G0
	b = bF - 3664
	m.G0 = b
	ai = -1
	aj = 0
E:
	if ai == 1 {
		as = aj
		goto q
	}
	if 33030144 <= uint32(b+1616) {
		goto r
	}
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bG-(b+1616)) < 131073 {
		goto r
	}
	Fn935(m, b+1616)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
r:
	c = 0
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
	bI = 0
	ak = *(*int32)(unsafe.Add(a, _consts[29]))
	al = ak + 1
	*(*int32)(unsafe.Add(a, _consts[29])) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c
	bJ = *(*int32)(unsafe.Add(a, _consts[30]))
	if ak < bJ {
		ap = al
		goto s
	}
	bK = 0
	am = *(*int32)(unsafe.Add(a, _consts[29]))
	U = *(*int32)(unsafe.Add(a, _consts[30]))
	if am <= U {
		an = U
		goto F
	}
	V = U
G:
	if V != 0 {
		goto H
	}
	x = 8
I:
	if x < am {
		V = x
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = x
	an = x
F:
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[31]))
	ao = Fn931(m, bM, an*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[31])) = ao
	if ao != 0 {
		goto J
	}
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bz
	*(*int64)(unsafe.Add(a, uint32(l0))) = bz
	m.G0 = b + 3664
	return
K:
	c7 = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = c8 + -1
	goto t
f:
	goto K
a:
	c4 = int32(m.ExcTag)
	fs = int64(m.ExcVals[0])
	m.ExcPending = 0
	if c4 == 0 {
		goto L
	}
	m.ExcPending = 1
M:
	return
q:
	if as != 0 {
		goto N
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = da
	Fn2643(m, b+1408, b+928, 68440, 1233512)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aY
	bA = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = bA
	W = base.I32_wrap_i64(aY)
	if W != 7 {
		goto O
	}
	if base.I32_trunc_sat_f64_u(bA) == 0 {
		goto f
	}
O:
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dc
	Fn2643(m, b+1392, b+912, 87784, 1233584)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = F
	T = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = T
	if F != 1 {
		goto P
	}
	if base.F64_eq(T, float64(26)) != 0 {
		goto c
	}
	if base.F64_ne(T, float64(27)) != 0 {
		goto g
	}
c:
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e4
	Fn2643(m, b+1552, b+144, 87856, 1233656)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
h:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = e6
	switch W {
	case 0:
		goto Q
	case 1, 2, 3, 4, 5:
		goto i
	case 6:
		goto R
	default:
	}
	if W != 33 {
		goto i
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e8
	w = b + 1080
	cS = 0
	cT = m.G0
	d = cT - 48
	m.G0 = d
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	fW = *(*float64)(unsafe.Add(a, uint32(b+128)))
	ab = aS + base.I32_trunc_sat_f64_u(fW)
	cU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cU == cS {
		goto S
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if cV != 0 {
		goto T
	}
S:
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bu
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bu
d:
	bw = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bw
	e9 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e9
	aT = base.I32_wrap_i64(bw)
	if aT == 33 {
		goto U
	}
	if aT != 6 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(w))) = 4665034322607079424
u:
	m.G0 = d + 48
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fd
	cX = Fn2624(m, b+112, 7560, 8)
	a = m.M
	if cX == 0 {
		goto i
	}
R:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = by
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ff
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fh
	Fn1713(m, b+1064, b+96, b+80, b+64)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fj
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+1512))
	if cZ != 0 {
		goto W
	}
	Fn2532(m, 42, 67560)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto b
s:
	bO = *(*int32)(unsafe.Add(a, _consts[31]))
	aq = bO + ap*164 + -164
	ar = b + 996
	if ar == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	as = 0
	goto q
J:
	bN = *(*int32)(unsafe.Add(a, _consts[29]))
	ap = bN
	goto s
H:
	x = V << 1
	goto I
X:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e0
	Fn2643(m, b+1096, b+176, 87856, 1236680)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = e2
	goto h
w:
	aI = b + 1472
	cv = 2
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[7]))))
	Z = aJ * 12
	O = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[8])))
	cw = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[9])))
	if uint32(cw) <= uint32(O) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[8]))) = O + aK
	cx = *(*int32)(unsafe.Add(a, _consts[10]))
	cy = 7
	*(*uint8)(unsafe.Add(a, uint32(cx+int32(uint32(O)>>4)))) = uint8(cy)
	P = O
Z:
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aI))) = base.F64_convert_i32_u(P)
	cA = 0
	cB = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = cB + P
	*(*uint16)(unsafe.Add(a, uint32(Q)+2)) = uint16(cv)
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(cA)
	*(*int64)(unsafe.Add(a, uint32(Q)+4)) = 65536
	aL = P + 16
	aM = 2147483647
	if uint32(aL) < uint32(aM) {
		goto aa
	}
	aN = aM
ab:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aN
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ex
	Fn2643(m, b+1440, b+480, 328, 1235528)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eB
	Fn1179(m, b+1232, b+464, b+448)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eD
	R = b + 432
	bm = *(*int64)(unsafe.Add(a, uint32(R)+8))
	bn = bm + -1
	if 3 < uint64(bn) {
		goto x
	}
	switch base.I32_wrap_i64(bn) {
	default:
	case 1, 2:
		goto x
	case 3:
		goto ac
	}
	bo = *(*int64)(unsafe.Add(a, uint32(R)))
	if 18444492273895866367 < uint64(bo) {
		goto ad
	}
	bp = bo
ae:
	ah = bp
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ah
	br = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bs
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = br
	Fn1749(m, b+1456, b+416, b+400, b+384, 1, b+1224)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eH
	Fn2643(m, b+1504, b+368, 87840, 1236248)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 37
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eJ
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = bB
	eK = int64(*(*uint8)(unsafe.Add(a, uint32(K)+3584)))
	fV = *(*float64)(unsafe.Add(a, uint32(K)+3576))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eK
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[32]))
	cK = Fn2512(m, cI, 6)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, _consts[1]))
	aR = cK + cL
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cJ + 136
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = f
	bt = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = f
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	Fn800(m, b+1128, b+352, l1, b+336, b+320, b+304, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cN != 0 {
		goto af
	}
	Fn2532(m, 42, 67560)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto b
N:
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = ct + -1
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	et = *(*int64)(unsafe.Add(a, uint32(l3)))
	eu = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = es
	ev = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ev
	Fn731(m, b+1000, l1, b+976, b+960, b+944)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto t
g:
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ae
	aZ = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aZ
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ae
	y = b + 896
	q = b + 880
	bS = m.G0
	g = bS - 32
	m.G0 = g
	a0 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if a0 != ae {
		goto ag
	}
	df = *(*int64)(unsafe.Add(a, uint32(q)+8))
	ft = *(*float64)(unsafe.Add(a, uint32(y)))
	fu = *(*float64)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(df == 1) & base.F64_eq(ft, fu)
j:
	m.G0 = g + 32
	if G != 0 {
		goto c
	}
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = af
	a1 = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = a1
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = af
	z = b + 864
	r = b + 848
	bU = m.G0
	h = bU - 32
	m.G0 = h
	a2 = *(*int64)(unsafe.Add(a, uint32(z)+8))
	if a2 != af {
		goto ah
	}
	dm = *(*int64)(unsafe.Add(a, uint32(r)+8))
	fx = *(*float64)(unsafe.Add(a, uint32(z)))
	fy = *(*float64)(unsafe.Add(a, uint32(r)))
	H = base.B2i32(dm == 1) & base.F64_eq(fx, fy)
k:
	m.G0 = h + 32
	if H != 0 {
		goto ai
	}
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ag
	a3 = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = a3
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ag
	A = b + 592
	s = b + 576
	bW = m.G0
	i = bW - 32
	m.G0 = i
	a4 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if a4 != ag {
		goto aj
	}
	dt = *(*int64)(unsafe.Add(a, uint32(s)+8))
	fB = *(*float64)(unsafe.Add(a, uint32(A)))
	fC = *(*float64)(unsafe.Add(a, uint32(s)))
	I = base.B2i32(dt == 1) & base.F64_eq(fB, fC)
l:
	m.G0 = i + 32
	if I == 0 {
		goto ak
	}
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dz
	Fn2643(m, b+1552, b+560, 87856, 1235240)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	a5 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a5
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a6
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dB
	B = b + 544
	t = b + 528
	bZ = m.G0
	j = bZ - 32
	m.G0 = j
	a7 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if a7 != 1 {
		goto al
	}
	dC = *(*int64)(unsafe.Add(a, uint32(t)+8))
	fF = *(*float64)(unsafe.Add(a, uint32(B)))
	fG = *(*float64)(unsafe.Add(a, uint32(t)))
	J = base.B2i32(dC == 1) & base.F64_eq(fF, fG)
m:
	m.G0 = j + 32
	if J == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 37
	bB = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = bB
	b1 = *(*int32)(unsafe.Add(a, _consts[1]))
	K = b1 + l1
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(K)+3568)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = a8
	fJ = *(*float64)(unsafe.Add(a, uint32(K)+3560))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a8
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dH
	C = b + 1248
	X = b + 512
	b2 = m.G0
	e = b2 - 48
	m.G0 = e
	aC = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if aC == 6 {
		goto am
	}
	if aC != 33 {
		goto an
	}
	b3 = 0
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	fK = *(*float64)(unsafe.Add(a, uint32(X)))
	Y = aD + base.I32_trunc_sat_f64_u(fK)
	b4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b4 == b3 {
		goto ao
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if b5 != 0 {
		goto ap
	}
ao:
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = a9
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = a9
e:
	bb = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bc
	*(*int64)(unsafe.Add(a, uint32(e))) = bc
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bb
	Fn1252(m, C, e)
	a = m.M
z:
	m.G0 = e + 48
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if 1 < uint64(bd+-1) {
		goto aq
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) != 1 {
		goto n
	}
	goto w
P:
	at = base.I32_trunc_sat_f64_u(T)
	bR = base.B2i32(base.I32_wrap_i64(F) != 1)
	if base.I32_wrap_i64(F) != 1 {
		goto ar
	}
	if at == 26 {
		goto c
	}
ar:
	if base.I32_wrap_i64(F) != 1 {
		goto g
	}
	if at == 27 {
		goto c
	}
	goto g
ag:
	au = *(*int32)(unsafe.Add(a, uint32(q)+8))
	av = base.I32_wrap_i64(a0)
	if av&-129 != 67 {
		goto as
	}
	if au&-129 == 67 {
		dg = *(*int64)(unsafe.Add(a, uint32(y)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = dg
		dh = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = dh
		di = *(*int64)(unsafe.Add(a, uint32(q)))
		*(*int64)(unsafe.Add(a, uint32(g))) = di
		dj = *(*int64)(unsafe.Add(a, uint32(q)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = dj
		bT = Fn2625(m, g+16, g)
		a = m.M
		G = bT
		goto j
	}
as:
	if av != au {
		G = 0
		goto j
	}
	fv = *(*float64)(unsafe.Add(a, uint32(y)))
	fw = *(*float64)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(base.I32_trunc_sat_f64_u(fv) == base.I32_trunc_sat_f64_u(fw))
	goto j
ah:
	aw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ax = base.I32_wrap_i64(a2)
	if ax&-129 != 67 {
		goto at
	}
	if aw&-129 == 67 {
		dn = *(*int64)(unsafe.Add(a, uint32(z)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = dn
		do = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = do
		dp = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(h))) = dp
		dq = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = dq
		bV = Fn2625(m, h+16, h)
		a = m.M
		H = bV
		goto k
	}
at:
	if ax != aw {
		H = 0
		goto k
	}
	fz = *(*float64)(unsafe.Add(a, uint32(z)))
	fA = *(*float64)(unsafe.Add(a, uint32(r)))
	H = base.B2i32(base.I32_trunc_sat_f64_u(fz) == base.I32_trunc_sat_f64_u(fA))
	goto k
ak:
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ep
	Fn2643(m, b+1552, b+160, 87856, 1236752)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto h
n:
	Fn2532(m, 42, 68104)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto b
aq:
	if bd == 0 {
		goto n
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = en
	cp = Fn2518(m, b+496)
	a = m.M
	if cp != 0 {
		goto w
	}
	goto n
ai:
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dJ
	Fn2643(m, b+1552, b+832, 87856, 1233728)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dN
	Fn2643(m, b+1328, b+816, 87976, 1234304)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bf
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dP
	Fn807(m, b+1520, l1, b+800, b+784)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dR
	Fn2643(m, b+1312, b+768, 68440, 1234376)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bh
	bi = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bi
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bg
	D = b + 752
	u = b + 736
	ce = m.G0
	k = ce - 32
	m.G0 = k
	bk = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if bk != 1 {
		goto au
	}
	dS = *(*int64)(unsafe.Add(a, uint32(u)+8))
	fM = *(*float64)(unsafe.Add(a, uint32(D)))
	fN = *(*float64)(unsafe.Add(a, uint32(u)))
	L = base.B2i32(dS == 1) & base.F64_eq(fM, fN)
o:
	m.G0 = k + 32
	if L != 0 {
		goto av
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dY
	Fn2643(m, b+1504, b+720, 68440, 1234448)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d0
	Fn2643(m, b+1488, b+704, 320, 1234520)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d4
	E = b + 688
	v = b + 672
	ci = m.G0
	l = ci - 32
	m.G0 = l
	bl = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if bl != 1 {
		goto aw
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	fQ = *(*float64)(unsafe.Add(a, uint32(E)))
	fR = *(*float64)(unsafe.Add(a, uint32(v)))
	N = base.B2i32(d5 == 1) & base.F64_eq(fQ, fR)
p:
	m.G0 = l + 32
	if N != 0 {
		goto A
	}
av:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ed
	Fn812(m, b+1488, l1, b+656)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+1512))
	if cl != 0 {
		goto ax
	}
	Fn2532(m, 42, 67560)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto b
aj:
	ay = *(*int32)(unsafe.Add(a, uint32(s)+8))
	az = base.I32_wrap_i64(a4)
	if az&-129 != 67 {
		goto ay
	}
	if ay&-129 == 67 {
		du = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = du
		dv = *(*int64)(unsafe.Add(a, uint32(A)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = dv
		dw = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(i))) = dw
		dx = *(*int64)(unsafe.Add(a, uint32(s)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = dx
		bX = Fn2625(m, i+16, i)
		a = m.M
		I = bX
		goto l
	}
ay:
	if az != ay {
		I = 0
		goto l
	}
	fD = *(*float64)(unsafe.Add(a, uint32(A)))
	fE = *(*float64)(unsafe.Add(a, uint32(s)))
	I = base.B2i32(base.I32_trunc_sat_f64_u(fD) == base.I32_trunc_sat_f64_u(fE))
	goto l
al:
	aA = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aB = base.I32_wrap_i64(a7)
	if aB&-129 != 67 {
		goto az
	}
	if aA&-129 == 67 {
		dD = *(*int64)(unsafe.Add(a, uint32(B)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = dD
		dE = *(*int64)(unsafe.Add(a, uint32(B)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = dE
		dF = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(j))) = dF
		dG = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = dG
		b0 = Fn2625(m, j+16, j)
		a = m.M
		J = b0
		goto m
	}
az:
	if aB != aA {
		J = 0
		goto m
	}
	fH = *(*float64)(unsafe.Add(a, uint32(B)))
	fI = *(*float64)(unsafe.Add(a, uint32(t)))
	J = base.B2i32(base.I32_trunc_sat_f64_u(fH) == base.I32_trunc_sat_f64_u(fI))
	goto m
am:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	b7 = *(*int32)(unsafe.Add(a, _consts[1]))
	fL = *(*float64)(unsafe.Add(a, uint32(X)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+base.I32_trunc_sat_f64_u(fL))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+uint32(_consts[15]))))
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_convert_i32_u(int32(uint32(b9)>>4) & 1)
	goto z
an:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(C))) = 0
	goto z
ap:
	b6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	o = *(*int64)(unsafe.Add(a, uint32(aD+b6)))
	if o == 0 {
		ba = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = ba
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = ba
		goto e
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = o
		goto e
	}
	if o&4398046511104 != 0 {
		Fn2513(m, e+32, o)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto e
au:
	aE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aF = base.I32_wrap_i64(bk)
	if aF&-129 != 67 {
		goto aA
	}
	if aE&-129 == 67 {
		dT = *(*int64)(unsafe.Add(a, uint32(D)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = dT
		dU = *(*int64)(unsafe.Add(a, uint32(D)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = dU
		dV = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(k))) = dV
		dW = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = dW
		cf = Fn2625(m, k+16, k)
		a = m.M
		L = cf
		goto o
	}
aA:
	if aF != aE {
		L = 0
		goto o
	}
	fO = *(*float64)(unsafe.Add(a, uint32(D)))
	fP = *(*float64)(unsafe.Add(a, uint32(u)))
	L = base.B2i32(base.I32_trunc_sat_f64_u(fO) == base.I32_trunc_sat_f64_u(fP))
	goto o
A:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ej
	Fn2643(m, b+1280, b+608, 68440, 1235168)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = el
	goto h
aw:
	aG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aH = base.I32_wrap_i64(bl)
	if aH&-129 != 67 {
		goto aB
	}
	if aG&-129 == 67 {
		d6 = *(*int64)(unsafe.Add(a, uint32(E)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = d6
		d7 = *(*int64)(unsafe.Add(a, uint32(E)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = d7
		d8 = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(l))) = d8
		d9 = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = d9
		cj = Fn2625(m, l+16, l)
		a = m.M
		N = cj
		goto p
	}
aB:
	if aH != aG {
		N = 0
		goto p
	}
	fS = *(*float64)(unsafe.Add(a, uint32(E)))
	fT = *(*float64)(unsafe.Add(a, uint32(v)))
	N = base.B2i32(base.I32_trunc_sat_f64_u(fS) == base.I32_trunc_sat_f64_u(fT))
	goto p
ax:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eh
	Fn1562(m, b+1472, b+640, 68440, b+624, 1235096, 1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto A
Y:
	cz = Fn2534(m, aK, 7)
	a = m.M
	P = cz
	goto Z
aa:
	aN = aL
	goto ab
B:
	ah = bm<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bE)) | -2251799813685248
	goto y
x:
	fU = *(*float64)(unsafe.Add(a, uint32(R)))
	bE = fU
	goto B
ac:
	n = *(*float64)(unsafe.Add(a, uint32(R)))
	if base.F64_ge(n, float64(0)) == 0 {
		goto aC
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		bE = n
		goto B
	}
aC:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto C
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto C
	}
	aQ = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
aD:
	ah = base.I64_extend_i32_u(aQ) | -2212217395085312
	goto y
ad:
	bp = 9221120237041090560
	goto ae
C:
	cE = 0
	aO = Fn2512(m, cE, 4)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = aO + cF
	bq = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(aa))) = base.F64_lt(n, float64(0))
	if uint64(bq) < 4294967296 {
		goto aE
	}
	aP = 2
aF:
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aP
	aQ = aO
	goto aD
aE:
	aP = 1
	goto aF
af:
	eT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eW
	Fn1562(m, b+1112, b+208, 87856, b+192, 1236608, 1)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eY
	goto v
i:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b))) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fr
	Fn1562(m, b+1016, b+16, 69792, b, 1236896, 1)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto f
Q:
	Fn2532(m, 42, 67560)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto b
T:
	cW = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	p = *(*int64)(unsafe.Add(a, uint32(aS+cW)))
	if p == 0 {
		bv = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = bv
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = bv
		goto d
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = p
		goto d
	}
	if p&4398046511104 != 0 {
		Fn2513(m, d+32, p)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto d
V:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(w))) = 4665051914793123840
	goto u
U:
	fa = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fb
	Fn1314(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	fX = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fX))
	goto u
W:
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fn
	Fn1562(m, b+1032, b+48, 87888, b+32, 1236824, 1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto f
L:
	aU = int32(fs)
	m.G0 = b
	aV = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = b + 996
	aX = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if aX == 0 {
		goto D
	}
	if aW == 0 {
		goto D
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if c5 == aW {
		goto aG
	}
	ad = 0
aH:
	if ad != 0 {
		goto aI
	}
	Fn21(m, ac, aV)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	ai = ad
	aj = aV
	goto E
D:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	ad = aX
	goto aH
}
func Fn879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	b = aj - 3232
	m.G0 = b
	if 33030144 <= uint32(b+1184) {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ak-(b+1184)) < 131073 {
		goto d
	}
	Fn935(m, b+1184)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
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
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	j = am + l2
	u = *(*float64)(unsafe.Add(a, uint32(j)+3736))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3744)))
	I = base.I64_extend_i32_u(p)
	ab = base.F64_convert_i32_u(l2)
	if p != 7 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(u) == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = u
m:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bc
	Fn2643(m, b+960, b+784, 92552, 1339568)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	cR = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if bd != 1 {
		goto n
	}
	if base.F64_eq(cR, float64(0)) != 0 {
		goto c
	}
n:
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 37
	cS = *(*float64)(unsafe.Add(a, uint32(j)+3736))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = cS
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3744)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = base.I64_extend_i32_u(x)
	be = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bf
	Fn2643(m, b+1168, b+768, 88008, 1339640)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if bg == 1 {
		y = b + 1168
		goto o
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bi
	Fn1032(m, b+960, b+752)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	y = b + 960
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
	Fn2643(m, b+1152, b+736, 87840, 1339712)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(l5))) = bm
	B = *(*int32)(unsafe.Add(a, _consts[32]))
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
	Fn2643(m, b+960, b+720, 87784, 1339784)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = L
	bp = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bp
	if L != 1 {
		goto f
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.F64_ne(cU, float64(22)) != 0 {
		goto f
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = br
	Fn2643(m, b+960, b+704, 87936, 1339856)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if av != 7 {
		s = k
		t = d
		goto g
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+960))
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
	Fn2643(m, b+960, b+688, 87784, 1339928)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if bu != 1 {
		f = d
		goto b
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+960))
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
	Fn1130(m, b+1120, b+656)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
u:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if bB == 1 {
		C = b + 1120
		goto v
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bD
	Fn1032(m, b+960, b+640)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	C = b + 960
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
	Fn2643(m, b+960, b+624, 87976, 1340072)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = q
	Fn2643(m, b+960, b+608, 320, 1340144)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = l
	N = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = N
	if l == 0 {
		f = d
		goto b
	}
	if l != 7 {
		goto y
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if base.I32_trunc_sat_f64_u(cX) == 0 {
		f = d
		goto b
	}
y:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bH
	aC = Fn2624(m, b+592, 98520, 4)
	a = m.M
	if aC != 0 {
		f = d
		goto b
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bL
	Fn1711(m, b+1072, b+576, b+560)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	O = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1080)))
	aE = base.B2i32(O != 0)
	if O != 0 {
		goto z
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if base.I32_trunc_sat_f64_u(cY) == 0 {
		f = d
		goto b
	}
z:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bN
	Fn2643(m, b+960, b+544, 30496, 1340216)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = P
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bP
	Fn2643(m, b+1024, b+528, 107552, 1340288)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bT
	Fn872(m, b+1056, l2, b+512, b+496)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bV
	F = Fn2624(m, b+480, 98440, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 2
	if F != 0 {
		goto A
	}
	ag = float64(1)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = ag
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
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = n
	Fn875(m, b+944, l2, b+464, b+448, b+432, b+416, b+400)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(T+-1) {
		goto C
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+944))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto i
	}
j:
	ck = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cl
	Fn2643(m, b+960, b+240, 87840, 1340648)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cn
	if base.I32_wrap_i64(d) == 6 {
		W = d
		goto D
	}
	aT = 0
	aU = Fn2512(m, aT, 6)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	G = aU + aV
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(G))) = B + 580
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
	co = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	Fn876(m, b+1040, b+224, l2, b+208, b+192, b+176, b+160)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	o = W
h:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cv
	Fn1732(m, b+960, b+144, b+128)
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
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cF
	Fn2643(m, b+960, b+80, 92552, 1340720)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cH
k:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if cI != 1 {
		f = o
		goto b
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.F64_eq(cZ, float64(0)) != 0 {
		goto c
	}
	f = o
b:
	if k != 6 {
		a1 = 0
		a2 = Fn2512(m, a1, 6)
		a = m.M
		a3 = *(*int32)(unsafe.Add(a, _consts[1]))
		H = a2 + a3
		*(*int32)(unsafe.Add(a, uint32(H)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(H))) = B + 583
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	cL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cM
	Fn879(m, b+960, b+64, l2, b+48, b+32, b+16)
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
	Fn2643(m, b+960, b, 87808, 1340792)
	a = m.M
	a5 = m.ExcPending
	if a5 == 0 {
		Y = *(*int64)(unsafe.Add(a, uint32(b)+968))
		*(*int64)(unsafe.Add(a, uint32(b)+1160)) = Y
		Z = *(*int64)(unsafe.Add(a, uint32(b)+960))
		*(*int64)(unsafe.Add(a, uint32(b)+1152)) = Z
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
	m.G0 = b + 3232
	return
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 37
	switch p + -11 {
	case 0:
	case 1:
		goto I
	default:
		goto m
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ba
	Fn1580(m, b+960, b+816)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto e
I:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a8
	Fn1429(m, b+960, b+800)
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
	Fn2643(m, b+960, b+672, 32800, 1340000)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bA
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
	Fn2643(m, b+960, b+368, 87856, 1340360)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = U
	if aE == 0 {
		goto P
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b9
	Fn1562(m, b+960, b+352, 88296, b+336, 1340432, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+1064))
	if aM == 0 {
		goto Q
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cd
	Fn1562(m, b+960, b+320, 88296, b+304, 1340504, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cf
	Fn2643(m, b+1008, b+288, 107912, 1340576)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cj
	Fn813(m, b+1040, l2, b+272, b+256)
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
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b3
	aJ = Fn2518(m, b+384)
	a = m.M
	if aJ == 0 {
		goto j
	}
	goto i
Q:
	Fn2532(m, 42, 67560)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn2532(m, 42, 67560)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cB
	Fn1580(m, b+960, b+112)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cD
	goto k
F:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cx
	Fn1429(m, b+960, b+96)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cz
	goto k
G:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto H
}
func Fn880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	b = af - 3392
	m.G0 = b
	if 33030144 <= uint32(b+1344) {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ag-(b+1344)) < 131073 {
		goto c
	}
	Fn935(m, b+1344)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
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
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c
	bb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bc
	Fn2643(m, b+1104, b+896, 87784, 1335104)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if bd != 1 {
		goto d
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.F64_ne(cI, float64(30)) != 0 {
		goto d
	}
	be = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bf
	Fn2643(m, b+1312, b+880, 87976, 1335176)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bj
	Fn2643(m, b+1104, b+864, 87856, 1335248)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = D
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = C
	Fn807(m, b+1296, l2, b+848, b+832)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 37
	p = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = p
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	i = am + l2
	Y = *(*float64)(unsafe.Add(a, uint32(i)+3736))
	n = int64(*(*uint8)(unsafe.Add(a, uint32(i)+3744)))
	if n != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(Y) == 0 {
		goto i
	}
h:
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = n
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bo
	Fn1711(m, b+1264, b+816, b+800)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
j:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bs
	Fn2643(m, b+1104, b+784, 30496, 1335320)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = F
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	r = base.I32_trunc_sat_f64_u(cJ)
	o = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1288)))
	if o != 0 {
		goto k
	}
	if r == 0 {
		goto l
	}
k:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bu
	Fn2643(m, b+1232, b+768, 107552, 1335392)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
m:
	H = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = I
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = H
	Fn872(m, b+1216, l2, b+736, b+720)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bA
	s = Fn2624(m, b+704, 98440, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 2
	if s != 0 {
		goto n
	}
	Z = float64(1)
o:
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = Z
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
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = k
	Fn875(m, b+1088, l2, b+688, b+672, b+656, b+640, b+624)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(L+-1) {
		goto p
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto f
	}
g:
	cw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cx
	Fn2643(m, b+1248, b+416, 87840, 1339496)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[32]))
	a1 = Fn2512(m, aZ, 6)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, _consts[1]))
	z = a1 + a2
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(z))) = a0 + 580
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
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	Fn876(m, b+1264, b+400, l2, b+384, b+368, b+352, b+336)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = p
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3744)))
	if a4 == 7 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = 4607182418800017408
r:
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[32]))
	a7 = Fn2512(m, a5, 6)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	B = a7 + a8
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(B))) = a6 + 583
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cF
	Fn879(m, b+1104, b+320, l2, b+304, b+288, b+272)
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
	m.G0 = b + 3392
	return
a:
	return
u:
	Fn2532(m, 42, 67560)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn2532(m, 42, 67560)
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
	Fn2643(m, b+1104, b+256, 88008, 1340864)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = Q
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ca
	if Q == 1 {
		t = b + 1312
		goto w
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cc
	Fn1032(m, b+1104, b+240)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	t = b + 1104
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
	Fn2643(m, b+1264, b+224, 87840, 1340936)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = R
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1264))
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
	aH = *(*int32)(unsafe.Add(a, _consts[32]))
	aI = Fn2512(m, aG, 6)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	w = aI + aJ
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(w))) = aH + 584
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cj
	Fn880(m, b+1104, b+208, l2, b+192, b+176, b+160)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cl
	Fn2643(m, b+1104, b+144, 87808, 1341008)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = T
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
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	co = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cp
	Fn880(m, b+1104, b+128, l2, b+112, b+96, b+80)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cr
	Fn2643(m, b+1104, b+64, 87808, 1341008)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = V
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l5))) = V
	goto B
i:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = E
	goto j
l:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bw
	Fn2643(m, b+1232, b+752, 107568, 1335464)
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
	Fn2643(m, b+1104, b+592, 87856, 1338704)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = N
	if au == 0 {
		goto v
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bO
	Fn1562(m, b+1200, b+576, 88296, b+560, 1338776, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+1224))
	if ax == 0 {
		goto u
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bS
	Fn1562(m, b+1104, b+544, 88296, b+528, 1338848, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	cK = *(*float64)(unsafe.Add(a, uint32(i)+3736))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = cK
	P = int64(*(*uint8)(unsafe.Add(a, uint32(i)+3744)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = P
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bV
	Fn1732(m, b+1104, b+512, b+496)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bX
	Fn2643(m, b+1168, b+480, 107912, 1339352)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	l = b + 1168
F:
	b2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b5
	Fn813(m, b+1248, l2, b+448, b+432)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = b7
	goto e
p:
	if L == 0 {
		goto g
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bI
	at = Fn2518(m, b+608)
	a = m.M
	if at == 0 {
		goto g
	}
	goto f
E:
	bY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b1
	Fn2643(m, b+1200, b+464, 107928, 1339424)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	l = b + 1200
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
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(l2)
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	x = aP + l2
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3744)))
	if aQ != 7 {
		goto J
	}
	cN = *(*float64)(unsafe.Add(a, uint32(x)+3736))
	if base.I32_trunc_sat_f64_u(cN) == 0 {
		goto b
	}
J:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[32]))
	aT = Fn2512(m, aR, 6)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	y = aT + aU
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(y))) = aS + 583
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cv
	Fn879(m, b+1104, b+48, l2, b+32, b+16, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 2
	cO = *(*float64)(unsafe.Add(a, uint32(i)+3736))
	A = base.I32_trunc_sat_f64_u(cO)
	if A != 0 {
		goto K
	}
	ae = float64(0)
L:
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = ae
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
func Fn885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn935(m, b+1216)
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
	Fn2643(m, b+960, b+832, 87840, 1352528)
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
	w = *(*int32)(unsafe.Add(a, _consts[32]))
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
	Fn2643(m, b+960, b+816, 87784, 1352600)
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
	Fn2643(m, b+1184, b+800, 87976, 1352672)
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
	Fn2643(m, b+960, b+784, 87856, 1352744)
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
	Fn807(m, b+1152, l2, b+768, b+752)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bw
	Fn2643(m, b+960, b+736, 30496, 1352816)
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
	Fn2643(m, b+1104, b+720, 98528, 1352888)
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
	Fn872(m, b+1136, l2, b+704, b+688)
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
	Fn2643(m, b+960, b+464, 87936, 1353536)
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
	Fn1562(m, b+960, b+448, 87936, b+432, 1353608, 1)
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
	Fn2643(m, b+960, b+416, 87840, 1353680)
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
	*(*uint8)(unsafe.Add(a, uint32(h)+3664)) = uint8(a4)
	*(*int64)(unsafe.Add(a, uint32(h)+3656)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = af
	if l == 6 {
		goto q
	}
	a5 = 0
	E = Fn2512(m, a5, 6)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	F = E + a6
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(F))) = w + 589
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
	Fn480(m, b+960, b+400, l2, b+384, b+368, b+352, b+336, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cz
	if n != 9 {
		goto r
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cB
	Fn1130(m, b+960, b+224)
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
	Fn1032(m, b+960, b+208)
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
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1152))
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
	Fn2643(m, b+960, b, 87808, 1356704)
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
	Fn2532(m, 42, 67560)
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
	Fn2643(m, b+960, b+112, 88008, 1356632)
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
	Fn1032(m, b+960, b+96)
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
		aY = Fn2512(m, aX, 6)
		a = m.M
		aZ = *(*int32)(unsafe.Add(a, _consts[1]))
		D = aY + aZ
		*(*int32)(unsafe.Add(a, uint32(D)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(D))) = w + 590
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
	Fn885(m, b+960, b+80, l2, b+64, b+48, b+32, b+16)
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
	Fn2643(m, b+960, b+656, 88312, 1352960)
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
	aN = Fn2518(m, b+672)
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
	Fn2643(m, b+960, b+528, 68896, 1479680)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = c7
	Y = *(*int64)(unsafe.Add(a, uint32(b)+968))
	c8 = *(*float64)(unsafe.Add(a, uint32(h)+3864))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Y
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(h)+3872)))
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
	Fn1713(m, b+1120, b+512, b+496, b+480)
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
	Fn2643(m, b+1072, b+640, 68896, 1353032)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = T
	c5 = *(*float64)(unsafe.Add(a, uint32(h)+3864))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = c5
	U = int64(*(*uint8)(unsafe.Add(a, uint32(h)+3872)))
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
	Fn1713(m, b+960, b+624, b+608, b+592)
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
	V = int64(*(*uint8)(unsafe.Add(a, uint32(h)+3872)))
	c6 = *(*float64)(unsafe.Add(a, uint32(h)+3864))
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
	Fn1257(m, b+960, b+576, b+560, b+544)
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
	Fn2643(m, b+960, b+240, 32800, 1356488)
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
	bb = Fn2518(m, b+192)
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
	Fn2643(m, b+1056, b+160, 108592, 1356560)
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
	Fn813(m, b+960, l2, b+144, b+128)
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
	bc = Fn2518(m, b+176)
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
func Fn992(m *base.Module) {
	a := m.M
	var gq, b, bs, bt, aI, T, gr, gs, gt, gu, e, gv, bu, gw, bv, gx int32
	var bw, gy, bx, by, aJ, U, gz, gA, gB, gC, V, gD, gE, W, bz, bA int32
	var bB, gF, f, F, gG, gH, v, gI, O, aK, bC, aL, gJ, gK, gL, aM int32
	var aN, aO, gM, gN, bD, bE, gO, bF, d, bG, gP, bH, bI, bJ, gQ, bK int32
	var bL, bM, gR, bN, bO, bP, gS, bQ, bR, bS, gT, bT, bU, bV, gU, bW int32
	var bX, bY, gV, bZ, b0, b1, gW, b2, b3, b4, gX, b5, b6, b7, gY, b8 int32
	var b9, gZ, ca, cb, aP, X, g0, g1, g2, g3, Y, g4, g5, Z, cc, cd int32
	var ce, c, g6, g7, g8, g9, w, ha, P, aQ, cf, aR, hb, hc, hd, aS int32
	var aT, aU, he, hf, cg, ch, hg, hh, hi, hj, x, hk, Q, R, ci, aV int32
	var hl, hm, hn, aW, aX, aY, ho, hp, cj, ck, aa, B, hq, g, cl, aZ int32
	var hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, cm, hE, cn int32
	var co, hF, hG, hH, hI, hJ, cp, cq, a0, ab, hK, hL, hM, hN, G, hO int32
	var cr, hP, cs, hQ, ct, hR, cu, hS, cv, cw, hT, cx, cy, a1, ac, hU int32
	var hV, hW, hX, ad, hY, hZ, ae, cz, cA, cB, C, h0, cC, h1, h2, y int32
	var h3, S, a2, cD, a3, h4, h5, h6, a4, a5, a6, h7, h8, cE, cF, h9 int32
	var ia, ib, ic, id, ie, ig, ih, ii, cG, cH, a7, af, ij, ik, il, im int32
	var z, cI, in, ag, io, cJ, cK, a8, ah, ip, iq, ir, is, H, cL, it int32
	var ai, cM, iu, cN, iv, a9, cO, cP, iw, ix, cQ, cR, iy, cS, iz, ba int32
	var cT, cU, iA, cV, iB, cW, cX, bb, aj, iC, iD, iE, iF, I, cY, iG int32
	var ak, cZ, iH, c0, iI, bc, c1, c2, iJ, iK, c3, c4, iL, c5, iM, bd int32
	var c6, c7, iN, c8, iO, c9, da, be, al, iP, iQ, iR, iS, J, db, iT int32
	var am, dc, iU, dd, iV, bf, de, df, iW, iX, dg, dh, iY, di, iZ, bg int32
	var dj, dk, i0, dl, dm, dn, do, bh, an, i1, i2, i3, i4, K, dp, i5 int32
	var ao, dq, i6, dr, i7, bi, ds, dt, i8, i9, du, dv, ja, dw, jb, bj int32
	var dx, dy, jc, dz, jd, je, jf, jg, jh, ji, dA, dB, dC, bk, ap, jj int32
	var jk, jl, D, aq, dD, jm, dE, jn, bl, dF, dG, jo, jp, dH, dI, jq int32
	var dJ, jr, bm, dK, dL, js, dM, dN, jt, dO, ju, bn, dP, dQ, jv, dR int32
	var jw, dS, dT, dU, bo, ar, jx, jy, jz, L, as, dV, jA, dW, jB, bp int32
	var dX, dY, jC, jD, dZ, d0, jE, d1, jF, bq, d2, d3, jG, d4, jH int32
	var jI, d5, d6, d7, d8, d9, jJ, ea, jK, jL, jM, jN, h, i, j, k float64
	var l, n, o, p, q, r, s, t, u float64
	var at, eb, ec, jO, ed, jP, jQ, jR, jS, jT, ee, ef, jU, eg, jV, jW int64
	var jX, jY, jZ, eh, ei, j0, ej, E, ek, el, em, j1, j2, br, j3, j4 int64
	var j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk int64
	var en, eo, ep, kl, eq, km, kn, ko, kp, kq, kr, ks, kt, ku, N, er int64
	var es, et, eu, ev, kv, kw, kx, ky, ew, ex, ey, ez, kz, kA, eA, eB int64
	var eC, eD, eE, au, eF, eG, eH, eI, eJ, eK, eL, eM, av, eN, eO, kB int64
	var kC, kD, eP, eQ, eR, eS, eT, aw, eU, eV, eW, eX, eY, eZ, e0, e1 int64
	var ax, e2, e3, kE, kF, kG, e4, e5, e6, e7, e8, ay, e9, fa, fb, fc int64
	var fd, fe, ff, fg, az, fh, fi, kH, kI, kJ, fj, fk, fl, fm, fn, aA int64
	var fo, fp, fq, fr, fs, ft, fu, fv, aB, fw, aC, kK, fx, fy, fz, fA int64
	var kL, kM, kN, A, fB, fC, fD, fE, fF, kO, fG, fH, fI, fJ, fK, fL int64
	var fM, fN, fO, fP, aD, fQ, fR, fS, fT, fU, fV, fW, fX, aE, fY, fZ int64
	var f0, f1, f2, f3, f4, f5, aF, f6, f7, kP, kQ, kR, f8, f9, ga, gb int64
	var gc, gd, ge, aG, gf, gg, gh, gi, gj, gk, gl, gm, aH, gn, gp, kS int64
	var kT, kU int64
	_, _, _, _, _, _, _, _, _ = hh, hA, hB, ib, ic, je, jf, jh, ji
	gq = m.G0
	b = gq - 1296
	m.G0 = b
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(bs<<1)+uint32(_consts[7]))))
	aI = bs * 12
	T = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[8])))
	gr = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[9])))
	if uint32(gr) <= uint32(T) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[8]))) = T + bt
	gs = *(*int32)(unsafe.Add(a, _consts[10]))
	gt = 37
	*(*uint8)(unsafe.Add(a, uint32(gs+int32(uint32(T)>>4)))) = uint8(gt)
	e = T
R:
	gv = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(gv+e))) = 0
	bu = 0
	gw = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = gw + e + bu
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bv)+16)) = uint8(bu)
	gx = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(gx+e)+4)) = 1
	bw = b + 1280
	gy = 4
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(bx<<1)+uint32(_consts[7]))))
	aJ = bx * 12
	U = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[8])))
	gz = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[9])))
	if uint32(gz) <= uint32(U) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[8]))) = U + by
	gA = *(*int32)(unsafe.Add(a, _consts[10]))
	gB = 7
	*(*uint8)(unsafe.Add(a, uint32(gA+int32(uint32(U)>>4)))) = uint8(gB)
	V = U
T:
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bw))) = base.F64_convert_i32_u(V)
	gD = 0
	gE = *(*int32)(unsafe.Add(a, _consts[1]))
	W = gE + V
	*(*uint16)(unsafe.Add(a, uint32(W)+2)) = uint16(gy)
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(gD)
	*(*int64)(unsafe.Add(a, uint32(W)+4)) = 65536
	bz = V + 16
	bA = 2147483647
	if uint32(bz) < uint32(bA) {
		goto U
	}
	bB = bA
V:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bB
	gF = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	jI = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	F = f + base.I32_trunc_sat_f64_u(jI)
	at = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = at
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = at
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = at
	*(*int64)(unsafe.Add(a, uint32(F)+48)) = at
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 33686018
	gG = 4
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(gG)
	gH = m.G0
	v = gH - 32
	m.G0 = v
	gI = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[36])))
	aK = Fn2603(m, O, O)
	a = m.M
	bC = O << 3
	if bC == gF {
		goto W
	}
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	gJ = *(*int32)(unsafe.Add(a, uint32(aL+aK)+4))
	base.MemoryCopy(m, aL+gJ, aL+64008, bC)
W:
	if O < 1 {
		goto X
	}
	gK = 0
	gL = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = 64008
	aN = gK
	aO = gL
Y:
	eb = *(*int64)(unsafe.Add(a, uint32(aO+aM)))
	if eb&-8796093022208 != -1618481116086272 {
		bD = aO
		goto Z
	}
	gM = Fn2612(m, base.I32_wrap_i64(eb))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(v)+16)) = base.F64_convert_i32_u(gM)
	ec = 72
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = ec
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ec
	jO = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(v))) = jO
	Fn2609(m, aK, aN, v)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, _consts[1]))
	bD = gN
Z:
	bE = aN + 1
	if O != bE {
		aM = aM + 8
		aN = bE
		aO = bD
		goto Y
	}
X:
	m.G0 = v + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(aK)
	ed = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ed
	jP = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = jR
	Fn1487(m, b+1264, b+736, 1049752, b+720)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	bF = 0
	jS = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, _consts[37])) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, _consts[38])) = jT
	d = *(*int32)(unsafe.Add(a, _consts[39]))
	bG = Fn2512(m, bF, 6)
	a = m.M
	gP = *(*int32)(unsafe.Add(a, _consts[1]))
	bH = bG + gP
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(bH))) = d + 23
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 6
	d5 = base.F64_convert_i32_u(bG)
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = d5
	bI = 0
	bJ = Fn2512(m, bI, 6)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, _consts[1]))
	bK = bJ + gQ
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(bK))) = d + 28
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 6
	d6 = base.F64_convert_i32_u(bJ)
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = d6
	bL = 0
	bM = Fn2512(m, bL, 6)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, _consts[1]))
	bN = bM + gR
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(bN))) = d + 29
	bO = 0
	bP = Fn2512(m, bO, 6)
	a = m.M
	gS = *(*int32)(unsafe.Add(a, _consts[1]))
	bQ = bP + gS
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(bQ))) = d + 30
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 6
	d7 = base.F64_convert_i32_u(bP)
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = d7
	bR = 0
	bS = Fn2512(m, bR, 6)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, _consts[1]))
	bT = bS + gT
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(bT))) = d + 31
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 6
	d8 = base.F64_convert_i32_u(bS)
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = d8
	bU = 0
	bV = Fn2512(m, bU, 6)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, _consts[1]))
	bW = bV + gU
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(bW))) = d + 32
	bX = 0
	bY = Fn2512(m, bX, 6)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, _consts[1]))
	bZ = bY + gV
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(bZ))) = d + 33
	b0 = 0
	b1 = Fn2512(m, b0, 6)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, _consts[1]))
	b2 = b1 + gW
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(b2))) = d + 34
	b3 = 0
	b4 = Fn2512(m, b3, 6)
	a = m.M
	gX = *(*int32)(unsafe.Add(a, _consts[1]))
	b5 = b4 + gX
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(b5))) = d + 36
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 6
	d9 = base.F64_convert_i32_u(b4)
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = d9
	b6 = 0
	b7 = Fn2512(m, b6, 6)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, _consts[1]))
	b8 = b7 + gY
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(b8))) = d + 37
	b9 = b + 1200
	gZ = 16
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(ca<<1)+uint32(_consts[7]))))
	aP = ca * 12
	X = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[8])))
	g0 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[9])))
	if uint32(g0) <= uint32(X) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[8]))) = X + cb
	g1 = *(*int32)(unsafe.Add(a, _consts[10]))
	g2 = 7
	*(*uint8)(unsafe.Add(a, uint32(g1+int32(uint32(X)>>4)))) = uint8(g2)
	Y = X
ab:
	*(*int64)(unsafe.Add(a, uint32(b9)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(b9))) = base.F64_convert_i32_u(Y)
	g4 = 0
	g5 = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = g5 + Y
	*(*uint16)(unsafe.Add(a, uint32(Z)+2)) = uint16(gZ)
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(g4)
	*(*int64)(unsafe.Add(a, uint32(Z)+4)) = 65536
	cc = Y + 16
	cd = 2147483647
	if uint32(cc) < uint32(cd) {
		goto ac
	}
	ce = cd
ad:
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = ce
	jJ = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	c = f + base.I32_trunc_sat_f64_u(jJ)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d6
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = d5
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(bM)
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = d7
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = d8
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_u(bV)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(bY)
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = base.F64_convert_i32_u(b1)
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = d9
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 434041037028460038
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = base.F64_convert_i32_u(b7)
	g6 = 1542
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(g6)
	g7 = 10
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g7)
	g8 = 0
	g9 = m.G0
	w = g9 - 32
	m.G0 = w
	ha = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[41])))
	aQ = Fn2603(m, P, P)
	a = m.M
	cf = P << 3
	if cf == g8 {
		goto ae
	}
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	hb = *(*int32)(unsafe.Add(a, uint32(aR+aQ)+4))
	base.MemoryCopy(m, aR+hb, aR+64616, cf)
ae:
	if P < 1 {
		goto af
	}
	hc = 0
	hd = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = 64616
	aT = hc
	aU = hd
ag:
	ee = *(*int64)(unsafe.Add(a, uint32(aU+aS)))
	if ee&-8796093022208 != -1618481116086272 {
		cg = aU
		goto ah
	}
	he = Fn2612(m, base.I32_wrap_i64(ee))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(w)+16)) = base.F64_convert_i32_u(he)
	ef = 72
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = ef
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = ef
	jU = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(w))) = jU
	Fn2609(m, aQ, aT, w)
	a = m.M
	hf = *(*int32)(unsafe.Add(a, _consts[1]))
	cg = hf
ah:
	ch = aT + 1
	if P != ch {
		aS = aS + 8
		aT = ch
		aU = cg
		goto ag
	}
af:
	m.G0 = w + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(aQ)
	eg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eg
	jV = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = jX
	Fn1487(m, b+1152, b+704, 1049752, b+688)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	hh = 8
	*(*int64)(unsafe.Add(a, _consts[42])) = 6
	hi = 0
	*(*int64)(unsafe.Add(a, _consts[43])) = 4679322476210028544
	jY = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, _consts[44])) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, _consts[45])) = jZ
	hj = m.G0
	x = hj - 32
	m.G0 = x
	hk = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[46])))
	R = Fn2603(m, Q, Q)
	a = m.M
	ci = Q << 3
	if ci == hi {
		goto ai
	}
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	hl = *(*int32)(unsafe.Add(a, uint32(aV+R)+4))
	base.MemoryCopy(m, aV+hl, aV+64792, ci)
ai:
	if Q < 1 {
		goto aj
	}
	hm = 0
	hn = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = 64792
	aX = hm
	aY = hn
ak:
	eh = *(*int64)(unsafe.Add(a, uint32(aY+aW)))
	if eh&-8796093022208 != -1618481116086272 {
		cj = aY
		goto al
	}
	ho = Fn2612(m, base.I32_wrap_i64(eh))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(x)+16)) = base.F64_convert_i32_u(ho)
	ei = 72
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = ei
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = ei
	j0 = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(x))) = j0
	Fn2609(m, R, aX, x)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, _consts[1]))
	cj = hp
al:
	ck = aX + 1
	if Q != ck {
		aW = aW + 8
		aX = ck
		aY = cj
		goto ak
	}
aj:
	m.G0 = x + 32
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 72
	ea = base.F64_convert_i32_u(R)
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = ea
	aa = f + e
	B = 0
am:
	hq = *(*int32)(unsafe.Add(a, uint32(f+R)))
	if hq <= B {
		goto an
	}
	g = b + 1152
	cl = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = cl + R
	hr = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if uint32(hr) <= uint32(B) {
		goto ao
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if uint32(B) < uint32(hs) {
		goto ap
	}
ao:
	ej = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ej
	*(*int64)(unsafe.Add(a, uint32(g))) = ej
b:
	el = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if base.I32_wrap_i64(el) != 0 {
		br = el
		goto aq
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ea
	em = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = em
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j1
	Fn1614(m, b+1152, b+144, B)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	br = j2
aq:
	jK = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, _consts[47])) = br
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = jK
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, _consts[48])) = j3
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = br
	hv = Fn1361(m)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(hv)
	hx = *(*int32)(unsafe.Add(a, _consts[47]))
	if hx != 1 {
		goto ar
	}
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j5
	j6 = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j6
	j7 = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j7
	Fn1152(m, b+1232, b+96, b+80)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
as:
	hA = 0
	ke = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, _consts[49])) = ke
	hB = 8
	kf = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, _consts[50])) = kf
	jL = *(*float64)(unsafe.Add(a, _consts[49]))
	*(*float64)(unsafe.Add(a, uint32(aa)+8)) = jL
	kg = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*uint8)(unsafe.Add(a, uint32(aa)+16)) = uint8(kg)
	hC = *(*int32)(unsafe.Add(a, _consts[50]))
	if uint32(hC) < 3 {
		goto c
	}
	hD = 0
	cm = *(*int32)(unsafe.Add(a, _consts[11]))
	if cm == hD {
		goto c
	}
	if uint32(e) < uint32(cm) {
		goto at
	}
	hE = *(*int32)(unsafe.Add(a, _consts[13]))
	cn = int32(uint32(e) >> 5)
	co = hE + cn&134217472 + cn&224
	kh = *(*int64)(unsafe.Add(a, uint32(co)))
	ki = *(*int64)(unsafe.Add(a, uint32(co)+16))
	if kh&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(ki^-1) == 0 {
		goto c
	}
at:
	hF = *(*int32)(unsafe.Add(a, _consts[12]))
	hG = 1
	*(*uint8)(unsafe.Add(a, uint32(hF+int32(uint32(e)>>9)))) = uint8(hG)
c:
	hH = Fn1361(m)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	kj = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = kj
	kk = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = kk
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(hH)
	jM = *(*float64)(unsafe.Add(a, uint32(aa)+8))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	cp = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(cp<<1)+uint32(_consts[7]))))
	a0 = cp * 12
	ab = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[8])))
	hK = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[9])))
	if uint32(hK) <= uint32(ab) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[8]))) = ab + cq
	hL = *(*int32)(unsafe.Add(a, _consts[10]))
	hM = 37
	*(*uint8)(unsafe.Add(a, uint32(hL+int32(uint32(ab)>>4)))) = uint8(hM)
	G = ab
av:
	hO = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(hO+G))) = e
	cr = 0
	hP = *(*int32)(unsafe.Add(a, _consts[1]))
	cs = hP + G + cr
	*(*int64)(unsafe.Add(a, uint32(cs)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(cs)+16)) = uint8(cr)
	hQ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(hQ+G)+4)) = 1
	ct = f + G
	*(*uint8)(unsafe.Add(a, uint32(ct)+16)) = uint8(hJ)
	*(*float64)(unsafe.Add(a, uint32(ct)+8)) = jM
	hR = 0
	cu = Fn2512(m, hR, 6)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, _consts[1]))
	cv = cu + hS
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(cv))) = d + 40
	cw = b + 1216
	hT = 4
	cx = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(cx<<1)+uint32(_consts[7]))))
	a1 = cx * 12
	ac = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[8])))
	hU = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[9])))
	if uint32(hU) <= uint32(ac) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[8]))) = ac + cy
	hV = *(*int32)(unsafe.Add(a, _consts[10]))
	hW = 7
	*(*uint8)(unsafe.Add(a, uint32(hV+int32(uint32(ac)>>4)))) = uint8(hW)
	ad = ac
ax:
	*(*int64)(unsafe.Add(a, uint32(cw)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cw))) = base.F64_convert_i32_u(ad)
	hY = 0
	hZ = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = hZ + ad
	*(*uint16)(unsafe.Add(a, uint32(ae)+2)) = uint16(hT)
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(hY)
	*(*int64)(unsafe.Add(a, uint32(ae)+4)) = 65536
	cz = ad + 16
	cA = 2147483647
	if uint32(cz) < uint32(cA) {
		goto ay
	}
	cB = cA
az:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = cB
	jN = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	C = f + base.I32_trunc_sat_f64_u(jN)
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 33686022
	en = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = en
	*(*float64)(unsafe.Add(a, uint32(C)+24)) = base.F64_convert_i32_u(cu)
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(C)+48)) = en
	h0 = 4
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(h0)
	cC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	if cC != 0 {
		goto aA
	}
	h1 = 0
	h2 = m.G0
	y = h2 - 32
	m.G0 = y
	h3 = *(*int32)(unsafe.Add(a, _consts[1]))
	S = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[52])))
	a2 = Fn2603(m, S, S)
	a = m.M
	cD = S << 3
	if cD == h1 {
		goto aB
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	h4 = *(*int32)(unsafe.Add(a, uint32(a3+a2)+4))
	base.MemoryCopy(m, a3+h4, a3+64840, cD)
aB:
	if S < 1 {
		goto aC
	}
	h5 = 0
	h6 = *(*int32)(unsafe.Add(a, _consts[1]))
	a4 = 64840
	a5 = h5
	a6 = h6
aD:
	eo = *(*int64)(unsafe.Add(a, uint32(a6+a4)))
	if eo&-8796093022208 != -1618481116086272 {
		cE = a6
		goto aE
	}
	h7 = Fn2612(m, base.I32_wrap_i64(eo))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(y)+16)) = base.F64_convert_i32_u(h7)
	ep = 72
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = ep
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = ep
	kl = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(y))) = kl
	Fn2609(m, a2, a5, y)
	a = m.M
	h8 = *(*int32)(unsafe.Add(a, _consts[1]))
	cE = h8
aE:
	cF = a5 + 1
	if S != cF {
		a4 = a4 + 8
		a5 = cF
		a6 = cE
		goto aD
	}
aC:
	m.G0 = y + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(a2)
	eq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eq
	km = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ko
	Fn1487(m, b+1152, b+64, 1050192, b+48)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
aF:
	kp = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b))) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ku
	Fn1171(m, b+1152, b+32, b+16, b)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	B = B + 1
	goto am
Q:
	gu = Fn2534(m, bt, 37)
	a = m.M
	e = gu
	goto R
S:
	gC = Fn2534(m, by, 7)
	a = m.M
	V = gC
	goto T
U:
	bB = bz
	goto V
a:
	return
aa:
	g3 = Fn2534(m, cb, 7)
	a = m.M
	Y = g3
	goto ab
ac:
	ce = cc
	goto ad
an:
	ib = 8
	N = 6
	*(*int64)(unsafe.Add(a, _consts[53])) = N
	ic = 0
	*(*int64)(unsafe.Add(a, _consts[54])) = 4679324125477470208
	*(*int64)(unsafe.Add(a, _consts[55])) = N
	*(*int64)(unsafe.Add(a, _consts[56])) = 4679325774744911872
	*(*int64)(unsafe.Add(a, _consts[57])) = N
	*(*int64)(unsafe.Add(a, _consts[58])) = 4679326324500725760
	*(*int64)(unsafe.Add(a, _consts[59])) = N
	*(*int64)(unsafe.Add(a, _consts[60])) = 4679326874256539648
	er = 4682995394802614272
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = N
	es = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = es
	et = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = et
	Fn1170(m, b+1264, b+672, b+656, 132808088)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	eu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eu
	ev = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eu
	kv = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ky
	Fn1547(m, b+1152, b+640, b+624, b+608, 0)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	ew = 4679331272303050752
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ew
	ex = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ex
	Fn984(m, b+1152, b+592)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	ey = 4679176241163534336
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ey
	ez = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ez
	Fn985(m, b+1152, b+576)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	ii = 4
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(cG<<1)+uint32(_consts[7]))))
	a7 = cG * 12
	af = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[8])))
	ij = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[9])))
	if uint32(ij) <= uint32(af) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[8]))) = af + cH
	ik = *(*int32)(unsafe.Add(a, _consts[10]))
	il = 72
	*(*uint8)(unsafe.Add(a, uint32(ik+int32(uint32(af)>>4)))) = uint8(il)
	z = af
aH:
	cI = 0
	in = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = in + z
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = cI
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ii
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = z + 16
	*(*int32)(unsafe.Add(a, uint32(ag))) = cI
	io = 2
	cJ = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(cJ<<1)+uint32(_consts[7]))))
	a8 = cJ * 12
	ah = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[8])))
	ip = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[9])))
	if uint32(ip) <= uint32(ah) {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[8]))) = ah + cK
	iq = *(*int32)(unsafe.Add(a, _consts[10]))
	ir = 72
	*(*uint8)(unsafe.Add(a, uint32(iq+int32(uint32(ah)>>4)))) = uint8(ir)
	H = ah
aJ:
	cL = 0
	it = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = it + H
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = cL
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = io
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = H + 16
	*(*int32)(unsafe.Add(a, uint32(ai))) = cL
	kz = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = kz
	kA = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kA
	cM = b + 560
	h = *(*float64)(unsafe.Add(a, uint32(cM)))
	eA = *(*int64)(unsafe.Add(a, uint32(cM)+8))
	eB = eA + -1
	if 3 < uint64(eB) {
		goto d
	}
	switch base.I32_wrap_i64(eB) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto aK
	}
	eC = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(eC) {
		goto aL
	}
	eD = eC
aM:
	au = eD
q:
	iw = 0
	ix = *(*int32)(unsafe.Add(a, _consts[1]))
	cQ = ix + H
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 1
	if au == 0 {
		goto aN
	}
	eF = au
aO:
	*(*int64)(unsafe.Add(a, uint32(cQ+iw)+16)) = eF
	eG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eG
	eH = 4679038802210062336
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eG
	cR = b + 544
	i = *(*float64)(unsafe.Add(a, uint32(cR)))
	eI = *(*int64)(unsafe.Add(a, uint32(cR)+8))
	eJ = eI + -1
	if 3 < uint64(eJ) {
		goto e
	}
	switch base.I32_wrap_i64(eJ) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto aP
	}
	eK = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(eK) {
		goto aQ
	}
	eL = eK
aR:
	av = eL
r:
	iA = *(*int32)(unsafe.Add(a, _consts[1]))
	cV = iA + H
	*(*int32)(unsafe.Add(a, uint32(cV))) = 2
	if av == 0 {
		goto aS
	}
	eN = av
aT:
	*(*int64)(unsafe.Add(a, uint32(cV+8)+16)) = eN
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(H)
	eO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eO
	kB = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kB
	Fn2609(m, z, 0, b+528)
	a = m.M
	iB = 2
	cW = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(cW<<1)+uint32(_consts[7]))))
	bb = cW * 12
	aj = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[8])))
	iC = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[9])))
	if uint32(iC) <= uint32(aj) {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[8]))) = aj + cX
	iD = *(*int32)(unsafe.Add(a, _consts[10]))
	iE = 72
	*(*uint8)(unsafe.Add(a, uint32(iD+int32(uint32(aj)>>4)))) = uint8(iE)
	I = aj
aV:
	cY = 0
	iG = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = iG + I
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = cY
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = iB
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = I + 16
	*(*int32)(unsafe.Add(a, uint32(ak))) = cY
	kC = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = kC
	kD = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kD
	cZ = b + 512
	j = *(*float64)(unsafe.Add(a, uint32(cZ)))
	eP = *(*int64)(unsafe.Add(a, uint32(cZ)+8))
	eQ = eP + -1
	if 3 < uint64(eQ) {
		goto f
	}
	switch base.I32_wrap_i64(eQ) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto aW
	}
	eR = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(eR) {
		goto aX
	}
	eS = eR
aY:
	aw = eS
s:
	iJ = 0
	iK = *(*int32)(unsafe.Add(a, _consts[1]))
	c3 = iK + I
	*(*int32)(unsafe.Add(a, uint32(c3))) = 1
	if aw == 0 {
		goto aZ
	}
	eU = aw
a0:
	*(*int64)(unsafe.Add(a, uint32(c3+iJ)+16)) = eU
	eV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eV
	eW = 4679185037256556544
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eV
	c4 = b + 496
	k = *(*float64)(unsafe.Add(a, uint32(c4)))
	eX = *(*int64)(unsafe.Add(a, uint32(c4)+8))
	eY = eX + -1
	if 3 < uint64(eY) {
		goto g
	}
	switch base.I32_wrap_i64(eY) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto a1
	}
	eZ = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(eZ) {
		goto a2
	}
	e0 = eZ
a3:
	ax = e0
t:
	iN = *(*int32)(unsafe.Add(a, _consts[1]))
	c8 = iN + I
	*(*int32)(unsafe.Add(a, uint32(c8))) = 2
	if ax == 0 {
		goto a4
	}
	e2 = ax
a5:
	*(*int64)(unsafe.Add(a, uint32(c8+8)+16)) = e2
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(I)
	e3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e3
	kE = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kE
	Fn2609(m, z, 1, b+480)
	a = m.M
	iO = 2
	c9 = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	da = int32(*(*uint16)(unsafe.Add(a, uint32(c9<<1)+uint32(_consts[7]))))
	be = c9 * 12
	al = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[8])))
	iP = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[9])))
	if uint32(iP) <= uint32(al) {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[8]))) = al + da
	iQ = *(*int32)(unsafe.Add(a, _consts[10]))
	iR = 72
	*(*uint8)(unsafe.Add(a, uint32(iQ+int32(uint32(al)>>4)))) = uint8(iR)
	J = al
a7:
	db = 0
	iT = *(*int32)(unsafe.Add(a, _consts[1]))
	am = iT + J
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = db
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = iO
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = J + 16
	*(*int32)(unsafe.Add(a, uint32(am))) = db
	kF = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = kF
	kG = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kG
	dc = b + 464
	l = *(*float64)(unsafe.Add(a, uint32(dc)))
	e4 = *(*int64)(unsafe.Add(a, uint32(dc)+8))
	e5 = e4 + -1
	if 3 < uint64(e5) {
		goto h
	}
	switch base.I32_wrap_i64(e5) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto a8
	}
	e6 = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(e6) {
		goto a9
	}
	e7 = e6
ba:
	ay = e7
u:
	iW = 0
	iX = *(*int32)(unsafe.Add(a, _consts[1]))
	dg = iX + J
	*(*int32)(unsafe.Add(a, uint32(dg))) = 1
	if ay == 0 {
		goto bb
	}
	e9 = ay
bc:
	*(*int64)(unsafe.Add(a, uint32(dg+iW)+16)) = e9
	fa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fa
	fb = 4679191634326323200
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fa
	dh = b + 448
	n = *(*float64)(unsafe.Add(a, uint32(dh)))
	fc = *(*int64)(unsafe.Add(a, uint32(dh)+8))
	fd = fc + -1
	if 3 < uint64(fd) {
		goto i
	}
	switch base.I32_wrap_i64(fd) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto bd
	}
	fe = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(fe) {
		goto be
	}
	ff = fe
bf:
	az = ff
v:
	i0 = *(*int32)(unsafe.Add(a, _consts[1]))
	dl = i0 + J
	*(*int32)(unsafe.Add(a, uint32(dl))) = 2
	if az == 0 {
		goto bg
	}
	fh = az
bh:
	*(*int64)(unsafe.Add(a, uint32(dl+8)+16)) = fh
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(J)
	fi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fi
	kH = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kH
	dm = 2
	Fn2609(m, z, dm, b+432)
	a = m.M
	dn = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	do = int32(*(*uint16)(unsafe.Add(a, uint32(dn<<1)+uint32(_consts[7]))))
	bh = dn * 12
	an = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[8])))
	i1 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[9])))
	if uint32(i1) <= uint32(an) {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[8]))) = an + do
	i2 = *(*int32)(unsafe.Add(a, _consts[10]))
	i3 = 72
	*(*uint8)(unsafe.Add(a, uint32(i2+int32(uint32(an)>>4)))) = uint8(i3)
	K = an
bj:
	dp = 0
	i5 = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = i5 + K
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = dp
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = dm
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = K + 16
	*(*int32)(unsafe.Add(a, uint32(ao))) = dp
	kI = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kI
	kJ = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kJ
	dq = b + 416
	o = *(*float64)(unsafe.Add(a, uint32(dq)))
	fj = *(*int64)(unsafe.Add(a, uint32(dq)+8))
	fk = fj + -1
	if 3 < uint64(fk) {
		goto j
	}
	switch base.I32_wrap_i64(fk) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto bk
	}
	fl = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(fl) {
		goto bl
	}
	fm = fl
bm:
	aA = fm
w:
	i8 = 0
	i9 = *(*int32)(unsafe.Add(a, _consts[1]))
	du = i9 + K
	*(*int32)(unsafe.Add(a, uint32(du))) = 1
	if aA == 0 {
		goto bn
	}
	fo = aA
bo:
	*(*int64)(unsafe.Add(a, uint32(du+i8)+16)) = fo
	fp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fp
	fq = 4679193833349578752
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fp
	dv = b + 400
	p = *(*float64)(unsafe.Add(a, uint32(dv)))
	fr = *(*int64)(unsafe.Add(a, uint32(dv)+8))
	fs = fr + -1
	if 3 < uint64(fs) {
		goto k
	}
	switch base.I32_wrap_i64(fs) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto bp
	}
	ft = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(ft) {
		goto bq
	}
	fu = ft
br:
	aB = fu
x:
	jc = *(*int32)(unsafe.Add(a, _consts[1]))
	dz = jc + K
	*(*int32)(unsafe.Add(a, uint32(dz))) = 2
	if aB == 0 {
		goto bs
	}
	fw = aB
bt:
	*(*int64)(unsafe.Add(a, uint32(dz+8)+16)) = fw
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(K)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aC
	kK = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kK
	Fn2609(m, z, 3, b+384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(z)
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aC
	fx = 4678149297303191552
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fx
	fy = 6
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fy
	fz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fz
	fA = 7
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aC
	kL = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kL
	Fn1017(m, b+1152, b+368, b+352, b+336)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	je = 8
	kM = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, _consts[69])) = kM
	jf = 0
	kN = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, _consts[70])) = kN
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = A
	fB = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fB
	fC = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = A
	fD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = A
	fE = 2
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = A
	Fn1720(m, b+1152, b+320, b+304, b+288, b+272)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	jh = 8
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, _consts[71])) = fF
	ji = 0
	kO = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, _consts[72])) = kO
	fG = 1
	*(*int64)(unsafe.Add(a, _consts[73])) = fG
	fH = -4616189618054758400
	*(*int64)(unsafe.Add(a, _consts[74])) = fH
	*(*int64)(unsafe.Add(a, _consts[75])) = fG
	*(*int64)(unsafe.Add(a, _consts[76])) = fH
	*(*uint32)(unsafe.Add(a, _consts[77])) = uint32(fF)
	dA = 72
	dB = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(dB<<1)+uint32(_consts[7]))))
	bk = dB * 12
	ap = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[8])))
	jj = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[9])))
	if uint32(jj) <= uint32(ap) {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[8]))) = ap + dC
	jk = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(jk+int32(uint32(ap)>>4)))) = uint8(dA)
	D = ap
bv:
	aq = f + D
	fI = 3
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = fI
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = D + 16
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	fJ = 4679202629442600960
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fJ
	fK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fJ
	dD = b + 256
	q = *(*float64)(unsafe.Add(a, uint32(dD)))
	fL = *(*int64)(unsafe.Add(a, uint32(dD)+8))
	fM = fL + -1
	if uint64(fI) < uint64(fM) {
		goto l
	}
	switch base.I32_wrap_i64(fM) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto bw
	}
	fN = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(fN) {
		goto bx
	}
	fO = fN
by:
	aD = fO
y:
	jo = 0
	jp = *(*int32)(unsafe.Add(a, _consts[1]))
	dH = jp + D
	*(*int32)(unsafe.Add(a, uint32(dH))) = 1
	if aD == 0 {
		goto bz
	}
	fQ = aD
bA:
	*(*int64)(unsafe.Add(a, uint32(dH+jo)+16)) = fQ
	fR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fR
	fS = 4679163047024001024
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fR
	dI = b + 240
	r = *(*float64)(unsafe.Add(a, uint32(dI)))
	fT = *(*int64)(unsafe.Add(a, uint32(dI)+8))
	fU = fT + -1
	if 3 < uint64(fU) {
		goto m
	}
	switch base.I32_wrap_i64(fU) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto bB
	}
	fV = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(fV) {
		goto bC
	}
	fW = fV
bD:
	aE = fW
z:
	js = *(*int32)(unsafe.Add(a, _consts[1]))
	dM = js + D
	*(*int32)(unsafe.Add(a, uint32(dM))) = 2
	if aE == 0 {
		goto bE
	}
	fY = aE
bF:
	*(*int64)(unsafe.Add(a, uint32(dM+8)+16)) = fY
	fZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fZ
	f0 = 4679203728954228736
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fZ
	dN = b + 224
	s = *(*float64)(unsafe.Add(a, uint32(dN)))
	f1 = *(*int64)(unsafe.Add(a, uint32(dN)+8))
	f2 = f1 + -1
	if 3 < uint64(f2) {
		goto n
	}
	switch base.I32_wrap_i64(f2) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto bG
	}
	f3 = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(f3) {
		goto bH
	}
	f4 = f3
bI:
	aF = f4
A:
	jv = *(*int32)(unsafe.Add(a, _consts[1]))
	dR = jv + D
	*(*int32)(unsafe.Add(a, uint32(dR))) = 3
	if aF == 0 {
		goto bJ
	}
	f6 = aF
bK:
	*(*int64)(unsafe.Add(a, uint32(dR+16)+16)) = f6
	*(*int32)(unsafe.Add(a, uint32(aq))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(D)
	f7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f7
	kP = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = kP
	Fn986(m, b+1152, b+208)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, _consts[78])) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, _consts[79])) = kR
	dS = 72
	dT = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(dT<<1)+uint32(_consts[7]))))
	bo = dT * 12
	ar = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[8])))
	jx = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[9])))
	if uint32(jx) <= uint32(ar) {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[8]))) = ar + dU
	jy = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(jy+int32(uint32(ar)>>4)))) = uint8(dS)
	L = ar
bM:
	as = f + L
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = L + 16
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	f8 = 4679202629442600960
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = f8
	f9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f8
	dV = b + 192
	t = *(*float64)(unsafe.Add(a, uint32(dV)))
	ga = *(*int64)(unsafe.Add(a, uint32(dV)+8))
	gb = ga + -1
	if 3 < uint64(gb) {
		goto o
	}
	switch base.I32_wrap_i64(gb) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto bN
	}
	gc = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(gc) {
		goto bO
	}
	gd = gc
bP:
	aG = gd
B:
	jC = 0
	jD = *(*int32)(unsafe.Add(a, _consts[1]))
	dZ = jD + L
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 1
	if aG == 0 {
		goto bQ
	}
	gf = aG
bR:
	*(*int64)(unsafe.Add(a, uint32(dZ+jC)+16)) = gf
	gg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gg
	gh = 4679207027489112064
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gg
	d0 = b + 176
	u = *(*float64)(unsafe.Add(a, uint32(d0)))
	gi = *(*int64)(unsafe.Add(a, uint32(d0)+8))
	gj = gi + -1
	if 3 < uint64(gj) {
		goto p
	}
	switch base.I32_wrap_i64(gj) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto bS
	}
	gk = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(gk) {
		goto bT
	}
	gl = gk
bU:
	aH = gl
C:
	jG = *(*int32)(unsafe.Add(a, _consts[1]))
	d4 = jG + L
	*(*int32)(unsafe.Add(a, uint32(d4))) = 2
	if aH == 0 {
		goto bV
	}
	gn = aH
bW:
	*(*int64)(unsafe.Add(a, uint32(d4+8)+16)) = gn
	*(*int32)(unsafe.Add(a, uint32(as))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(L)
	gp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gp
	kS = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kS
	Fn986(m, b+1152, b+160)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	kT = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, _consts[80])) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, _consts[81])) = kU
	m.G0 = b + 1296
	return
ap:
	ht = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	E = *(*int64)(unsafe.Add(a, uint32(cl+ht+B<<3)))
	if E == 0 {
		ek = 0
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = ek
		*(*int64)(unsafe.Add(a, uint32(g))) = ek
		goto b
	}
	if !(18444492273895866367 < uint64(E)) {
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(g))) = E
		goto b
	}
	if E&4398046511104 != 0 {
		Fn2513(m, g, E)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto b
ar:
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j9
	ka = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ka
	kb = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kb
	Fn1152(m, b+1152, b+128, b+112)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	kc = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = kd
	goto as
au:
	hN = Fn2534(m, cq, 37)
	a = m.M
	G = hN
	goto av
aw:
	hX = Fn2534(m, cy, 7)
	a = m.M
	ad = hX
	goto ax
ay:
	cB = cz
	goto az
aA:
	*(*uint16)(unsafe.Add(a, uint32(C)+6)) = uint16(cC)
	goto aF
aG:
	im = Fn2534(m, cH, 72)
	a = m.M
	z = im
	goto aH
aI:
	is = Fn2534(m, cK, 72)
	a = m.M
	H = is
	goto aJ
d:
	au = eA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto q
aK:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bX
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto d
	}
bX:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto D
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto D
	}
	cP = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
bY:
	au = base.I64_extend_i32_u(cP) | -2212217395085312
	goto q
aL:
	eD = 9221120237041090560
	goto aM
D:
	iu = 0
	cN = Fn2512(m, iu, 4)
	a = m.M
	iv = *(*int32)(unsafe.Add(a, _consts[1]))
	a9 = cN + iv
	eE = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = eE
	*(*int32)(unsafe.Add(a, uint32(a9))) = base.F64_lt(h, float64(0))
	if uint64(eE) < 4294967296 {
		goto bZ
	}
	cO = 2
b0:
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = cO
	cP = cN
	goto bY
bZ:
	cO = 1
	goto b0
aN:
	eF = -2243003720663040
	goto aO
e:
	av = eI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto r
aP:
	if base.F64_ge(i, float64(0)) == 0 {
		goto b1
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
b1:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto E
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto E
	}
	cU = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
b2:
	av = base.I64_extend_i32_u(cU) | -2212217395085312
	goto r
aQ:
	eL = 9221120237041090560
	goto aR
E:
	iy = 0
	cS = Fn2512(m, iy, 4)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = cS + iz
	eM = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = eM
	*(*int32)(unsafe.Add(a, uint32(ba))) = base.F64_lt(i, float64(0))
	if uint64(eM) < 4294967296 {
		goto b3
	}
	cT = 2
b4:
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = cT
	cU = cS
	goto b2
b3:
	cT = 1
	goto b4
aS:
	eN = -2243003720663040
	goto aT
aU:
	iF = Fn2534(m, cX, 72)
	a = m.M
	I = iF
	goto aV
f:
	aw = eP<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto s
aW:
	if base.F64_ge(j, float64(0)) == 0 {
		goto b5
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto f
	}
b5:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto F
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto F
	}
	c2 = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
b6:
	aw = base.I64_extend_i32_u(c2) | -2212217395085312
	goto s
aX:
	eS = 9221120237041090560
	goto aY
F:
	iH = 0
	c0 = Fn2512(m, iH, 4)
	a = m.M
	iI = *(*int32)(unsafe.Add(a, _consts[1]))
	bc = c0 + iI
	eT = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(bc)+8)) = eT
	*(*int32)(unsafe.Add(a, uint32(bc))) = base.F64_lt(j, float64(0))
	if uint64(eT) < 4294967296 {
		goto b7
	}
	c1 = 2
b8:
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = c1
	c2 = c0
	goto b6
b7:
	c1 = 1
	goto b8
aZ:
	eU = -2243003720663040
	goto a0
g:
	ax = eX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto t
a1:
	if base.F64_ge(k, float64(0)) == 0 {
		goto b9
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto g
	}
b9:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto G
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto G
	}
	c7 = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
ca:
	ax = base.I64_extend_i32_u(c7) | -2212217395085312
	goto t
a2:
	e0 = 9221120237041090560
	goto a3
G:
	iL = 0
	c5 = Fn2512(m, iL, 4)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, _consts[1]))
	bd = c5 + iM
	e1 = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = e1
	*(*int32)(unsafe.Add(a, uint32(bd))) = base.F64_lt(k, float64(0))
	if uint64(e1) < 4294967296 {
		goto cb
	}
	c6 = 2
cc:
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = c6
	c7 = c5
	goto ca
cb:
	c6 = 1
	goto cc
a4:
	e2 = -2243003720663040
	goto a5
a6:
	iS = Fn2534(m, da, 72)
	a = m.M
	J = iS
	goto a7
h:
	ay = e4<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto u
a8:
	if base.F64_ge(l, float64(0)) == 0 {
		goto cd
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto h
	}
cd:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto H
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto H
	}
	df = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
ce:
	ay = base.I64_extend_i32_u(df) | -2212217395085312
	goto u
a9:
	e7 = 9221120237041090560
	goto ba
H:
	iU = 0
	dd = Fn2512(m, iU, 4)
	a = m.M
	iV = *(*int32)(unsafe.Add(a, _consts[1]))
	bf = dd + iV
	e8 = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = e8
	*(*int32)(unsafe.Add(a, uint32(bf))) = base.F64_lt(l, float64(0))
	if uint64(e8) < 4294967296 {
		goto cf
	}
	de = 2
cg:
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = de
	df = dd
	goto ce
cf:
	de = 1
	goto cg
bb:
	e9 = -2243003720663040
	goto bc
i:
	az = fc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto v
bd:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ch
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto i
	}
ch:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto I
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto I
	}
	dk = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
ci:
	az = base.I64_extend_i32_u(dk) | -2212217395085312
	goto v
be:
	ff = 9221120237041090560
	goto bf
I:
	iY = 0
	di = Fn2512(m, iY, 4)
	a = m.M
	iZ = *(*int32)(unsafe.Add(a, _consts[1]))
	bg = di + iZ
	fg = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(bg)+8)) = fg
	*(*int32)(unsafe.Add(a, uint32(bg))) = base.F64_lt(n, float64(0))
	if uint64(fg) < 4294967296 {
		goto cj
	}
	dj = 2
ck:
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = dj
	dk = di
	goto ci
cj:
	dj = 1
	goto ck
bg:
	fh = -2243003720663040
	goto bh
bi:
	i4 = Fn2534(m, do, 72)
	a = m.M
	K = i4
	goto bj
j:
	aA = fj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto w
bk:
	if base.F64_ge(o, float64(0)) == 0 {
		goto cl
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto j
	}
cl:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto J
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto J
	}
	dt = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
cm:
	aA = base.I64_extend_i32_u(dt) | -2212217395085312
	goto w
bl:
	fm = 9221120237041090560
	goto bm
J:
	i6 = 0
	dr = Fn2512(m, i6, 4)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = dr + i7
	fn = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = fn
	*(*int32)(unsafe.Add(a, uint32(bi))) = base.F64_lt(o, float64(0))
	if uint64(fn) < 4294967296 {
		goto cn
	}
	ds = 2
co:
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = ds
	dt = dr
	goto cm
cn:
	ds = 1
	goto co
bn:
	fo = -2243003720663040
	goto bo
k:
	aB = fr<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto x
bp:
	if base.F64_ge(p, float64(0)) == 0 {
		goto cp
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto k
	}
cp:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto K
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto K
	}
	dy = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
cq:
	aB = base.I64_extend_i32_u(dy) | -2212217395085312
	goto x
bq:
	fu = 9221120237041090560
	goto br
K:
	ja = 0
	dw = Fn2512(m, ja, 4)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = dw + jb
	fv = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = fv
	*(*int32)(unsafe.Add(a, uint32(bj))) = base.F64_lt(p, float64(0))
	if uint64(fv) < 4294967296 {
		goto cr
	}
	dx = 2
cs:
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = dx
	dy = dw
	goto cq
cr:
	dx = 1
	goto cs
bs:
	fw = -2243003720663040
	goto bt
bu:
	jl = Fn2534(m, dC, dA)
	a = m.M
	D = jl
	goto bv
l:
	aD = fL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto y
bw:
	if base.F64_ge(q, float64(0)) == 0 {
		goto ct
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto l
	}
ct:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto L
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto L
	}
	dG = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
cu:
	aD = base.I64_extend_i32_u(dG) | -2212217395085312
	goto y
bx:
	fO = 9221120237041090560
	goto by
L:
	jm = 0
	dE = Fn2512(m, jm, 4)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = dE + jn
	fP = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(bl)+8)) = fP
	*(*int32)(unsafe.Add(a, uint32(bl))) = base.F64_lt(q, float64(0))
	if uint64(fP) < 4294967296 {
		goto cv
	}
	dF = 2
cw:
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = dF
	dG = dE
	goto cu
cv:
	dF = 1
	goto cw
bz:
	fQ = -2243003720663040
	goto bA
m:
	aE = fT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto z
bB:
	if base.F64_ge(r, float64(0)) == 0 {
		goto cx
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto m
	}
cx:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	dL = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
cy:
	aE = base.I64_extend_i32_u(dL) | -2212217395085312
	goto z
bC:
	fW = 9221120237041090560
	goto bD
M:
	jq = 0
	dJ = Fn2512(m, jq, 4)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, _consts[1]))
	bm = dJ + jr
	fX = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = fX
	*(*int32)(unsafe.Add(a, uint32(bm))) = base.F64_lt(r, float64(0))
	if uint64(fX) < 4294967296 {
		goto cz
	}
	dK = 2
cA:
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = dK
	dL = dJ
	goto cy
cz:
	dK = 1
	goto cA
bE:
	fY = -2243003720663040
	goto bF
n:
	aF = f1<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto A
bG:
	if base.F64_ge(s, float64(0)) == 0 {
		goto cB
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto n
	}
cB:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	dQ = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
cC:
	aF = base.I64_extend_i32_u(dQ) | -2212217395085312
	goto A
bH:
	f4 = 9221120237041090560
	goto bI
N:
	jt = 0
	dO = Fn2512(m, jt, 4)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, _consts[1]))
	bn = dO + ju
	f5 = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(bn)+8)) = f5
	*(*int32)(unsafe.Add(a, uint32(bn))) = base.F64_lt(s, float64(0))
	if uint64(f5) < 4294967296 {
		goto cD
	}
	dP = 2
cE:
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = dP
	dQ = dO
	goto cC
cD:
	dP = 1
	goto cE
bJ:
	f6 = -2243003720663040
	goto bK
bL:
	jz = Fn2534(m, dU, dS)
	a = m.M
	L = jz
	goto bM
o:
	aG = ga<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto B
bN:
	if base.F64_ge(t, float64(0)) == 0 {
		goto cF
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto o
	}
cF:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto O
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto O
	}
	dY = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
cG:
	aG = base.I64_extend_i32_u(dY) | -2212217395085312
	goto B
bO:
	gd = 9221120237041090560
	goto bP
O:
	jA = 0
	dW = Fn2512(m, jA, 4)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, _consts[1]))
	bp = dW + jB
	ge = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(bp)+8)) = ge
	*(*int32)(unsafe.Add(a, uint32(bp))) = base.F64_lt(t, float64(0))
	if uint64(ge) < 4294967296 {
		goto cH
	}
	dX = 2
cI:
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = dX
	dY = dW
	goto cG
cH:
	dX = 1
	goto cI
bQ:
	gf = -2243003720663040
	goto bR
p:
	aH = gi<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto C
bS:
	if base.F64_ge(u, float64(0)) == 0 {
		goto cJ
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto p
	}
cJ:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto P
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto P
	}
	d3 = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
cK:
	aH = base.I64_extend_i32_u(d3) | -2212217395085312
	goto C
bT:
	gl = 9221120237041090560
	goto bU
P:
	jE = 0
	d1 = Fn2512(m, jE, 4)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = d1 + jF
	gm = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(bq)+8)) = gm
	*(*int32)(unsafe.Add(a, uint32(bq))) = base.F64_lt(u, float64(0))
	if uint64(gm) < 4294967296 {
		goto cL
	}
	d2 = 2
cM:
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = d2
	d3 = d1
	goto cK
cL:
	d2 = 1
	goto cM
bV:
	gn = -2243003720663040
	goto bW
}
func Fn1025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	cg = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cg
	ch = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ch
	Fn1195(m, b+944, b+688, b+672)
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
	if bg != 62856 {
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
	Fn1243(m, l0, b+96, b+80, b+64)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
h:
	m.G0 = b + 960
	return
G:
	Fn2532(m, 42, 33864)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(bi<<1)+uint32(_consts[7]))))
	ab = bi * 12
	G = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[8])))
	dv = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[9])))
	if uint32(dv) <= uint32(G) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[8]))) = G + bj
	dw = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn1020(m, b+944, b+656)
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
	Fn1720(m, l0, b+48, b+32, b+16, b)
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
	dy = Fn2534(m, bj, 72)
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
	Fn1013(m, b+944, b+640)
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
	bs = Fn2512(m, dF, 4)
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
	Fn2617(m, b+944, c, b+112)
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
	Fn1593(m, b+944, b+400, b+384, b+368)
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
	Fn2617(m, b+944, c, b+352)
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
	Fn1593(m, b+944, b+624, b+608, b+592)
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
	Fn2617(m, b+944, c, b+576)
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
	Fn1094(m, b+944, b+560, b+544)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto A
aJ:
	Fn2532(m, 42, 33864)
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
	Fn1590(m, b+944, b+528, b+512)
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
	dT = Fn2636(m, b+496, b+480)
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
	Fn1593(m, b+944, b+464, b+448, b+432)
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
	Fn2617(m, b+944, c, b+416)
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
	d3 = Fn2636(m, b+272, b+256)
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
	Fn1593(m, b+944, b+176, b+160, b+144)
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
	Fn2617(m, b+944, c, b+128)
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
	bY = Fn2638(m, b+304, b+288)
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
	Fn1094(m, b+944, b+336, b+320)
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
	Fn1593(m, b+944, b+240, b+224, b+208)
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
	Fn2617(m, b+944, c, b+192)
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
func Fn1260(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	at = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = at
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	Fn1158(m, b+576, b+64, b+48)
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
	Fn1174(m, b+592, b+16, b)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	dV = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_ne(dV, float64(0)) != 0 {
		goto b
	}
	Fn2532(m, 42, 46704)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn2532(m, 42, 3216)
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
	B = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn1535(m, b+592, b+192)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn1160(m, b+592, b+208)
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
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+o)))
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cz
	S = Fn1114(m, b+448)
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
	Fn2532(m, 42, 3216)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn2532(m, 42, 3136)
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
	ax = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ax
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aw
	Fn1158(m, b+576, b+272, b+256)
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
	Fn1122(m, b+592, b+96, b+80)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	dX = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_eq(dX, float64(0)) != 0 {
		goto b
	}
	Fn2532(m, 42, 3176)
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
	Fn1013(m, b+576, b+32)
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
	Fn1013(m, b+576, b+240)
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
	Fn1636(m, b+592, b+224)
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
	aC = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aC
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aB
	Fn1158(m, b+576, b+336, b+320)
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
	e = Fn1114(m, b+288)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if e == -1 {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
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
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn1013(m, b+576, b+304)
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
	aM = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aL
	dj = Fn2625(m, b+368, b+352)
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
	Fn1117(m, b+496, b+400, b+384)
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
	Fn1117(m, b+496, b+432, b+416)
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
	dI = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, _consts[84])) = dI + 1
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	h = f + base.I32_trunc_sat_f64_u(d2)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bS&16 == dH {
		bT = bS
		goto ad
	}
	dJ = 0
	dK = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = dK + 1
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
	dt = Fn2625(m, b+128, b+112)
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
	bE = *(*int32)(unsafe.Add(a, _consts[1]))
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
	dF = Fn2625(m, b+160, b+144)
	a = m.M
	if dF != 0 {
		g = am
		goto d
	}
at:
	bP = w + 1
	goto aq
u:
	dw = Fn2521(m, y)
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
func Fn1446(m *base.Module, l0 int32, l1 int32) {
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
	Fn2517(m, l1)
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
	Fn1713(m, b+640, b+104, b+88, b+72)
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
	Fn1152(m, b+864, b+328, b+312)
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
	Fn1713(m, b+560, b+296, b+280, b+264)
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
	Fn1713(m, b+624, b+504, b+488, b+472)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = cl + -1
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
	aR = *(*int32)(unsafe.Add(a, _consts[29]))
	aS = aR + 1
	*(*int32)(unsafe.Add(a, _consts[29])) = aS
	cd = *(*int32)(unsafe.Add(a, _consts[30]))
	if aR < cd {
		aW = aS
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = h
	ce = 0
	aT = *(*int32)(unsafe.Add(a, _consts[29]))
	ae = *(*int32)(unsafe.Add(a, _consts[30]))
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
	*(*int32)(unsafe.Add(a, _consts[30])) = D
	aU = D
K:
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[31]))
	aV = Fn931(m, cg, aU*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[31])) = aV
	if aV != 0 {
		goto O
	}
	Fn1334(m)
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
	Fn2477(m, b+688, b+56, b+40, b+24, b+8)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = b5 + -1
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
	K = Fn2611(m, bR, 2)
	a = m.M
	L = bT + K
	dQ = *(*float64)(unsafe.Add(a, uint32(aE)))
	*(*float64)(unsafe.Add(a, uint32(L)+24)) = dQ
	bd = *(*int64)(unsafe.Add(a, uint32(aE)+8))
	*(*uint8)(unsafe.Add(a, uint32(L)+32)) = uint8(bd)
	if uint32(base.I32_wrap_i64(bd)) < 3 {
		goto Q
	}
	Fn2561(m, K)
	a = m.M
Q:
	Y = 2
	*(*uint8)(unsafe.Add(a, uint32(L)+16)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 0
	aF = 0
	Z = Fn2603(m, aF, Y)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, _consts[86]))
	bU = Fn2610(m, aG+Y, K)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(bU)
	Q = 6
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = Q
	c4 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = c4
	Fn2609(m, Z, aF, g+16)
	a = m.M
	bV = Fn2610(m, aG+3, K)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(bV)
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Q
	c5 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = c5
	Fn2609(m, Z, 1, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_convert_i32_u(Z)
	m.G0 = g + 48
	bW = 0
	aH = *(*int32)(unsafe.Add(a, _consts[29]))
	aI = aH + 1
	*(*int32)(unsafe.Add(a, _consts[29])) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 72
	dR = *(*float64)(unsafe.Add(a, uint32(b)+720))
	aa = base.I32_trunc_sat_f64_u(dR)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(aa)
	bX = *(*int32)(unsafe.Add(a, _consts[30]))
	if aH < bX {
		aM = aI
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = p
	bY = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[29]))
	ab = *(*int32)(unsafe.Add(a, _consts[30]))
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
	*(*int32)(unsafe.Add(a, _consts[30])) = B
	aK = B
R:
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[31]))
	aL = Fn931(m, b0, aK*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[31])) = aL
	if aL != 0 {
		goto V
	}
	Fn1334(m)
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
	Fn1309(m, b+784, b+216)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = bH + -1
	br = *(*float64)(unsafe.Add(a, uint32(b)+784))
	*(*float64)(unsafe.Add(a, uint32(b)+984)) = br
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = a6
	bI = *(*int32)(unsafe.Add(a, _consts[87]))
	if bI != 0 {
		a7 = a6
		bs = br
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = j
	bJ = Fn1360(m)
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
	if base.I32_trunc_sat_f64_u(bs) != 57624 {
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
	ay = Fn1248(m, b+200, b+184, bL)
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
	aA = Fn1248(m, b+168, b+152, az)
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
	Fn1249(m, c+64, aA, c)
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
	if base.I32_trunc_sat_f64_u(dN) != 62552 {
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
	ap = *(*int32)(unsafe.Add(a, _consts[29]))
	aq = ap + 1
	*(*int32)(unsafe.Add(a, _consts[29])) = aq
	bz = *(*int32)(unsafe.Add(a, _consts[30]))
	if ap < bz {
		au = aq
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = h
	bA = 0
	ar = *(*int32)(unsafe.Add(a, _consts[29]))
	W = *(*int32)(unsafe.Add(a, _consts[30]))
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
	*(*int32)(unsafe.Add(a, _consts[30])) = z
	as = z
ae:
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[31]))
	at = Fn931(m, bC, as*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[31])) = at
	if at != 0 {
		goto ai
	}
	Fn1334(m)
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
	bE = *(*int32)(unsafe.Add(a, _consts[31]))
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
	bD = *(*int32)(unsafe.Add(a, _consts[29]))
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
	bQ = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = j
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cZ
	c0 = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c0
	c1 = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c1
	Fn1070(m, b+1040, b+248, b+232)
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
	Fn1249(m, c+64, ay, c+48)
	a = m.M
	goto p
Y:
	cU = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cV
	aC = c + 80
	Fn1617(m, aC, c+32, ay)
	a = m.M
	cW = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cX
	Fn1563(m, aC, c+16, aA)
	a = m.M
	goto p
ak:
	if x&4398046511104 != 0 {
		Fn2513(m, c+64, x)
		a = m.M
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto u
aa:
	if y&4398046511104 != 0 {
		Fn2513(m, c+64, y)
		a = m.M
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto o
n:
	b2 = *(*int32)(unsafe.Add(a, _consts[31]))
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
	b1 = *(*int32)(unsafe.Add(a, _consts[29]))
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
	b7 = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = b7 + -1
	dc = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dc
	dd = *(*int64)(unsafe.Add(a, _consts[33]))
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
	ci = *(*int32)(unsafe.Add(a, _consts[31]))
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
	ch = *(*int32)(unsafe.Add(a, _consts[29]))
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
	cn = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = cn + -1
	bi = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bi
	bj = *(*int64)(unsafe.Add(a, _consts[33]))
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
	Fn1117(m, b+864, b+392, b+376)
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
	Fn1247(m, b+544, b+424, b+408)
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
	Fn1152(m, b+848, b+360, b+344)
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
		Fn2513(m, n, s)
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
	Fn1070(m, b+528, b+456, b+440)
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
func Fn1527(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, bP, b, aS, x, Z, aa, ab, aE, bQ, bR, d, g, c, bS, bT int32
	var bU, aT, aU, aF, y, aV, ac, bV, bW, aW, bX, ad, bY, bZ, aX, b0 int32
	var aY, aZ, b1, b2, a0, aG, aH, R, a1, b3, b4, a2, b5, a3, b6, a4 int32
	var a5, o, e, h, i, a6, b7, b8, b9, a7, ca, cb, a8, a9, cc, cd int32
	var ba, aI, aJ, S, bb, ce, cf, bc, cg, bd, ch, be, bf, E, F, G int32
	var H, bg, ci, cj, ck, ae, af, ag, ah, cl, cm, cn, T, I, co, t int32
	var bh, bi, cp, ai, cq, cr, cs, ct, cu, aj, ak, al, U, cv, cw, am int32
	var an, ao, ap, bj, cx, bk, bl, aK, aq, cy, cz, cA, cB, ar, cC, cD int32
	var as, bm, bn, bo, cE, cF, cG, bp, bq, aL, br, bs, cH, aM, cI, cJ int32
	var cK, cL, cM int32
	var bt, j, p, aN, cN, cO, bu, f, bv, aO, cP, z, cQ, u, k, q float64
	var aP, cR, V, J, K, at, W, cS, cT, cU, cV, au, av, aw, ax, cW float64
	var bw, cX, cY float64
	var bx, l, r, v, cZ, c0, A, by, c1, aQ, B, c2, C, D, c3, w int64
	var n, s, aR, L, c4, X, bz, N, c5, c6, O, P, c7, c8, ay, Y int64
	var c9, da, bA, bB, az, db, dc, bC, dd, de, df, dg, dh, di, dj, dk int64
	var dl, bD, bE, bF, bG, dm, dn, aA, aB, bH, bI, aC, aD, bJ, bK, bL int64
	var bM, do, dp, dq, bN, bO, dr, ds, dt, du, dv, dw, dx int64
	_, _, _, _, _, _, _, _ = b0, b2, b3, cb, cd, ce, cj, cm
	Q = 0
	bt = float64(0)
	bx = 0
	bP = m.G0
	b = bP - 832
	m.G0 = b
	aS = -1
	j = bt
	l = bx
	p = bt
	r = bx
	x = Q
	Z = Q
	aa = Q
	ab = Q
	aE = Q
s:
	switch aS + -1 {
	case 0:
		k = j
		n = l
		q = p
		s = r
		o = x
		e = Z
		h = aa
		i = ab
		a6 = aE
		goto i
	case 1:
		J = j
		O = l
		K = p
		P = r
		E = x
		F = Z
		G = aa
		H = ab
		bg = aE
		goto j
	default:
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = ab
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c0
	Fn1526(m, b+576, b+312)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aN = float64(0)
	bR = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	cN = *(*float64)(unsafe.Add(a, uint32(b)+576))
	g = base.I32_trunc_sat_f64_u(cN)
	c = d + g
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if bS == bR {
		f = aN
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bT == 0 {
		f = aN
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int64)(unsafe.Add(a, uint32(d+bU)))
	if A == 0 {
		f = aN
		goto b
	}
	if 18444492273895866367 < uint64(A) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	f = base.F64_reinterpret_i64(A)
b:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto k
	}
	y = x
	aV = base.I32_trunc_sat_f64_s(f)
u:
	switch aV {
	case 0:
		bv = float64(3)
		goto v
	default:
	case 3:
		aw = j
		aC = l
		ax = p
		aD = r
		am = y
		an = c
		ao = d
		ap = g
		goto l
	}
	bv = float64(2)
v:
	by = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = by
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bv
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = by
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c1
	Fn2609(m, g, 0, b+296)
	a = m.M
	aO = float64(0)
	aQ = 0
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(ac) < 3 {
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bV) < 3 {
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int64)(unsafe.Add(a, uint32(d+bW)+16))
	if B == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(B) {
		goto w
	}
	z = base.F64_reinterpret_i64(B)
	C = 1
	ad = ac
f:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = z
	if uint32(ad) < 6 {
		u = aO
		w = aQ
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bY) < 6 {
		u = aO
		w = aQ
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int64)(unsafe.Add(a, uint32(d+bZ)+40))
	if D == 0 {
		u = aO
		w = aQ
		goto c
	}
	if 18444492273895866367 < uint64(D) {
		goto x
	}
	u = base.F64_reinterpret_i64(D)
	w = 1
c:
	b0 = 0
	aY = *(*int32)(unsafe.Add(a, _consts[29]))
	aZ = aY + 1
	*(*int32)(unsafe.Add(a, _consts[29])) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = u
	b1 = *(*int32)(unsafe.Add(a, _consts[30]))
	if aY < b1 {
		a3 = aZ
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = g
	b2 = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[29]))
	aG = *(*int32)(unsafe.Add(a, _consts[30]))
	if a0 <= aG {
		a1 = aG
		goto y
	}
	aH = aG
z:
	if aH != 0 {
		goto A
	}
	R = 8
B:
	if R < a0 {
		aH = R
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = R
	a1 = R
y:
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[31]))
	a2 = Fn931(m, b4, a1*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[31])) = a2
	if a2 != 0 {
		goto C
	}
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = bw
	m.G0 = b + 832
	return
a:
	cG = int32(m.ExcTag)
	dv = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cG == 0 {
		goto E
	}
	m.ExcPending = 1
F:
	return
l:
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = ap
	bj = b + 752
	cx = 2
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(bk<<1)+uint32(_consts[7]))))
	aK = bk * 12
	aq = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[8])))
	cy = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[9])))
	if uint32(cy) <= uint32(aq) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[8]))) = aq + bl
	cz = *(*int32)(unsafe.Add(a, _consts[10]))
	cA = 7
	*(*uint8)(unsafe.Add(a, uint32(cz+int32(uint32(aq)>>4)))) = uint8(cA)
	ar = aq
H:
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bj))) = base.F64_convert_i32_u(ar)
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[1]))
	as = cD + ar
	*(*uint16)(unsafe.Add(a, uint32(as)+2)) = uint16(cx)
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(cC)
	*(*int64)(unsafe.Add(a, uint32(as)+4)) = 65536
	bm = ar + 16
	bn = 2147483647
	if uint32(bm) < uint32(bn) {
		goto I
	}
	bo = bn
J:
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bo
	bK = 7
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bK
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bL
	bM = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bM
	cW = *(*float64)(unsafe.Add(a, uint32(b)+752))
	bw = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cW))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bK
	do = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bL
	dp = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dq
	Fn1173(m, b+720, b+88, b+72, b+56, 344506837)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bN
	bO = 4661542273677262848
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bO
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = ap
	dr = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	dt = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = du
	Fn1173(m, b+688, b+40, b+24, b+8, 931225541)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto D
g:
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = cw + -1
	bH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bH
	bI = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bI
	Fn2609(m, U, cv, b+104)
	a = m.M
	aw = au
	aC = aA
	ax = av
	aD = aB
	am = aj
	an = ak
	ao = al
	ap = U
	goto l
n:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = ct + -1
	bD = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bD
	bE = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bE
	bF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bF
	bG = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bG
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bG
	Fn2609(m, i, cs, b+280)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = i
	dm = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dn
	Fn2530(m, b+264)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto n
L:
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = cn + -1
	bA = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bA
	bB = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bB
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = H
	db = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	T = b + 200
	I = b + 184
	co = m.G0
	t = co - 32
	m.G0 = t
	bC = *(*int64)(unsafe.Add(a, uint32(T)+8))
	if bC != 1 {
		goto M
	}
	dd = *(*int64)(unsafe.Add(a, uint32(I)+8))
	cS = *(*float64)(unsafe.Add(a, uint32(T)))
	cT = *(*float64)(unsafe.Add(a, uint32(I)))
	ai = base.B2i32(dd == 1) & base.F64_eq(cS, cT)
h:
	m.G0 = t + 32
	if ai != 0 {
		goto N
	}
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = H
	di = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dj
	Fn1500(m, b+400, b+168)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
N:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = H
	dk = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dl
	Fn2530(m, b+152)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto n
o:
	if base.I32_wrap_i64(Y) != 0 {
		goto O
	}
	if base.I32_trunc_sat_f64_u(W) == 0 {
		au = at
		aA = ay
		av = W
		aB = Y
		aj = ae
		ak = af
		al = ag
		U = ah
		goto g
	}
O:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = ah
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = da
	Fn1014(m, b+384, b+120)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	au = at
	aA = ay
	av = W
	aB = Y
	aj = ae
	ak = af
	al = ag
	U = ah
	goto g
j:
	if bg != 0 {
		goto L
	}
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = H
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c8
	Fn1014(m, b+448, b+136)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = ck + -1
	at = J
	ay = O
	W = K
	Y = P
	ae = E
	af = F
	ag = G
	ah = H
	goto o
i:
	if a6 != 0 {
		goto K
	}
	aP = float64(0)
	aR = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(b7) < 7 {
		V = aP
		X = aR
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(b8) < 7 {
		V = aP
		X = aR
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = *(*int64)(unsafe.Add(a, uint32(h+b9)+48))
	if L == 0 {
		V = aP
		X = aR
		goto d
	}
	if uint64(L) <= 18444492273895866367 {
		goto p
	}
	if L&4398046511104 == 0 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = i
	a7 = b + 512
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(a7))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
	c4 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+520)))
	cR = *(*float64)(unsafe.Add(a, uint32(b)+512))
	V = cR
	X = c4
d:
	if X != 0 {
		goto p
	}
	if base.I32_trunc_sat_f64_u(V) == 0 {
		goto Q
	}
p:
	bz = 2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bz
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = i
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = N
	Fn1528(m, b+464, b+248, b+232, b+216)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	au = k
	aA = n
	av = q
	aB = s
	aj = o
	ak = e
	al = h
	U = i
	goto g
t:
	if A&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = l
		*(*float64)(unsafe.Add(a, uint32(b)+784)) = j
		*(*float64)(unsafe.Add(a, uint32(b)+800)) = p
		*(*int64)(unsafe.Add(a, uint32(b)+808)) = r
		*(*int32)(unsafe.Add(a, uint32(b)+816)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+820)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+824)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+828)) = g
		aT = b + 560
		*(*int64)(unsafe.Add(a, uint32(aT)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		cO = *(*float64)(unsafe.Add(a, uint32(b)+560))
		f = cO
		goto b
	}
	bu = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bu
	f = bu
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = g
	if base.F64_lt(f, float64(0)) != 0 {
		goto R
	}
	aU = 2147483647
S:
	if base.F64_ne(f, f) != 0 {
		goto T
	}
	aF = aU
U:
	y = aF
	aV = aF
	goto u
R:
	aU = -2147483648
	goto S
T:
	aF = 0
	goto U
e:
	z = float64(0)
	C = 0
	ad = ac
	goto f
w:
	if B&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = l
		*(*float64)(unsafe.Add(a, uint32(b)+784)) = j
		*(*float64)(unsafe.Add(a, uint32(b)+800)) = p
		*(*int64)(unsafe.Add(a, uint32(b)+808)) = r
		*(*int32)(unsafe.Add(a, uint32(b)+816)) = y
		*(*int32)(unsafe.Add(a, uint32(b)+820)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+824)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+828)) = g
		aW = b + 544
		*(*int64)(unsafe.Add(a, uint32(aW)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aW))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		bX = *(*int32)(unsafe.Add(a, uint32(c)))
		c2 = *(*int64)(unsafe.Add(a, uint32(b)+552))
		cP = *(*float64)(unsafe.Add(a, uint32(b)+544))
		z = cP
		C = c2
		ad = bX
		goto f
	}
	z = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	C = int64(uint64(B)>>43) & 255
	ad = ac
	goto f
x:
	if D&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = l
		*(*float64)(unsafe.Add(a, uint32(b)+784)) = j
		*(*float64)(unsafe.Add(a, uint32(b)+800)) = z
		*(*int64)(unsafe.Add(a, uint32(b)+808)) = C
		*(*int32)(unsafe.Add(a, uint32(b)+816)) = y
		*(*int32)(unsafe.Add(a, uint32(b)+820)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+824)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+828)) = g
		aX = b + 528
		*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aX))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		c3 = *(*int64)(unsafe.Add(a, uint32(b)+536))
		cQ = *(*float64)(unsafe.Add(a, uint32(b)+528))
		u = cQ
		w = c3
		goto c
	}
	u = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	w = int64(uint64(D)>>43) & 255
	goto c
m:
	b6 = *(*int32)(unsafe.Add(a, _consts[31]))
	a4 = b6 + a3*164 + -164
	a5 = b + 332
	if a5 == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	k = u
	n = w
	q = z
	s = C
	o = y
	e = c
	h = d
	i = g
	a6 = 0
	goto i
C:
	b5 = *(*int32)(unsafe.Add(a, _consts[29]))
	a3 = b5
	goto m
A:
	R = aH << 1
	goto B
V:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if base.I32_wrap_i64(n) != 0 {
		goto W
	}
	if base.I32_trunc_sat_f64_u(k) == 0 {
		at = k
		ay = n
		W = q
		Y = s
		ae = o
		af = e
		ag = h
		ah = i
		goto o
	}
W:
	cb = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[29]))
	a9 = a8 + 1
	*(*int32)(unsafe.Add(a, _consts[29])) = a9
	cc = *(*int32)(unsafe.Add(a, _consts[30]))
	if a8 < cc {
		bd = a9
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = i
	cd = 0
	ba = *(*int32)(unsafe.Add(a, _consts[29]))
	aI = *(*int32)(unsafe.Add(a, _consts[30]))
	if ba <= aI {
		bb = aI
		goto X
	}
	aJ = aI
Y:
	if aJ != 0 {
		goto Z
	}
	S = 8
aa:
	if S < ba {
		aJ = S
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = S
	bb = S
X:
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[31]))
	bc = Fn931(m, cf, bb*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[31])) = bc
	if bc != 0 {
		goto ab
	}
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	V = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	X = int64(uint64(L)>>43) & 255
	goto d
q:
	ch = *(*int32)(unsafe.Add(a, _consts[31]))
	be = ch + bd*164 + -164
	bf = b + 332
	if bf == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	J = k
	O = n
	K = q
	P = s
	E = o
	F = e
	G = h
	H = i
	bg = 0
	goto j
ab:
	cg = *(*int32)(unsafe.Add(a, _consts[29]))
	bd = cg
	goto q
Z:
	S = aJ << 1
	goto aa
ac:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bh = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bi = base.I32_wrap_i64(bC)
	if bi&-129 != 67 {
		goto ad
	}
	if bh&-129 == 67 {
		de = *(*int64)(unsafe.Add(a, uint32(T)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+24)) = de
		df = *(*int64)(unsafe.Add(a, uint32(T)))
		*(*int64)(unsafe.Add(a, uint32(t)+16)) = df
		dg = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(t))) = dg
		dh = *(*int64)(unsafe.Add(a, uint32(I)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = dh
		cp = Fn2625(m, t+16, t)
		a = m.M
		ai = cp
		goto h
	}
ad:
	if bi != bh {
		ai = 0
		goto h
	}
	cU = *(*float64)(unsafe.Add(a, uint32(T)))
	cV = *(*float64)(unsafe.Add(a, uint32(I)))
	ai = base.B2i32(base.I32_trunc_sat_f64_u(cU) == base.I32_trunc_sat_f64_u(cV))
	goto h
G:
	cB = Fn2534(m, bl, 7)
	a = m.M
	ar = cB
	goto H
I:
	bo = bm
	goto J
E:
	bp = int32(dv)
	m.G0 = b
	bq = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = b + 332
	bs = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if bs == 0 {
		goto r
	}
	if br == 0 {
		goto r
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aL)))
	if cH == br {
		goto ae
	}
	aM = 0
af:
	if aM != 0 {
		cI = *(*int32)(unsafe.Add(a, uint32(b)+828))
		cJ = *(*int32)(unsafe.Add(a, uint32(b)+824))
		cK = *(*int32)(unsafe.Add(a, uint32(b)+820))
		cL = *(*int32)(unsafe.Add(a, uint32(b)+816))
		dw = *(*int64)(unsafe.Add(a, uint32(b)+808))
		cX = *(*float64)(unsafe.Add(a, uint32(b)+800))
		dx = *(*int64)(unsafe.Add(a, uint32(b)+792))
		cY = *(*float64)(unsafe.Add(a, uint32(b)+784))
		aS = aM
		j = cY
		l = dx
		p = cX
		r = dw
		x = cL
		Z = cK
		aa = cJ
		ab = cI
		aE = bq
		goto s
	}
	Fn21(m, aL, bq)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	aM = bs
	goto af
}
func Fn1704(m *base.Module) {
	a := m.M
	var ub, b, uc, dE, rA, ud, hW, hX, c, ue, uf, ug, hY, uh, rB, hZ int32
	var ui, h0, uj, uk, h1, h2, d, ul, um, un, h3, uo, e, up, dF, rC int32
	var uq, h4, h5, f, ur, us, ut, h6, uu, g, uv, dG, rD, uw, h7, h8 int32
	var h, ux, uy, uz, h9, uA, i, uB, dH, rE, uC, ia, ib, j, uD, uE int32
	var uF, ic, uG, rF, id, uH, ie, uI, uJ, ig, ih, k, uK, uL, uM, ii int32
	var uN, l, uO, dI, rG, uP, ij, ik, n, uQ, uR, uS, il, uT, o, uU int32
	var dJ, rH, uV, im, in, p, uW, uX, uY, io, uZ, q, u0, dK, rI, u1 int32
	var ip, iq, r, u2, u3, u4, ir, u5, s, u6, dL, rJ, u7, is, it, t int32
	var u8, u9, va, iu, vb, u, vc, dM, rK, vd, iv, iw, v, ve, vf, vg int32
	var ix, vh, w, vi, dN, rL, vj, iy, iz, x, vk, vl, vm, iA, vn, y int32
	var vo, dO, rM, vp, iB, iC, z, vq, vr, vs, iD, vt, A, vu, dP, rN int32
	var vv, iE, iF, B, vw, vx, vy, iG, vz, C, vA, dQ, rO, vB, iH, iI int32
	var D, vC, vD, vE, iJ, vF, E, vG, dR, rP, vH, iK, iL, F, vI, vJ int32
	var vK, iM, vL, G, vM, dS, rQ, vN, iN, iO, H, vO, vP, vQ, iP, vR int32
	var I, vS, dT, rR, vT, iQ, iR, J, vU, vV, vW, iS, vX, K, vY, dU int32
	var rS, vZ, iT, iU, L, v0, v1, v2, iV, v3, N, v4, dV, rT, v5, iW int32
	var iX, O, v6, v7, v8, iY, v9, P, wa, dW, rU, wb, iZ, i0, Q, wc int32
	var wd, we, i1, wf, R, wg, dX, rV, wh, i2, i3, S, wi, wj, wk, i4 int32
	var wl, T, wm, dY, rW, wn, i5, i6, U, wo, wp, wq, i7, wr, V, ws int32
	var dZ, rX, wt, i8, i9, W, wu, wv, ww, ja, wx, X, wy, d0, rY, wz int32
	var jb, jc, Y, wA, wB, wC, jd, wD, Z, wE, d1, rZ, wF, je, jf, aa int32
	var wG, wH, wI, jg, wJ, ab, wK, d2, r0, wL, jh, ji, ac, wM, wN, wO int32
	var jj, wP, ad, wQ, d3, r1, wR, jk, jl, ae, wS, wT, wU, jm, wV, af int32
	var wW, d4, r2, wX, jn, jo, ag, wY, wZ, w0, jp, w1, ah, w2, d5, r3 int32
	var w3, jq, jr, ai, w4, w5, w6, js, w7, aj, w8, d6, r4, w9, jt, ju int32
	var ak, xa, xb, xc, jv, xd, al, xe, d7, r5, xf, jw, jx, am, xg, xh int32
	var xi, jy, xj, an, xk, d8, r6, xl, jz, jA, ao, xm, xn, xo, jB, xp int32
	var ap, xq, d9, r7, xr, jC, jD, aq, xs, xt, xu, jE, xv, ar, xw, ea int32
	var r8, xx, jF, jG, as, xy, xz, xA, jH, xB, at, xC, eb, r9, xD, jI int32
	var jJ, au, xE, xF, xG, jK, xH, av, xI, ec, sa, xJ, jL, jM, aw, xK int32
	var xL, xM, jN, xN, ax, xO, ed, sb, xP, jO, jP, ay, xQ, xR, xS, jQ int32
	var xT, az, xU, ee, sc, xV, jR, jS, aA, xW, xX, xY, jT, xZ, aB, x0 int32
	var ef, sd, x1, jU, jV, aC, x2, x3, x4, jW, x5, aD, x6, eg, se, x7 int32
	var jX, jY, aE, x8, x9, ya, jZ, yb, aF, yc, eh, sf, yd, j0, j1, aG int32
	var ye, yf, yg, j2, yh, sg, j3, yi, j4, yj, yk, j5, j6, aH, yl, ym int32
	var yn, j7, yo, aI, yp, ei, sh, yq, j8, j9, aJ, yr, ys, yt, ka, yu int32
	var si, kb, yv, kc, yw, yx, kd, ke, aK, yy, yz, yA, kf, yB, aL, yC int32
	var ej, sj, yD, kg, kh, aM, yE, yF, yG, ki, yH, aN, yI, ek, sk, yJ int32
	var kj, kk, aO, yK, yL, yM, kl, yN, aP, yO, el, sl, yP, km, kn, aQ int32
	var yQ, yR, yS, ko, yT, aR, yU, em, sm, yV, kp, kq, aS, yW, yX, yY int32
	var kr, yZ, aT, y0, en, sn, y1, ks, kt, aU, y2, y3, y4, ku, y5, aV int32
	var y6, eo, so, y7, kv, kw, aW, y8, y9, za, kx, zb, aX, zc, ep, sp int32
	var zd, ky, kz, aY, ze, zf, zg, kA, zh, aZ, zi, eq, sq, zj, kB, kC int32
	var a0, zk, zl, zm, kD, zn, sr, kE, zo, kF, zp, zq, kG, kH, a1, zr int32
	var zs, zt, kI, zu, a2, zv, er, ss, zw, kJ, kK, a3, zx, zy, zz, kL int32
	var zA, a4, zB, es, st, zC, kM, kN, a5, zD, zE, zF, kO, zG, a6, zH int32
	var et, su, zI, kP, kQ, a7, zJ, zK, zL, kR, zM, a8, zN, eu, sv, zO int32
	var kS, kT, a9, zP, zQ, zR, kU, zS, ba, zT, ev, sw, zU, kV, kW, bb int32
	var zV, zW, zX, kX, zY, bc, zZ, ew, sx, z0, kY, kZ, bd, z1, z2, z3 int32
	var k0, z4, be, z5, ex, sy, z6, k1, k2, bf, z7, z8, z9, k3, Aa, bg int32
	var Ab, ey, sz, Ac, k4, k5, bh, Ad, Ae, Af, k6, Ag, sA, k7, Ah, k8 int32
	var Ai, Aj, k9, la, bi, Ak, Al, Am, lb, An, bj, Ao, ez, sB, Ap, lc int32
	var ld, bk, Aq, Ar, As, le, At, bl, Au, eA, sC, Av, lf, lg, bm, Aw int32
	var Ax, Ay, lh, Az, bn, AA, eB, sD, AB, li, lj, bo, AC, AD, AE, lk int32
	var AF, bp, AG, eC, sE, AH, ll, lm, bq, AI, AJ, AK, ln, AL, br, AM int32
	var eD, sF, AN, lo, lp, bs, AO, AP, AQ, lq, AR, bt, AS, eE, sG, AT int32
	var lr, ls, bu, AU, AV, AW, lt, AX, bv, AY, eF, sH, AZ, lu, lv, bw int32
	var A0, A1, A2, lw, A3, bx, A4, eG, sI, A5, lx, ly, by, A6, A7, A8 int32
	var lz, A9, bz, Ba, eH, sJ, Bb, lA, lB, bA, Bc, Bd, Be, lC, Bf, bB int32
	var Bg, eI, sK, Bh, lD, lE, bC, Bi, Bj, Bk, lF, Bl, bD, Bm, eJ, sL int32
	var Bn, lG, lH, bE, Bo, Bp, Bq, lI, Br, bF, Bs, eK, sM, Bt, lJ, lK int32
	var bG, Bu, Bv, Bw, lL, Bx, bH, By, eL, sN, Bz, lM, lN, bI, BA, BB int32
	var BC, lO, BD, bJ, BE, eM, sO, BF, lP, lQ, bK, BG, BH, BI, lR, BJ int32
	var bL, BK, eN, sP, BL, lS, lT, bM, BM, BN, BO, lU, BP, bN, BQ, eO int32
	var sQ, BR, lV, lW, bO, BS, BT, BU, lX, BV, bP, BW, eP, sR, BX, lY int32
	var lZ, bQ, BY, BZ, B0, l0, B1, bR, B2, eQ, sS, B3, l1, l2, bS, B4 int32
	var B5, B6, l3, B7, bT, B8, eR, sT, B9, l4, l5, bU, Ca, Cb, Cc, l6 int32
	var Cd, bV, Ce, eS, sU, Cf, l7, l8, bW, Cg, Ch, Ci, l9, Cj, bX, Ck int32
	var eT, sV, Cl, ma, mb, bY, Cm, Cn, Co, mc, Cp, bZ, Cq, eU, sW, Cr int32
	var md, me, b0, Cs, Ct, Cu, mf, Cv, b1, Cw, eV, sX, Cx, mg, mh, b2 int32
	var Cy, Cz, CA, mi, CB, sY, mj, CC, mk, CD, CE, ml, mm, b3, CF, CG int32
	var CH, mn, CI, sZ, mo, CJ, mp, CK, CL, mq, mr, b4, CM, CN, CO, ms int32
	var CP, s0, mt, CQ, mu, CR, CS, mv, mw, b5, CT, CU, CV, mx, CW, b6 int32
	var CX, eW, s1, CY, my, mz, b7, CZ, C0, C1, mA, C2, b8, C3, eX, s2 int32
	var C4, mB, mC, b9, C5, C6, C7, mD, C8, ca, C9, eY, s3, Da, mE, mF int32
	var cb, Db, Dc, Dd, mG, De, cc, Df, eZ, s4, Dg, mH, mI, cd, Dh, Di int32
	var Dj, mJ, Dk, ce, Dl, e0, s5, Dm, mK, mL, cf, Dn, Do, Dp, mM, Dq int32
	var s6, mN, Dr, mO, Ds, Dt, mP, mQ, cg, Du, Dv, Dw, mR, Dx, ch, Dy int32
	var e1, s7, Dz, mS, mT, ci, DA, DB, DC, mU, DD, cj, DE, e2, s8, DF int32
	var mV, mW, ck, DG, DH, DI, mX, DJ, cl, DK, e3, s9, DL, mY, mZ, cm int32
	var DM, DN, DO, m0, DP, cn, DQ, e4, ta, DR, m1, m2, co, DS, DT, DU int32
	var m3, DV, cp, DW, e5, tb, DX, m4, m5, cq, DY, DZ, D0, m6, D1, cr int32
	var D2, e6, tc, D3, m7, m8, cs, D4, D5, D6, m9, D7, ct, D8, e7, td int32
	var D9, na, nb, cu, Ea, Eb, Ec, nc, Ed, cv, Ee, e8, te, Ef, nd, ne int32
	var cw, Eg, Eh, Ei, nf, Ej, tf, ng, Ek, nh, El, Em, ni, nj, cx, En int32
	var Eo, Ep, nk, Eq, tg, nl, Er, nm, Es, Et, nn, no, cy, Eu, Ev, Ew int32
	var np, Ex, th, nq, Ey, nr, Ez, EA, ns, nt, cz, EB, EC, ED, nu, EE int32
	var ti, nv, EF, nw, EG, EH, nx, ny, cA, EI, EJ, EK, nz, EL, tj, nA int32
	var EM, nB, EN, EO, nC, nD, cB, EP, EQ, ER, nE, ES, cC, ET, e9, tk int32
	var EU, nF, nG, cD, EV, EW, EX, nH, EY, tl, nI, EZ, nJ, E0, E1, nK int32
	var nL, cE, E2, E3, E4, nM, E5, tm, nN, E6, nO, E7, E8, nP, nQ, cF int32
	var E9, Fa, Fb, nR, Fc, tn, nS, Fd, nT, Fe, Ff, nU, nV, cG, Fg, Fh int32
	var Fi, nW, Fj, to, nX, Fk, nY, Fl, Fm, nZ, n0, cH, Fn, Fo, Fp, n1 int32
	var Fq, tp, n2, Fr, n3, Fs, Ft, n4, n5, cI, Fu, Fv, Fw, n6, Fx, tq int32
	var n7, Fy, n8, Fz, FA, n9, oa, cJ, FB, FC, FD, ob, FE, tr, oc, FF int32
	var od, FG, FH, oe, of, cK, FI, FJ, FK, og, FL, ts, oh, FM, oi, FN int32
	var FO, oj, ok, cL, FP, FQ, FR, ol, FS, tt, om, FT, on, FU, FV, oo int32
	var op, cM, FW, FX, FY, oq, FZ, tu, or, F0, os, F1, F2, ot, ou, cN int32
	var F3, F4, F5, ov, F6, tv, ow, F7, ox, F8, F9, oy, oz, cO, Ga, Gb int32
	var Gc, oA, Gd, tw, oB, Ge, oC, Gf, Gg, oD, oE, cP, Gh, Gi, Gj, oF int32
	var Gk, tx, oG, Gl, oH, Gm, Gn, oI, oJ, cQ, Go, Gp, Gq, oK, Gr, ty int32
	var oL, Gs, oM, Gt, Gu, oN, oO, cR, Gv, Gw, Gx, oP, Gy, tz, oQ, Gz int32
	var oR, GA, GB, oS, oT, cS, GC, GD, GE, oU, GF, tA, oV, GG, oW, GH int32
	var GI, oX, oY, cT, GJ, GK, GL, oZ, GM, tB, o0, GN, o1, GO, GP, o2 int32
	var o3, cU, GQ, GR, GS, o4, GT, tC, o5, GU, o6, GV, GW, o7, o8, cV int32
	var GX, GY, GZ, o9, G0, tD, pa, G1, pb, G2, G3, pc, pd, cW, G4, G5 int32
	var G6, pe, G7, tE, pf, G8, pg, G9, Ha, ph, pi, cX, Hb, Hc, Hd, pj int32
	var He, tF, pk, Hf, pl, Hg, Hh, pm, pn, cY, Hi, Hj, Hk, po, Hl, tG int32
	var pp, Hm, pq, Hn, Ho, pr, ps, cZ, Hp, Hq, Hr, pt, Hs, tH, pu, Ht int32
	var pv, Hu, Hv, pw, px, c0, Hw, Hx, Hy, py, Hz, tI, pz, HA, pA, HB int32
	var HC, pB, pC, c1, HD, HE, HF, pD, HG, tJ, pE, HH, pF, HI, HJ, pG int32
	var pH, c2, HK, HL, HM, pI, HN, tK, pJ, HO, pK, HP, HQ, pL, pM, c3 int32
	var HR, HS, HT, pN, HU, tL, pO, HV, pP, HW, HX, pQ, pR, c4, HY, HZ int32
	var H0, pS, H1, c5, H2, fa, tM, H3, pT, pU, c6, H4, H5, H6, pV, H7 int32
	var tN, pW, H8, pX, H9, Ia, pY, pZ, c7, Ib, Ic, Id, p0, Ie, tO, p1 int32
	var If, p2, Ig, Ih, p3, p4, c8, Ii, Ij, Ik, p5, Il, tP, p6, Im, p7 int32
	var In, Io, p8, p9, c9, Ip, Iq, Ir, qa, Is, tQ, qb, It, qc, Iu, Iv int32
	var qd, qe, da, Iw, Ix, Iy, qf, Iz, tR, qg, IA, qh, IB, IC, qi, qj int32
	var db, ID, IE, IF, qk, IG, tS, ql, IH, qm, II, IJ, qn, qo, dc, IK int32
	var IL, IM, qp, IN, tT, qq, IO, qr, IP, IQ, qs, qt, dd, IR, IS, IT int32
	var qu, IU, tU, qv, IV, qw, IW, IX, qx, qy, de, IY, IZ, I0, qz, I1 int32
	var tV, qA, I2, qB, I3, I4, qC, qD, df, I5, I6, I7, qE, I8, tW, qF int32
	var I9, qG, Ja, Jb, qH, qI, dg, Jc, Jd, Je, qJ, Jf, tX, qK, Jg, qL int32
	var Jh, Ji, qM, qN, dh, Jj, Jk, Jl, qO, Jm, tY, qP, Jn, qQ, Jo, Jp int32
	var qR, qS, di, Jq, Jr, Js, qT, Jt, tZ, qU, Ju, qV, Jv, Jw, qW, qX int32
	var dj, Jx, Jy, Jz, qY, JA, t0, qZ, JB, q0, JC, JD, q1, q2, dk, JE int32
	var JF, JG, q3, JH, t1, q4, JI, q5, JJ, JK, q6, q7, dl, JL, JM, JN int32
	var q8, JO, dm, JP, fb, t2, JQ, q9, ra, dn, JR, JS, JT, rb, JU, do int32
	var JV, fc, t3, JW, rc, rd, dp, JX, JY, JZ, re, J0, dq, J1, fd, t4 int32
	var J2, rf, rg, dr, J3, J4, J5, rh, J6, ds, J7, fe, t5, J8, ri, rj int32
	var dt, J9, Ka, Kb, rk, Kc, du, Kd, ff, t6, Ke, rl, rm, dv, Kf, Kg int32
	var Kh, rn, Ki, dw, Kj, fg, t7, Kk, ro, rp, dx, Kl, Km, Kn, rq, Ko int32
	var dy, Kp, fh, t8, Kq, rr, rs, dz, Kr, Ks, Kt, rt, Ku, dA, Kv, fi int32
	var t9, Kw, ru, rv, dB, Kx, Ky, Kz, rw, KA, dC, KB, fj, ua, KC, rx int32
	var ry, dD, KD, KE, KF, rz int32
	var fk, KG, fl, KH, fm, KI, fn, KJ, fo, KK, fp, KL, fq, KM, fr, KN float64
	var fs, KO, ft, KP, fu, KQ, fv, KR, fw, KS, fx, KT, fy, KU, fz, KV float64
	var fA, KW, fB, KX, fC, KY, fD, KZ, fE, K0, fF, K1, fG, K2, fH, K3 float64
	var fI, K4, fJ, K5, fK, K6, fL, K7, fM, K8, fN, K9, fO, La, fP, Lb float64
	var fQ, Lc, fR, Ld, fS, Le, fT, Lf, fU, Lg, fV, Lh, fW, Li, fX, Lj float64
	var fY, Lk, fZ, Ll, f0, Lm, f1, Ln, f2, Lo, f3, Lp, f4, Lq, f5, Lr float64
	var f6, Ls, f7, Lt, f8, Lu, f9, Lv, ga, Lw, gb, Lx, gc, Ly, gd, Lz float64
	var ge, LA, gf, LB, gg, LC, gh, LD, gi, LE, gj, LF, gk, LG, gl, LH float64
	var gm, LI, gn, LJ, gp, LK, gq, LL, gr, LM, gs, LN, gt, LO, gu, LP float64
	var gv, LQ, gw, LR, gx, LS, gy, LT, gz, LU, gA, LV, gB, LW, gC, LX float64
	var gD, LY, gE, LZ, gF, L0, gG, L3, gH, L6, gI, L7, gJ, L9, gK, Ma float64
	var gL, Mb, gM, Mc, gN, Md, gO, Me, gP, Mf, gQ, Mg, gR, Mh, gS, Mi float64
	var gT, Mj, gU, Mk, gV, Ml, gW, Mm, gX, Mn, gY, Mo, gZ, Mp, g0, Mq float64
	var g1, Mr, g2, Ms, g3, Mt, g4, Mu, g5, Mv, g6, Mw, g7, Mx, g8, My float64
	var g9, Mz, ha, MA, hb, MB, hc, MC, hd, MD, he, ME, hf, MF, hg, MG float64
	var hh, MH, hi, MI, hj, MJ, hk, MK, hl, ML, hm, MM, hn, MN, ho, MO float64
	var hp, MP, hq, MQ, hr, MR, hs, MS, ht, MT, hu, MU, hv, MV, hw, MW float64
	var hx, MX, hy, MY, hz, MZ, hA, M0, hB, M1, hC, M2, hD, M3, hE, M4 float64
	var hF, M5, hG, M6, hH, M7, hI, M8, hJ, M9, hK, Na, hL, Nb, hM, Nc float64
	var hN, Nd, hO, Ne, hP, Nf, hQ, Ng, hR, Nh, hS, Ni, hT, Nj, hU, Nk float64
	var hV, Nl float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ub, ud, uk, uo, uq, uu, uw, uA, uC, uJ, uN, uP, uT, uV, uZ, u1
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = u5, u7, vb, vd, vh, vj, vn, vp, vt, vv, vz, vB, vF, vH, vL, vN
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vR, vT, vX, vZ, v3, v5, v9, wb, wf, wh, wl, wn, wr, wt, wx, wz
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = wD, wF, wJ, wL, wP, wR, wV, wX, w1, w3, w7, w9, xd, xf, xj, xl
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = xp, xr, xv, xx, xB, xD, xH, xJ, xN, xP, xT, xV, xZ, x1, x5, x7
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = yb, yd, yk, yo, yq, yx, yB, yD, yH, yJ, yN, yP, yT, yV, yZ, y1
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = y5, y7, zb, zd, zh, zj, zq, zu, zw, zA, zC, zG, zI, zM, zO, zS
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = zU, zY, z0, z4, z6, Aa, Ac, Aj, An, Ap, At, Av, Az, AB, AF, AH
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = AL, AN, AR, AT, AX, AZ, A3, A5, A9, Bb, Bf, Bh, Bl, Bn, Br, Bt
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Bx, Bz, BD, BF, BJ, BL, BP, BR, BV, BX, B1, B3, B7, B9, Cd, Cf
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Cj, Cl, Cp, Cr, Cv, Cx, CE, CL, CS, CW, CY, C2, C4, C8, Da, De
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Dg, Dk, Dm, Dt, Dx, Dz, DD, DF, DJ, DL, DP, DR, DV, DX, D1, D3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = D7, D9, Ed, Ef, Em, Et, EA, EH, EO, ES, EU, E1, E8, Ff, Fm, Ft
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = FA, FH, FO, FV, F2, F9, Gg, Gn, Gu, GB, GI, GP, GW, G3, Ha, Hh
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ho, Hv, HC, HJ, HQ, HX, H1, H3, Ia, Ih, Io, Iv, IC, IJ, IQ, IX
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = I4, Jb, Ji, Jp, Jw, JD, JK, JO, JQ, JU, JW, J0, J2, J6, J8, Kc
	_, _, _, _, _, _, _, _, _ = Ke, Ki, Kk, Ko, Kq, Ku, Kw, KA, KC
	ub = 0
	fk = *(*float64)(unsafe.Add(a, _consts[88]))
	b = *(*int32)(unsafe.Add(a, _consts[89]))
	uc = *(*int32)(unsafe.Add(a, _consts[90]))
	if uc != 0 {
		goto dB
	}
	Fn2547(m, fk, b)
	a = m.M
bV:
	uh = 0
	rB = *(*int32)(unsafe.Add(a, _consts[96]))
	if rB == uh {
		goto a
	}
	fl = base.F64_convert_i32_u(rB)
	hZ = 7
	ui = *(*int32)(unsafe.Add(a, _consts[90]))
	if ui != 0 {
		goto dC
	}
	Fn2547(m, fl, hZ)
	a = m.M
a:
	uo = 0
	fm = *(*float64)(unsafe.Add(a, _consts[68]))
	e = *(*int32)(unsafe.Add(a, _consts[67]))
	up = *(*int32)(unsafe.Add(a, _consts[90]))
	if up != 0 {
		goto dD
	}
	Fn2547(m, fm, e)
	a = m.M
bW:
	uu = 0
	fn = *(*float64)(unsafe.Add(a, _consts[97]))
	g = *(*int32)(unsafe.Add(a, _consts[98]))
	uv = *(*int32)(unsafe.Add(a, _consts[90]))
	if uv != 0 {
		goto dE
	}
	Fn2547(m, fn, g)
	a = m.M
bX:
	uA = 0
	fo = *(*float64)(unsafe.Add(a, _consts[99]))
	i = *(*int32)(unsafe.Add(a, _consts[100]))
	uB = *(*int32)(unsafe.Add(a, _consts[90]))
	if uB != 0 {
		goto dF
	}
	Fn2547(m, fo, i)
	a = m.M
bY:
	uG = 0
	rF = *(*int32)(unsafe.Add(a, _consts[101]))
	if rF == uG {
		goto b
	}
	fp = base.F64_convert_i32_u(rF)
	id = 7
	uH = *(*int32)(unsafe.Add(a, _consts[90]))
	if uH != 0 {
		goto dG
	}
	Fn2547(m, fp, id)
	a = m.M
b:
	uN = 0
	fq = *(*float64)(unsafe.Add(a, _consts[102]))
	l = *(*int32)(unsafe.Add(a, _consts[103]))
	uO = *(*int32)(unsafe.Add(a, _consts[90]))
	if uO != 0 {
		goto dH
	}
	Fn2547(m, fq, l)
	a = m.M
bZ:
	uT = 0
	fr = *(*float64)(unsafe.Add(a, _consts[104]))
	o = *(*int32)(unsafe.Add(a, _consts[105]))
	uU = *(*int32)(unsafe.Add(a, _consts[90]))
	if uU != 0 {
		goto dI
	}
	Fn2547(m, fr, o)
	a = m.M
b0:
	uZ = 0
	fs = *(*float64)(unsafe.Add(a, _consts[106]))
	q = *(*int32)(unsafe.Add(a, _consts[107]))
	u0 = *(*int32)(unsafe.Add(a, _consts[90]))
	if u0 != 0 {
		goto dJ
	}
	Fn2547(m, fs, q)
	a = m.M
b1:
	u5 = 0
	ft = *(*float64)(unsafe.Add(a, _consts[108]))
	s = *(*int32)(unsafe.Add(a, _consts[109]))
	u6 = *(*int32)(unsafe.Add(a, _consts[90]))
	if u6 != 0 {
		goto dK
	}
	Fn2547(m, ft, s)
	a = m.M
b2:
	vb = 0
	fu = *(*float64)(unsafe.Add(a, _consts[110]))
	u = *(*int32)(unsafe.Add(a, _consts[111]))
	vc = *(*int32)(unsafe.Add(a, _consts[90]))
	if vc != 0 {
		goto dL
	}
	Fn2547(m, fu, u)
	a = m.M
b3:
	vh = 0
	fv = *(*float64)(unsafe.Add(a, _consts[112]))
	w = *(*int32)(unsafe.Add(a, _consts[113]))
	vi = *(*int32)(unsafe.Add(a, _consts[90]))
	if vi != 0 {
		goto dM
	}
	Fn2547(m, fv, w)
	a = m.M
b4:
	vn = 0
	fw = *(*float64)(unsafe.Add(a, _consts[114]))
	y = *(*int32)(unsafe.Add(a, _consts[115]))
	vo = *(*int32)(unsafe.Add(a, _consts[90]))
	if vo != 0 {
		goto dN
	}
	Fn2547(m, fw, y)
	a = m.M
b5:
	vt = 0
	fx = *(*float64)(unsafe.Add(a, _consts[116]))
	A = *(*int32)(unsafe.Add(a, _consts[117]))
	vu = *(*int32)(unsafe.Add(a, _consts[90]))
	if vu != 0 {
		goto dO
	}
	Fn2547(m, fx, A)
	a = m.M
b6:
	vz = 0
	fy = *(*float64)(unsafe.Add(a, _consts[118]))
	C = *(*int32)(unsafe.Add(a, _consts[119]))
	vA = *(*int32)(unsafe.Add(a, _consts[90]))
	if vA != 0 {
		goto dP
	}
	Fn2547(m, fy, C)
	a = m.M
b7:
	vF = 0
	fz = *(*float64)(unsafe.Add(a, _consts[120]))
	E = *(*int32)(unsafe.Add(a, _consts[121]))
	vG = *(*int32)(unsafe.Add(a, _consts[90]))
	if vG != 0 {
		goto dQ
	}
	Fn2547(m, fz, E)
	a = m.M
b8:
	vL = 0
	fA = *(*float64)(unsafe.Add(a, _consts[122]))
	G = *(*int32)(unsafe.Add(a, _consts[123]))
	vM = *(*int32)(unsafe.Add(a, _consts[90]))
	if vM != 0 {
		goto dR
	}
	Fn2547(m, fA, G)
	a = m.M
b9:
	vR = 0
	fB = *(*float64)(unsafe.Add(a, _consts[124]))
	I = *(*int32)(unsafe.Add(a, _consts[125]))
	vS = *(*int32)(unsafe.Add(a, _consts[90]))
	if vS != 0 {
		goto dS
	}
	Fn2547(m, fB, I)
	a = m.M
ca:
	vX = 0
	fC = *(*float64)(unsafe.Add(a, _consts[126]))
	K = *(*int32)(unsafe.Add(a, _consts[127]))
	vY = *(*int32)(unsafe.Add(a, _consts[90]))
	if vY != 0 {
		goto dT
	}
	Fn2547(m, fC, K)
	a = m.M
cb:
	v3 = 0
	fD = *(*float64)(unsafe.Add(a, _consts[128]))
	N = *(*int32)(unsafe.Add(a, _consts[129]))
	v4 = *(*int32)(unsafe.Add(a, _consts[90]))
	if v4 != 0 {
		goto dU
	}
	Fn2547(m, fD, N)
	a = m.M
cc:
	v9 = 0
	fE = *(*float64)(unsafe.Add(a, _consts[130]))
	P = *(*int32)(unsafe.Add(a, _consts[131]))
	wa = *(*int32)(unsafe.Add(a, _consts[90]))
	if wa != 0 {
		goto dV
	}
	Fn2547(m, fE, P)
	a = m.M
cd:
	wf = 0
	fF = *(*float64)(unsafe.Add(a, _consts[132]))
	R = *(*int32)(unsafe.Add(a, _consts[133]))
	wg = *(*int32)(unsafe.Add(a, _consts[90]))
	if wg != 0 {
		goto dW
	}
	Fn2547(m, fF, R)
	a = m.M
ce:
	wl = 0
	fG = *(*float64)(unsafe.Add(a, _consts[134]))
	T = *(*int32)(unsafe.Add(a, _consts[135]))
	wm = *(*int32)(unsafe.Add(a, _consts[90]))
	if wm != 0 {
		goto dX
	}
	Fn2547(m, fG, T)
	a = m.M
cf:
	wr = 0
	fH = *(*float64)(unsafe.Add(a, _consts[62]))
	V = *(*int32)(unsafe.Add(a, _consts[61]))
	ws = *(*int32)(unsafe.Add(a, _consts[90]))
	if ws != 0 {
		goto dY
	}
	Fn2547(m, fH, V)
	a = m.M
cg:
	wx = 0
	fI = *(*float64)(unsafe.Add(a, _consts[136]))
	X = *(*int32)(unsafe.Add(a, _consts[137]))
	wy = *(*int32)(unsafe.Add(a, _consts[90]))
	if wy != 0 {
		goto dZ
	}
	Fn2547(m, fI, X)
	a = m.M
ch:
	wD = 0
	fJ = *(*float64)(unsafe.Add(a, _consts[138]))
	Z = *(*int32)(unsafe.Add(a, _consts[139]))
	wE = *(*int32)(unsafe.Add(a, _consts[90]))
	if wE != 0 {
		goto d0
	}
	Fn2547(m, fJ, Z)
	a = m.M
ci:
	wJ = 0
	fK = *(*float64)(unsafe.Add(a, _consts[140]))
	ab = *(*int32)(unsafe.Add(a, _consts[141]))
	wK = *(*int32)(unsafe.Add(a, _consts[90]))
	if wK != 0 {
		goto d1
	}
	Fn2547(m, fK, ab)
	a = m.M
cj:
	wP = 0
	fL = *(*float64)(unsafe.Add(a, _consts[142]))
	ad = *(*int32)(unsafe.Add(a, _consts[143]))
	wQ = *(*int32)(unsafe.Add(a, _consts[90]))
	if wQ != 0 {
		goto d2
	}
	Fn2547(m, fL, ad)
	a = m.M
ck:
	wV = 0
	fM = *(*float64)(unsafe.Add(a, _consts[144]))
	af = *(*int32)(unsafe.Add(a, _consts[145]))
	wW = *(*int32)(unsafe.Add(a, _consts[90]))
	if wW != 0 {
		goto d3
	}
	Fn2547(m, fM, af)
	a = m.M
cl:
	w1 = 0
	fN = *(*float64)(unsafe.Add(a, _consts[146]))
	ah = *(*int32)(unsafe.Add(a, _consts[147]))
	w2 = *(*int32)(unsafe.Add(a, _consts[90]))
	if w2 != 0 {
		goto d4
	}
	Fn2547(m, fN, ah)
	a = m.M
cm:
	w7 = 0
	fO = *(*float64)(unsafe.Add(a, _consts[148]))
	aj = *(*int32)(unsafe.Add(a, _consts[149]))
	w8 = *(*int32)(unsafe.Add(a, _consts[90]))
	if w8 != 0 {
		goto d5
	}
	Fn2547(m, fO, aj)
	a = m.M
cn:
	xd = 0
	fP = *(*float64)(unsafe.Add(a, _consts[150]))
	al = *(*int32)(unsafe.Add(a, _consts[151]))
	xe = *(*int32)(unsafe.Add(a, _consts[90]))
	if xe != 0 {
		goto d6
	}
	Fn2547(m, fP, al)
	a = m.M
co:
	xj = 0
	fQ = *(*float64)(unsafe.Add(a, _consts[37]))
	an = *(*int32)(unsafe.Add(a, _consts[38]))
	xk = *(*int32)(unsafe.Add(a, _consts[90]))
	if xk != 0 {
		goto d7
	}
	Fn2547(m, fQ, an)
	a = m.M
cp:
	xp = 0
	fR = *(*float64)(unsafe.Add(a, _consts[44]))
	ap = *(*int32)(unsafe.Add(a, _consts[45]))
	xq = *(*int32)(unsafe.Add(a, _consts[90]))
	if xq != 0 {
		goto d8
	}
	Fn2547(m, fR, ap)
	a = m.M
cq:
	xv = 0
	fS = *(*float64)(unsafe.Add(a, _consts[152]))
	ar = *(*int32)(unsafe.Add(a, _consts[153]))
	xw = *(*int32)(unsafe.Add(a, _consts[90]))
	if xw != 0 {
		goto d9
	}
	Fn2547(m, fS, ar)
	a = m.M
cr:
	xB = 0
	fT = *(*float64)(unsafe.Add(a, _consts[60]))
	at = *(*int32)(unsafe.Add(a, _consts[59]))
	xC = *(*int32)(unsafe.Add(a, _consts[90]))
	if xC != 0 {
		goto ea
	}
	Fn2547(m, fT, at)
	a = m.M
cs:
	xH = 0
	fU = *(*float64)(unsafe.Add(a, _consts[70]))
	av = *(*int32)(unsafe.Add(a, _consts[69]))
	xI = *(*int32)(unsafe.Add(a, _consts[90]))
	if xI != 0 {
		goto eb
	}
	Fn2547(m, fU, av)
	a = m.M
ct:
	xN = 0
	fV = *(*float64)(unsafe.Add(a, _consts[79]))
	ax = *(*int32)(unsafe.Add(a, _consts[78]))
	xO = *(*int32)(unsafe.Add(a, _consts[90]))
	if xO != 0 {
		goto ec
	}
	Fn2547(m, fV, ax)
	a = m.M
cu:
	xT = 0
	fW = *(*float64)(unsafe.Add(a, _consts[54]))
	az = *(*int32)(unsafe.Add(a, _consts[53]))
	xU = *(*int32)(unsafe.Add(a, _consts[90]))
	if xU != 0 {
		goto ed
	}
	Fn2547(m, fW, az)
	a = m.M
cv:
	xZ = 0
	fX = *(*float64)(unsafe.Add(a, _consts[43]))
	aB = *(*int32)(unsafe.Add(a, _consts[42]))
	x0 = *(*int32)(unsafe.Add(a, _consts[90]))
	if x0 != 0 {
		goto ee
	}
	Fn2547(m, fX, aB)
	a = m.M
cw:
	x5 = 0
	fY = *(*float64)(unsafe.Add(a, _consts[154]))
	aD = *(*int32)(unsafe.Add(a, _consts[155]))
	x6 = *(*int32)(unsafe.Add(a, _consts[90]))
	if x6 != 0 {
		goto ef
	}
	Fn2547(m, fY, aD)
	a = m.M
cx:
	yb = 0
	fZ = *(*float64)(unsafe.Add(a, _consts[156]))
	aF = *(*int32)(unsafe.Add(a, _consts[157]))
	yc = *(*int32)(unsafe.Add(a, _consts[90]))
	if yc != 0 {
		goto eg
	}
	Fn2547(m, fZ, aF)
	a = m.M
cy:
	yh = 0
	sg = *(*int32)(unsafe.Add(a, _consts[158]))
	if sg == yh {
		goto c
	}
	f0 = base.F64_convert_i32_u(sg)
	j3 = 7
	yi = *(*int32)(unsafe.Add(a, _consts[90]))
	if yi != 0 {
		goto eh
	}
	Fn2547(m, f0, j3)
	a = m.M
c:
	yo = 0
	f1 = *(*float64)(unsafe.Add(a, _consts[56]))
	aI = *(*int32)(unsafe.Add(a, _consts[55]))
	yp = *(*int32)(unsafe.Add(a, _consts[90]))
	if yp != 0 {
		goto ei
	}
	Fn2547(m, f1, aI)
	a = m.M
cz:
	yu = 0
	si = *(*int32)(unsafe.Add(a, _consts[159]))
	if si == yu {
		goto d
	}
	f2 = base.F64_convert_i32_u(si)
	kb = 6
	yv = *(*int32)(unsafe.Add(a, _consts[90]))
	if yv != 0 {
		goto ej
	}
	Fn2547(m, f2, kb)
	a = m.M
d:
	yB = 0
	f3 = *(*float64)(unsafe.Add(a, _consts[58]))
	aL = *(*int32)(unsafe.Add(a, _consts[57]))
	yC = *(*int32)(unsafe.Add(a, _consts[90]))
	if yC != 0 {
		goto ek
	}
	Fn2547(m, f3, aL)
	a = m.M
cA:
	yH = 0
	f4 = *(*float64)(unsafe.Add(a, _consts[81]))
	aN = *(*int32)(unsafe.Add(a, _consts[80]))
	yI = *(*int32)(unsafe.Add(a, _consts[90]))
	if yI != 0 {
		goto el
	}
	Fn2547(m, f4, aN)
	a = m.M
cB:
	yN = 0
	f5 = *(*float64)(unsafe.Add(a, _consts[160]))
	aP = *(*int32)(unsafe.Add(a, _consts[161]))
	yO = *(*int32)(unsafe.Add(a, _consts[90]))
	if yO != 0 {
		goto em
	}
	Fn2547(m, f5, aP)
	a = m.M
cC:
	yT = 0
	f6 = *(*float64)(unsafe.Add(a, _consts[162]))
	aR = *(*int32)(unsafe.Add(a, _consts[163]))
	yU = *(*int32)(unsafe.Add(a, _consts[90]))
	if yU != 0 {
		goto en
	}
	Fn2547(m, f6, aR)
	a = m.M
cD:
	yZ = 0
	f7 = *(*float64)(unsafe.Add(a, _consts[164]))
	aT = *(*int32)(unsafe.Add(a, _consts[165]))
	y0 = *(*int32)(unsafe.Add(a, _consts[90]))
	if y0 != 0 {
		goto eo
	}
	Fn2547(m, f7, aT)
	a = m.M
cE:
	y5 = 0
	f8 = *(*float64)(unsafe.Add(a, _consts[166]))
	aV = *(*int32)(unsafe.Add(a, _consts[167]))
	y6 = *(*int32)(unsafe.Add(a, _consts[90]))
	if y6 != 0 {
		goto ep
	}
	Fn2547(m, f8, aV)
	a = m.M
cF:
	zb = 0
	f9 = *(*float64)(unsafe.Add(a, _consts[48]))
	aX = *(*int32)(unsafe.Add(a, _consts[47]))
	zc = *(*int32)(unsafe.Add(a, _consts[90]))
	if zc != 0 {
		goto eq
	}
	Fn2547(m, f9, aX)
	a = m.M
cG:
	zh = 0
	ga = *(*float64)(unsafe.Add(a, _consts[49]))
	aZ = *(*int32)(unsafe.Add(a, _consts[50]))
	zi = *(*int32)(unsafe.Add(a, _consts[90]))
	if zi != 0 {
		goto er
	}
	Fn2547(m, ga, aZ)
	a = m.M
cH:
	zn = 0
	sr = *(*int32)(unsafe.Add(a, _consts[168]))
	if sr == zn {
		goto e
	}
	gb = base.F64_convert_i32_u(sr)
	kE = 7
	zo = *(*int32)(unsafe.Add(a, _consts[90]))
	if zo != 0 {
		goto es
	}
	Fn2547(m, gb, kE)
	a = m.M
e:
	zu = 0
	gc = *(*float64)(unsafe.Add(a, _consts[169]))
	a2 = *(*int32)(unsafe.Add(a, _consts[170]))
	zv = *(*int32)(unsafe.Add(a, _consts[90]))
	if zv != 0 {
		goto et
	}
	Fn2547(m, gc, a2)
	a = m.M
cI:
	zA = 0
	gd = *(*float64)(unsafe.Add(a, _consts[74]))
	a4 = *(*int32)(unsafe.Add(a, _consts[73]))
	zB = *(*int32)(unsafe.Add(a, _consts[90]))
	if zB != 0 {
		goto eu
	}
	Fn2547(m, gd, a4)
	a = m.M
cJ:
	zG = 0
	ge = *(*float64)(unsafe.Add(a, _consts[76]))
	a6 = *(*int32)(unsafe.Add(a, _consts[75]))
	zH = *(*int32)(unsafe.Add(a, _consts[90]))
	if zH != 0 {
		goto ev
	}
	Fn2547(m, ge, a6)
	a = m.M
cK:
	zM = 0
	gf = *(*float64)(unsafe.Add(a, _consts[72]))
	a8 = *(*int32)(unsafe.Add(a, _consts[71]))
	zN = *(*int32)(unsafe.Add(a, _consts[90]))
	if zN != 0 {
		goto ew
	}
	Fn2547(m, gf, a8)
	a = m.M
cL:
	zS = 0
	gg = *(*float64)(unsafe.Add(a, _consts[64]))
	ba = *(*int32)(unsafe.Add(a, _consts[63]))
	zT = *(*int32)(unsafe.Add(a, _consts[90]))
	if zT != 0 {
		goto ex
	}
	Fn2547(m, gg, ba)
	a = m.M
cM:
	zY = 0
	gh = *(*float64)(unsafe.Add(a, _consts[66]))
	bc = *(*int32)(unsafe.Add(a, _consts[65]))
	zZ = *(*int32)(unsafe.Add(a, _consts[90]))
	if zZ != 0 {
		goto ey
	}
	Fn2547(m, gh, bc)
	a = m.M
cN:
	z4 = 0
	gi = *(*float64)(unsafe.Add(a, _consts[171]))
	be = *(*int32)(unsafe.Add(a, _consts[172]))
	z5 = *(*int32)(unsafe.Add(a, _consts[90]))
	if z5 != 0 {
		goto ez
	}
	Fn2547(m, gi, be)
	a = m.M
cO:
	Aa = 0
	gj = *(*float64)(unsafe.Add(a, _consts[173]))
	bg = *(*int32)(unsafe.Add(a, _consts[174]))
	Ab = *(*int32)(unsafe.Add(a, _consts[90]))
	if Ab != 0 {
		goto eA
	}
	Fn2547(m, gj, bg)
	a = m.M
cP:
	Ag = 0
	sA = *(*int32)(unsafe.Add(a, _consts[175]))
	if sA == Ag {
		goto f
	}
	gk = base.F64_convert_i32_u(sA)
	k7 = 7
	Ah = *(*int32)(unsafe.Add(a, _consts[90]))
	if Ah != 0 {
		goto eB
	}
	Fn2547(m, gk, k7)
	a = m.M
f:
	An = 0
	gl = *(*float64)(unsafe.Add(a, _consts[176]))
	bj = *(*int32)(unsafe.Add(a, _consts[177]))
	Ao = *(*int32)(unsafe.Add(a, _consts[90]))
	if Ao != 0 {
		goto eC
	}
	Fn2547(m, gl, bj)
	a = m.M
cQ:
	At = 0
	gm = *(*float64)(unsafe.Add(a, _consts[178]))
	bl = *(*int32)(unsafe.Add(a, _consts[179]))
	Au = *(*int32)(unsafe.Add(a, _consts[90]))
	if Au != 0 {
		goto eD
	}
	Fn2547(m, gm, bl)
	a = m.M
cR:
	Az = 0
	gn = *(*float64)(unsafe.Add(a, _consts[180]))
	bn = *(*int32)(unsafe.Add(a, _consts[181]))
	AA = *(*int32)(unsafe.Add(a, _consts[90]))
	if AA != 0 {
		goto eE
	}
	Fn2547(m, gn, bn)
	a = m.M
cS:
	AF = 0
	gp = *(*float64)(unsafe.Add(a, _consts[182]))
	bp = *(*int32)(unsafe.Add(a, _consts[183]))
	AG = *(*int32)(unsafe.Add(a, _consts[90]))
	if AG != 0 {
		goto eF
	}
	Fn2547(m, gp, bp)
	a = m.M
cT:
	AL = 0
	gq = *(*float64)(unsafe.Add(a, _consts[184]))
	br = *(*int32)(unsafe.Add(a, _consts[185]))
	AM = *(*int32)(unsafe.Add(a, _consts[90]))
	if AM != 0 {
		goto eG
	}
	Fn2547(m, gq, br)
	a = m.M
cU:
	AR = 0
	gr = *(*float64)(unsafe.Add(a, _consts[186]))
	bt = *(*int32)(unsafe.Add(a, _consts[187]))
	AS = *(*int32)(unsafe.Add(a, _consts[90]))
	if AS != 0 {
		goto eH
	}
	Fn2547(m, gr, bt)
	a = m.M
cV:
	AX = 0
	gs = *(*float64)(unsafe.Add(a, _consts[188]))
	bv = *(*int32)(unsafe.Add(a, _consts[189]))
	AY = *(*int32)(unsafe.Add(a, _consts[90]))
	if AY != 0 {
		goto eI
	}
	Fn2547(m, gs, bv)
	a = m.M
cW:
	A3 = 0
	gt = *(*float64)(unsafe.Add(a, _consts[190]))
	bx = *(*int32)(unsafe.Add(a, _consts[191]))
	A4 = *(*int32)(unsafe.Add(a, _consts[90]))
	if A4 != 0 {
		goto eJ
	}
	Fn2547(m, gt, bx)
	a = m.M
cX:
	A9 = 0
	gu = *(*float64)(unsafe.Add(a, _consts[192]))
	bz = *(*int32)(unsafe.Add(a, _consts[193]))
	Ba = *(*int32)(unsafe.Add(a, _consts[90]))
	if Ba != 0 {
		goto eK
	}
	Fn2547(m, gu, bz)
	a = m.M
cY:
	Bf = 0
	gv = *(*float64)(unsafe.Add(a, _consts[194]))
	bB = *(*int32)(unsafe.Add(a, _consts[195]))
	Bg = *(*int32)(unsafe.Add(a, _consts[90]))
	if Bg != 0 {
		goto eL
	}
	Fn2547(m, gv, bB)
	a = m.M
cZ:
	Bl = 0
	gw = *(*float64)(unsafe.Add(a, _consts[196]))
	bD = *(*int32)(unsafe.Add(a, _consts[197]))
	Bm = *(*int32)(unsafe.Add(a, _consts[90]))
	if Bm != 0 {
		goto eM
	}
	Fn2547(m, gw, bD)
	a = m.M
c0:
	Br = 0
	gx = *(*float64)(unsafe.Add(a, _consts[198]))
	bF = *(*int32)(unsafe.Add(a, _consts[199]))
	Bs = *(*int32)(unsafe.Add(a, _consts[90]))
	if Bs != 0 {
		goto eN
	}
	Fn2547(m, gx, bF)
	a = m.M
c1:
	Bx = 0
	gy = *(*float64)(unsafe.Add(a, _consts[200]))
	bH = *(*int32)(unsafe.Add(a, _consts[201]))
	By = *(*int32)(unsafe.Add(a, _consts[90]))
	if By != 0 {
		goto eO
	}
	Fn2547(m, gy, bH)
	a = m.M
c2:
	BD = 0
	gz = *(*float64)(unsafe.Add(a, _consts[202]))
	bJ = *(*int32)(unsafe.Add(a, _consts[203]))
	BE = *(*int32)(unsafe.Add(a, _consts[90]))
	if BE != 0 {
		goto eP
	}
	Fn2547(m, gz, bJ)
	a = m.M
c3:
	BJ = 0
	gA = *(*float64)(unsafe.Add(a, _consts[204]))
	bL = *(*int32)(unsafe.Add(a, _consts[205]))
	BK = *(*int32)(unsafe.Add(a, _consts[90]))
	if BK != 0 {
		goto eQ
	}
	Fn2547(m, gA, bL)
	a = m.M
c4:
	BP = 0
	gB = *(*float64)(unsafe.Add(a, _consts[206]))
	bN = *(*int32)(unsafe.Add(a, _consts[207]))
	BQ = *(*int32)(unsafe.Add(a, _consts[90]))
	if BQ != 0 {
		goto eR
	}
	Fn2547(m, gB, bN)
	a = m.M
c5:
	BV = 0
	gC = *(*float64)(unsafe.Add(a, _consts[208]))
	bP = *(*int32)(unsafe.Add(a, _consts[209]))
	BW = *(*int32)(unsafe.Add(a, _consts[90]))
	if BW != 0 {
		goto eS
	}
	Fn2547(m, gC, bP)
	a = m.M
c6:
	B1 = 0
	gD = *(*float64)(unsafe.Add(a, _consts[210]))
	bR = *(*int32)(unsafe.Add(a, _consts[211]))
	B2 = *(*int32)(unsafe.Add(a, _consts[90]))
	if B2 != 0 {
		goto eT
	}
	Fn2547(m, gD, bR)
	a = m.M
c7:
	B7 = 0
	gE = *(*float64)(unsafe.Add(a, _consts[212]))
	bT = *(*int32)(unsafe.Add(a, _consts[213]))
	B8 = *(*int32)(unsafe.Add(a, _consts[90]))
	if B8 != 0 {
		goto eU
	}
	Fn2547(m, gE, bT)
	a = m.M
c8:
	Cd = 0
	gF = *(*float64)(unsafe.Add(a, _consts[214]))
	bV = *(*int32)(unsafe.Add(a, _consts[215]))
	Ce = *(*int32)(unsafe.Add(a, _consts[90]))
	if Ce != 0 {
		goto eV
	}
	Fn2547(m, gF, bV)
	a = m.M
c9:
	Cj = 0
	gG = *(*float64)(unsafe.Add(a, _consts[216]))
	bX = *(*int32)(unsafe.Add(a, _consts[217]))
	Ck = *(*int32)(unsafe.Add(a, _consts[90]))
	if Ck != 0 {
		goto eW
	}
	Fn2547(m, gG, bX)
	a = m.M
da:
	Cp = 0
	gH = *(*float64)(unsafe.Add(a, _consts[218]))
	bZ = *(*int32)(unsafe.Add(a, _consts[219]))
	Cq = *(*int32)(unsafe.Add(a, _consts[90]))
	if Cq != 0 {
		goto eX
	}
	Fn2547(m, gH, bZ)
	a = m.M
db:
	Cv = 0
	gI = *(*float64)(unsafe.Add(a, _consts[220]))
	b1 = *(*int32)(unsafe.Add(a, _consts[221]))
	Cw = *(*int32)(unsafe.Add(a, _consts[90]))
	if Cw != 0 {
		goto eY
	}
	Fn2547(m, gI, b1)
	a = m.M
dc:
	CB = 0
	sY = *(*int32)(unsafe.Add(a, _consts[222]))
	if sY == CB {
		goto g
	}
	gJ = base.F64_convert_i32_u(sY)
	mj = 7
	CC = *(*int32)(unsafe.Add(a, _consts[90]))
	if CC != 0 {
		goto eZ
	}
	Fn2547(m, gJ, mj)
	a = m.M
g:
	CI = 0
	sZ = *(*int32)(unsafe.Add(a, _consts[223]))
	if sZ == CI {
		goto h
	}
	gK = base.F64_convert_i32_u(sZ)
	mo = 6
	CJ = *(*int32)(unsafe.Add(a, _consts[90]))
	if CJ != 0 {
		goto e0
	}
	Fn2547(m, gK, mo)
	a = m.M
h:
	CP = 0
	s0 = *(*int32)(unsafe.Add(a, _consts[224]))
	if s0 == CP {
		goto i
	}
	gL = base.F64_convert_i32_u(s0)
	mt = 6
	CQ = *(*int32)(unsafe.Add(a, _consts[90]))
	if CQ != 0 {
		goto e1
	}
	Fn2547(m, gL, mt)
	a = m.M
i:
	CW = 0
	gM = *(*float64)(unsafe.Add(a, _consts[225]))
	b6 = *(*int32)(unsafe.Add(a, _consts[226]))
	CX = *(*int32)(unsafe.Add(a, _consts[90]))
	if CX != 0 {
		goto e2
	}
	Fn2547(m, gM, b6)
	a = m.M
dd:
	C2 = 0
	gN = *(*float64)(unsafe.Add(a, _consts[227]))
	b8 = *(*int32)(unsafe.Add(a, _consts[228]))
	C3 = *(*int32)(unsafe.Add(a, _consts[90]))
	if C3 != 0 {
		goto e3
	}
	Fn2547(m, gN, b8)
	a = m.M
de:
	C8 = 0
	gO = *(*float64)(unsafe.Add(a, _consts[229]))
	ca = *(*int32)(unsafe.Add(a, _consts[230]))
	C9 = *(*int32)(unsafe.Add(a, _consts[90]))
	if C9 != 0 {
		goto e4
	}
	Fn2547(m, gO, ca)
	a = m.M
df:
	De = 0
	gP = *(*float64)(unsafe.Add(a, _consts[231]))
	cc = *(*int32)(unsafe.Add(a, _consts[232]))
	Df = *(*int32)(unsafe.Add(a, _consts[90]))
	if Df != 0 {
		goto e5
	}
	Fn2547(m, gP, cc)
	a = m.M
dg:
	Dk = 0
	gQ = *(*float64)(unsafe.Add(a, _consts[233]))
	ce = *(*int32)(unsafe.Add(a, _consts[234]))
	Dl = *(*int32)(unsafe.Add(a, _consts[90]))
	if Dl != 0 {
		goto e6
	}
	Fn2547(m, gQ, ce)
	a = m.M
dh:
	Dq = 0
	s6 = *(*int32)(unsafe.Add(a, _consts[87]))
	if s6 == Dq {
		goto j
	}
	gR = base.F64_convert_i32_u(s6)
	mN = 6
	Dr = *(*int32)(unsafe.Add(a, _consts[90]))
	if Dr != 0 {
		goto e7
	}
	Fn2547(m, gR, mN)
	a = m.M
j:
	Dx = 0
	gS = *(*float64)(unsafe.Add(a, _consts[235]))
	ch = *(*int32)(unsafe.Add(a, _consts[236]))
	Dy = *(*int32)(unsafe.Add(a, _consts[90]))
	if Dy != 0 {
		goto e8
	}
	Fn2547(m, gS, ch)
	a = m.M
di:
	DD = 0
	gT = *(*float64)(unsafe.Add(a, _consts[237]))
	cj = *(*int32)(unsafe.Add(a, _consts[238]))
	DE = *(*int32)(unsafe.Add(a, _consts[90]))
	if DE != 0 {
		goto e9
	}
	Fn2547(m, gT, cj)
	a = m.M
dj:
	DJ = 0
	gU = *(*float64)(unsafe.Add(a, _consts[239]))
	cl = *(*int32)(unsafe.Add(a, _consts[240]))
	DK = *(*int32)(unsafe.Add(a, _consts[90]))
	if DK != 0 {
		goto fa
	}
	Fn2547(m, gU, cl)
	a = m.M
dk:
	DP = 0
	gV = *(*float64)(unsafe.Add(a, _consts[241]))
	cn = *(*int32)(unsafe.Add(a, _consts[242]))
	DQ = *(*int32)(unsafe.Add(a, _consts[90]))
	if DQ != 0 {
		goto fb
	}
	Fn2547(m, gV, cn)
	a = m.M
dl:
	DV = 0
	gW = *(*float64)(unsafe.Add(a, _consts[82]))
	cp = *(*int32)(unsafe.Add(a, _consts[83]))
	DW = *(*int32)(unsafe.Add(a, _consts[90]))
	if DW != 0 {
		goto fc
	}
	Fn2547(m, gW, cp)
	a = m.M
dm:
	D1 = 0
	gX = *(*float64)(unsafe.Add(a, _consts[243]))
	cr = *(*int32)(unsafe.Add(a, _consts[244]))
	D2 = *(*int32)(unsafe.Add(a, _consts[90]))
	if D2 != 0 {
		goto fd
	}
	Fn2547(m, gX, cr)
	a = m.M
dn:
	D7 = 0
	gY = *(*float64)(unsafe.Add(a, _consts[245]))
	ct = *(*int32)(unsafe.Add(a, _consts[246]))
	D8 = *(*int32)(unsafe.Add(a, _consts[90]))
	if D8 != 0 {
		goto fe
	}
	Fn2547(m, gY, ct)
	a = m.M
do:
	Ed = 0
	gZ = *(*float64)(unsafe.Add(a, _consts[247]))
	cv = *(*int32)(unsafe.Add(a, _consts[248]))
	Ee = *(*int32)(unsafe.Add(a, _consts[90]))
	if Ee != 0 {
		goto ff
	}
	Fn2547(m, gZ, cv)
	a = m.M
dp:
	Ej = 0
	tf = *(*int32)(unsafe.Add(a, _consts[249]))
	if tf == Ej {
		goto k
	}
	g0 = base.F64_convert_i32_u(tf)
	ng = 7
	Ek = *(*int32)(unsafe.Add(a, _consts[90]))
	if Ek != 0 {
		goto fg
	}
	Fn2547(m, g0, ng)
	a = m.M
k:
	Eq = 0
	tg = *(*int32)(unsafe.Add(a, _consts[250]))
	if tg == Eq {
		goto l
	}
	g1 = base.F64_convert_i32_u(tg)
	nl = 6
	Er = *(*int32)(unsafe.Add(a, _consts[90]))
	if Er != 0 {
		goto fh
	}
	Fn2547(m, g1, nl)
	a = m.M
l:
	Ex = 0
	th = *(*int32)(unsafe.Add(a, _consts[251]))
	if th == Ex {
		goto m
	}
	g2 = base.F64_convert_i32_u(th)
	nq = 6
	Ey = *(*int32)(unsafe.Add(a, _consts[90]))
	if Ey != 0 {
		goto fi
	}
	Fn2547(m, g2, nq)
	a = m.M
m:
	EE = 0
	ti = *(*int32)(unsafe.Add(a, _consts[252]))
	if ti == EE {
		goto n
	}
	g3 = base.F64_convert_i32_u(ti)
	nv = 6
	EF = *(*int32)(unsafe.Add(a, _consts[90]))
	if EF != 0 {
		goto fj
	}
	Fn2547(m, g3, nv)
	a = m.M
n:
	EL = 0
	tj = *(*int32)(unsafe.Add(a, _consts[253]))
	if tj == EL {
		goto o
	}
	g4 = base.F64_convert_i32_u(tj)
	nA = 6
	EM = *(*int32)(unsafe.Add(a, _consts[90]))
	if EM != 0 {
		goto fk
	}
	Fn2547(m, g4, nA)
	a = m.M
o:
	ES = 0
	g5 = *(*float64)(unsafe.Add(a, _consts[254]))
	cC = *(*int32)(unsafe.Add(a, _consts[255]))
	ET = *(*int32)(unsafe.Add(a, _consts[90]))
	if ET != 0 {
		goto fl
	}
	Fn2547(m, g5, cC)
	a = m.M
dq:
	EY = 0
	tl = *(*int32)(unsafe.Add(a, _consts[256]))
	if tl == EY {
		goto p
	}
	g6 = base.F64_convert_i32_u(tl)
	nI = 7
	EZ = *(*int32)(unsafe.Add(a, _consts[90]))
	if EZ != 0 {
		goto fm
	}
	Fn2547(m, g6, nI)
	a = m.M
p:
	E5 = 0
	tm = *(*int32)(unsafe.Add(a, _consts[257]))
	if tm == E5 {
		goto q
	}
	g7 = base.F64_convert_i32_u(tm)
	nN = 7
	E6 = *(*int32)(unsafe.Add(a, _consts[90]))
	if E6 != 0 {
		goto fn
	}
	Fn2547(m, g7, nN)
	a = m.M
q:
	Fc = 0
	tn = *(*int32)(unsafe.Add(a, _consts[258]))
	if tn == Fc {
		goto r
	}
	g8 = base.F64_convert_i32_u(tn)
	nS = 7
	Fd = *(*int32)(unsafe.Add(a, _consts[90]))
	if Fd != 0 {
		goto fo
	}
	Fn2547(m, g8, nS)
	a = m.M
r:
	Fj = 0
	to = *(*int32)(unsafe.Add(a, _consts[259]))
	if to == Fj {
		goto s
	}
	g9 = base.F64_convert_i32_u(to)
	nX = 7
	Fk = *(*int32)(unsafe.Add(a, _consts[90]))
	if Fk != 0 {
		goto fp
	}
	Fn2547(m, g9, nX)
	a = m.M
s:
	Fq = 0
	tp = *(*int32)(unsafe.Add(a, _consts[260]))
	if tp == Fq {
		goto t
	}
	ha = base.F64_convert_i32_u(tp)
	n2 = 7
	Fr = *(*int32)(unsafe.Add(a, _consts[90]))
	if Fr != 0 {
		goto fq
	}
	Fn2547(m, ha, n2)
	a = m.M
t:
	Fx = 0
	tq = *(*int32)(unsafe.Add(a, _consts[261]))
	if tq == Fx {
		goto u
	}
	hb = base.F64_convert_i32_u(tq)
	n7 = 7
	Fy = *(*int32)(unsafe.Add(a, _consts[90]))
	if Fy != 0 {
		goto fr
	}
	Fn2547(m, hb, n7)
	a = m.M
u:
	FE = 0
	tr = *(*int32)(unsafe.Add(a, _consts[262]))
	if tr == FE {
		goto v
	}
	hc = base.F64_convert_i32_u(tr)
	oc = 7
	FF = *(*int32)(unsafe.Add(a, _consts[90]))
	if FF != 0 {
		goto fs
	}
	Fn2547(m, hc, oc)
	a = m.M
v:
	FL = 0
	ts = *(*int32)(unsafe.Add(a, _consts[263]))
	if ts == FL {
		goto w
	}
	hd = base.F64_convert_i32_u(ts)
	oh = 7
	FM = *(*int32)(unsafe.Add(a, _consts[90]))
	if FM != 0 {
		goto ft
	}
	Fn2547(m, hd, oh)
	a = m.M
w:
	FS = 0
	tt = *(*int32)(unsafe.Add(a, _consts[264]))
	if tt == FS {
		goto x
	}
	he = base.F64_convert_i32_u(tt)
	om = 7
	FT = *(*int32)(unsafe.Add(a, _consts[90]))
	if FT != 0 {
		goto fu
	}
	Fn2547(m, he, om)
	a = m.M
x:
	FZ = 0
	tu = *(*int32)(unsafe.Add(a, _consts[265]))
	if tu == FZ {
		goto y
	}
	hf = base.F64_convert_i32_u(tu)
	or = 7
	F0 = *(*int32)(unsafe.Add(a, _consts[90]))
	if F0 != 0 {
		goto fv
	}
	Fn2547(m, hf, or)
	a = m.M
y:
	F6 = 0
	tv = *(*int32)(unsafe.Add(a, _consts[266]))
	if tv == F6 {
		goto z
	}
	hg = base.F64_convert_i32_u(tv)
	ow = 7
	F7 = *(*int32)(unsafe.Add(a, _consts[90]))
	if F7 != 0 {
		goto fw
	}
	Fn2547(m, hg, ow)
	a = m.M
z:
	Gd = 0
	tw = *(*int32)(unsafe.Add(a, _consts[267]))
	if tw == Gd {
		goto A
	}
	hh = base.F64_convert_i32_u(tw)
	oB = 7
	Ge = *(*int32)(unsafe.Add(a, _consts[90]))
	if Ge != 0 {
		goto fx
	}
	Fn2547(m, hh, oB)
	a = m.M
A:
	Gk = 0
	tx = *(*int32)(unsafe.Add(a, _consts[268]))
	if tx == Gk {
		goto B
	}
	hi = base.F64_convert_i32_u(tx)
	oG = 7
	Gl = *(*int32)(unsafe.Add(a, _consts[90]))
	if Gl != 0 {
		goto fy
	}
	Fn2547(m, hi, oG)
	a = m.M
B:
	Gr = 0
	ty = *(*int32)(unsafe.Add(a, _consts[269]))
	if ty == Gr {
		goto C
	}
	hj = base.F64_convert_i32_u(ty)
	oL = 7
	Gs = *(*int32)(unsafe.Add(a, _consts[90]))
	if Gs != 0 {
		goto fz
	}
	Fn2547(m, hj, oL)
	a = m.M
C:
	Gy = 0
	tz = *(*int32)(unsafe.Add(a, _consts[270]))
	if tz == Gy {
		goto D
	}
	hk = base.F64_convert_i32_u(tz)
	oQ = 7
	Gz = *(*int32)(unsafe.Add(a, _consts[90]))
	if Gz != 0 {
		goto fA
	}
	Fn2547(m, hk, oQ)
	a = m.M
D:
	GF = 0
	tA = *(*int32)(unsafe.Add(a, _consts[271]))
	if tA == GF {
		goto E
	}
	hl = base.F64_convert_i32_u(tA)
	oV = 7
	GG = *(*int32)(unsafe.Add(a, _consts[90]))
	if GG != 0 {
		goto fB
	}
	Fn2547(m, hl, oV)
	a = m.M
E:
	GM = 0
	tB = *(*int32)(unsafe.Add(a, _consts[272]))
	if tB == GM {
		goto F
	}
	hm = base.F64_convert_i32_u(tB)
	o0 = 7
	GN = *(*int32)(unsafe.Add(a, _consts[90]))
	if GN != 0 {
		goto fC
	}
	Fn2547(m, hm, o0)
	a = m.M
F:
	GT = 0
	tC = *(*int32)(unsafe.Add(a, _consts[273]))
	if tC == GT {
		goto G
	}
	hn = base.F64_convert_i32_u(tC)
	o5 = 7
	GU = *(*int32)(unsafe.Add(a, _consts[90]))
	if GU != 0 {
		goto fD
	}
	Fn2547(m, hn, o5)
	a = m.M
G:
	G0 = 0
	tD = *(*int32)(unsafe.Add(a, _consts[274]))
	if tD == G0 {
		goto H
	}
	ho = base.F64_convert_i32_u(tD)
	pa = 7
	G1 = *(*int32)(unsafe.Add(a, _consts[90]))
	if G1 != 0 {
		goto fE
	}
	Fn2547(m, ho, pa)
	a = m.M
H:
	G7 = 0
	tE = *(*int32)(unsafe.Add(a, _consts[275]))
	if tE == G7 {
		goto I
	}
	hp = base.F64_convert_i32_u(tE)
	pf = 7
	G8 = *(*int32)(unsafe.Add(a, _consts[90]))
	if G8 != 0 {
		goto fF
	}
	Fn2547(m, hp, pf)
	a = m.M
I:
	He = 0
	tF = *(*int32)(unsafe.Add(a, _consts[276]))
	if tF == He {
		goto J
	}
	hq = base.F64_convert_i32_u(tF)
	pk = 7
	Hf = *(*int32)(unsafe.Add(a, _consts[90]))
	if Hf != 0 {
		goto fG
	}
	Fn2547(m, hq, pk)
	a = m.M
J:
	Hl = 0
	tG = *(*int32)(unsafe.Add(a, _consts[277]))
	if tG == Hl {
		goto K
	}
	hr = base.F64_convert_i32_u(tG)
	pp = 7
	Hm = *(*int32)(unsafe.Add(a, _consts[90]))
	if Hm != 0 {
		goto fH
	}
	Fn2547(m, hr, pp)
	a = m.M
K:
	Hs = 0
	tH = *(*int32)(unsafe.Add(a, _consts[278]))
	if tH == Hs {
		goto L
	}
	hs = base.F64_convert_i32_u(tH)
	pu = 7
	Ht = *(*int32)(unsafe.Add(a, _consts[90]))
	if Ht != 0 {
		goto fI
	}
	Fn2547(m, hs, pu)
	a = m.M
L:
	Hz = 0
	tI = *(*int32)(unsafe.Add(a, _consts[279]))
	if tI == Hz {
		goto M
	}
	ht = base.F64_convert_i32_u(tI)
	pz = 7
	HA = *(*int32)(unsafe.Add(a, _consts[90]))
	if HA != 0 {
		goto fJ
	}
	Fn2547(m, ht, pz)
	a = m.M
M:
	HG = 0
	tJ = *(*int32)(unsafe.Add(a, _consts[280]))
	if tJ == HG {
		goto N
	}
	hu = base.F64_convert_i32_u(tJ)
	pE = 7
	HH = *(*int32)(unsafe.Add(a, _consts[90]))
	if HH != 0 {
		goto fK
	}
	Fn2547(m, hu, pE)
	a = m.M
N:
	HN = 0
	tK = *(*int32)(unsafe.Add(a, _consts[281]))
	if tK == HN {
		goto O
	}
	hv = base.F64_convert_i32_u(tK)
	pJ = 7
	HO = *(*int32)(unsafe.Add(a, _consts[90]))
	if HO != 0 {
		goto fL
	}
	Fn2547(m, hv, pJ)
	a = m.M
O:
	HU = 0
	tL = *(*int32)(unsafe.Add(a, _consts[282]))
	if tL == HU {
		goto P
	}
	hw = base.F64_convert_i32_u(tL)
	pO = 6
	HV = *(*int32)(unsafe.Add(a, _consts[90]))
	if HV != 0 {
		goto fM
	}
	Fn2547(m, hw, pO)
	a = m.M
P:
	H1 = 0
	hx = *(*float64)(unsafe.Add(a, _consts[283]))
	c5 = *(*int32)(unsafe.Add(a, _consts[284]))
	H2 = *(*int32)(unsafe.Add(a, _consts[90]))
	if H2 != 0 {
		goto fN
	}
	Fn2547(m, hx, c5)
	a = m.M
dr:
	H7 = 0
	tN = *(*int32)(unsafe.Add(a, _consts[285]))
	if tN == H7 {
		goto Q
	}
	hy = base.F64_convert_i32_u(tN)
	pW = 6
	H8 = *(*int32)(unsafe.Add(a, _consts[90]))
	if H8 != 0 {
		goto fO
	}
	Fn2547(m, hy, pW)
	a = m.M
Q:
	Ie = 0
	tO = *(*int32)(unsafe.Add(a, _consts[286]))
	if tO == Ie {
		goto R
	}
	hz = base.F64_convert_i32_u(tO)
	p1 = 6
	If = *(*int32)(unsafe.Add(a, _consts[90]))
	if If != 0 {
		goto fP
	}
	Fn2547(m, hz, p1)
	a = m.M
R:
	Il = 0
	tP = *(*int32)(unsafe.Add(a, _consts[287]))
	if tP == Il {
		goto S
	}
	hA = base.F64_convert_i32_u(tP)
	p6 = 6
	Im = *(*int32)(unsafe.Add(a, _consts[90]))
	if Im != 0 {
		goto fQ
	}
	Fn2547(m, hA, p6)
	a = m.M
S:
	Is = 0
	tQ = *(*int32)(unsafe.Add(a, _consts[288]))
	if tQ == Is {
		goto T
	}
	hB = base.F64_convert_i32_u(tQ)
	qb = 6
	It = *(*int32)(unsafe.Add(a, _consts[90]))
	if It != 0 {
		goto fR
	}
	Fn2547(m, hB, qb)
	a = m.M
T:
	Iz = 0
	tR = *(*int32)(unsafe.Add(a, _consts[289]))
	if tR == Iz {
		goto U
	}
	hC = base.F64_convert_i32_u(tR)
	qg = 6
	IA = *(*int32)(unsafe.Add(a, _consts[90]))
	if IA != 0 {
		goto fS
	}
	Fn2547(m, hC, qg)
	a = m.M
U:
	IG = 0
	tS = *(*int32)(unsafe.Add(a, _consts[290]))
	if tS == IG {
		goto V
	}
	hD = base.F64_convert_i32_u(tS)
	ql = 6
	IH = *(*int32)(unsafe.Add(a, _consts[90]))
	if IH != 0 {
		goto fT
	}
	Fn2547(m, hD, ql)
	a = m.M
V:
	IN = 0
	tT = *(*int32)(unsafe.Add(a, _consts[291]))
	if tT == IN {
		goto W
	}
	hE = base.F64_convert_i32_u(tT)
	qq = 6
	IO = *(*int32)(unsafe.Add(a, _consts[90]))
	if IO != 0 {
		goto fU
	}
	Fn2547(m, hE, qq)
	a = m.M
W:
	IU = 0
	tU = *(*int32)(unsafe.Add(a, _consts[292]))
	if tU == IU {
		goto X
	}
	hF = base.F64_convert_i32_u(tU)
	qv = 6
	IV = *(*int32)(unsafe.Add(a, _consts[90]))
	if IV != 0 {
		goto fV
	}
	Fn2547(m, hF, qv)
	a = m.M
X:
	I1 = 0
	tV = *(*int32)(unsafe.Add(a, _consts[293]))
	if tV == I1 {
		goto Y
	}
	hG = base.F64_convert_i32_u(tV)
	qA = 6
	I2 = *(*int32)(unsafe.Add(a, _consts[90]))
	if I2 != 0 {
		goto fW
	}
	Fn2547(m, hG, qA)
	a = m.M
Y:
	I8 = 0
	tW = *(*int32)(unsafe.Add(a, _consts[294]))
	if tW == I8 {
		goto Z
	}
	hH = base.F64_convert_i32_u(tW)
	qF = 6
	I9 = *(*int32)(unsafe.Add(a, _consts[90]))
	if I9 != 0 {
		goto fX
	}
	Fn2547(m, hH, qF)
	a = m.M
Z:
	Jf = 0
	tX = *(*int32)(unsafe.Add(a, _consts[295]))
	if tX == Jf {
		goto aa
	}
	hI = base.F64_convert_i32_u(tX)
	qK = 6
	Jg = *(*int32)(unsafe.Add(a, _consts[90]))
	if Jg != 0 {
		goto fY
	}
	Fn2547(m, hI, qK)
	a = m.M
aa:
	Jm = 0
	tY = *(*int32)(unsafe.Add(a, _consts[296]))
	if tY == Jm {
		goto ab
	}
	hJ = base.F64_convert_i32_u(tY)
	qP = 6
	Jn = *(*int32)(unsafe.Add(a, _consts[90]))
	if Jn != 0 {
		goto fZ
	}
	Fn2547(m, hJ, qP)
	a = m.M
ab:
	Jt = 0
	tZ = *(*int32)(unsafe.Add(a, _consts[297]))
	if tZ == Jt {
		goto ac
	}
	hK = base.F64_convert_i32_u(tZ)
	qU = 6
	Ju = *(*int32)(unsafe.Add(a, _consts[90]))
	if Ju != 0 {
		goto f0
	}
	Fn2547(m, hK, qU)
	a = m.M
ac:
	JA = 0
	t0 = *(*int32)(unsafe.Add(a, _consts[298]))
	if t0 == JA {
		goto ad
	}
	hL = base.F64_convert_i32_u(t0)
	qZ = 6
	JB = *(*int32)(unsafe.Add(a, _consts[90]))
	if JB != 0 {
		goto f1
	}
	Fn2547(m, hL, qZ)
	a = m.M
ad:
	JH = 0
	t1 = *(*int32)(unsafe.Add(a, _consts[299]))
	if t1 == JH {
		goto ae
	}
	hM = base.F64_convert_i32_u(t1)
	q4 = 6
	JI = *(*int32)(unsafe.Add(a, _consts[90]))
	if JI != 0 {
		goto f2
	}
	Fn2547(m, hM, q4)
	a = m.M
ae:
	JO = 0
	hN = *(*float64)(unsafe.Add(a, _consts[300]))
	dm = *(*int32)(unsafe.Add(a, _consts[301]))
	JP = *(*int32)(unsafe.Add(a, _consts[90]))
	if JP != 0 {
		goto f3
	}
	Fn2547(m, hN, dm)
	a = m.M
ds:
	JU = 0
	hO = *(*float64)(unsafe.Add(a, _consts[302]))
	do = *(*int32)(unsafe.Add(a, _consts[303]))
	JV = *(*int32)(unsafe.Add(a, _consts[90]))
	if JV != 0 {
		goto f4
	}
	Fn2547(m, hO, do)
	a = m.M
dt:
	J0 = 0
	hP = *(*float64)(unsafe.Add(a, _consts[304]))
	dq = *(*int32)(unsafe.Add(a, _consts[305]))
	J1 = *(*int32)(unsafe.Add(a, _consts[90]))
	if J1 != 0 {
		goto f5
	}
	Fn2547(m, hP, dq)
	a = m.M
du:
	J6 = 0
	hQ = *(*float64)(unsafe.Add(a, _consts[306]))
	ds = *(*int32)(unsafe.Add(a, _consts[307]))
	J7 = *(*int32)(unsafe.Add(a, _consts[90]))
	if J7 != 0 {
		goto f6
	}
	Fn2547(m, hQ, ds)
	a = m.M
dv:
	Kc = 0
	hR = *(*float64)(unsafe.Add(a, _consts[308]))
	du = *(*int32)(unsafe.Add(a, _consts[309]))
	Kd = *(*int32)(unsafe.Add(a, _consts[90]))
	if Kd != 0 {
		goto f7
	}
	Fn2547(m, hR, du)
	a = m.M
dw:
	Ki = 0
	hS = *(*float64)(unsafe.Add(a, _consts[310]))
	dw = *(*int32)(unsafe.Add(a, _consts[311]))
	Kj = *(*int32)(unsafe.Add(a, _consts[90]))
	if Kj != 0 {
		goto f8
	}
	Fn2547(m, hS, dw)
	a = m.M
dx:
	Ko = 0
	hT = *(*float64)(unsafe.Add(a, _consts[312]))
	dy = *(*int32)(unsafe.Add(a, _consts[313]))
	Kp = *(*int32)(unsafe.Add(a, _consts[90]))
	if Kp != 0 {
		goto f9
	}
	Fn2547(m, hT, dy)
	a = m.M
dy:
	Ku = 0
	hU = *(*float64)(unsafe.Add(a, _consts[314]))
	dA = *(*int32)(unsafe.Add(a, _consts[315]))
	Kv = *(*int32)(unsafe.Add(a, _consts[90]))
	if Kv != 0 {
		goto ga
	}
	Fn2547(m, hU, dA)
	a = m.M
dz:
	KA = 0
	hV = *(*float64)(unsafe.Add(a, _consts[316]))
	dC = *(*int32)(unsafe.Add(a, _consts[317]))
	KB = *(*int32)(unsafe.Add(a, _consts[90]))
	if KB != 0 {
		goto gb
	}
	Fn2547(m, hV, dC)
	a = m.M
dA:
	return
dB:
	dE = base.I32_trunc_sat_f64_s(fk)
	if dE != 0 {
		goto gc
	}
	if b != 4 {
		goto af
	}
gc:
	rA = *(*int32)(unsafe.Add(a, _consts[11]))
	if b&-129 != 67 {
		goto gd
	}
	if uint32(dE) < uint32(rA) {
		goto af
	}
gd:
	if dE < 1 {
		goto ge
	}
	if !(uint32(dE) < uint32(rA)) {
	}
ge:
	ud = 0
	hW = *(*int32)(unsafe.Add(a, _consts[91]))
	hX = *(*int32)(unsafe.Add(a, _consts[92]))
	if hX != 16 {
		goto gf
	}
	c = hW << 4
	ue = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93]))) = ue
	uf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))) = b
	KG = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))) = fk
	*(*int32)(unsafe.Add(a, _consts[91])) = (hW + 1) & 15
	Fn2547(m, KG, uf)
	a = m.M
	goto bV
af:
	goto bV
gf:
	ug = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = hX + 1
	hY = (hW + hX) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[93]))) = ug
	*(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[94]))) = b
	*(*float64)(unsafe.Add(a, uint32(hY)+uint32(_consts[95]))) = fk
	goto af
dC:
	h0 = base.I32_trunc_sat_f64_s(fl)
	if h0 != 0 {
		goto gg
	}
gh:
	goto a
gg:
	uj = *(*int32)(unsafe.Add(a, _consts[11]))
	if h0 < 1 {
		goto gi
	}
	if !(uint32(h0) < uint32(uj)) {
	}
gi:
	uk = 0
	h1 = *(*int32)(unsafe.Add(a, _consts[91]))
	h2 = *(*int32)(unsafe.Add(a, _consts[92]))
	if h2 == 16 {
		d = h1 << 4
		ul = 0
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93]))) = ul
		um = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94]))) = hZ
		KH = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[95]))) = fl
		*(*int32)(unsafe.Add(a, _consts[91])) = (h1 + 1) & 15
		Fn2547(m, KH, um)
		a = m.M
		goto a
	}
	un = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = h2 + 1
	h3 = (h1 + h2) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[93]))) = un
	*(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[94]))) = hZ
	*(*float64)(unsafe.Add(a, uint32(h3)+uint32(_consts[95]))) = fl
	goto gh
dD:
	dF = base.I32_trunc_sat_f64_s(fm)
	if dF != 0 {
		goto gj
	}
	if e != 4 {
		goto ag
	}
gj:
	rC = *(*int32)(unsafe.Add(a, _consts[11]))
	if e&-129 != 67 {
		goto gk
	}
	if uint32(dF) < uint32(rC) {
		goto ag
	}
gk:
	if dF < 1 {
		goto gl
	}
	if !(uint32(dF) < uint32(rC)) {
	}
gl:
	uq = 0
	h4 = *(*int32)(unsafe.Add(a, _consts[91]))
	h5 = *(*int32)(unsafe.Add(a, _consts[92]))
	if h5 != 16 {
		goto gm
	}
	f = h4 << 4
	ur = 0
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93]))) = ur
	us = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94]))) = e
	KI = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[95]))) = fm
	*(*int32)(unsafe.Add(a, _consts[91])) = (h4 + 1) & 15
	Fn2547(m, KI, us)
	a = m.M
	goto bW
ag:
	goto bW
gm:
	ut = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = h5 + 1
	h6 = (h4 + h5) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[93]))) = ut
	*(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[94]))) = e
	*(*float64)(unsafe.Add(a, uint32(h6)+uint32(_consts[95]))) = fm
	goto ag
dE:
	dG = base.I32_trunc_sat_f64_s(fn)
	if dG != 0 {
		goto gn
	}
	if g != 4 {
		goto ah
	}
gn:
	rD = *(*int32)(unsafe.Add(a, _consts[11]))
	if g&-129 != 67 {
		goto gp
	}
	if uint32(dG) < uint32(rD) {
		goto ah
	}
gp:
	if dG < 1 {
		goto gq
	}
	if !(uint32(dG) < uint32(rD)) {
	}
gq:
	uw = 0
	h7 = *(*int32)(unsafe.Add(a, _consts[91]))
	h8 = *(*int32)(unsafe.Add(a, _consts[92]))
	if h8 != 16 {
		goto gr
	}
	h = h7 << 4
	ux = 0
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93]))) = ux
	uy = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94]))) = g
	KJ = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[95]))) = fn
	*(*int32)(unsafe.Add(a, _consts[91])) = (h7 + 1) & 15
	Fn2547(m, KJ, uy)
	a = m.M
	goto bX
ah:
	goto bX
gr:
	uz = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = h8 + 1
	h9 = (h7 + h8) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[93]))) = uz
	*(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[94]))) = g
	*(*float64)(unsafe.Add(a, uint32(h9)+uint32(_consts[95]))) = fn
	goto ah
dF:
	dH = base.I32_trunc_sat_f64_s(fo)
	if dH != 0 {
		goto gs
	}
	if i != 4 {
		goto ai
	}
gs:
	rE = *(*int32)(unsafe.Add(a, _consts[11]))
	if i&-129 != 67 {
		goto gt
	}
	if uint32(dH) < uint32(rE) {
		goto ai
	}
gt:
	if dH < 1 {
		goto gu
	}
	if !(uint32(dH) < uint32(rE)) {
	}
gu:
	uC = 0
	ia = *(*int32)(unsafe.Add(a, _consts[91]))
	ib = *(*int32)(unsafe.Add(a, _consts[92]))
	if ib != 16 {
		goto gv
	}
	j = ia << 4
	uD = 0
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93]))) = uD
	uE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[94]))) = i
	KK = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[95]))) = fo
	*(*int32)(unsafe.Add(a, _consts[91])) = (ia + 1) & 15
	Fn2547(m, KK, uE)
	a = m.M
	goto bY
ai:
	goto bY
gv:
	uF = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = ib + 1
	ic = (ia + ib) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[93]))) = uF
	*(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[94]))) = i
	*(*float64)(unsafe.Add(a, uint32(ic)+uint32(_consts[95]))) = fo
	goto ai
dG:
	ie = base.I32_trunc_sat_f64_s(fp)
	if ie != 0 {
		goto gw
	}
gx:
	goto b
gw:
	uI = *(*int32)(unsafe.Add(a, _consts[11]))
	if ie < 1 {
		goto gy
	}
	if !(uint32(ie) < uint32(uI)) {
	}
gy:
	uJ = 0
	ig = *(*int32)(unsafe.Add(a, _consts[91]))
	ih = *(*int32)(unsafe.Add(a, _consts[92]))
	if ih == 16 {
		k = ig << 4
		uK = 0
		*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[93]))) = uK
		uL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[94]))) = id
		KL = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[95]))) = fp
		*(*int32)(unsafe.Add(a, _consts[91])) = (ig + 1) & 15
		Fn2547(m, KL, uL)
		a = m.M
		goto b
	}
	uM = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = ih + 1
	ii = (ig + ih) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[93]))) = uM
	*(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[94]))) = id
	*(*float64)(unsafe.Add(a, uint32(ii)+uint32(_consts[95]))) = fp
	goto gx
dH:
	dI = base.I32_trunc_sat_f64_s(fq)
	if dI != 0 {
		goto gz
	}
	if l != 4 {
		goto aj
	}
gz:
	rG = *(*int32)(unsafe.Add(a, _consts[11]))
	if l&-129 != 67 {
		goto gA
	}
	if uint32(dI) < uint32(rG) {
		goto aj
	}
gA:
	if dI < 1 {
		goto gB
	}
	if !(uint32(dI) < uint32(rG)) {
	}
gB:
	uP = 0
	ij = *(*int32)(unsafe.Add(a, _consts[91]))
	ik = *(*int32)(unsafe.Add(a, _consts[92]))
	if ik != 16 {
		goto gC
	}
	n = ij << 4
	uQ = 0
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[93]))) = uQ
	uR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[94]))) = l
	KM = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[95]))) = fq
	*(*int32)(unsafe.Add(a, _consts[91])) = (ij + 1) & 15
	Fn2547(m, KM, uR)
	a = m.M
	goto bZ
aj:
	goto bZ
gC:
	uS = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = ik + 1
	il = (ij + ik) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[93]))) = uS
	*(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[94]))) = l
	*(*float64)(unsafe.Add(a, uint32(il)+uint32(_consts[95]))) = fq
	goto aj
dI:
	dJ = base.I32_trunc_sat_f64_s(fr)
	if dJ != 0 {
		goto gD
	}
	if o != 4 {
		goto ak
	}
gD:
	rH = *(*int32)(unsafe.Add(a, _consts[11]))
	if o&-129 != 67 {
		goto gE
	}
	if uint32(dJ) < uint32(rH) {
		goto ak
	}
gE:
	if dJ < 1 {
		goto gF
	}
	if !(uint32(dJ) < uint32(rH)) {
	}
gF:
	uV = 0
	im = *(*int32)(unsafe.Add(a, _consts[91]))
	in = *(*int32)(unsafe.Add(a, _consts[92]))
	if in != 16 {
		goto gG
	}
	p = im << 4
	uW = 0
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[93]))) = uW
	uX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[94]))) = o
	KN = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[95]))) = fr
	*(*int32)(unsafe.Add(a, _consts[91])) = (im + 1) & 15
	Fn2547(m, KN, uX)
	a = m.M
	goto b0
ak:
	goto b0
gG:
	uY = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = in + 1
	io = (im + in) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[93]))) = uY
	*(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[94]))) = o
	*(*float64)(unsafe.Add(a, uint32(io)+uint32(_consts[95]))) = fr
	goto ak
dJ:
	dK = base.I32_trunc_sat_f64_s(fs)
	if dK != 0 {
		goto gH
	}
	if q != 4 {
		goto al
	}
gH:
	rI = *(*int32)(unsafe.Add(a, _consts[11]))
	if q&-129 != 67 {
		goto gI
	}
	if uint32(dK) < uint32(rI) {
		goto al
	}
gI:
	if dK < 1 {
		goto gJ
	}
	if !(uint32(dK) < uint32(rI)) {
	}
gJ:
	u1 = 0
	ip = *(*int32)(unsafe.Add(a, _consts[91]))
	iq = *(*int32)(unsafe.Add(a, _consts[92]))
	if iq != 16 {
		goto gK
	}
	r = ip << 4
	u2 = 0
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[93]))) = u2
	u3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[94]))) = q
	KO = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[95]))) = fs
	*(*int32)(unsafe.Add(a, _consts[91])) = (ip + 1) & 15
	Fn2547(m, KO, u3)
	a = m.M
	goto b1
al:
	goto b1
gK:
	u4 = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = iq + 1
	ir = (ip + iq) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[93]))) = u4
	*(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[94]))) = q
	*(*float64)(unsafe.Add(a, uint32(ir)+uint32(_consts[95]))) = fs
	goto al
dK:
	dL = base.I32_trunc_sat_f64_s(ft)
	if dL != 0 {
		goto gL
	}
	if s != 4 {
		goto am
	}
gL:
	rJ = *(*int32)(unsafe.Add(a, _consts[11]))
	if s&-129 != 67 {
		goto gM
	}
	if uint32(dL) < uint32(rJ) {
		goto am
	}
gM:
	if dL < 1 {
		goto gN
	}
	if !(uint32(dL) < uint32(rJ)) {
	}
gN:
	u7 = 0
	is = *(*int32)(unsafe.Add(a, _consts[91]))
	it = *(*int32)(unsafe.Add(a, _consts[92]))
	if it != 16 {
		goto gO
	}
	t = is << 4
	u8 = 0
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[93]))) = u8
	u9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[94]))) = s
	KP = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[95]))) = ft
	*(*int32)(unsafe.Add(a, _consts[91])) = (is + 1) & 15
	Fn2547(m, KP, u9)
	a = m.M
	goto b2
am:
	goto b2
gO:
	va = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = it + 1
	iu = (is + it) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[93]))) = va
	*(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[94]))) = s
	*(*float64)(unsafe.Add(a, uint32(iu)+uint32(_consts[95]))) = ft
	goto am
dL:
	dM = base.I32_trunc_sat_f64_s(fu)
	if dM != 0 {
		goto gP
	}
	if u != 4 {
		goto an
	}
gP:
	rK = *(*int32)(unsafe.Add(a, _consts[11]))
	if u&-129 != 67 {
		goto gQ
	}
	if uint32(dM) < uint32(rK) {
		goto an
	}
gQ:
	if dM < 1 {
		goto gR
	}
	if !(uint32(dM) < uint32(rK)) {
	}
gR:
	vd = 0
	iv = *(*int32)(unsafe.Add(a, _consts[91]))
	iw = *(*int32)(unsafe.Add(a, _consts[92]))
	if iw != 16 {
		goto gS
	}
	v = iv << 4
	ve = 0
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[93]))) = ve
	vf = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[94]))) = u
	KQ = *(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[95]))) = fu
	*(*int32)(unsafe.Add(a, _consts[91])) = (iv + 1) & 15
	Fn2547(m, KQ, vf)
	a = m.M
	goto b3
an:
	goto b3
gS:
	vg = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = iw + 1
	ix = (iv + iw) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[93]))) = vg
	*(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[94]))) = u
	*(*float64)(unsafe.Add(a, uint32(ix)+uint32(_consts[95]))) = fu
	goto an
dM:
	dN = base.I32_trunc_sat_f64_s(fv)
	if dN != 0 {
		goto gT
	}
	if w != 4 {
		goto ao
	}
gT:
	rL = *(*int32)(unsafe.Add(a, _consts[11]))
	if w&-129 != 67 {
		goto gU
	}
	if uint32(dN) < uint32(rL) {
		goto ao
	}
gU:
	if dN < 1 {
		goto gV
	}
	if !(uint32(dN) < uint32(rL)) {
	}
gV:
	vj = 0
	iy = *(*int32)(unsafe.Add(a, _consts[91]))
	iz = *(*int32)(unsafe.Add(a, _consts[92]))
	if iz != 16 {
		goto gW
	}
	x = iy << 4
	vk = 0
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[93]))) = vk
	vl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[94]))) = w
	KR = *(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[95]))) = fv
	*(*int32)(unsafe.Add(a, _consts[91])) = (iy + 1) & 15
	Fn2547(m, KR, vl)
	a = m.M
	goto b4
ao:
	goto b4
gW:
	vm = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = iz + 1
	iA = (iy + iz) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[93]))) = vm
	*(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[94]))) = w
	*(*float64)(unsafe.Add(a, uint32(iA)+uint32(_consts[95]))) = fv
	goto ao
dN:
	dO = base.I32_trunc_sat_f64_s(fw)
	if dO != 0 {
		goto gX
	}
	if y != 4 {
		goto ap
	}
gX:
	rM = *(*int32)(unsafe.Add(a, _consts[11]))
	if y&-129 != 67 {
		goto gY
	}
	if uint32(dO) < uint32(rM) {
		goto ap
	}
gY:
	if dO < 1 {
		goto gZ
	}
	if !(uint32(dO) < uint32(rM)) {
	}
gZ:
	vp = 0
	iB = *(*int32)(unsafe.Add(a, _consts[91]))
	iC = *(*int32)(unsafe.Add(a, _consts[92]))
	if iC != 16 {
		goto g0
	}
	z = iB << 4
	vq = 0
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[93]))) = vq
	vr = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[94]))) = y
	KS = *(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[95]))) = fw
	*(*int32)(unsafe.Add(a, _consts[91])) = (iB + 1) & 15
	Fn2547(m, KS, vr)
	a = m.M
	goto b5
ap:
	goto b5
g0:
	vs = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = iC + 1
	iD = (iB + iC) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[93]))) = vs
	*(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[94]))) = y
	*(*float64)(unsafe.Add(a, uint32(iD)+uint32(_consts[95]))) = fw
	goto ap
dO:
	dP = base.I32_trunc_sat_f64_s(fx)
	if dP != 0 {
		goto g1
	}
	if A != 4 {
		goto aq
	}
g1:
	rN = *(*int32)(unsafe.Add(a, _consts[11]))
	if A&-129 != 67 {
		goto g2
	}
	if uint32(dP) < uint32(rN) {
		goto aq
	}
g2:
	if dP < 1 {
		goto g3
	}
	if !(uint32(dP) < uint32(rN)) {
	}
g3:
	vv = 0
	iE = *(*int32)(unsafe.Add(a, _consts[91]))
	iF = *(*int32)(unsafe.Add(a, _consts[92]))
	if iF != 16 {
		goto g4
	}
	B = iE << 4
	vw = 0
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[93]))) = vw
	vx = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[94]))) = A
	KT = *(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[95]))) = fx
	*(*int32)(unsafe.Add(a, _consts[91])) = (iE + 1) & 15
	Fn2547(m, KT, vx)
	a = m.M
	goto b6
aq:
	goto b6
g4:
	vy = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = iF + 1
	iG = (iE + iF) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[93]))) = vy
	*(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[94]))) = A
	*(*float64)(unsafe.Add(a, uint32(iG)+uint32(_consts[95]))) = fx
	goto aq
dP:
	dQ = base.I32_trunc_sat_f64_s(fy)
	if dQ != 0 {
		goto g5
	}
	if C != 4 {
		goto ar
	}
g5:
	rO = *(*int32)(unsafe.Add(a, _consts[11]))
	if C&-129 != 67 {
		goto g6
	}
	if uint32(dQ) < uint32(rO) {
		goto ar
	}
g6:
	if dQ < 1 {
		goto g7
	}
	if !(uint32(dQ) < uint32(rO)) {
	}
g7:
	vB = 0
	iH = *(*int32)(unsafe.Add(a, _consts[91]))
	iI = *(*int32)(unsafe.Add(a, _consts[92]))
	if iI != 16 {
		goto g8
	}
	D = iH << 4
	vC = 0
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[93]))) = vC
	vD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[94]))) = C
	KU = *(*float64)(unsafe.Add(a, uint32(D)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(D)+uint32(_consts[95]))) = fy
	*(*int32)(unsafe.Add(a, _consts[91])) = (iH + 1) & 15
	Fn2547(m, KU, vD)
	a = m.M
	goto b7
ar:
	goto b7
g8:
	vE = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = iI + 1
	iJ = (iH + iI) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[93]))) = vE
	*(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[94]))) = C
	*(*float64)(unsafe.Add(a, uint32(iJ)+uint32(_consts[95]))) = fy
	goto ar
dQ:
	dR = base.I32_trunc_sat_f64_s(fz)
	if dR != 0 {
		goto g9
	}
	if E != 4 {
		goto as
	}
g9:
	rP = *(*int32)(unsafe.Add(a, _consts[11]))
	if E&-129 != 67 {
		goto ha
	}
	if uint32(dR) < uint32(rP) {
		goto as
	}
ha:
	if dR < 1 {
		goto hb
	}
	if !(uint32(dR) < uint32(rP)) {
	}
hb:
	vH = 0
	iK = *(*int32)(unsafe.Add(a, _consts[91]))
	iL = *(*int32)(unsafe.Add(a, _consts[92]))
	if iL != 16 {
		goto hc
	}
	F = iK << 4
	vI = 0
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[93]))) = vI
	vJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[94]))) = E
	KV = *(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[95]))) = fz
	*(*int32)(unsafe.Add(a, _consts[91])) = (iK + 1) & 15
	Fn2547(m, KV, vJ)
	a = m.M
	goto b8
as:
	goto b8
hc:
	vK = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = iL + 1
	iM = (iK + iL) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[93]))) = vK
	*(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[94]))) = E
	*(*float64)(unsafe.Add(a, uint32(iM)+uint32(_consts[95]))) = fz
	goto as
dR:
	dS = base.I32_trunc_sat_f64_s(fA)
	if dS != 0 {
		goto hd
	}
	if G != 4 {
		goto at
	}
hd:
	rQ = *(*int32)(unsafe.Add(a, _consts[11]))
	if G&-129 != 67 {
		goto he
	}
	if uint32(dS) < uint32(rQ) {
		goto at
	}
he:
	if dS < 1 {
		goto hf
	}
	if !(uint32(dS) < uint32(rQ)) {
	}
hf:
	vN = 0
	iN = *(*int32)(unsafe.Add(a, _consts[91]))
	iO = *(*int32)(unsafe.Add(a, _consts[92]))
	if iO != 16 {
		goto hg
	}
	H = iN << 4
	vO = 0
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[93]))) = vO
	vP = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[94]))) = G
	KW = *(*float64)(unsafe.Add(a, uint32(H)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(H)+uint32(_consts[95]))) = fA
	*(*int32)(unsafe.Add(a, _consts[91])) = (iN + 1) & 15
	Fn2547(m, KW, vP)
	a = m.M
	goto b9
at:
	goto b9
hg:
	vQ = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = iO + 1
	iP = (iN + iO) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[93]))) = vQ
	*(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[94]))) = G
	*(*float64)(unsafe.Add(a, uint32(iP)+uint32(_consts[95]))) = fA
	goto at
dS:
	dT = base.I32_trunc_sat_f64_s(fB)
	if dT != 0 {
		goto hh
	}
	if I != 4 {
		goto au
	}
hh:
	rR = *(*int32)(unsafe.Add(a, _consts[11]))
	if I&-129 != 67 {
		goto hi
	}
	if uint32(dT) < uint32(rR) {
		goto au
	}
hi:
	if dT < 1 {
		goto hj
	}
	if !(uint32(dT) < uint32(rR)) {
	}
hj:
	vT = 0
	iQ = *(*int32)(unsafe.Add(a, _consts[91]))
	iR = *(*int32)(unsafe.Add(a, _consts[92]))
	if iR != 16 {
		goto hk
	}
	J = iQ << 4
	vU = 0
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[93]))) = vU
	vV = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[94]))) = I
	KX = *(*float64)(unsafe.Add(a, uint32(J)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(J)+uint32(_consts[95]))) = fB
	*(*int32)(unsafe.Add(a, _consts[91])) = (iQ + 1) & 15
	Fn2547(m, KX, vV)
	a = m.M
	goto ca
au:
	goto ca
hk:
	vW = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = iR + 1
	iS = (iQ + iR) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[93]))) = vW
	*(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[94]))) = I
	*(*float64)(unsafe.Add(a, uint32(iS)+uint32(_consts[95]))) = fB
	goto au
dT:
	dU = base.I32_trunc_sat_f64_s(fC)
	if dU != 0 {
		goto hl
	}
	if K != 4 {
		goto av
	}
hl:
	rS = *(*int32)(unsafe.Add(a, _consts[11]))
	if K&-129 != 67 {
		goto hm
	}
	if uint32(dU) < uint32(rS) {
		goto av
	}
hm:
	if dU < 1 {
		goto hn
	}
	if !(uint32(dU) < uint32(rS)) {
	}
hn:
	vZ = 0
	iT = *(*int32)(unsafe.Add(a, _consts[91]))
	iU = *(*int32)(unsafe.Add(a, _consts[92]))
	if iU != 16 {
		goto ho
	}
	L = iT << 4
	v0 = 0
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[93]))) = v0
	v1 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[94]))) = K
	KY = *(*float64)(unsafe.Add(a, uint32(L)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(L)+uint32(_consts[95]))) = fC
	*(*int32)(unsafe.Add(a, _consts[91])) = (iT + 1) & 15
	Fn2547(m, KY, v1)
	a = m.M
	goto cb
av:
	goto cb
ho:
	v2 = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = iU + 1
	iV = (iT + iU) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[93]))) = v2
	*(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[94]))) = K
	*(*float64)(unsafe.Add(a, uint32(iV)+uint32(_consts[95]))) = fC
	goto av
dU:
	dV = base.I32_trunc_sat_f64_s(fD)
	if dV != 0 {
		goto hp
	}
	if N != 4 {
		goto aw
	}
hp:
	rT = *(*int32)(unsafe.Add(a, _consts[11]))
	if N&-129 != 67 {
		goto hq
	}
	if uint32(dV) < uint32(rT) {
		goto aw
	}
hq:
	if dV < 1 {
		goto hr
	}
	if !(uint32(dV) < uint32(rT)) {
	}
hr:
	v5 = 0
	iW = *(*int32)(unsafe.Add(a, _consts[91]))
	iX = *(*int32)(unsafe.Add(a, _consts[92]))
	if iX != 16 {
		goto hs
	}
	O = iW << 4
	v6 = 0
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[93]))) = v6
	v7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[94]))) = N
	KZ = *(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[95]))) = fD
	*(*int32)(unsafe.Add(a, _consts[91])) = (iW + 1) & 15
	Fn2547(m, KZ, v7)
	a = m.M
	goto cc
aw:
	goto cc
hs:
	v8 = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = iX + 1
	iY = (iW + iX) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[93]))) = v8
	*(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[94]))) = N
	*(*float64)(unsafe.Add(a, uint32(iY)+uint32(_consts[95]))) = fD
	goto aw
dV:
	dW = base.I32_trunc_sat_f64_s(fE)
	if dW != 0 {
		goto ht
	}
	if P != 4 {
		goto ax
	}
ht:
	rU = *(*int32)(unsafe.Add(a, _consts[11]))
	if P&-129 != 67 {
		goto hu
	}
	if uint32(dW) < uint32(rU) {
		goto ax
	}
hu:
	if dW < 1 {
		goto hv
	}
	if !(uint32(dW) < uint32(rU)) {
	}
hv:
	wb = 0
	iZ = *(*int32)(unsafe.Add(a, _consts[91]))
	i0 = *(*int32)(unsafe.Add(a, _consts[92]))
	if i0 != 16 {
		goto hw
	}
	Q = iZ << 4
	wc = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[93]))) = wc
	wd = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[94]))) = P
	K0 = *(*float64)(unsafe.Add(a, uint32(Q)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(Q)+uint32(_consts[95]))) = fE
	*(*int32)(unsafe.Add(a, _consts[91])) = (iZ + 1) & 15
	Fn2547(m, K0, wd)
	a = m.M
	goto cd
ax:
	goto cd
hw:
	we = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = i0 + 1
	i1 = (iZ + i0) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[93]))) = we
	*(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[94]))) = P
	*(*float64)(unsafe.Add(a, uint32(i1)+uint32(_consts[95]))) = fE
	goto ax
dW:
	dX = base.I32_trunc_sat_f64_s(fF)
	if dX != 0 {
		goto hx
	}
	if R != 4 {
		goto ay
	}
hx:
	rV = *(*int32)(unsafe.Add(a, _consts[11]))
	if R&-129 != 67 {
		goto hy
	}
	if uint32(dX) < uint32(rV) {
		goto ay
	}
hy:
	if dX < 1 {
		goto hz
	}
	if !(uint32(dX) < uint32(rV)) {
	}
hz:
	wh = 0
	i2 = *(*int32)(unsafe.Add(a, _consts[91]))
	i3 = *(*int32)(unsafe.Add(a, _consts[92]))
	if i3 != 16 {
		goto hA
	}
	S = i2 << 4
	wi = 0
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[93]))) = wi
	wj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[94]))) = R
	K1 = *(*float64)(unsafe.Add(a, uint32(S)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(S)+uint32(_consts[95]))) = fF
	*(*int32)(unsafe.Add(a, _consts[91])) = (i2 + 1) & 15
	Fn2547(m, K1, wj)
	a = m.M
	goto ce
ay:
	goto ce
hA:
	wk = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = i3 + 1
	i4 = (i2 + i3) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[93]))) = wk
	*(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[94]))) = R
	*(*float64)(unsafe.Add(a, uint32(i4)+uint32(_consts[95]))) = fF
	goto ay
dX:
	dY = base.I32_trunc_sat_f64_s(fG)
	if dY != 0 {
		goto hB
	}
	if T != 4 {
		goto az
	}
hB:
	rW = *(*int32)(unsafe.Add(a, _consts[11]))
	if T&-129 != 67 {
		goto hC
	}
	if uint32(dY) < uint32(rW) {
		goto az
	}
hC:
	if dY < 1 {
		goto hD
	}
	if !(uint32(dY) < uint32(rW)) {
	}
hD:
	wn = 0
	i5 = *(*int32)(unsafe.Add(a, _consts[91]))
	i6 = *(*int32)(unsafe.Add(a, _consts[92]))
	if i6 != 16 {
		goto hE
	}
	U = i5 << 4
	wo = 0
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[93]))) = wo
	wp = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[94]))) = T
	K2 = *(*float64)(unsafe.Add(a, uint32(U)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(U)+uint32(_consts[95]))) = fG
	*(*int32)(unsafe.Add(a, _consts[91])) = (i5 + 1) & 15
	Fn2547(m, K2, wp)
	a = m.M
	goto cf
az:
	goto cf
hE:
	wq = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = i6 + 1
	i7 = (i5 + i6) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[93]))) = wq
	*(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[94]))) = T
	*(*float64)(unsafe.Add(a, uint32(i7)+uint32(_consts[95]))) = fG
	goto az
dY:
	dZ = base.I32_trunc_sat_f64_s(fH)
	if dZ != 0 {
		goto hF
	}
	if V != 4 {
		goto aA
	}
hF:
	rX = *(*int32)(unsafe.Add(a, _consts[11]))
	if V&-129 != 67 {
		goto hG
	}
	if uint32(dZ) < uint32(rX) {
		goto aA
	}
hG:
	if dZ < 1 {
		goto hH
	}
	if !(uint32(dZ) < uint32(rX)) {
	}
hH:
	wt = 0
	i8 = *(*int32)(unsafe.Add(a, _consts[91]))
	i9 = *(*int32)(unsafe.Add(a, _consts[92]))
	if i9 != 16 {
		goto hI
	}
	W = i8 << 4
	wu = 0
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[93]))) = wu
	wv = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[94]))) = V
	K3 = *(*float64)(unsafe.Add(a, uint32(W)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(W)+uint32(_consts[95]))) = fH
	*(*int32)(unsafe.Add(a, _consts[91])) = (i8 + 1) & 15
	Fn2547(m, K3, wv)
	a = m.M
	goto cg
aA:
	goto cg
hI:
	ww = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = i9 + 1
	ja = (i8 + i9) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[93]))) = ww
	*(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[94]))) = V
	*(*float64)(unsafe.Add(a, uint32(ja)+uint32(_consts[95]))) = fH
	goto aA
dZ:
	d0 = base.I32_trunc_sat_f64_s(fI)
	if d0 != 0 {
		goto hJ
	}
	if X != 4 {
		goto aB
	}
hJ:
	rY = *(*int32)(unsafe.Add(a, _consts[11]))
	if X&-129 != 67 {
		goto hK
	}
	if uint32(d0) < uint32(rY) {
		goto aB
	}
hK:
	if d0 < 1 {
		goto hL
	}
	if !(uint32(d0) < uint32(rY)) {
	}
hL:
	wz = 0
	jb = *(*int32)(unsafe.Add(a, _consts[91]))
	jc = *(*int32)(unsafe.Add(a, _consts[92]))
	if jc != 16 {
		goto hM
	}
	Y = jb << 4
	wA = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[93]))) = wA
	wB = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[94]))) = X
	K4 = *(*float64)(unsafe.Add(a, uint32(Y)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(Y)+uint32(_consts[95]))) = fI
	*(*int32)(unsafe.Add(a, _consts[91])) = (jb + 1) & 15
	Fn2547(m, K4, wB)
	a = m.M
	goto ch
aB:
	goto ch
hM:
	wC = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = jc + 1
	jd = (jb + jc) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[93]))) = wC
	*(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[94]))) = X
	*(*float64)(unsafe.Add(a, uint32(jd)+uint32(_consts[95]))) = fI
	goto aB
d0:
	d1 = base.I32_trunc_sat_f64_s(fJ)
	if d1 != 0 {
		goto hN
	}
	if Z != 4 {
		goto aC
	}
hN:
	rZ = *(*int32)(unsafe.Add(a, _consts[11]))
	if Z&-129 != 67 {
		goto hO
	}
	if uint32(d1) < uint32(rZ) {
		goto aC
	}
hO:
	if d1 < 1 {
		goto hP
	}
	if !(uint32(d1) < uint32(rZ)) {
	}
hP:
	wF = 0
	je = *(*int32)(unsafe.Add(a, _consts[91]))
	jf = *(*int32)(unsafe.Add(a, _consts[92]))
	if jf != 16 {
		goto hQ
	}
	aa = je << 4
	wG = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[93]))) = wG
	wH = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[94]))) = Z
	K5 = *(*float64)(unsafe.Add(a, uint32(aa)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(aa)+uint32(_consts[95]))) = fJ
	*(*int32)(unsafe.Add(a, _consts[91])) = (je + 1) & 15
	Fn2547(m, K5, wH)
	a = m.M
	goto ci
aC:
	goto ci
hQ:
	wI = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = jf + 1
	jg = (je + jf) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[93]))) = wI
	*(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[94]))) = Z
	*(*float64)(unsafe.Add(a, uint32(jg)+uint32(_consts[95]))) = fJ
	goto aC
d1:
	d2 = base.I32_trunc_sat_f64_s(fK)
	if d2 != 0 {
		goto hR
	}
	if ab != 4 {
		goto aD
	}
hR:
	r0 = *(*int32)(unsafe.Add(a, _consts[11]))
	if ab&-129 != 67 {
		goto hS
	}
	if uint32(d2) < uint32(r0) {
		goto aD
	}
hS:
	if d2 < 1 {
		goto hT
	}
	if !(uint32(d2) < uint32(r0)) {
	}
hT:
	wL = 0
	jh = *(*int32)(unsafe.Add(a, _consts[91]))
	ji = *(*int32)(unsafe.Add(a, _consts[92]))
	if ji != 16 {
		goto hU
	}
	ac = jh << 4
	wM = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[93]))) = wM
	wN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[94]))) = ab
	K6 = *(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[95]))) = fK
	*(*int32)(unsafe.Add(a, _consts[91])) = (jh + 1) & 15
	Fn2547(m, K6, wN)
	a = m.M
	goto cj
aD:
	goto cj
hU:
	wO = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = ji + 1
	jj = (jh + ji) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[93]))) = wO
	*(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[94]))) = ab
	*(*float64)(unsafe.Add(a, uint32(jj)+uint32(_consts[95]))) = fK
	goto aD
d2:
	d3 = base.I32_trunc_sat_f64_s(fL)
	if d3 != 0 {
		goto hV
	}
	if ad != 4 {
		goto aE
	}
hV:
	r1 = *(*int32)(unsafe.Add(a, _consts[11]))
	if ad&-129 != 67 {
		goto hW
	}
	if uint32(d3) < uint32(r1) {
		goto aE
	}
hW:
	if d3 < 1 {
		goto hX
	}
	if !(uint32(d3) < uint32(r1)) {
	}
hX:
	wR = 0
	jk = *(*int32)(unsafe.Add(a, _consts[91]))
	jl = *(*int32)(unsafe.Add(a, _consts[92]))
	if jl != 16 {
		goto hY
	}
	ae = jk << 4
	wS = 0
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[93]))) = wS
	wT = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[94]))) = ad
	K7 = *(*float64)(unsafe.Add(a, uint32(ae)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(ae)+uint32(_consts[95]))) = fL
	*(*int32)(unsafe.Add(a, _consts[91])) = (jk + 1) & 15
	Fn2547(m, K7, wT)
	a = m.M
	goto ck
aE:
	goto ck
hY:
	wU = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = jl + 1
	jm = (jk + jl) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[93]))) = wU
	*(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[94]))) = ad
	*(*float64)(unsafe.Add(a, uint32(jm)+uint32(_consts[95]))) = fL
	goto aE
d3:
	d4 = base.I32_trunc_sat_f64_s(fM)
	if d4 != 0 {
		goto hZ
	}
	if af != 4 {
		goto aF
	}
hZ:
	r2 = *(*int32)(unsafe.Add(a, _consts[11]))
	if af&-129 != 67 {
		goto h0
	}
	if uint32(d4) < uint32(r2) {
		goto aF
	}
h0:
	if d4 < 1 {
		goto h1
	}
	if !(uint32(d4) < uint32(r2)) {
	}
h1:
	wX = 0
	jn = *(*int32)(unsafe.Add(a, _consts[91]))
	jo = *(*int32)(unsafe.Add(a, _consts[92]))
	if jo != 16 {
		goto h2
	}
	ag = jn << 4
	wY = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[93]))) = wY
	wZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[94]))) = af
	K8 = *(*float64)(unsafe.Add(a, uint32(ag)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(ag)+uint32(_consts[95]))) = fM
	*(*int32)(unsafe.Add(a, _consts[91])) = (jn + 1) & 15
	Fn2547(m, K8, wZ)
	a = m.M
	goto cl
aF:
	goto cl
h2:
	w0 = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = jo + 1
	jp = (jn + jo) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[93]))) = w0
	*(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[94]))) = af
	*(*float64)(unsafe.Add(a, uint32(jp)+uint32(_consts[95]))) = fM
	goto aF
d4:
	d5 = base.I32_trunc_sat_f64_s(fN)
	if d5 != 0 {
		goto h3
	}
	if ah != 4 {
		goto aG
	}
h3:
	r3 = *(*int32)(unsafe.Add(a, _consts[11]))
	if ah&-129 != 67 {
		goto h4
	}
	if uint32(d5) < uint32(r3) {
		goto aG
	}
h4:
	if d5 < 1 {
		goto h5
	}
	if !(uint32(d5) < uint32(r3)) {
	}
h5:
	w3 = 0
	jq = *(*int32)(unsafe.Add(a, _consts[91]))
	jr = *(*int32)(unsafe.Add(a, _consts[92]))
	if jr != 16 {
		goto h6
	}
	ai = jq << 4
	w4 = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[93]))) = w4
	w5 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[94]))) = ah
	K9 = *(*float64)(unsafe.Add(a, uint32(ai)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(ai)+uint32(_consts[95]))) = fN
	*(*int32)(unsafe.Add(a, _consts[91])) = (jq + 1) & 15
	Fn2547(m, K9, w5)
	a = m.M
	goto cm
aG:
	goto cm
h6:
	w6 = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = jr + 1
	js = (jq + jr) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[93]))) = w6
	*(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[94]))) = ah
	*(*float64)(unsafe.Add(a, uint32(js)+uint32(_consts[95]))) = fN
	goto aG
d5:
	d6 = base.I32_trunc_sat_f64_s(fO)
	if d6 != 0 {
		goto h7
	}
	if aj != 4 {
		goto aH
	}
h7:
	r4 = *(*int32)(unsafe.Add(a, _consts[11]))
	if aj&-129 != 67 {
		goto h8
	}
	if uint32(d6) < uint32(r4) {
		goto aH
	}
h8:
	if d6 < 1 {
		goto h9
	}
	if !(uint32(d6) < uint32(r4)) {
	}
h9:
	w9 = 0
	jt = *(*int32)(unsafe.Add(a, _consts[91]))
	ju = *(*int32)(unsafe.Add(a, _consts[92]))
	if ju != 16 {
		goto ia
	}
	ak = jt << 4
	xa = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[93]))) = xa
	xb = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[94]))) = aj
	La = *(*float64)(unsafe.Add(a, uint32(ak)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(ak)+uint32(_consts[95]))) = fO
	*(*int32)(unsafe.Add(a, _consts[91])) = (jt + 1) & 15
	Fn2547(m, La, xb)
	a = m.M
	goto cn
aH:
	goto cn
ia:
	xc = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = ju + 1
	jv = (jt + ju) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[93]))) = xc
	*(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[94]))) = aj
	*(*float64)(unsafe.Add(a, uint32(jv)+uint32(_consts[95]))) = fO
	goto aH
d6:
	d7 = base.I32_trunc_sat_f64_s(fP)
	if d7 != 0 {
		goto ib
	}
	if al != 4 {
		goto aI
	}
ib:
	r5 = *(*int32)(unsafe.Add(a, _consts[11]))
	if al&-129 != 67 {
		goto ic
	}
	if uint32(d7) < uint32(r5) {
		goto aI
	}
ic:
	if d7 < 1 {
		goto id
	}
	if !(uint32(d7) < uint32(r5)) {
	}
id:
	xf = 0
	jw = *(*int32)(unsafe.Add(a, _consts[91]))
	jx = *(*int32)(unsafe.Add(a, _consts[92]))
	if jx != 16 {
		goto ie
	}
	am = jw << 4
	xg = 0
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[93]))) = xg
	xh = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[94]))) = al
	Lb = *(*float64)(unsafe.Add(a, uint32(am)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(am)+uint32(_consts[95]))) = fP
	*(*int32)(unsafe.Add(a, _consts[91])) = (jw + 1) & 15
	Fn2547(m, Lb, xh)
	a = m.M
	goto co
aI:
	goto co
ie:
	xi = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = jx + 1
	jy = (jw + jx) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[93]))) = xi
	*(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[94]))) = al
	*(*float64)(unsafe.Add(a, uint32(jy)+uint32(_consts[95]))) = fP
	goto aI
d7:
	d8 = base.I32_trunc_sat_f64_s(fQ)
	if d8 != 0 {
		goto ig
	}
	if an != 4 {
		goto aJ
	}
ig:
	r6 = *(*int32)(unsafe.Add(a, _consts[11]))
	if an&-129 != 67 {
		goto ih
	}
	if uint32(d8) < uint32(r6) {
		goto aJ
	}
ih:
	if d8 < 1 {
		goto ii
	}
	if !(uint32(d8) < uint32(r6)) {
	}
ii:
	xl = 0
	jz = *(*int32)(unsafe.Add(a, _consts[91]))
	jA = *(*int32)(unsafe.Add(a, _consts[92]))
	if jA != 16 {
		goto ij
	}
	ao = jz << 4
	xm = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[93]))) = xm
	xn = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[94]))) = an
	Lc = *(*float64)(unsafe.Add(a, uint32(ao)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(ao)+uint32(_consts[95]))) = fQ
	*(*int32)(unsafe.Add(a, _consts[91])) = (jz + 1) & 15
	Fn2547(m, Lc, xn)
	a = m.M
	goto cp
aJ:
	goto cp
ij:
	xo = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = jA + 1
	jB = (jz + jA) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[93]))) = xo
	*(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[94]))) = an
	*(*float64)(unsafe.Add(a, uint32(jB)+uint32(_consts[95]))) = fQ
	goto aJ
d8:
	d9 = base.I32_trunc_sat_f64_s(fR)
	if d9 != 0 {
		goto ik
	}
	if ap != 4 {
		goto aK
	}
ik:
	r7 = *(*int32)(unsafe.Add(a, _consts[11]))
	if ap&-129 != 67 {
		goto il
	}
	if uint32(d9) < uint32(r7) {
		goto aK
	}
il:
	if d9 < 1 {
		goto im
	}
	if !(uint32(d9) < uint32(r7)) {
	}
im:
	xr = 0
	jC = *(*int32)(unsafe.Add(a, _consts[91]))
	jD = *(*int32)(unsafe.Add(a, _consts[92]))
	if jD != 16 {
		goto in
	}
	aq = jC << 4
	xs = 0
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[93]))) = xs
	xt = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[94]))) = ap
	Ld = *(*float64)(unsafe.Add(a, uint32(aq)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(aq)+uint32(_consts[95]))) = fR
	*(*int32)(unsafe.Add(a, _consts[91])) = (jC + 1) & 15
	Fn2547(m, Ld, xt)
	a = m.M
	goto cq
aK:
	goto cq
in:
	xu = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = jD + 1
	jE = (jC + jD) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[93]))) = xu
	*(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[94]))) = ap
	*(*float64)(unsafe.Add(a, uint32(jE)+uint32(_consts[95]))) = fR
	goto aK
d9:
	ea = base.I32_trunc_sat_f64_s(fS)
	if ea != 0 {
		goto io
	}
	if ar != 4 {
		goto aL
	}
io:
	r8 = *(*int32)(unsafe.Add(a, _consts[11]))
	if ar&-129 != 67 {
		goto ip
	}
	if uint32(ea) < uint32(r8) {
		goto aL
	}
ip:
	if ea < 1 {
		goto iq
	}
	if !(uint32(ea) < uint32(r8)) {
	}
iq:
	xx = 0
	jF = *(*int32)(unsafe.Add(a, _consts[91]))
	jG = *(*int32)(unsafe.Add(a, _consts[92]))
	if jG != 16 {
		goto ir
	}
	as = jF << 4
	xy = 0
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[93]))) = xy
	xz = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[94]))) = ar
	Le = *(*float64)(unsafe.Add(a, uint32(as)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(as)+uint32(_consts[95]))) = fS
	*(*int32)(unsafe.Add(a, _consts[91])) = (jF + 1) & 15
	Fn2547(m, Le, xz)
	a = m.M
	goto cr
aL:
	goto cr
ir:
	xA = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = jG + 1
	jH = (jF + jG) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[93]))) = xA
	*(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[94]))) = ar
	*(*float64)(unsafe.Add(a, uint32(jH)+uint32(_consts[95]))) = fS
	goto aL
ea:
	eb = base.I32_trunc_sat_f64_s(fT)
	if eb != 0 {
		goto is
	}
	if at != 4 {
		goto aM
	}
is:
	r9 = *(*int32)(unsafe.Add(a, _consts[11]))
	if at&-129 != 67 {
		goto it
	}
	if uint32(eb) < uint32(r9) {
		goto aM
	}
it:
	if eb < 1 {
		goto iu
	}
	if !(uint32(eb) < uint32(r9)) {
	}
iu:
	xD = 0
	jI = *(*int32)(unsafe.Add(a, _consts[91]))
	jJ = *(*int32)(unsafe.Add(a, _consts[92]))
	if jJ != 16 {
		goto iv
	}
	au = jI << 4
	xE = 0
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[93]))) = xE
	xF = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[94]))) = at
	Lf = *(*float64)(unsafe.Add(a, uint32(au)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(au)+uint32(_consts[95]))) = fT
	*(*int32)(unsafe.Add(a, _consts[91])) = (jI + 1) & 15
	Fn2547(m, Lf, xF)
	a = m.M
	goto cs
aM:
	goto cs
iv:
	xG = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = jJ + 1
	jK = (jI + jJ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[93]))) = xG
	*(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[94]))) = at
	*(*float64)(unsafe.Add(a, uint32(jK)+uint32(_consts[95]))) = fT
	goto aM
eb:
	ec = base.I32_trunc_sat_f64_s(fU)
	if ec != 0 {
		goto iw
	}
	if av != 4 {
		goto aN
	}
iw:
	sa = *(*int32)(unsafe.Add(a, _consts[11]))
	if av&-129 != 67 {
		goto ix
	}
	if uint32(ec) < uint32(sa) {
		goto aN
	}
ix:
	if ec < 1 {
		goto iy
	}
	if !(uint32(ec) < uint32(sa)) {
	}
iy:
	xJ = 0
	jL = *(*int32)(unsafe.Add(a, _consts[91]))
	jM = *(*int32)(unsafe.Add(a, _consts[92]))
	if jM != 16 {
		goto iz
	}
	aw = jL << 4
	xK = 0
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[93]))) = xK
	xL = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[94]))) = av
	Lg = *(*float64)(unsafe.Add(a, uint32(aw)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(aw)+uint32(_consts[95]))) = fU
	*(*int32)(unsafe.Add(a, _consts[91])) = (jL + 1) & 15
	Fn2547(m, Lg, xL)
	a = m.M
	goto ct
aN:
	goto ct
iz:
	xM = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = jM + 1
	jN = (jL + jM) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[93]))) = xM
	*(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[94]))) = av
	*(*float64)(unsafe.Add(a, uint32(jN)+uint32(_consts[95]))) = fU
	goto aN
ec:
	ed = base.I32_trunc_sat_f64_s(fV)
	if ed != 0 {
		goto iA
	}
	if ax != 4 {
		goto aO
	}
iA:
	sb = *(*int32)(unsafe.Add(a, _consts[11]))
	if ax&-129 != 67 {
		goto iB
	}
	if uint32(ed) < uint32(sb) {
		goto aO
	}
iB:
	if ed < 1 {
		goto iC
	}
	if !(uint32(ed) < uint32(sb)) {
	}
iC:
	xP = 0
	jO = *(*int32)(unsafe.Add(a, _consts[91]))
	jP = *(*int32)(unsafe.Add(a, _consts[92]))
	if jP != 16 {
		goto iD
	}
	ay = jO << 4
	xQ = 0
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[93]))) = xQ
	xR = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[94]))) = ax
	Lh = *(*float64)(unsafe.Add(a, uint32(ay)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(ay)+uint32(_consts[95]))) = fV
	*(*int32)(unsafe.Add(a, _consts[91])) = (jO + 1) & 15
	Fn2547(m, Lh, xR)
	a = m.M
	goto cu
aO:
	goto cu
iD:
	xS = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = jP + 1
	jQ = (jO + jP) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[93]))) = xS
	*(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[94]))) = ax
	*(*float64)(unsafe.Add(a, uint32(jQ)+uint32(_consts[95]))) = fV
	goto aO
ed:
	ee = base.I32_trunc_sat_f64_s(fW)
	if ee != 0 {
		goto iE
	}
	if az != 4 {
		goto aP
	}
iE:
	sc = *(*int32)(unsafe.Add(a, _consts[11]))
	if az&-129 != 67 {
		goto iF
	}
	if uint32(ee) < uint32(sc) {
		goto aP
	}
iF:
	if ee < 1 {
		goto iG
	}
	if !(uint32(ee) < uint32(sc)) {
	}
iG:
	xV = 0
	jR = *(*int32)(unsafe.Add(a, _consts[91]))
	jS = *(*int32)(unsafe.Add(a, _consts[92]))
	if jS != 16 {
		goto iH
	}
	aA = jR << 4
	xW = 0
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[93]))) = xW
	xX = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[94]))) = az
	Li = *(*float64)(unsafe.Add(a, uint32(aA)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(aA)+uint32(_consts[95]))) = fW
	*(*int32)(unsafe.Add(a, _consts[91])) = (jR + 1) & 15
	Fn2547(m, Li, xX)
	a = m.M
	goto cv
aP:
	goto cv
iH:
	xY = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = jS + 1
	jT = (jR + jS) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[93]))) = xY
	*(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[94]))) = az
	*(*float64)(unsafe.Add(a, uint32(jT)+uint32(_consts[95]))) = fW
	goto aP
ee:
	ef = base.I32_trunc_sat_f64_s(fX)
	if ef != 0 {
		goto iI
	}
	if aB != 4 {
		goto aQ
	}
iI:
	sd = *(*int32)(unsafe.Add(a, _consts[11]))
	if aB&-129 != 67 {
		goto iJ
	}
	if uint32(ef) < uint32(sd) {
		goto aQ
	}
iJ:
	if ef < 1 {
		goto iK
	}
	if !(uint32(ef) < uint32(sd)) {
	}
iK:
	x1 = 0
	jU = *(*int32)(unsafe.Add(a, _consts[91]))
	jV = *(*int32)(unsafe.Add(a, _consts[92]))
	if jV != 16 {
		goto iL
	}
	aC = jU << 4
	x2 = 0
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[93]))) = x2
	x3 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[94]))) = aB
	Lj = *(*float64)(unsafe.Add(a, uint32(aC)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(aC)+uint32(_consts[95]))) = fX
	*(*int32)(unsafe.Add(a, _consts[91])) = (jU + 1) & 15
	Fn2547(m, Lj, x3)
	a = m.M
	goto cw
aQ:
	goto cw
iL:
	x4 = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = jV + 1
	jW = (jU + jV) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[93]))) = x4
	*(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[94]))) = aB
	*(*float64)(unsafe.Add(a, uint32(jW)+uint32(_consts[95]))) = fX
	goto aQ
ef:
	eg = base.I32_trunc_sat_f64_s(fY)
	if eg != 0 {
		goto iM
	}
	if aD != 4 {
		goto aR
	}
iM:
	se = *(*int32)(unsafe.Add(a, _consts[11]))
	if aD&-129 != 67 {
		goto iN
	}
	if uint32(eg) < uint32(se) {
		goto aR
	}
iN:
	if eg < 1 {
		goto iO
	}
	if !(uint32(eg) < uint32(se)) {
	}
iO:
	x7 = 0
	jX = *(*int32)(unsafe.Add(a, _consts[91]))
	jY = *(*int32)(unsafe.Add(a, _consts[92]))
	if jY != 16 {
		goto iP
	}
	aE = jX << 4
	x8 = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[93]))) = x8
	x9 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[94]))) = aD
	Lk = *(*float64)(unsafe.Add(a, uint32(aE)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(aE)+uint32(_consts[95]))) = fY
	*(*int32)(unsafe.Add(a, _consts[91])) = (jX + 1) & 15
	Fn2547(m, Lk, x9)
	a = m.M
	goto cx
aR:
	goto cx
iP:
	ya = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = jY + 1
	jZ = (jX + jY) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[93]))) = ya
	*(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[94]))) = aD
	*(*float64)(unsafe.Add(a, uint32(jZ)+uint32(_consts[95]))) = fY
	goto aR
eg:
	eh = base.I32_trunc_sat_f64_s(fZ)
	if eh != 0 {
		goto iQ
	}
	if aF != 4 {
		goto aS
	}
iQ:
	sf = *(*int32)(unsafe.Add(a, _consts[11]))
	if aF&-129 != 67 {
		goto iR
	}
	if uint32(eh) < uint32(sf) {
		goto aS
	}
iR:
	if eh < 1 {
		goto iS
	}
	if !(uint32(eh) < uint32(sf)) {
	}
iS:
	yd = 0
	j0 = *(*int32)(unsafe.Add(a, _consts[91]))
	j1 = *(*int32)(unsafe.Add(a, _consts[92]))
	if j1 != 16 {
		goto iT
	}
	aG = j0 << 4
	ye = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[93]))) = ye
	yf = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[94]))) = aF
	Ll = *(*float64)(unsafe.Add(a, uint32(aG)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(aG)+uint32(_consts[95]))) = fZ
	*(*int32)(unsafe.Add(a, _consts[91])) = (j0 + 1) & 15
	Fn2547(m, Ll, yf)
	a = m.M
	goto cy
aS:
	goto cy
iT:
	yg = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = j1 + 1
	j2 = (j0 + j1) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[93]))) = yg
	*(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[94]))) = aF
	*(*float64)(unsafe.Add(a, uint32(j2)+uint32(_consts[95]))) = fZ
	goto aS
eh:
	j4 = base.I32_trunc_sat_f64_s(f0)
	if j4 != 0 {
		goto iU
	}
iV:
	goto c
iU:
	yj = *(*int32)(unsafe.Add(a, _consts[11]))
	if j4 < 1 {
		goto iW
	}
	if !(uint32(j4) < uint32(yj)) {
	}
iW:
	yk = 0
	j5 = *(*int32)(unsafe.Add(a, _consts[91]))
	j6 = *(*int32)(unsafe.Add(a, _consts[92]))
	if j6 == 16 {
		aH = j5 << 4
		yl = 0
		*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[93]))) = yl
		ym = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[94]))) = j3
		Lm = *(*float64)(unsafe.Add(a, uint32(aH)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(aH)+uint32(_consts[95]))) = f0
		*(*int32)(unsafe.Add(a, _consts[91])) = (j5 + 1) & 15
		Fn2547(m, Lm, ym)
		a = m.M
		goto c
	}
	yn = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = j6 + 1
	j7 = (j5 + j6) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[93]))) = yn
	*(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[94]))) = j3
	*(*float64)(unsafe.Add(a, uint32(j7)+uint32(_consts[95]))) = f0
	goto iV
ei:
	ei = base.I32_trunc_sat_f64_s(f1)
	if ei != 0 {
		goto iX
	}
	if aI != 4 {
		goto aT
	}
iX:
	sh = *(*int32)(unsafe.Add(a, _consts[11]))
	if aI&-129 != 67 {
		goto iY
	}
	if uint32(ei) < uint32(sh) {
		goto aT
	}
iY:
	if ei < 1 {
		goto iZ
	}
	if !(uint32(ei) < uint32(sh)) {
	}
iZ:
	yq = 0
	j8 = *(*int32)(unsafe.Add(a, _consts[91]))
	j9 = *(*int32)(unsafe.Add(a, _consts[92]))
	if j9 != 16 {
		goto i0
	}
	aJ = j8 << 4
	yr = 0
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[93]))) = yr
	ys = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[94]))) = aI
	Ln = *(*float64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[95]))) = f1
	*(*int32)(unsafe.Add(a, _consts[91])) = (j8 + 1) & 15
	Fn2547(m, Ln, ys)
	a = m.M
	goto cz
aT:
	goto cz
i0:
	yt = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = j9 + 1
	ka = (j8 + j9) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[93]))) = yt
	*(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[94]))) = aI
	*(*float64)(unsafe.Add(a, uint32(ka)+uint32(_consts[95]))) = f1
	goto aT
ej:
	kc = base.I32_trunc_sat_f64_s(f2)
	if kc != 0 {
		goto i1
	}
i2:
	goto d
i1:
	yw = *(*int32)(unsafe.Add(a, _consts[11]))
	if kc < 1 {
		goto i3
	}
	if !(uint32(kc) < uint32(yw)) {
	}
i3:
	yx = 0
	kd = *(*int32)(unsafe.Add(a, _consts[91]))
	ke = *(*int32)(unsafe.Add(a, _consts[92]))
	if ke == 16 {
		aK = kd << 4
		yy = 0
		*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[93]))) = yy
		yz = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[94]))) = kb
		Lo = *(*float64)(unsafe.Add(a, uint32(aK)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(aK)+uint32(_consts[95]))) = f2
		*(*int32)(unsafe.Add(a, _consts[91])) = (kd + 1) & 15
		Fn2547(m, Lo, yz)
		a = m.M
		goto d
	}
	yA = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = ke + 1
	kf = (kd + ke) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[93]))) = yA
	*(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[94]))) = kb
	*(*float64)(unsafe.Add(a, uint32(kf)+uint32(_consts[95]))) = f2
	goto i2
ek:
	ej = base.I32_trunc_sat_f64_s(f3)
	if ej != 0 {
		goto i4
	}
	if aL != 4 {
		goto aU
	}
i4:
	sj = *(*int32)(unsafe.Add(a, _consts[11]))
	if aL&-129 != 67 {
		goto i5
	}
	if uint32(ej) < uint32(sj) {
		goto aU
	}
i5:
	if ej < 1 {
		goto i6
	}
	if !(uint32(ej) < uint32(sj)) {
	}
i6:
	yD = 0
	kg = *(*int32)(unsafe.Add(a, _consts[91]))
	kh = *(*int32)(unsafe.Add(a, _consts[92]))
	if kh != 16 {
		goto i7
	}
	aM = kg << 4
	yE = 0
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[93]))) = yE
	yF = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[94]))) = aL
	Lp = *(*float64)(unsafe.Add(a, uint32(aM)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(aM)+uint32(_consts[95]))) = f3
	*(*int32)(unsafe.Add(a, _consts[91])) = (kg + 1) & 15
	Fn2547(m, Lp, yF)
	a = m.M
	goto cA
aU:
	goto cA
i7:
	yG = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = kh + 1
	ki = (kg + kh) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[93]))) = yG
	*(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[94]))) = aL
	*(*float64)(unsafe.Add(a, uint32(ki)+uint32(_consts[95]))) = f3
	goto aU
el:
	ek = base.I32_trunc_sat_f64_s(f4)
	if ek != 0 {
		goto i8
	}
	if aN != 4 {
		goto aV
	}
i8:
	sk = *(*int32)(unsafe.Add(a, _consts[11]))
	if aN&-129 != 67 {
		goto i9
	}
	if uint32(ek) < uint32(sk) {
		goto aV
	}
i9:
	if ek < 1 {
		goto ja
	}
	if !(uint32(ek) < uint32(sk)) {
	}
ja:
	yJ = 0
	kj = *(*int32)(unsafe.Add(a, _consts[91]))
	kk = *(*int32)(unsafe.Add(a, _consts[92]))
	if kk != 16 {
		goto jb
	}
	aO = kj << 4
	yK = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[93]))) = yK
	yL = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[94]))) = aN
	Lq = *(*float64)(unsafe.Add(a, uint32(aO)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(aO)+uint32(_consts[95]))) = f4
	*(*int32)(unsafe.Add(a, _consts[91])) = (kj + 1) & 15
	Fn2547(m, Lq, yL)
	a = m.M
	goto cB
aV:
	goto cB
jb:
	yM = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = kk + 1
	kl = (kj + kk) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[93]))) = yM
	*(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[94]))) = aN
	*(*float64)(unsafe.Add(a, uint32(kl)+uint32(_consts[95]))) = f4
	goto aV
em:
	el = base.I32_trunc_sat_f64_s(f5)
	if el != 0 {
		goto jc
	}
	if aP != 4 {
		goto aW
	}
jc:
	sl = *(*int32)(unsafe.Add(a, _consts[11]))
	if aP&-129 != 67 {
		goto jd
	}
	if uint32(el) < uint32(sl) {
		goto aW
	}
jd:
	if el < 1 {
		goto je
	}
	if !(uint32(el) < uint32(sl)) {
	}
je:
	yP = 0
	km = *(*int32)(unsafe.Add(a, _consts[91]))
	kn = *(*int32)(unsafe.Add(a, _consts[92]))
	if kn != 16 {
		goto jf
	}
	aQ = km << 4
	yQ = 0
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[93]))) = yQ
	yR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[94]))) = aP
	Lr = *(*float64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[95]))) = f5
	*(*int32)(unsafe.Add(a, _consts[91])) = (km + 1) & 15
	Fn2547(m, Lr, yR)
	a = m.M
	goto cC
aW:
	goto cC
jf:
	yS = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = kn + 1
	ko = (km + kn) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[93]))) = yS
	*(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[94]))) = aP
	*(*float64)(unsafe.Add(a, uint32(ko)+uint32(_consts[95]))) = f5
	goto aW
en:
	em = base.I32_trunc_sat_f64_s(f6)
	if em != 0 {
		goto jg
	}
	if aR != 4 {
		goto aX
	}
jg:
	sm = *(*int32)(unsafe.Add(a, _consts[11]))
	if aR&-129 != 67 {
		goto jh
	}
	if uint32(em) < uint32(sm) {
		goto aX
	}
jh:
	if em < 1 {
		goto ji
	}
	if !(uint32(em) < uint32(sm)) {
	}
ji:
	yV = 0
	kp = *(*int32)(unsafe.Add(a, _consts[91]))
	kq = *(*int32)(unsafe.Add(a, _consts[92]))
	if kq != 16 {
		goto jj
	}
	aS = kp << 4
	yW = 0
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[93]))) = yW
	yX = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[94]))) = aR
	Ls = *(*float64)(unsafe.Add(a, uint32(aS)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(aS)+uint32(_consts[95]))) = f6
	*(*int32)(unsafe.Add(a, _consts[91])) = (kp + 1) & 15
	Fn2547(m, Ls, yX)
	a = m.M
	goto cD
aX:
	goto cD
jj:
	yY = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = kq + 1
	kr = (kp + kq) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[93]))) = yY
	*(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[94]))) = aR
	*(*float64)(unsafe.Add(a, uint32(kr)+uint32(_consts[95]))) = f6
	goto aX
eo:
	en = base.I32_trunc_sat_f64_s(f7)
	if en != 0 {
		goto jk
	}
	if aT != 4 {
		goto aY
	}
jk:
	sn = *(*int32)(unsafe.Add(a, _consts[11]))
	if aT&-129 != 67 {
		goto jl
	}
	if uint32(en) < uint32(sn) {
		goto aY
	}
jl:
	if en < 1 {
		goto jm
	}
	if !(uint32(en) < uint32(sn)) {
	}
jm:
	y1 = 0
	ks = *(*int32)(unsafe.Add(a, _consts[91]))
	kt = *(*int32)(unsafe.Add(a, _consts[92]))
	if kt != 16 {
		goto jn
	}
	aU = ks << 4
	y2 = 0
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[93]))) = y2
	y3 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[94]))) = aT
	Lt = *(*float64)(unsafe.Add(a, uint32(aU)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(aU)+uint32(_consts[95]))) = f7
	*(*int32)(unsafe.Add(a, _consts[91])) = (ks + 1) & 15
	Fn2547(m, Lt, y3)
	a = m.M
	goto cE
aY:
	goto cE
jn:
	y4 = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = kt + 1
	ku = (ks + kt) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[93]))) = y4
	*(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[94]))) = aT
	*(*float64)(unsafe.Add(a, uint32(ku)+uint32(_consts[95]))) = f7
	goto aY
ep:
	eo = base.I32_trunc_sat_f64_s(f8)
	if eo != 0 {
		goto jo
	}
	if aV != 4 {
		goto aZ
	}
jo:
	so = *(*int32)(unsafe.Add(a, _consts[11]))
	if aV&-129 != 67 {
		goto jp
	}
	if uint32(eo) < uint32(so) {
		goto aZ
	}
jp:
	if eo < 1 {
		goto jq
	}
	if !(uint32(eo) < uint32(so)) {
	}
jq:
	y7 = 0
	kv = *(*int32)(unsafe.Add(a, _consts[91]))
	kw = *(*int32)(unsafe.Add(a, _consts[92]))
	if kw != 16 {
		goto jr
	}
	aW = kv << 4
	y8 = 0
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[93]))) = y8
	y9 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[94]))) = aV
	Lu = *(*float64)(unsafe.Add(a, uint32(aW)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(aW)+uint32(_consts[95]))) = f8
	*(*int32)(unsafe.Add(a, _consts[91])) = (kv + 1) & 15
	Fn2547(m, Lu, y9)
	a = m.M
	goto cF
aZ:
	goto cF
jr:
	za = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = kw + 1
	kx = (kv + kw) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[93]))) = za
	*(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[94]))) = aV
	*(*float64)(unsafe.Add(a, uint32(kx)+uint32(_consts[95]))) = f8
	goto aZ
eq:
	ep = base.I32_trunc_sat_f64_s(f9)
	if ep != 0 {
		goto js
	}
	if aX != 4 {
		goto a0
	}
js:
	sp = *(*int32)(unsafe.Add(a, _consts[11]))
	if aX&-129 != 67 {
		goto jt
	}
	if uint32(ep) < uint32(sp) {
		goto a0
	}
jt:
	if ep < 1 {
		goto ju
	}
	if !(uint32(ep) < uint32(sp)) {
	}
ju:
	zd = 0
	ky = *(*int32)(unsafe.Add(a, _consts[91]))
	kz = *(*int32)(unsafe.Add(a, _consts[92]))
	if kz != 16 {
		goto jv
	}
	aY = ky << 4
	ze = 0
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[93]))) = ze
	zf = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[94]))) = aX
	Lv = *(*float64)(unsafe.Add(a, uint32(aY)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(aY)+uint32(_consts[95]))) = f9
	*(*int32)(unsafe.Add(a, _consts[91])) = (ky + 1) & 15
	Fn2547(m, Lv, zf)
	a = m.M
	goto cG
a0:
	goto cG
jv:
	zg = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = kz + 1
	kA = (ky + kz) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[93]))) = zg
	*(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[94]))) = aX
	*(*float64)(unsafe.Add(a, uint32(kA)+uint32(_consts[95]))) = f9
	goto a0
er:
	eq = base.I32_trunc_sat_f64_s(ga)
	if eq != 0 {
		goto jw
	}
	if aZ != 4 {
		goto a1
	}
jw:
	sq = *(*int32)(unsafe.Add(a, _consts[11]))
	if aZ&-129 != 67 {
		goto jx
	}
	if uint32(eq) < uint32(sq) {
		goto a1
	}
jx:
	if eq < 1 {
		goto jy
	}
	if !(uint32(eq) < uint32(sq)) {
	}
jy:
	zj = 0
	kB = *(*int32)(unsafe.Add(a, _consts[91]))
	kC = *(*int32)(unsafe.Add(a, _consts[92]))
	if kC != 16 {
		goto jz
	}
	a0 = kB << 4
	zk = 0
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[93]))) = zk
	zl = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[94]))) = aZ
	Lw = *(*float64)(unsafe.Add(a, uint32(a0)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(a0)+uint32(_consts[95]))) = ga
	*(*int32)(unsafe.Add(a, _consts[91])) = (kB + 1) & 15
	Fn2547(m, Lw, zl)
	a = m.M
	goto cH
a1:
	goto cH
jz:
	zm = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = kC + 1
	kD = (kB + kC) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[93]))) = zm
	*(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[94]))) = aZ
	*(*float64)(unsafe.Add(a, uint32(kD)+uint32(_consts[95]))) = ga
	goto a1
es:
	kF = base.I32_trunc_sat_f64_s(gb)
	if kF != 0 {
		goto jA
	}
jB:
	goto e
jA:
	zp = *(*int32)(unsafe.Add(a, _consts[11]))
	if kF < 1 {
		goto jC
	}
	if !(uint32(kF) < uint32(zp)) {
	}
jC:
	zq = 0
	kG = *(*int32)(unsafe.Add(a, _consts[91]))
	kH = *(*int32)(unsafe.Add(a, _consts[92]))
	if kH == 16 {
		a1 = kG << 4
		zr = 0
		*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[93]))) = zr
		zs = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[94]))) = kE
		Lx = *(*float64)(unsafe.Add(a, uint32(a1)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(a1)+uint32(_consts[95]))) = gb
		*(*int32)(unsafe.Add(a, _consts[91])) = (kG + 1) & 15
		Fn2547(m, Lx, zs)
		a = m.M
		goto e
	}
	zt = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = kH + 1
	kI = (kG + kH) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[93]))) = zt
	*(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[94]))) = kE
	*(*float64)(unsafe.Add(a, uint32(kI)+uint32(_consts[95]))) = gb
	goto jB
et:
	er = base.I32_trunc_sat_f64_s(gc)
	if er != 0 {
		goto jD
	}
	if a2 != 4 {
		goto a2
	}
jD:
	ss = *(*int32)(unsafe.Add(a, _consts[11]))
	if a2&-129 != 67 {
		goto jE
	}
	if uint32(er) < uint32(ss) {
		goto a2
	}
jE:
	if er < 1 {
		goto jF
	}
	if !(uint32(er) < uint32(ss)) {
	}
jF:
	zw = 0
	kJ = *(*int32)(unsafe.Add(a, _consts[91]))
	kK = *(*int32)(unsafe.Add(a, _consts[92]))
	if kK != 16 {
		goto jG
	}
	a3 = kJ << 4
	zx = 0
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[93]))) = zx
	zy = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[94]))) = a2
	Ly = *(*float64)(unsafe.Add(a, uint32(a3)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(a3)+uint32(_consts[95]))) = gc
	*(*int32)(unsafe.Add(a, _consts[91])) = (kJ + 1) & 15
	Fn2547(m, Ly, zy)
	a = m.M
	goto cI
a2:
	goto cI
jG:
	zz = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = kK + 1
	kL = (kJ + kK) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[93]))) = zz
	*(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[94]))) = a2
	*(*float64)(unsafe.Add(a, uint32(kL)+uint32(_consts[95]))) = gc
	goto a2
eu:
	es = base.I32_trunc_sat_f64_s(gd)
	if es != 0 {
		goto jH
	}
	if a4 != 4 {
		goto a3
	}
jH:
	st = *(*int32)(unsafe.Add(a, _consts[11]))
	if a4&-129 != 67 {
		goto jI
	}
	if uint32(es) < uint32(st) {
		goto a3
	}
jI:
	if es < 1 {
		goto jJ
	}
	if !(uint32(es) < uint32(st)) {
	}
jJ:
	zC = 0
	kM = *(*int32)(unsafe.Add(a, _consts[91]))
	kN = *(*int32)(unsafe.Add(a, _consts[92]))
	if kN != 16 {
		goto jK
	}
	a5 = kM << 4
	zD = 0
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[93]))) = zD
	zE = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[94]))) = a4
	Lz = *(*float64)(unsafe.Add(a, uint32(a5)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(a5)+uint32(_consts[95]))) = gd
	*(*int32)(unsafe.Add(a, _consts[91])) = (kM + 1) & 15
	Fn2547(m, Lz, zE)
	a = m.M
	goto cJ
a3:
	goto cJ
jK:
	zF = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = kN + 1
	kO = (kM + kN) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[93]))) = zF
	*(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[94]))) = a4
	*(*float64)(unsafe.Add(a, uint32(kO)+uint32(_consts[95]))) = gd
	goto a3
ev:
	et = base.I32_trunc_sat_f64_s(ge)
	if et != 0 {
		goto jL
	}
	if a6 != 4 {
		goto a4
	}
jL:
	su = *(*int32)(unsafe.Add(a, _consts[11]))
	if a6&-129 != 67 {
		goto jM
	}
	if uint32(et) < uint32(su) {
		goto a4
	}
jM:
	if et < 1 {
		goto jN
	}
	if !(uint32(et) < uint32(su)) {
	}
jN:
	zI = 0
	kP = *(*int32)(unsafe.Add(a, _consts[91]))
	kQ = *(*int32)(unsafe.Add(a, _consts[92]))
	if kQ != 16 {
		goto jO
	}
	a7 = kP << 4
	zJ = 0
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[93]))) = zJ
	zK = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[94]))) = a6
	LA = *(*float64)(unsafe.Add(a, uint32(a7)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(a7)+uint32(_consts[95]))) = ge
	*(*int32)(unsafe.Add(a, _consts[91])) = (kP + 1) & 15
	Fn2547(m, LA, zK)
	a = m.M
	goto cK
a4:
	goto cK
jO:
	zL = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = kQ + 1
	kR = (kP + kQ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[93]))) = zL
	*(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[94]))) = a6
	*(*float64)(unsafe.Add(a, uint32(kR)+uint32(_consts[95]))) = ge
	goto a4
ew:
	eu = base.I32_trunc_sat_f64_s(gf)
	if eu != 0 {
		goto jP
	}
	if a8 != 4 {
		goto a5
	}
jP:
	sv = *(*int32)(unsafe.Add(a, _consts[11]))
	if a8&-129 != 67 {
		goto jQ
	}
	if uint32(eu) < uint32(sv) {
		goto a5
	}
jQ:
	if eu < 1 {
		goto jR
	}
	if !(uint32(eu) < uint32(sv)) {
	}
jR:
	zO = 0
	kS = *(*int32)(unsafe.Add(a, _consts[91]))
	kT = *(*int32)(unsafe.Add(a, _consts[92]))
	if kT != 16 {
		goto jS
	}
	a9 = kS << 4
	zP = 0
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[93]))) = zP
	zQ = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[94]))) = a8
	LB = *(*float64)(unsafe.Add(a, uint32(a9)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(a9)+uint32(_consts[95]))) = gf
	*(*int32)(unsafe.Add(a, _consts[91])) = (kS + 1) & 15
	Fn2547(m, LB, zQ)
	a = m.M
	goto cL
a5:
	goto cL
jS:
	zR = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = kT + 1
	kU = (kS + kT) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[93]))) = zR
	*(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[94]))) = a8
	*(*float64)(unsafe.Add(a, uint32(kU)+uint32(_consts[95]))) = gf
	goto a5
ex:
	ev = base.I32_trunc_sat_f64_s(gg)
	if ev != 0 {
		goto jT
	}
	if ba != 4 {
		goto a6
	}
jT:
	sw = *(*int32)(unsafe.Add(a, _consts[11]))
	if ba&-129 != 67 {
		goto jU
	}
	if uint32(ev) < uint32(sw) {
		goto a6
	}
jU:
	if ev < 1 {
		goto jV
	}
	if !(uint32(ev) < uint32(sw)) {
	}
jV:
	zU = 0
	kV = *(*int32)(unsafe.Add(a, _consts[91]))
	kW = *(*int32)(unsafe.Add(a, _consts[92]))
	if kW != 16 {
		goto jW
	}
	bb = kV << 4
	zV = 0
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[93]))) = zV
	zW = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[94]))) = ba
	LC = *(*float64)(unsafe.Add(a, uint32(bb)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(bb)+uint32(_consts[95]))) = gg
	*(*int32)(unsafe.Add(a, _consts[91])) = (kV + 1) & 15
	Fn2547(m, LC, zW)
	a = m.M
	goto cM
a6:
	goto cM
jW:
	zX = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = kW + 1
	kX = (kV + kW) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[93]))) = zX
	*(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[94]))) = ba
	*(*float64)(unsafe.Add(a, uint32(kX)+uint32(_consts[95]))) = gg
	goto a6
ey:
	ew = base.I32_trunc_sat_f64_s(gh)
	if ew != 0 {
		goto jX
	}
	if bc != 4 {
		goto a7
	}
jX:
	sx = *(*int32)(unsafe.Add(a, _consts[11]))
	if bc&-129 != 67 {
		goto jY
	}
	if uint32(ew) < uint32(sx) {
		goto a7
	}
jY:
	if ew < 1 {
		goto jZ
	}
	if !(uint32(ew) < uint32(sx)) {
	}
jZ:
	z0 = 0
	kY = *(*int32)(unsafe.Add(a, _consts[91]))
	kZ = *(*int32)(unsafe.Add(a, _consts[92]))
	if kZ != 16 {
		goto j0
	}
	bd = kY << 4
	z1 = 0
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[93]))) = z1
	z2 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[94]))) = bc
	LD = *(*float64)(unsafe.Add(a, uint32(bd)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(bd)+uint32(_consts[95]))) = gh
	*(*int32)(unsafe.Add(a, _consts[91])) = (kY + 1) & 15
	Fn2547(m, LD, z2)
	a = m.M
	goto cN
a7:
	goto cN
j0:
	z3 = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = kZ + 1
	k0 = (kY + kZ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[93]))) = z3
	*(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[94]))) = bc
	*(*float64)(unsafe.Add(a, uint32(k0)+uint32(_consts[95]))) = gh
	goto a7
ez:
	ex = base.I32_trunc_sat_f64_s(gi)
	if ex != 0 {
		goto j1
	}
	if be != 4 {
		goto a8
	}
j1:
	sy = *(*int32)(unsafe.Add(a, _consts[11]))
	if be&-129 != 67 {
		goto j2
	}
	if uint32(ex) < uint32(sy) {
		goto a8
	}
j2:
	if ex < 1 {
		goto j3
	}
	if !(uint32(ex) < uint32(sy)) {
	}
j3:
	z6 = 0
	k1 = *(*int32)(unsafe.Add(a, _consts[91]))
	k2 = *(*int32)(unsafe.Add(a, _consts[92]))
	if k2 != 16 {
		goto j4
	}
	bf = k1 << 4
	z7 = 0
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[93]))) = z7
	z8 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[94]))) = be
	LE = *(*float64)(unsafe.Add(a, uint32(bf)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(bf)+uint32(_consts[95]))) = gi
	*(*int32)(unsafe.Add(a, _consts[91])) = (k1 + 1) & 15
	Fn2547(m, LE, z8)
	a = m.M
	goto cO
a8:
	goto cO
j4:
	z9 = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = k2 + 1
	k3 = (k1 + k2) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[93]))) = z9
	*(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[94]))) = be
	*(*float64)(unsafe.Add(a, uint32(k3)+uint32(_consts[95]))) = gi
	goto a8
eA:
	ey = base.I32_trunc_sat_f64_s(gj)
	if ey != 0 {
		goto j5
	}
	if bg != 4 {
		goto a9
	}
j5:
	sz = *(*int32)(unsafe.Add(a, _consts[11]))
	if bg&-129 != 67 {
		goto j6
	}
	if uint32(ey) < uint32(sz) {
		goto a9
	}
j6:
	if ey < 1 {
		goto j7
	}
	if !(uint32(ey) < uint32(sz)) {
	}
j7:
	Ac = 0
	k4 = *(*int32)(unsafe.Add(a, _consts[91]))
	k5 = *(*int32)(unsafe.Add(a, _consts[92]))
	if k5 != 16 {
		goto j8
	}
	bh = k4 << 4
	Ad = 0
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[93]))) = Ad
	Ae = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[94]))) = bg
	LF = *(*float64)(unsafe.Add(a, uint32(bh)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(bh)+uint32(_consts[95]))) = gj
	*(*int32)(unsafe.Add(a, _consts[91])) = (k4 + 1) & 15
	Fn2547(m, LF, Ae)
	a = m.M
	goto cP
a9:
	goto cP
j8:
	Af = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = k5 + 1
	k6 = (k4 + k5) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[93]))) = Af
	*(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[94]))) = bg
	*(*float64)(unsafe.Add(a, uint32(k6)+uint32(_consts[95]))) = gj
	goto a9
eB:
	k8 = base.I32_trunc_sat_f64_s(gk)
	if k8 != 0 {
		goto j9
	}
ka:
	goto f
j9:
	Ai = *(*int32)(unsafe.Add(a, _consts[11]))
	if k8 < 1 {
		goto kb
	}
	if !(uint32(k8) < uint32(Ai)) {
	}
kb:
	Aj = 0
	k9 = *(*int32)(unsafe.Add(a, _consts[91]))
	la = *(*int32)(unsafe.Add(a, _consts[92]))
	if la == 16 {
		bi = k9 << 4
		Ak = 0
		*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[93]))) = Ak
		Al = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[94]))) = k7
		LG = *(*float64)(unsafe.Add(a, uint32(bi)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(bi)+uint32(_consts[95]))) = gk
		*(*int32)(unsafe.Add(a, _consts[91])) = (k9 + 1) & 15
		Fn2547(m, LG, Al)
		a = m.M
		goto f
	}
	Am = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = la + 1
	lb = (k9 + la) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[93]))) = Am
	*(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[94]))) = k7
	*(*float64)(unsafe.Add(a, uint32(lb)+uint32(_consts[95]))) = gk
	goto ka
eC:
	ez = base.I32_trunc_sat_f64_s(gl)
	if ez != 0 {
		goto kc
	}
	if bj != 4 {
		goto ba
	}
kc:
	sB = *(*int32)(unsafe.Add(a, _consts[11]))
	if bj&-129 != 67 {
		goto kd
	}
	if uint32(ez) < uint32(sB) {
		goto ba
	}
kd:
	if ez < 1 {
		goto ke
	}
	if !(uint32(ez) < uint32(sB)) {
	}
ke:
	Ap = 0
	lc = *(*int32)(unsafe.Add(a, _consts[91]))
	ld = *(*int32)(unsafe.Add(a, _consts[92]))
	if ld != 16 {
		goto kf
	}
	bk = lc << 4
	Aq = 0
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[93]))) = Aq
	Ar = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[94]))) = bj
	LH = *(*float64)(unsafe.Add(a, uint32(bk)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(bk)+uint32(_consts[95]))) = gl
	*(*int32)(unsafe.Add(a, _consts[91])) = (lc + 1) & 15
	Fn2547(m, LH, Ar)
	a = m.M
	goto cQ
ba:
	goto cQ
kf:
	As = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = ld + 1
	le = (lc + ld) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[93]))) = As
	*(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[94]))) = bj
	*(*float64)(unsafe.Add(a, uint32(le)+uint32(_consts[95]))) = gl
	goto ba
eD:
	eA = base.I32_trunc_sat_f64_s(gm)
	if eA != 0 {
		goto kg
	}
	if bl != 4 {
		goto bb
	}
kg:
	sC = *(*int32)(unsafe.Add(a, _consts[11]))
	if bl&-129 != 67 {
		goto kh
	}
	if uint32(eA) < uint32(sC) {
		goto bb
	}
kh:
	if eA < 1 {
		goto ki
	}
	if !(uint32(eA) < uint32(sC)) {
	}
ki:
	Av = 0
	lf = *(*int32)(unsafe.Add(a, _consts[91]))
	lg = *(*int32)(unsafe.Add(a, _consts[92]))
	if lg != 16 {
		goto kj
	}
	bm = lf << 4
	Aw = 0
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[93]))) = Aw
	Ax = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[94]))) = bl
	LI = *(*float64)(unsafe.Add(a, uint32(bm)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(bm)+uint32(_consts[95]))) = gm
	*(*int32)(unsafe.Add(a, _consts[91])) = (lf + 1) & 15
	Fn2547(m, LI, Ax)
	a = m.M
	goto cR
bb:
	goto cR
kj:
	Ay = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = lg + 1
	lh = (lf + lg) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[93]))) = Ay
	*(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[94]))) = bl
	*(*float64)(unsafe.Add(a, uint32(lh)+uint32(_consts[95]))) = gm
	goto bb
eE:
	eB = base.I32_trunc_sat_f64_s(gn)
	if eB != 0 {
		goto kk
	}
	if bn != 4 {
		goto bc
	}
kk:
	sD = *(*int32)(unsafe.Add(a, _consts[11]))
	if bn&-129 != 67 {
		goto kl
	}
	if uint32(eB) < uint32(sD) {
		goto bc
	}
kl:
	if eB < 1 {
		goto km
	}
	if !(uint32(eB) < uint32(sD)) {
	}
km:
	AB = 0
	li = *(*int32)(unsafe.Add(a, _consts[91]))
	lj = *(*int32)(unsafe.Add(a, _consts[92]))
	if lj != 16 {
		goto kn
	}
	bo = li << 4
	AC = 0
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[93]))) = AC
	AD = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[94]))) = bn
	LJ = *(*float64)(unsafe.Add(a, uint32(bo)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(bo)+uint32(_consts[95]))) = gn
	*(*int32)(unsafe.Add(a, _consts[91])) = (li + 1) & 15
	Fn2547(m, LJ, AD)
	a = m.M
	goto cS
bc:
	goto cS
kn:
	AE = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = lj + 1
	lk = (li + lj) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[93]))) = AE
	*(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[94]))) = bn
	*(*float64)(unsafe.Add(a, uint32(lk)+uint32(_consts[95]))) = gn
	goto bc
eF:
	eC = base.I32_trunc_sat_f64_s(gp)
	if eC != 0 {
		goto ko
	}
	if bp != 4 {
		goto bd
	}
ko:
	sE = *(*int32)(unsafe.Add(a, _consts[11]))
	if bp&-129 != 67 {
		goto kp
	}
	if uint32(eC) < uint32(sE) {
		goto bd
	}
kp:
	if eC < 1 {
		goto kq
	}
	if !(uint32(eC) < uint32(sE)) {
	}
kq:
	AH = 0
	ll = *(*int32)(unsafe.Add(a, _consts[91]))
	lm = *(*int32)(unsafe.Add(a, _consts[92]))
	if lm != 16 {
		goto kr
	}
	bq = ll << 4
	AI = 0
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[93]))) = AI
	AJ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[94]))) = bp
	LK = *(*float64)(unsafe.Add(a, uint32(bq)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(bq)+uint32(_consts[95]))) = gp
	*(*int32)(unsafe.Add(a, _consts[91])) = (ll + 1) & 15
	Fn2547(m, LK, AJ)
	a = m.M
	goto cT
bd:
	goto cT
kr:
	AK = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = lm + 1
	ln = (ll + lm) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[93]))) = AK
	*(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[94]))) = bp
	*(*float64)(unsafe.Add(a, uint32(ln)+uint32(_consts[95]))) = gp
	goto bd
eG:
	eD = base.I32_trunc_sat_f64_s(gq)
	if eD != 0 {
		goto ks
	}
	if br != 4 {
		goto be
	}
ks:
	sF = *(*int32)(unsafe.Add(a, _consts[11]))
	if br&-129 != 67 {
		goto kt
	}
	if uint32(eD) < uint32(sF) {
		goto be
	}
kt:
	if eD < 1 {
		goto ku
	}
	if !(uint32(eD) < uint32(sF)) {
	}
ku:
	AN = 0
	lo = *(*int32)(unsafe.Add(a, _consts[91]))
	lp = *(*int32)(unsafe.Add(a, _consts[92]))
	if lp != 16 {
		goto kv
	}
	bs = lo << 4
	AO = 0
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[93]))) = AO
	AP = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[94]))) = br
	LL = *(*float64)(unsafe.Add(a, uint32(bs)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(bs)+uint32(_consts[95]))) = gq
	*(*int32)(unsafe.Add(a, _consts[91])) = (lo + 1) & 15
	Fn2547(m, LL, AP)
	a = m.M
	goto cU
be:
	goto cU
kv:
	AQ = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = lp + 1
	lq = (lo + lp) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[93]))) = AQ
	*(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[94]))) = br
	*(*float64)(unsafe.Add(a, uint32(lq)+uint32(_consts[95]))) = gq
	goto be
eH:
	eE = base.I32_trunc_sat_f64_s(gr)
	if eE != 0 {
		goto kw
	}
	if bt != 4 {
		goto bf
	}
kw:
	sG = *(*int32)(unsafe.Add(a, _consts[11]))
	if bt&-129 != 67 {
		goto kx
	}
	if uint32(eE) < uint32(sG) {
		goto bf
	}
kx:
	if eE < 1 {
		goto ky
	}
	if !(uint32(eE) < uint32(sG)) {
	}
ky:
	AT = 0
	lr = *(*int32)(unsafe.Add(a, _consts[91]))
	ls = *(*int32)(unsafe.Add(a, _consts[92]))
	if ls != 16 {
		goto kz
	}
	bu = lr << 4
	AU = 0
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[93]))) = AU
	AV = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[94]))) = bt
	LM = *(*float64)(unsafe.Add(a, uint32(bu)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(bu)+uint32(_consts[95]))) = gr
	*(*int32)(unsafe.Add(a, _consts[91])) = (lr + 1) & 15
	Fn2547(m, LM, AV)
	a = m.M
	goto cV
bf:
	goto cV
kz:
	AW = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = ls + 1
	lt = (lr + ls) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[93]))) = AW
	*(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[94]))) = bt
	*(*float64)(unsafe.Add(a, uint32(lt)+uint32(_consts[95]))) = gr
	goto bf
eI:
	eF = base.I32_trunc_sat_f64_s(gs)
	if eF != 0 {
		goto kA
	}
	if bv != 4 {
		goto bg
	}
kA:
	sH = *(*int32)(unsafe.Add(a, _consts[11]))
	if bv&-129 != 67 {
		goto kB
	}
	if uint32(eF) < uint32(sH) {
		goto bg
	}
kB:
	if eF < 1 {
		goto kC
	}
	if !(uint32(eF) < uint32(sH)) {
	}
kC:
	AZ = 0
	lu = *(*int32)(unsafe.Add(a, _consts[91]))
	lv = *(*int32)(unsafe.Add(a, _consts[92]))
	if lv != 16 {
		goto kD
	}
	bw = lu << 4
	A0 = 0
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[93]))) = A0
	A1 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[94]))) = bv
	LN = *(*float64)(unsafe.Add(a, uint32(bw)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(bw)+uint32(_consts[95]))) = gs
	*(*int32)(unsafe.Add(a, _consts[91])) = (lu + 1) & 15
	Fn2547(m, LN, A1)
	a = m.M
	goto cW
bg:
	goto cW
kD:
	A2 = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = lv + 1
	lw = (lu + lv) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[93]))) = A2
	*(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[94]))) = bv
	*(*float64)(unsafe.Add(a, uint32(lw)+uint32(_consts[95]))) = gs
	goto bg
eJ:
	eG = base.I32_trunc_sat_f64_s(gt)
	if eG != 0 {
		goto kE
	}
	if bx != 4 {
		goto bh
	}
kE:
	sI = *(*int32)(unsafe.Add(a, _consts[11]))
	if bx&-129 != 67 {
		goto kF
	}
	if uint32(eG) < uint32(sI) {
		goto bh
	}
kF:
	if eG < 1 {
		goto kG
	}
	if !(uint32(eG) < uint32(sI)) {
	}
kG:
	A5 = 0
	lx = *(*int32)(unsafe.Add(a, _consts[91]))
	ly = *(*int32)(unsafe.Add(a, _consts[92]))
	if ly != 16 {
		goto kH
	}
	by = lx << 4
	A6 = 0
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[93]))) = A6
	A7 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[94]))) = bx
	LO = *(*float64)(unsafe.Add(a, uint32(by)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(by)+uint32(_consts[95]))) = gt
	*(*int32)(unsafe.Add(a, _consts[91])) = (lx + 1) & 15
	Fn2547(m, LO, A7)
	a = m.M
	goto cX
bh:
	goto cX
kH:
	A8 = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = ly + 1
	lz = (lx + ly) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[93]))) = A8
	*(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[94]))) = bx
	*(*float64)(unsafe.Add(a, uint32(lz)+uint32(_consts[95]))) = gt
	goto bh
eK:
	eH = base.I32_trunc_sat_f64_s(gu)
	if eH != 0 {
		goto kI
	}
	if bz != 4 {
		goto bi
	}
kI:
	sJ = *(*int32)(unsafe.Add(a, _consts[11]))
	if bz&-129 != 67 {
		goto kJ
	}
	if uint32(eH) < uint32(sJ) {
		goto bi
	}
kJ:
	if eH < 1 {
		goto kK
	}
	if !(uint32(eH) < uint32(sJ)) {
	}
kK:
	Bb = 0
	lA = *(*int32)(unsafe.Add(a, _consts[91]))
	lB = *(*int32)(unsafe.Add(a, _consts[92]))
	if lB != 16 {
		goto kL
	}
	bA = lA << 4
	Bc = 0
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[93]))) = Bc
	Bd = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[94]))) = bz
	LP = *(*float64)(unsafe.Add(a, uint32(bA)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(bA)+uint32(_consts[95]))) = gu
	*(*int32)(unsafe.Add(a, _consts[91])) = (lA + 1) & 15
	Fn2547(m, LP, Bd)
	a = m.M
	goto cY
bi:
	goto cY
kL:
	Be = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = lB + 1
	lC = (lA + lB) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[93]))) = Be
	*(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[94]))) = bz
	*(*float64)(unsafe.Add(a, uint32(lC)+uint32(_consts[95]))) = gu
	goto bi
eL:
	eI = base.I32_trunc_sat_f64_s(gv)
	if eI != 0 {
		goto kM
	}
	if bB != 4 {
		goto bj
	}
kM:
	sK = *(*int32)(unsafe.Add(a, _consts[11]))
	if bB&-129 != 67 {
		goto kN
	}
	if uint32(eI) < uint32(sK) {
		goto bj
	}
kN:
	if eI < 1 {
		goto kO
	}
	if !(uint32(eI) < uint32(sK)) {
	}
kO:
	Bh = 0
	lD = *(*int32)(unsafe.Add(a, _consts[91]))
	lE = *(*int32)(unsafe.Add(a, _consts[92]))
	if lE != 16 {
		goto kP
	}
	bC = lD << 4
	Bi = 0
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[93]))) = Bi
	Bj = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[94]))) = bB
	LQ = *(*float64)(unsafe.Add(a, uint32(bC)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(bC)+uint32(_consts[95]))) = gv
	*(*int32)(unsafe.Add(a, _consts[91])) = (lD + 1) & 15
	Fn2547(m, LQ, Bj)
	a = m.M
	goto cZ
bj:
	goto cZ
kP:
	Bk = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = lE + 1
	lF = (lD + lE) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[93]))) = Bk
	*(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[94]))) = bB
	*(*float64)(unsafe.Add(a, uint32(lF)+uint32(_consts[95]))) = gv
	goto bj
eM:
	eJ = base.I32_trunc_sat_f64_s(gw)
	if eJ != 0 {
		goto kQ
	}
	if bD != 4 {
		goto bk
	}
kQ:
	sL = *(*int32)(unsafe.Add(a, _consts[11]))
	if bD&-129 != 67 {
		goto kR
	}
	if uint32(eJ) < uint32(sL) {
		goto bk
	}
kR:
	if eJ < 1 {
		goto kS
	}
	if !(uint32(eJ) < uint32(sL)) {
	}
kS:
	Bn = 0
	lG = *(*int32)(unsafe.Add(a, _consts[91]))
	lH = *(*int32)(unsafe.Add(a, _consts[92]))
	if lH != 16 {
		goto kT
	}
	bE = lG << 4
	Bo = 0
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[93]))) = Bo
	Bp = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[94]))) = bD
	LR = *(*float64)(unsafe.Add(a, uint32(bE)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(bE)+uint32(_consts[95]))) = gw
	*(*int32)(unsafe.Add(a, _consts[91])) = (lG + 1) & 15
	Fn2547(m, LR, Bp)
	a = m.M
	goto c0
bk:
	goto c0
kT:
	Bq = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = lH + 1
	lI = (lG + lH) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[93]))) = Bq
	*(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[94]))) = bD
	*(*float64)(unsafe.Add(a, uint32(lI)+uint32(_consts[95]))) = gw
	goto bk
eN:
	eK = base.I32_trunc_sat_f64_s(gx)
	if eK != 0 {
		goto kU
	}
	if bF != 4 {
		goto bl
	}
kU:
	sM = *(*int32)(unsafe.Add(a, _consts[11]))
	if bF&-129 != 67 {
		goto kV
	}
	if uint32(eK) < uint32(sM) {
		goto bl
	}
kV:
	if eK < 1 {
		goto kW
	}
	if !(uint32(eK) < uint32(sM)) {
	}
kW:
	Bt = 0
	lJ = *(*int32)(unsafe.Add(a, _consts[91]))
	lK = *(*int32)(unsafe.Add(a, _consts[92]))
	if lK != 16 {
		goto kX
	}
	bG = lJ << 4
	Bu = 0
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[93]))) = Bu
	Bv = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[94]))) = bF
	LS = *(*float64)(unsafe.Add(a, uint32(bG)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(bG)+uint32(_consts[95]))) = gx
	*(*int32)(unsafe.Add(a, _consts[91])) = (lJ + 1) & 15
	Fn2547(m, LS, Bv)
	a = m.M
	goto c1
bl:
	goto c1
kX:
	Bw = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = lK + 1
	lL = (lJ + lK) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[93]))) = Bw
	*(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[94]))) = bF
	*(*float64)(unsafe.Add(a, uint32(lL)+uint32(_consts[95]))) = gx
	goto bl
eO:
	eL = base.I32_trunc_sat_f64_s(gy)
	if eL != 0 {
		goto kY
	}
	if bH != 4 {
		goto bm
	}
kY:
	sN = *(*int32)(unsafe.Add(a, _consts[11]))
	if bH&-129 != 67 {
		goto kZ
	}
	if uint32(eL) < uint32(sN) {
		goto bm
	}
kZ:
	if eL < 1 {
		goto k0
	}
	if !(uint32(eL) < uint32(sN)) {
	}
k0:
	Bz = 0
	lM = *(*int32)(unsafe.Add(a, _consts[91]))
	lN = *(*int32)(unsafe.Add(a, _consts[92]))
	if lN != 16 {
		goto k1
	}
	bI = lM << 4
	BA = 0
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[93]))) = BA
	BB = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[94]))) = bH
	LT = *(*float64)(unsafe.Add(a, uint32(bI)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(bI)+uint32(_consts[95]))) = gy
	*(*int32)(unsafe.Add(a, _consts[91])) = (lM + 1) & 15
	Fn2547(m, LT, BB)
	a = m.M
	goto c2
bm:
	goto c2
k1:
	BC = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = lN + 1
	lO = (lM + lN) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[93]))) = BC
	*(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[94]))) = bH
	*(*float64)(unsafe.Add(a, uint32(lO)+uint32(_consts[95]))) = gy
	goto bm
eP:
	eM = base.I32_trunc_sat_f64_s(gz)
	if eM != 0 {
		goto k2
	}
	if bJ != 4 {
		goto bn
	}
k2:
	sO = *(*int32)(unsafe.Add(a, _consts[11]))
	if bJ&-129 != 67 {
		goto k3
	}
	if uint32(eM) < uint32(sO) {
		goto bn
	}
k3:
	if eM < 1 {
		goto k4
	}
	if !(uint32(eM) < uint32(sO)) {
	}
k4:
	BF = 0
	lP = *(*int32)(unsafe.Add(a, _consts[91]))
	lQ = *(*int32)(unsafe.Add(a, _consts[92]))
	if lQ != 16 {
		goto k5
	}
	bK = lP << 4
	BG = 0
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[93]))) = BG
	BH = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[94]))) = bJ
	LU = *(*float64)(unsafe.Add(a, uint32(bK)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(bK)+uint32(_consts[95]))) = gz
	*(*int32)(unsafe.Add(a, _consts[91])) = (lP + 1) & 15
	Fn2547(m, LU, BH)
	a = m.M
	goto c3
bn:
	goto c3
k5:
	BI = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = lQ + 1
	lR = (lP + lQ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[93]))) = BI
	*(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[94]))) = bJ
	*(*float64)(unsafe.Add(a, uint32(lR)+uint32(_consts[95]))) = gz
	goto bn
eQ:
	eN = base.I32_trunc_sat_f64_s(gA)
	if eN != 0 {
		goto k6
	}
	if bL != 4 {
		goto bo
	}
k6:
	sP = *(*int32)(unsafe.Add(a, _consts[11]))
	if bL&-129 != 67 {
		goto k7
	}
	if uint32(eN) < uint32(sP) {
		goto bo
	}
k7:
	if eN < 1 {
		goto k8
	}
	if !(uint32(eN) < uint32(sP)) {
	}
k8:
	BL = 0
	lS = *(*int32)(unsafe.Add(a, _consts[91]))
	lT = *(*int32)(unsafe.Add(a, _consts[92]))
	if lT != 16 {
		goto k9
	}
	bM = lS << 4
	BM = 0
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[93]))) = BM
	BN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[94]))) = bL
	LV = *(*float64)(unsafe.Add(a, uint32(bM)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(bM)+uint32(_consts[95]))) = gA
	*(*int32)(unsafe.Add(a, _consts[91])) = (lS + 1) & 15
	Fn2547(m, LV, BN)
	a = m.M
	goto c4
bo:
	goto c4
k9:
	BO = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = lT + 1
	lU = (lS + lT) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[93]))) = BO
	*(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[94]))) = bL
	*(*float64)(unsafe.Add(a, uint32(lU)+uint32(_consts[95]))) = gA
	goto bo
eR:
	eO = base.I32_trunc_sat_f64_s(gB)
	if eO != 0 {
		goto la
	}
	if bN != 4 {
		goto bp
	}
la:
	sQ = *(*int32)(unsafe.Add(a, _consts[11]))
	if bN&-129 != 67 {
		goto lb
	}
	if uint32(eO) < uint32(sQ) {
		goto bp
	}
lb:
	if eO < 1 {
		goto lc
	}
	if !(uint32(eO) < uint32(sQ)) {
	}
lc:
	BR = 0
	lV = *(*int32)(unsafe.Add(a, _consts[91]))
	lW = *(*int32)(unsafe.Add(a, _consts[92]))
	if lW != 16 {
		goto ld
	}
	bO = lV << 4
	BS = 0
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[93]))) = BS
	BT = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[94]))) = bN
	LW = *(*float64)(unsafe.Add(a, uint32(bO)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(bO)+uint32(_consts[95]))) = gB
	*(*int32)(unsafe.Add(a, _consts[91])) = (lV + 1) & 15
	Fn2547(m, LW, BT)
	a = m.M
	goto c5
bp:
	goto c5
ld:
	BU = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = lW + 1
	lX = (lV + lW) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[93]))) = BU
	*(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[94]))) = bN
	*(*float64)(unsafe.Add(a, uint32(lX)+uint32(_consts[95]))) = gB
	goto bp
eS:
	eP = base.I32_trunc_sat_f64_s(gC)
	if eP != 0 {
		goto le
	}
	if bP != 4 {
		goto bq
	}
le:
	sR = *(*int32)(unsafe.Add(a, _consts[11]))
	if bP&-129 != 67 {
		goto lf
	}
	if uint32(eP) < uint32(sR) {
		goto bq
	}
lf:
	if eP < 1 {
		goto lg
	}
	if !(uint32(eP) < uint32(sR)) {
	}
lg:
	BX = 0
	lY = *(*int32)(unsafe.Add(a, _consts[91]))
	lZ = *(*int32)(unsafe.Add(a, _consts[92]))
	if lZ != 16 {
		goto lh
	}
	bQ = lY << 4
	BY = 0
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[93]))) = BY
	BZ = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[94]))) = bP
	LX = *(*float64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[95]))) = gC
	*(*int32)(unsafe.Add(a, _consts[91])) = (lY + 1) & 15
	Fn2547(m, LX, BZ)
	a = m.M
	goto c6
bq:
	goto c6
lh:
	B0 = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = lZ + 1
	l0 = (lY + lZ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = B0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))) = bP
	*(*float64)(unsafe.Add(a, uint32(l0)+uint32(_consts[95]))) = gC
	goto bq
eT:
	eQ = base.I32_trunc_sat_f64_s(gD)
	if eQ != 0 {
		goto li
	}
	if bR != 4 {
		goto br
	}
li:
	sS = *(*int32)(unsafe.Add(a, _consts[11]))
	if bR&-129 != 67 {
		goto lj
	}
	if uint32(eQ) < uint32(sS) {
		goto br
	}
lj:
	if eQ < 1 {
		goto lk
	}
	if !(uint32(eQ) < uint32(sS)) {
	}
lk:
	B3 = 0
	l1 = *(*int32)(unsafe.Add(a, _consts[91]))
	l2 = *(*int32)(unsafe.Add(a, _consts[92]))
	if l2 != 16 {
		goto ll
	}
	bS = l1 << 4
	B4 = 0
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[93]))) = B4
	B5 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[94]))) = bR
	LY = *(*float64)(unsafe.Add(a, uint32(bS)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(bS)+uint32(_consts[95]))) = gD
	*(*int32)(unsafe.Add(a, _consts[91])) = (l1 + 1) & 15
	Fn2547(m, LY, B5)
	a = m.M
	goto c7
br:
	goto c7
ll:
	B6 = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = l2 + 1
	l3 = (l1 + l2) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[93]))) = B6
	*(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[94]))) = bR
	*(*float64)(unsafe.Add(a, uint32(l3)+uint32(_consts[95]))) = gD
	goto br
eU:
	eR = base.I32_trunc_sat_f64_s(gE)
	if eR != 0 {
		goto lm
	}
	if bT != 4 {
		goto bs
	}
lm:
	sT = *(*int32)(unsafe.Add(a, _consts[11]))
	if bT&-129 != 67 {
		goto ln
	}
	if uint32(eR) < uint32(sT) {
		goto bs
	}
ln:
	if eR < 1 {
		goto lo
	}
	if !(uint32(eR) < uint32(sT)) {
	}
lo:
	B9 = 0
	l4 = *(*int32)(unsafe.Add(a, _consts[91]))
	l5 = *(*int32)(unsafe.Add(a, _consts[92]))
	if l5 != 16 {
		goto lp
	}
	bU = l4 << 4
	Ca = 0
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[93]))) = Ca
	Cb = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[94]))) = bT
	LZ = *(*float64)(unsafe.Add(a, uint32(bU)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(bU)+uint32(_consts[95]))) = gE
	*(*int32)(unsafe.Add(a, _consts[91])) = (l4 + 1) & 15
	Fn2547(m, LZ, Cb)
	a = m.M
	goto c8
bs:
	goto c8
lp:
	Cc = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = l5 + 1
	l6 = (l4 + l5) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[93]))) = Cc
	*(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[94]))) = bT
	*(*float64)(unsafe.Add(a, uint32(l6)+uint32(_consts[95]))) = gE
	goto bs
eV:
	eS = base.I32_trunc_sat_f64_s(gF)
	if eS != 0 {
		goto lq
	}
	if bV != 4 {
		goto bt
	}
lq:
	sU = *(*int32)(unsafe.Add(a, _consts[11]))
	if bV&-129 != 67 {
		goto lr
	}
	if uint32(eS) < uint32(sU) {
		goto bt
	}
lr:
	if eS < 1 {
		goto ls
	}
	if !(uint32(eS) < uint32(sU)) {
	}
ls:
	Cf = 0
	l7 = *(*int32)(unsafe.Add(a, _consts[91]))
	l8 = *(*int32)(unsafe.Add(a, _consts[92]))
	if l8 != 16 {
		goto lt
	}
	bW = l7 << 4
	Cg = 0
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[93]))) = Cg
	Ch = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[94]))) = bV
	L0 = *(*float64)(unsafe.Add(a, uint32(bW)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(bW)+uint32(_consts[95]))) = gF
	*(*int32)(unsafe.Add(a, _consts[91])) = (l7 + 1) & 15
	Fn2547(m, L0, Ch)
	a = m.M
	goto c9
bt:
	goto c9
lt:
	Ci = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = l8 + 1
	l9 = (l7 + l8) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[93]))) = Ci
	*(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[94]))) = bV
	*(*float64)(unsafe.Add(a, uint32(l9)+uint32(_consts[95]))) = gF
	goto bt
eW:
	eT = base.I32_trunc_sat_f64_s(gG)
	if eT != 0 {
		goto lu
	}
	if bX != 4 {
		goto bu
	}
lu:
	sV = *(*int32)(unsafe.Add(a, _consts[11]))
	if bX&-129 != 67 {
		goto lv
	}
	if uint32(eT) < uint32(sV) {
		goto bu
	}
lv:
	if eT < 1 {
		goto lw
	}
	if !(uint32(eT) < uint32(sV)) {
	}
lw:
	Cl = 0
	ma = *(*int32)(unsafe.Add(a, _consts[91]))
	mb = *(*int32)(unsafe.Add(a, _consts[92]))
	if mb != 16 {
		goto lx
	}
	bY = ma << 4
	Cm = 0
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[93]))) = Cm
	Cn = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[94]))) = bX
	L3 = *(*float64)(unsafe.Add(a, uint32(bY)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(bY)+uint32(_consts[95]))) = gG
	*(*int32)(unsafe.Add(a, _consts[91])) = (ma + 1) & 15
	Fn2547(m, L3, Cn)
	a = m.M
	goto da
bu:
	goto da
lx:
	Co = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = mb + 1
	mc = (ma + mb) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[93]))) = Co
	*(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[94]))) = bX
	*(*float64)(unsafe.Add(a, uint32(mc)+uint32(_consts[95]))) = gG
	goto bu
eX:
	eU = base.I32_trunc_sat_f64_s(gH)
	if eU != 0 {
		goto ly
	}
	if bZ != 4 {
		goto bv
	}
ly:
	sW = *(*int32)(unsafe.Add(a, _consts[11]))
	if bZ&-129 != 67 {
		goto lz
	}
	if uint32(eU) < uint32(sW) {
		goto bv
	}
lz:
	if eU < 1 {
		goto lA
	}
	if !(uint32(eU) < uint32(sW)) {
	}
lA:
	Cr = 0
	md = *(*int32)(unsafe.Add(a, _consts[91]))
	me = *(*int32)(unsafe.Add(a, _consts[92]))
	if me != 16 {
		goto lB
	}
	b0 = md << 4
	Cs = 0
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[93]))) = Cs
	Ct = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[94]))) = bZ
	L6 = *(*float64)(unsafe.Add(a, uint32(b0)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(b0)+uint32(_consts[95]))) = gH
	*(*int32)(unsafe.Add(a, _consts[91])) = (md + 1) & 15
	Fn2547(m, L6, Ct)
	a = m.M
	goto db
bv:
	goto db
lB:
	Cu = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = me + 1
	mf = (md + me) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[93]))) = Cu
	*(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[94]))) = bZ
	*(*float64)(unsafe.Add(a, uint32(mf)+uint32(_consts[95]))) = gH
	goto bv
eY:
	eV = base.I32_trunc_sat_f64_s(gI)
	if eV != 0 {
		goto lC
	}
	if b1 != 4 {
		goto bw
	}
lC:
	sX = *(*int32)(unsafe.Add(a, _consts[11]))
	if b1&-129 != 67 {
		goto lD
	}
	if uint32(eV) < uint32(sX) {
		goto bw
	}
lD:
	if eV < 1 {
		goto lE
	}
	if !(uint32(eV) < uint32(sX)) {
	}
lE:
	Cx = 0
	mg = *(*int32)(unsafe.Add(a, _consts[91]))
	mh = *(*int32)(unsafe.Add(a, _consts[92]))
	if mh != 16 {
		goto lF
	}
	b2 = mg << 4
	Cy = 0
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[93]))) = Cy
	Cz = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[94]))) = b1
	L7 = *(*float64)(unsafe.Add(a, uint32(b2)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(b2)+uint32(_consts[95]))) = gI
	*(*int32)(unsafe.Add(a, _consts[91])) = (mg + 1) & 15
	Fn2547(m, L7, Cz)
	a = m.M
	goto dc
bw:
	goto dc
lF:
	CA = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = mh + 1
	mi = (mg + mh) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[93]))) = CA
	*(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[94]))) = b1
	*(*float64)(unsafe.Add(a, uint32(mi)+uint32(_consts[95]))) = gI
	goto bw
eZ:
	mk = base.I32_trunc_sat_f64_s(gJ)
	if mk != 0 {
		goto lG
	}
lH:
	goto g
lG:
	CD = *(*int32)(unsafe.Add(a, _consts[11]))
	if mk < 1 {
		goto lI
	}
	if !(uint32(mk) < uint32(CD)) {
	}
lI:
	CE = 0
	ml = *(*int32)(unsafe.Add(a, _consts[91]))
	mm = *(*int32)(unsafe.Add(a, _consts[92]))
	if mm == 16 {
		b3 = ml << 4
		CF = 0
		*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[93]))) = CF
		CG = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[94]))) = mj
		L9 = *(*float64)(unsafe.Add(a, uint32(b3)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(b3)+uint32(_consts[95]))) = gJ
		*(*int32)(unsafe.Add(a, _consts[91])) = (ml + 1) & 15
		Fn2547(m, L9, CG)
		a = m.M
		goto g
	}
	CH = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = mm + 1
	mn = (ml + mm) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[93]))) = CH
	*(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[94]))) = mj
	*(*float64)(unsafe.Add(a, uint32(mn)+uint32(_consts[95]))) = gJ
	goto lH
e0:
	mp = base.I32_trunc_sat_f64_s(gK)
	if mp != 0 {
		goto lJ
	}
lK:
	goto h
lJ:
	CK = *(*int32)(unsafe.Add(a, _consts[11]))
	if mp < 1 {
		goto lL
	}
	if !(uint32(mp) < uint32(CK)) {
	}
lL:
	CL = 0
	mq = *(*int32)(unsafe.Add(a, _consts[91]))
	mr = *(*int32)(unsafe.Add(a, _consts[92]))
	if mr == 16 {
		b4 = mq << 4
		CM = 0
		*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[93]))) = CM
		CN = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[94]))) = mo
		Ma = *(*float64)(unsafe.Add(a, uint32(b4)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(b4)+uint32(_consts[95]))) = gK
		*(*int32)(unsafe.Add(a, _consts[91])) = (mq + 1) & 15
		Fn2547(m, Ma, CN)
		a = m.M
		goto h
	}
	CO = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = mr + 1
	ms = (mq + mr) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[93]))) = CO
	*(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[94]))) = mo
	*(*float64)(unsafe.Add(a, uint32(ms)+uint32(_consts[95]))) = gK
	goto lK
e1:
	mu = base.I32_trunc_sat_f64_s(gL)
	if mu != 0 {
		goto lM
	}
lN:
	goto i
lM:
	CR = *(*int32)(unsafe.Add(a, _consts[11]))
	if mu < 1 {
		goto lO
	}
	if !(uint32(mu) < uint32(CR)) {
	}
lO:
	CS = 0
	mv = *(*int32)(unsafe.Add(a, _consts[91]))
	mw = *(*int32)(unsafe.Add(a, _consts[92]))
	if mw == 16 {
		b5 = mv << 4
		CT = 0
		*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[93]))) = CT
		CU = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[94]))) = mt
		Mb = *(*float64)(unsafe.Add(a, uint32(b5)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(b5)+uint32(_consts[95]))) = gL
		*(*int32)(unsafe.Add(a, _consts[91])) = (mv + 1) & 15
		Fn2547(m, Mb, CU)
		a = m.M
		goto i
	}
	CV = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = mw + 1
	mx = (mv + mw) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[93]))) = CV
	*(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[94]))) = mt
	*(*float64)(unsafe.Add(a, uint32(mx)+uint32(_consts[95]))) = gL
	goto lN
e2:
	eW = base.I32_trunc_sat_f64_s(gM)
	if eW != 0 {
		goto lP
	}
	if b6 != 4 {
		goto bx
	}
lP:
	s1 = *(*int32)(unsafe.Add(a, _consts[11]))
	if b6&-129 != 67 {
		goto lQ
	}
	if uint32(eW) < uint32(s1) {
		goto bx
	}
lQ:
	if eW < 1 {
		goto lR
	}
	if !(uint32(eW) < uint32(s1)) {
	}
lR:
	CY = 0
	my = *(*int32)(unsafe.Add(a, _consts[91]))
	mz = *(*int32)(unsafe.Add(a, _consts[92]))
	if mz != 16 {
		goto lS
	}
	b7 = my << 4
	CZ = 0
	*(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[93]))) = CZ
	C0 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[94]))) = b6
	Mc = *(*float64)(unsafe.Add(a, uint32(b7)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(b7)+uint32(_consts[95]))) = gM
	*(*int32)(unsafe.Add(a, _consts[91])) = (my + 1) & 15
	Fn2547(m, Mc, C0)
	a = m.M
	goto dd
bx:
	goto dd
lS:
	C1 = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = mz + 1
	mA = (my + mz) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[93]))) = C1
	*(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[94]))) = b6
	*(*float64)(unsafe.Add(a, uint32(mA)+uint32(_consts[95]))) = gM
	goto bx
e3:
	eX = base.I32_trunc_sat_f64_s(gN)
	if eX != 0 {
		goto lT
	}
	if b8 != 4 {
		goto by
	}
lT:
	s2 = *(*int32)(unsafe.Add(a, _consts[11]))
	if b8&-129 != 67 {
		goto lU
	}
	if uint32(eX) < uint32(s2) {
		goto by
	}
lU:
	if eX < 1 {
		goto lV
	}
	if !(uint32(eX) < uint32(s2)) {
	}
lV:
	C4 = 0
	mB = *(*int32)(unsafe.Add(a, _consts[91]))
	mC = *(*int32)(unsafe.Add(a, _consts[92]))
	if mC != 16 {
		goto lW
	}
	b9 = mB << 4
	C5 = 0
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[93]))) = C5
	C6 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[94]))) = b8
	Md = *(*float64)(unsafe.Add(a, uint32(b9)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(b9)+uint32(_consts[95]))) = gN
	*(*int32)(unsafe.Add(a, _consts[91])) = (mB + 1) & 15
	Fn2547(m, Md, C6)
	a = m.M
	goto de
by:
	goto de
lW:
	C7 = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = mC + 1
	mD = (mB + mC) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[93]))) = C7
	*(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[94]))) = b8
	*(*float64)(unsafe.Add(a, uint32(mD)+uint32(_consts[95]))) = gN
	goto by
e4:
	eY = base.I32_trunc_sat_f64_s(gO)
	if eY != 0 {
		goto lX
	}
	if ca != 4 {
		goto bz
	}
lX:
	s3 = *(*int32)(unsafe.Add(a, _consts[11]))
	if ca&-129 != 67 {
		goto lY
	}
	if uint32(eY) < uint32(s3) {
		goto bz
	}
lY:
	if eY < 1 {
		goto lZ
	}
	if !(uint32(eY) < uint32(s3)) {
	}
lZ:
	Da = 0
	mE = *(*int32)(unsafe.Add(a, _consts[91]))
	mF = *(*int32)(unsafe.Add(a, _consts[92]))
	if mF != 16 {
		goto l0
	}
	cb = mE << 4
	Db = 0
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[93]))) = Db
	Dc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[94]))) = ca
	Me = *(*float64)(unsafe.Add(a, uint32(cb)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(cb)+uint32(_consts[95]))) = gO
	*(*int32)(unsafe.Add(a, _consts[91])) = (mE + 1) & 15
	Fn2547(m, Me, Dc)
	a = m.M
	goto df
bz:
	goto df
l0:
	Dd = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = mF + 1
	mG = (mE + mF) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[93]))) = Dd
	*(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[94]))) = ca
	*(*float64)(unsafe.Add(a, uint32(mG)+uint32(_consts[95]))) = gO
	goto bz
e5:
	eZ = base.I32_trunc_sat_f64_s(gP)
	if eZ != 0 {
		goto l1
	}
	if cc != 4 {
		goto bA
	}
l1:
	s4 = *(*int32)(unsafe.Add(a, _consts[11]))
	if cc&-129 != 67 {
		goto l2
	}
	if uint32(eZ) < uint32(s4) {
		goto bA
	}
l2:
	if eZ < 1 {
		goto l3
	}
	if !(uint32(eZ) < uint32(s4)) {
	}
l3:
	Dg = 0
	mH = *(*int32)(unsafe.Add(a, _consts[91]))
	mI = *(*int32)(unsafe.Add(a, _consts[92]))
	if mI != 16 {
		goto l4
	}
	cd = mH << 4
	Dh = 0
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[93]))) = Dh
	Di = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[94]))) = cc
	Mf = *(*float64)(unsafe.Add(a, uint32(cd)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(cd)+uint32(_consts[95]))) = gP
	*(*int32)(unsafe.Add(a, _consts[91])) = (mH + 1) & 15
	Fn2547(m, Mf, Di)
	a = m.M
	goto dg
bA:
	goto dg
l4:
	Dj = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = mI + 1
	mJ = (mH + mI) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[93]))) = Dj
	*(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[94]))) = cc
	*(*float64)(unsafe.Add(a, uint32(mJ)+uint32(_consts[95]))) = gP
	goto bA
e6:
	e0 = base.I32_trunc_sat_f64_s(gQ)
	if e0 != 0 {
		goto l5
	}
	if ce != 4 {
		goto bB
	}
l5:
	s5 = *(*int32)(unsafe.Add(a, _consts[11]))
	if ce&-129 != 67 {
		goto l6
	}
	if uint32(e0) < uint32(s5) {
		goto bB
	}
l6:
	if e0 < 1 {
		goto l7
	}
	if !(uint32(e0) < uint32(s5)) {
	}
l7:
	Dm = 0
	mK = *(*int32)(unsafe.Add(a, _consts[91]))
	mL = *(*int32)(unsafe.Add(a, _consts[92]))
	if mL != 16 {
		goto l8
	}
	cf = mK << 4
	Dn = 0
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[93]))) = Dn
	Do = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[94]))) = ce
	Mg = *(*float64)(unsafe.Add(a, uint32(cf)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(cf)+uint32(_consts[95]))) = gQ
	*(*int32)(unsafe.Add(a, _consts[91])) = (mK + 1) & 15
	Fn2547(m, Mg, Do)
	a = m.M
	goto dh
bB:
	goto dh
l8:
	Dp = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = mL + 1
	mM = (mK + mL) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[93]))) = Dp
	*(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[94]))) = ce
	*(*float64)(unsafe.Add(a, uint32(mM)+uint32(_consts[95]))) = gQ
	goto bB
e7:
	mO = base.I32_trunc_sat_f64_s(gR)
	if mO != 0 {
		goto l9
	}
ma:
	goto j
l9:
	Ds = *(*int32)(unsafe.Add(a, _consts[11]))
	if mO < 1 {
		goto mb
	}
	if !(uint32(mO) < uint32(Ds)) {
	}
mb:
	Dt = 0
	mP = *(*int32)(unsafe.Add(a, _consts[91]))
	mQ = *(*int32)(unsafe.Add(a, _consts[92]))
	if mQ == 16 {
		cg = mP << 4
		Du = 0
		*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[93]))) = Du
		Dv = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[94]))) = mN
		Mh = *(*float64)(unsafe.Add(a, uint32(cg)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(cg)+uint32(_consts[95]))) = gR
		*(*int32)(unsafe.Add(a, _consts[91])) = (mP + 1) & 15
		Fn2547(m, Mh, Dv)
		a = m.M
		goto j
	}
	Dw = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = mQ + 1
	mR = (mP + mQ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[93]))) = Dw
	*(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[94]))) = mN
	*(*float64)(unsafe.Add(a, uint32(mR)+uint32(_consts[95]))) = gR
	goto ma
e8:
	e1 = base.I32_trunc_sat_f64_s(gS)
	if e1 != 0 {
		goto mc
	}
	if ch != 4 {
		goto bC
	}
mc:
	s7 = *(*int32)(unsafe.Add(a, _consts[11]))
	if ch&-129 != 67 {
		goto md
	}
	if uint32(e1) < uint32(s7) {
		goto bC
	}
md:
	if e1 < 1 {
		goto me
	}
	if !(uint32(e1) < uint32(s7)) {
	}
me:
	Dz = 0
	mS = *(*int32)(unsafe.Add(a, _consts[91]))
	mT = *(*int32)(unsafe.Add(a, _consts[92]))
	if mT != 16 {
		goto mf
	}
	ci = mS << 4
	DA = 0
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[93]))) = DA
	DB = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[94]))) = ch
	Mi = *(*float64)(unsafe.Add(a, uint32(ci)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(ci)+uint32(_consts[95]))) = gS
	*(*int32)(unsafe.Add(a, _consts[91])) = (mS + 1) & 15
	Fn2547(m, Mi, DB)
	a = m.M
	goto di
bC:
	goto di
mf:
	DC = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = mT + 1
	mU = (mS + mT) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[93]))) = DC
	*(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[94]))) = ch
	*(*float64)(unsafe.Add(a, uint32(mU)+uint32(_consts[95]))) = gS
	goto bC
e9:
	e2 = base.I32_trunc_sat_f64_s(gT)
	if e2 != 0 {
		goto mg
	}
	if cj != 4 {
		goto bD
	}
mg:
	s8 = *(*int32)(unsafe.Add(a, _consts[11]))
	if cj&-129 != 67 {
		goto mh
	}
	if uint32(e2) < uint32(s8) {
		goto bD
	}
mh:
	if e2 < 1 {
		goto mi
	}
	if !(uint32(e2) < uint32(s8)) {
	}
mi:
	DF = 0
	mV = *(*int32)(unsafe.Add(a, _consts[91]))
	mW = *(*int32)(unsafe.Add(a, _consts[92]))
	if mW != 16 {
		goto mj
	}
	ck = mV << 4
	DG = 0
	*(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[93]))) = DG
	DH = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[94]))) = cj
	Mj = *(*float64)(unsafe.Add(a, uint32(ck)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(ck)+uint32(_consts[95]))) = gT
	*(*int32)(unsafe.Add(a, _consts[91])) = (mV + 1) & 15
	Fn2547(m, Mj, DH)
	a = m.M
	goto dj
bD:
	goto dj
mj:
	DI = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = mW + 1
	mX = (mV + mW) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[93]))) = DI
	*(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[94]))) = cj
	*(*float64)(unsafe.Add(a, uint32(mX)+uint32(_consts[95]))) = gT
	goto bD
fa:
	e3 = base.I32_trunc_sat_f64_s(gU)
	if e3 != 0 {
		goto mk
	}
	if cl != 4 {
		goto bE
	}
mk:
	s9 = *(*int32)(unsafe.Add(a, _consts[11]))
	if cl&-129 != 67 {
		goto ml
	}
	if uint32(e3) < uint32(s9) {
		goto bE
	}
ml:
	if e3 < 1 {
		goto mm
	}
	if !(uint32(e3) < uint32(s9)) {
	}
mm:
	DL = 0
	mY = *(*int32)(unsafe.Add(a, _consts[91]))
	mZ = *(*int32)(unsafe.Add(a, _consts[92]))
	if mZ != 16 {
		goto mn
	}
	cm = mY << 4
	DM = 0
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[93]))) = DM
	DN = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[94]))) = cl
	Mk = *(*float64)(unsafe.Add(a, uint32(cm)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(cm)+uint32(_consts[95]))) = gU
	*(*int32)(unsafe.Add(a, _consts[91])) = (mY + 1) & 15
	Fn2547(m, Mk, DN)
	a = m.M
	goto dk
bE:
	goto dk
mn:
	DO = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = mZ + 1
	m0 = (mY + mZ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[93]))) = DO
	*(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[94]))) = cl
	*(*float64)(unsafe.Add(a, uint32(m0)+uint32(_consts[95]))) = gU
	goto bE
fb:
	e4 = base.I32_trunc_sat_f64_s(gV)
	if e4 != 0 {
		goto mo
	}
	if cn != 4 {
		goto bF
	}
mo:
	ta = *(*int32)(unsafe.Add(a, _consts[11]))
	if cn&-129 != 67 {
		goto mp
	}
	if uint32(e4) < uint32(ta) {
		goto bF
	}
mp:
	if e4 < 1 {
		goto mq
	}
	if !(uint32(e4) < uint32(ta)) {
	}
mq:
	DR = 0
	m1 = *(*int32)(unsafe.Add(a, _consts[91]))
	m2 = *(*int32)(unsafe.Add(a, _consts[92]))
	if m2 != 16 {
		goto mr
	}
	co = m1 << 4
	DS = 0
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[93]))) = DS
	DT = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[94]))) = cn
	Ml = *(*float64)(unsafe.Add(a, uint32(co)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(co)+uint32(_consts[95]))) = gV
	*(*int32)(unsafe.Add(a, _consts[91])) = (m1 + 1) & 15
	Fn2547(m, Ml, DT)
	a = m.M
	goto dl
bF:
	goto dl
mr:
	DU = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = m2 + 1
	m3 = (m1 + m2) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[93]))) = DU
	*(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[94]))) = cn
	*(*float64)(unsafe.Add(a, uint32(m3)+uint32(_consts[95]))) = gV
	goto bF
fc:
	e5 = base.I32_trunc_sat_f64_s(gW)
	if e5 != 0 {
		goto ms
	}
	if cp != 4 {
		goto bG
	}
ms:
	tb = *(*int32)(unsafe.Add(a, _consts[11]))
	if cp&-129 != 67 {
		goto mt
	}
	if uint32(e5) < uint32(tb) {
		goto bG
	}
mt:
	if e5 < 1 {
		goto mu
	}
	if !(uint32(e5) < uint32(tb)) {
	}
mu:
	DX = 0
	m4 = *(*int32)(unsafe.Add(a, _consts[91]))
	m5 = *(*int32)(unsafe.Add(a, _consts[92]))
	if m5 != 16 {
		goto mv
	}
	cq = m4 << 4
	DY = 0
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[93]))) = DY
	DZ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[94]))) = cp
	Mm = *(*float64)(unsafe.Add(a, uint32(cq)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(cq)+uint32(_consts[95]))) = gW
	*(*int32)(unsafe.Add(a, _consts[91])) = (m4 + 1) & 15
	Fn2547(m, Mm, DZ)
	a = m.M
	goto dm
bG:
	goto dm
mv:
	D0 = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = m5 + 1
	m6 = (m4 + m5) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[93]))) = D0
	*(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[94]))) = cp
	*(*float64)(unsafe.Add(a, uint32(m6)+uint32(_consts[95]))) = gW
	goto bG
fd:
	e6 = base.I32_trunc_sat_f64_s(gX)
	if e6 != 0 {
		goto mw
	}
	if cr != 4 {
		goto bH
	}
mw:
	tc = *(*int32)(unsafe.Add(a, _consts[11]))
	if cr&-129 != 67 {
		goto mx
	}
	if uint32(e6) < uint32(tc) {
		goto bH
	}
mx:
	if e6 < 1 {
		goto my
	}
	if !(uint32(e6) < uint32(tc)) {
	}
my:
	D3 = 0
	m7 = *(*int32)(unsafe.Add(a, _consts[91]))
	m8 = *(*int32)(unsafe.Add(a, _consts[92]))
	if m8 != 16 {
		goto mz
	}
	cs = m7 << 4
	D4 = 0
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[93]))) = D4
	D5 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[94]))) = cr
	Mn = *(*float64)(unsafe.Add(a, uint32(cs)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(cs)+uint32(_consts[95]))) = gX
	*(*int32)(unsafe.Add(a, _consts[91])) = (m7 + 1) & 15
	Fn2547(m, Mn, D5)
	a = m.M
	goto dn
bH:
	goto dn
mz:
	D6 = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = m8 + 1
	m9 = (m7 + m8) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[93]))) = D6
	*(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[94]))) = cr
	*(*float64)(unsafe.Add(a, uint32(m9)+uint32(_consts[95]))) = gX
	goto bH
fe:
	e7 = base.I32_trunc_sat_f64_s(gY)
	if e7 != 0 {
		goto mA
	}
	if ct != 4 {
		goto bI
	}
mA:
	td = *(*int32)(unsafe.Add(a, _consts[11]))
	if ct&-129 != 67 {
		goto mB
	}
	if uint32(e7) < uint32(td) {
		goto bI
	}
mB:
	if e7 < 1 {
		goto mC
	}
	if !(uint32(e7) < uint32(td)) {
	}
mC:
	D9 = 0
	na = *(*int32)(unsafe.Add(a, _consts[91]))
	nb = *(*int32)(unsafe.Add(a, _consts[92]))
	if nb != 16 {
		goto mD
	}
	cu = na << 4
	Ea = 0
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[93]))) = Ea
	Eb = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[94]))) = ct
	Mo = *(*float64)(unsafe.Add(a, uint32(cu)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(cu)+uint32(_consts[95]))) = gY
	*(*int32)(unsafe.Add(a, _consts[91])) = (na + 1) & 15
	Fn2547(m, Mo, Eb)
	a = m.M
	goto do
bI:
	goto do
mD:
	Ec = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = nb + 1
	nc = (na + nb) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[93]))) = Ec
	*(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[94]))) = ct
	*(*float64)(unsafe.Add(a, uint32(nc)+uint32(_consts[95]))) = gY
	goto bI
ff:
	e8 = base.I32_trunc_sat_f64_s(gZ)
	if e8 != 0 {
		goto mE
	}
	if cv != 4 {
		goto bJ
	}
mE:
	te = *(*int32)(unsafe.Add(a, _consts[11]))
	if cv&-129 != 67 {
		goto mF
	}
	if uint32(e8) < uint32(te) {
		goto bJ
	}
mF:
	if e8 < 1 {
		goto mG
	}
	if !(uint32(e8) < uint32(te)) {
	}
mG:
	Ef = 0
	nd = *(*int32)(unsafe.Add(a, _consts[91]))
	ne = *(*int32)(unsafe.Add(a, _consts[92]))
	if ne != 16 {
		goto mH
	}
	cw = nd << 4
	Eg = 0
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[93]))) = Eg
	Eh = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[94]))) = cv
	Mp = *(*float64)(unsafe.Add(a, uint32(cw)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(cw)+uint32(_consts[95]))) = gZ
	*(*int32)(unsafe.Add(a, _consts[91])) = (nd + 1) & 15
	Fn2547(m, Mp, Eh)
	a = m.M
	goto dp
bJ:
	goto dp
mH:
	Ei = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = ne + 1
	nf = (nd + ne) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[93]))) = Ei
	*(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[94]))) = cv
	*(*float64)(unsafe.Add(a, uint32(nf)+uint32(_consts[95]))) = gZ
	goto bJ
fg:
	nh = base.I32_trunc_sat_f64_s(g0)
	if nh != 0 {
		goto mI
	}
mJ:
	goto k
mI:
	El = *(*int32)(unsafe.Add(a, _consts[11]))
	if nh < 1 {
		goto mK
	}
	if !(uint32(nh) < uint32(El)) {
	}
mK:
	Em = 0
	ni = *(*int32)(unsafe.Add(a, _consts[91]))
	nj = *(*int32)(unsafe.Add(a, _consts[92]))
	if nj == 16 {
		cx = ni << 4
		En = 0
		*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[93]))) = En
		Eo = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[94]))) = ng
		Mq = *(*float64)(unsafe.Add(a, uint32(cx)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(cx)+uint32(_consts[95]))) = g0
		*(*int32)(unsafe.Add(a, _consts[91])) = (ni + 1) & 15
		Fn2547(m, Mq, Eo)
		a = m.M
		goto k
	}
	Ep = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = nj + 1
	nk = (ni + nj) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[93]))) = Ep
	*(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[94]))) = ng
	*(*float64)(unsafe.Add(a, uint32(nk)+uint32(_consts[95]))) = g0
	goto mJ
fh:
	nm = base.I32_trunc_sat_f64_s(g1)
	if nm != 0 {
		goto mL
	}
mM:
	goto l
mL:
	Es = *(*int32)(unsafe.Add(a, _consts[11]))
	if nm < 1 {
		goto mN
	}
	if !(uint32(nm) < uint32(Es)) {
	}
mN:
	Et = 0
	nn = *(*int32)(unsafe.Add(a, _consts[91]))
	no = *(*int32)(unsafe.Add(a, _consts[92]))
	if no == 16 {
		cy = nn << 4
		Eu = 0
		*(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[93]))) = Eu
		Ev = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[94]))) = nl
		Mr = *(*float64)(unsafe.Add(a, uint32(cy)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(cy)+uint32(_consts[95]))) = g1
		*(*int32)(unsafe.Add(a, _consts[91])) = (nn + 1) & 15
		Fn2547(m, Mr, Ev)
		a = m.M
		goto l
	}
	Ew = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = no + 1
	np = (nn + no) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[93]))) = Ew
	*(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[94]))) = nl
	*(*float64)(unsafe.Add(a, uint32(np)+uint32(_consts[95]))) = g1
	goto mM
fi:
	nr = base.I32_trunc_sat_f64_s(g2)
	if nr != 0 {
		goto mO
	}
mP:
	goto m
mO:
	Ez = *(*int32)(unsafe.Add(a, _consts[11]))
	if nr < 1 {
		goto mQ
	}
	if !(uint32(nr) < uint32(Ez)) {
	}
mQ:
	EA = 0
	ns = *(*int32)(unsafe.Add(a, _consts[91]))
	nt = *(*int32)(unsafe.Add(a, _consts[92]))
	if nt == 16 {
		cz = ns << 4
		EB = 0
		*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[93]))) = EB
		EC = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[94]))) = nq
		Ms = *(*float64)(unsafe.Add(a, uint32(cz)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(cz)+uint32(_consts[95]))) = g2
		*(*int32)(unsafe.Add(a, _consts[91])) = (ns + 1) & 15
		Fn2547(m, Ms, EC)
		a = m.M
		goto m
	}
	ED = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = nt + 1
	nu = (ns + nt) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[93]))) = ED
	*(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[94]))) = nq
	*(*float64)(unsafe.Add(a, uint32(nu)+uint32(_consts[95]))) = g2
	goto mP
fj:
	nw = base.I32_trunc_sat_f64_s(g3)
	if nw != 0 {
		goto mR
	}
mS:
	goto n
mR:
	EG = *(*int32)(unsafe.Add(a, _consts[11]))
	if nw < 1 {
		goto mT
	}
	if !(uint32(nw) < uint32(EG)) {
	}
mT:
	EH = 0
	nx = *(*int32)(unsafe.Add(a, _consts[91]))
	ny = *(*int32)(unsafe.Add(a, _consts[92]))
	if ny == 16 {
		cA = nx << 4
		EI = 0
		*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[93]))) = EI
		EJ = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[94]))) = nv
		Mt = *(*float64)(unsafe.Add(a, uint32(cA)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(cA)+uint32(_consts[95]))) = g3
		*(*int32)(unsafe.Add(a, _consts[91])) = (nx + 1) & 15
		Fn2547(m, Mt, EJ)
		a = m.M
		goto n
	}
	EK = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = ny + 1
	nz = (nx + ny) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[93]))) = EK
	*(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[94]))) = nv
	*(*float64)(unsafe.Add(a, uint32(nz)+uint32(_consts[95]))) = g3
	goto mS
fk:
	nB = base.I32_trunc_sat_f64_s(g4)
	if nB != 0 {
		goto mU
	}
mV:
	goto o
mU:
	EN = *(*int32)(unsafe.Add(a, _consts[11]))
	if nB < 1 {
		goto mW
	}
	if !(uint32(nB) < uint32(EN)) {
	}
mW:
	EO = 0
	nC = *(*int32)(unsafe.Add(a, _consts[91]))
	nD = *(*int32)(unsafe.Add(a, _consts[92]))
	if nD == 16 {
		cB = nC << 4
		EP = 0
		*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[93]))) = EP
		EQ = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[94]))) = nA
		Mu = *(*float64)(unsafe.Add(a, uint32(cB)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(cB)+uint32(_consts[95]))) = g4
		*(*int32)(unsafe.Add(a, _consts[91])) = (nC + 1) & 15
		Fn2547(m, Mu, EQ)
		a = m.M
		goto o
	}
	ER = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = nD + 1
	nE = (nC + nD) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[93]))) = ER
	*(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[94]))) = nA
	*(*float64)(unsafe.Add(a, uint32(nE)+uint32(_consts[95]))) = g4
	goto mV
fl:
	e9 = base.I32_trunc_sat_f64_s(g5)
	if e9 != 0 {
		goto mX
	}
	if cC != 4 {
		goto bK
	}
mX:
	tk = *(*int32)(unsafe.Add(a, _consts[11]))
	if cC&-129 != 67 {
		goto mY
	}
	if uint32(e9) < uint32(tk) {
		goto bK
	}
mY:
	if e9 < 1 {
		goto mZ
	}
	if !(uint32(e9) < uint32(tk)) {
	}
mZ:
	EU = 0
	nF = *(*int32)(unsafe.Add(a, _consts[91]))
	nG = *(*int32)(unsafe.Add(a, _consts[92]))
	if nG != 16 {
		goto m0
	}
	cD = nF << 4
	EV = 0
	*(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[93]))) = EV
	EW = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[94]))) = cC
	Mv = *(*float64)(unsafe.Add(a, uint32(cD)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(cD)+uint32(_consts[95]))) = g5
	*(*int32)(unsafe.Add(a, _consts[91])) = (nF + 1) & 15
	Fn2547(m, Mv, EW)
	a = m.M
	goto dq
bK:
	goto dq
m0:
	EX = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = nG + 1
	nH = (nF + nG) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[93]))) = EX
	*(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[94]))) = cC
	*(*float64)(unsafe.Add(a, uint32(nH)+uint32(_consts[95]))) = g5
	goto bK
fm:
	nJ = base.I32_trunc_sat_f64_s(g6)
	if nJ != 0 {
		goto m1
	}
m2:
	goto p
m1:
	E0 = *(*int32)(unsafe.Add(a, _consts[11]))
	if nJ < 1 {
		goto m3
	}
	if !(uint32(nJ) < uint32(E0)) {
	}
m3:
	E1 = 0
	nK = *(*int32)(unsafe.Add(a, _consts[91]))
	nL = *(*int32)(unsafe.Add(a, _consts[92]))
	if nL == 16 {
		cE = nK << 4
		E2 = 0
		*(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[93]))) = E2
		E3 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[94]))) = nI
		Mw = *(*float64)(unsafe.Add(a, uint32(cE)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(cE)+uint32(_consts[95]))) = g6
		*(*int32)(unsafe.Add(a, _consts[91])) = (nK + 1) & 15
		Fn2547(m, Mw, E3)
		a = m.M
		goto p
	}
	E4 = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = nL + 1
	nM = (nK + nL) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[93]))) = E4
	*(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[94]))) = nI
	*(*float64)(unsafe.Add(a, uint32(nM)+uint32(_consts[95]))) = g6
	goto m2
fn:
	nO = base.I32_trunc_sat_f64_s(g7)
	if nO != 0 {
		goto m4
	}
m5:
	goto q
m4:
	E7 = *(*int32)(unsafe.Add(a, _consts[11]))
	if nO < 1 {
		goto m6
	}
	if !(uint32(nO) < uint32(E7)) {
	}
m6:
	E8 = 0
	nP = *(*int32)(unsafe.Add(a, _consts[91]))
	nQ = *(*int32)(unsafe.Add(a, _consts[92]))
	if nQ == 16 {
		cF = nP << 4
		E9 = 0
		*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[93]))) = E9
		Fa = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[94]))) = nN
		Mx = *(*float64)(unsafe.Add(a, uint32(cF)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(cF)+uint32(_consts[95]))) = g7
		*(*int32)(unsafe.Add(a, _consts[91])) = (nP + 1) & 15
		Fn2547(m, Mx, Fa)
		a = m.M
		goto q
	}
	Fb = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = nQ + 1
	nR = (nP + nQ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[93]))) = Fb
	*(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[94]))) = nN
	*(*float64)(unsafe.Add(a, uint32(nR)+uint32(_consts[95]))) = g7
	goto m5
fo:
	nT = base.I32_trunc_sat_f64_s(g8)
	if nT != 0 {
		goto m7
	}
m8:
	goto r
m7:
	Fe = *(*int32)(unsafe.Add(a, _consts[11]))
	if nT < 1 {
		goto m9
	}
	if !(uint32(nT) < uint32(Fe)) {
	}
m9:
	Ff = 0
	nU = *(*int32)(unsafe.Add(a, _consts[91]))
	nV = *(*int32)(unsafe.Add(a, _consts[92]))
	if nV == 16 {
		cG = nU << 4
		Fg = 0
		*(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[93]))) = Fg
		Fh = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[94]))) = nS
		My = *(*float64)(unsafe.Add(a, uint32(cG)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(cG)+uint32(_consts[95]))) = g8
		*(*int32)(unsafe.Add(a, _consts[91])) = (nU + 1) & 15
		Fn2547(m, My, Fh)
		a = m.M
		goto r
	}
	Fi = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = nV + 1
	nW = (nU + nV) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[93]))) = Fi
	*(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[94]))) = nS
	*(*float64)(unsafe.Add(a, uint32(nW)+uint32(_consts[95]))) = g8
	goto m8
fp:
	nY = base.I32_trunc_sat_f64_s(g9)
	if nY != 0 {
		goto na
	}
nb:
	goto s
na:
	Fl = *(*int32)(unsafe.Add(a, _consts[11]))
	if nY < 1 {
		goto nc
	}
	if !(uint32(nY) < uint32(Fl)) {
	}
nc:
	Fm = 0
	nZ = *(*int32)(unsafe.Add(a, _consts[91]))
	n0 = *(*int32)(unsafe.Add(a, _consts[92]))
	if n0 == 16 {
		cH = nZ << 4
		Fn = 0
		*(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[93]))) = Fn
		Fo = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[94]))) = nX
		Mz = *(*float64)(unsafe.Add(a, uint32(cH)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(cH)+uint32(_consts[95]))) = g9
		*(*int32)(unsafe.Add(a, _consts[91])) = (nZ + 1) & 15
		Fn2547(m, Mz, Fo)
		a = m.M
		goto s
	}
	Fp = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = n0 + 1
	n1 = (nZ + n0) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[93]))) = Fp
	*(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[94]))) = nX
	*(*float64)(unsafe.Add(a, uint32(n1)+uint32(_consts[95]))) = g9
	goto nb
fq:
	n3 = base.I32_trunc_sat_f64_s(ha)
	if n3 != 0 {
		goto nd
	}
ne:
	goto t
nd:
	Fs = *(*int32)(unsafe.Add(a, _consts[11]))
	if n3 < 1 {
		goto nf
	}
	if !(uint32(n3) < uint32(Fs)) {
	}
nf:
	Ft = 0
	n4 = *(*int32)(unsafe.Add(a, _consts[91]))
	n5 = *(*int32)(unsafe.Add(a, _consts[92]))
	if n5 == 16 {
		cI = n4 << 4
		Fu = 0
		*(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[93]))) = Fu
		Fv = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[94]))) = n2
		MA = *(*float64)(unsafe.Add(a, uint32(cI)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(cI)+uint32(_consts[95]))) = ha
		*(*int32)(unsafe.Add(a, _consts[91])) = (n4 + 1) & 15
		Fn2547(m, MA, Fv)
		a = m.M
		goto t
	}
	Fw = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = n5 + 1
	n6 = (n4 + n5) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[93]))) = Fw
	*(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[94]))) = n2
	*(*float64)(unsafe.Add(a, uint32(n6)+uint32(_consts[95]))) = ha
	goto ne
fr:
	n8 = base.I32_trunc_sat_f64_s(hb)
	if n8 != 0 {
		goto ng
	}
nh:
	goto u
ng:
	Fz = *(*int32)(unsafe.Add(a, _consts[11]))
	if n8 < 1 {
		goto ni
	}
	if !(uint32(n8) < uint32(Fz)) {
	}
ni:
	FA = 0
	n9 = *(*int32)(unsafe.Add(a, _consts[91]))
	oa = *(*int32)(unsafe.Add(a, _consts[92]))
	if oa == 16 {
		cJ = n9 << 4
		FB = 0
		*(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[93]))) = FB
		FC = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[94]))) = n7
		MB = *(*float64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[95]))) = hb
		*(*int32)(unsafe.Add(a, _consts[91])) = (n9 + 1) & 15
		Fn2547(m, MB, FC)
		a = m.M
		goto u
	}
	FD = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = oa + 1
	ob = (n9 + oa) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[93]))) = FD
	*(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[94]))) = n7
	*(*float64)(unsafe.Add(a, uint32(ob)+uint32(_consts[95]))) = hb
	goto nh
fs:
	od = base.I32_trunc_sat_f64_s(hc)
	if od != 0 {
		goto nj
	}
nk:
	goto v
nj:
	FG = *(*int32)(unsafe.Add(a, _consts[11]))
	if od < 1 {
		goto nl
	}
	if !(uint32(od) < uint32(FG)) {
	}
nl:
	FH = 0
	oe = *(*int32)(unsafe.Add(a, _consts[91]))
	of = *(*int32)(unsafe.Add(a, _consts[92]))
	if of == 16 {
		cK = oe << 4
		FI = 0
		*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[93]))) = FI
		FJ = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[94]))) = oc
		MC = *(*float64)(unsafe.Add(a, uint32(cK)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(cK)+uint32(_consts[95]))) = hc
		*(*int32)(unsafe.Add(a, _consts[91])) = (oe + 1) & 15
		Fn2547(m, MC, FJ)
		a = m.M
		goto v
	}
	FK = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = of + 1
	og = (oe + of) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[93]))) = FK
	*(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[94]))) = oc
	*(*float64)(unsafe.Add(a, uint32(og)+uint32(_consts[95]))) = hc
	goto nk
ft:
	oi = base.I32_trunc_sat_f64_s(hd)
	if oi != 0 {
		goto nm
	}
nn:
	goto w
nm:
	FN = *(*int32)(unsafe.Add(a, _consts[11]))
	if oi < 1 {
		goto no
	}
	if !(uint32(oi) < uint32(FN)) {
	}
no:
	FO = 0
	oj = *(*int32)(unsafe.Add(a, _consts[91]))
	ok = *(*int32)(unsafe.Add(a, _consts[92]))
	if ok == 16 {
		cL = oj << 4
		FP = 0
		*(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[93]))) = FP
		FQ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[94]))) = oh
		MD = *(*float64)(unsafe.Add(a, uint32(cL)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(cL)+uint32(_consts[95]))) = hd
		*(*int32)(unsafe.Add(a, _consts[91])) = (oj + 1) & 15
		Fn2547(m, MD, FQ)
		a = m.M
		goto w
	}
	FR = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = ok + 1
	ol = (oj + ok) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[93]))) = FR
	*(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[94]))) = oh
	*(*float64)(unsafe.Add(a, uint32(ol)+uint32(_consts[95]))) = hd
	goto nn
fu:
	on = base.I32_trunc_sat_f64_s(he)
	if on != 0 {
		goto np
	}
nq:
	goto x
np:
	FU = *(*int32)(unsafe.Add(a, _consts[11]))
	if on < 1 {
		goto nr
	}
	if !(uint32(on) < uint32(FU)) {
	}
nr:
	FV = 0
	oo = *(*int32)(unsafe.Add(a, _consts[91]))
	op = *(*int32)(unsafe.Add(a, _consts[92]))
	if op == 16 {
		cM = oo << 4
		FW = 0
		*(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[93]))) = FW
		FX = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[94]))) = om
		ME = *(*float64)(unsafe.Add(a, uint32(cM)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(cM)+uint32(_consts[95]))) = he
		*(*int32)(unsafe.Add(a, _consts[91])) = (oo + 1) & 15
		Fn2547(m, ME, FX)
		a = m.M
		goto x
	}
	FY = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = op + 1
	oq = (oo + op) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[93]))) = FY
	*(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[94]))) = om
	*(*float64)(unsafe.Add(a, uint32(oq)+uint32(_consts[95]))) = he
	goto nq
fv:
	os = base.I32_trunc_sat_f64_s(hf)
	if os != 0 {
		goto ns
	}
nt:
	goto y
ns:
	F1 = *(*int32)(unsafe.Add(a, _consts[11]))
	if os < 1 {
		goto nu
	}
	if !(uint32(os) < uint32(F1)) {
	}
nu:
	F2 = 0
	ot = *(*int32)(unsafe.Add(a, _consts[91]))
	ou = *(*int32)(unsafe.Add(a, _consts[92]))
	if ou == 16 {
		cN = ot << 4
		F3 = 0
		*(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[93]))) = F3
		F4 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[94]))) = or
		MF = *(*float64)(unsafe.Add(a, uint32(cN)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(cN)+uint32(_consts[95]))) = hf
		*(*int32)(unsafe.Add(a, _consts[91])) = (ot + 1) & 15
		Fn2547(m, MF, F4)
		a = m.M
		goto y
	}
	F5 = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = ou + 1
	ov = (ot + ou) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[93]))) = F5
	*(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[94]))) = or
	*(*float64)(unsafe.Add(a, uint32(ov)+uint32(_consts[95]))) = hf
	goto nt
fw:
	ox = base.I32_trunc_sat_f64_s(hg)
	if ox != 0 {
		goto nv
	}
nw:
	goto z
nv:
	F8 = *(*int32)(unsafe.Add(a, _consts[11]))
	if ox < 1 {
		goto nx
	}
	if !(uint32(ox) < uint32(F8)) {
	}
nx:
	F9 = 0
	oy = *(*int32)(unsafe.Add(a, _consts[91]))
	oz = *(*int32)(unsafe.Add(a, _consts[92]))
	if oz == 16 {
		cO = oy << 4
		Ga = 0
		*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[93]))) = Ga
		Gb = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[94]))) = ow
		MG = *(*float64)(unsafe.Add(a, uint32(cO)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(cO)+uint32(_consts[95]))) = hg
		*(*int32)(unsafe.Add(a, _consts[91])) = (oy + 1) & 15
		Fn2547(m, MG, Gb)
		a = m.M
		goto z
	}
	Gc = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = oz + 1
	oA = (oy + oz) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[93]))) = Gc
	*(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[94]))) = ow
	*(*float64)(unsafe.Add(a, uint32(oA)+uint32(_consts[95]))) = hg
	goto nw
fx:
	oC = base.I32_trunc_sat_f64_s(hh)
	if oC != 0 {
		goto ny
	}
nz:
	goto A
ny:
	Gf = *(*int32)(unsafe.Add(a, _consts[11]))
	if oC < 1 {
		goto nA
	}
	if !(uint32(oC) < uint32(Gf)) {
	}
nA:
	Gg = 0
	oD = *(*int32)(unsafe.Add(a, _consts[91]))
	oE = *(*int32)(unsafe.Add(a, _consts[92]))
	if oE == 16 {
		cP = oD << 4
		Gh = 0
		*(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[93]))) = Gh
		Gi = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[94]))) = oB
		MH = *(*float64)(unsafe.Add(a, uint32(cP)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(cP)+uint32(_consts[95]))) = hh
		*(*int32)(unsafe.Add(a, _consts[91])) = (oD + 1) & 15
		Fn2547(m, MH, Gi)
		a = m.M
		goto A
	}
	Gj = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = oE + 1
	oF = (oD + oE) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[93]))) = Gj
	*(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[94]))) = oB
	*(*float64)(unsafe.Add(a, uint32(oF)+uint32(_consts[95]))) = hh
	goto nz
fy:
	oH = base.I32_trunc_sat_f64_s(hi)
	if oH != 0 {
		goto nB
	}
nC:
	goto B
nB:
	Gm = *(*int32)(unsafe.Add(a, _consts[11]))
	if oH < 1 {
		goto nD
	}
	if !(uint32(oH) < uint32(Gm)) {
	}
nD:
	Gn = 0
	oI = *(*int32)(unsafe.Add(a, _consts[91]))
	oJ = *(*int32)(unsafe.Add(a, _consts[92]))
	if oJ == 16 {
		cQ = oI << 4
		Go = 0
		*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[93]))) = Go
		Gp = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[94]))) = oG
		MI = *(*float64)(unsafe.Add(a, uint32(cQ)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(cQ)+uint32(_consts[95]))) = hi
		*(*int32)(unsafe.Add(a, _consts[91])) = (oI + 1) & 15
		Fn2547(m, MI, Gp)
		a = m.M
		goto B
	}
	Gq = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = oJ + 1
	oK = (oI + oJ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[93]))) = Gq
	*(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[94]))) = oG
	*(*float64)(unsafe.Add(a, uint32(oK)+uint32(_consts[95]))) = hi
	goto nC
fz:
	oM = base.I32_trunc_sat_f64_s(hj)
	if oM != 0 {
		goto nE
	}
nF:
	goto C
nE:
	Gt = *(*int32)(unsafe.Add(a, _consts[11]))
	if oM < 1 {
		goto nG
	}
	if !(uint32(oM) < uint32(Gt)) {
	}
nG:
	Gu = 0
	oN = *(*int32)(unsafe.Add(a, _consts[91]))
	oO = *(*int32)(unsafe.Add(a, _consts[92]))
	if oO == 16 {
		cR = oN << 4
		Gv = 0
		*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[93]))) = Gv
		Gw = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[94]))) = oL
		MJ = *(*float64)(unsafe.Add(a, uint32(cR)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(cR)+uint32(_consts[95]))) = hj
		*(*int32)(unsafe.Add(a, _consts[91])) = (oN + 1) & 15
		Fn2547(m, MJ, Gw)
		a = m.M
		goto C
	}
	Gx = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = oO + 1
	oP = (oN + oO) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[93]))) = Gx
	*(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[94]))) = oL
	*(*float64)(unsafe.Add(a, uint32(oP)+uint32(_consts[95]))) = hj
	goto nF
fA:
	oR = base.I32_trunc_sat_f64_s(hk)
	if oR != 0 {
		goto nH
	}
nI:
	goto D
nH:
	GA = *(*int32)(unsafe.Add(a, _consts[11]))
	if oR < 1 {
		goto nJ
	}
	if !(uint32(oR) < uint32(GA)) {
	}
nJ:
	GB = 0
	oS = *(*int32)(unsafe.Add(a, _consts[91]))
	oT = *(*int32)(unsafe.Add(a, _consts[92]))
	if oT == 16 {
		cS = oS << 4
		GC = 0
		*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[93]))) = GC
		GD = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[94]))) = oQ
		MK = *(*float64)(unsafe.Add(a, uint32(cS)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(cS)+uint32(_consts[95]))) = hk
		*(*int32)(unsafe.Add(a, _consts[91])) = (oS + 1) & 15
		Fn2547(m, MK, GD)
		a = m.M
		goto D
	}
	GE = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = oT + 1
	oU = (oS + oT) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[93]))) = GE
	*(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[94]))) = oQ
	*(*float64)(unsafe.Add(a, uint32(oU)+uint32(_consts[95]))) = hk
	goto nI
fB:
	oW = base.I32_trunc_sat_f64_s(hl)
	if oW != 0 {
		goto nK
	}
nL:
	goto E
nK:
	GH = *(*int32)(unsafe.Add(a, _consts[11]))
	if oW < 1 {
		goto nM
	}
	if !(uint32(oW) < uint32(GH)) {
	}
nM:
	GI = 0
	oX = *(*int32)(unsafe.Add(a, _consts[91]))
	oY = *(*int32)(unsafe.Add(a, _consts[92]))
	if oY == 16 {
		cT = oX << 4
		GJ = 0
		*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[93]))) = GJ
		GK = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[94]))) = oV
		ML = *(*float64)(unsafe.Add(a, uint32(cT)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(cT)+uint32(_consts[95]))) = hl
		*(*int32)(unsafe.Add(a, _consts[91])) = (oX + 1) & 15
		Fn2547(m, ML, GK)
		a = m.M
		goto E
	}
	GL = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = oY + 1
	oZ = (oX + oY) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[93]))) = GL
	*(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[94]))) = oV
	*(*float64)(unsafe.Add(a, uint32(oZ)+uint32(_consts[95]))) = hl
	goto nL
fC:
	o1 = base.I32_trunc_sat_f64_s(hm)
	if o1 != 0 {
		goto nN
	}
nO:
	goto F
nN:
	GO = *(*int32)(unsafe.Add(a, _consts[11]))
	if o1 < 1 {
		goto nP
	}
	if !(uint32(o1) < uint32(GO)) {
	}
nP:
	GP = 0
	o2 = *(*int32)(unsafe.Add(a, _consts[91]))
	o3 = *(*int32)(unsafe.Add(a, _consts[92]))
	if o3 == 16 {
		cU = o2 << 4
		GQ = 0
		*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[93]))) = GQ
		GR = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[94]))) = o0
		MM = *(*float64)(unsafe.Add(a, uint32(cU)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(cU)+uint32(_consts[95]))) = hm
		*(*int32)(unsafe.Add(a, _consts[91])) = (o2 + 1) & 15
		Fn2547(m, MM, GR)
		a = m.M
		goto F
	}
	GS = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = o3 + 1
	o4 = (o2 + o3) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[93]))) = GS
	*(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[94]))) = o0
	*(*float64)(unsafe.Add(a, uint32(o4)+uint32(_consts[95]))) = hm
	goto nO
fD:
	o6 = base.I32_trunc_sat_f64_s(hn)
	if o6 != 0 {
		goto nQ
	}
nR:
	goto G
nQ:
	GV = *(*int32)(unsafe.Add(a, _consts[11]))
	if o6 < 1 {
		goto nS
	}
	if !(uint32(o6) < uint32(GV)) {
	}
nS:
	GW = 0
	o7 = *(*int32)(unsafe.Add(a, _consts[91]))
	o8 = *(*int32)(unsafe.Add(a, _consts[92]))
	if o8 == 16 {
		cV = o7 << 4
		GX = 0
		*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[93]))) = GX
		GY = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[94]))) = o5
		MN = *(*float64)(unsafe.Add(a, uint32(cV)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(cV)+uint32(_consts[95]))) = hn
		*(*int32)(unsafe.Add(a, _consts[91])) = (o7 + 1) & 15
		Fn2547(m, MN, GY)
		a = m.M
		goto G
	}
	GZ = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = o8 + 1
	o9 = (o7 + o8) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[93]))) = GZ
	*(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[94]))) = o5
	*(*float64)(unsafe.Add(a, uint32(o9)+uint32(_consts[95]))) = hn
	goto nR
fE:
	pb = base.I32_trunc_sat_f64_s(ho)
	if pb != 0 {
		goto nT
	}
nU:
	goto H
nT:
	G2 = *(*int32)(unsafe.Add(a, _consts[11]))
	if pb < 1 {
		goto nV
	}
	if !(uint32(pb) < uint32(G2)) {
	}
nV:
	G3 = 0
	pc = *(*int32)(unsafe.Add(a, _consts[91]))
	pd = *(*int32)(unsafe.Add(a, _consts[92]))
	if pd == 16 {
		cW = pc << 4
		G4 = 0
		*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[93]))) = G4
		G5 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[94]))) = pa
		MO = *(*float64)(unsafe.Add(a, uint32(cW)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(cW)+uint32(_consts[95]))) = ho
		*(*int32)(unsafe.Add(a, _consts[91])) = (pc + 1) & 15
		Fn2547(m, MO, G5)
		a = m.M
		goto H
	}
	G6 = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = pd + 1
	pe = (pc + pd) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[93]))) = G6
	*(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[94]))) = pa
	*(*float64)(unsafe.Add(a, uint32(pe)+uint32(_consts[95]))) = ho
	goto nU
fF:
	pg = base.I32_trunc_sat_f64_s(hp)
	if pg != 0 {
		goto nW
	}
nX:
	goto I
nW:
	G9 = *(*int32)(unsafe.Add(a, _consts[11]))
	if pg < 1 {
		goto nY
	}
	if !(uint32(pg) < uint32(G9)) {
	}
nY:
	Ha = 0
	ph = *(*int32)(unsafe.Add(a, _consts[91]))
	pi = *(*int32)(unsafe.Add(a, _consts[92]))
	if pi == 16 {
		cX = ph << 4
		Hb = 0
		*(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[93]))) = Hb
		Hc = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[94]))) = pf
		MP = *(*float64)(unsafe.Add(a, uint32(cX)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(cX)+uint32(_consts[95]))) = hp
		*(*int32)(unsafe.Add(a, _consts[91])) = (ph + 1) & 15
		Fn2547(m, MP, Hc)
		a = m.M
		goto I
	}
	Hd = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = pi + 1
	pj = (ph + pi) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[93]))) = Hd
	*(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[94]))) = pf
	*(*float64)(unsafe.Add(a, uint32(pj)+uint32(_consts[95]))) = hp
	goto nX
fG:
	pl = base.I32_trunc_sat_f64_s(hq)
	if pl != 0 {
		goto nZ
	}
n0:
	goto J
nZ:
	Hg = *(*int32)(unsafe.Add(a, _consts[11]))
	if pl < 1 {
		goto n1
	}
	if !(uint32(pl) < uint32(Hg)) {
	}
n1:
	Hh = 0
	pm = *(*int32)(unsafe.Add(a, _consts[91]))
	pn = *(*int32)(unsafe.Add(a, _consts[92]))
	if pn == 16 {
		cY = pm << 4
		Hi = 0
		*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[93]))) = Hi
		Hj = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[94]))) = pk
		MQ = *(*float64)(unsafe.Add(a, uint32(cY)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(cY)+uint32(_consts[95]))) = hq
		*(*int32)(unsafe.Add(a, _consts[91])) = (pm + 1) & 15
		Fn2547(m, MQ, Hj)
		a = m.M
		goto J
	}
	Hk = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = pn + 1
	po = (pm + pn) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[93]))) = Hk
	*(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[94]))) = pk
	*(*float64)(unsafe.Add(a, uint32(po)+uint32(_consts[95]))) = hq
	goto n0
fH:
	pq = base.I32_trunc_sat_f64_s(hr)
	if pq != 0 {
		goto n2
	}
n3:
	goto K
n2:
	Hn = *(*int32)(unsafe.Add(a, _consts[11]))
	if pq < 1 {
		goto n4
	}
	if !(uint32(pq) < uint32(Hn)) {
	}
n4:
	Ho = 0
	pr = *(*int32)(unsafe.Add(a, _consts[91]))
	ps = *(*int32)(unsafe.Add(a, _consts[92]))
	if ps == 16 {
		cZ = pr << 4
		Hp = 0
		*(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[93]))) = Hp
		Hq = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[94]))) = pp
		MR = *(*float64)(unsafe.Add(a, uint32(cZ)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(cZ)+uint32(_consts[95]))) = hr
		*(*int32)(unsafe.Add(a, _consts[91])) = (pr + 1) & 15
		Fn2547(m, MR, Hq)
		a = m.M
		goto K
	}
	Hr = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = ps + 1
	pt = (pr + ps) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[93]))) = Hr
	*(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[94]))) = pp
	*(*float64)(unsafe.Add(a, uint32(pt)+uint32(_consts[95]))) = hr
	goto n3
fI:
	pv = base.I32_trunc_sat_f64_s(hs)
	if pv != 0 {
		goto n5
	}
n6:
	goto L
n5:
	Hu = *(*int32)(unsafe.Add(a, _consts[11]))
	if pv < 1 {
		goto n7
	}
	if !(uint32(pv) < uint32(Hu)) {
	}
n7:
	Hv = 0
	pw = *(*int32)(unsafe.Add(a, _consts[91]))
	px = *(*int32)(unsafe.Add(a, _consts[92]))
	if px == 16 {
		c0 = pw << 4
		Hw = 0
		*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[93]))) = Hw
		Hx = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[94]))) = pu
		MS = *(*float64)(unsafe.Add(a, uint32(c0)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(c0)+uint32(_consts[95]))) = hs
		*(*int32)(unsafe.Add(a, _consts[91])) = (pw + 1) & 15
		Fn2547(m, MS, Hx)
		a = m.M
		goto L
	}
	Hy = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = px + 1
	py = (pw + px) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[93]))) = Hy
	*(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[94]))) = pu
	*(*float64)(unsafe.Add(a, uint32(py)+uint32(_consts[95]))) = hs
	goto n6
fJ:
	pA = base.I32_trunc_sat_f64_s(ht)
	if pA != 0 {
		goto n8
	}
n9:
	goto M
n8:
	HB = *(*int32)(unsafe.Add(a, _consts[11]))
	if pA < 1 {
		goto oa
	}
	if !(uint32(pA) < uint32(HB)) {
	}
oa:
	HC = 0
	pB = *(*int32)(unsafe.Add(a, _consts[91]))
	pC = *(*int32)(unsafe.Add(a, _consts[92]))
	if pC == 16 {
		c1 = pB << 4
		HD = 0
		*(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[93]))) = HD
		HE = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[94]))) = pz
		MT = *(*float64)(unsafe.Add(a, uint32(c1)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(c1)+uint32(_consts[95]))) = ht
		*(*int32)(unsafe.Add(a, _consts[91])) = (pB + 1) & 15
		Fn2547(m, MT, HE)
		a = m.M
		goto M
	}
	HF = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = pC + 1
	pD = (pB + pC) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[93]))) = HF
	*(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[94]))) = pz
	*(*float64)(unsafe.Add(a, uint32(pD)+uint32(_consts[95]))) = ht
	goto n9
fK:
	pF = base.I32_trunc_sat_f64_s(hu)
	if pF != 0 {
		goto ob
	}
oc:
	goto N
ob:
	HI = *(*int32)(unsafe.Add(a, _consts[11]))
	if pF < 1 {
		goto od
	}
	if !(uint32(pF) < uint32(HI)) {
	}
od:
	HJ = 0
	pG = *(*int32)(unsafe.Add(a, _consts[91]))
	pH = *(*int32)(unsafe.Add(a, _consts[92]))
	if pH == 16 {
		c2 = pG << 4
		HK = 0
		*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[93]))) = HK
		HL = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[94]))) = pE
		MU = *(*float64)(unsafe.Add(a, uint32(c2)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(c2)+uint32(_consts[95]))) = hu
		*(*int32)(unsafe.Add(a, _consts[91])) = (pG + 1) & 15
		Fn2547(m, MU, HL)
		a = m.M
		goto N
	}
	HM = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = pH + 1
	pI = (pG + pH) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[93]))) = HM
	*(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[94]))) = pE
	*(*float64)(unsafe.Add(a, uint32(pI)+uint32(_consts[95]))) = hu
	goto oc
fL:
	pK = base.I32_trunc_sat_f64_s(hv)
	if pK != 0 {
		goto oe
	}
of:
	goto O
oe:
	HP = *(*int32)(unsafe.Add(a, _consts[11]))
	if pK < 1 {
		goto og
	}
	if !(uint32(pK) < uint32(HP)) {
	}
og:
	HQ = 0
	pL = *(*int32)(unsafe.Add(a, _consts[91]))
	pM = *(*int32)(unsafe.Add(a, _consts[92]))
	if pM == 16 {
		c3 = pL << 4
		HR = 0
		*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[93]))) = HR
		HS = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[94]))) = pJ
		MV = *(*float64)(unsafe.Add(a, uint32(c3)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(c3)+uint32(_consts[95]))) = hv
		*(*int32)(unsafe.Add(a, _consts[91])) = (pL + 1) & 15
		Fn2547(m, MV, HS)
		a = m.M
		goto O
	}
	HT = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = pM + 1
	pN = (pL + pM) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[93]))) = HT
	*(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[94]))) = pJ
	*(*float64)(unsafe.Add(a, uint32(pN)+uint32(_consts[95]))) = hv
	goto of
fM:
	pP = base.I32_trunc_sat_f64_s(hw)
	if pP != 0 {
		goto oh
	}
oi:
	goto P
oh:
	HW = *(*int32)(unsafe.Add(a, _consts[11]))
	if pP < 1 {
		goto oj
	}
	if !(uint32(pP) < uint32(HW)) {
	}
oj:
	HX = 0
	pQ = *(*int32)(unsafe.Add(a, _consts[91]))
	pR = *(*int32)(unsafe.Add(a, _consts[92]))
	if pR == 16 {
		c4 = pQ << 4
		HY = 0
		*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[93]))) = HY
		HZ = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[94]))) = pO
		MW = *(*float64)(unsafe.Add(a, uint32(c4)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(c4)+uint32(_consts[95]))) = hw
		*(*int32)(unsafe.Add(a, _consts[91])) = (pQ + 1) & 15
		Fn2547(m, MW, HZ)
		a = m.M
		goto P
	}
	H0 = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = pR + 1
	pS = (pQ + pR) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[93]))) = H0
	*(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[94]))) = pO
	*(*float64)(unsafe.Add(a, uint32(pS)+uint32(_consts[95]))) = hw
	goto oi
fN:
	fa = base.I32_trunc_sat_f64_s(hx)
	if fa != 0 {
		goto ok
	}
	if c5 != 4 {
		goto bL
	}
ok:
	tM = *(*int32)(unsafe.Add(a, _consts[11]))
	if c5&-129 != 67 {
		goto ol
	}
	if uint32(fa) < uint32(tM) {
		goto bL
	}
ol:
	if fa < 1 {
		goto om
	}
	if !(uint32(fa) < uint32(tM)) {
	}
om:
	H3 = 0
	pT = *(*int32)(unsafe.Add(a, _consts[91]))
	pU = *(*int32)(unsafe.Add(a, _consts[92]))
	if pU != 16 {
		goto on
	}
	c6 = pT << 4
	H4 = 0
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[93]))) = H4
	H5 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[94]))) = c5
	MX = *(*float64)(unsafe.Add(a, uint32(c6)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(c6)+uint32(_consts[95]))) = hx
	*(*int32)(unsafe.Add(a, _consts[91])) = (pT + 1) & 15
	Fn2547(m, MX, H5)
	a = m.M
	goto dr
bL:
	goto dr
on:
	H6 = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = pU + 1
	pV = (pT + pU) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[93]))) = H6
	*(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[94]))) = c5
	*(*float64)(unsafe.Add(a, uint32(pV)+uint32(_consts[95]))) = hx
	goto bL
fO:
	pX = base.I32_trunc_sat_f64_s(hy)
	if pX != 0 {
		goto oo
	}
op:
	goto Q
oo:
	H9 = *(*int32)(unsafe.Add(a, _consts[11]))
	if pX < 1 {
		goto oq
	}
	if !(uint32(pX) < uint32(H9)) {
	}
oq:
	Ia = 0
	pY = *(*int32)(unsafe.Add(a, _consts[91]))
	pZ = *(*int32)(unsafe.Add(a, _consts[92]))
	if pZ == 16 {
		c7 = pY << 4
		Ib = 0
		*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[93]))) = Ib
		Ic = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[94]))) = pW
		MY = *(*float64)(unsafe.Add(a, uint32(c7)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(c7)+uint32(_consts[95]))) = hy
		*(*int32)(unsafe.Add(a, _consts[91])) = (pY + 1) & 15
		Fn2547(m, MY, Ic)
		a = m.M
		goto Q
	}
	Id = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = pZ + 1
	p0 = (pY + pZ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[93]))) = Id
	*(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[94]))) = pW
	*(*float64)(unsafe.Add(a, uint32(p0)+uint32(_consts[95]))) = hy
	goto op
fP:
	p2 = base.I32_trunc_sat_f64_s(hz)
	if p2 != 0 {
		goto or
	}
os:
	goto R
or:
	Ig = *(*int32)(unsafe.Add(a, _consts[11]))
	if p2 < 1 {
		goto ot
	}
	if !(uint32(p2) < uint32(Ig)) {
	}
ot:
	Ih = 0
	p3 = *(*int32)(unsafe.Add(a, _consts[91]))
	p4 = *(*int32)(unsafe.Add(a, _consts[92]))
	if p4 == 16 {
		c8 = p3 << 4
		Ii = 0
		*(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[93]))) = Ii
		Ij = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[94]))) = p1
		MZ = *(*float64)(unsafe.Add(a, uint32(c8)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(c8)+uint32(_consts[95]))) = hz
		*(*int32)(unsafe.Add(a, _consts[91])) = (p3 + 1) & 15
		Fn2547(m, MZ, Ij)
		a = m.M
		goto R
	}
	Ik = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = p4 + 1
	p5 = (p3 + p4) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[93]))) = Ik
	*(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[94]))) = p1
	*(*float64)(unsafe.Add(a, uint32(p5)+uint32(_consts[95]))) = hz
	goto os
fQ:
	p7 = base.I32_trunc_sat_f64_s(hA)
	if p7 != 0 {
		goto ou
	}
ov:
	goto S
ou:
	In = *(*int32)(unsafe.Add(a, _consts[11]))
	if p7 < 1 {
		goto ow
	}
	if !(uint32(p7) < uint32(In)) {
	}
ow:
	Io = 0
	p8 = *(*int32)(unsafe.Add(a, _consts[91]))
	p9 = *(*int32)(unsafe.Add(a, _consts[92]))
	if p9 == 16 {
		c9 = p8 << 4
		Ip = 0
		*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[93]))) = Ip
		Iq = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[94]))) = p6
		M0 = *(*float64)(unsafe.Add(a, uint32(c9)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(c9)+uint32(_consts[95]))) = hA
		*(*int32)(unsafe.Add(a, _consts[91])) = (p8 + 1) & 15
		Fn2547(m, M0, Iq)
		a = m.M
		goto S
	}
	Ir = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = p9 + 1
	qa = (p8 + p9) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[93]))) = Ir
	*(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[94]))) = p6
	*(*float64)(unsafe.Add(a, uint32(qa)+uint32(_consts[95]))) = hA
	goto ov
fR:
	qc = base.I32_trunc_sat_f64_s(hB)
	if qc != 0 {
		goto ox
	}
oy:
	goto T
ox:
	Iu = *(*int32)(unsafe.Add(a, _consts[11]))
	if qc < 1 {
		goto oz
	}
	if !(uint32(qc) < uint32(Iu)) {
	}
oz:
	Iv = 0
	qd = *(*int32)(unsafe.Add(a, _consts[91]))
	qe = *(*int32)(unsafe.Add(a, _consts[92]))
	if qe == 16 {
		da = qd << 4
		Iw = 0
		*(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[93]))) = Iw
		Ix = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[94]))) = qb
		M1 = *(*float64)(unsafe.Add(a, uint32(da)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(da)+uint32(_consts[95]))) = hB
		*(*int32)(unsafe.Add(a, _consts[91])) = (qd + 1) & 15
		Fn2547(m, M1, Ix)
		a = m.M
		goto T
	}
	Iy = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = qe + 1
	qf = (qd + qe) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[93]))) = Iy
	*(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[94]))) = qb
	*(*float64)(unsafe.Add(a, uint32(qf)+uint32(_consts[95]))) = hB
	goto oy
fS:
	qh = base.I32_trunc_sat_f64_s(hC)
	if qh != 0 {
		goto oA
	}
oB:
	goto U
oA:
	IB = *(*int32)(unsafe.Add(a, _consts[11]))
	if qh < 1 {
		goto oC
	}
	if !(uint32(qh) < uint32(IB)) {
	}
oC:
	IC = 0
	qi = *(*int32)(unsafe.Add(a, _consts[91]))
	qj = *(*int32)(unsafe.Add(a, _consts[92]))
	if qj == 16 {
		db = qi << 4
		ID = 0
		*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[93]))) = ID
		IE = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[94]))) = qg
		M2 = *(*float64)(unsafe.Add(a, uint32(db)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(db)+uint32(_consts[95]))) = hC
		*(*int32)(unsafe.Add(a, _consts[91])) = (qi + 1) & 15
		Fn2547(m, M2, IE)
		a = m.M
		goto U
	}
	IF = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = qj + 1
	qk = (qi + qj) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[93]))) = IF
	*(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[94]))) = qg
	*(*float64)(unsafe.Add(a, uint32(qk)+uint32(_consts[95]))) = hC
	goto oB
fT:
	qm = base.I32_trunc_sat_f64_s(hD)
	if qm != 0 {
		goto oD
	}
oE:
	goto V
oD:
	II = *(*int32)(unsafe.Add(a, _consts[11]))
	if qm < 1 {
		goto oF
	}
	if !(uint32(qm) < uint32(II)) {
	}
oF:
	IJ = 0
	qn = *(*int32)(unsafe.Add(a, _consts[91]))
	qo = *(*int32)(unsafe.Add(a, _consts[92]))
	if qo == 16 {
		dc = qn << 4
		IK = 0
		*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[93]))) = IK
		IL = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[94]))) = ql
		M3 = *(*float64)(unsafe.Add(a, uint32(dc)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(dc)+uint32(_consts[95]))) = hD
		*(*int32)(unsafe.Add(a, _consts[91])) = (qn + 1) & 15
		Fn2547(m, M3, IL)
		a = m.M
		goto V
	}
	IM = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = qo + 1
	qp = (qn + qo) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[93]))) = IM
	*(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[94]))) = ql
	*(*float64)(unsafe.Add(a, uint32(qp)+uint32(_consts[95]))) = hD
	goto oE
fU:
	qr = base.I32_trunc_sat_f64_s(hE)
	if qr != 0 {
		goto oG
	}
oH:
	goto W
oG:
	IP = *(*int32)(unsafe.Add(a, _consts[11]))
	if qr < 1 {
		goto oI
	}
	if !(uint32(qr) < uint32(IP)) {
	}
oI:
	IQ = 0
	qs = *(*int32)(unsafe.Add(a, _consts[91]))
	qt = *(*int32)(unsafe.Add(a, _consts[92]))
	if qt == 16 {
		dd = qs << 4
		IR = 0
		*(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[93]))) = IR
		IS = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[94]))) = qq
		M4 = *(*float64)(unsafe.Add(a, uint32(dd)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(dd)+uint32(_consts[95]))) = hE
		*(*int32)(unsafe.Add(a, _consts[91])) = (qs + 1) & 15
		Fn2547(m, M4, IS)
		a = m.M
		goto W
	}
	IT = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = qt + 1
	qu = (qs + qt) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[93]))) = IT
	*(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[94]))) = qq
	*(*float64)(unsafe.Add(a, uint32(qu)+uint32(_consts[95]))) = hE
	goto oH
fV:
	qw = base.I32_trunc_sat_f64_s(hF)
	if qw != 0 {
		goto oJ
	}
oK:
	goto X
oJ:
	IW = *(*int32)(unsafe.Add(a, _consts[11]))
	if qw < 1 {
		goto oL
	}
	if !(uint32(qw) < uint32(IW)) {
	}
oL:
	IX = 0
	qx = *(*int32)(unsafe.Add(a, _consts[91]))
	qy = *(*int32)(unsafe.Add(a, _consts[92]))
	if qy == 16 {
		de = qx << 4
		IY = 0
		*(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[93]))) = IY
		IZ = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[94]))) = qv
		M5 = *(*float64)(unsafe.Add(a, uint32(de)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(de)+uint32(_consts[95]))) = hF
		*(*int32)(unsafe.Add(a, _consts[91])) = (qx + 1) & 15
		Fn2547(m, M5, IZ)
		a = m.M
		goto X
	}
	I0 = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = qy + 1
	qz = (qx + qy) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[93]))) = I0
	*(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[94]))) = qv
	*(*float64)(unsafe.Add(a, uint32(qz)+uint32(_consts[95]))) = hF
	goto oK
fW:
	qB = base.I32_trunc_sat_f64_s(hG)
	if qB != 0 {
		goto oM
	}
oN:
	goto Y
oM:
	I3 = *(*int32)(unsafe.Add(a, _consts[11]))
	if qB < 1 {
		goto oO
	}
	if !(uint32(qB) < uint32(I3)) {
	}
oO:
	I4 = 0
	qC = *(*int32)(unsafe.Add(a, _consts[91]))
	qD = *(*int32)(unsafe.Add(a, _consts[92]))
	if qD == 16 {
		df = qC << 4
		I5 = 0
		*(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[93]))) = I5
		I6 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[94]))) = qA
		M6 = *(*float64)(unsafe.Add(a, uint32(df)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(df)+uint32(_consts[95]))) = hG
		*(*int32)(unsafe.Add(a, _consts[91])) = (qC + 1) & 15
		Fn2547(m, M6, I6)
		a = m.M
		goto Y
	}
	I7 = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = qD + 1
	qE = (qC + qD) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[93]))) = I7
	*(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[94]))) = qA
	*(*float64)(unsafe.Add(a, uint32(qE)+uint32(_consts[95]))) = hG
	goto oN
fX:
	qG = base.I32_trunc_sat_f64_s(hH)
	if qG != 0 {
		goto oP
	}
oQ:
	goto Z
oP:
	Ja = *(*int32)(unsafe.Add(a, _consts[11]))
	if qG < 1 {
		goto oR
	}
	if !(uint32(qG) < uint32(Ja)) {
	}
oR:
	Jb = 0
	qH = *(*int32)(unsafe.Add(a, _consts[91]))
	qI = *(*int32)(unsafe.Add(a, _consts[92]))
	if qI == 16 {
		dg = qH << 4
		Jc = 0
		*(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[93]))) = Jc
		Jd = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[94]))) = qF
		M7 = *(*float64)(unsafe.Add(a, uint32(dg)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(dg)+uint32(_consts[95]))) = hH
		*(*int32)(unsafe.Add(a, _consts[91])) = (qH + 1) & 15
		Fn2547(m, M7, Jd)
		a = m.M
		goto Z
	}
	Je = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = qI + 1
	qJ = (qH + qI) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[93]))) = Je
	*(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[94]))) = qF
	*(*float64)(unsafe.Add(a, uint32(qJ)+uint32(_consts[95]))) = hH
	goto oQ
fY:
	qL = base.I32_trunc_sat_f64_s(hI)
	if qL != 0 {
		goto oS
	}
oT:
	goto aa
oS:
	Jh = *(*int32)(unsafe.Add(a, _consts[11]))
	if qL < 1 {
		goto oU
	}
	if !(uint32(qL) < uint32(Jh)) {
	}
oU:
	Ji = 0
	qM = *(*int32)(unsafe.Add(a, _consts[91]))
	qN = *(*int32)(unsafe.Add(a, _consts[92]))
	if qN == 16 {
		dh = qM << 4
		Jj = 0
		*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[93]))) = Jj
		Jk = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[94]))) = qK
		M8 = *(*float64)(unsafe.Add(a, uint32(dh)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(dh)+uint32(_consts[95]))) = hI
		*(*int32)(unsafe.Add(a, _consts[91])) = (qM + 1) & 15
		Fn2547(m, M8, Jk)
		a = m.M
		goto aa
	}
	Jl = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = qN + 1
	qO = (qM + qN) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[93]))) = Jl
	*(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[94]))) = qK
	*(*float64)(unsafe.Add(a, uint32(qO)+uint32(_consts[95]))) = hI
	goto oT
fZ:
	qQ = base.I32_trunc_sat_f64_s(hJ)
	if qQ != 0 {
		goto oV
	}
oW:
	goto ab
oV:
	Jo = *(*int32)(unsafe.Add(a, _consts[11]))
	if qQ < 1 {
		goto oX
	}
	if !(uint32(qQ) < uint32(Jo)) {
	}
oX:
	Jp = 0
	qR = *(*int32)(unsafe.Add(a, _consts[91]))
	qS = *(*int32)(unsafe.Add(a, _consts[92]))
	if qS == 16 {
		di = qR << 4
		Jq = 0
		*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[93]))) = Jq
		Jr = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[94]))) = qP
		M9 = *(*float64)(unsafe.Add(a, uint32(di)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(di)+uint32(_consts[95]))) = hJ
		*(*int32)(unsafe.Add(a, _consts[91])) = (qR + 1) & 15
		Fn2547(m, M9, Jr)
		a = m.M
		goto ab
	}
	Js = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = qS + 1
	qT = (qR + qS) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[93]))) = Js
	*(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[94]))) = qP
	*(*float64)(unsafe.Add(a, uint32(qT)+uint32(_consts[95]))) = hJ
	goto oW
f0:
	qV = base.I32_trunc_sat_f64_s(hK)
	if qV != 0 {
		goto oY
	}
oZ:
	goto ac
oY:
	Jv = *(*int32)(unsafe.Add(a, _consts[11]))
	if qV < 1 {
		goto o0
	}
	if !(uint32(qV) < uint32(Jv)) {
	}
o0:
	Jw = 0
	qW = *(*int32)(unsafe.Add(a, _consts[91]))
	qX = *(*int32)(unsafe.Add(a, _consts[92]))
	if qX == 16 {
		dj = qW << 4
		Jx = 0
		*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[93]))) = Jx
		Jy = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[94]))) = qU
		Na = *(*float64)(unsafe.Add(a, uint32(dj)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(dj)+uint32(_consts[95]))) = hK
		*(*int32)(unsafe.Add(a, _consts[91])) = (qW + 1) & 15
		Fn2547(m, Na, Jy)
		a = m.M
		goto ac
	}
	Jz = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = qX + 1
	qY = (qW + qX) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[93]))) = Jz
	*(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[94]))) = qU
	*(*float64)(unsafe.Add(a, uint32(qY)+uint32(_consts[95]))) = hK
	goto oZ
f1:
	q0 = base.I32_trunc_sat_f64_s(hL)
	if q0 != 0 {
		goto o1
	}
o2:
	goto ad
o1:
	JC = *(*int32)(unsafe.Add(a, _consts[11]))
	if q0 < 1 {
		goto o3
	}
	if !(uint32(q0) < uint32(JC)) {
	}
o3:
	JD = 0
	q1 = *(*int32)(unsafe.Add(a, _consts[91]))
	q2 = *(*int32)(unsafe.Add(a, _consts[92]))
	if q2 == 16 {
		dk = q1 << 4
		JE = 0
		*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[93]))) = JE
		JF = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[94]))) = qZ
		Nb = *(*float64)(unsafe.Add(a, uint32(dk)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(dk)+uint32(_consts[95]))) = hL
		*(*int32)(unsafe.Add(a, _consts[91])) = (q1 + 1) & 15
		Fn2547(m, Nb, JF)
		a = m.M
		goto ad
	}
	JG = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = q2 + 1
	q3 = (q1 + q2) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[93]))) = JG
	*(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[94]))) = qZ
	*(*float64)(unsafe.Add(a, uint32(q3)+uint32(_consts[95]))) = hL
	goto o2
f2:
	q5 = base.I32_trunc_sat_f64_s(hM)
	if q5 != 0 {
		goto o4
	}
o5:
	goto ae
o4:
	JJ = *(*int32)(unsafe.Add(a, _consts[11]))
	if q5 < 1 {
		goto o6
	}
	if !(uint32(q5) < uint32(JJ)) {
	}
o6:
	JK = 0
	q6 = *(*int32)(unsafe.Add(a, _consts[91]))
	q7 = *(*int32)(unsafe.Add(a, _consts[92]))
	if q7 == 16 {
		dl = q6 << 4
		JL = 0
		*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[93]))) = JL
		JM = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[94]))) = q4
		Nc = *(*float64)(unsafe.Add(a, uint32(dl)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(dl)+uint32(_consts[95]))) = hM
		*(*int32)(unsafe.Add(a, _consts[91])) = (q6 + 1) & 15
		Fn2547(m, Nc, JM)
		a = m.M
		goto ae
	}
	JN = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = q7 + 1
	q8 = (q6 + q7) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[93]))) = JN
	*(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[94]))) = q4
	*(*float64)(unsafe.Add(a, uint32(q8)+uint32(_consts[95]))) = hM
	goto o5
f3:
	fb = base.I32_trunc_sat_f64_s(hN)
	if fb != 0 {
		goto o7
	}
	if dm != 4 {
		goto bM
	}
o7:
	t2 = *(*int32)(unsafe.Add(a, _consts[11]))
	if dm&-129 != 67 {
		goto o8
	}
	if uint32(fb) < uint32(t2) {
		goto bM
	}
o8:
	if fb < 1 {
		goto o9
	}
	if !(uint32(fb) < uint32(t2)) {
	}
o9:
	JQ = 0
	q9 = *(*int32)(unsafe.Add(a, _consts[91]))
	ra = *(*int32)(unsafe.Add(a, _consts[92]))
	if ra != 16 {
		goto pa
	}
	dn = q9 << 4
	JR = 0
	*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[93]))) = JR
	JS = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[94]))) = dm
	Nd = *(*float64)(unsafe.Add(a, uint32(dn)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(dn)+uint32(_consts[95]))) = hN
	*(*int32)(unsafe.Add(a, _consts[91])) = (q9 + 1) & 15
	Fn2547(m, Nd, JS)
	a = m.M
	goto ds
bM:
	goto ds
pa:
	JT = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = ra + 1
	rb = (q9 + ra) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[93]))) = JT
	*(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[94]))) = dm
	*(*float64)(unsafe.Add(a, uint32(rb)+uint32(_consts[95]))) = hN
	goto bM
f4:
	fc = base.I32_trunc_sat_f64_s(hO)
	if fc != 0 {
		goto pb
	}
	if do != 4 {
		goto bN
	}
pb:
	t3 = *(*int32)(unsafe.Add(a, _consts[11]))
	if do&-129 != 67 {
		goto pc
	}
	if uint32(fc) < uint32(t3) {
		goto bN
	}
pc:
	if fc < 1 {
		goto pd
	}
	if !(uint32(fc) < uint32(t3)) {
	}
pd:
	JW = 0
	rc = *(*int32)(unsafe.Add(a, _consts[91]))
	rd = *(*int32)(unsafe.Add(a, _consts[92]))
	if rd != 16 {
		goto pe
	}
	dp = rc << 4
	JX = 0
	*(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[93]))) = JX
	JY = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[94]))) = do
	Ne = *(*float64)(unsafe.Add(a, uint32(dp)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(dp)+uint32(_consts[95]))) = hO
	*(*int32)(unsafe.Add(a, _consts[91])) = (rc + 1) & 15
	Fn2547(m, Ne, JY)
	a = m.M
	goto dt
bN:
	goto dt
pe:
	JZ = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = rd + 1
	re = (rc + rd) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[93]))) = JZ
	*(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[94]))) = do
	*(*float64)(unsafe.Add(a, uint32(re)+uint32(_consts[95]))) = hO
	goto bN
f5:
	fd = base.I32_trunc_sat_f64_s(hP)
	if fd != 0 {
		goto pf
	}
	if dq != 4 {
		goto bO
	}
pf:
	t4 = *(*int32)(unsafe.Add(a, _consts[11]))
	if dq&-129 != 67 {
		goto pg
	}
	if uint32(fd) < uint32(t4) {
		goto bO
	}
pg:
	if fd < 1 {
		goto ph
	}
	if !(uint32(fd) < uint32(t4)) {
	}
ph:
	J2 = 0
	rf = *(*int32)(unsafe.Add(a, _consts[91]))
	rg = *(*int32)(unsafe.Add(a, _consts[92]))
	if rg != 16 {
		goto pi
	}
	dr = rf << 4
	J3 = 0
	*(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[93]))) = J3
	J4 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[94]))) = dq
	Nf = *(*float64)(unsafe.Add(a, uint32(dr)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(dr)+uint32(_consts[95]))) = hP
	*(*int32)(unsafe.Add(a, _consts[91])) = (rf + 1) & 15
	Fn2547(m, Nf, J4)
	a = m.M
	goto du
bO:
	goto du
pi:
	J5 = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = rg + 1
	rh = (rf + rg) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[93]))) = J5
	*(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[94]))) = dq
	*(*float64)(unsafe.Add(a, uint32(rh)+uint32(_consts[95]))) = hP
	goto bO
f6:
	fe = base.I32_trunc_sat_f64_s(hQ)
	if fe != 0 {
		goto pj
	}
	if ds != 4 {
		goto bP
	}
pj:
	t5 = *(*int32)(unsafe.Add(a, _consts[11]))
	if ds&-129 != 67 {
		goto pk
	}
	if uint32(fe) < uint32(t5) {
		goto bP
	}
pk:
	if fe < 1 {
		goto pl
	}
	if !(uint32(fe) < uint32(t5)) {
	}
pl:
	J8 = 0
	ri = *(*int32)(unsafe.Add(a, _consts[91]))
	rj = *(*int32)(unsafe.Add(a, _consts[92]))
	if rj != 16 {
		goto pm
	}
	dt = ri << 4
	J9 = 0
	*(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[93]))) = J9
	Ka = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[94]))) = ds
	Ng = *(*float64)(unsafe.Add(a, uint32(dt)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(dt)+uint32(_consts[95]))) = hQ
	*(*int32)(unsafe.Add(a, _consts[91])) = (ri + 1) & 15
	Fn2547(m, Ng, Ka)
	a = m.M
	goto dv
bP:
	goto dv
pm:
	Kb = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = rj + 1
	rk = (ri + rj) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[93]))) = Kb
	*(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[94]))) = ds
	*(*float64)(unsafe.Add(a, uint32(rk)+uint32(_consts[95]))) = hQ
	goto bP
f7:
	ff = base.I32_trunc_sat_f64_s(hR)
	if ff != 0 {
		goto pn
	}
	if du != 4 {
		goto bQ
	}
pn:
	t6 = *(*int32)(unsafe.Add(a, _consts[11]))
	if du&-129 != 67 {
		goto po
	}
	if uint32(ff) < uint32(t6) {
		goto bQ
	}
po:
	if ff < 1 {
		goto pp
	}
	if !(uint32(ff) < uint32(t6)) {
	}
pp:
	Ke = 0
	rl = *(*int32)(unsafe.Add(a, _consts[91]))
	rm = *(*int32)(unsafe.Add(a, _consts[92]))
	if rm != 16 {
		goto pq
	}
	dv = rl << 4
	Kf = 0
	*(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[93]))) = Kf
	Kg = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[94]))) = du
	Nh = *(*float64)(unsafe.Add(a, uint32(dv)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(dv)+uint32(_consts[95]))) = hR
	*(*int32)(unsafe.Add(a, _consts[91])) = (rl + 1) & 15
	Fn2547(m, Nh, Kg)
	a = m.M
	goto dw
bQ:
	goto dw
pq:
	Kh = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = rm + 1
	rn = (rl + rm) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[93]))) = Kh
	*(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[94]))) = du
	*(*float64)(unsafe.Add(a, uint32(rn)+uint32(_consts[95]))) = hR
	goto bQ
f8:
	fg = base.I32_trunc_sat_f64_s(hS)
	if fg != 0 {
		goto pr
	}
	if dw != 4 {
		goto bR
	}
pr:
	t7 = *(*int32)(unsafe.Add(a, _consts[11]))
	if dw&-129 != 67 {
		goto ps
	}
	if uint32(fg) < uint32(t7) {
		goto bR
	}
ps:
	if fg < 1 {
		goto pt
	}
	if !(uint32(fg) < uint32(t7)) {
	}
pt:
	Kk = 0
	ro = *(*int32)(unsafe.Add(a, _consts[91]))
	rp = *(*int32)(unsafe.Add(a, _consts[92]))
	if rp != 16 {
		goto pu
	}
	dx = ro << 4
	Kl = 0
	*(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[93]))) = Kl
	Km = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[94]))) = dw
	Ni = *(*float64)(unsafe.Add(a, uint32(dx)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(dx)+uint32(_consts[95]))) = hS
	*(*int32)(unsafe.Add(a, _consts[91])) = (ro + 1) & 15
	Fn2547(m, Ni, Km)
	a = m.M
	goto dx
bR:
	goto dx
pu:
	Kn = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = rp + 1
	rq = (ro + rp) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[93]))) = Kn
	*(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[94]))) = dw
	*(*float64)(unsafe.Add(a, uint32(rq)+uint32(_consts[95]))) = hS
	goto bR
f9:
	fh = base.I32_trunc_sat_f64_s(hT)
	if fh != 0 {
		goto pv
	}
	if dy != 4 {
		goto bS
	}
pv:
	t8 = *(*int32)(unsafe.Add(a, _consts[11]))
	if dy&-129 != 67 {
		goto pw
	}
	if uint32(fh) < uint32(t8) {
		goto bS
	}
pw:
	if fh < 1 {
		goto px
	}
	if !(uint32(fh) < uint32(t8)) {
	}
px:
	Kq = 0
	rr = *(*int32)(unsafe.Add(a, _consts[91]))
	rs = *(*int32)(unsafe.Add(a, _consts[92]))
	if rs != 16 {
		goto py
	}
	dz = rr << 4
	Kr = 0
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[93]))) = Kr
	Ks = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[94]))) = dy
	Nj = *(*float64)(unsafe.Add(a, uint32(dz)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(dz)+uint32(_consts[95]))) = hT
	*(*int32)(unsafe.Add(a, _consts[91])) = (rr + 1) & 15
	Fn2547(m, Nj, Ks)
	a = m.M
	goto dy
bS:
	goto dy
py:
	Kt = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = rs + 1
	rt = (rr + rs) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[93]))) = Kt
	*(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[94]))) = dy
	*(*float64)(unsafe.Add(a, uint32(rt)+uint32(_consts[95]))) = hT
	goto bS
ga:
	fi = base.I32_trunc_sat_f64_s(hU)
	if fi != 0 {
		goto pz
	}
	if dA != 4 {
		goto bT
	}
pz:
	t9 = *(*int32)(unsafe.Add(a, _consts[11]))
	if dA&-129 != 67 {
		goto pA
	}
	if uint32(fi) < uint32(t9) {
		goto bT
	}
pA:
	if fi < 1 {
		goto pB
	}
	if !(uint32(fi) < uint32(t9)) {
	}
pB:
	Kw = 0
	ru = *(*int32)(unsafe.Add(a, _consts[91]))
	rv = *(*int32)(unsafe.Add(a, _consts[92]))
	if rv != 16 {
		goto pC
	}
	dB = ru << 4
	Kx = 0
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[93]))) = Kx
	Ky = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[94]))) = dA
	Nk = *(*float64)(unsafe.Add(a, uint32(dB)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(dB)+uint32(_consts[95]))) = hU
	*(*int32)(unsafe.Add(a, _consts[91])) = (ru + 1) & 15
	Fn2547(m, Nk, Ky)
	a = m.M
	goto dz
bT:
	goto dz
pC:
	Kz = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = rv + 1
	rw = (ru + rv) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[93]))) = Kz
	*(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[94]))) = dA
	*(*float64)(unsafe.Add(a, uint32(rw)+uint32(_consts[95]))) = hU
	goto bT
gb:
	fj = base.I32_trunc_sat_f64_s(hV)
	if fj != 0 {
		goto pD
	}
	if dC != 4 {
		goto bU
	}
pD:
	ua = *(*int32)(unsafe.Add(a, _consts[11]))
	if dC&-129 != 67 {
		goto pE
	}
	if uint32(fj) < uint32(ua) {
		goto bU
	}
pE:
	if fj < 1 {
		goto pF
	}
	if !(uint32(fj) < uint32(ua)) {
	}
pF:
	KC = 0
	rx = *(*int32)(unsafe.Add(a, _consts[91]))
	ry = *(*int32)(unsafe.Add(a, _consts[92]))
	if ry != 16 {
		goto pG
	}
	dD = rx << 4
	KD = 0
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[93]))) = KD
	KE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[94]))) = dC
	Nl = *(*float64)(unsafe.Add(a, uint32(dD)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(dD)+uint32(_consts[95]))) = hV
	*(*int32)(unsafe.Add(a, _consts[91])) = (rx + 1) & 15
	Fn2547(m, Nl, KE)
	a = m.M
	goto dA
bU:
	goto dA
pG:
	KF = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = ry + 1
	rz = (rx + ry) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[93]))) = KF
	*(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[94]))) = dC
	*(*float64)(unsafe.Add(a, uint32(rz)+uint32(_consts[95]))) = hV
	goto bU
}
func Fn2542(m *base.Module, l0 int32) {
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
	gG = *(*int32)(unsafe.Add(a, _consts[318]))
	if gG != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[319])) = 1
t:
	m.G0 = b + 32
	return
U:
	gH = 0
	gI = *(*int32)(unsafe.Add(a, _consts[11]))
	if gI == gH {
		goto t
	}
	gJ = 0
	a3 = 0
	*(*int64)(unsafe.Add(a, _consts[320])) = a3
	*(*int64)(unsafe.Add(a, _consts[321])) = a3
	*(*int64)(unsafe.Add(a, _consts[322])) = a3
	*(*int64)(unsafe.Add(a, _consts[323])) = a3
	y = gJ
V:
	R = y * 12
	if 23 < uint32(y+-32) {
		goto W
	}
	aq = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[324])))
	ar = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[8])))
	if uint32(ar) <= uint32(aq) {
		U = aq
		A = ar
		goto c
	}
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[7]))))
	gL = *(*int32)(unsafe.Add(a, _consts[13]))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[324]))) = A
	gS = 0
	lf = *(*int64)(unsafe.Add(a, _consts[325]))
	*(*int64)(unsafe.Add(a, _consts[325])) = lf + base.I64_extend_i32_u(A-U)
	cq = y + 1
	if cq != 56 {
		y = cq
		goto V
	}
	gT = 0
	*(*int32)(unsafe.Add(a, _consts[326])) = l0
	av = *(*int32)(unsafe.Add(a, _consts[327]))
	aw = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[90])) = base.B2i32(33554432 < uint32(av-aw))
	if l0 != 0 {
		goto a
	}
	gU = 0
	ge = 0
	*(*int64)(unsafe.Add(a, _consts[328])) = ge
	*(*int64)(unsafe.Add(a, _consts[329])) = ge
	cr = *(*int32)(unsafe.Add(a, _consts[330]))
	if uint32(av) <= uint32(cr) {
		goto u
	}
	cs = *(*int32)(unsafe.Add(a, _consts[331]))
	if uint32(cs) <= uint32(aw) {
		goto u
	}
	B = int32(uint32(aw) >> 10)
	ax = int32(uint32(int32(uint32(cr)>>4)+63) >> 6)
	if uint32(ax) <= uint32(B) {
		goto v
	}
	gV = 0
	V = *(*int32)(unsafe.Add(a, _consts[13]))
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
	X = *(*int32)(unsafe.Add(a, _consts[13]))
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
	*(*int32)(unsafe.Add(a, _consts[332])) = cU
	cV = *(*int32)(unsafe.Add(a, _consts[333]))
	if cV == cU {
		goto w
	}
	gY = 0
	gZ = *(*int32)(unsafe.Add(a, _consts[334]))
	cW = gZ << 3
	if cW == gY {
		goto w
	}
	base.MemoryFill(m, cV, int32(0), cW)
w:
	aJ = 0
	*(*int32)(unsafe.Add(a, _consts[335])) = aJ
	*(*int32)(unsafe.Add(a, _consts[336])) = aJ
	*(*int32)(unsafe.Add(a, _consts[337])) = aJ
	*(*int32)(unsafe.Add(a, _consts[338])) = aJ
	g0 = *(*int32)(unsafe.Add(a, _consts[339]))
	if g0 < 1 {
		goto ae
	}
	cX = 0
	bk = cX
	cY = cX
af:
	g1 = 0
	g2 = *(*int32)(unsafe.Add(a, _consts[340]))
	g3 = *(*int32)(unsafe.Add(a, _consts[341]))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3+bk)))
	cZ = g2 + g4<<4
	a8 = *(*float64)(unsafe.Add(a, uint32(cZ)))
	ab = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	g5 = *(*int32)(unsafe.Add(a, _consts[90]))
	if g5 != 0 {
		goto ag
	}
	Fn2547(m, a8, ab)
	a = m.M
x:
	c1 = cY + 1
	ha = *(*int32)(unsafe.Add(a, _consts[339]))
	if c1 < ha {
		bk = bk + 4
		cY = c1
		goto af
	}
ae:
	c2 = *(*int32)(unsafe.Add(a, _consts[342]))
	if c2 < 1 {
		goto ah
	}
	c3 = 0
	hb = *(*int32)(unsafe.Add(a, _consts[343]))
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
	hc = *(*int32)(unsafe.Add(a, _consts[90]))
	if hc != 0 {
		goto al
	}
	Fn2547(m, a9, E)
	a = m.M
z:
	hh = 0
	hi = *(*int32)(unsafe.Add(a, _consts[342]))
	hj = *(*int32)(unsafe.Add(a, _consts[343]))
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
	hk = *(*int32)(unsafe.Add(a, _consts[344]))
	if hk < 1 {
		goto am
	}
	c8 = 0
	bu = c8
	c9 = c8
an:
	hl = 0
	hm = *(*int32)(unsafe.Add(a, _consts[345]))
	hn = *(*int32)(unsafe.Add(a, uint32(hm+bu)))
	ba = base.F64_convert_i32_u(hn)
	bv = 29
	ho = *(*int32)(unsafe.Add(a, _consts[90]))
	if ho != 0 {
		goto ao
	}
	Fn2547(m, ba, bv)
	a = m.M
A:
	da = c9 + 1
	hu = *(*int32)(unsafe.Add(a, _consts[344]))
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
	hw = *(*int32)(unsafe.Add(a, _consts[346]))
	if uint32(hw) <= uint32(af+8) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, _consts[346])) = af + 8
ap:
	db = *(*int32)(unsafe.Add(a, _consts[29]))
	if db < 1 {
		goto aq
	}
	dc = *(*int32)(unsafe.Add(a, _consts[31]))
	Fn2599(m, dc, dc+db*164)
	a = m.M
aq:
	Fn2576(m)
	a = m.M
	Fn1708(m)
	a = m.M
B:
	dd = *(*int32)(unsafe.Add(a, _consts[336]))
	if dd < 1 {
		goto ar
	}
	hx = 0
	de = dd + -1
	*(*int32)(unsafe.Add(a, _consts[336])) = de
	hy = *(*int32)(unsafe.Add(a, _consts[347]))
	df = hy + de<<3
	hz = *(*int32)(unsafe.Add(a, uint32(df)))
	hA = *(*int32)(unsafe.Add(a, uint32(df)+4))
	Fn2546(m, hz, hA)
	a = m.M
	goto B
W:
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[8])))
	z = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[324])))
	if uint32(S) <= uint32(z) {
		U = z
		A = S
		goto c
	}
	gM = 0
	gN = *(*int32)(unsafe.Add(a, _consts[348]))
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
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[349]))))
	gR = *(*int32)(unsafe.Add(a, _consts[13]))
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
	ld = *(*int64)(unsafe.Add(a, uint32(gQ<<3+33762528+int32(uint32(T-cj<<9&268434944)>>3)&536870904)))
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
	Z = *(*int32)(unsafe.Add(a, _consts[13]))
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
	c0 = *(*int32)(unsafe.Add(a, _consts[11]))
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
	bl = *(*int32)(unsafe.Add(a, _consts[91]))
	bm = *(*int32)(unsafe.Add(a, _consts[92]))
	if bm != 16 {
		goto aC
	}
	ac = bl << 4
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[93]))) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[94]))) = ab
	lN = *(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[95]))) = a8
	*(*int32)(unsafe.Add(a, _consts[91])) = (bl + 1) & 15
	Fn2547(m, lN, g8)
	a = m.M
	goto x
i:
	goto x
aC:
	g9 = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = bm + 1
	bn = (bl + bm) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[93]))) = g9
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[94]))) = ab
	*(*float64)(unsafe.Add(a, uint32(bn)+uint32(_consts[95]))) = a8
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
	c6 = *(*int32)(unsafe.Add(a, _consts[11]))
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
	bq = *(*int32)(unsafe.Add(a, _consts[91]))
	br = *(*int32)(unsafe.Add(a, _consts[92]))
	if br != 16 {
		goto aG
	}
	ad = bq << 4
	he = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[93]))) = he
	hf = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[94]))) = E
	lO = *(*float64)(unsafe.Add(a, uint32(ad)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(ad)+uint32(_consts[95]))) = a9
	*(*int32)(unsafe.Add(a, _consts[91])) = (bq + 1) & 15
	Fn2547(m, lO, hf)
	a = m.M
	goto z
j:
	goto z
aG:
	hg = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = br + 1
	bs = (bq + br) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[93]))) = hg
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[94]))) = E
	*(*float64)(unsafe.Add(a, uint32(bs)+uint32(_consts[95]))) = a9
	goto j
ao:
	bw = base.I32_trunc_sat_f64_s(ba)
	if bw != 0 {
		goto aH
	}
aI:
	goto A
aH:
	hp = *(*int32)(unsafe.Add(a, _consts[11]))
	if bw < 1 {
		goto aJ
	}
	if !(uint32(bw) < uint32(hp)) {
	}
aJ:
	hq = 0
	bx = *(*int32)(unsafe.Add(a, _consts[91]))
	by = *(*int32)(unsafe.Add(a, _consts[92]))
	if by == 16 {
		ae = bx << 4
		hr = 0
		*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[93]))) = hr
		hs = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[94]))) = bv
		lP = *(*float64)(unsafe.Add(a, uint32(ae)+uint32(_consts[95])))
		*(*float64)(unsafe.Add(a, uint32(ae)+uint32(_consts[95]))) = ba
		*(*int32)(unsafe.Add(a, _consts[91])) = (bx + 1) & 15
		Fn2547(m, lP, hs)
		a = m.M
		goto A
	}
	ht = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = by + 1
	bz = (bx + by) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[93]))) = ht
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[94]))) = bv
	*(*float64)(unsafe.Add(a, uint32(bz)+uint32(_consts[95]))) = ba
	goto aI
aK:
	hE = 0
	bb = *(*float64)(unsafe.Add(a, _consts[34]))
	ag = *(*int32)(unsafe.Add(a, _consts[33]))
	hF = *(*int32)(unsafe.Add(a, _consts[90]))
	if hF != 0 {
		goto aL
	}
	Fn2547(m, bb, ag)
	a = m.M
C:
	hK = 0
	bc = *(*float64)(unsafe.Add(a, _consts[350]))
	ai = *(*int32)(unsafe.Add(a, _consts[351]))
	hL = *(*int32)(unsafe.Add(a, _consts[90]))
	if hL != 0 {
		goto aM
	}
	Fn2547(m, bc, ai)
	a = m.M
D:
	Fn1704(m)
	a = m.M
E:
	dl = *(*int32)(unsafe.Add(a, _consts[336]))
	if dl < 1 {
		goto aN
	}
	hQ = 0
	dm = dl + -1
	*(*int32)(unsafe.Add(a, _consts[336])) = dm
	hR = *(*int32)(unsafe.Add(a, _consts[347]))
	dn = hR + dm<<3
	hS = *(*int32)(unsafe.Add(a, uint32(dn)))
	hT = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	Fn2546(m, hS, hT)
	a = m.M
	goto E
aO:
	m.G0 = af + 16
	goto aK
ar:
	hB = 0
	dg = *(*int32)(unsafe.Add(a, _consts[92]))
	if dg == hB {
		goto aO
	}
	hC = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = dg + -1
	dh = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = (dh + 1) & 15
	di = dh << 4
	lQ = *(*float64)(unsafe.Add(a, uint32(di)+uint32(_consts[95])))
	hD = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[94])))
	Fn2547(m, lQ, hD)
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
	dj = *(*int32)(unsafe.Add(a, _consts[11]))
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
	bA = *(*int32)(unsafe.Add(a, _consts[91]))
	bB = *(*int32)(unsafe.Add(a, _consts[92]))
	if bB != 16 {
		goto aS
	}
	ah = bA << 4
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[93]))) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[94]))) = ag
	lR = *(*float64)(unsafe.Add(a, uint32(ah)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(ah)+uint32(_consts[95]))) = bb
	*(*int32)(unsafe.Add(a, _consts[91])) = (bA + 1) & 15
	Fn2547(m, lR, hI)
	a = m.M
	goto C
k:
	goto C
aS:
	hJ = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = bB + 1
	bC = (bA + bB) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[93]))) = hJ
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[94]))) = ag
	*(*float64)(unsafe.Add(a, uint32(bC)+uint32(_consts[95]))) = bb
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
	dk = *(*int32)(unsafe.Add(a, _consts[11]))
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
	bD = *(*int32)(unsafe.Add(a, _consts[91]))
	bE = *(*int32)(unsafe.Add(a, _consts[92]))
	if bE != 16 {
		goto aW
	}
	aj = bD << 4
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[93]))) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[94]))) = ai
	lS = *(*float64)(unsafe.Add(a, uint32(aj)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(aj)+uint32(_consts[95]))) = bc
	*(*int32)(unsafe.Add(a, _consts[91])) = (bD + 1) & 15
	Fn2547(m, lS, hO)
	a = m.M
	goto D
l:
	goto D
aW:
	hP = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = bE + 1
	bF = (bD + bE) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[93]))) = hP
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[94]))) = ai
	*(*float64)(unsafe.Add(a, uint32(bF)+uint32(_consts[95]))) = bc
	goto l
aX:
	if l0 == 0 {
		goto aY
	}
	hX = 0
	hY = *(*int32)(unsafe.Add(a, _consts[11]))
	dr = 9
	ds = int32(uint32(hY) >> (uint(dr) % 32))
	dt = ds & 8388600
	hZ = *(*int32)(unsafe.Add(a, _consts[327]))
	bG = int32(uint32(hZ) >> (uint(dr) % 32))
	if uint32(bG) <= uint32(dt) {
		goto F
	}
	aQ = dt
aZ:
	h0 = *(*int32)(unsafe.Add(a, _consts[12]))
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
	h2 = *(*int32)(unsafe.Add(a, _consts[12]))
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(h2+ak))))
	if h3 == h1 {
		goto d
	}
	h4 = 0
	*(*int32)(unsafe.Add(a, _consts[352])) = h4
	Fn2601(m, ak)
	a = m.M
H:
	du = *(*int32)(unsafe.Add(a, _consts[336]))
	if du < 1 {
		goto a1
	}
	h5 = 0
	dv = du + -1
	*(*int32)(unsafe.Add(a, _consts[336])) = dv
	h6 = *(*int32)(unsafe.Add(a, _consts[347]))
	dw = h6 + dv<<3
	h7 = *(*int32)(unsafe.Add(a, uint32(dw)))
	h8 = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	Fn2546(m, h7, h8)
	a = m.M
	goto H
aN:
	hU = 0
	do = *(*int32)(unsafe.Add(a, _consts[92]))
	if do == hU {
		goto aX
	}
	hV = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = do + -1
	dp = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = (dp + 1) & 15
	dq = dp << 4
	lT = *(*float64)(unsafe.Add(a, uint32(dq)+uint32(_consts[95])))
	hW = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[94])))
	Fn2547(m, lT, hW)
	a = m.M
	goto E
b:
	ga = 0
	lM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, _consts[353])) = lM
	base.MemoryFill(m, int32(33844816), ga, int32(672))
	*(*int64)(unsafe.Add(a, _consts[325])) = 0
	*(*int32)(unsafe.Add(a, _consts[326])) = ga
	goto t
I:
	k8 = 0
	lL = *(*int64)(unsafe.Add(a, _consts[328]))
	*(*int64)(unsafe.Add(a, _consts[328])) = lL + gC
	*(*int32)(unsafe.Add(a, _consts[354])) = k8
	f4 = *(*int32)(unsafe.Add(a, _consts[327]))
	f5 = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(f4) <= uint32(f5) {
		goto b
	}
	k9 = *(*int32)(unsafe.Add(a, _consts[355]))
	cb = f4
	cc = k9
a2:
	f6 = int32(uint32(cb)>>13) + -1
	gD = int64(1) << (uint(base.I64_extend_i32_u(f6)) % 64)
	f7 = int32(uint32(f6)>>3) & 536870904
	gE = *(*int64)(unsafe.Add(a, uint32(f7)+uint32(_consts[356])))
	if gD&gE == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f7)+uint32(_consts[356]))) = gE & (gD ^ -1)
	if cc != 0 {
		goto a3
	}
	f9 = 0
a4:
	cd = cb + -8192
	*(*int32)(unsafe.Add(a, _consts[327])) = cd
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
	js = *(*int32)(unsafe.Add(a, _consts[357]))
	jt = *(*int32)(unsafe.Add(a, _consts[358]))
	Fn2584(m, js, jt)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, _consts[359]))
	Fn2568(m, ju)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, _consts[360]))
	Fn2568(m, jv)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, _consts[361]))
	Fn2568(m, jw)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, _consts[362]))
	Fn2588(m, jx)
	a = m.M
	Fn998(m)
	a = m.M
	jy = m.G0
	f = jy - 32
	m.G0 = f
	jz = Fn2592(m)
	a = m.M
	jA = Fn1706(m)
	a = m.M
	if jz|jA == 0 {
		goto J
	}
m:
	ey = *(*int32)(unsafe.Add(a, _consts[336]))
	if ey < 1 {
		goto a6
	}
	jB = 0
	ez = ey + -1
	*(*int32)(unsafe.Add(a, _consts[336])) = ez
	jC = *(*int32)(unsafe.Add(a, _consts[347]))
	eA = jC + ez<<3
	jD = *(*int32)(unsafe.Add(a, uint32(eA)))
	jE = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	Fn2546(m, jD, jE)
	a = m.M
	goto m
a7:
	ig = 0
	ih = *(*int32)(unsafe.Add(a, _consts[357]))
	ii = *(*int32)(unsafe.Add(a, _consts[358]))
	Fn2584(m, ih, ii)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, _consts[359]))
	Fn2568(m, ij)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, _consts[360]))
	Fn2568(m, ik)
	a = m.M
	il = *(*int32)(unsafe.Add(a, _consts[361]))
	Fn2568(m, il)
	a = m.M
	im = *(*int32)(unsafe.Add(a, _consts[362]))
	Fn2588(m, im)
	a = m.M
	Fn998(m)
	a = m.M
	in = m.G0
	e = in - 32
	m.G0 = e
	io = Fn2592(m)
	a = m.M
	ip = Fn1706(m)
	a = m.M
	if io|ip == 0 {
		goto K
	}
n:
	dC = *(*int32)(unsafe.Add(a, _consts[336]))
	if dC < 1 {
		goto a8
	}
	iq = 0
	dD = dC + -1
	*(*int32)(unsafe.Add(a, _consts[336])) = dD
	ir = *(*int32)(unsafe.Add(a, _consts[347]))
	dE = ir + dD<<3
	is = *(*int32)(unsafe.Add(a, uint32(dE)))
	it = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	Fn2546(m, is, it)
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
	id = *(*int32)(unsafe.Add(a, _consts[12]))
	ie = *(*int32)(unsafe.Add(a, _consts[352]))
	*(*uint8)(unsafe.Add(a, uint32(id+ak))) = uint8(ie)
	goto d
a1:
	h9 = 0
	dx = *(*int32)(unsafe.Add(a, _consts[92]))
	if dx == h9 {
		goto a9
	}
	ia = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = dx + -1
	dy = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = (dy + 1) & 15
	dz = dy << 4
	lU = *(*float64)(unsafe.Add(a, uint32(dz)+uint32(_consts[95])))
	ib = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[94])))
	Fn2547(m, lU, ib)
	a = m.M
	goto H
o:
	dM = *(*int32)(unsafe.Add(a, _consts[336]))
	if dM < 1 {
		goto ba
	}
	iD = 0
	dN = dM + -1
	*(*int32)(unsafe.Add(a, _consts[336])) = dN
	iE = *(*int32)(unsafe.Add(a, _consts[347]))
	dO = iE + dN<<3
	iF = *(*int32)(unsafe.Add(a, uint32(dO)))
	iG = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	Fn2546(m, iF, iG)
	a = m.M
	goto o
K:
	Fn2593(m)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, _consts[337]))
	if dI < 1 {
		goto bb
	}
	iy = 0
	iz = *(*int32)(unsafe.Add(a, _consts[363]))
	iA = *(*int32)(unsafe.Add(a, _consts[1]))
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
	iC = Fn2591(m, e)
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
	Fn2596(m)
	a = m.M
	Fn1707(m)
	a = m.M
	m.G0 = e + 32
	goto o
a8:
	dF = *(*int32)(unsafe.Add(a, _consts[92]))
	if dF != 0 {
		goto bf
	}
	iu = Fn2592(m)
	a = m.M
	iv = Fn1706(m)
	a = m.M
	if iu|iv == 0 {
		goto K
	}
	goto n
bf:
	iw = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = dF + -1
	dG = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = (dG + 1) & 15
	dH = dG << 4
	lV = *(*float64)(unsafe.Add(a, uint32(dH)+uint32(_consts[95])))
	ix = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[94])))
	Fn2547(m, lV, ix)
	a = m.M
	goto n
bd:
	if P&4398046511104 != 0 {
		Fn2513(m, e+16, P)
		a = m.M
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = int64(uint64(P)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(base.I32_wrap_i64(P))
	goto L
bg:
	Fn1001(m)
	a = m.M
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cf
	*(*int64)(unsafe.Add(a, uint32(b))) = cf
	iK = *(*int32)(unsafe.Add(a, _consts[354]))
	if iK < 1 {
		gC = cf
		goto I
	}
	dS = 0
	bJ = dS
	dT = dS
bh:
	iL = 0
	iM = *(*int32)(unsafe.Add(a, _consts[364]))
	iN = *(*int32)(unsafe.Add(a, _consts[365]))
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
	jn = *(*int32)(unsafe.Add(a, _consts[348]))
	ew = jn + d*12
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(ew)+2)))
	jp = jo & 254
	*(*uint8)(unsafe.Add(a, uint32(ew)+2)) = uint8(jp)
	ex = dT + 1
	jq = *(*int32)(unsafe.Add(a, _consts[354]))
	if jq <= ex {
		goto a5
	}
	bJ = bJ + 4
	dT = ex
	goto bh
ba:
	iH = 0
	dP = *(*int32)(unsafe.Add(a, _consts[92]))
	if dP == iH {
		goto bg
	}
	iI = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = dP + -1
	dQ = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = (dQ + 1) & 15
	dR = dQ << 4
	lW = *(*float64)(unsafe.Add(a, uint32(dR)+uint32(_consts[95])))
	iJ = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[94])))
	Fn2547(m, lW, iJ)
	a = m.M
	goto o
bj:
	em = 8
	en = b + em
	i8 = 0
	i9 = *(*int32)(unsafe.Add(a, _consts[13]))
	H = i9 + d<<(uint(em)%32)&134217472
	gk = *(*int64)(unsafe.Add(a, uint32(H)+16))
	gl = gk & 1
	ja = *(*int32)(unsafe.Add(a, _consts[348]))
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
	dW = *(*int32)(unsafe.Add(a, _consts[348]))
	g = dW + d*12
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[366]))))
	dX = k << 3
	if uint32(dU) < uint32(dX) {
		goto bl
	}
	dY = dU
bm:
	iQ = *(*int32)(unsafe.Add(a, _consts[13]))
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
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[367])))
	if d5 == 0 {
		goto p
	}
	d6 = d5 + -1
	if d6 != d {
		goto bp
	}
	eb = d4 + 33845488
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
	iT = *(*int32)(unsafe.Add(a, _consts[364]))
	*(*uint8)(unsafe.Add(a, uint32(iT+d+G))) = uint8(aT)
	iU = *(*int32)(unsafe.Add(a, _consts[364]))
	*(*uint8)(unsafe.Add(a, uint32(iU+d+G+1))) = uint8(aT)
	iV = *(*int32)(unsafe.Add(a, _consts[364]))
	*(*uint8)(unsafe.Add(a, uint32(iV+d+G+2))) = uint8(aT)
	iW = *(*int32)(unsafe.Add(a, _consts[364]))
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
	iY = *(*int32)(unsafe.Add(a, _consts[364]))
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
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[368]))))
	if 7 < uint32(bN) {
		goto O
	}
	iZ = bN + 1
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[368]))) = uint8(iZ)
	*(*int32)(unsafe.Add(a, uint32(k<<5+bN<<2)+uint32(_consts[369]))) = d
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
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[370]))))
	if uint32(i5) <= uint32(aS) {
		goto e
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if ek&4 != 0 {
		goto e
	}
	el = aR << 2
	i6 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i6
	i7 = ek | 4
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(i7)
	*(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[367]))) = d + 1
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
	i1 = *(*int32)(unsafe.Add(a, _consts[364]))
	*(*uint8)(unsafe.Add(a, uint32(i1+t))) = uint8(i0)
	ei = int32(uint32(t)>>3) & 536870904
	lm = *(*int64)(unsafe.Add(a, uint32(ei)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(ei)+uint32(_consts[356]))) = int64(1)<<(uint(base.I64_extend_i32_u(t))%64) | lm
	i2 = *(*int32)(unsafe.Add(a, _consts[355]))
	*(*int32)(unsafe.Add(a, _consts[355])) = i2 + 1
	i3 = *(*int32)(unsafe.Add(a, _consts[371]))
	if uint32(i3) <= uint32(t) {
		goto by
	}
	*(*int32)(unsafe.Add(a, _consts[371])) = t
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
	jb = *(*int32)(unsafe.Add(a, _consts[364]))
	*(*uint8)(unsafe.Add(a, uint32(jb+d+I))) = uint8(aU)
	jc = *(*int32)(unsafe.Add(a, _consts[364]))
	*(*uint8)(unsafe.Add(a, uint32(jc+d+I+1))) = uint8(aU)
	jd = *(*int32)(unsafe.Add(a, _consts[364]))
	*(*uint8)(unsafe.Add(a, uint32(jd+d+I+2))) = uint8(aU)
	je = *(*int32)(unsafe.Add(a, _consts[364]))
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
	jg = *(*int32)(unsafe.Add(a, _consts[364]))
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
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[368]))))
	if 7 < uint32(bR) {
		goto P
	}
	jh = bR + 1
	*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[368]))) = uint8(jh)
	*(*int32)(unsafe.Add(a, uint32(h<<5+bR<<2)+uint32(_consts[369]))) = d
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
	jj = *(*int32)(unsafe.Add(a, _consts[364]))
	*(*uint8)(unsafe.Add(a, uint32(jj+u))) = uint8(ji)
	eu = int32(uint32(u)>>3) & 536870904
	lq = *(*int64)(unsafe.Add(a, uint32(eu)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(eu)+uint32(_consts[356]))) = int64(1)<<(uint(base.I64_extend_i32_u(u))%64) | lq
	jk = *(*int32)(unsafe.Add(a, _consts[355]))
	*(*int32)(unsafe.Add(a, _consts[355])) = jk + 1
	jl = *(*int32)(unsafe.Add(a, _consts[371]))
	if uint32(jl) <= uint32(u) {
		goto bF
	}
	*(*int32)(unsafe.Add(a, _consts[371])) = u
bF:
	ev = et + -1
	if ev != 0 {
		u = u + 1
		et = ev
		goto bE
	}
	goto f
q:
	eI = *(*int32)(unsafe.Add(a, _consts[336]))
	if eI < 1 {
		goto bG
	}
	jO = 0
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, _consts[336])) = eJ
	jP = *(*int32)(unsafe.Add(a, _consts[347]))
	eK = jP + eJ<<3
	jQ = *(*int32)(unsafe.Add(a, uint32(eK)))
	jR = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	Fn2546(m, jQ, jR)
	a = m.M
	goto q
J:
	Fn2593(m)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, _consts[337]))
	if eE < 1 {
		goto bH
	}
	jJ = 0
	jK = *(*int32)(unsafe.Add(a, _consts[363]))
	jL = *(*int32)(unsafe.Add(a, _consts[1]))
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
	jN = Fn2591(m, f)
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
	Fn2596(m)
	a = m.M
	Fn1707(m)
	a = m.M
	m.G0 = f + 32
	goto q
a6:
	eB = *(*int32)(unsafe.Add(a, _consts[92]))
	if eB != 0 {
		goto bL
	}
	jF = Fn2592(m)
	a = m.M
	jG = Fn1706(m)
	a = m.M
	if jF|jG == 0 {
		goto J
	}
	goto m
bL:
	jH = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = eB + -1
	eC = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = (eC + 1) & 15
	eD = eC << 4
	lX = *(*float64)(unsafe.Add(a, uint32(eD)+uint32(_consts[95])))
	jI = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[94])))
	Fn2547(m, lX, jI)
	a = m.M
	goto m
bJ:
	if Q&4398046511104 != 0 {
		Fn2513(m, f+16, Q)
		a = m.M
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = int64(uint64(Q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(base.I32_wrap_i64(Q))
	goto Q
bM:
	Fn1001(m)
	a = m.M
	gp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gp
	*(*int64)(unsafe.Add(a, uint32(b))) = gp
	aV = *(*int32)(unsafe.Add(a, _consts[354]))
	if aV < 1 {
		goto R
	}
	eO = aV & 3
	jV = 0
	eP = *(*int32)(unsafe.Add(a, _consts[365]))
	al = *(*int32)(unsafe.Add(a, _consts[348]))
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
	*(*int32)(unsafe.Add(a, _consts[354])) = e0
	kb = *(*int32)(unsafe.Add(a, _consts[348]))
	bV = e0
bQ:
	e1 = bV << 2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[367])))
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
	*(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[367]))) = 0
	e7 = bV + 1
	if e7 != 56 {
		bV = e7
		goto bQ
	}
	ke = 0
	kf = *(*int32)(unsafe.Add(a, _consts[11]))
	e8 = 13
	bW = int32(uint32(kf) >> (uint(e8) % 32))
	kg = *(*int32)(unsafe.Add(a, _consts[327]))
	e9 = int32(uint32(kg) >> (uint(e8) % 32))
	if uint32(e9) <= uint32(bW) {
		ap = 0
		goto bT
	}
	c = bW
	bX = bW*12 | 2
bU:
	kh = *(*int32)(unsafe.Add(a, _consts[364]))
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
	*(*int64)(unsafe.Add(a, _consts[372])) = ap
	fN = 16
	b6 = b + fN
	kT = m.G0
	a1 = kT - fN
	m.G0 = a1
	kU = *(*int32)(unsafe.Add(a, _consts[373]))
	fO = Fn1075(m, kU, 1, a1+8)
	a = m.M
	if fO == kS {
		goto bX
	}
	*(*int32)(unsafe.Add(a, _consts[374])) = fO
bY:
	m.G0 = a1 + 16
	lG = *(*int64)(unsafe.Add(a, uint32(b)+16))
	kV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	kW = base.I32_div_s(kV, int32(1000000))
	a7 = base.I64_div_s(lG*1000+base.I64_extend_i32_s(kW), int64(125))
	a2 = base.I32_wrap_i64(a7) & 7 << 3
	lH = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[375])))
	if a7 != lH {
		goto bZ
	}
	lI = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[376])))
	if uint64(lI) <= uint64(ap) {
		goto b0
	}
bZ:
	*(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[376]))) = ap
b0:
	kX = 0
	*(*int64)(unsafe.Add(a, _consts[377])) = a7
	*(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[375]))) = a7
	*(*int64)(unsafe.Add(a, _consts[378])) = ap
	kY = *(*int32)(unsafe.Add(a, _consts[327]))
	fP = *(*int32)(unsafe.Add(a, _consts[11]))
	fQ = int32(uint32(kY-fP)>>9) + 1
	if fQ == kX {
		goto b1
	}
	kZ = 0
	k0 = *(*int32)(unsafe.Add(a, _consts[12]))
	base.MemoryFill(m, k0+int32(uint32(fP)>>9), kZ, fQ)
b1:
	x = 2
b2:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[368]))))
	if fR == 0 {
		goto b3
	}
	fS = fR
b4:
	fT = fS + -1
	*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[368]))) = uint8(fT)
	k1 = *(*int32)(unsafe.Add(a, uint32(x<<5+33844272+fT&255<<2)))
	b7 = 0
b5:
	an = k1 + b7
	k2 = 0
	k3 = *(*int32)(unsafe.Add(a, _consts[364]))
	*(*uint8)(unsafe.Add(a, uint32(an+k3))) = uint8(k2)
	fU = int32(uint32(an)>>3) & 536870904
	lJ = *(*int64)(unsafe.Add(a, uint32(fU)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(fU)+uint32(_consts[356]))) = int64(1)<<(uint(base.I64_extend_i32_u(an))%64) | lJ
	k4 = *(*int32)(unsafe.Add(a, _consts[355]))
	*(*int32)(unsafe.Add(a, _consts[355])) = k4 + 1
	k5 = *(*int32)(unsafe.Add(a, _consts[371]))
	if uint32(k5) <= uint32(an) {
		goto b6
	}
	*(*int32)(unsafe.Add(a, _consts[371])) = an
b6:
	fV = b7 + 1
	if x != fV {
		b7 = fV
		goto b5
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[368]))))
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
	fY = *(*int32)(unsafe.Add(a, _consts[327]))
	fZ = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(fY) <= uint32(fZ) {
		goto b
	}
	k7 = *(*int32)(unsafe.Add(a, _consts[355]))
	b8 = fY
	b9 = k7
b7:
	f0 = int32(uint32(b8)>>13) + -1
	gA = int64(1) << (uint(base.I64_extend_i32_u(f0)) % 64)
	f1 = int32(uint32(f0)>>3) & 536870904
	gB = *(*int64)(unsafe.Add(a, uint32(f1)+uint32(_consts[356])))
	if gA&gB == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f1)+uint32(_consts[356]))) = gB & (gA ^ -1)
	if b9 != 0 {
		goto b8
	}
	f3 = 0
b9:
	ca = b8 + -8192
	*(*int32)(unsafe.Add(a, _consts[327])) = ca
	if uint32(ca) <= uint32(fZ) {
		goto b
	}
	b8 = ca
	b9 = f3
	goto b7
bG:
	jS = 0
	eL = *(*int32)(unsafe.Add(a, _consts[92]))
	if eL == jS {
		goto bM
	}
	jT = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = eL + -1
	eM = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = (eM + 1) & 15
	eN = eM << 4
	lY = *(*float64)(unsafe.Add(a, uint32(eN)+uint32(_consts[95])))
	jU = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[94])))
	Fn2547(m, lY, jU)
	a = m.M
	goto q
bW:
	kE = 0
	fC = 8
	fD = b + fC
	kF = *(*int32)(unsafe.Add(a, _consts[13]))
	N = kF + c<<(uint(fC)%32)&134217472
	gu = *(*int64)(unsafe.Add(a, uint32(N)+16))
	kG = *(*int32)(unsafe.Add(a, _consts[348]))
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
	kH = *(*int32)(unsafe.Add(a, _consts[364]))
	*(*uint8)(unsafe.Add(a, uint32(kH+c+O))) = uint8(a0)
	kI = *(*int32)(unsafe.Add(a, _consts[364]))
	*(*uint8)(unsafe.Add(a, uint32(kI+c+O+1))) = uint8(a0)
	kJ = *(*int32)(unsafe.Add(a, _consts[364]))
	*(*uint8)(unsafe.Add(a, uint32(kJ+c+O+2))) = uint8(a0)
	kK = *(*int32)(unsafe.Add(a, _consts[364]))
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
	kM = *(*int32)(unsafe.Add(a, _consts[364]))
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
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[368]))))
	if 7 < uint32(b5) {
		goto S
	}
	kN = b5 + 1
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[368]))) = uint8(kN)
	*(*int32)(unsafe.Add(a, uint32(j<<5+b5<<2)+uint32(_consts[369]))) = c
cf:
	goto r
bV:
	kj = *(*int32)(unsafe.Add(a, _consts[348]))
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(kj+bX))))
	if kk&8 != 0 {
		goto r
	}
	kl = 0
	fa = b + 8
	fb = *(*int32)(unsafe.Add(a, _consts[348]))
	i = fb + c*12
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[366]))))
	fc = l << 3
	fd = 1
	if uint32(fd) < uint32(fc) {
		goto cg
	}
	fe = fd
ch:
	km = *(*int32)(unsafe.Add(a, _consts[13]))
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
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[367])))
	if fl == 0 {
		goto s
	}
	fm = fl + -1
	if fm != c {
		goto ck
	}
	fr = fk + 33845488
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
	kp = *(*int32)(unsafe.Add(a, _consts[364]))
	*(*uint8)(unsafe.Add(a, uint32(kp+c+L))) = uint8(aZ)
	kq = *(*int32)(unsafe.Add(a, _consts[364]))
	*(*uint8)(unsafe.Add(a, uint32(kq+c+L+1))) = uint8(aZ)
	kr = *(*int32)(unsafe.Add(a, _consts[364]))
	*(*uint8)(unsafe.Add(a, uint32(kr+c+L+2))) = uint8(aZ)
	ks = *(*int32)(unsafe.Add(a, _consts[364]))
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
	ku = *(*int32)(unsafe.Add(a, _consts[364]))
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
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[368]))))
	if 7 < uint32(b1) {
		goto T
	}
	kv = b1 + 1
	*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[368]))) = uint8(kv)
	*(*int32)(unsafe.Add(a, uint32(l<<5+b1<<2)+uint32(_consts[369]))) = c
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
	kB = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[370]))))
	if uint32(kB) <= uint32(aY) {
		goto h
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if fA&4 != 0 {
		goto h
	}
	fB = aX << 2
	kC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = kC
	kD = fA | 4
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(kD)
	*(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[367]))) = c + 1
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
	kx = *(*int32)(unsafe.Add(a, _consts[364]))
	*(*uint8)(unsafe.Add(a, uint32(kx+v))) = uint8(kw)
	fy = int32(uint32(v)>>3) & 536870904
	ly = *(*int64)(unsafe.Add(a, uint32(fy)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(fy)+uint32(_consts[356]))) = int64(1)<<(uint(base.I64_extend_i32_u(v))%64) | ly
	ky = *(*int32)(unsafe.Add(a, _consts[355]))
	*(*int32)(unsafe.Add(a, _consts[355])) = ky + 1
	kz = *(*int32)(unsafe.Add(a, _consts[371]))
	if uint32(kz) <= uint32(v) {
		goto ct
	}
	*(*int32)(unsafe.Add(a, _consts[371])) = v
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
	kP = *(*int32)(unsafe.Add(a, _consts[364]))
	*(*uint8)(unsafe.Add(a, uint32(kP+w))) = uint8(kO)
	fK = int32(uint32(w)>>3) & 536870904
	lB = *(*int64)(unsafe.Add(a, uint32(fK)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(fK)+uint32(_consts[356]))) = int64(1)<<(uint(base.I64_extend_i32_u(w))%64) | lB
	kQ = *(*int32)(unsafe.Add(a, _consts[355]))
	*(*int32)(unsafe.Add(a, _consts[355])) = kQ + 1
	kR = *(*int32)(unsafe.Add(a, _consts[371]))
	if uint32(kR) <= uint32(w) {
		goto cv
	}
	*(*int32)(unsafe.Add(a, _consts[371])) = w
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
	*(*int32)(unsafe.Add(a, _consts[355])) = f2
	f3 = f2
	goto b9
a3:
	f8 = cc + -1
	*(*int32)(unsafe.Add(a, _consts[355])) = f8
	f9 = f8
	goto a4
}
