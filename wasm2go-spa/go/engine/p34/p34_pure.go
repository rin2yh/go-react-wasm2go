package p34

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p33"
	"math"
	"unsafe"
)

func Fn91(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, bd, be, bf, bg, P, Q, bh, bi, R, bj, bk, t, S, bl, bm int64
	var T, U, bn, bo, V, W, bp, bq, br, X, q, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, Y, bH, bI, Z, aa, bJ int64
	var bK, ab, ac, bL, bM, bN, bO, ad, bP, ae, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int64
	var cc, cd, ce, cf, u, cg, ch, af, ci, cj, ag, ah, ck, cl, cm, cn int64
	var co, cp, v, ai, aj int64
	var cq, a, cr, d, w, cs, x, ct, cu, cv, cw, cx, cy, cz, ak, al int32
	var cA, cB, am, an, ao, ap, aq, cC, ar, as, cD, at, au, av, cE, aw int32
	var ax, p, ay, y, az, aA, aB, cF, cG, cH, r, aC, cI, cJ, cK, cL int32
	var cM, cN, aD, aE, aF, cO, cP, cQ, cR, cS, cT, cU int32
	var z, aG, A, aH, s, aI, g, aJ, aK, aL, B, cV, cW, h, aM, C float64
	var aN, cX, k, aO, D, aP, i, aQ, E, aR, cY, j, aS, F, aT, l float64
	var aU, G, aV, n, aW, H, aX, f, aY, I, aZ, a0, J, a1, a2, cZ float64
	var a3, a4, c0, K, a5, c1, L, a6, c2, o, a7, N, a8, O, a9, ba float64
	var bb, e, c3, bc float64
	c = 0
	cq = m.G0
	a = cq - 752
	m.G0 = a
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
	cr = *(*int32)(unsafe.Add(b, _consts[0]))
	d = cr + l1
	w = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[1]))))
	z = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(b, uint32(a)+736)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = base.I64_extend_i32_u(w) & 255
	if 1 < uint32((w+-1)&255) {
		goto q
	}
	aG = float64(0)
	if base.F64_gt(z, aG)|base.F64_lt(z, aG) != 1 {
		goto g
	}
d:
	aj = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aj
	*(*int64)(unsafe.Add(b, uint32(l0))) = aj
	m.G0 = a + 752
	return
g:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[3]))))
	A = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(b, uint32(a)+736)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = base.I64_extend_i32_u(x) & 255
	if 1 < uint32((x+-1)&255) {
		goto r
	}
	aH = float64(0)
	if base.F64_gt(A, aH)|base.F64_lt(A, aH) == 1 {
		goto k
	}
	goto d
q:
	if w&255 == 0 {
		goto g
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = be
	cs = Fn2487(m, a+528)
	b = m.M
	if cs != 0 {
		goto d
	}
	goto g
k:
	s = base.F64_convert_i32_u(l1)
	cu = 2
	*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[1]))) = uint8(cu)
	*(*int64)(unsafe.Add(b, uint32(d)+uint32(_consts[2]))) = 4607182418800017408
s:
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+688)) = s
	P = int64(*(*uint8)(unsafe.Add(b, uint32(d)+2352)))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = P
	aI = *(*float64)(unsafe.Add(b, uint32(d)+2344))
	*(*float64)(unsafe.Add(b, uint32(a)+672)) = aI
	if P != 7 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(aI) == 0 {
		goto u
	}
t:
	g = float64(0)
l:
	Q = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if 1 < uint64(Q+-1) {
		goto v
	}
	aJ = *(*float64)(unsafe.Add(b, uint32(l3)))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) != 1 {
		goto h
	}
	e = g
b:
	co = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a))) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cp
	Fn2612(m, a+736, a, 4208, 1161728)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = v
	ai = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = v
	c3 = *(*float64)(unsafe.Add(b, uint32(a)+672))
	if base.I32_wrap_i64(v) != 7 {
		g = e
		goto l
	}
	if base.I32_trunc_sat_f64_u(c3) != 0 {
		g = e
		goto l
	}
	bc = float64(0)
	if base.F64_gt(e, bc)|base.F64_lt(e, bc) != 0 {
		goto s
	}
u:
	cU = 2
	*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[1]))) = uint8(cU)
	*(*int64)(unsafe.Add(b, uint32(d)+uint32(_consts[2]))) = 0
	goto d
r:
	if x&255 == 0 {
		goto d
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bg
	ct = Fn2487(m, a+512)
	b = m.M
	if ct == 0 {
		goto d
	}
	goto k
h:
	aL = *(*float64)(unsafe.Add(b, uint32(l2)))
	R = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if R != 1 {
		goto w
	}
	if base.F64_eq(aL, float64(0)) != 0 {
		goto x
	}
w:
	bj = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bk
	Fn2612(m, a+688, a+240, 87720, 1160360)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(b, uint32(a)+688))
	t = *(*int64)(unsafe.Add(b, uint32(a)+696))
	if t != 1 {
		goto m
	}
	if base.F64_ne(B, float64(0)) != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = 1
	S = 0
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = S
	e = g
	goto b
v:
	if Q == 0 {
		goto h
	}
	bh = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bi
	cv = Fn2487(m, a+496)
	b = m.M
	if cv != 0 {
		e = g
		goto b
	}
	goto h
c:
	e = float64(1)
	goto b
x:
	ad = 37
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ad
	*(*float64)(unsafe.Add(b, uint32(a)+688)) = s
	bP = int64(*(*uint8)(unsafe.Add(b, uint32(d)+2592)))
	c0 = *(*float64)(unsafe.Add(b, uint32(d)+2584))
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ad
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = s
	K = *(*float64)(unsafe.Add(b, uint32(d)+2392))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2400)))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = base.I64_extend_i32_u(r)
	*(*float64)(unsafe.Add(b, uint32(a)+736)) = K
	a5 = *(*float64)(unsafe.Add(b, uint32(a)+672))
	ae = *(*int64)(unsafe.Add(b, uint32(a)+680))
	if ae != 1 {
		goto y
	}
	if r != 1 {
		goto e
	}
	if base.F64_ne(a5, K) != 0 {
		goto e
	}
n:
	bU = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bV
z:
	bW = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bZ
	Fn2612(m, a+736, a+448, 90520, 1161584)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = 2
	cK = *(*int32)(unsafe.Add(b, uint32(a)+744))
	c1 = *(*float64)(unsafe.Add(b, uint32(a)+736))
	L = base.F64_convert_i32_u(base.B2i32(cK != 7) | base.B2i32(base.I32_trunc_sat_f64_u(c1) != 0))
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = L
	a6 = float64(0)
	if base.F64_gt(L, a6)|base.F64_lt(L, a6) != 0 {
		goto A
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = b1
	Fn2612(m, a+736, a+432, 90544, 1161656)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = 2
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+744))
	c2 = *(*float64)(unsafe.Add(b, uint32(a)+736))
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = base.F64_convert_i32_u(base.B2i32(b2 != 1) | base.F64_ne(c2, float64(-1)))
A:
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = b8
	Fn410(m, a+656, l1, a+416, a+400, a+384)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+664))
	if b9 == 1 {
		aD = a + 656
		goto B
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cb
	Fn1001(m, a+736, a+368)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aD = a + 736
B:
	o = *(*float64)(unsafe.Add(b, uint32(aD)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto C
	}
	aF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
D:
	if aF&3 == 0 {
		e = g
		goto b
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cf
	Fn71(m, a+736, a+352, a+336)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(b, uint32(a)+736))
	u = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = u
	*(*float64)(unsafe.Add(b, uint32(a)+736)) = O
	if 1 < uint64(u+-1) {
		goto E
	}
	a9 = float64(0)
	if base.F64_gt(O, a9)|base.F64_lt(O, a9) != 1 {
		goto i
	}
	e = g
	goto b
a:
	return
m:
	bl = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bm
	Fn2612(m, a+736, a+224, 90568, 1160432)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = T
	bn = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bo
	Fn2612(m, a+736, a+208, 90592, 1160504)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+688)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = V
	bp = int64(*(*uint8)(unsafe.Add(b, uint32(d)+640)))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bp
	cV = *(*float64)(unsafe.Add(b, uint32(d)+632))
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = cV
	if R == 1 {
		h = aL
		goto F
	}
	bq = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = br
	Fn1001(m, a+736, a+192)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cW = *(*float64)(unsafe.Add(b, uint32(a)+736))
	h = cW
F:
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto G
	}
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
H:
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = base.F64_convert_i32_s(al | 42)
	X = 1
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = X
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = q
	bs = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = X
	bu = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bu
	Fn1682(m, a+576, a+176, a+160, a+144)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+584))
	if bv == 1 {
		am = a + 576
		goto I
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bx
	Fn1001(m, a+736, a+128)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	am = a + 736
I:
	cX = *(*float64)(unsafe.Add(b, uint32(am)))
	k = base.F64_add(base.F64_sub(float64(31), cX), float64(1))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto J
	}
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
K:
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = 1
	i = base.F64_add(base.F64_convert_i32_s(int32(1)<<(uint(ao)%32)), float64(-1))
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = t
	*(*float64)(unsafe.Add(b, uint32(a)+688)) = B
	by = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bz
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto L
	}
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
M:
	if t == 1 {
		j = B
		goto N
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bB
	Fn1001(m, a+736, a+112)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cY = *(*float64)(unsafe.Add(b, uint32(a)+736))
	j = cY
N:
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto O
	}
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
P:
	bC = *(*int64)(unsafe.Add(b, uint32(a)+616))
	if bC == 1 {
		at = a + 608
		goto Q
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bE
	Fn1001(m, a+720, a+96)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	at = a + 720
Q:
	l = *(*float64)(unsafe.Add(b, uint32(at)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto R
	}
	av = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
S:
	bF = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bG
	Fn1001(m, a+704, a+80)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(b, uint32(a)+704))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto T
	}
	ax = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
U:
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = 1
	p = as & aq & (ax | (av ^ -1))
	f = base.F64_convert_i32_s(p)
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = f
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto V
	}
	if p&201326741 != 0 {
		az = p
		goto o
	}
	if p != 0 {
		aA = p
		goto p
	}
	a2 = float64(0)
W:
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = a2
	Y = 1
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = Y
	bH = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bH
X:
	bI = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bI
	Z = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = 2
	cZ = *(*float64)(unsafe.Add(b, uint32(a)+656))
	aB = base.B2i32(Z != 1) | base.F64_ne(cZ, float64(0))
	*(*float64)(unsafe.Add(b, uint32(a)+688)) = base.F64_convert_i32_u(aB)
	if aB != 1 {
		e = g
		goto b
	}
	Fn88(m, a+736, l1)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+744))
	if 1 < uint64(aa+-1) {
		goto Y
	}
	a3 = *(*float64)(unsafe.Add(b, uint32(a)+736))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) != 1 {
		goto j
	}
	goto c
G:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		ak = 0
		goto Z
	}
	aM = float64(4.294967296e+09)
	C = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aM)), h)
	if base.F64_lt(C, float64(0)) != 0 {
		goto aa
	}
	aN = C
ab:
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aN))
Z:
	al = ak
	goto H
aa:
	aN = base.F64_add(C, aM)
	goto ab
J:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		an = 0
		goto ac
	}
	aO = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), aO)), k)
	if base.F64_lt(D, float64(0)) != 0 {
		goto ad
	}
	aP = D
ae:
	an = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aP))
ac:
	ao = an
	goto K
ad:
	aP = base.F64_add(D, aO)
	goto ae
L:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		ap = 0
		goto af
	}
	aQ = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aQ)), i)
	if base.F64_lt(E, float64(0)) != 0 {
		goto ag
	}
	aR = E
ah:
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aR))
af:
	aq = ap
	goto M
ag:
	aR = base.F64_add(E, aQ)
	goto ah
O:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		ar = 0
		goto ai
	}
	aS = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), aS)), j)
	if base.F64_lt(F, float64(0)) != 0 {
		goto aj
	}
	aT = F
ak:
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aT))
ai:
	as = ar
	goto P
aj:
	aT = base.F64_add(F, aS)
	goto ak
R:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		au = 0
		goto al
	}
	aU = float64(4.294967296e+09)
	G = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), aU)), l)
	if base.F64_lt(G, float64(0)) != 0 {
		goto am
	}
	aV = G
an:
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aV))
al:
	av = au
	goto S
am:
	aV = base.F64_add(G, aU)
	goto an
T:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		aw = 0
		goto ao
	}
	aW = float64(4.294967296e+09)
	H = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), aW)), n)
	if base.F64_lt(H, float64(0)) != 0 {
		goto ap
	}
	aX = H
aq:
	aw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aX))
ao:
	ax = aw
	goto U
ap:
	aX = base.F64_add(H, aW)
	goto aq
p:
	a2 = base.F64_convert_i32_s(aA | 2)
	goto W
o:
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+688)) = base.F64_convert_i32_u(az&201326740 | 1)
	goto X
V:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		ay = 0
		goto ar
	}
	aY = float64(4.294967296e+09)
	I = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), aY)), f)
	if base.F64_lt(I, float64(0)) != 0 {
		goto as
	}
	aZ = I
at:
	ay = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aZ))
ar:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		y = 0
		goto au
	}
	a0 = float64(4.294967296e+09)
	J = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), a0)), f)
	if base.F64_lt(J, float64(0)) != 0 {
		goto av
	}
	a1 = J
aw:
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a1))
au:
	if ay&201326741 == 0 {
		aA = y
		goto p
	}
	az = y
	goto o
as:
	aZ = base.F64_add(I, aY)
	goto at
av:
	a1 = base.F64_add(J, a0)
	goto aw
j:
	ab = 2
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ab
	ac = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = ac
	bL = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ab
	Fn79(m, a+704, l1, a+48, a+32, a+16)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto c
Y:
	if aa == 0 {
		goto j
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bK
	cG = Fn2487(m, a+64)
	b = m.M
	if cG != 0 {
		goto c
	}
	goto j
e:
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = 0
	goto z
y:
	aC = base.I32_wrap_i64(ae)
	if aC&-129 != 67 {
		goto ax
	}
	if r&127 == 67 {
		goto ay
	}
ax:
	if aC != r {
		goto e
	}
	if base.I32_trunc_sat_f64_u(a5) == base.I32_trunc_sat_f64_u(K) {
		goto n
	}
	goto e
ay:
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bT
	cI = Fn2594(m, a+480, a+464)
	b = m.M
	if cI == 0 {
		goto e
	}
	goto n
C:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		aE = 0
		goto az
	}
	a7 = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), a7)), o)
	if base.F64_lt(N, float64(0)) != 0 {
		goto aA
	}
	a8 = N
aB:
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a8))
az:
	aF = aE
	goto D
aA:
	a8 = base.F64_add(N, a7)
	goto aB
i:
	Fn88(m, a+736, l1)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+744))
	if 1 < uint64(af+-1) {
		goto aC
	}
	ba = *(*float64)(unsafe.Add(b, uint32(a)+736))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) != 1 {
		goto f
	}
	goto c
E:
	if u == 0 {
		goto i
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ch
	cP = Fn2487(m, a+320)
	b = m.M
	if cP != 0 {
		e = g
		goto b
	}
	goto i
f:
	ag = 2
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ag
	ah = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = ah
	ck = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ag
	Fn79(m, a+704, l1, a+288, a+272, a+256)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto c
aC:
	if af == 0 {
		goto f
	}
	ci = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cj
	cR = Fn2487(m, a+304)
	b = m.M
	if cR != 0 {
		goto c
	}
	goto f
	goto f
}
func Fn165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, ao, ap, aq, ar, s, f, t, u, as, at, au, av, aw, ax, ay int64
	var az, aA, aB, aC, aD, v, aE, aF, aG, aH, aI, aJ, k, aK, aL, aM int64
	var w, aN, x, y, aO, aP, aQ, aR, z, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, A, B, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, bf, bg, bh, bi, bj, bk, C, bl, D, E, bm, bn, bo, bp int64
	var bq, br, bs, bt, bu, bv, F, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, G, bL, bM, H, bN, bO, I, J, l, n int64
	var bP, bQ, bR, bS, bT, bU, bV, bW, K, L, bX, bY, bZ, b0, b1, b2 int64
	var N, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, O, P, ce, cf int64
	var Q, cg, ch, ci, R, S, cj, ck, T, U, cl, cm, V, W, X int64
	var cn, b, co, Y, g, cp, cq, d, Z, o, cr, cs, ct, aa, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, ab, cD, cE, cF, cG, cH, cI, ac, h int32
	var cJ, e, cK, ad, p, cL, cM, ae, cN, cO, cP, cQ, i, cR, j, af int32
	var cS, cT, cU, cV, ag, ah, cW, cX, cY, cZ, c0, c1, c2, c3, q, c4 int32
	var r, c5, c6, c7, c8, c9, da int32
	var db, dc, ai, aj, dd, ak, al, de, df, dg, dh, am, an float64
	c = 0
	cn = m.G0
	b = cn - 1232
	m.G0 = b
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
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ap
	Fn2612(m, b+1216, b+912, 107208, 1325888)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+1224))
	if Y != 33 {
		goto k
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ar
	g = b + 1024
	cp = 0
	cq = m.G0
	d = cq - 48
	m.G0 = d
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	db = *(*float64)(unsafe.Add(a, uint32(b+896)))
	o = Z + base.I32_trunc_sat_f64_u(db)
	cr = *(*int32)(unsafe.Add(a, uint32(o)))
	if cr == cp {
		goto l
	}
	cs = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if cs != 0 {
		goto m
	}
l:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = s
b:
	u = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = u
	as = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = as
	aa = base.I32_wrap_i64(u)
	if aa == 33 {
		goto n
	}
	if aa != 6 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665034322607079424
f:
	m.G0 = d + 48
	av = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aw
	cu = Fn2593(m, b+880, 7560, 8)
	a = m.M
	aj = base.F64_convert_i32_s(cu)
p:
	if base.F64_eq(aj, float64(0)) != 0 {
		goto c
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ay
	Fn2612(m, b+1200, b+864, 106904, 1325960)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	if cw != 1 {
		goto q
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aA
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 1
	dd = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_add(dd, float64(1))
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aD
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = v
	if base.I32_wrap_i64(v) == 0 {
		goto s
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aH
	Fn1531(m, b+1152, b+832, 106904, b+816, 1326032, 1)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aJ
	Fn2612(m, b+1184, b+800, 107224, 1326104)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = k
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aK
	if 1 < uint64(k+-1) {
		goto t
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) != 1 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(l1)
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = ag + l1
	G = int64(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = G
	dh = *(*float64)(unsafe.Add(a, uint32(ah)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = dh
	if G != 6 {
		goto u
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bM
	Fn1507(m, b+944, b+304)
	a = m.M
	H = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(H+-1) {
		goto v
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+944))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto g
	}
h:
	c3 = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	q = Fn2481(m, c3, 72)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	r = ag + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(q)
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b5
	Fn1138(m, b+1008, b+208, b+192, b+176)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = b9
w:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cb
x:
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cd
	Fn2612(m, b+1008, b+160, 107208, 1326680)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cf
	Fn1693(m, b+1008, b+144, b+128)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Q
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cg
	if base.I32_wrap_i64(Q) != 32 {
		goto y
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ci
	R = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	Fn1421(m, b+1008, b+32, b+16, b)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
c:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	m.G0 = b + 1232
	return
a:
	return
k:
	if Y == 6 {
		goto z
	}
	ai = float64(0)
A:
	aj = ai
	goto p
m:
	ct = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = *(*int64)(unsafe.Add(a, uint32(Z+ct)))
	if f == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = t
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = t
		goto b
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
		goto b
	}
	if f&4398046511104 != 0 {
		Fn2482(m, d+32, f)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto b
o:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665051914793123840
	goto f
n:
	at = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = at
	au = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = au
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	dc = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dc))
	goto f
z:
	ai = float64(1)
	goto A
q:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aC
	Fn989(m, b+1008, b+848)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto r
B:
	Fn2501(m, 42, 67560)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2501(m, 42, 67560)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = w
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aN
	if base.I32_wrap_i64(w) == 0 {
		goto B
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = x
	y = 4682083899663187968
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = y
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = x
	Fn1524(m, b+1120, b+768, b+752, 1277624172, 1326176)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aR
	Fn171(m, b+1104, b+736)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	ab = base.I32_wrap_i64(z)
	switch ab + -58 {
	case 0, 9:
		goto C
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto i
	default:
	}
	if ab != 195 {
		goto i
	}
C:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aV
	Fn1538(m, b+1088, b+720, b+704)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
j:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+1096))
	if cF != 58 {
		goto D
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = A
	B = 4682083899663187968
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = B
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = A
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a4
	Fn1530(m, b+1072, b+624, b+608, 1277624172, b+592, 1)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
E:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ba
	cI = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if cI != 58 {
		goto F
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bc
	ac = b + 1008
	h = b + 576
	cJ = m.G0
	e = cJ - 32
	m.G0 = e
	cK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cK != 58 {
		p = h
		goto G
	}
	bd = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bg
	ad = e + 16
	Fn2591(m, ad, e)
	a = m.M
	p = ad
G:
	bh = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = bi
	m.G0 = e + 32
F:
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bk
	Fn2612(m, b+1008, b+560, 106936, 1326320)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = C
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bl
	if base.I32_wrap_i64(C) != 72 {
		goto H
	}
	cM = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	dg = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	cN = *(*int32)(unsafe.Add(a, uint32(ae+base.I32_trunc_sat_f64_u(dg))+12))
	if cN == cM {
		goto I
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	Fn2612(m, b+1056, b+480, 68512, 1326392)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = br
	Fn1682(m, b+1008, b+464, b+448, b+432)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bt
J:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bC
	goto e
t:
	if k == 0 {
		goto d
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aM
	cA = Fn2487(m, b+784)
	a = m.M
	if cA != 0 {
		goto e
	}
	goto d
i:
	if z != 1 {
		goto K
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if aW == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
		de = *(*float64)(unsafe.Add(a, uint32(b)+1120))
		df = *(*float64)(unsafe.Add(a, uint32(b)+1104))
		*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_add(de, df)
		goto j
	}
K:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a0
	Fn1501(m, b+1088, b+688, b+672)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto j
D:
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a8
	Fn1531(m, b+1072, b+656, 106920, b+640, 1326248, 1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto E
H:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bE
	Fn2612(m, b+1040, b+544, 68512, 1478528)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bK
	Fn1682(m, b+1104, b+528, b+512, b+496)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto e
I:
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	i = Fn2481(m, cQ, 72)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	j = ae + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + 16
	af = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bv
	Fn2575(m, i, af, b+416)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(i)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = F
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = by
	Fn1136(m, b+1008, b+400, b+384)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bA
	goto J
u:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bW
	Fn2612(m, b+1008, b+368, 69336, 1478600)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b0
	Fn1682(m, b+1008, b+352, b+336, b+320)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b2
	goto x
g:
	I = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	Fn2612(m, b+1008, b+272, 69336, 1326608)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = l
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bS
	Fn1682(m, b+1008, b+256, b+240, b+224)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bU
	goto w
v:
	if H == 0 {
		goto h
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bO
	cW = Fn2487(m, b+288)
	a = m.M
	if cW == 0 {
		goto h
	}
	goto g
y:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ck
	Fn2612(m, b+1008, b+112, 31232, 1478672)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cm
	V = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	Fn1689(m, b+1008, b+96, b+80, b+64, b+48)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn219(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, aQ, b, O, P, Q, R, S, aR, i, s, t, T, aS, U, V int32
	var aT, aU, W, D, E, p, X, aV, aW, Y, aX, Z, aY, aa, ab, c int32
	var d, e, ac, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, ad, bd, ae, af, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, ag, bq, ah, ai, br, bs, bt, u, j, k, l, aj, bu, v, w int32
	var x, n, y, z, bv, bw, ak, al, bx, by, am, an, F, ao, ap, bz int32
	var G, bA, bB, bC, bD int32
	var aq, H, A, f, ar, as, at, au, bE, bF, bG, I, bH, bI, J, o float64
	var B, q, bJ, bK, av, bL, bM float64
	var g, h, bN, bO, bP, bQ, bR, bS, bT, bU, C, aw, ax, bV, bW, bX int64
	var bY, bZ, K, b0, b1, ay, az, b2, b3, b4, b5, L, b6, b7, b8, aA int64
	var aB, b9, ca, cb, cc, aC, aD, aE, aF, aG, cd, ce, cf, cg, ch, aH int64
	var ci, cj, aI, aJ, ck, cl, aK, cm, cn, co, cp, cq, N, cr, cs, ct int64
	var aL, aM, cu, cv, cw, cx, cy, cz, aN, aO, cA, cB, aP, cC, cD, cE int64
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN int64
	_, _, _, _, _ = aS, aU, aV, a1, a3
	r = 0
	aQ = m.G0
	b = aQ - 1008
	m.G0 = b
	O = -1
	P = r
	Q = r
	R = r
	aq = float64(0)
	S = r
q:
	if O == 1 {
		c = P
		d = Q
		e = R
		f = aq
		ac = S
		goto f
	}
	g = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	i = aR + l1
	s = i + 496
	t = i + 488
	H = *(*float64)(unsafe.Add(a, uint32(i)+488))
	A = base.F64_convert_i32_u(l1)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i)+496)))
	if T != 0 {
		u = T
		j = i
		k = s
		l = t
		J = H
		o = A
		goto g
	}
	if base.I32_trunc_sat_f64_u(H) == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+904)) = H
	v = i
	w = s
	x = t
	B = A
b:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cz
	n = v
	y = w
	z = x
	q = B
s:
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aN
	aO = 4680987136814481408
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+988)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+996)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+1000)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aO
	cA = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cB
	Fn1168(m, b+552, b+160, b+144)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aP
	cC = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+856)) = q
	if aP != 1 {
		goto h
	}
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cD != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = 1
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+872))
	bK = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+840)) = base.F64_add(bJ, bK)
	ak = 1
t:
	av = *(*float64)(unsafe.Add(a, uint32(n)+504))
	*(*float64)(unsafe.Add(a, uint32(b)+824)) = av
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n)+512)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = base.I64_extend_i32_u(al) & 255
	if ak == 0 {
		goto i
	}
	if al&255 != 1 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	bL = *(*float64)(unsafe.Add(a, uint32(b)+840))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(av, bL)
u:
	m.G0 = b + 1008
	return
a:
	by = int32(m.ExcTag)
	cN = int64(m.ExcVals[0])
	m.ExcPending = 0
	if by == 0 {
		goto v
	}
	m.ExcPending = 1
w:
	return
g:
	*(*float64)(unsafe.Add(a, uint32(b)+904)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = base.I64_extend_i32_u(u) & 255
	aj = u & 255
	if uint32(aj) < 6 {
		v = j
		w = k
		x = l
		B = o
		goto b
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(J) == 0)&base.B2i32(aj == 7) != 0 {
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
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aL
	aM = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+988)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+996)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1000)) = o
	cu = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aL
	Fn1127(m, b+584, b+192, b+176)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cx
	n = j
	y = k
	z = l
	q = o
	goto s
f:
	if ac != 0 {
		goto x
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+988)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+996)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1000)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	Fn984(m, b+808, b+64, b+48, b+32, b+16)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+988)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+996)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1000)) = f
	bN = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b))) = bO
	Fn2499(m, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aS = 0
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	V = U + 1
	*(*int32)(unsafe.Add(a, _consts[8])) = V
	aT = *(*int32)(unsafe.Add(a, _consts[9]))
	if U < aT {
		Z = V
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+988)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+996)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1000)) = A
	aU = 0
	W = *(*int32)(unsafe.Add(a, _consts[8]))
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	if W <= D {
		X = D
		goto y
	}
	E = D
z:
	if E != 0 {
		goto A
	}
	p = 8
B:
	if p < W {
		E = p
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = p
	X = p
y:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[10]))
	Y = Fn906(m, aW, X*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[10])) = Y
	if Y != 0 {
		goto C
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aY = *(*int32)(unsafe.Add(a, _consts[10]))
	aa = aY + Z*164 + -164
	ab = b + 532
	if ab == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	c = i
	d = s
	e = t
	f = A
	ac = 0
	goto f
C:
	aX = *(*int32)(unsafe.Add(a, _consts[8]))
	Z = aX
	goto j
A:
	p = E << 1
	goto B
D:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, _consts[8])) = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(b)+988)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+996)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1000)) = f
	bP = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bP
	a3 = 8
	bQ = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bQ
	bR = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bR
	bS = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bS
	Fn2612(m, b+904, b+512, 90864, 1146032)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+988)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+996)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1000)) = f
	bT = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bU
	Fn1703(m, b+888, b+496)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = C
	aw = 4680981639256342528
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = C
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+988)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+996)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1000)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = C
	Fn1163(m, b+872, b+480, b+464)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+988)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+996)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1000)) = f
	bV = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bY
	Fn1704(m, b+920, b+448, b+432)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+904)) = f
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bZ
	K = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = K
	if 1 < uint64(K+-1) {
		goto E
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+920))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) == 1 {
		goto k
	}
c:
	L = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = L
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b6
	if 1 < uint64(L+-1) {
		goto F
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+888))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) != 1 {
		goto d
	}
G:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+880))
	bE = *(*float64)(unsafe.Add(a, uint32(b)+872))
	*(*float64)(unsafe.Add(a, uint32(e))) = bE
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aB)
	if uint32(base.I32_wrap_i64(aB)) < 3 {
		goto e
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+988)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+996)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1000)) = f
	bc = 0
	ad = *(*int32)(unsafe.Add(a, _consts[13]))
	if ad == bc {
		goto e
	}
	if uint32(l1) < uint32(ad) {
		goto I
	}
	bd = *(*int32)(unsafe.Add(a, _consts[14]))
	ae = int32(uint32(l1) >> 5)
	af = bd + ae&134217472 + ae&224
	b9 = *(*int64)(unsafe.Add(a, uint32(af)))
	ca = *(*int64)(unsafe.Add(a, uint32(af)+16))
	if b9&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ca^-1) == 0 {
		goto e
	}
I:
	be = *(*int32)(unsafe.Add(a, _consts[15]))
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(be+int32(uint32(l1)>>9)))) = uint8(bf)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+988)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+996)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1000)) = f
	cb = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cc
	Fn2612(m, b+664, b+352, 90864, 1146104)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aD
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aE
	aF = 4680982738767970304
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+988)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+996)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1000)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aE
	Fn1696(m, b+648, b+336, b+320)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = -4616189618054758400
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aG
	cd = *(*int64)(unsafe.Add(a, uint32(b)+656))
	if cd != aG {
		goto J
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+648))
	if base.F64_gt(bF, float64(-1)) != 0 {
		goto l
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+988)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+996)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1000)) = f
	ci = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cj
	Fn2612(m, b+856, b+272, 90864, 1146176)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aI
	aJ = 4680985487547039744
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+988)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+996)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1000)) = f
	ck = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aI
	Fn1696(m, b+616, b+256, b+240)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = -4616189618054758400
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aK
	cm = *(*int64)(unsafe.Add(a, uint32(b)+624))
	if cm != aK {
		goto L
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+616))
	if base.F64_gt(bG, float64(-1)) == 0 {
		goto m
	}
	I = float64(90944)
n:
	N = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+512)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(b)+840)) = I
	cr = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cr
	bH = *(*float64)(unsafe.Add(a, uint32(b)+872))
	*(*float64)(unsafe.Add(a, uint32(c)+504)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = N
M:
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+988)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+996)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1000)) = f
	bp = 0
	ag = *(*int32)(unsafe.Add(a, _consts[13]))
	if ag == bp {
		goto o
	}
	if uint32(l1) < uint32(ag) {
		goto N
	}
	bq = *(*int32)(unsafe.Add(a, _consts[14]))
	ah = int32(uint32(l1) >> 5)
	ai = bq + ah&134217472 + ah&224
	cs = *(*int64)(unsafe.Add(a, uint32(ai)))
	ct = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	if cs&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ct^-1) == 0 {
		goto o
	}
N:
	br = *(*int32)(unsafe.Add(a, _consts[15]))
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(br+int32(uint32(l1)>>9)))) = uint8(bs)
o:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bI = *(*float64)(unsafe.Add(a, uint32(e)))
	u = bt
	j = c
	k = d
	l = e
	J = bI
	o = f
	goto g
k:
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ay
	az = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+988)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+996)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1000)) = f
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ay
	Fn1683(m, b+696, b+400, b+384)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b5
	goto c
E:
	if K == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+988)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+996)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1000)) = f
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b1
	a8 = Fn2487(m, b+416)
	a = m.M
	if a8 == 0 {
		goto c
	}
	goto k
d:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aA
	*(*int64)(unsafe.Add(a, uint32(e))) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = 195
	bb = 195
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bb)
	goto H
F:
	if L == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+988)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+996)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1000)) = f
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b8
	ba = Fn2487(m, b+368)
	a = m.M
	if ba != 0 {
		goto G
	}
	goto d
l:
	bk = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+512)) = uint8(bk)
	aH = 4680983838279598080
	*(*int64)(unsafe.Add(a, uint32(c)+504)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aH
	goto M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+988)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+996)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1000)) = f
	ce = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ch
	bi = Fn2606(m, b+304, b+288)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != -1 {
		goto K
	}
	goto l
m:
	I = float64(0)
	goto n
L:
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+988)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+996)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1000)) = f
	cn = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cq
	bn = Fn2606(m, b+224, b+208)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != -1 {
		goto m
	}
	I = float64(90944)
	goto n
h:
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+988)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+996)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+1000)) = q
	cE = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cH
	Fn1501(m, b+840, b+128, b+112)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+848))
	ak = base.B2i32(cI == 1)
	goto t
i:
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+988)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+996)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+1000)) = q
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cM
	Fn1501(m, l0, b+96, b+80)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto u
v:
	am = int32(cN)
	m.G0 = b
	an = *(*int32)(unsafe.Add(a, uint32(am+4)))
	F = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = b + 532
	ap = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ap == 0 {
		goto p
	}
	if ao == 0 {
		goto p
	}
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	if bz == ao {
		goto O
	}
	G = 0
P:
	if G != 0 {
		bM = *(*float64)(unsafe.Add(a, uint32(b)+1000))
		bA = *(*int32)(unsafe.Add(a, uint32(b)+996))
		bB = *(*int32)(unsafe.Add(a, uint32(b)+992))
		bC = *(*int32)(unsafe.Add(a, uint32(b)+988))
		O = G
		P = bA
		Q = bC
		R = bB
		aq = bM
		S = an
		goto q
	}
	Fn20(m, F, an)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	G = ap
	goto P
}
func Fn489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, bq, br, bs, bt, W, bu, bv, X, bw, bx, by, bz, bA, bB, bC int64
	var Y, bD, bE, bF, bG, bH, bI, bJ, Z, aa, ab, bK, bL, bM, bN, bO int64
	var bP, bQ, bR, bS, bT, bU, bV, bW, ac, bX, bY, ad, ae, bZ, b0, b1 int64
	var b2, H, b3, b4, af, ag, b5, b6, b7, b8, ah, b9, ai, g, aj, ak int64
	var al, am, ca, cb, cc, cd, ce, cf, cg, ch, an, ao, ap, aq, ci, I int64
	var ar, as, at, au, cj, J, av, aw, ck, cl, cm, cn, co, cp, cq, cr int64
	var cs, ax, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, ay, cD, cE, cF int64
	var cG, cH, az, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, aA, cR, cS, cT int64
	var cU, cV, cW, cX, cY, cZ, aB int64
	var c0, b, e, f, K, c1, L, c2, c3, c4, c5, c6, p, c7, q, aC int32
	var c8, c9, da, db, aD, aE, N, r, dc, dd, de, df, h, dg, aF, s int32
	var aG, dh, di, dj, aH, dk, aI, aJ, dl, dm, dn, aK, do, aL, aM, dp int32
	var dq, dr, ds, dt, du, dv, l, O, dw, d, aN, dx, aO, P, dy, dz int32
	var dA, dB, dC, dD, dE, aP, dF, aQ, aR, Q, t, dG, dH, dI, dJ, u int32
	var dK, dL, v, aS, aT, aU, dM, dN, dO, dP, dQ, dR, dS, dT, aV, dU int32
	var aW, aX, R, w, dV, dW, dX, dY, x, dZ, d0, y, aY, aZ, a0, i int32
	var d1, a1, d2, d3, d4, d5, a2, d6, a3, a4, S, z, d7, d8, d9, ea int32
	var A, eb, ec, B, a5, a6, a7, j, ed, a8, ee, ef, eg, eh, C, ei int32
	var D, a9, ej, ek, el, ba, em, bb, bc, T, E, en, eo, ep, eq, F int32
	var er, es, G, bd, be, bf, k, et, bg, eu, ev, ew, ex, ey int32
	var U, bh, bi, V, bj, bk, ez, eA, bl, eB, eC, bm, bn, eD, eE, eF float64
	var bo, bp, n, o, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR float64
	c = 0
	c0 = m.G0
	b = c0 - 1040
	m.G0 = b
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + l1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1008)))
	U = *(*float64)(unsafe.Add(a, uint32(f)+1000))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = base.I64_extend_i32_u(K) & 255
	if 1 < uint32((K+-1)&255) {
		goto r
	}
	bh = float64(0)
	if base.F64_gt(U, bh)|base.F64_lt(U, bh) == 1 {
		goto h
	}
i:
	eB = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(f)+1000)) = eB
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+1008)) = uint8(ac)
	if uint32(base.I32_wrap_i64(ac)) < 3 {
		goto b
	}
	dn = 0
	aK = *(*int32)(unsafe.Add(a, _consts[13]))
	if aK == dn {
		goto b
	}
	if uint32(l1) < uint32(aK) {
		goto s
	}
	do = *(*int32)(unsafe.Add(a, _consts[14]))
	aL = int32(uint32(l1) >> 5)
	aM = do + aL&134217472 + aL&224
	bX = *(*int64)(unsafe.Add(a, uint32(aM)))
	bY = *(*int64)(unsafe.Add(a, uint32(aM)+16))
	if bX&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bY^-1) == 0 {
		goto b
	}
s:
	dp = *(*int32)(unsafe.Add(a, _consts[15]))
	dq = 1
	*(*uint8)(unsafe.Add(a, uint32(dp+int32(uint32(l1)>>9)))) = uint8(dq)
b:
	ad = 4681272460081889280
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ae
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ae
	Fn752(m, b+1024, l1, b+472, b+456)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(l3))) = b2
	H = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if H != 72 {
		goto t
	}
	eC = *(*float64)(unsafe.Add(a, uint32(l3)))
	ds = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(eC))))
	bn = base.F64_convert_i32_u(ds)
u:
	if base.F64_gt(bn, float64(0)) != 0 {
		goto j
	}
c:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	m.G0 = b + 1040
	return
h:
	bi = base.F64_convert_i32_u(l1)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1024)))
	V = *(*float64)(unsafe.Add(a, uint32(f)+1016))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = base.I64_extend_i32_u(L) & 255
	if 1 < uint32((L+-1)&255) {
		goto v
	}
	bj = float64(0)
	if base.F64_gt(V, bj)|base.F64_lt(V, bj) == 1 {
		goto k
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = bi
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<1)+uint32(_consts[17]))))
	N = aD * 12
	r = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[18])))
	dc = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[19])))
	if uint32(dc) <= uint32(r) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[18]))) = r + aE
	dd = *(*int32)(unsafe.Add(a, _consts[20]))
	de = 72
	*(*uint8)(unsafe.Add(a, uint32(dd+int32(uint32(r)>>4)))) = uint8(de)
	h = r
x:
	dg = 0
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	s = aF + h
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = dg
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 4
	aG = h + 16
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	base.MemoryFill(m, aF+aG, int32(0), int32(32))
	bR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bS
	Fn2575(m, h, 0, b+488)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+h))) = 1
	bl = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = bl
	*(*float64)(unsafe.Add(a, uint32(f)+1016)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 72
	di = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+1024)) = uint8(di)
	dj = 0
	aH = *(*int32)(unsafe.Add(a, _consts[13]))
	if aH == dj {
		goto m
	}
	if uint32(l1) < uint32(aH) {
		goto y
	}
	dk = *(*int32)(unsafe.Add(a, _consts[14]))
	aI = int32(uint32(l1) >> 5)
	aJ = dk + aI&134217472 + aI&224
	bT = *(*int64)(unsafe.Add(a, uint32(aJ)))
	bU = *(*int64)(unsafe.Add(a, uint32(aJ)+16))
	if bT&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bU^-1) == 0 {
		goto m
	}
y:
	dl = *(*int32)(unsafe.Add(a, _consts[15]))
	dm = 1
	*(*uint8)(unsafe.Add(a, uint32(dl+int32(uint32(l1)>>9)))) = uint8(dm)
m:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bW
	goto b
r:
	if K&255 == 0 {
		goto i
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = br
	c1 = Fn2487(m, b+696)
	a = m.M
	if c1 == 0 {
		goto i
	}
	goto h
k:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = bi
	W = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1024)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = W
	bk = *(*float64)(unsafe.Add(a, uint32(f)+1016))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = bk
	if W != 72 {
		goto z
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(bk))+12))
	if c3 == 0 {
		goto A
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bv
	Fn2612(m, b+1024, b+600, 68512, 1170152)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	ez = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ez
	X = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = X
	bw = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bA
	Fn1682(m, b+928, b+584, b+568, b+552)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
B:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bJ
C:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bQ
	goto b
v:
	if L&255 == 0 {
		goto l
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bt
	c2 = Fn2487(m, b+680)
	a = m.M
	if c2 == 0 {
		goto l
	}
	goto k
z:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = Z
	Fn2612(m, b+1024, b+664, 68512, 1470104)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	eA = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = eA
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ab
	bK = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bO
	Fn1682(m, b+944, b+648, b+632, b+616)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto C
A:
	c6 = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	p = Fn2481(m, c6, 72)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	q = e + p
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = p + 16
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	bB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bC
	Fn2575(m, p, aC, b+536)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(p)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Y
	bD = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bF
	Fn1136(m, b+1024, b+520, b+504)
	a = m.M
	c9 = m.ExcPending
	if c9 == 0 {
		bG = *(*int64)(unsafe.Add(a, uint32(b)+1032))
		*(*int64)(unsafe.Add(a, uint32(b)+936)) = bG
		bH = *(*int64)(unsafe.Add(a, uint32(b)+1024))
		*(*int64)(unsafe.Add(a, uint32(b)+928)) = bH
		goto B
	}
a:
	return
w:
	df = Fn2503(m, aE, 72)
	a = m.M
	h = df
	goto x
e:
	Fn2501(m, 42, 68104)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eD = *(*float64)(unsafe.Add(a, uint32(f)+1368))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = eD
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1376)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b9
	l = b + 816
	O = b + 392
	dw = m.G0
	d = dw - 48
	m.G0 = d
	aN = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if aN == 6 {
		goto D
	}
	if aN != 33 {
		goto E
	}
	dx = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	eE = *(*float64)(unsafe.Add(a, uint32(O)))
	P = aO + base.I32_trunc_sat_f64_u(eE)
	dy = *(*int32)(unsafe.Add(a, uint32(P)))
	if dy == dx {
		goto F
	}
	dz = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if dz != 0 {
		goto G
	}
F:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ai
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ai
d:
	ak = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = al
	*(*int64)(unsafe.Add(a, uint32(d))) = al
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ak
	Fn1221(m, l, d)
	a = m.M
n:
	m.G0 = d + 48
	am = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(am+-1) {
		goto H
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+816))
	bp = float64(0)
	if base.F64_gt(bo, bp)|base.F64_lt(bo, bp) == 1 {
		goto o
	}
	goto e
I:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b8
	du = Fn2606(m, b+424, b+408)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du != -1 {
		goto c
	}
	goto j
t:
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b4
	Fn1690(m, b+1024, b+440)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	af = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = bm
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ag
	if af != ag {
		goto I
	}
	bn = bm
	goto u
D:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	dB = *(*int32)(unsafe.Add(a, _consts[0]))
	eF = *(*float64)(unsafe.Add(a, uint32(O)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB+base.I32_trunc_sat_f64_u(eF))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+uint32(_consts[21]))))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(int32(uint32(dD)>>4) & 1)
	goto n
E:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	goto n
G:
	dA = *(*int32)(unsafe.Add(a, uint32(P)+4))
	g = *(*int64)(unsafe.Add(a, uint32(aO+dA)))
	if g == 0 {
		aj = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = aj
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aj
		goto d
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
		goto d
	}
	if g&4398046511104 != 0 {
		Fn2482(m, d+32, g)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
o:
	aP = b + 976
	dF = 4
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<1)+uint32(_consts[17]))))
	Q = aQ * 12
	t = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[18])))
	dG = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[19])))
	if uint32(dG) <= uint32(t) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[18]))) = t + aR
	dH = *(*int32)(unsafe.Add(a, _consts[20]))
	dI = 7
	*(*uint8)(unsafe.Add(a, uint32(dH+int32(uint32(t)>>4)))) = uint8(dI)
	u = t
K:
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aP))) = base.F64_convert_i32_u(u)
	dK = 0
	dL = *(*int32)(unsafe.Add(a, _consts[0]))
	v = dL + u
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(dF)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(dK)
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = 65536
	aS = u + 16
	aT = 2147483647
	if uint32(aS) < uint32(aT) {
		goto L
	}
	aU = aT
M:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aU
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cd
	Fn2612(m, b+960, b+360, 328, 1170224)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ch
	Fn1148(m, b+1024, b+344, b+328)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = -2190227162529792
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = -536561674265272
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = -536561674259576
	n = *(*float64)(unsafe.Add(a, uint32(l4)))
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ao = an + -1
	if 3 < uint64(ao) {
		goto f
	}
	switch base.I32_wrap_i64(ao) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto N
	}
	ap = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ap) {
		goto O
	}
	aq = ap
P:
	I = aq
p:
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = I
	o = *(*float64)(unsafe.Add(a, uint32(l5)))
	ar = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	as = ar + -1
	if 3 < uint64(as) {
		goto g
	}
	switch base.I32_wrap_i64(as) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto Q
	}
	at = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(at) {
		goto R
	}
	au = at
S:
	J = au
q:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = J
	av = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aw
	ck = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aw
	Fn1718(m, l4, b+312, b+296, b+280, 5, b+776)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dR != 72 {
		goto T
	}
	eG = *(*float64)(unsafe.Add(a, uint32(l2)))
	dS = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(eG))+12))
	if dS == 0 {
		goto U
	}
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cn
	Fn2612(m, b+1024, b+168, 68512, 1170296)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = co
	eH = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = eH
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cq
	eI = *(*float64)(unsafe.Add(a, uint32(l4)))
	cr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aV = b + 880
	dU = 2
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<1)+uint32(_consts[17]))))
	R = aW * 12
	w = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[18])))
	dV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[19])))
	if uint32(dV) <= uint32(w) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[18]))) = w + aX
	dW = *(*int32)(unsafe.Add(a, _consts[20]))
	dX = 7
	*(*uint8)(unsafe.Add(a, uint32(dW+int32(uint32(w)>>4)))) = uint8(dX)
	x = w
W:
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aV))) = base.F64_convert_i32_u(x)
	dZ = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[0]))
	y = d0 + x
	*(*uint16)(unsafe.Add(a, uint32(y)+2)) = uint16(dU)
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(dZ)
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = 65536
	aY = x + 16
	aZ = 2147483647
	if uint32(aY) < uint32(aZ) {
		goto X
	}
	a0 = aZ
Y:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = a0
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+880))
	i = e + base.I32_trunc_sat_f64_u(eJ)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(cr)
	cs = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(cs)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = eI
	eK = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = eK
	d1 = 2
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(d1)
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	if a1 != 0 {
		goto Z
	}
	d2 = Fn2581(m, 95128)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+760)) = base.F64_convert_i32_u(d2)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	ct = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cv
	Fn1456(m, b+1024, b+152, 1060928, b+136)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
aa:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	cA = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cy
	Fn1682(m, b+1024, b+120, b+104, b+88)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto c
H:
	if am == 0 {
		goto e
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cb
	dE = Fn2487(m, b+376)
	a = m.M
	if dE == 0 {
		goto e
	}
	goto o
J:
	dJ = Fn2503(m, aR, 7)
	a = m.M
	u = dJ
	goto K
L:
	aU = aS
	goto M
f:
	I = an<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto p
N:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ab
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto f
	}
ab:
	ci = Fn2603(m, n)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	I = ci
	goto p
O:
	aq = 9221120237041090560
	goto P
g:
	J = ar<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto q
Q:
	if base.F64_ge(o, float64(0)) == 0 {
		goto ac
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto g
	}
ac:
	cj = Fn2603(m, o)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	J = cj
	goto q
R:
	au = 9221120237041090560
	goto S
T:
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cM
	Fn2612(m, b+1024, b+264, 68512, 1470176)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cN
	eO = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = eO
	cO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cP
	eP = *(*float64)(unsafe.Add(a, uint32(l3)))
	ba = b + 864
	em = 2
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[17]))))
	T = bb * 12
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[18])))
	en = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[19])))
	if uint32(en) <= uint32(E) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[18]))) = E + bc
	eo = *(*int32)(unsafe.Add(a, _consts[20]))
	ep = 7
	*(*uint8)(unsafe.Add(a, uint32(eo+int32(uint32(E)>>4)))) = uint8(ep)
	F = E
ae:
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ba))) = base.F64_convert_i32_u(F)
	er = 0
	es = *(*int32)(unsafe.Add(a, _consts[0]))
	G = es + F
	*(*uint16)(unsafe.Add(a, uint32(G)+2)) = uint16(em)
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(er)
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = 65536
	bd = F + 16
	be = 2147483647
	if uint32(bd) < uint32(be) {
		goto af
	}
	bf = be
ag:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bf
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+864))
	k = e + base.I32_trunc_sat_f64_u(eQ)
	eR = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = eR
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(cQ)
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = eP
	et = 2
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(et)
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	if bg != 0 {
		goto ah
	}
	eu = Fn2581(m, 112056)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+712)) = base.F64_convert_i32_u(eu)
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aA
	cR = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cT
	Fn1456(m, b+1024, b+248, 1170368, b+232)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
ai:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	cY = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cW
	Fn1682(m, b+1024, b+216, b+200, b+184)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	goto c
U:
	eL = *(*float64)(unsafe.Add(a, uint32(l4)))
	eM = *(*float64)(unsafe.Add(a, uint32(l3)))
	cC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a2 = b + 912
	d6 = 2
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<1)+uint32(_consts[17]))))
	S = a3 * 12
	z = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[18])))
	d7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[19])))
	if uint32(d7) <= uint32(z) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[18]))) = z + a4
	d8 = *(*int32)(unsafe.Add(a, _consts[20]))
	d9 = 7
	*(*uint8)(unsafe.Add(a, uint32(d8+int32(uint32(z)>>4)))) = uint8(d9)
	A = z
ak:
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(a2))) = base.F64_convert_i32_u(A)
	eb = 0
	ec = *(*int32)(unsafe.Add(a, _consts[0]))
	B = ec + A
	*(*uint16)(unsafe.Add(a, uint32(B)+2)) = uint16(d6)
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(eb)
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = 65536
	a5 = A + 16
	a6 = 2147483647
	if uint32(a5) < uint32(a6) {
		goto al
	}
	a7 = a6
am:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = a7
	eN = *(*float64)(unsafe.Add(a, uint32(b)+912))
	j = e + base.I32_trunc_sat_f64_u(eN)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(cC)
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = eM
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = eL
	ed = 2
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ed)
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	if a8 != 0 {
		goto an
	}
	ee = Fn2581(m, 95160)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+744)) = base.F64_convert_i32_u(ee)
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	cD = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cF
	Fn1456(m, b+1024, b+72, 1061000, b+56)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
ao:
	eh = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	C = Fn2481(m, eh, 72)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	D = e + C
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = C + 16
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = a9
	cG = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cH
	Fn2575(m, C, a9, b+40)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	az = 72
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = base.F64_convert_i32_u(C)
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	cK = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cI
	Fn1136(m, b+1024, b+24, b+8)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto c
V:
	dY = Fn2503(m, aX, 7)
	a = m.M
	x = dY
	goto W
X:
	a0 = aY
	goto Y
Z:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(a1)
	goto aa
aj:
	ea = Fn2503(m, a4, 7)
	a = m.M
	A = ea
	goto ak
al:
	a7 = a5
	goto am
an:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(a8)
	goto ao
ad:
	eq = Fn2503(m, bc, 7)
	a = m.M
	F = eq
	goto ae
af:
	bf = bd
	goto ag
ah:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(bg)
	goto ai
}
func Fn505(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, Q, R, bi, bj, bk int64
	var bl, o, bm, bn, bo, bp, bq, p, q, br, bs, bt, bu, bv, bw, bx int64
	var by, bz, bA, bB, bC, bD, bE, bF, S, bG, bH, bI, bJ, bK, bL, bM int64
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, T, r int64
	var b1, b2, s, t, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int64
	var cf, cg, ch, U, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int64
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, u, V, v, W, X, cE int64
	var cF, cG, cH, cI, Y, cJ, cK, cL, Z, cM, cN, cO int64
	var cP, a, cQ, cR, aa, cS, cT, cU, ab, ac, cV, n, cW, cX, ad, w int32
	var x, cY, cZ, c0, ae, af, c1, ag, ah, ai, c2, c3, aj, ak, al, am int32
	var c4, c5, c6, an, ao, ap, y, c7, c8, z, c9, da, aq, A, B, db int32
	var dc, dd, ar, as, de, at, au, av, df, dg, aw, ax, ay, az, dh, di int32
	var dj, aA, aB, aC, C, dk, dl, D, dm, aD, E, F, dn, do, dp, aE int32
	var aF, aG, dq, dr, ds int32
	var dt, aH, aI, aJ, aK, aL, aM, aN, du, d, aO, G, aP, f, aQ, H float64
	var aR, g, aS, I, aT, h, aU, J, aV, dv, aW, aX, dw, e, aY, K float64
	var aZ, i, a0, L, a1, j, a2, N, a3, k, a4, O, a5, dx, l, a6 float64
	var P, a7 float64
	c = 0
	cP = m.G0
	a = cP - 848
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c
	a8 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = a9
	Fn2612(m, a+704, a+624, 87824, 1371752)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(b, uint32(a)+712))
	if cR == 7 {
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = 4607182418800017408
j:
	ba = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bb
	Fn2612(m, a+816, a+608, 87824, 1371824)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bd
	Fn2612(m, a+800, a+592, 87840, 1371896)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bh
	Fn2612(m, a+768, a+576, 87840, 1371968)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	aI = *(*float64)(unsafe.Add(b, uint32(a)+800))
	Q = *(*int64)(unsafe.Add(b, uint32(a)+776))
	aJ = *(*float64)(unsafe.Add(b, uint32(a)+768))
	R = *(*int64)(unsafe.Add(b, uint32(a)+808))
	if R != 1 {
		goto k
	}
	n = base.B2i32(Q == 1) & base.F64_eq(aI, aJ)
b:
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_convert_i32_s(n)
l:
	o = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = o
	bm = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bm
	if 1 < uint64(o+-1) {
		goto m
	}
	aK = *(*float64)(unsafe.Add(b, uint32(a)+832))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) == 1 {
		goto c
	}
d:
	b1 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = b2
	Fn2612(m, a+704, a+304, 87840, 1372544)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = s
	aW = *(*float64)(unsafe.Add(b, uint32(a)+704))
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = aW
	if base.I32_wrap_i64(s) != 7 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(aW) == 0 {
		goto e
	}
n:
	aq = 0
	A = aq
	B = aq
	t = s
f:
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = b4
	Fn2612(m, a+704, a+288, 88040, 1372616)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = b5
	aX = *(*float64)(unsafe.Add(b, uint32(a)+704))
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = aX
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = b7
	Fn2612(m, a+704, a+272, 88024, 1372688)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+840))
	if ca == 1 {
		e = aX
		goto o
	}
	cb = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cc
	Fn1001(m, a+704, a+256)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	dw = *(*float64)(unsafe.Add(b, uint32(a)+704))
	e = dw
o:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
q:
	cd = *(*int64)(unsafe.Add(b, uint32(a)+824))
	if cd == 1 {
		at = a + 816
		goto r
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cf
	Fn1001(m, a+688, a+240)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	at = a + 688
r:
	i = *(*float64)(unsafe.Add(b, uint32(at)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	av = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
t:
	cg = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ch
	Fn2612(m, a+704, a+224, 88008, 1372760)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = U
	ci = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ci
	if U == 1 {
		aw = a + 800
		goto u
	}
	cj = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ck
	Fn1001(m, a+704, a+208)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	aw = a + 704
u:
	j = *(*float64)(unsafe.Add(b, uint32(aw)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	ay = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
w:
	az = base.I32_wrap_i64(t)
	if az != 9 {
		goto x
	}
	cl = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cm
	Fn1099(m, a+704, a+176)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = co
y:
	ct = *(*int64)(unsafe.Add(b, uint32(a)+792))
	if ct == 1 {
		aA = a + 784
		goto z
	}
	cu = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cv
	Fn1001(m, a+704, a+160)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	aA = a + 704
z:
	k = *(*float64)(unsafe.Add(b, uint32(aA)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto A
	}
	aC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
B:
	if az == 0 {
		goto C
	}
	C = as | av | B
	cw = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cz
	Fn1531(m, a+704, a+144, 4488, a+128, 1372904, 1)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cD
	Fn2612(m, a+704, a+112, 87808, 1372976)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = u
	V = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = u
	D = ay | aC | A
	v = u & 4294967295
	if v != 7 {
		A = D
		B = C
		t = v
		goto f
	}
	dx = *(*float64)(unsafe.Add(b, uint32(a)+752))
	if base.I32_trunc_sat_f64_u(dx) != 0 {
		A = D
		B = C
		t = v
		goto f
	}
	E = D
	F = C
g:
	dn = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if dn == 0 {
		goto D
	}
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = W
	X = 4680784276919156736
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = X
	cE = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = W
	Fn1139(m, a+720, a+96, a+80, 1568779969)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+728))
	if cG == 1 {
		aE = a + 720
		goto E
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cI
	Fn1001(m, a+688, a+64)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	aE = a + 688
E:
	l = *(*float64)(unsafe.Add(b, uint32(aE)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto F
	}
	aG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
G:
	Y = 1
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = Y
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = base.F64_convert_i32_s(aG | E)
	cJ = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = Y
	Fn1531(m, a+704, a+48, 88008, a+32, 1373048, 1)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	Z = 1
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = Z
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = base.F64_convert_i32_s(F)
	cM = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	cN = *(*int64)(unsafe.Add(b, uint32(l1)))
	cO = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a))) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cM
	Fn1531(m, a+704, a+16, 88024, a, 1373120, 1)
	b = m.M
	dr = m.ExcPending
	if dr == 0 {
		m.G0 = a + 848
		return
	}
a:
	return
i:
	dt = *(*float64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = 2
	aa = base.I32_trunc_sat_f64_u(dt)
	if aa != 0 {
		goto H
	}
	aH = float64(0)
I:
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = aH
	if aa == 0 {
		goto l
	}
	goto j
H:
	aH = float64(1)
	goto I
k:
	ab = base.I32_wrap_i64(Q)
	ac = base.I32_wrap_i64(R)
	if ac&-129 != 67 {
		goto J
	}
	if ab&-129 == 67 {
		bi = *(*int64)(unsafe.Add(b, uint32(a)+808))
		*(*int64)(unsafe.Add(b, uint32(a)+568)) = bi
		bj = *(*int64)(unsafe.Add(b, uint32(a)+800))
		*(*int64)(unsafe.Add(b, uint32(a)+560)) = bj
		bk = *(*int64)(unsafe.Add(b, uint32(a)+768))
		*(*int64)(unsafe.Add(b, uint32(a)+544)) = bk
		bl = *(*int64)(unsafe.Add(b, uint32(a)+776))
		*(*int64)(unsafe.Add(b, uint32(a)+552)) = bl
		cV = Fn2594(m, a+560, a+544)
		b = m.M
		n = cV
		goto b
	}
J:
	if ac != ab {
		n = 0
		goto b
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(aI) == base.I32_trunc_sat_f64_u(aJ))
	goto b
e:
	aD = 0
	E = aD
	F = aD
	goto g
c:
	bp = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bq
	Fn2612(m, a+704, a+512, 87840, 1372040)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = p
	aM = *(*float64)(unsafe.Add(b, uint32(a)+704))
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = aM
	if base.I32_wrap_i64(p) != 7 {
		goto K
	}
	if base.I32_trunc_sat_f64_u(aM) == 0 {
		goto e
	}
K:
	ad = 0
	w = ad
	x = ad
	q = p
h:
	br = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bs
	Fn2612(m, a+704, a+496, 88040, 1372112)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bt
	aN = *(*float64)(unsafe.Add(b, uint32(a)+704))
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = aN
	bu = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bv
	Fn2612(m, a+704, a+480, 88024, 1372184)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+840))
	if by == 1 {
		d = aN
		goto L
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bA
	Fn1001(m, a+704, a+464)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	du = *(*float64)(unsafe.Add(b, uint32(a)+704))
	d = du
L:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto M
	}
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
N:
	bB = *(*int64)(unsafe.Add(b, uint32(a)+824))
	if bB == 1 {
		ag = a + 816
		goto O
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bD
	Fn1001(m, a+688, a+448)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	ag = a + 688
O:
	f = *(*float64)(unsafe.Add(b, uint32(ag)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto P
	}
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
Q:
	bE = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bF
	Fn2612(m, a+704, a+432, 88008, 1372256)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = S
	bG = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bG
	if S == 1 {
		aj = a + 800
		goto R
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bI
	Fn1001(m, a+704, a+416)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	aj = a + 704
R:
	g = *(*float64)(unsafe.Add(b, uint32(aj)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto S
	}
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
T:
	am = base.I32_wrap_i64(q)
	if am != 9 {
		goto U
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bK
	Fn1099(m, a+784, a+384)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
V:
	bP = *(*int64)(unsafe.Add(b, uint32(a)+792))
	if bP == 1 {
		an = a + 784
		goto W
	}
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bR
	Fn1001(m, a+704, a+368)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	an = a + 704
W:
	h = *(*float64)(unsafe.Add(b, uint32(an)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto X
	}
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
Y:
	if am == 0 {
		goto Z
	}
	y = af | ai | x
	bS = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bV
	Fn1531(m, a+704, a+352, 4488, a+336, 1372400, 1)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bZ
	Fn2612(m, a+736, a+320, 87808, 1372472)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = b0
	T = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = T
	z = (ap|al)&1206910976 | w
	r = T & 4294967295
	if r != 7 {
		w = z
		x = y
		q = r
		goto h
	}
	dv = *(*float64)(unsafe.Add(b, uint32(a)+752))
	if base.I32_trunc_sat_f64_u(dv) != 0 {
		w = z
		x = y
		q = r
		goto h
	}
	E = z
	F = y
	goto g
m:
	if o == 0 {
		goto d
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bo
	cW = Fn2487(m, a+528)
	b = m.M
	if cW == 0 {
		goto d
	}
	goto c
Z:
	Fn2501(m, 42, 67560)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		ae = 0
		goto aa
	}
	aO = float64(4.294967296e+09)
	G = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), aO)), d)
	if base.F64_lt(G, float64(0)) != 0 {
		goto ab
	}
	aP = G
ac:
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aP))
aa:
	af = ae
	goto N
ab:
	aP = base.F64_add(G, aO)
	goto ac
P:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		ah = 0
		goto ad
	}
	aQ = float64(4.294967296e+09)
	H = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), aQ)), f)
	if base.F64_lt(H, float64(0)) != 0 {
		goto ae
	}
	aR = H
af:
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aR))
ad:
	ai = ah
	goto Q
ae:
	aR = base.F64_add(H, aQ)
	goto af
S:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		ak = 0
		goto ag
	}
	aS = float64(4.294967296e+09)
	I = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), aS)), g)
	if base.F64_lt(I, float64(0)) != 0 {
		goto ah
	}
	aT = I
ai:
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aT))
ag:
	al = ak
	goto T
ah:
	aT = base.F64_add(I, aS)
	goto ai
U:
	bL = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bM
	Fn2612(m, a+704, a+400, 32800, 1372328)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bO
	goto V
X:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		ao = 0
		goto aj
	}
	aU = float64(4.294967296e+09)
	J = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aU)), h)
	if base.F64_lt(J, float64(0)) != 0 {
		goto ak
	}
	aV = J
al:
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aV))
aj:
	ap = ao
	goto Y
ak:
	aV = base.F64_add(J, aU)
	goto al
C:
	Fn2501(m, 42, 67560)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		ar = 0
		goto am
	}
	aY = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), aY)), e)
	if base.F64_lt(K, float64(0)) != 0 {
		goto an
	}
	aZ = K
ao:
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aZ))
am:
	as = ar
	goto q
an:
	aZ = base.F64_add(K, aY)
	goto ao
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		au = 0
		goto ap
	}
	a0 = float64(4.294967296e+09)
	L = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), a0)), i)
	if base.F64_lt(L, float64(0)) != 0 {
		goto aq
	}
	a1 = L
ar:
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a1))
ap:
	av = au
	goto t
aq:
	a1 = base.F64_add(L, a0)
	goto ar
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		ax = 0
		goto as
	}
	a2 = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), a2)), j)
	if base.F64_lt(N, float64(0)) != 0 {
		goto at
	}
	a3 = N
au:
	ax = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a3))
as:
	ay = ax
	goto w
at:
	a3 = base.F64_add(N, a2)
	goto au
x:
	cp = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cq
	Fn2612(m, a+704, a+192, 32800, 1372832)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = cs
	goto y
A:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		aB = 0
		goto av
	}
	a4 = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), a4)), k)
	if base.F64_lt(O, float64(0)) != 0 {
		goto aw
	}
	a5 = O
ax:
	aB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a5))
av:
	aC = aB
	goto B
aw:
	a5 = base.F64_add(O, a4)
	goto ax
D:
	Fn2501(m, 42, 67560)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		aF = 0
		goto ay
	}
	a6 = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), a6)), l)
	if base.F64_lt(P, float64(0)) != 0 {
		goto az
	}
	a7 = P
aA:
	aF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a7))
ay:
	aG = aF
	goto G
az:
	a7 = base.F64_add(P, a6)
	goto aA
}
func Fn528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, y, aL, aM, aN, aO, j, z, aP, A, aQ, aR, aS, aT, B, C int64
	var aU, aV, aW, D, aX, aY, E, F, G, aZ, a0, H, I, J, a1, a2 int64
	var K, L, N, a3, a4, a5, a6, O, a7, a8, a9, ba, bb, bc, bd, be int64
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int64
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg int64
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, P, Q, ct, cu int64
	var R int64
	var cv, b, S, T, t, k, cw, cx, cy, cz, c, cA, l, U, V, cB int32
	var W, cC, X, u, cD, cE, Y, cF, cG, d, cH, cI, cJ, i, e, cK int32
	var Z, cL, aa, ab, cM, cN, cO, cP, cQ, cR, ac, cS, ad, ae, cT, cU int32
	var cV, af, cW, cX, cY, cZ, c0, ag, c1, ah, ai, v, n, c2, c3, c4 int32
	var c5, o, c6, c7, p, aj, ak, al, f, c8, c9, am, da, db, dc, an int32
	var dd, ao, ap, w, q, de, df, dg, dh, r, di, dj, s, aq, ar, as int32
	var h, dk, dl, at, dm, dn, do, dp, au, dq, av, aw, dr, ds, dt, du int32
	var ax, dv, ay, az, dw, dx, dy, dz, aA, dA, aB, aC, dB, dC, dD, dE int32
	var aD, dF, aE, aF, dG, dH, dI, dJ, aG, dK, aH, aI, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int32
	var eR, eS, eT int32
	var eU, g, aJ, aK, eV, eW, eX, eY, eZ, e0 float64
	x = 0
	cv = m.G0
	b = cv - 848
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = x
	S = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[17]))))
	t = S * 12
	k = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[18])))
	cw = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[19])))
	if uint32(cw) <= uint32(k) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[18]))) = k + T
	cx = *(*int32)(unsafe.Add(a, _consts[20]))
	cy = 37
	*(*uint8)(unsafe.Add(a, uint32(cx+int32(uint32(k)>>4)))) = uint8(cy)
	c = k
j:
	cA = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cA+c))) = l1
	l = c + 32
	U = 0
k:
	V = 0
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	W = cB + l
	*(*uint8)(unsafe.Add(a, uint32(W+-16))) = uint8(V)
	y = 0
	*(*int64)(unsafe.Add(a, uint32(W+-24))) = y
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	X = cC + l
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(X+-8))) = y
	u = U + 2
	if 6 != u {
		l = l + 32
		U = u
		goto k
	}
	cD = 0
	cE = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = cE + c + u<<4
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(Y)+16)) = uint8(cD)
	cF = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cF+c)+4)) = 7
	cG = 0
	d = *(*int32)(unsafe.Add(a, _consts[28]))
	cH = Fn2579(m, d+107, cG)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	e = c + i
	cK = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(cK)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_convert_i32_u(cH)
	Z = *(*int32)(unsafe.Add(a, _consts[13]))
	if Z == cJ {
		goto g
	}
	if uint32(c) < uint32(Z) {
		goto l
	}
	cL = *(*int32)(unsafe.Add(a, _consts[14]))
	aa = int32(uint32(c) >> 5)
	ab = cL + aa&134217472 + aa&224
	aL = *(*int64)(unsafe.Add(a, uint32(ab)))
	aM = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	if aL&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aM^-1) == 0 {
		goto g
	}
l:
	cM = *(*int32)(unsafe.Add(a, _consts[15]))
	cN = 1
	*(*uint8)(unsafe.Add(a, uint32(cM+int32(uint32(c)>>9)))) = uint8(cN)
g:
	cO = Fn2579(m, d+110, c)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+80)) = uint8(cQ)
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = base.F64_convert_i32_u(cO)
	cR = 0
	ac = *(*int32)(unsafe.Add(a, _consts[13]))
	if ac == cR {
		goto h
	}
	if uint32(c) < uint32(ac) {
		goto m
	}
	cS = *(*int32)(unsafe.Add(a, _consts[14]))
	ad = int32(uint32(c) >> 5)
	ae = cS + ad&134217472 + ad&224
	aN = *(*int64)(unsafe.Add(a, uint32(ae)))
	aO = *(*int64)(unsafe.Add(a, uint32(ae)+16))
	if aN&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aO^-1) == 0 {
		goto h
	}
m:
	cT = *(*int32)(unsafe.Add(a, _consts[15]))
	cU = 1
	*(*uint8)(unsafe.Add(a, uint32(cT+int32(uint32(c)>>9)))) = uint8(cU)
h:
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	af = i + cV
	eU = *(*float64)(unsafe.Add(a, uint32(af)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = eU
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = j
	z = int64(*(*uint8)(unsafe.Add(a, uint32(af)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = j
	aP = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aP
	Fn1693(m, b+832, b+624, b+608)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = Fn2579(m, d+108, 0)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 6
	g = base.F64_convert_i32_u(cX)
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = g
	cZ = Fn2579(m, d+109, c)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	aJ = base.F64_convert_i32_u(cZ)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = aJ
	ag = b + 784
	c1 = 16
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[17]))))
	v = ah * 12
	n = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[18])))
	c2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[19])))
	if uint32(c2) <= uint32(n) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[18]))) = n + ai
	c3 = *(*int32)(unsafe.Add(a, _consts[20]))
	c4 = 7
	*(*uint8)(unsafe.Add(a, uint32(c3+int32(uint32(n)>>4)))) = uint8(c4)
	o = n
o:
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_convert_i32_u(o)
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[0]))
	p = c7 + o
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(c1)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(c6)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 65536
	aj = o + 16
	ak = 2147483647
	if uint32(aj) < uint32(ak) {
		goto p
	}
	al = ak
q:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = al
	aK = *(*float64)(unsafe.Add(a, uint32(b)+784))
	f = i + base.I32_trunc_sat_f64_u(aK)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 434041037028460038
	c8 = 6
	*(*uint8)(unsafe.Add(a, uint32(f)+88)) = uint8(c8)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = aJ
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = g
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = g
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = g
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = g
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = g
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = g
	*(*float64)(unsafe.Add(a, uint32(f)+80)) = g
	*(*float64)(unsafe.Add(a, uint32(f)+96)) = g
	c9 = 9
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(c9)
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	if am != 0 {
		goto r
	}
	da = Fn2581(m, 72320)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(da)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = A
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aS
	Fn1456(m, b+720, b+592, 1054808, b+576)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
s:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+792))
	an = b + 768
	dd = 3
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[17]))))
	w = ao * 12
	q = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[18])))
	de = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[19])))
	if uint32(de) <= uint32(q) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[18]))) = q + ap
	df = *(*int32)(unsafe.Add(a, _consts[20]))
	dg = 7
	*(*uint8)(unsafe.Add(a, uint32(df+int32(uint32(q)>>4)))) = uint8(dg)
	r = q
u:
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_convert_i32_u(r)
	di = 0
	dj = *(*int32)(unsafe.Add(a, _consts[0]))
	s = dj + r
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(dd)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(di)
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 65536
	aq = r + 16
	ar = 2147483647
	if uint32(aq) < uint32(ar) {
		goto v
	}
	as = ar
w:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = as
	eV = *(*float64)(unsafe.Add(a, uint32(b)+768))
	h = i + base.I32_trunc_sat_f64_u(eV)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aT)
	dk = 1793
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(dk)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = aK
	B = 0
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = B
	dl = 3
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(dl)
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	if at != 0 {
		goto x
	}
	dm = Fn2581(m, 72440)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(dm)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = C
	aU = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aW
	Fn1456(m, b+720, b+560, 1054880, b+544)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
y:
	eW = *(*float64)(unsafe.Add(a, uint32(b)+768))
	D = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*uint8)(unsafe.Add(a, uint32(e)+112)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(e)+104)) = eW
	if uint32(base.I32_wrap_i64(D)) < 3 {
		goto b
	}
	dp = 0
	au = *(*int32)(unsafe.Add(a, _consts[13]))
	if au == dp {
		goto b
	}
	if uint32(c) < uint32(au) {
		goto z
	}
	dq = *(*int32)(unsafe.Add(a, _consts[14]))
	av = int32(uint32(c) >> 5)
	aw = dq + av&134217472 + av&224
	aX = *(*int64)(unsafe.Add(a, uint32(aw)))
	aY = *(*int64)(unsafe.Add(a, uint32(aw)+16))
	if aX&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aY^-1) == 0 {
		goto b
	}
z:
	dr = *(*int32)(unsafe.Add(a, _consts[15]))
	ds = 1
	*(*uint8)(unsafe.Add(a, uint32(dr+int32(uint32(c)>>9)))) = uint8(ds)
b:
	E = 4679349964000722944
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = F
	Fn1437(m, b+720, b+528)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	eX = *(*float64)(unsafe.Add(a, uint32(b)+720))
	G = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = eX
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto c
	}
	du = 0
	ax = *(*int32)(unsafe.Add(a, _consts[13]))
	if ax == du {
		goto c
	}
	if uint32(c) < uint32(ax) {
		goto A
	}
	dv = *(*int32)(unsafe.Add(a, _consts[14]))
	ay = int32(uint32(c) >> 5)
	az = dv + ay&134217472 + ay&224
	aZ = *(*int64)(unsafe.Add(a, uint32(az)))
	a0 = *(*int64)(unsafe.Add(a, uint32(az)+16))
	if aZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(a0^-1) == 0 {
		goto c
	}
A:
	dw = *(*int32)(unsafe.Add(a, _consts[15]))
	dx = 1
	*(*uint8)(unsafe.Add(a, uint32(dw+int32(uint32(c)>>9)))) = uint8(dx)
c:
	H = 4679717200884400128
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = I
	Fn1437(m, b+720, b+512)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	eY = *(*float64)(unsafe.Add(a, uint32(b)+720))
	J = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = eY
	if uint32(base.I32_wrap_i64(J)) < 3 {
		goto d
	}
	dz = 0
	aA = *(*int32)(unsafe.Add(a, _consts[13]))
	if aA == dz {
		goto d
	}
	if uint32(c) < uint32(aA) {
		goto B
	}
	dA = *(*int32)(unsafe.Add(a, _consts[14]))
	aB = int32(uint32(c) >> 5)
	aC = dA + aB&134217472 + aB&224
	a1 = *(*int64)(unsafe.Add(a, uint32(aC)))
	a2 = *(*int64)(unsafe.Add(a, uint32(aC)+16))
	if a1&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(a2^-1) == 0 {
		goto d
	}
B:
	dB = *(*int32)(unsafe.Add(a, _consts[15]))
	dC = 1
	*(*uint8)(unsafe.Add(a, uint32(dB+int32(uint32(c)>>9)))) = uint8(dC)
d:
	K = 4679718850151841792
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = L
	Fn1437(m, b+720, b+496)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+720))
	N = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = eZ
	if uint32(base.I32_wrap_i64(N)) < 3 {
		goto e
	}
	dE = 0
	aD = *(*int32)(unsafe.Add(a, _consts[13]))
	if aD == dE {
		goto e
	}
	if uint32(c) < uint32(aD) {
		goto C
	}
	dF = *(*int32)(unsafe.Add(a, _consts[14]))
	aE = int32(uint32(c) >> 5)
	aF = dF + aE&134217472 + aE&224
	a3 = *(*int64)(unsafe.Add(a, uint32(aF)))
	a4 = *(*int64)(unsafe.Add(a, uint32(aF)+16))
	if a3&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(a4^-1) == 0 {
		goto e
	}
C:
	dG = *(*int32)(unsafe.Add(a, _consts[15]))
	dH = 1
	*(*uint8)(unsafe.Add(a, uint32(dG+int32(uint32(c)>>9)))) = uint8(dH)
e:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a6
	Fn2612(m, b+816, b+480, 69176, 1094480)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+816))
	O = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*uint8)(unsafe.Add(a, uint32(e)+96)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(e)+88)) = e0
	if uint32(base.I32_wrap_i64(O)) < 3 {
		goto f
	}
	dJ = 0
	aG = *(*int32)(unsafe.Add(a, _consts[13]))
	if aG == dJ {
		goto f
	}
	if uint32(c) < uint32(aG) {
		goto D
	}
	dK = *(*int32)(unsafe.Add(a, _consts[14]))
	aH = int32(uint32(c) >> 5)
	aI = dK + aH&134217472 + aH&224
	a7 = *(*int64)(unsafe.Add(a, uint32(aI)))
	a8 = *(*int64)(unsafe.Add(a, uint32(aI)+16))
	if a7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(a8^-1) == 0 {
		goto f
	}
D:
	dL = *(*int32)(unsafe.Add(a, _consts[15]))
	dM = 1
	*(*uint8)(unsafe.Add(a, uint32(dL+int32(uint32(c)>>9)))) = uint8(dM)
f:
	dN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dN == 0 {
		goto E
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bc
	Fn1531(m, b+720, b+464, 72528, b+448, 1094552, 1)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = be
	dP = Fn2579(m, d+112, c)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(dP)
	dR = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dR == 0 {
		goto F
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bi
	Fn1531(m, b+720, b+432, 72592, b+416, 1094624, 1)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bk
	dT = Fn2579(m, d+113, c)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(dT)
	dV = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dV == 0 {
		goto G
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bo
	Fn1531(m, b+720, b+400, 72656, b+384, 1094912, 1)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bq
	dX = Fn2579(m, d+114, c)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(dX)
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dZ == 0 {
		goto H
	}
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bu
	Fn1531(m, b+720, b+368, 72792, b+352, 1095560, 1)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bw
	d1 = Fn2579(m, d+115, c)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(d1)
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if d3 == 0 {
		goto I
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bA
	Fn1531(m, b+720, b+336, 72808, b+320, 1095848, 1)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bC
	d5 = Fn2579(m, d+116, c)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(d5)
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if d7 == 0 {
		goto J
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bG
	Fn1531(m, b+720, b+304, 72864, b+288, 1096064, 1)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bI
	d9 = Fn2579(m, d+117, c)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(d9)
	eb = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if eb == 0 {
		goto K
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bM
	Fn1531(m, b+720, b+272, 72880, b+256, 1097216, 1)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bO
	ed = Fn2579(m, d+118, c)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(ed)
	ef = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if ef == 0 {
		goto L
	}
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bS
	Fn1531(m, b+720, b+240, 73104, b+224, 1098296, 1)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bU
	eh = Fn2579(m, d+119, c)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(eh)
	ej = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if ej == 0 {
		goto M
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bY
	Fn1531(m, b+720, b+208, 73176, b+192, 1099880, 1)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b0
	el = Fn2579(m, d+120, c)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(el)
	en = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if en == 0 {
		goto N
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b4
	Fn1531(m, b+720, b+176, 73352, b+160, 1101032, 1)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b6
	ep = Fn2579(m, d+121, c)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(ep)
	er = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if er == 0 {
		goto O
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ca
	Fn1531(m, b+720, b+144, 73432, b+128, 1101248, 1)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cc
	et = Fn2579(m, d+122, 0)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(et)
	ev = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if ev == 0 {
		goto P
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cg
	Fn1531(m, b+720, b+112, 73456, b+96, 1101320, 1)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ci
	ex = Fn2579(m, d+123, c)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(ex)
	ez = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if ez == 0 {
		goto Q
	}
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	Fn1531(m, b+720, b+80, 73488, b+64, 1101536, 1)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = co
	eB = Fn2579(m, d+124, c)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(eB)
	eD = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if eD == 0 {
		goto R
	}
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cs
	Fn1531(m, b+720, b+48, 73504, b+32, 1101752, 1)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = P
	Q = 4679585809244880896
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Q
	ct = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ct
	Fn1531(m, b+720, b+16, 70552, b, 1101824, 1)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	m.G0 = b + 848
	return
i:
	cz = Fn2503(m, T, 37)
	a = m.M
	c = cz
	goto j
a:
	return
n:
	c5 = Fn2503(m, ai, 7)
	a = m.M
	o = c5
	goto o
p:
	al = aj
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(am)
	goto s
t:
	dh = Fn2503(m, ap, 7)
	a = m.M
	r = dh
	goto u
v:
	as = aq
	goto w
x:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(at)
	goto y
R:
	Fn2501(m, 42, 67560)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn2501(m, 42, 67560)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn2501(m, 42, 67560)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn2501(m, 42, 67560)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn2501(m, 42, 67560)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn2501(m, 42, 67560)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn2501(m, 42, 67560)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn2501(m, 42, 67560)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn2501(m, 42, 67560)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn2501(m, 42, 67560)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn2501(m, 42, 67560)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn2501(m, 42, 67560)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn2501(m, 42, 67560)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn2501(m, 42, 67560)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn581(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, aj, ak, r, e, al, am, h, an, ao, ap, s, aq, ar, t, u int64
	var as, at, au, av, aw, ax, ay, az, v, aA, aB, w, aC, aD, aE, x int64
	var aF, aG, y, z, aH, aI, aJ, aK, aL, aM, aN, aO, A, B, aP, aQ int64
	var aR, aS, C, D, k, E, aT, aU, aV, aW, aX, aY, aZ, a0, F, G int64
	var a1, a2, a3, a4, a5, a6, l, H, a7, a8, a9, ba, bb, bc, bd, be int64
	var I, J, K, L, bf, bg, bh, bi, bj, bk, bl, bm, N, O, bn, bo int64
	var bp, bq, br, bs, bt, bu, bv, bw, bx, P, by, bz, bA, bB, bC, bD int64
	var bE, bF, bG, p, bH, bI, bJ, f, bK, bL, bM, bN, n, Q int64
	var bO, a, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, R, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, q, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var cx, cy, cz, cA int32
	var d, i, cB, S, T, cC, U, V, W, X, Y, Z, aa, cD, cE, ab float64
	var ac, j, ad, ae, af, ag, ah, g, ai, o float64
	_ = cp
	c = 0
	bO = m.G0
	a = bO - 976
	m.G0 = a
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
	aj = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(l1))) = c
	ak = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	r = 1
	*(*int64)(unsafe.Add(b, uint32(l1)+8)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = aj
	e = r
	d = float64(0)
i:
	al = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = am
	Fn2612(m, a+800, a+704, 97008, 1222568)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = h
	i = *(*float64)(unsafe.Add(b, uint32(a)+800))
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = i
	an = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ao
	Fn2612(m, a+800, a+688, 72672, 1222640)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+808))
	if ap != 1 {
		goto j
	}
	cB = *(*float64)(unsafe.Add(b, uint32(a)+800))
	if base.F64_ne(cB, float64(1)) != 0 {
		goto j
	}
	s = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if 1 < uint64(s+-1) {
		goto s
	}
	S = *(*float64)(unsafe.Add(b, uint32(l2)))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto k
	}
l:
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = a2
	Fn2612(m, a+928, a+544, 72952, 1223072)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = a6
	Fn2612(m, a+800, a+528, 98464, 1223144)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = l
	H = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = l
	if 1 < uint64(l+-1) {
		goto t
	}
	Y = *(*float64)(unsafe.Add(b, uint32(a)+896))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) != 1 {
		goto d
	}
m:
	ci = *(*int32)(unsafe.Add(b, uint32(a)+920))
	if ci == 0 {
		goto u
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bc
	Fn1531(m, a+800, a+496, 98424, a+480, 1223216, 1)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = be
	I = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = J
	Fn2612(m, a+832, a+464, 95928, 1223288)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	K = 195
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = K
	L = 4679749636477419520
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = K
	bf = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bi
	Fn1682(m, a+768, a+448, a+432, a+416)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bk
	q = 0
	cm = Fn2593(m, a+400, q, q)
	b = m.M
	if cm == q {
		goto c
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bm
	Fn2612(m, a+816, a+384, 93352, 1223360)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	N = 4679749636477419520
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = O
	bn = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bq
	Fn1682(m, a+800, a+368, a+352, a+336)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
c:
	cp = base.B2i32(1 < uint64(h+-1))
	if 1 < uint64(h+-1) {
		goto v
	}
	aa = float64(0)
	if base.F64_gt(i, aa)|base.F64_lt(i, aa) == 1 {
		goto n
	}
	f = e
	g = d
b:
	bK = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bL
	if 1 < uint64(h+-1) {
		goto w
	}
	ai = float64(0)
	if base.F64_gt(i, ai)|base.F64_lt(i, ai) == 1 {
		e = f
		d = g
		goto i
	}
	n = f
	o = g
e:
	*(*int64)(unsafe.Add(b, uint32(l1)+8)) = n
	*(*float64)(unsafe.Add(b, uint32(l1))) = o
	Q = 0
	*(*int64)(unsafe.Add(b, uint32(l0))) = Q
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = Q
	m.G0 = a + 976
	return
u:
	*(*int64)(unsafe.Add(b, uint32(l1)+8)) = e
	*(*float64)(unsafe.Add(b, uint32(l1))) = d
	Fn2501(m, 42, 67560)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
x:
	*(*int64)(unsafe.Add(b, uint32(l1)+8)) = e
	*(*float64)(unsafe.Add(b, uint32(l1))) = d
	Fn2501(m, 42, 67560)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	F = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = F
	goto c
f:
	C = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = C
	Fn2612(m, a+800, a+208, 98488, 1223720)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = k
	E = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = k
	if 1 < uint64(k+-1) {
		goto y
	}
	W = *(*float64)(unsafe.Add(b, uint32(a)+880))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) != 1 {
		goto g
	}
p:
	cc = *(*int32)(unsafe.Add(b, uint32(a)+904))
	if cc == 0 {
		goto x
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aY
	Fn1531(m, a+800, a+176, 93336, a+160, 1223792, 1)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = a0
	goto o
z:
	*(*int64)(unsafe.Add(b, uint32(l1)+8)) = e
	*(*float64)(unsafe.Add(b, uint32(l1))) = d
	Fn2501(m, 42, 67560)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int64)(unsafe.Add(b, uint32(l1)+8)) = e
	*(*float64)(unsafe.Add(b, uint32(l1))) = d
	Fn2501(m, 42, 67560)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int64)(unsafe.Add(b, uint32(l1)+8)) = e
	*(*float64)(unsafe.Add(b, uint32(l1))) = d
	Fn2501(m, 42, 67560)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int64)(unsafe.Add(b, uint32(l1)+8)) = e
	*(*float64)(unsafe.Add(b, uint32(l1))) = d
	Fn2501(m, 42, 67560)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aC = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aD
	Fn2612(m, a+800, a+320, 72672, 1223432)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = 2
	aE = *(*int64)(unsafe.Add(b, uint32(a)+808))
	cC = *(*float64)(unsafe.Add(b, uint32(a)+800))
	R = base.B2i32(aE == 1) & base.F64_eq(cC, float64(3))
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = base.F64_convert_i32_u(R)
	if R != 1 {
		goto c
	}
	x = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if 1 < uint64(x+-1) {
		goto D
	}
	U = *(*float64)(unsafe.Add(b, uint32(l2)))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto q
	}
	goto f
k:
	t = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = t
	Fn2612(m, a+912, a+656, 72952, 1222712)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = at
	Fn2612(m, a+896, a+640, 98424, 1222784)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(b, uint32(a)+936))
	if bU == 0 {
		goto C
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ax
	Fn1531(m, a+880, a+624, 98464, a+608, 1222856, 1)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = az
	Fn2612(m, a+864, a+592, 72952, 1222928)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(b, uint32(a)+872))
	if bX == 0 {
		goto B
	}
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = v
	aA = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aB
	w = 4681501158500466688
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = v
	Fn1531(m, a+848, a+576, 98424, a+560, 1223000, 1)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto c
s:
	if s == 0 {
		goto l
	}
	aq = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ar
	bR = Fn2487(m, a+672)
	b = m.M
	if bR == 0 {
		goto l
	}
	goto k
q:
	y = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = y
	Fn2612(m, a+800, a+288, 93336, 1223504)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = aI
	b2 = *(*int32)(unsafe.Add(b, uint32(a)+904))
	if b2 == 0 {
		goto A
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aM
	Fn1531(m, a+800, a+272, 98488, a+256, 1223576, 1)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = aO
	b4 = *(*int32)(unsafe.Add(b, uint32(a)+968))
	if b4 == 0 {
		goto z
	}
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = A
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = B
	aP = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = B
	Fn1531(m, a+800, a+240, 93336, a+224, 1223648, 1)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = aS
	goto o
D:
	if x == 0 {
		goto f
	}
	aF = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aG
	b0 = Fn2487(m, a+304)
	b = m.M
	if b0 == 0 {
		goto f
	}
	goto q
g:
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = 0
	goto p
y:
	if k == 0 {
		goto g
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aU
	cb = Fn2487(m, a+192)
	b = m.M
	if cb != 0 {
		goto p
	}
	goto g
d:
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = 0
	goto m
t:
	if l == 0 {
		goto d
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = a8
	ch = Fn2487(m, a+512)
	b = m.M
	if ch != 0 {
		goto m
	}
	goto d
n:
	bt = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bu
	Fn2612(m, a+800, a+128, 72672, 1223864)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+808))
	if bv != 1 {
		f = e
		g = d
		goto b
	}
	cD = *(*float64)(unsafe.Add(b, uint32(a)+800))
	if base.F64_ne(cD, float64(8)) != 0 {
		f = e
		g = d
		goto b
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bx
	Fn2612(m, a+800, a+112, 73896, 1223936)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	cE = *(*float64)(unsafe.Add(b, uint32(a)+800))
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = cE
	P = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = P
	by = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = by
	ct = Fn2593(m, a+96, 94040, 2)
	b = m.M
	if ct == 0 {
		goto E
	}
	if base.F64_eq(d, float64(0)) != 0 {
		n = e
		o = d
		goto e
	}
	ah = base.F64_add(d, float64(-1))
F:
	f = 1
	g = ah
	goto b
v:
	if h == 0 {
		f = e
		g = d
		goto b
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bs
	cq = Fn2487(m, a+144)
	b = m.M
	if cq == 0 {
		f = e
		g = d
		goto b
	}
	goto n
E:
	bz = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bA
	ab = float64(0)
	cu = Fn2593(m, a+80, 68368, 1)
	b = m.M
	if cu != 0 {
		j = ab
		goto r
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bC
	cv = Fn2593(m, a+64, 94016, 2)
	b = m.M
	if cv != 0 {
		j = ab
		goto r
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bE
	cw = Fn2593(m, a+48, 94024, 2)
	b = m.M
	if cw != 0 {
		goto G
	}
	ac = float64(1)
H:
	j = ac
r:
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = j
	ad = float64(0)
	if base.F64_gt(j, ad)|base.F64_lt(j, ad) != 1 {
		goto I
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bG
	cx = Fn2593(m, a+32, 94008, 2)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = 2
	if cx != 0 {
		goto J
	}
	ae = float64(1)
K:
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = ae
I:
	p = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = p
	bH = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bH
	if 1 < uint64(p+-1) {
		goto L
	}
	af = *(*float64)(unsafe.Add(b, uint32(a)+928))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) != 1 {
		goto h
	}
	f = e
	g = d
	goto b
G:
	ac = float64(0)
	goto H
J:
	ae = float64(0)
	goto K
h:
	ah = base.F64_add(d, float64(1))
	goto F
L:
	if p == 0 {
		goto h
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bJ
	cy = Fn2487(m, a+16)
	b = m.M
	if cy != 0 {
		f = e
		g = d
		goto b
	}
	goto h
w:
	if h == 0 {
		n = f
		o = g
		goto e
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a))) = bN
	cz = Fn2487(m, a)
	b = m.M
	if cz != 0 {
		e = f
		d = g
		goto i
	}
	n = f
	o = g
	goto e
}
func Fn712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, bw, bx, S, by, bz, bA, bB, T, U, bC, bD, bE, bF, bG, bH int64
	var bI, bJ, bK, bL, s, bM, bN, V, bO, bP, bQ, W, X, bR, bS, Y int64
	var bT, bU, bV, bW, bX, Z, bY, bZ, b0, aa, b1, b2, b3, b4, ab, b5 int64
	var b6, b7, b8, y, b9, ca, cb, ac, cc, cd, t, ad, ce, cf, cg, ch int64
	var ci, cj, ae, ck, cl, af, ag, cm, cn, ah, co, cp, cq, cr, ai, cs int64
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, aj int64
	var cE, b, cF, cG, cH, cI, cJ, cK, ak, al, am, cL, an, ao, ap, cM int32
	var aq, ar, as, cN, cO, cP, at, au, av, cQ, aw, ax, cR, cS, c, u int32
	var ay, cT, v, cU, az, aA, cV, aB, aC, aD, cW, z, cX, cY, aE, aF int32
	var cZ, c0, aG, c1, aH, c2, c3, aI, aJ, c4, c5, aK, aL, c6, aM, aN int32
	var aO, c7, c8, aP, aQ, c9, aR, aS, aT, da, w, x, db, dc, dd, de int32
	var df int32
	var aU, j, aV, A, aW, k, aX, B, aY, l, aZ, C, a0, n, a1, D float64
	var a2, o, a3, E, a4, F, G, a5, a6, dg, e, a7, H, a8, p, a9 float64
	var I, ba, dh, bb, bc, bd, be, di, f, bf, J, bg, dj, dk, bh, dl float64
	var dm, bi, bj, dn, g, bk, K, bl, bm, do, h, bn, L, bo, q, bp float64
	var N, bq, br, dp, i, bs, O, bt, r, bu, P, bv, Q, R float64
	_ = cX
	d = 0
	cE = m.G0
	b = cE - 864
	m.G0 = b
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
	bw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bx
	Fn2612(m, b+848, b+576, 105656, 1364984)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = S
	aU = *(*float64)(unsafe.Add(a, uint32(b)+848))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = aU
	if base.I32_wrap_i64(S) != 7 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(aU) == 0 {
		goto j
	}
i:
	by = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bB
	Fn1701(m, b+848, b+560, b+544)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
j:
	cH = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if cH == 0 {
		goto k
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = T
	U = 4680961848047042560
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = U
	bC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = T
	Fn1139(m, b+800, b+528, b+512, 1918158314)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bF
	Fn2612(m, b+784, b+496, 90568, 1480256)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if bG == 1 {
		ak = b + 800
		goto l
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bI
	Fn1001(m, b+832, b+480)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	ak = b + 832
l:
	j = *(*float64)(unsafe.Add(a, uint32(ak)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
n:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if bJ == 1 {
		an = b + 784
		goto o
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bL
	Fn1001(m, b+672, b+464)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	an = b + 672
o:
	k = *(*float64)(unsafe.Add(a, uint32(an)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
q:
	s = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if s == 1 {
		aq = l6
		goto r
	}
	bM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bN
	Fn1001(m, b+656, b+448)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aq = b + 656
r:
	l = *(*float64)(unsafe.Add(a, uint32(aq)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
t:
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(as&ap | am)
	bO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = V
	Fn1531(m, b+848, b+432, 90592, b+416, 1365056, 1)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	W = 4680968994872623104
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = W
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = X
	bR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = X
	Fn1139(m, b+848, b+400, b+384, 602325391)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Y
	bT = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bT
	if Y == 1 {
		at = b + 800
		goto u
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bV
	Fn1001(m, b+832, b+368)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	at = b + 832
u:
	n = *(*float64)(unsafe.Add(a, uint32(at)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	av = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
w:
	bW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bX
	Fn1001(m, b+672, b+352)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto x
	}
	ax = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
y:
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_s(av & (ax ^ -1))
	bY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Z
	Fn1531(m, b+848, b+336, 90696, b+320, 1365128, 1)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, _consts[0]))
	c = cS + l1
	F = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = base.I64_extend_i32_u(u)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = F
	G = base.F64_convert_i32_u(l1)
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a5 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if u != 1 {
		goto z
	}
	v = base.B2i32(aa == 1) & base.F64_eq(F, a5)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(v)
	if v == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = G
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ab
	a6 = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = a6
	if ab == 1 {
		e = a6
		goto A
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b6
	Fn1001(m, b+848, b+272)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	dg = *(*float64)(unsafe.Add(a, uint32(b)+848))
	e = dg
A:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	aA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
C:
	if s == 1 {
		aB = l6
		goto D
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b8
	Fn1001(m, b+832, b+256)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	aB = b + 832
D:
	p = *(*float64)(unsafe.Add(a, uint32(aB)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto E
	}
	aD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
F:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 2
	dh = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.B2i32(s == 1) & base.F64_eq(dh, base.F64_convert_i32_s(aD&aA)))
f:
	y = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = y
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b9
	if 1 < uint64(y+-1) {
		goto G
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+800))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) == 1 {
		goto g
	}
b:
	cA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cB
	Fn699(m, b+848, l1, b)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if de == 0 {
		goto H
	}
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cD
I:
	m.G0 = b + 864
	return
a:
	return
k:
	Fn2501(m, 42, 67560)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		al = 0
		goto J
	}
	aV = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), aV)), j)
	if base.F64_lt(A, float64(0)) != 0 {
		goto K
	}
	aW = A
L:
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aW))
J:
	am = al
	goto n
K:
	aW = base.F64_add(A, aV)
	goto L
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		ao = 0
		goto M
	}
	aX = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), aX)), k)
	if base.F64_lt(B, float64(0)) != 0 {
		goto N
	}
	aY = B
O:
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aY))
M:
	ap = ao
	goto q
N:
	aY = base.F64_add(B, aX)
	goto O
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		ar = 0
		goto P
	}
	aZ = float64(4.294967296e+09)
	C = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), aZ)), l)
	if base.F64_lt(C, float64(0)) != 0 {
		goto Q
	}
	a0 = C
R:
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a0))
P:
	as = ar
	goto t
Q:
	a0 = base.F64_add(C, aZ)
	goto R
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		au = 0
		goto S
	}
	a1 = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), a1)), n)
	if base.F64_lt(D, float64(0)) != 0 {
		goto T
	}
	a2 = D
U:
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a2))
S:
	av = au
	goto w
T:
	a2 = base.F64_add(D, a1)
	goto U
x:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		aw = 0
		goto V
	}
	a3 = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), a3)), o)
	if base.F64_lt(E, float64(0)) != 0 {
		goto W
	}
	a4 = E
X:
	aw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a4))
V:
	ax = aw
	goto y
W:
	a4 = base.F64_add(E, a3)
	goto X
z:
	ay = base.I32_wrap_i64(aa)
	if u&127 != 67 {
		goto Y
	}
	if ay&-129 == 67 {
		b1 = *(*int64)(unsafe.Add(a, uint32(b)+856))
		*(*int64)(unsafe.Add(a, uint32(b)+312)) = b1
		b2 = *(*int64)(unsafe.Add(a, uint32(b)+848))
		*(*int64)(unsafe.Add(a, uint32(b)+304)) = b2
		b3 = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = b3
		b4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = b4
		cT = Fn2594(m, b+304, b+288)
		a = m.M
		v = cT
		goto e
	}
Y:
	if u != ay {
		*(*int64)(unsafe.Add(a, uint32(b)+808)) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+800)) = 0
		goto f
	}
	v = base.B2i32(base.I32_trunc_sat_f64_u(F) == base.I32_trunc_sat_f64_u(a5))
	goto e
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		az = 0
		goto Z
	}
	a7 = float64(4.294967296e+09)
	H = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), a7)), e)
	if base.F64_lt(H, float64(0)) != 0 {
		goto aa
	}
	a8 = H
ab:
	az = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a8))
Z:
	aA = az
	goto C
aa:
	a8 = base.F64_add(H, a7)
	goto ab
E:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		aC = 0
		goto ac
	}
	a9 = float64(4.294967296e+09)
	I = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), a9)), p)
	if base.F64_lt(I, float64(0)) != 0 {
		goto ad
	}
	ba = I
ae:
	aC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ba))
ac:
	aD = aC
	goto F
ad:
	ba = base.F64_add(I, a9)
	goto ae
g:
	bd = *(*float64)(unsafe.Add(a, uint32(c)+3352))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3360)))
	cX = base.B2i32(z != 1)
	if z != 1 {
		goto af
	}
	if base.F64_eq(bd, float64(4)) != 0 {
		goto ag
	}
af:
	if z != 1 {
		goto c
	}
	if base.F64_ne(bd, float64(3)) != 0 {
		goto c
	}
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ac
	be = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = be
	if ac == 1 {
		f = be
		goto ah
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cd
	Fn1001(m, b+848, b+224)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	di = *(*float64)(unsafe.Add(a, uint32(b)+848))
	f = di
ah:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto ai
	}
	aF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
aj:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	if cZ != 1 {
		goto c
	}
	dj = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	if base.F64_ne(dj, base.F64_convert_i32_u(aF&62914560)) != 0 {
		goto c
	}
	dk = *(*float64)(unsafe.Add(a, uint32(c)+2328))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dk
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = t
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2336)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	ce = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ce
	Fn1693(m, b+736, b+208, b+192)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bh = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bh
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = base.I64_extend_i32_u(aG) & 255
	cf = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if cf == 1 {
		aH = b + 736
		goto ak
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ch
	Fn1001(m, b+848, b+176)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aH = b + 848
ak:
	dl = *(*float64)(unsafe.Add(a, uint32(aH)))
	if aG&255 == 1 {
		bi = bh
		goto al
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cj
	Fn1001(m, b+832, b+160)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	dm = *(*float64)(unsafe.Add(a, uint32(b)+832))
	bi = dm
al:
	if base.F64_lt(base.F64_sub(dl, bi), float64(300)) == 0 {
		goto c
	}
ag:
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2544)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ae
	bj = *(*float64)(unsafe.Add(a, uint32(c)+2536))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bj
	if ae == 1 {
		g = bj
		goto am
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cl
	Fn1001(m, b+848, b+144)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	dn = *(*float64)(unsafe.Add(a, uint32(b)+848))
	g = dn
am:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto an
	}
	aJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
ao:
	if aJ&2 != 0 {
		goto ap
	}
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = af
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ag
	cm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cm
	Fn82(m, b+848, l1, b+96, b+80)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
h:
	Q = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	R = *(*float64)(unsafe.Add(a, uint32(c)+3528))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3536)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = base.I64_extend_i32_u(x)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = base.I64_extend_i32_u(w) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = Q
	if x != 1 {
		goto aq
	}
	if w&255 != 1 {
		goto b
	}
	if base.F64_eq(R, Q) != 0 {
		goto d
	}
	goto b
G:
	if y == 0 {
		goto b
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cb
	cW = Fn2487(m, b+240)
	a = m.M
	if cW == 0 {
		goto b
	}
	goto g
c:
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ai
	br = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = br
	if ai == 1 {
		i = br
		goto ar
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ct
	Fn1001(m, b+848, b+64)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	dp = *(*float64)(unsafe.Add(a, uint32(b)+848))
	i = dp
ar:
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto as
	}
	aQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
at:
	if s == 1 {
		aR = l6
		goto au
	}
	cu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cv
	Fn1001(m, b+832, b+48)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	aR = b + 832
au:
	r = *(*float64)(unsafe.Add(a, uint32(aR)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto av
	}
	aT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
aw:
	da = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = uint8(da)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = base.F64_convert_i32_s(aT | aQ)
	goto h
ai:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		aE = 0
		goto ax
	}
	bf = float64(4.294967296e+09)
	J = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), bf)), f)
	if base.F64_lt(J, float64(0)) != 0 {
		goto ay
	}
	bg = J
az:
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bg))
ax:
	aF = aE
	goto aj
ay:
	bg = base.F64_add(J, bf)
	goto az
an:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		aI = 0
		goto aA
	}
	bk = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), bk)), g)
	if base.F64_lt(K, float64(0)) != 0 {
		goto aB
	}
	bl = K
aC:
	aI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bl))
aA:
	aJ = aI
	goto ao
aB:
	bl = base.F64_add(K, bk)
	goto aC
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = G
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ah
	bm = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bm
	if ah == 1 {
		h = bm
		goto aD
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cp
	Fn1001(m, b+848, b+128)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	do = *(*float64)(unsafe.Add(a, uint32(b)+848))
	h = do
aD:
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto aE
	}
	aL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
aF:
	if s == 1 {
		aM = l6
		goto aG
	}
	cq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cr
	Fn1001(m, b+832, b+112)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	aM = b + 832
aG:
	q = *(*float64)(unsafe.Add(a, uint32(aM)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto aH
	}
	aO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
aI:
	c7 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = uint8(c7)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = base.F64_convert_i32_s(aO | aL)
	goto h
aE:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		aK = 0
		goto aJ
	}
	bn = float64(4.294967296e+09)
	L = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), bn)), h)
	if base.F64_lt(L, float64(0)) != 0 {
		goto aK
	}
	bo = L
aL:
	aK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bo))
aJ:
	aL = aK
	goto aF
aK:
	bo = base.F64_add(L, bn)
	goto aL
aH:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		aN = 0
		goto aM
	}
	bp = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), bp)), q)
	if base.F64_lt(N, float64(0)) != 0 {
		goto aN
	}
	bq = N
aO:
	aN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bq))
aM:
	aO = aN
	goto aI
aN:
	bq = base.F64_add(N, bp)
	goto aO
as:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		aP = 0
		goto aP
	}
	bs = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), bs)), i)
	if base.F64_lt(O, float64(0)) != 0 {
		goto aQ
	}
	bt = O
aR:
	aP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bt))
aP:
	aQ = aP
	goto at
aQ:
	bt = base.F64_add(O, bs)
	goto aR
av:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		aS = 0
		goto aS
	}
	bu = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), bu)), r)
	if base.F64_lt(P, float64(0)) != 0 {
		goto aT
	}
	bv = P
aU:
	aS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bv))
aS:
	aT = aS
	goto aw
aT:
	bv = base.F64_add(P, bu)
	goto aU
d:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = G
	dc = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3536)) = uint8(dc)
	*(*int64)(unsafe.Add(a, uint32(c)+3528)) = 0
	goto b
aq:
	if x&127 != 67 {
		goto aV
	}
	if w&127 == 67 {
		goto aW
	}
aV:
	if x != w&255 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(R) == base.I32_trunc_sat_f64_u(Q) {
		goto d
	}
	goto b
aW:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cz
	db = Fn2594(m, b+32, b+16)
	a = m.M
	if db == 0 {
		goto b
	}
	goto d
H:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	goto I
}
func Fn713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) {
	a := m.M
	var f, O, a7, P, e, Q, R, S, T, a8, a9, ba, bb, bc, bd, be int64
	var bf, U, V, W, X, bg, z, Y, Z, aa, ab, bh, A, ac, ad, ae int64
	var af, bi, B, ag, ah, ai, aj, bj, C, ak, al, am, an, bk, D, ao int64
	var ap, aq, ar, bl, E, as, at, au, av, bm, F, aw, ax, ay, az, bn int64
	var G, aA, aB, aC, aD, bo, H, aE, aF, bp, bq, r, s, aG, aH, br int64
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, aI, bF, bG int64
	var bH, bI, bJ, bK, aJ, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, bY, aK, bZ, b0, b1, b2, b3, b4, aL, b5, b6, b7, b8, b9 int64
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, aM, ck, cl, cm, cn, co int64
	var cp, cq, cr, cs, ct, cu int64
	var cv, b, I, aN, g, J, cw, c, aO, cx, aP, K, cy, cz, cA, cB int32
	var cC, cD, cE, aQ, cF, aR, aS, L, t, cG, cH, cI, cJ, u, cK, cL int32
	var v, aT, aU, aV, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, aW, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, aX int32
	var dc, aY, aZ, N, w, dd, de, df, dg, x, dh, di, y, a0, a1, a2 int32
	var d, dj, a3, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, dx, dy, a4, a5, h, i, j, k, l, n, o, p, q, dz, a6 float64
	var dA, dB, dC, dD, dE, dF float64
	f = 0
	cv = m.G0
	b = cv - 752
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = I + l1
	dw = *(*float64)(unsafe.Add(a, uint32(aN)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = dw
	O = int64(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = O
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a7
	g = b + 656
	J = b + 488
	cw = m.G0
	c = cw - 48
	m.G0 = c
	aO = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if aO == 6 {
		goto y
	}
	if aO != 33 {
		goto z
	}
	cx = 0
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	dx = *(*float64)(unsafe.Add(a, uint32(J)))
	K = aP + base.I32_trunc_sat_f64_u(dx)
	cy = *(*int32)(unsafe.Add(a, uint32(K)))
	if cy == cx {
		goto A
	}
	cz = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if cz != 0 {
		goto B
	}
A:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = P
b:
	R = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(c))) = S
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = R
	Fn1221(m, g, c)
	a = m.M
l:
	m.G0 = c + 48
	T = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(T+-1) {
		goto C
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	a5 = float64(0)
	if base.F64_gt(a4, a5)|base.F64_lt(a4, a5) == 1 {
		goto m
	}
n:
	Fn2501(m, 42, 68104)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	dy = *(*float64)(unsafe.Add(a, uint32(J)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB+base.I32_trunc_sat_f64_u(dy))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+uint32(_consts[21]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(cD)>>4) & 1)
	goto l
z:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto l
B:
	cA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	e = *(*int64)(unsafe.Add(a, uint32(aP+cA)))
	if e == 0 {
		Q = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = Q
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = Q
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		Fn2482(m, c+32, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
m:
	aQ = b + 704
	cF = 32
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[17]))))
	L = aR * 12
	t = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[18])))
	cG = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[19])))
	if uint32(cG) <= uint32(t) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[18]))) = t + aS
	cH = *(*int32)(unsafe.Add(a, _consts[20]))
	cI = 7
	*(*uint8)(unsafe.Add(a, uint32(cH+int32(uint32(t)>>4)))) = uint8(cI)
	u = t
E:
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aQ))) = base.F64_convert_i32_u(u)
	cK = 0
	cL = *(*int32)(unsafe.Add(a, _consts[0]))
	v = cL + u
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(cF)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(cK)
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = 65536
	aT = u + 16
	aU = 2147483647
	if uint32(aT) < uint32(aU) {
		goto F
	}
	aV = aU
G:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aV
	ba = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bb
	Fn2612(m, b+688, b+456, 328, 1312928)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bf
	Fn1148(m, b+640, b+440, b+424)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto c
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto H
	}
	W = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(W) {
		goto I
	}
	X = W
J:
	z = X
o:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = z
	i = *(*float64)(unsafe.Add(a, uint32(l3)))
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Z = Y + -1
	if 3 < uint64(Z) {
		goto d
	}
	switch base.I32_wrap_i64(Z) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto K
	}
	aa = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(aa) {
		goto L
	}
	ab = aa
M:
	A = ab
p:
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = A
	j = *(*float64)(unsafe.Add(a, uint32(l4)))
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ad = ac + -1
	if 3 < uint64(ad) {
		goto e
	}
	switch base.I32_wrap_i64(ad) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto N
	}
	ae = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(ae) {
		goto O
	}
	af = ae
P:
	B = af
q:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = B
	k = *(*float64)(unsafe.Add(a, uint32(l8)))
	ag = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	ah = ag + -1
	if 3 < uint64(ah) {
		goto f
	}
	switch base.I32_wrap_i64(ah) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto Q
	}
	ai = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(ai) {
		goto R
	}
	aj = ai
S:
	C = aj
r:
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = C
	l = *(*float64)(unsafe.Add(a, uint32(l10)))
	ak = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	al = ak + -1
	if 3 < uint64(al) {
		goto g
	}
	switch base.I32_wrap_i64(al) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto T
	}
	am = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(am) {
		goto U
	}
	an = am
V:
	D = an
s:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = D
	n = *(*float64)(unsafe.Add(a, uint32(l11)))
	ao = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	ap = ao + -1
	if 3 < uint64(ap) {
		goto h
	}
	switch base.I32_wrap_i64(ap) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto W
	}
	aq = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(aq) {
		goto X
	}
	ar = aq
Y:
	E = ar
t:
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = E
	o = *(*float64)(unsafe.Add(a, uint32(l12)))
	as = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	at = as + -1
	if 3 < uint64(at) {
		goto i
	}
	switch base.I32_wrap_i64(at) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto Z
	}
	au = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(au) {
		goto aa
	}
	av = au
ab:
	F = av
u:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = F
	p = *(*float64)(unsafe.Add(a, uint32(l13)))
	aw = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	ax = aw + -1
	if 3 < uint64(ax) {
		goto j
	}
	switch base.I32_wrap_i64(ax) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto ac
	}
	ay = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(ay) {
		goto ad
	}
	az = ay
ae:
	G = az
v:
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = G
	q = *(*float64)(unsafe.Add(a, uint32(l9)))
	aA = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	aB = aA + -1
	if 3 < uint64(aB) {
		goto k
	}
	switch base.I32_wrap_i64(aB) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto af
	}
	aC = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(aC) {
		goto ag
	}
	aD = aC
ah:
	H = aD
w:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = H
	aE = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aF
	bp = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aF
	Fn1718(m, l2, b+408, b+392, b+376, 9, b+568)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4607182418800017408
	cY = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if cY == 2 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = 0
x:
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = r
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = r
	aG = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bs
	Fn755(m, l7, l1, b+360, b+344, b+328, b+312)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c0 == 0 {
		goto aj
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bw
	Fn1531(m, b+736, b+296, 69792, b+280, 1313000, 1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if c2 == 0 {
		goto ak
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bA
	Fn1531(m, b+640, b+264, 87856, b+248, 1313072, 1)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bC
	Fn684(m, l3, l1)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bE
	Fn2612(m, b+640, b+232, 99432, 1313144)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aI
	bF = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bF
	if base.I32_wrap_i64(aI) != 1 {
		goto al
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bH
am:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	dA = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_add(dA, float64(1))
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bK
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aJ
	if base.I32_wrap_i64(aJ) == 0 {
		goto an
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bO
	Fn1531(m, b+640, b+200, 99432, b+184, 1313216, 1)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bU
	Fn1531(m, b+640, b+168, 99416, b+152, 1313288, 1)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bY
	Fn2612(m, b+640, b+136, 99432, 1313360)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aK
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bZ
	if base.I32_wrap_i64(aK) != 1 {
		goto ao
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b1
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	dB = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_add(dB, float64(1))
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b4
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aL
	if base.I32_wrap_i64(aL) == 0 {
		goto aq
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b8
	Fn1531(m, b+640, b+104, 99432, b+88, 1313432, 1)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cg
	aX = b + 672
	dc = 3
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(aY<<1)+uint32(_consts[17]))))
	N = aY * 12
	w = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[18])))
	dd = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[19])))
	if uint32(dd) <= uint32(w) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[18]))) = w + aZ
	de = *(*int32)(unsafe.Add(a, _consts[20]))
	df = 7
	*(*uint8)(unsafe.Add(a, uint32(de+int32(uint32(w)>>4)))) = uint8(df)
	x = w
as:
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aX))) = base.F64_convert_i32_u(x)
	dh = 0
	di = *(*int32)(unsafe.Add(a, _consts[0]))
	y = di + x
	*(*uint16)(unsafe.Add(a, uint32(y)+2)) = uint16(dc)
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(dh)
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = 65536
	a0 = x + 16
	a1 = 2147483647
	if uint32(a0) < uint32(a1) {
		goto at
	}
	a2 = a1
au:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = a2
	dC = *(*float64)(unsafe.Add(a, uint32(b)+672))
	d = I + base.I32_trunc_sat_f64_u(dC)
	dD = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = dD
	ch = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ch)
	dE = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = dE
	ci = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ci)
	dF = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = dF
	cj = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(cj)
	dj = 3
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(dj)
	a3 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[39])))
	if a3 != 0 {
		goto av
	}
	dk = Fn2581(m, 105704)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+504)) = base.F64_convert_i32_u(dk)
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	ck = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cm
	Fn1456(m, b+640, b+72, 1068560, b+56)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
aw:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if dn == 0 {
		goto ax
	}
	cn = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cq
	Fn1531(m, b+640, b+40, 87936, b+24, 1313504, 1)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cs
	Fn687(m, b+640, b+8)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cu
	m.G0 = b + 752
	return
C:
	if T == 0 {
		goto n
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a9
	cE = Fn2487(m, b+472)
	a = m.M
	if cE == 0 {
		goto n
	}
	goto m
D:
	cJ = Fn2503(m, aS, 7)
	a = m.M
	u = cJ
	goto E
F:
	aV = aT
	goto G
a:
	return
c:
	z = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto o
H:
	if base.F64_ge(h, float64(0)) == 0 {
		goto ay
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto c
	}
ay:
	bg = Fn2603(m, h)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	z = bg
	goto o
I:
	X = 9221120237041090560
	goto J
d:
	A = Y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto p
K:
	if base.F64_ge(i, float64(0)) == 0 {
		goto az
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto d
	}
az:
	bh = Fn2603(m, i)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	A = bh
	goto p
L:
	ab = 9221120237041090560
	goto M
e:
	B = ac<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto q
N:
	if base.F64_ge(j, float64(0)) == 0 {
		goto aA
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto e
	}
aA:
	bi = Fn2603(m, j)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	B = bi
	goto q
O:
	af = 9221120237041090560
	goto P
f:
	C = ag<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto r
Q:
	if base.F64_ge(k, float64(0)) == 0 {
		goto aB
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto f
	}
aB:
	bj = Fn2603(m, k)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	C = bj
	goto r
R:
	aj = 9221120237041090560
	goto S
g:
	D = ak<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto s
T:
	if base.F64_ge(l, float64(0)) == 0 {
		goto aC
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto g
	}
aC:
	bk = Fn2603(m, l)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	D = bk
	goto s
U:
	an = 9221120237041090560
	goto V
h:
	E = ao<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto t
W:
	if base.F64_ge(n, float64(0)) == 0 {
		goto aD
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto h
	}
aD:
	bl = Fn2603(m, n)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	E = bl
	goto t
X:
	ar = 9221120237041090560
	goto Y
i:
	F = as<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto u
Z:
	if base.F64_ge(o, float64(0)) == 0 {
		goto aE
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto i
	}
aE:
	bm = Fn2603(m, o)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	F = bm
	goto u
aa:
	av = 9221120237041090560
	goto ab
j:
	G = aw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto v
ac:
	if base.F64_ge(p, float64(0)) == 0 {
		goto aF
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto j
	}
aF:
	bn = Fn2603(m, p)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	G = bn
	goto v
ad:
	az = 9221120237041090560
	goto ae
k:
	H = aA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto w
af:
	if base.F64_ge(q, float64(0)) == 0 {
		goto aG
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto k
	}
aG:
	bo = Fn2603(m, q)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	H = bo
	goto w
ag:
	aD = 9221120237041090560
	goto ah
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 2
	dz = *(*float64)(unsafe.Add(a, uint32(l7)))
	aW = base.I32_trunc_sat_f64_u(dz)
	if aW == 1 {
		goto aH
	}
	a6 = float64(0)
aI:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = a6
	if aW != 1 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4627730092099895296
	goto x
aH:
	a6 = float64(1)
	goto aI
ax:
	Fn2501(m, 42, 67560)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn2501(m, 42, 67560)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn2501(m, 42, 67560)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn2501(m, 42, 67560)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn2501(m, 42, 67560)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bJ
	Fn989(m, b+640, b+216)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto am
ao:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b3
	Fn989(m, b+640, b+120)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto ap
ar:
	dg = Fn2503(m, aZ, 7)
	a = m.M
	x = dg
	goto as
at:
	a2 = a0
	goto au
av:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(a3)
	goto aw
}
func Fn1120(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, aV, aW, C, j, aX, aY, aZ, a0, V, W, X, Y, t, k, Z int64
	var a1, a2, a3, aa, a4, a5, D, E, a6, a7, a8, ab, a9, ba, bb, F int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, l, ac, bo, bp int64
	var bq, ad, br, bs, bt, G, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, bG, bH, bI, ae, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int64
	var bT, bU, af, bV, bW, bX, bY, bZ, ag, b0, b1, b2 int64
	var b3, b, H, b4, b5, q, ah, b6, ai, aj, b7, b8, b9, h, ca, cb int32
	var cc, ak, cd, al, ce, I, am, J, an, ao, ap, cf, aq, ar, w, K int32
	var as, cg, L, ch, ci, cj, ck, cl, at, au, n, f, x, av, aw, N int32
	var o, ax, r, cm, cn, co, ay, cp, y, cq, cr, az, aA, aB, cs, ct int32
	var cu, aC, p, aD, aE, aF, u, g, cv, cw, cx, aG, s, cy, cz, cA int32
	var aH, cB, cC, cD, aI, z, cE, cF, aJ, A, cG, cH, aK, O, cI, cJ int32
	var cK, aL, P, cL, cM, cN int32
	var cO, Q, cP, R, cQ, aM, i, S, cR, e, aN, B, T, cS, aO, aP float64
	var aQ, cT, d, U, aR, cU, aS, aT, v, aU float64
	c = 0
	b3 = m.G0
	b = b3 - 832
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aW
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if C == c {
		goto j
	}
	if C != 7 {
		goto w
	}
	cO = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cO) == 0 {
		goto j
	}
w:
	H = base.I32_wrap_i64(C)
	if uint32(H+-1) < 2 {
		goto k
	}
	if H == 195 {
		goto k
	}
	if H != 67 {
		goto x
	}
k:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aY
	Fn1365(m, b+640, b+544, b+528, b+512)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
y:
	V = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = W
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = X
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Y
	Fn1220(m, l0, b+496, b+480)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != 72 {
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	b6 = *(*int32)(unsafe.Add(a, uint32(ah+base.I32_trunc_sat_f64_u(Q))+12))
	n = b6
	f = ah
b:
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+784))
	x = f + base.I32_trunc_sat_f64_u(cQ)
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if 0 <= av {
		goto A
	}
	aU = float64(0)
B:
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = aU
	b0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b))) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	Fn1506(m, b+816, b+16, b)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	m.G0 = b + 832
	return
j:
	Fn2501(m, 42, 5200)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a0
	goto y
a:
	return
z:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[40]))
	if aj == 0 {
		b7 = 0
		b8 = *(*int32)(unsafe.Add(a, _consts[0]))
		n = b7
		f = b8
		goto b
	}
	b9 = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	ca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>3)&28)+uint32(_consts[41])))
	if int32(uint32(ca)>>(uint(q)%32))&1 == b9 {
		n = ai
		f = h
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(h+aj)))
	if cb == 0 {
		n = ai
		f = h
		goto b
	}
	cc = 0
	ak = *(*int32)(unsafe.Add(a, _consts[42]))
	if ak != 0 {
		al = ak
		goto C
	}
	Fn1222(m, b+816)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, _consts[42]))
	al = cd
C:
	ce = *(*int32)(unsafe.Add(a, _consts[43]))
	I = base.I32_trunc_sat_f64_u(Q)
	am = 2147483647
	if uint32(I) < uint32(am) {
		goto D
	}
	J = am
E:
	an = (int32(uint32(J)>>16) ^ J) * 2146121005
	ao = (ce + -1) & (int32(uint32(an)>>15) ^ q ^ an)
	ap = *(*int32)(unsafe.Add(a, uint32(h+al+ao<<2)))
	if ap == 0 {
		n = cc
		f = h
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, _consts[40]))
	aq = ap
	ar = ao
	w = cf
F:
	K = h + w + aq<<4
	t = *(*int64)(unsafe.Add(a, uint32(K+-8)))
	if 18444492273895866367 < uint64(t) {
		goto G
	}
	L = w
	R = base.F64_reinterpret_i64(t)
l:
	if base.I32_trunc_sat_f64_u(R) != I {
		goto m
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(K+4))))
	if q != ch {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(K)))
	n = ci
	f = h
	goto b
D:
	J = I
	goto E
H:
	n = cj
	f = h
	goto b
G:
	if t&4398046511104 != 0 {
		as = b + 816
		*(*int64)(unsafe.Add(a, uint32(as)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(as))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		cg = *(*int32)(unsafe.Add(a, _consts[40]))
		cP = *(*float64)(unsafe.Add(a, uint32(b)+816))
		L = cg
		R = cP
		goto l
	}
	L = w
	R = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto l
m:
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[42]))
	cl = *(*int32)(unsafe.Add(a, _consts[43]))
	at = (cl + -1) & (ar + 1)
	au = *(*int32)(unsafe.Add(a, uint32(h+ck+at<<2)))
	if au != 0 {
		aq = au
		ar = at
		w = L
		goto F
	}
	goto H
I:
	Fn2501(m, 42, 37152)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aw = base.B2i32(q != 72) | base.B2i32(n != 0)
	N = base.I32_trunc_sat_f64_u(Q)
	aM = base.F64_convert_i32_u(N)
	o = -1
	i = float64(0)
J:
	if o != -1 {
		goto K
	}
	y = b + 768
n:
	D = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = D
	E = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = D
	Fn1170(m, b+816, b+432)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cR = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.F64_eq(cR, float64(0)) != 0 {
		goto L
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a7
	Fn1122(m, b+816, b+368)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+816))
	aN = base.F64_add(i, e)
	if base.F64_gt(aN, float64(9.007199254740991e+15)) != 0 {
		goto M
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	az = base.B2i32(a8&4294967295 != 72)
	if (base.F64_gt(aN, float64(4.294967295e+09))^-1|az|aw)&1 == 0 {
		goto N
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[44]))
	if ((base.F64_le(e, float64(2.147483647e+09))^-1)&base.B2i32(aB != aA)|az|aw)&1 == aA {
		goto O
	}
	if base.F64_gt(e, float64(0)) == 0 {
		v = i
		goto d
	}
	B = float64(0)
	T = i
P:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = B
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ab
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	bb = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bb
	Fn1123(m, b+816, b+128, b+112)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.F64_eq(cS, float64(0)) != 0 {
		goto Q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = B
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = F
	bc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	bg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bg
	Fn1124(m, b+656, b+96, b+80)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bm
	Fn1125(m, b+816, b+64, b+48, b+32)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
Q:
	aO = float64(1)
	aP = base.F64_add(T, aO)
	aQ = base.F64_add(B, aO)
	if base.F64_lt(aQ, e) != 0 {
		B = aQ
		T = aP
		goto P
	}
	v = aP
d:
	aL = o + 1
	if aL < o {
		goto R
	}
	P = aL
S:
	if P < av {
		o = P
		i = v
		goto J
	}
	aU = v
	goto B
K:
	S = base.F64_convert_i32_s(o)
	if -1 < o {
		r = o
		goto T
	}
	if base.F64_gt(S, float64(0)) != 0 {
		goto U
	}
	ax = 0
V:
	r = ax
T:
	if 2147483646 < uint32(r) {
		goto o
	}
	if base.F64_ne(S, base.F64_convert_i32_u(r)) != 0 {
		goto o
	}
	cm = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(cm) <= uint32(r) {
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(cn) <= uint32(r) {
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(x)+4))
	k = *(*int64)(unsafe.Add(a, uint32(f+co+r<<3)))
	if k == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(k) {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = k
f:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a5
	y = b + 720
	goto n
U:
	ax = -1
	goto V
e:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aa
	goto f
o:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = S
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Z
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Z
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a3
	Fn1121(m, b+720, b+464, b+448)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	y = b + 720
	goto n
W:
	if k&4398046511104 != 0 {
		ay = b + 816
		*(*int64)(unsafe.Add(a, uint32(ay)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ay))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto f
L:
	if base.F64_ge(i, float64(9.007199254740991e+15)) != 0 {
		goto I
	}
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = i
	bV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = af
	bY = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bZ
	Fn1125(m, b+816, b+416, b+400, b+384)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	v = base.F64_add(i, float64(1))
	goto d
M:
	Fn2501(m, 42, 37152)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn2501(m, 45, 37200)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 72
	cT = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aC = base.I32_trunc_sat_f64_u(cT)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(aC)
	p = f + aC
	if aB != 0 {
		goto X
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if base.F64_lt(e, base.F64_convert_i32_s(aD)) == 0 {
		u = aD
		goto p
	}
X:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto q
	}
	u = base.I32_trunc_sat_f64_s(e)
p:
	if u < 1 {
		aT = i
		goto Y
	}
	g = 0
	d = i
Z:
	cv = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(cv) <= uint32(g) {
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cw) <= uint32(g) {
		goto g
	}
	cx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bn = *(*int64)(unsafe.Add(a, uint32(f+cx+g<<3)))
	if bn == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = d
	U = base.F64_convert_i32_s(g)
	if -1 < g {
		s = g
		goto aa
	}
	if base.F64_gt(U, float64(0)) != 0 {
		goto ab
	}
	aG = 0
ac:
	s = aG
aa:
	if 2147483646 < uint32(s) {
		goto r
	}
	if base.F64_ne(U, base.F64_convert_i32_u(s)) != 0 {
		goto r
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(cy) <= uint32(s) {
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cz) <= uint32(s) {
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	l = *(*int64)(unsafe.Add(a, uint32(f+cA+s<<3)))
	if l == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(l) {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = l
i:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bK
ae:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto s
	}
	A = base.I32_trunc_sat_f64_u(d)
af:
	if 2147483646 < uint32(A) {
		goto t
	}
	if base.F64_ne(d, base.F64_convert_i32_u(A)) != 0 {
		goto t
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bM
	Fn2578(m, N, A, b+272)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bO
c:
	aS = base.F64_add(d, float64(1))
	aK = g + 1
	if aK < g {
		goto ag
	}
	O = aK
ah:
	if O < u {
		g = O
		d = aS
		goto Z
	}
	aT = aS
Y:
	v = base.F64_add(base.F64_sub(e, base.F64_convert_i32_s(u)), aT)
	goto d
q:
	if base.F64_lt(e, float64(0)) != 0 {
		goto ai
	}
	aE = 2147483647
aj:
	if base.F64_ne(e, e) != 0 {
		goto ak
	}
	aF = aE
al:
	u = aF
	goto p
ai:
	aE = -2147483648
	goto aj
ak:
	aF = 0
	goto al
h:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ae
	goto i
g:
	aR = base.F64_convert_i32_s(g)
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aR
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ad
	br = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	bt = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bt
	Fn1123(m, b+816, b+256, b+240)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.F64_eq(cU, float64(0)) != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = aM
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = G
	bu = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	bw = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = d
	Fn1121(m, b+816, b+224, b+208)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = by
	if base.F64_gt(d, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto u
	}
	z = base.I32_trunc_sat_f64_u(d)
am:
	if 2147483646 < uint32(z) {
		goto v
	}
	if base.F64_ne(d, base.F64_convert_i32_u(z)) != 0 {
		goto v
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bA
	Fn2578(m, N, z, b+144)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bC
	goto c
ab:
	aG = -1
	goto ac
r:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = U
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ac
	bo = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ac
	bq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bq
	Fn1121(m, b+688, b+352, b+336)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto ae
ad:
	if l&4398046511104 != 0 {
		aH = b + 816
		*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto i
u:
	if base.F64_gt(d, float64(0)) != 0 {
		goto an
	}
	aI = 0
ao:
	z = aI
	goto am
an:
	aI = -1
	goto ao
v:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bI
	Fn1126(m, b+672, b+192, b+176, b+160)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto c
s:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ap
	}
	aJ = 0
aq:
	A = aJ
	goto af
ap:
	aJ = -1
	goto aq
t:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bU
	Fn1126(m, b+672, b+320, b+304, b+288)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto c
ag:
	O = 2147483647
	goto ah
R:
	P = 2147483647
	goto S
}
func Fn1125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ar, bL, bM, as, bN, bO, bP, bQ, bR, bS, bT, bU, P, at, au, bV int64
	var bW, bX, g, bY, bZ, b0, b1, Q, av, b2, b3, R, aw, ax, b4, b5 int64
	var b6, h, b7, b8, b9, ca, ay, az, cb, cc, cd, ce, i, aA, cf, aB int64
	var cg, ch, ci, cj, aC, aD, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int64
	var cu, cv, aE, cw, cx, aF, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int64
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, aG int64
	var cW, b, cX, aH, aI, x, cY, cZ, c0, aJ, c1, aK, S, aL, d, y int32
	var T, aM, aN, aO, aP, U, j, aQ, V, aR, aS, aT, aU, z, W, k int32
	var aV, aW, aX, X, Y, aY, aZ, a0, a1, a2, c2, a3, c3, c4, Z, a4 int32
	var A, a5, c5, a6, aa, B, c6, a7, ab, a8, a9, l, ba, bb, n, bc int32
	var e, ac, c7, ad, o, bd, be, bf, bg, C, bh, c8, c9, bi, bj, p int32
	var ae, da, bk, db, bl, bm, dc, bn, D, dd, af, ag, E, bo, bp, de int32
	var F, ah, G, df, bq, q, br, bs, dg, bt, bu, dh, bv, ai, di, dj int32
	var bw, aj, bx, by, r, bz, dk, dl, ak, al, am, dm, bA, dn, f, s int32
	var bB, bC, H, an, ao, do, dp, dq, bD, I, dr, ds, bE, dt, du, dv int32
	var dw, dx, bF, J, dy, dz, dA, dB, bG, bH, K, dC, dD, dE, dF int32
	var dG, dH, t, ap, dI, L, dJ, aq, dK, N, bI, u, dL, v, dM, c float64
	var bJ, bK, dN, O, dO, w float64
	ar = 0
	cW = m.G0
	b = cW - 704
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ar
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cX != 72 {
		goto A
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bM
	Fn1507(m, b+640, b+480)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if as == 0 {
		goto B
	}
	if as != 7 {
		goto i
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.I32_trunc_sat_f64_u(dG) != 0 {
		goto i
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	dH = *(*float64)(unsafe.Add(a, uint32(l1)))
	aH = base.I32_trunc_sat_f64_u(dH)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(aH)
	t = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(t, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto j
	}
	x = base.I32_trunc_sat_f64_u(t)
C:
	if 2147483646 < uint32(x) {
		goto k
	}
	if base.F64_ne(t, base.F64_convert_i32_u(x)) != 0 {
		goto k
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bO
	Fn2578(m, aH, x, b)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
b:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	m.G0 = b + 704
	return
D:
	Fn2501(m, 42, 6160)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn2501(m, 42, 6112)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bI = *(*float64)(unsafe.Add(a, uint32(b)+624))
	bc = base.I32_trunc_sat_f64_u(bI)
	if bc == 0 {
		goto c
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+616))
	u = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bI
	cf = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cf
	Fn1504(m, b+688, b+416)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = e + bc
	c7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = c7 * 20
	o = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	bd = ad + o
	if base.I32_wrap_i64(i) != 5 {
		goto F
	}
	if ad < 1 {
		goto c
	}
	be = base.I32_trunc_sat_f64_u(u)
	bf = 2147483647
	if uint32(be) < uint32(bf) {
		goto G
	}
	bg = bf
H:
	C = o
I:
	bh = e + C
	c8 = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	if c8 != bg {
		goto J
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bh+18))))
	if c9&255 == 5 {
		f = C
		goto d
	}
J:
	bi = C + 20
	if bi < bd {
		C = bi
		goto I
	}
c:
	dM = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = base.I32_trunc_sat_f64_u(dM)
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto l
	}
	H = base.I32_trunc_sat_f64_s(c)
K:
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = an + s
	do = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(do) <= uint32(H) {
		goto g
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if uint32(dp) <= uint32(H) {
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cm = *(*int64)(unsafe.Add(a, uint32(an+dq+H<<3)))
	if cm == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(s)
	if base.F64_gt(c, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto m
	}
	I = base.I32_trunc_sat_f64_u(c)
L:
	if 2147483646 < uint32(I) {
		goto n
	}
	if base.F64_ne(c, base.F64_convert_i32_u(I)) != 0 {
		goto n
	}
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = co
	Fn2578(m, s, I, b+176)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto b
e:
	ba = (int32(uint32(l)>>15) ^ l) * -2048144777
	bb = (int32(uint32(ba)>>13) ^ ba) * -1028477379
	n = int32(uint32(bb)>>16) ^ bb
	goto f
M:
	Z = d + T
	if T < 4 {
		aa = 374761393
		B = d
		goto N
	}
	a4 = 374761393
	A = d
O:
	a5 = A + 4
	c5 = *(*int32)(unsafe.Add(a, uint32(y+4+A)))
	a6 = base.I32_rotl(c5*-1028477379+a4, int32(17)) * 668265263
	if A+8 <= Z {
		a4 = a6
		A = a5
		goto O
	}
	aa = a6
	B = a5
N:
	if Z == B {
		ab = aa
		goto P
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(y+B)+4))
	a7 = -1
	ab = base.I32_rotl(c6&int32(int64(a7<<(uint((Z-B)<<3)%32))^int64(a7))*-1028477379+aa, int32(17)) * 668265263
P:
	a8 = (int32(uint32(ab)>>15) ^ ab) * -2048144777
	a9 = (int32(uint32(a8)>>13) ^ a8) * -1028477379
	n = int32(uint32(a9)>>16) ^ a9
	goto f
A:
	aq = *(*float64)(unsafe.Add(a, uint32(l2)))
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(R) != 7 {
		h = R
		N = aq
		goto o
	}
	if base.I32_trunc_sat_f64_u(aq) == 0 {
		h = R
		N = aq
		goto o
	}
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aw
	ax = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ax
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aw
	Fn1127(m, b+672, b+576, b+560)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	dK = *(*float64)(unsafe.Add(a, uint32(b)+672))
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	h = b6
	N = dK
o:
	a3 = base.I32_wrap_i64(h)
	if a3 != 5 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = N
p:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = az
	cb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ay
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ce
	Fn1516(m, b+688, b+528, b+512, b+496, 14)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto b
i:
	ap = *(*float64)(unsafe.Add(a, uint32(l2)))
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(P) != 7 {
		g = P
		L = ap
		goto q
	}
	if base.I32_trunc_sat_f64_u(ap) == 0 {
		g = P
		L = ap
		goto q
	}
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = at
	au = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = au
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = at
	Fn1127(m, b+672, b+464, b+448)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	dI = *(*float64)(unsafe.Add(a, uint32(b)+672))
	bX = *(*int64)(unsafe.Add(a, uint32(b)+680))
	g = bX
	L = dI
q:
	aJ = base.I32_wrap_i64(g)
	if aJ != 5 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = L
r:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Q
	av = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = av
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Q
	aK = base.I32_wrap_i64(Q)
	if aK == 5 {
		n = 0
		goto f
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+592))
	S = base.I32_trunc_sat_f64_u(dJ)
	aL = 2147483647
	if uint32(S) < uint32(aL) {
		goto S
	}
	d = aL
T:
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*int32)(unsafe.Add(a, uint32(y+S)))
	if aK != 67 {
		goto M
	}
	aM = 1
	aN = T << (uint(aM) % 32)
	if aM <= aN {
		goto U
	}
	l = 374761393
	goto e
j:
	if base.F64_gt(t, float64(0)) != 0 {
		goto V
	}
	aI = 0
W:
	x = aI
	goto C
V:
	aI = -1
	goto W
k:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bU
	Fn1126(m, b+608, b+48, b+32, b+16)
	a = m.M
	cZ = m.ExcPending
	if cZ == 0 {
		goto b
	}
a:
	return
R:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = L
	if aJ&-129 == 67 {
		bY = *(*int64)(unsafe.Add(a, uint32(b)+696))
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = bY
		bZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = bZ
		goto r
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b1
	Fn982(m, b+672, b+432)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto r
S:
	d = S
	goto T
U:
	aO = aN + d
	aP = 0
	U = aP
	j = d + 2
	aQ = aP
	V = 374761393
X:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(y+j+2))))
	aS = int32(int64(aR&255<<(uint(U)%32)) | int64(aQ))
	aT = U + 8
	if aT != 32 {
		z = aT
		W = aS
		k = V
		goto Y
	}
	aU = 0
	z = aU
	W = aU
	k = base.I32_rotl(aS*-1028477379+V, int32(17)) * 668265263
Y:
	aV = int32(uint32(aR) >> 8)
	if aV == 0 {
		X = z
		Y = W
		goto Z
	}
	aW = int32(int64(aV<<(uint(z)%32)) | int64(W))
	aX = z + 8
	if aX == 32 {
		goto aa
	}
	X = aX
	Y = aW
Z:
	if aO <= j {
		goto ab
	}
	a0 = X
	a1 = Y
	a2 = k
ac:
	U = a0
	j = j + 2
	aQ = a1
	V = a2
	goto X
ab:
	if X == 0 {
		l = k
		goto e
	}
	l = base.I32_rotl(Y*-1028477379+k, int32(17)) * 668265263
	goto e
aa:
	aY = base.I32_rotl(aW*-1028477379+k, int32(17)) * 668265263
	aZ = 0
	if j < aO {
		a0 = aZ
		a1 = aZ
		a2 = aY
		goto ac
	}
	l = aY
	goto e
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = N
	if a3&-129 == 67 {
		b7 = *(*int64)(unsafe.Add(a, uint32(b)+696))
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = b7
		b8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = b8
		goto p
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ca
	Fn982(m, b+672, b+544)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto p
ad:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(e+f)+16)))
	if dA&2 == 0 {
		goto D
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cN
	Fn1135(m, b+688, b+320, b+304)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	dO = *(*float64)(unsafe.Add(a, uint32(l1)))
	bG = base.I32_trunc_sat_f64_u(dO)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(bG)
	w = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(w, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(w, float64(4.294967296e+09)) == 0 {
		goto s
	}
	K = base.I32_trunc_sat_f64_u(w)
ae:
	if 2147483646 < uint32(K) {
		goto t
	}
	if base.F64_ne(w, base.F64_convert_i32_u(K)) != 0 {
		goto t
	}
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cP
	Fn2578(m, bG, K, b+240)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto b
d:
	if f != 0 {
		goto ad
	}
	goto c
F:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if bj&8 != 0 {
		goto af
	}
	if ad < 1 {
		goto c
	}
	p = o
ag:
	ae = e + p
	da = *(*int32)(unsafe.Add(a, uint32(ae)))
	if da != n {
		goto ah
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if bk == base.I32_trunc_sat_f64_u(u) {
		f = p
		goto d
	}
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(ae+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(bk)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aB
	cg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ch
	db = Fn2594(m, b+352, b+336)
	a = m.M
	if db != 0 {
		f = p
		goto d
	}
ah:
	bl = p + 20
	if bl < bd {
		p = bl
		goto ag
	}
	goto c
G:
	bg = be
	goto H
af:
	if bj&32 == 0 {
		goto ai
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cj
	bm = b + 688
	dc = 0
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	dL = *(*float64)(unsafe.Add(a, uint32(b+400)))
	D = bn + base.I32_trunc_sat_f64_u(dL)
	dd = *(*int32)(unsafe.Add(a, uint32(D)+12))
	af = bn + dd
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+19)))
	E = ag & 31
	bo = *(*int32)(unsafe.Add(a, uint32(D)))
	bp = int32(1) << (uint(ag) % 32)
	if bp < 16 {
		F = dc
		goto u
	}
	if 15 < uint32(E) {
		goto aj
	}
	v = base.F64_convert_i32_u(int32(5) << (uint(E) % 32))
ak:
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto v
	}
	F = base.I32_trunc_sat_f64_s(v)
u:
	ah = int32(int64(af) + int64(int32(20)<<(uint(ag)%32)))
	if F == 0 {
		goto al
	}
	base.MemoryFill(m, ah, int32(0), F)
al:
	if bo < 1 {
		goto am
	}
	G = 0
an:
	df = *(*int32)(unsafe.Add(a, uint32(af+G*20)))
	bq = df
ao:
	q = bq & int32(int64(int32(2)<<(uint(E)%32))+int64(int32(-1)))
	if bp < 32769 {
		goto ap
	}
	br = 2
	bs = ah + int32(uint32(q)>>(uint(br)%32))*20 + q<<(uint(br)%32)&12
	dg = *(*int32)(unsafe.Add(a, uint32(bs)))
	if dg != 0 {
		goto w
	}
	bt = G + 1
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	ai = bt
aq:
	if ai != bo {
		G = ai
		goto an
	}
am:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(bm))) = aC
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = aC
	di = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	dj = di & 223
	*(*uint8)(unsafe.Add(a, uint32(D)+4)) = uint8(dj)
ai:
	bw = e + o
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+19)))
	bx = int32(int64(bw) + int64(int32(20)<<(uint(aj)%32)))
	by = n
ar:
	r = by & int32(int64(int32(2)<<(uint(aj)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aj)%32) < 32769 {
		goto as
	}
	bz = 2
	dk = *(*int32)(unsafe.Add(a, uint32(bx+int32(uint32(r)>>(uint(bz)%32))*20+r<<(uint(bz)%32)&12)))
	ak = dk
at:
	if ak == 0 {
		goto c
	}
	al = o + -20 + ak*20
	am = e + al
	dm = *(*int32)(unsafe.Add(a, uint32(am)))
	if dm != n {
		goto au
	}
	bA = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if bA == base.I32_trunc_sat_f64_u(u) {
		f = al
		goto d
	}
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(am)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(bA)
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aD
	ck = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cl
	dn = Fn2594(m, b+384, b+368)
	a = m.M
	if dn != 0 {
		f = al
		goto d
	}
au:
	by = r + 1
	goto ar
v:
	de = Fn2490(m, v)
	a = m.M
	F = de
	goto u
aj:
	v = base.F64_convert_i32_s(int32(10) << (uint(E) % 32))
	goto ak
av:
	bv = G + 1
	*(*uint16)(unsafe.Add(a, uint32(bu))) = uint16(bv)
	ai = bv
	goto aq
w:
	bq = q + 1
	goto ao
ap:
	bu = ah + q>>3*20 + q<<1&14
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	if dh == 0 {
		goto av
	}
	goto w
as:
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(bx+r>>3*20+r<<1&14))))
	ak = dl
	goto at
l:
	if base.F64_lt(c, float64(0)) != 0 {
		goto aw
	}
	bB = 2147483647
ax:
	if base.F64_ne(c, c) != 0 {
		goto ay
	}
	bC = bB
az:
	H = bC
	goto K
aw:
	bB = -2147483648
	goto ax
ay:
	bC = 0
	goto az
g:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cv
	aE = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aE
	bE = base.I32_wrap_i64(aE)
	if bE == 7 {
		goto x
	}
	if bE != 33 {
		goto aA
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cx
	Fn1245(m, b+688, b+160)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(aF+-1) {
		goto aB
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+688))
	bK = float64(0)
	O = base.F64_convert_i32_u(base.F64_gt(bJ, bK) | base.F64_lt(bJ, bK) ^ 1)
h:
	if base.F64_ne(O, float64(0)) != 0 {
		goto E
	}
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(s)
	if base.F64_gt(c, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto y
	}
	J = base.I32_trunc_sat_f64_u(c)
aD:
	if 2147483646 < uint32(J) {
		goto z
	}
	if base.F64_ne(c, base.F64_convert_i32_u(J)) != 0 {
		goto z
	}
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	Fn2578(m, s, J, b+64)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto b
m:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aE
	}
	bD = 0
aF:
	I = bD
	goto L
aE:
	bD = -1
	goto aF
n:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cu
	Fn1126(m, b+608, b+224, b+208, b+192)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto b
x:
	dN = *(*float64)(unsafe.Add(a, uint32(b)+672))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(an+base.I32_trunc_sat_f64_u(dN))+4)))
	O = base.F64_convert_i32_u(dx & 1)
	goto h
aA:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cB
	Fn1129(m, b+672, b+128)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if dw != 7 {
		goto aC
	}
	goto x
aB:
	if base.B2i32(aF == 0) != 0 {
		O = base.F64_convert_i32_u(int32(1))
		goto h
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cz
	du = Fn2487(m, b+144)
	a = m.M
	O = base.F64_convert_i32_u(base.B2i32(du == 0))
	goto h
y:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aG
	}
	bF = 0
aH:
	J = bF
	goto aD
aG:
	bF = -1
	goto aH
z:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cJ
	Fn1126(m, b+608, b+112, b+96, b+80)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto b
s:
	if base.F64_gt(w, float64(0)) != 0 {
		goto aI
	}
	bH = 0
aJ:
	K = bH
	goto ae
aI:
	bH = -1
	goto aJ
t:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cV
	Fn1126(m, b+608, b+288, b+272, b+256)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, aa, ab, bN, bO, ac, bP, bQ, bR, bS, bT, bU, ad, i, ae, af int64
	var ag, bV, C, bW, bX, ah, ai, bY, bZ, b0, u, b1, D, b2, b3, b4 int64
	var b5, b6, b7, b8, b9, ca, aj, ak, cb, cc, al, am, cd, ce, cf, cg int64
	var an, ao, ch, ci, ap, aq, cj, ck, ar, cl, as, at, cm, cn, au, co int64
	var cp, cq, cr, cs, av, aw, ct, cu, ax, ay, cv, cw, cx, cy, cz, cA int64
	var cB, cC, az, cD, aA, aB, aC, cE, aD, aE, aF, cF, aG, aH, cG, cH int64
	var cI, b, aI, aJ, E, v, cJ, cK, cL, cM, d, cN, w, aK, aL, cO int32
	var aM, cP, aN, aO, cQ, aP, c, g, cR, aQ, cS, aR, aS, cT, cU, cV int32
	var aT, cW, aU, aV, cX, cY, cZ, c0, aW, c1, aX, aY, c2, c3, n, F int32
	var c4, e, aZ, c5, a0, G, c6, c7, c8, c9, da, db, dc, dd, de, df int32
	var a1, dg, a2, a3, dh, di, dj, dk, dl, a4, H, dm, h, dn, a5, a6 int32
	var a7, a8, do, dp, dq, dr, ds, dt, du, dv, I, dw, j, dx, a9, ba int32
	var bb, bc, dy, dz, dA, bd, J, be, x, bf, dB, bg, bh, K, L, dC int32
	var bi, N, bj, bk, bl, O, o, P, p, bm, bn, q, Q, dD, bo, dE int32
	var bp, R, S, y, bq, br, bs, z, T, A, dF, bt, r, bu, bv, dG int32
	var bw, bx, dH, by, U, dI, dJ, bz, V, bA, bB, s, bC, dK, dL, W int32
	var X, Y, dM, bD, dN, t, bE, dO, dP, dQ, dR int32
	var dS, bF, dT, bG, dU, dV, dW, dX, dY, bH, dZ, d0, d1, d2, l, Z float64
	var bI, bJ, B, bK, bL, bM, k float64
	_ = dk
	f = 0
	cI = m.G0
	b = cI - 768
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[17]))))
	E = aI * 12
	v = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[18])))
	cJ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[19])))
	if uint32(cJ) <= uint32(v) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[18]))) = v + aJ
	cK = *(*int32)(unsafe.Add(a, _consts[20]))
	cL = 37
	*(*uint8)(unsafe.Add(a, uint32(cK+int32(uint32(v)>>4)))) = uint8(cL)
	d = v
p:
	cN = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cN+d))) = 0
	w = d + 32
	aK = 0
q:
	aL = 0
	cO = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = cO + w
	*(*uint8)(unsafe.Add(a, uint32(aM+-16))) = uint8(aL)
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(aM+-24))) = aa
	cP = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = cP + w
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(aL)
	*(*int64)(unsafe.Add(a, uint32(aN+-8))) = aa
	aO = aK + 2
	if 4 != aO {
		w = w + 32
		aK = aO
		goto q
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cQ+d)+4)) = 4
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aP == 6 {
		goto r
	}
	if aP != 33 {
		goto s
	}
r:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	g = c + d
	dS = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = dS
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(ab)
	if uint32(base.I32_wrap_i64(ab)) < 3 {
		goto e
	}
	cR = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[13]))
	if aQ == cR {
		goto e
	}
	if uint32(d) < uint32(aQ) {
		goto t
	}
	cS = *(*int32)(unsafe.Add(a, _consts[14]))
	aR = int32(uint32(d) >> 5)
	aS = cS + aR&134217472 + aR&224
	bN = *(*int64)(unsafe.Add(a, uint32(aS)))
	bO = *(*int64)(unsafe.Add(a, uint32(aS)+16))
	if bN&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(bO^-1) == 0 {
		goto e
	}
t:
	cT = *(*int32)(unsafe.Add(a, _consts[15]))
	cU = 1
	*(*uint8)(unsafe.Add(a, uint32(cT+int32(uint32(d)>>9)))) = uint8(cU)
e:
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(ac)
	bF = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = bF
	if uint32(base.I32_wrap_i64(ac)) < 3 {
		goto f
	}
	cV = 0
	aT = *(*int32)(unsafe.Add(a, _consts[13]))
	if aT == cV {
		goto f
	}
	if uint32(d) < uint32(aT) {
		goto u
	}
	cW = *(*int32)(unsafe.Add(a, _consts[14]))
	aU = int32(uint32(d) >> 5)
	aV = cW + aU&134217472 + aU&224
	bP = *(*int64)(unsafe.Add(a, uint32(aV)))
	bQ = *(*int64)(unsafe.Add(a, uint32(aV)+16))
	if bP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(bQ^-1) == 0 {
		goto f
	}
u:
	cX = *(*int32)(unsafe.Add(a, _consts[15]))
	cY = 1
	*(*uint8)(unsafe.Add(a, uint32(cX+int32(uint32(d)>>9)))) = uint8(cY)
f:
	cZ = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(cZ)
	dT = *(*float64)(unsafe.Add(a, uint32(l1)))
	bG = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dT))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bG
	c0 = 0
	aW = *(*int32)(unsafe.Add(a, _consts[13]))
	if aW == c0 {
		goto h
	}
	if uint32(d) < uint32(aW) {
		goto v
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[14]))
	aX = int32(uint32(d) >> 5)
	aY = c1 + aX&134217472 + aX&224
	bR = *(*int64)(unsafe.Add(a, uint32(aY)))
	bS = *(*int64)(unsafe.Add(a, uint32(aY)+16))
	if bR&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(bS^-1) == 0 {
		goto h
	}
v:
	c2 = *(*int32)(unsafe.Add(a, _consts[15]))
	c3 = 1
	*(*uint8)(unsafe.Add(a, uint32(c2+int32(uint32(d)>>9)))) = uint8(c3)
h:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bU
	n = b + 752
	F = b + 480
	c4 = m.G0
	e = c4 - 48
	m.G0 = e
	aZ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if aZ == 6 {
		goto w
	}
	if aZ != 33 {
		goto x
	}
	c5 = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	dU = *(*float64)(unsafe.Add(a, uint32(F)))
	G = a0 + base.I32_trunc_sat_f64_u(dU)
	c6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if c6 == c5 {
		goto y
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if c7 != 0 {
		goto z
	}
y:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ad
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ad
c:
	af = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ag
	*(*int64)(unsafe.Add(a, uint32(e))) = ag
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = af
	Fn1221(m, n, e)
	a = m.M
i:
	m.G0 = e + 48
	dc = *(*int32)(unsafe.Add(a, _consts[46]))
	dW = *(*float64)(unsafe.Add(a, uint32(b)+752))
	dd = Fn2579(m, dc+base.F64_eq(dW, float64(0)), d)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(dd)
	bV = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bV
	C = 6
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = C
	*(*uint8)(unsafe.Add(a, uint32(g)+64)) = uint8(C)
	dX = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = dX
	df = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[13]))
	if a1 == df {
		goto j
	}
	if uint32(d) < uint32(a1) {
		goto A
	}
	dg = *(*int32)(unsafe.Add(a, _consts[14]))
	a2 = int32(uint32(d) >> 5)
	a3 = dg + a2&134217472 + a2&224
	bW = *(*int64)(unsafe.Add(a, uint32(a3)))
	bX = *(*int64)(unsafe.Add(a, uint32(a3)+16))
	if bW&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(bX^-1) == 0 {
		goto j
	}
A:
	dh = *(*int32)(unsafe.Add(a, _consts[15]))
	di = 1
	*(*uint8)(unsafe.Add(a, uint32(dh+int32(uint32(d)>>9)))) = uint8(di)
j:
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ah
	ai = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ai
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ah
	Fn1139(m, b+688, b+464, b+448, -2059810993)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dY = *(*float64)(unsafe.Add(a, uint32(b)+688))
	b0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b0
	u = *(*int64)(unsafe.Add(a, uint32(b)+696))
	b1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4674840866815213568
	dk = base.B2i32(u&4294967167 == 67)
	if u&4294967167 == 67 {
		goto B
	}
	bH = float64(0)
C:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bH
	if u&4294967167 == 67 {
		goto D
	}
	D = 195
E:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = D
	if D&4294967167 == 67 {
		goto F
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b3
	Fn982(m, b+752, b+432)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b5
F:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b9
	Fn1167(m, b+752, b+416, b+400)
	a = m.M
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+752))
	ca = *(*int64)(unsafe.Add(a, uint32(b)+760))
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	H = Fn2481(m, a4, 7)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	h = c + H
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 281474976841730
	dn = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(dn)
	a5 = H + 16
	a6 = 2147483647
	if uint32(a5) < uint32(a6) {
		goto G
	}
	a7 = a6
H:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a7
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = dZ
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(H)
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	if a8 != 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))) = -536561674348424
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))) = -536561674350296
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))) = 4505180175335426
	aj = 4697255923175915520
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aj
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ak
	cb = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cc
	Fn1456(m, b+752, b+384, 1048784, b+368)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
J:
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = al
	am = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = am
	cd = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = al
	cf = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cg
	Fn1140(m, b+752, b+352, b+336, b+320)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = an
	ao = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ao
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ci = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	Fn1141(m, b+656, b+304, b+288)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if dr != 0 {
		goto K
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.I32_trunc_sat_f64_u(d0) == 0 {
		goto k
	}
K:
	ap = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ap
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aq
	cj = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	Fn1139(m, b+752, b+272, b+256, 344506837)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ar
	cl = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cl
	if base.I32_wrap_i64(ar) != 1 {
		goto k
	}
	as = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = as
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = at
	cm = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = at
	Fn1139(m, b+752, b+240, b+224, 344506837)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = au
	co = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = co
	if base.I32_wrap_i64(au) != 1 {
		goto L
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	l = d1
M:
	Z = float64(0)
	if base.F64_gt(l, Z)|base.F64_lt(l, Z) != 1 {
		B = Z
		goto g
	}
	if base.F64_ne(base.F64_abs(l), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto N
	}
	B = l
g:
	dv = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bF))))
	bK = base.F64_sub(B, base.F64_convert_i32_u(dv))
	if base.F64_lt(bK, float64(0)) == 0 {
		bL = bK
		goto O
	}
k:
	bL = float64(0)
O:
	cr = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cs
	I = Fn2481(m, a4, 7)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	j = c + I
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 281474976841730
	dx = 513
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(dx)
	a9 = I + 16
	ba = 2147483647
	if uint32(a9) < uint32(ba) {
		goto P
	}
	bb = ba
Q:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bb
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = bL
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(I)
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	if bc != 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = -536561674348424
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = -536561674350296
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))) = 4505317614288898
	av = 4697256060614868992
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = av
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	ct = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cu
	Fn1456(m, b+752, b+192, 1048856, b+176)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
S:
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ax
	ay = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ay
	cv = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	cx = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cy
	Fn1140(m, b+752, b+160, b+144, b+128)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cA
	Fn1129(m, b+640, b+112)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cC
	bd = 328
	J = *(*int32)(unsafe.Add(a, uint32(c)+328))
	be = J + bd
	if J < 4 {
		K = bd
		L = 374761393
		goto T
	}
	x = 332
	bf = 374761393
U:
	dB = *(*int32)(unsafe.Add(a, uint32(c+x)))
	bg = base.I32_rotl(dB*-1028477379+bf, int32(17)) * 668265263
	bh = x + 4
	if bh <= be {
		x = bh
		bf = bg
		goto U
	}
	K = x + 0
	L = bg
T:
	if K == be {
		N = L
		goto V
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c+K)+4))
	bi = -1
	N = base.I32_rotl(dC&int32(int64(bi<<(uint(J<<3)%32))^int64(bi))*-1028477379+L, int32(17)) * 668265263
V:
	bM = *(*float64)(unsafe.Add(a, uint32(b)+688))
	bj = base.I32_trunc_sat_f64_u(bM)
	if bj == 0 {
		goto b
	}
	bk = (int32(uint32(N)>>15) ^ N) * -2048144777
	bl = (int32(uint32(bk)>>13) ^ bk) * -1028477379
	O = int32(uint32(bl)>>16) ^ bl
	az = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	cD = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cD
	Fn1504(m, b+752, b+96)
	a = m.M
	o = c + bj
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if bm&8 != 0 {
		goto W
	}
	bn = P * 20
	if bn < 1 {
		goto b
	}
	q = p
X:
	Q = c + q
	dD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if dD != O {
		goto Y
	}
	bo = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if bo == 328 {
		t = q
		goto d
	}
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(Q+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(bo)
	aB = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aA
	cE = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cE
	dE = Fn2594(m, b+48, b+32)
	a = m.M
	if dE != 0 {
		t = q
		goto d
	}
Y:
	bp = q + 20
	if bp < bn+p {
		q = bp
		goto X
	}
b:
	m.G0 = b + 768
	return
o:
	cM = Fn2503(m, aJ, 37)
	a = m.M
	d = cM
	goto p
s:
	Fn2501(m, 42, 33320)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	c9 = *(*int32)(unsafe.Add(a, _consts[0]))
	dV = *(*float64)(unsafe.Add(a, uint32(F)))
	da = *(*int32)(unsafe.Add(a, uint32(c9+base.I32_trunc_sat_f64_u(dV))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da)+uint32(_consts[21]))))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(int32(uint32(db)>>4) & 1)
	goto i
x:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	goto i
z:
	c8 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	i = *(*int64)(unsafe.Add(a, uint32(a0+c8)))
	if i == 0 {
		ae = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = ae
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = ae
		goto c
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = i
		goto c
	}
	if i&4398046511104 != 0 {
		Fn2482(m, e+32, i)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto c
a:
	return
B:
	bH = dY
	goto C
D:
	D = u
	goto E
G:
	a7 = a5
	goto H
I:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(a8)
	goto J
L:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cq
	Fn989(m, b+752, b+208)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+752))
	l = d2
	goto M
N:
	bI = float64(0)
	bJ = base.F64_trunc(l)
	if base.F64_eq(bJ, bI) != 0 {
		B = bI
		goto g
	}
	B = bJ
	goto g
P:
	bb = a9
	goto Q
R:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(bc)
	goto S
d:
	if t == 0 {
		goto b
	}
	bE = c + t
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+16)))
	dP = dO | 2
	*(*uint8)(unsafe.Add(a, uint32(bE)+16)) = uint8(dP)
	aG = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aG
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aH
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	cG = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cH
	Fn1135(m, b+752, b+16, b)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto b
W:
	if bm&32 == 0 {
		goto Z
	}
	R = c + p
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+19)))
	y = S & 31
	bq = int32(1) << (uint(S) % 32)
	if bq < 16 {
		z = 0
		goto l
	}
	if 15 < uint32(y) {
		goto aa
	}
	k = base.F64_convert_i32_u(int32(5) << (uint(y) % 32))
ab:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto m
	}
	z = base.I32_trunc_sat_f64_s(k)
l:
	T = int32(int64(R) + int64(int32(20)<<(uint(S)%32)))
	if z == 0 {
		goto ac
	}
	base.MemoryFill(m, T, int32(0), z)
ac:
	if P < 1 {
		goto ad
	}
	A = 0
ae:
	dF = *(*int32)(unsafe.Add(a, uint32(R+A*20)))
	bt = dF
af:
	r = bt & int32(int64(int32(2)<<(uint(y)%32))+int64(int32(-1)))
	if bq < 32769 {
		goto ag
	}
	bu = 2
	bv = T + int32(uint32(r)>>(uint(bu)%32))*20 + r<<(uint(bu)%32)&12
	dG = *(*int32)(unsafe.Add(a, uint32(bv)))
	if dG != 0 {
		goto n
	}
	bw = A + 1
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	U = bw
ah:
	if U != P {
		A = U
		goto ae
	}
ad:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	dJ = dI & 223
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(dJ)
Z:
	bz = c + p
	V = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+19)))
	bA = int32(int64(bz) + int64(int32(20)<<(uint(V)%32)))
	bB = O
ai:
	s = bB & int32(int64(int32(2)<<(uint(V)%32))+int64(int32(-1)))
	if int32(1)<<(uint(V)%32) < 32769 {
		goto aj
	}
	bC = 2
	dK = *(*int32)(unsafe.Add(a, uint32(bA+int32(uint32(s)>>(uint(bC)%32))*20+s<<(uint(bC)%32)&12)))
	W = dK
ak:
	if W == 0 {
		goto b
	}
	X = p + -20 + W*20
	Y = c + X
	dM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if dM != O {
		goto al
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if bD == 328 {
		t = X
		goto d
	}
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(Y)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(bD)
	aE = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aE
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aD
	cF = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cF
	dN = Fn2594(m, b+80, b+64)
	a = m.M
	if dN != 0 {
		t = X
		goto d
	}
al:
	bB = s + 1
	goto ai
m:
	if base.F64_lt(k, float64(0)) != 0 {
		goto am
	}
	br = 2147483647
an:
	if base.F64_ne(k, k) != 0 {
		goto ao
	}
	bs = br
ap:
	z = bs
	goto l
aa:
	k = base.F64_convert_i32_s(int32(10) << (uint(y) % 32))
	goto ab
am:
	br = -2147483648
	goto an
ao:
	bs = 0
	goto ap
aq:
	by = A + 1
	*(*uint16)(unsafe.Add(a, uint32(bx))) = uint16(by)
	U = by
	goto ah
n:
	bt = r + 1
	goto af
ag:
	bx = T + r>>3*20 + r<<1&14
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(bx))))
	if dH == 0 {
		goto aq
	}
	goto n
aj:
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(bA+s>>3*20+s<<1&14))))
	W = dL
	goto ak
}
func Fn1229(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1127(m, b+576, b+64, b+48)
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
	Fn1143(m, b+592, b+16, b)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	dV = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_ne(dV, float64(0)) != 0 {
		goto b
	}
	Fn2501(m, 42, 46704)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn2501(m, 42, 3216)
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
	Fn1504(m, b+592, b+192)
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
	Fn1129(m, b+592, b+208)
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
	S = Fn1083(m, b+448)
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
	Fn2501(m, 42, 3216)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn2501(m, 42, 3136)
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
	Fn1127(m, b+576, b+272, b+256)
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
	Fn1091(m, b+592, b+96, b+80)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	dX = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_eq(dX, float64(0)) != 0 {
		goto b
	}
	Fn2501(m, 42, 3176)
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
	Fn982(m, b+576, b+32)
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
	Fn982(m, b+576, b+240)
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
	Fn1605(m, b+592, b+224)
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
	Fn1127(m, b+576, b+336, b+320)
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
	e = Fn1083(m, b+288)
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
	Fn982(m, b+576, b+304)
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
	dj = Fn2594(m, b+368, b+352)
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
	Fn1086(m, b+496, b+400, b+384)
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
	Fn1086(m, b+496, b+432, b+416)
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
	dI = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = dI + 1
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	h = f + base.I32_trunc_sat_f64_u(d2)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bS&16 == dH {
		bT = bS
		goto ad
	}
	dJ = 0
	dK = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = dK + 1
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
	dt = Fn2594(m, b+128, b+112)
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
	dF = Fn2594(m, b+160, b+144)
	a = m.M
	if dF != 0 {
		g = am
		goto d
	}
at:
	bP = w + 1
	goto aq
u:
	dw = Fn2490(m, y)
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
func Fn1232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, J, j, a8, a9, ba, bb, ah, ai, bc, bd, be, bf, aj, bg, bh int64
	var bi, bj, bk, bl, bm, bn, ak, l, bo, bp, bq, br, al, bs, bt, bu int64
	var K, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, am, bI int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, an, bU, bV, bW, L int64
	var bX, bY, bZ, ao, ap, b0, b1, b2, b3, aq, b4, b5, b6, b7, b8 int64
	var b9, b, N, ca, cb, cc, cd, ce, cf, cg, ch, ci, k, c, cj, x int32
	var ar, as, O, at, au, P, Q, ck, o, cl, cm, av, R, aw, cn, ax int32
	var ay, az, co, aA, aB, S, cp, aC, aD, cq, aE, aF, cr, cs, ct, aG int32
	var cu, cv, T, cw, cx, cy, U, cz, cA, aH, cB, cC, cD, aI, p, y int32
	var V, W, X, aJ, aK, cE, cF, Y, q, aL, aM, z, cG, cH, cI, aN int32
	var r, cJ, cK, cL, aO, cM, cN, cO, aP, A, cP, cQ, aQ, B, cR, cS int32
	var aR, s, C, Z, aa, ab, aS, aT, cT, cU, ac, cV, cW, cX, cY, cZ int32
	var c0, n, c1, c2, t, ad, aU, aV, D, E, aW, g, c3, c4, u, ae float64
	var aX, aY, F, G, aZ, e, af, a0, h, c5, c6, H, v, i, f, c7 float64
	var a1, a2, a3, w, ag, I, c8, a4, a5, a6, a7 float64
	d = 0
	b9 = m.G0
	b = b9 - 672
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
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if J == d {
		goto k
	}
	if J != 7 {
		goto F
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(c0) == 0 {
		goto k
	}
F:
	N = base.I32_wrap_i64(J)
	if uint32(N+-1) < 2 {
		goto l
	}
	if N == 195 {
		goto l
	}
	if N != 67 {
		goto G
	}
l:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a9
	Fn1365(m, b+496, b+480, b+464, b+448)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
H:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ai
	Fn1122(m, b+656, b+432)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+656))
	cc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cc != 1 {
		goto I
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	t = c1
J:
	ad = float64(0)
	if base.F64_gt(t, ad)|base.F64_lt(t, ad) != 1 {
		E = ad
		goto m
	}
	if base.F64_eq(base.F64_abs(t), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		D = t
		goto K
	}
	aU = float64(0)
	aV = base.F64_trunc(t)
	if base.F64_eq(aV, aU) != 0 {
		E = aU
		goto m
	}
	D = aV
K:
	if base.F64_lt(D, float64(0)) != 0 {
		goto L
	}
	E = D
m:
	if base.F64_gt(E, n) == 0 {
		g = E
		goto e
	}
	g = n
e:
	ce = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ce == 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = n
	cf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cf != 1 {
		goto N
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	u = c3
O:
	ae = float64(0)
	if base.F64_gt(u, ae)|base.F64_lt(u, ae) != 1 {
		G = ae
		goto n
	}
	if base.F64_eq(base.F64_abs(u), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		F = u
		goto P
	}
	aX = float64(0)
	aY = base.F64_trunc(u)
	if base.F64_eq(aY, aX) != 0 {
		G = aX
		goto n
	}
	F = aY
P:
	if base.F64_lt(F, float64(0)) != 0 {
		goto Q
	}
	G = F
n:
	if base.F64_gt(G, n) == 0 {
		e = G
		goto f
	}
M:
	e = n
f:
	af = float64(0)
	a0 = base.F64_sub(e, g)
	if base.F64_lt(a0, af) != 0 {
		goto R
	}
	h = a0
S:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = h
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aj
	bg = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aj
	bi = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bi
	Fn1220(m, b+592, b+384, b+368)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if ci != 72 {
		goto g
	}
	bj = int64(*(*uint32)(unsafe.Add(a, uint32(b)+600)))
	if bj != 72 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	c = base.I32_trunc_sat_f64_u(c5)
	cj = *(*int32)(unsafe.Add(a, uint32(k+c)+12))
	if cj != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 72
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	x = base.I32_trunc_sat_f64_u(c6)
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(x)
	H = base.F64_convert_i32_u(c)
	if base.F64_le(e, float64(2.147483647e+09)) == 0 {
		goto c
	}
	if base.F64_gt(h, float64(0)) == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = e
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto o
	}
	O = base.I32_trunc_sat_f64_s(g)
T:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto p
	}
	P = base.I32_trunc_sat_f64_s(e)
U:
	if P <= O {
		goto V
	}
	Q = k + x
	ck = *(*int32)(unsafe.Add(a, uint32(Q)))
	o = O
W:
	if uint32(ck) <= uint32(o) {
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(cl) <= uint32(o) {
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bk = *(*int64)(unsafe.Add(a, uint32(k+cm+o<<3)))
	if bk == 0 {
		goto c
	}
	av = o + 1
	if av < o {
		goto X
	}
	R = av
Y:
	if R < P {
		o = R
		goto W
	}
V:
	aw = 0
	cn = Fn2577(m, x, aw)
	a = m.M
	if base.F64_gt(h, float64(-2.147483649e+09)) == aw {
		goto q
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto q
	}
	az = base.I32_trunc_sat_f64_s(h)
Z:
	co = Fn2577(m, c, az)
	a = m.M
	v = base.F64_mul(h, float64(8))
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto r
	}
	S = base.I32_trunc_sat_f64_s(v)
aa:
	if S == 0 {
		goto ab
	}
	base.MemoryCopy(m, k+co, k+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_mul(g, float64(8)), base.F64_convert_i32_u(cn))), S)
ab:
	if c == 0 {
		goto b
	}
	cp = 0
	aC = *(*int32)(unsafe.Add(a, _consts[13]))
	if aC == cp {
		goto b
	}
	aD = int32(uint32(c) >> 4)
	if uint32(c) < uint32(aC) {
		goto ac
	}
	cq = *(*int32)(unsafe.Add(a, _consts[14]))
	aE = int32(uint32(c) >> 5)
	aF = cq + aE&134217472 + aE&224
	bl = *(*int64)(unsafe.Add(a, uint32(aF)))
	bm = *(*int64)(unsafe.Add(a, uint32(aF)+16))
	if bl&(int64(1)<<(uint(base.I64_extend_i32_u(aD))%64))&(bm^-1) == 0 {
		goto ad
	}
ac:
	cr = *(*int32)(unsafe.Add(a, _consts[15]))
	cs = 1
	*(*uint8)(unsafe.Add(a, uint32(cr+int32(uint32(c)>>9)))) = uint8(cs)
ad:
	ct = *(*int32)(unsafe.Add(a, _consts[20]))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(ct+aD))))
	if aG == 72 {
		goto b
	}
	if aG == 246 {
		goto b
	}
	cu = 72
	cv = *(*int32)(unsafe.Add(a, _consts[59]))
	T = int32(uint32(c) >> 13)
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv+T))))
	switch cw + -1 {
	case 0:
		goto ae
	case 1:
		goto af
	default:
	}
b:
	if base.F64_gt(h, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto s
	}
	p = base.I32_trunc_sat_f64_u(h)
ag:
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	V = y + c
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(W) <= uint32(p) {
		Y = y
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(X) <= uint32(p) {
		Y = y
		goto t
	}
	if uint32(W) < uint32(X) {
		goto ah
	}
	aJ = X
ai:
	aK = (aJ - p) << 3
	if aK == 0 {
		goto aj
	}
	cE = *(*int32)(unsafe.Add(a, uint32(V)+4))
	base.MemoryFill(m, y+cE+p<<3, int32(0), aK)
aj:
	cF = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = cF
t:
	*(*int32)(unsafe.Add(a, uint32(Y+c))) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = H
u:
	m.G0 = b + 672
	return
g:
	if base.F64_lt(g, e) == 0 {
		a7 = af
		goto ak
	}
	ag = float64(0)
	I = g
al:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = I
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = an
	bU = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = an
	bW = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bW
	Fn1123(m, b+656, b+352, b+336)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.F64_eq(c8, float64(0)) != 0 {
		goto am
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = I
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = L
	bX = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bZ
	Fn1124(m, b+656, b+320, b+304)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ap
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ao
	Fn1125(m, b+656, b+288, b+272, b+256)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
am:
	a4 = float64(1)
	a5 = base.F64_add(ag, a4)
	a6 = base.F64_add(I, a4)
	if base.F64_lt(a6, e) != 0 {
		ag = a5
		I = a6
		goto al
	}
	a7 = a5
ak:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = a7
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aq
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b6
	Fn1506(m, b+656, b+240, b+224)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b8
	goto u
k:
	Fn2501(m, 42, 5200)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bb
	goto H
a:
	return
I:
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bd
	Fn989(m, b+656, b+416)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	t = c2
	goto J
L:
	aW = base.F64_add(n, D)
	if base.F64_lt(aW, float64(0)) == 0 {
		g = aW
		goto e
	}
	g = float64(0)
	goto e
Q:
	aZ = base.F64_add(n, F)
	if base.F64_lt(aZ, float64(0)) == 0 {
		e = aZ
		goto f
	}
	e = float64(0)
	goto f
N:
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bf
	Fn989(m, b+656, b+400)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	u = c4
	goto O
R:
	h = af
	goto S
c:
	if base.F64_lt(g, e) == 0 {
		w = float64(0)
		goto an
	}
	q = k + x
	i = float64(0)
	f = g
ao:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto v
	}
	z = base.I32_trunc_sat_f64_s(f)
ap:
	cG = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(cG) <= uint32(z) {
		goto h
	}
	cH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(cH) <= uint32(z) {
		goto h
	}
	cI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bn = *(*int64)(unsafe.Add(a, uint32(k+cI+z<<3)))
	if bn == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = H
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = f
	if base.F64_gt(f, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto w
	}
	r = base.I32_trunc_sat_f64_u(f)
aq:
	if 2147483646 < uint32(r) {
		goto x
	}
	if base.F64_ne(f, base.F64_convert_i32_u(r)) != 0 {
		goto x
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(cJ) <= uint32(r) {
		goto i
	}
	cK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(cK) <= uint32(r) {
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	l = *(*int64)(unsafe.Add(a, uint32(k+cL+r<<3)))
	if l == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(l) {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = l
j:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bJ
as:
	if base.F64_gt(i, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto y
	}
	B = base.I32_trunc_sat_f64_u(i)
at:
	if 2147483646 < uint32(B) {
		goto z
	}
	if base.F64_ne(i, base.F64_convert_i32_u(B)) != 0 {
		goto z
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bL
	Fn2578(m, c, B, b+128)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bN
d:
	a1 = float64(1)
	a2 = base.F64_add(i, a1)
	a3 = base.F64_add(f, a1)
	if base.F64_lt(a3, e) != 0 {
		i = a2
		f = a3
		goto ao
	}
	w = a2
an:
	if base.F64_gt(w, float64(-1)) == 0 {
		goto A
	}
	if base.F64_lt(w, float64(4.294967296e+09)) == 0 {
		goto A
	}
	s = base.I32_trunc_sat_f64_u(w)
au:
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = C + c
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(aa) <= uint32(s) {
		ac = C
		goto B
	}
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if uint32(ab) <= uint32(s) {
		ac = C
		goto B
	}
	if uint32(aa) < uint32(ab) {
		goto av
	}
	aS = ab
aw:
	aT = (aS - s) << 3
	if aT == 0 {
		goto ax
	}
	cT = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	base.MemoryFill(m, C+cT+s<<3, int32(0), aT)
ax:
	cU = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = cU
B:
	*(*int32)(unsafe.Add(a, uint32(ac+c))) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = H
	goto u
o:
	if base.F64_lt(g, float64(0)) != 0 {
		goto ay
	}
	ar = 2147483647
az:
	if base.F64_ne(g, g) != 0 {
		goto aA
	}
	as = ar
aB:
	O = as
	goto T
ay:
	ar = -2147483648
	goto az
aA:
	as = 0
	goto aB
p:
	if base.F64_lt(e, float64(0)) != 0 {
		goto aC
	}
	at = 2147483647
aD:
	if base.F64_ne(e, e) != 0 {
		goto aE
	}
	au = at
aF:
	P = au
	goto U
aC:
	at = -2147483648
	goto aD
aE:
	au = 0
	goto aF
X:
	R = 2147483647
	goto Y
q:
	if base.F64_lt(h, float64(0)) != 0 {
		goto aG
	}
	ax = 2147483647
aH:
	if base.F64_ne(h, h) != 0 {
		goto aI
	}
	ay = ax
aJ:
	az = ay
	goto Z
aG:
	ax = -2147483648
	goto aH
aI:
	ay = 0
	goto aJ
r:
	if base.F64_lt(v, float64(0)) != 0 {
		goto aK
	}
	aA = 2147483647
aL:
	if base.F64_ne(v, v) != 0 {
		goto aM
	}
	aB = aA
aN:
	S = aB
	goto aa
aK:
	aA = -2147483648
	goto aL
aM:
	aB = 0
	goto aN
C:
	cD = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*uint8)(unsafe.Add(a, uint32(cD+int32(uint32(c)>>4)))) = uint8(cu)
	goto b
af:
	if c&8191 != 0 {
		goto b
	}
	goto C
ae:
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[60]))
	U = cy + T*12
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	if cz&8 == cx {
		aH = T
		goto aO
	}
	cA = *(*int32)(unsafe.Add(a, uint32(U)+8))
	aH = cA
aO:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	cC = base.I32_rem_u_s(c-aH<<13, cB)
	if cC == 0 {
		goto C
	}
	goto b
s:
	if base.F64_gt(h, float64(0)) != 0 {
		goto aP
	}
	aI = 0
aQ:
	p = aI
	goto ag
aP:
	aI = -1
	goto aQ
ah:
	aJ = W
	goto ai
v:
	if base.F64_lt(f, float64(0)) != 0 {
		goto aR
	}
	aL = 2147483647
aS:
	if base.F64_ne(f, f) != 0 {
		goto aT
	}
	aM = aL
aU:
	z = aM
	goto ap
aR:
	aL = -2147483648
	goto aS
aT:
	aM = 0
	goto aU
i:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = am
	goto j
h:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = f
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = al
	bs = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	bu = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	Fn1123(m, b+656, b+112, b+96)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.F64_eq(c7, float64(0)) != 0 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = H
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = K
	bv = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	bx = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = i
	Fn1121(m, b+656, b+80, b+64)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bz
	if base.F64_gt(i, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto D
	}
	A = base.I32_trunc_sat_f64_u(i)
aV:
	if 2147483646 < uint32(A) {
		goto E
	}
	if base.F64_ne(i, base.F64_convert_i32_u(A)) != 0 {
		goto E
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	Fn2578(m, c, A, b)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto d
w:
	if base.F64_gt(f, float64(0)) != 0 {
		goto aW
	}
	aN = 0
aX:
	r = aN
	goto aq
aW:
	aN = -1
	goto aX
x:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = br
	Fn1121(m, b+528, b+208, b+192)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto as
ar:
	if l&4398046511104 != 0 {
		aO = b + 656
		*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto j
D:
	if base.F64_gt(i, float64(0)) != 0 {
		goto aY
	}
	aP = 0
aZ:
	A = aP
	goto aV
aY:
	aP = -1
	goto aZ
E:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bH
	Fn1126(m, b+656, b+48, b+32, b+16)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto d
y:
	if base.F64_gt(i, float64(0)) != 0 {
		goto a0
	}
	aQ = 0
a1:
	B = aQ
	goto at
a0:
	aQ = -1
	goto a1
z:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bT
	Fn1126(m, b+512, b+176, b+160, b+144)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto d
A:
	if base.F64_gt(w, float64(0)) != 0 {
		goto a2
	}
	aR = 0
a3:
	s = aR
	goto au
a2:
	aR = -1
	goto a3
av:
	aS = aa
	goto aw
}
func Fn1265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bQ, b, bR, bS, x, O, aq, i, y, P, ar, as, at, au, n, Q int32
	var av, R, aw, ax, ay, az, z, S, o, aA, aB, aC, T, U, aD, aE int32
	var aF, aG, aH, V, aI, A, aJ, bT, aK, W, B, bU, aL, X, aM, aN int32
	var p, aO, aP, g, d, c, e, C, bV, Y, q, aQ, aR, aS, aT, D int32
	var aU, bW, bX, aV, aW, r, Z, bY, aX, bZ, aY, aZ, b0, a0, E, b1 int32
	var aa, ab, F, a1, a2, b2, G, ac, H, b3, a3, s, a4, a5, b4, a6 int32
	var a7, b5, a8, ad, b6, b7, a9, ae, ba, bb, t, bc, b8, b9, af, ag int32
	var ah, ca, bd, cb, j, cc, be, cd, ce, cf, I, ai, cg, ch, bf, bg int32
	var bh, bi, bj, J, ci, aj, ak, cj, bk, bl, ck, K, bm, cl, bn, bo int32
	var cm, bp, bq, al, br, cn, co, cp, cq, cr, cs, ct, cu, cv, L, u int32
	var bs, cw, cx, cy, cz, cA, bt, cB, cC, cD, cE, cF, v, k, bu, bv int32
	var cG, bw, bx, by, cH, bz, bA, cI, bB, bC, cJ, cK, cL, bD, cM, cN int32
	var am, cO, cP, cQ, an, cR, cS, bE, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, h, bF, bG, c2, c3, c4, c5, bH, bI, c6, c7, bJ int64
	var c8, c9, bK, da, db, dc, bL, dd, de, df, dg, dh, di, dj, dk, dl int64
	var dm, ao, dn, do, bM int64
	var f, ap, dp, w, l, bN, bO, dq, N, bP float64
	_ = cC
	bQ = m.G0
	b = bQ - 272
	m.G0 = b
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bR == 7 {
		goto t
	}
	cY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cZ
	Fn1129(m, b+256, b+208)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto c
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l1))) = c1
t:
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	x = base.I32_wrap_i64(h)
	if x == 5 {
		g = 0
		goto h
	}
	O = base.I32_trunc_sat_f64_u(f)
	aq = 2147483647
	if uint32(O) < uint32(aq) {
		goto u
	}
	i = aq
v:
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*int32)(unsafe.Add(a, uint32(y+O)))
	if x != 67 {
		goto w
	}
	ar = 1
	as = P << (uint(ar) % 32)
	if ar <= as {
		goto x
	}
	p = 374761393
f:
	aO = (int32(uint32(p)>>15) ^ p) * -2048144777
	aP = (int32(uint32(aO)>>13) ^ aO) * -1028477379
	g = int32(uint32(aP)>>16) ^ aP
h:
	ap = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(ap)
	if d == 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = c + d
	C = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if C != 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bF
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ap
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = bV * 20
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aQ = Y + q
	if x != 5 {
		goto z
	}
	if Y < 1 {
		goto a
	}
	aR = base.I32_trunc_sat_f64_u(f)
	aS = 2147483647
	if uint32(aR) < uint32(aS) {
		goto A
	}
	aT = aS
B:
	D = q
C:
	aU = c + D
	bW = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	if bW != aT {
		goto D
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aU+18))))
	if bX&255 == 5 {
		j = D
		goto d
	}
D:
	aV = D + 20
	if aV < aQ {
		D = aV
		goto C
	}
a:
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bK
	da = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = da
	br = base.I32_wrap_i64(bK)
	if br == 7 {
		goto i
	}
	if br != 33 {
		goto E
	}
	db = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dc
	Fn1245(m, b+256, b+64)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto c
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(bL+-1) {
		goto F
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+256))
	bO = float64(0)
	N = base.F64_convert_i32_u(base.F64_gt(bN, bO) | base.F64_lt(bN, bO) ^ 1)
g:
	if base.F64_ne(N, float64(0)) != 0 {
		goto G
	}
H:
	dh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dk
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	cu = Fn1514(m, b+16, b, g, 14)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto c
	}
	v = ct
	k = cu
j:
	bu = v + d
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bP = *(*float64)(unsafe.Add(a, uint32(l3)))
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(bu)+6)))
	if cG != 0 {
		goto I
	}
	bw = v + bv + k*20
	*(*uint8)(unsafe.Add(a, uint32(bw)+17)) = uint8(ao)
	*(*float64)(unsafe.Add(a, uint32(bw)+8)) = bP
J:
	if uint32(base.I32_wrap_i64(ao)) < 3 {
		goto b
	}
	if d == 0 {
		goto b
	}
	cH = 0
	bz = *(*int32)(unsafe.Add(a, _consts[13]))
	if bz == cH {
		goto b
	}
	bA = int32(uint32(d) >> 4)
	if uint32(d) < uint32(bz) {
		goto K
	}
	cI = *(*int32)(unsafe.Add(a, _consts[14]))
	bB = int32(uint32(d) >> 5)
	bC = cI + bB&134217472 + bB&224
	dn = *(*int64)(unsafe.Add(a, uint32(bC)))
	do = *(*int64)(unsafe.Add(a, uint32(bC)+16))
	if dn&(int64(1)<<(uint(base.I64_extend_i32_u(bA))%64))&(do^-1) == 0 {
		goto L
	}
K:
	cJ = *(*int32)(unsafe.Add(a, _consts[15]))
	cK = 1
	*(*uint8)(unsafe.Add(a, uint32(cJ+int32(uint32(d)>>9)))) = uint8(cK)
L:
	cL = *(*int32)(unsafe.Add(a, _consts[20]))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(cL+bA))))
	if bD == 7 {
		goto b
	}
	if bD == 246 {
		goto b
	}
	cM = 7
	cN = *(*int32)(unsafe.Add(a, _consts[59]))
	am = int32(uint32(d) >> 13)
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN+am))))
	switch cO + -1 {
	case 0:
		goto M
	case 1:
		goto N
	default:
	}
b:
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	*(*int64)(unsafe.Add(a, uint32(l0))) = bM
	m.G0 = b + 272
	return
c:
	return
u:
	i = O
	goto v
w:
	V = P + i
	if P < 4 {
		W = 374761393
		B = i
		goto O
	}
	aI = 374761393
	A = i
P:
	aJ = A + 4
	bT = *(*int32)(unsafe.Add(a, uint32(y+4+A)))
	aK = base.I32_rotl(bT*-1028477379+aI, int32(17)) * 668265263
	if A+8 <= V {
		aI = aK
		A = aJ
		goto P
	}
	W = aK
	B = aJ
O:
	if V == B {
		X = W
		goto Q
	}
	bU = *(*int32)(unsafe.Add(a, uint32(y+B)+4))
	aL = -1
	X = base.I32_rotl(bU&int32(int64(aL<<(uint((V-B)<<3)%32))^int64(aL))*-1028477379+W, int32(17)) * 668265263
Q:
	aM = (int32(uint32(X)>>15) ^ X) * -2048144777
	aN = (int32(uint32(aM)>>13) ^ aM) * -1028477379
	g = int32(uint32(aN)>>16) ^ aN
	goto h
x:
	at = as + i
	au = 0
	n = i + 2
	Q = au
	av = au
	R = 374761393
R:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(y+n+2))))
	ax = int32(int64(aw&255<<(uint(Q)%32)) | int64(av))
	ay = Q + 8
	if ay != 32 {
		z = ay
		S = ax
		o = R
		goto S
	}
	az = 0
	z = az
	S = az
	o = base.I32_rotl(ax*-1028477379+R, int32(17)) * 668265263
S:
	aA = int32(uint32(aw) >> 8)
	if aA == 0 {
		T = z
		U = S
		goto T
	}
	aB = int32(int64(aA<<(uint(z)%32)) | int64(S))
	aC = z + 8
	if aC == 32 {
		goto U
	}
	T = aC
	U = aB
T:
	if at <= n {
		goto V
	}
	aF = T
	aG = U
	aH = o
W:
	n = n + 2
	Q = aF
	av = aG
	R = aH
	goto R
V:
	if T == 0 {
		p = o
		goto f
	}
	p = base.I32_rotl(U*-1028477379+o, int32(17)) * 668265263
	goto f
U:
	aD = base.I32_rotl(aB*-1028477379+o, int32(17)) * 668265263
	aE = 0
	if n < at {
		aF = aE
		aG = aE
		aH = aD
		goto W
	}
	p = aD
	goto f
k:
	Fn2501(m, 42, 38968)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn2501(m, 42, 38912)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = L + -1
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if bs != 0 {
		goto X
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c+cw+u*20+16))))
	if cx&2 != 0 {
		goto l
	}
	goto k
Y:
	L = ai + 1
	goto e
m:
	if al != 0 {
		L = al
		goto e
	}
	goto a
n:
	if base.F64_lt(l, float64(0)) != 0 {
		goto Z
	}
	bp = 2147483647
aa:
	if base.F64_ne(l, l) != 0 {
		goto ab
	}
	bq = bp
ac:
	al = bq
	goto m
y:
	if x != 5 {
		goto ad
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if be == 0 {
		goto a
	}
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[61]))
	cf = *(*int32)(unsafe.Add(a, uint32(c+ce+C*24)+8))
	I = cf + c + 17
	ai = cd
ae:
	cg = *(*int32)(unsafe.Add(a, uint32(I+-5)))
	if cg != base.I32_trunc_sat_f64_u(f) {
		goto af
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ch&255 == 5 {
		goto Y
	}
af:
	bf = ai + 1
	if be != bf {
		I = I + 12
		ai = bf
		goto ae
	}
	goto a
d:
	if j == 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = base.F64_add(base.F64_div(base.F64_convert_i32_s(j-cc), float64(20)), float64(1))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto n
	}
	al = base.I32_trunc_sat_f64_s(l)
	goto m
z:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aW&8 != 0 {
		goto ag
	}
	if Y < 1 {
		goto a
	}
	r = q
ah:
	Z = c + r
	bY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bY != g {
		goto ai
	}
	aX = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if aX == base.I32_trunc_sat_f64_u(f) {
		j = r
		goto d
	}
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(Z+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(aX)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bG
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c3
	bZ = Fn2594(m, b+112, b+96)
	a = m.M
	if bZ != 0 {
		j = r
		goto d
	}
ai:
	aY = r + 20
	if aY < aQ {
		r = aY
		goto ah
	}
	goto a
A:
	aT = aR
	goto B
ag:
	if aW&32 == 0 {
		goto aj
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c5
	aZ = b + 256
	b0 = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	dp = *(*float64)(unsafe.Add(a, uint32(b+160)))
	E = a0 + base.I32_trunc_sat_f64_u(dp)
	b1 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aa = a0 + b1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+19)))
	F = ab & 31
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	a2 = int32(1) << (uint(ab) % 32)
	if a2 < 16 {
		G = b0
		goto o
	}
	if 15 < uint32(F) {
		goto ak
	}
	w = base.F64_convert_i32_u(int32(5) << (uint(F) % 32))
al:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto p
	}
	G = base.I32_trunc_sat_f64_s(w)
o:
	ac = int32(int64(aa) + int64(int32(20)<<(uint(ab)%32)))
	if G == 0 {
		goto am
	}
	base.MemoryFill(m, ac, int32(0), G)
am:
	if a1 < 1 {
		goto an
	}
	H = 0
ao:
	b3 = *(*int32)(unsafe.Add(a, uint32(aa+H*20)))
	a3 = b3
ap:
	s = a3 & int32(int64(int32(2)<<(uint(F)%32))+int64(int32(-1)))
	if a2 < 32769 {
		goto aq
	}
	a4 = 2
	a5 = ac + int32(uint32(s)>>(uint(a4)%32))*20 + s<<(uint(a4)%32)&12
	b4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if b4 != 0 {
		goto q
	}
	a6 = H + 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	ad = a6
ar:
	if ad != a1 {
		H = ad
		goto ao
	}
an:
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(aZ))) = bH
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = bH
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	b7 = b6 & 223
	*(*uint8)(unsafe.Add(a, uint32(E)+4)) = uint8(b7)
aj:
	a9 = c + q
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+19)))
	ba = int32(int64(a9) + int64(int32(20)<<(uint(ae)%32)))
	bb = g
as:
	t = bb & int32(int64(int32(2)<<(uint(ae)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ae)%32) < 32769 {
		goto at
	}
	bc = 2
	b8 = *(*int32)(unsafe.Add(a, uint32(ba+int32(uint32(t)>>(uint(bc)%32))*20+t<<(uint(bc)%32)&12)))
	af = b8
au:
	if af == 0 {
		goto a
	}
	ag = q + -20 + af*20
	ah = c + ag
	ca = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ca != g {
		goto av
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if bd == base.I32_trunc_sat_f64_u(f) {
		j = ag
		goto d
	}
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(ah)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(bd)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bI
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c7
	cb = Fn2594(m, b+144, b+128)
	a = m.M
	if cb != 0 {
		j = ag
		goto d
	}
av:
	bb = t + 1
	goto as
p:
	b2 = Fn2490(m, w)
	a = m.M
	G = b2
	goto o
ak:
	w = base.F64_convert_i32_s(int32(10) << (uint(F) % 32))
	goto al
aw:
	a8 = H + 1
	*(*uint16)(unsafe.Add(a, uint32(a7))) = uint16(a8)
	ad = a8
	goto ar
q:
	a3 = s + 1
	goto ap
aq:
	a7 = ac + s>>3*20 + s<<1&14
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	if b5 == 0 {
		goto aw
	}
	goto q
at:
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(ba+t>>3*20+t<<1&14))))
	af = b9
	goto au
ad:
	if C == 1 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, _consts[61]))
	bh = C * 24
	bi = bg + bh
	bj = c + bi
	J = int32(*(*uint16)(unsafe.Add(a, uint32(bj)+6)))
	if 11 < uint32(J) {
		goto ax
	}
	if J == 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	aj = c + ci + 8
	ak = 0
ay:
	cj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cj == g {
		goto az
	}
	bk = ak + 1
	if J != bk {
		aj = aj + 12
		ak = bk
		goto ay
	}
	goto a
r:
	cl = *(*int32)(unsafe.Add(a, uint32(c+bm+bh)+8))
	bn = c + cl + K*12
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if bo == base.I32_trunc_sat_f64_u(f) {
		L = K
		goto e
	}
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(bn+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(bo)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bJ
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c9
	cm = Fn2594(m, b+192, b+176)
	a = m.M
	if cm == 0 {
		goto a
	}
	L = K
	goto e
az:
	K = ak + 1
	bm = bg
	goto r
ax:
	bl = Fn1585(m, bi, J, g)
	a = m.M
	if bl == 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, _consts[61]))
	K = bl
	bm = ck
	goto r
Z:
	bp = -2147483648
	goto aa
ab:
	bq = 0
	goto ac
i:
	cr = *(*int32)(unsafe.Add(a, _consts[0]))
	dq = *(*float64)(unsafe.Add(a, uint32(b)+240))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr+base.I32_trunc_sat_f64_u(dq))+4)))
	N = base.F64_convert_i32_u(cs & 1)
	goto g
E:
	df = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dg
	Fn1129(m, b+240, b+32)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cq != 7 {
		goto H
	}
	goto i
F:
	if base.B2i32(bL == 0) != 0 {
		N = base.F64_convert_i32_u(int32(1))
		goto g
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = de
	co = Fn2487(m, b+48)
	a = m.M
	N = base.F64_convert_i32_u(base.B2i32(co == 0))
	goto g
l:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cB&16 == 0 {
		goto aA
	}
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = cD + 1
aA:
	cE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cF = 14
	*(*uint8)(unsafe.Add(a, uint32(c+cE+u*20)+16)) = uint8(cF)
	v = c
	k = u
	goto j
X:
	cy = 0
	cz = *(*int32)(unsafe.Add(a, _consts[61]))
	cA = *(*int32)(unsafe.Add(a, uint32(c+cz+bs*24)+8))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c+cA+u*12+16))))
	if bt&2 == cy {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bF
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ap
	if bt == 14 {
		v = c
		k = u
		goto j
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dm
	Fn1504(m, b+256, b+80)
	a = m.M
	goto l
I:
	bx = v + bv
	by = k << 3
	*(*float64)(unsafe.Add(a, uint32(bx+by+k&-8+8))) = bP
	*(*uint8)(unsafe.Add(a, uint32(bx+k+by&-64))) = uint8(ao)
	goto J
s:
	cV = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*uint8)(unsafe.Add(a, uint32(cV+int32(uint32(d)>>4)))) = uint8(cM)
	goto b
N:
	if d&8191 != 0 {
		goto b
	}
	goto s
M:
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[60]))
	an = cQ + am*12
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(an)+2)))
	if cR&8 == cP {
		bE = am
		goto aB
	}
	cS = *(*int32)(unsafe.Add(a, uint32(an)+8))
	bE = cS
aB:
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	cU = base.I32_rem_u_s(d-bE<<13, cT)
	if cU == 0 {
		goto s
	}
	goto b
	goto b
}
func Fn1267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aB, T, aC, aD, bX, bY, bZ, t, b0, b1, b2, b3, f, b4, U, b5 int64
	var u, b6, b7, b8, b9, ca, cb, cc, cd, aE, ce, cf, aF, cg, ch, aG int64
	var ci, cj, aH, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, V, cv int64
	var E, W, g, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int64
	var cJ, cK, cL, cM, j int64
	var cN, b, cO, aI, cP, k, X, aJ, l, F, Y, aK, aL, aM, aN, Z int32
	var aO, aa, v, aP, aQ, aR, aS, G, ab, w, aT, aU, aV, ac, ad, aW int32
	var aX, aY, aZ, a0, ae, H, a1, a2, cQ, a3, I, af, cR, a4, ag, a5 int32
	var a6, x, a7, a8, h, n, a9, ba, c, cS, bb, y, cT, cU, cV, bc int32
	var d, z, ah, ai, o, bd, J, be, cW, cX, bf, bg, A, aj, cY, bh int32
	var cZ, bi, ak, al, K, bj, bk, bl, L, am, N, c0, bm, B, bn, bo int32
	var c1, bp, bq, c2, br, an, c3, c4, bs, ao, bt, bu, C, bv, c5, c6 int32
	var ap, aq, ar, c7, bw, c8, p, c9, bx, da, db, dc, O, as, dd, de int32
	var by, bz, bA, bB, bC, P, df, at, au, dg, bD, bE, dh, Q, bF, di int32
	var bG, bH, dj, bI, bJ, av, aw, dk, D, bK, bL, bM, bN, dl, dm, dn int32
	var do, dp, dq, bO, bP, bQ, dr, ds, dt, du, bR, dv, dw, bS, bT, q int32
	var bU, ax, dx, dy, dz, bV, dA, dB, dC, dD int32
	var ay, dE, R, e, dF, az, dG, i, r, dH, dI, bW, dJ, S, aA, dK float64
	var dL, s float64
	_, _ = cS, cT
	aB = 0
	cN = m.G0
	b = cN - 480
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aB
	ay = *(*float64)(unsafe.Add(a, uint32(l2)))
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(T) != 7 {
		R = ay
		t = T
		goto j
	}
	if base.I32_trunc_sat_f64_u(ay) == 0 {
		R = ay
		t = T
		goto j
	}
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aC
	aD = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aD
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aC
	Fn1127(m, b+448, b+384, b+368)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto b
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+448))
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	R = dE
	t = bZ
j:
	aI = base.I32_wrap_i64(t)
	if aI != 5 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = R
k:
	f = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = f
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l2))) = b4
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = base.I32_wrap_i64(f)
	if k == 5 {
		h = 0
		goto l
	}
	X = base.I32_trunc_sat_f64_u(e)
	aJ = 2147483647
	if uint32(X) < uint32(aJ) {
		goto y
	}
	l = aJ
z:
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(F+X)))
	if k != 67 {
		goto A
	}
	aK = 1
	aL = Y << (uint(aK) % 32)
	if aK <= aL {
		goto B
	}
	x = 374761393
g:
	a7 = (int32(uint32(x)>>15) ^ x) * -2048144777
	a8 = (int32(uint32(a7)>>13) ^ a7) * -1028477379
	h = int32(uint32(a8)>>16) ^ a8
l:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = U
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b5
	if U == 0 {
		goto c
	}
	n = base.I32_trunc_sat_f64_u(e)
	a9 = 2147483647
	if uint32(n) < uint32(a9) {
		goto C
	}
	ba = a9
D:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dF = *(*float64)(unsafe.Add(a, uint32(b)+416))
	cS = base.B2i32(k != 5)
	az = dF
	u = U
E:
	bb = base.I32_trunc_sat_f64_u(az)
	if u != 7 {
		goto F
	}
	if bb == 0 {
		goto c
	}
F:
	y = base.I32_wrap_i64(u)
	cT = base.B2i32(y != 33)
	if y != 33 {
		goto G
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cb
	Fn1128(m, l0, b+160, b+144, b+128)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto b
	}
h:
	m.G0 = b + 480
	return
b:
	return
x:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = R
	if aI&-129 == 67 {
		b0 = *(*int64)(unsafe.Add(a, uint32(b)+472))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = b0
		b1 = *(*int64)(unsafe.Add(a, uint32(b)+464))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = b1
		goto k
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b3
	Fn982(m, b+448, b+352)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
	goto k
y:
	l = X
	goto z
A:
	ae = Y + l
	if Y < 4 {
		I = l
		af = 374761393
		goto H
	}
	H = l
	a1 = 374761393
I:
	a2 = H + 4
	cQ = *(*int32)(unsafe.Add(a, uint32(F+4+H)))
	a3 = base.I32_rotl(cQ*-1028477379+a1, int32(17)) * 668265263
	if H+8 <= ae {
		H = a2
		a1 = a3
		goto I
	}
	I = a2
	af = a3
H:
	if ae == I {
		ag = af
		goto J
	}
	cR = *(*int32)(unsafe.Add(a, uint32(F+I)+4))
	a4 = -1
	ag = base.I32_rotl(cR&int32(int64(a4<<(uint((ae-I)<<3)%32))^int64(a4))*-1028477379+af, int32(17)) * 668265263
J:
	a5 = (int32(uint32(ag)>>15) ^ ag) * -2048144777
	a6 = (int32(uint32(a5)>>13) ^ a5) * -1028477379
	h = int32(uint32(a6)>>16) ^ a6
	goto l
B:
	aM = aL + l
	aN = 0
	Z = aN
	aO = aN
	aa = 374761393
	v = l + 2
K:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(F+v+2))))
	aQ = int32(int64(aP&255<<(uint(Z)%32)) | int64(aO))
	aR = Z + 8
	if aR != 32 {
		G = aR
		ab = aQ
		w = aa
		goto L
	}
	aS = 0
	G = aS
	ab = aS
	w = base.I32_rotl(aQ*-1028477379+aa, int32(17)) * 668265263
L:
	aT = int32(uint32(aP) >> 8)
	if aT == 0 {
		ac = G
		ad = ab
		goto M
	}
	aU = int32(int64(aT<<(uint(G)%32)) | int64(ab))
	aV = G + 8
	if aV == 32 {
		goto N
	}
	ac = aV
	ad = aU
M:
	if aM <= v {
		goto O
	}
	aY = ac
	aZ = ad
	a0 = w
P:
	Z = aY
	aO = aZ
	aa = a0
	v = v + 2
	goto K
O:
	if ac == 0 {
		x = w
		goto g
	}
	x = base.I32_rotl(ad*-1028477379+w, int32(17)) * 668265263
	goto g
N:
	aW = base.I32_rotl(aU*-1028477379+w, int32(17)) * 668265263
	aX = 0
	if v < aM {
		aY = aX
		aZ = aX
		a0 = aW
		goto P
	}
	x = aW
	goto g
c:
	if k != 1 {
		goto Q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch bS + -67 {
	case 0:
		goto m
	case 1, 2, 3, 4:
		goto R
	case 5:
		goto S
	default:
	}
	if bS == 195 {
		goto m
	}
R:
	cA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cD
	Fn1121(m, b+464, b+16, b)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto b
	}
f:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+472))
	dL = *(*float64)(unsafe.Add(a, uint32(b)+464))
	s = dL
	j = cM
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*float64)(unsafe.Add(a, uint32(l0))) = s
	goto h
C:
	ba = n
	goto D
G:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cd
	Fn1129(m, b+464, b+336)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto b
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+464))
	bc = base.I32_trunc_sat_f64_u(dG)
	if bc == 0 {
		goto a
	}
	d = c + bc
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if z != 0 {
		goto T
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = ah * 20
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = ai + o
	if k != 5 {
		goto U
	}
	if ai < 1 {
		goto a
	}
	J = o
V:
	be = c + J
	cW = *(*int32)(unsafe.Add(a, uint32(be+4)))
	if cW != ba {
		goto W
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(be+18))))
	if cX&255 == 5 {
		p = J
		goto e
	}
W:
	bf = J + 20
	if bf < bd {
		J = bf
		goto V
	}
a:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	co = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = co
	if y == 7 {
		goto n
	}
	if y != 33 {
		goto X
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cq
	Fn1131(m, b+448, b+192)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto b
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+456))
	dH = *(*float64)(unsafe.Add(a, uint32(b)+448))
	bW = dH
	V = cr
Y:
	if base.I32_wrap_i64(V) != 0 {
		S = bW
		E = V
		goto Z
	}
aa:
	Fn1412(m, b+464, y)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto b
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+472))
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+464))
	S = dJ
	E = cv
Z:
	if base.I32_trunc_sat_f64_u(S) == bb {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	if E != 0 {
		az = S
		u = E
		goto E
	}
	goto c
o:
	bL = bK & 65535
	if bL != 0 {
		goto ab
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bN = D * 20
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(c+bM+bN+16))))
	if dl&1 == 0 {
		goto c
	}
	bO = bM
	bP = bN + 8
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 6
	bQ = *(*int32)(unsafe.Add(a, uint32(c+bP+bO)))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(bQ)
	if bQ != 0 {
		goto ad
	}
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	goto h
i:
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	D = aw + -1
	bK = dk
	goto o
p:
	if av == 0 {
		goto a
	}
	aw = av
	goto i
q:
	if base.F64_lt(r, float64(0)) != 0 {
		goto ae
	}
	bI = 2147483647
af:
	if base.F64_ne(r, r) != 0 {
		goto ag
	}
	bJ = bI
ah:
	av = bJ
	goto p
T:
	if k != 5 {
		goto ai
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if bx == 0 {
		goto a
	}
	da = 0
	db = *(*int32)(unsafe.Add(a, _consts[61]))
	dc = *(*int32)(unsafe.Add(a, uint32(c+db+z*24)+8))
	O = c + 17 + dc
	as = da
aj:
	dd = *(*int32)(unsafe.Add(a, uint32(O+-5)))
	if dd != n {
		goto ak
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if de&255 == 5 {
		D = as
		bK = z
		goto o
	}
ak:
	by = as + 1
	if bx != by {
		O = O + 12
		as = by
		goto aj
	}
	goto a
e:
	if p == 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = base.F64_add(base.F64_div(base.F64_convert_i32_s(p-c9), float64(20)), float64(1))
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto q
	}
	av = base.I32_trunc_sat_f64_s(r)
	goto p
U:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bg&8 != 0 {
		goto al
	}
	if ai < 1 {
		goto a
	}
	A = o
am:
	aj = c + A
	cY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cY != h {
		goto an
	}
	bh = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if bh == n {
		p = A
		goto e
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(aj+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_s(bh)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aE
	ce = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cf
	cZ = Fn2594(m, b+256, b+240)
	a = m.M
	if cZ != 0 {
		p = A
		goto e
	}
an:
	bi = A + 20
	if bi < bd {
		A = bi
		goto am
	}
	goto a
al:
	if bg&32 == 0 {
		goto ao
	}
	ak = c + o
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+19)))
	K = al & 31
	bj = int32(1) << (uint(al) % 32)
	if bj < 16 {
		L = 0
		goto r
	}
	if 15 < uint32(K) {
		goto ap
	}
	i = base.F64_convert_i32_u(int32(5) << (uint(K) % 32))
aq:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto s
	}
	L = base.I32_trunc_sat_f64_s(i)
r:
	am = int32(int64(ak) + int64(int32(20)<<(uint(al)%32)))
	if L == 0 {
		goto ar
	}
	base.MemoryFill(m, am, int32(0), L)
ar:
	if ah < 1 {
		goto as
	}
	N = 0
at:
	c0 = *(*int32)(unsafe.Add(a, uint32(ak+N*20)))
	bm = c0
au:
	B = bm & int32(int64(int32(2)<<(uint(K)%32))+int64(int32(-1)))
	if bj < 32769 {
		goto av
	}
	bn = 2
	bo = am + int32(uint32(B)>>(uint(bn)%32))*20 + B<<(uint(bn)%32)&12
	c1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if c1 != 0 {
		goto t
	}
	bp = N + 1
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	an = bp
aw:
	if an != ah {
		N = an
		goto at
	}
as:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	c4 = c3 & 223
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(c4)
ao:
	bs = c + o
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+19)))
	bt = int32(int64(bs) + int64(int32(20)<<(uint(ao)%32)))
	bu = h
ax:
	C = bu & int32(int64(int32(2)<<(uint(ao)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ao)%32) < 32769 {
		goto ay
	}
	bv = 2
	c5 = *(*int32)(unsafe.Add(a, uint32(bt+int32(uint32(C)>>(uint(bv)%32))*20+C<<(uint(bv)%32)&12)))
	ap = c5
az:
	if ap == 0 {
		goto a
	}
	aq = o + -20 + ap*20
	ar = c + aq
	c7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if c7 != h {
		goto aA
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if bw == n {
		p = aq
		goto e
	}
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(ar)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_s(bw)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aF
	cg = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ch
	c8 = Fn2594(m, b+288, b+272)
	a = m.M
	if c8 != 0 {
		p = aq
		goto e
	}
aA:
	bu = C + 1
	goto ax
s:
	if base.F64_lt(i, float64(0)) != 0 {
		goto aB
	}
	bk = 2147483647
aC:
	if base.F64_ne(i, i) != 0 {
		goto aD
	}
	bl = bk
aE:
	L = bl
	goto r
ap:
	i = base.F64_convert_i32_s(int32(10) << (uint(K) % 32))
	goto aq
aB:
	bk = -2147483648
	goto aC
aD:
	bl = 0
	goto aE
aF:
	br = N + 1
	*(*uint16)(unsafe.Add(a, uint32(bq))) = uint16(br)
	an = br
	goto aw
t:
	bm = B + 1
	goto au
av:
	bq = am + B>>3*20 + B<<1&14
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	if c2 == 0 {
		goto aF
	}
	goto t
ay:
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(bt+C>>3*20+C<<1&14))))
	ap = c6
	goto az
ai:
	if z == 1 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, _consts[61]))
	bA = z * 24
	bB = bz + bA
	bC = c + bB
	P = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+6)))
	if 11 < uint32(P) {
		goto aG
	}
	if P == 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	at = c + df + 8
	au = 0
aH:
	dg = *(*int32)(unsafe.Add(a, uint32(at)))
	if dg == h {
		goto aI
	}
	bD = au + 1
	if P != bD {
		at = at + 12
		au = bD
		goto aH
	}
	goto a
u:
	di = *(*int32)(unsafe.Add(a, uint32(c+bF+bA)+8))
	bG = c + di + Q*12
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bH == n {
		aw = Q
		goto i
	}
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(bG+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_s(bH)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aG
	ci = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cj
	dj = Fn2594(m, b+320, b+304)
	a = m.M
	if dj == 0 {
		goto a
	}
	aw = Q
	goto i
aI:
	Q = au + 1
	bF = bz
	goto u
aG:
	bE = Fn1585(m, bB, P, h)
	a = m.M
	if bE == 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, _consts[61]))
	Q = bE
	bF = dh
	goto u
ae:
	bI = -2147483648
	goto af
ag:
	bJ = 0
	goto ah
ab:
	dm = 0
	dn = *(*int32)(unsafe.Add(a, _consts[61]))
	do = *(*int32)(unsafe.Add(a, uint32(c+dn+bL*24)+8))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(c+do+D*12+16))))
	if dp&1 == dm {
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bO = dq
	bP = D<<3 + D&-8 + 8
	goto ac
ad:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cn
	Fn1693(m, l0, b+224, b+208)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto b
	}
	goto h
n:
	dI = *(*float64)(unsafe.Add(a, uint32(b)+464))
	bR = c + base.I32_trunc_sat_f64_u(dI)
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(bR)+5)))
	dv = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	bW = base.F64_convert_i32_s(dv)
	V = cu
	goto Y
X:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ct
	Fn1129(m, b+464, b+176)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if du != 7 {
		goto aa
	}
	goto n
m:
	cI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cL
	Fn1086(m, b+464, b+80, b+64)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto b
	}
	goto f
Q:
	cE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cH
	Fn1121(m, b+464, b+112, b+96)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto b
	}
	goto f
S:
	if base.F64_gt(e, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto v
	}
	q = base.I32_trunc_sat_f64_u(e)
aJ:
	if 2147483646 < uint32(q) {
		goto w
	}
	if base.F64_ne(e, base.F64_convert_i32_u(q)) != 0 {
		goto w
	}
	aA = float64(0)
	W = 0
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	dK = *(*float64)(unsafe.Add(a, uint32(l1)))
	ax = bU + base.I32_trunc_sat_f64_u(dK)
	dx = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(dx) <= uint32(q) {
		s = aA
		j = W
		goto d
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if uint32(dy) <= uint32(q) {
		s = aA
		j = W
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	g = *(*int64)(unsafe.Add(a, uint32(bU+dz+q<<3)))
	if g == 0 {
		s = aA
		j = W
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto aK
	}
	s = base.F64_reinterpret_i64(g)
	j = 1
	goto d
v:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aL
	}
	bT = 0
aM:
	q = bT
	goto aJ
aL:
	bT = -1
	goto aM
w:
	cw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cz
	Fn1121(m, b+464, b+48, b+32)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto b
	}
	goto f
aK:
	if g&4398046511104 != 0 {
		bV = b + 464
		*(*int64)(unsafe.Add(a, uint32(bV)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bV))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto f
	}
	s = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	j = int64(uint64(g)>>43) & 255
	goto d
}
func Fn1455(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a0, a1, b, c, e, a2, a3, a4, L, a5, N, a6, a7, a8, a9, O int32
	var P, Q, G, u, ba, bb, bc, bd, v, be, R, w, S, bf, T, bg int32
	var U, V, H, x, bh, bi, bj, bk, y, bl, bm, z, W, X, Y, g int32
	var bn, bo, bp, Z, bq, br, bs, bt, bu, aa, bv, bw, bx, ab, ac, ad int32
	var by, ae, af, I, A, bz, bA, bB, bC, B, bD, bE, C, ag, ah, ai int32
	var bF, aj, t, bG, J, ak, i, bH, al, r, bI, bJ, bK, am, bL, an int32
	var s, bM, bN, bO, ao, bP, bQ, bR, bS, bT, ap, K, bU, D, bV, bW int32
	var bX, aq, bY int32
	var d, bZ, b0, ar, j, as, at, b1, b2, b3, au, b4, av, k, aw, ax int64
	var ay, az, aA, aB, f, aC, b5, b6, b7, b8, b9, ca, aD, aE, aF, cb int64
	var cc, aG, aH, cd, ce, cf, cg, aI, l, aJ, aK, ch, aL, n, aM, ci int64
	var cj, E, aN, ck, o, aO, cl, cm, cn, aP, co, cp, cq, p, aQ, cr int64
	var cs, ct, aR, cu, cv, cw, cx, cy, aS, cz, cA, cB, aT, cC, cD, cE int64
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int64
	var cV, cW, cX, aU, q, aV, aW, aX, F, cY, cZ, aY int64
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, h, aZ float64
	_ = bH
	a0 = 0
	d = 0
	a1 = m.G0
	b = a1 - 848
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
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	c0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = c + base.I32_trunc_sat_f64_u(c0)
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a2 == a0 {
		goto q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a3 != 0 {
		goto r
	}
q:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ar
b:
	at = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = at
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b1
	if at == 1 {
		N = b + 816
		goto s
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b3
	Fn1001(m, b+688, b+480)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	N = b + 688
s:
	c1 = *(*float64)(unsafe.Add(a, uint32(N)))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_add(c1, float64(-1))
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = au
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b4
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	Fn2578(m, base.I32_trunc_sat_f64_u(c2), 0, b+464)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_ne(c3, float64(0)) != 0 {
		goto t
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(a7) < 2 {
		goto u
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 < uint32(a8) {
		goto v
	}
u:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = av
c:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ax
	if l2 != 3 {
		goto w
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[17]))))
	G = P * 12
	u = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[18])))
	ba = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[19])))
	if uint32(ba) <= uint32(u) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[18]))) = u + Q
	bb = *(*int32)(unsafe.Add(a, _consts[20]))
	bc = 72
	*(*uint8)(unsafe.Add(a, uint32(bb+int32(uint32(u)>>4)))) = uint8(bc)
	v = u
y:
	be = 0
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	w = R + v
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 4
	S = v + 16
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	base.MemoryFill(m, R+S, int32(0), int32(32))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(v)
	az = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = az
	aA = 4678141600721797120
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aA
	aB = 6
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aB
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	aC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	Fn981(m, b+768, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b9
	T = b + 800
	bg = 4
	U = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[17]))))
	H = U * 12
	x = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[18])))
	bh = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[19])))
	if uint32(bh) <= uint32(x) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[18]))) = x + V
	bi = *(*int32)(unsafe.Add(a, _consts[20]))
	bj = 7
	*(*uint8)(unsafe.Add(a, uint32(bi+int32(uint32(x)>>4)))) = uint8(bj)
	y = x
A:
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_convert_i32_u(y)
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	z = bm + y
	*(*uint16)(unsafe.Add(a, uint32(z)+2)) = uint16(bg)
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(bl)
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = 65536
	W = y + 16
	X = 2147483647
	if uint32(W) < uint32(X) {
		goto B
	}
	Y = X
C:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = Y
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	g = c + base.I32_trunc_sat_f64_u(c4)
	bn = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bn)
	bo = 514
	*(*uint16)(unsafe.Add(a, uint32(g)+17)) = uint16(bo)
	ca = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(ca)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 0
	aD = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aD
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = aD
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+816))
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = c5
	bp = 4
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bp)
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	if Z != 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))) = -536561674350296
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = -536561674348456
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))) = -536561674348440
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = -536561674348424
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))) = 4
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))) = 4507138680422404
	aE = 4697257881681002496
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aE
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	cb = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cc
	Fn1456(m, b+688, b+112, 1049312, b+96)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
E:
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aG
	aH = 4674162468140875776
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aH
	cd = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aG
	cf = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cg
	Fn1140(m, b+688, b+80, b+64, b+48)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	D = b + 768
k:
	cW = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cX
F:
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(bV) < 3 {
		goto G
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 2 < uint32(bW) {
		goto H
	}
G:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aU
d:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aX
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	cY = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cZ
	Fn1682(m, b+688, b+32, b+16, b)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
t:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	m.G0 = b + 848
	return
r:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = *(*int64)(unsafe.Add(a, uint32(c+a4)))
	if j == 0 {
		as = 0
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = as
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = as
		goto b
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = j
		goto b
	}
	if j&4398046511104 != 0 {
		L = b + 688
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto b
a:
	return
v:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+a9)+8))
	if k == 0 {
		aw = 0
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = aw
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = aw
		goto c
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = k
		goto c
	}
	if k&4398046511104 != 0 {
		O = b + 688
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto c
w:
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(bs) < 4 {
		goto I
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 3 < uint32(bt) {
		goto J
	}
I:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aI
e:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aK
	ch = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ch
	if base.I32_wrap_i64(aK) != 0 {
		goto K
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.I32_trunc_sat_f64_u(c6) == 0 {
		goto F
	}
K:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(bv) < 4 {
		goto L
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 3 < uint32(bw) {
		goto M
	}
L:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aL
f:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 72
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+816))
	ac = base.I32_trunc_sat_f64_u(c7)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(ac)
	ad = b + 688
	by = 4
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[17]))))
	I = ae * 12
	A = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[18])))
	bz = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[19])))
	if uint32(bz) <= uint32(A) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[18]))) = A + af
	bA = *(*int32)(unsafe.Add(a, _consts[20]))
	bB = 7
	*(*uint8)(unsafe.Add(a, uint32(bA+int32(uint32(A)>>4)))) = uint8(bB)
	B = A
O:
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ad))) = base.F64_convert_i32_u(B)
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	C = bE + B
	*(*uint16)(unsafe.Add(a, uint32(C)+2)) = uint16(by)
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(bD)
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = 65536
	ag = B + 16
	ah = 2147483647
	if uint32(ag) < uint32(ah) {
		goto P
	}
	ai = ah
Q:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ai
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(c8))
	E = 7
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = E
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = E
	ck = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ck
	Fn1148(m, b+688, b+448, b+432)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aj = b + 736
	t = c + ac
	bG = *(*int32)(unsafe.Add(a, uint32(t)))
	if bG == 0 {
		D = aj
		goto k
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	J = c + base.I32_trunc_sat_f64_u(c9)
	ak = *(*int32)(unsafe.Add(a, uint32(b)+792))
	i = 0
	h = float64(0)
R:
	bH = base.B2i32(-1 < i)
	if -1 < i {
		r = i
		goto S
	}
	if base.F64_gt(h, float64(0)) != 0 {
		goto T
	}
	al = 0
U:
	r = al
S:
	if 2147483646 < uint32(r) {
		goto l
	}
	if base.F64_ne(h, base.F64_convert_i32_u(r)) != 0 {
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(bI) <= uint32(r) {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(bJ) <= uint32(r) {
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(t)+4))
	o = *(*int64)(unsafe.Add(a, uint32(c+bK+r<<3)))
	if o == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(o) {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = o
i:
	co = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cp
W:
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+808)))
	switch ak + -67 {
	case 0:
		goto m
	case 1, 2, 3, 4:
		goto X
	case 5:
		goto Y
	default:
	}
	if ak == 195 {
		goto m
	}
X:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = h
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aR
	cu = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aR
	cw = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cw
	Fn1121(m, b+688, b+320, b+304)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cy
n:
	if cq != 1 {
		goto Z
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cL
	Fn1126(m, b+688, b+240, b+224, b+208)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cN
aa:
	ap = i + 1
	if ap < i {
		goto ab
	}
	K = ap
ac:
	aZ = base.F64_convert_i32_s(K)
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(aZ, base.F64_convert_i32_u(bU)) != 0 {
		i = K
		h = aZ
		goto R
	}
	D = aj
	goto k
x:
	bd = Fn2503(m, Q, 72)
	a = m.M
	v = bd
	goto y
z:
	bk = Fn2503(m, V, 7)
	a = m.M
	y = bk
	goto A
B:
	Y = W
	goto C
D:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(Z)
	goto E
J:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+bu)+24))
	if l == 0 {
		aJ = 0
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = aJ
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = aJ
		goto e
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = l
		goto e
	}
	if l&4398046511104 != 0 {
		aa = b + 688
		*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto e
M:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = *(*int64)(unsafe.Add(a, uint32(c+bx)+24))
	if n == 0 {
		aM = 0
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = aM
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = aM
		goto f
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = n
		goto f
	}
	if n&4398046511104 != 0 {
		ab = b + 688
		*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto f
N:
	bC = Fn2503(m, af, 7)
	a = m.M
	B = bC
	goto O
P:
	ai = ag
	goto Q
T:
	al = -1
	goto U
h:
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aP
	goto i
l:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = h
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aO
	cl = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aO
	cn = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cn
	Fn1121(m, b+800, b+416, b+400)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto W
V:
	if o&4398046511104 != 0 {
		am = b + 688
		*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto i
o:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cF
	goto n
g:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cD
	goto o
j:
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aT
	goto g
m:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = h
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aS
	cz = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aS
	cB = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cB
	Fn1086(m, b+720, b+384, b+368)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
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
	an = 0
af:
	s = an
ad:
	if 2147483646 < uint32(s) {
		goto p
	}
	if base.F64_ne(h, base.F64_convert_i32_u(s)) != 0 {
		goto p
	}
	bM = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(bM) <= uint32(s) {
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(bN) <= uint32(s) {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	p = *(*int64)(unsafe.Add(a, uint32(c+bO+s<<3)))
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
	an = -1
	goto af
p:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = h
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aQ
	cr = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aQ
	ct = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ct
	Fn1121(m, b+704, b+352, b+336)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto o
ag:
	if p&4398046511104 != 0 {
		ao = b + 688
		*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto g
Z:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cT
	Fn1126(m, b+688, b+288, b+272, b+256)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cV
	goto aa
ab:
	K = 2147483647
	goto ac
H:
	bX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = *(*int64)(unsafe.Add(a, uint32(c+bX)+16))
	if q == 0 {
		aV = 0
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = aV
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = aV
		goto d
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = q
		goto d
	}
	if q&4398046511104 != 0 {
		aq = b + 688
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto d
}
func Fn1516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, cm, b, aD, cn, aE, V, aF, co, cp, cq, B, W, aG, l, C int32
	var X, aH, aI, aJ, aK, Y, aL, r, Z, aM, aN, aO, aP, D, aa, s int32
	var aQ, aR, aS, ab, ac, aT, aU, aV, aW, aX, ad, E, aY, aZ, cr, a0 int32
	var F, ae, cs, a1, af, a2, a3, t, a4, a5, g, e, c, f, G, ct int32
	var ag, u, a6, a7, a8, a9, H, ba, cu, cv, bb, bc, v, ah, cw, bd int32
	var cx, be, bf, cy, bg, I, cz, ai, aj, J, bh, bi, cA, K, ak, L int32
	var cB, bj, w, bk, bl, cC, bm, bn, cD, bo, al, cE, cF, bp, am, bq int32
	var br, x, bs, cG, cH, an, ao, ap, cI, bt, cJ, n, cK, bu, cL, cM int32
	var cN, N, aq, cO, cP, bv, bw, bx, by, bz, O, cQ, ar, as, cR, bA int32
	var bB, cS, P, bC, cT, bD, bE, cU, bF, bG, at, bH, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, Q, c4, o, bI, c5, h, bJ, au, bK, R, c6 int32
	var d, c7, bL, bM, bN, c8, c9, da, av, bO, db, dc, dd, de, df, dg int32
	var dh, y, p, bP, bQ, di, bR, bS, bT, dj, bU, bV, dk, bW, bX, dl int32
	var dm, dn, bY, do, dp, aw, dq, dr, ds, ax, dt, du, bZ, dv, dw, dx int32
	var b0, dy, dz, dA, dB int32
	var b1, b2, dC, dD, dE, dF, S, b3, dG, dH, dI, dJ, dK, dL, dM, T int64
	var dN, dO, dP, dQ, ay, dR, az, k, b4, dS, dT, dU, dV, b5, b6, dW int64
	var dX, b7, dY, dZ, d0, b8, d1, d2, b9, d3, d4, d5, d6, d7, d8, d9 int64
	var ea, z, ca, eb, ec, ed, cb, cc, ee, ef, cd, eg, eh, ei, ej, aA int64
	var ek, el, ce int64
	var aB, em, en, cf, i, aC, eo, A, q, cg, ch, ep, U, ci, eq, cj float64
	var ck, cl float64
	_ = df
	j = l4
	b1 = 0
	cm = m.G0
	b = cm - 448
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aD = base.I32_wrap_i64(b2)
	if aD == 7 {
		az = b2
		goto m
	}
	if aD != 36 {
		goto n
	}
	dC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dF
	Fn1517(m, b+432, b+352, b+336)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+432))
	S = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if S == 1 {
		goto A
	}
	aE = base.I32_trunc_sat_f64_u(aB)
	V = base.I32_wrap_i64(S)
	if V != 0 {
		goto B
	}
	if aE == 0 {
		goto n
	}
B:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aB
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b3
	dG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dG
	aF = base.I32_wrap_i64(b3)
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = S
	if V&-129 != 67 {
		goto o
	}
	if aF&-129 != 67 {
		goto o
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dK
	co = Fn2594(m, b+320, b+304)
	a = m.M
	if co != 0 {
		goto i
	}
d:
	Fn2501(m, 42, 4864)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2501(m, 42, 4864)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn2501(m, 42, 4896)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ce
	*(*int64)(unsafe.Add(a, uint32(l0))) = ce
	m.G0 = b + 448
	return
m:
	i = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	B = base.I32_wrap_i64(k)
	if B == 5 {
		g = 0
		goto p
	}
	W = base.I32_trunc_sat_f64_u(i)
	aG = 2147483647
	if uint32(W) < uint32(aG) {
		goto D
	}
	l = aG
E:
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*int32)(unsafe.Add(a, uint32(C+W)))
	if B != 67 {
		goto F
	}
	aH = 1
	aI = X << (uint(aH) % 32)
	if aH <= aI {
		goto G
	}
	t = 374761393
j:
	a4 = (int32(uint32(t)>>15) ^ t) * -2048144777
	a5 = (int32(uint32(a4)>>13) ^ a4) * -1028477379
	g = int32(uint32(a5)>>16) ^ a5
p:
	aC = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(aC)
	if e == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = c + e
	G = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if G != 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aC
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = ct * 20
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a6 = ag + u
	if B != 5 {
		goto I
	}
	if ag < 1 {
		goto a
	}
	a7 = base.I32_trunc_sat_f64_u(i)
	a8 = 2147483647
	if uint32(a7) < uint32(a8) {
		goto J
	}
	a9 = a8
K:
	H = u
L:
	ba = c + H
	cu = *(*int32)(unsafe.Add(a, uint32(ba+4)))
	if cu != a9 {
		goto M
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ba+18))))
	if cv&255 == 5 {
		n = H
		goto f
	}
M:
	bb = H + 20
	if bb < a6 {
		H = bb
		goto L
	}
a:
	d0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d0
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b8
	bH = base.I32_wrap_i64(b8)
	if bH == 7 {
		goto q
	}
	if bH != 33 {
		goto N
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d2
	Fn1245(m, b+432, b+64)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto b
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(b9+-1) {
		goto O
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+432))
	ch = float64(0)
	U = base.F64_convert_i32_u(base.F64_gt(cg, ch) | base.F64_lt(cg, ch) ^ 1)
k:
	if base.F64_ne(U, float64(0)) != 0 {
		goto C
	}
P:
	d7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ea
	c1 = *(*int32)(unsafe.Add(a, _consts[0]))
	c2 = Fn1514(m, b+16, b, g, j)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto b
	}
	y = c1
	p = c2
r:
	bP = y + e
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cl = *(*float64)(unsafe.Add(a, uint32(l3)))
	di = int32(*(*uint16)(unsafe.Add(a, uint32(bP)+6)))
	if di != 0 {
		goto Q
	}
	bR = y + bQ + p*20
	*(*uint8)(unsafe.Add(a, uint32(bR)+17)) = uint8(aA)
	*(*float64)(unsafe.Add(a, uint32(bR)+8)) = cl
R:
	if uint32(base.I32_wrap_i64(aA)) < 3 {
		goto c
	}
	if e == 0 {
		goto c
	}
	dj = 0
	bU = *(*int32)(unsafe.Add(a, _consts[13]))
	if bU == dj {
		goto c
	}
	bV = int32(uint32(e) >> 4)
	if uint32(e) < uint32(bU) {
		goto S
	}
	dk = *(*int32)(unsafe.Add(a, _consts[14]))
	bW = int32(uint32(e) >> 5)
	bX = dk + bW&134217472 + bW&224
	ek = *(*int64)(unsafe.Add(a, uint32(bX)))
	el = *(*int64)(unsafe.Add(a, uint32(bX)+16))
	if ek&(int64(1)<<(uint(base.I64_extend_i32_u(bV))%64))&(el^-1) == 0 {
		goto T
	}
S:
	dl = *(*int32)(unsafe.Add(a, _consts[15]))
	dm = 1
	*(*uint8)(unsafe.Add(a, uint32(dl+int32(uint32(e)>>9)))) = uint8(dm)
T:
	dn = *(*int32)(unsafe.Add(a, _consts[20]))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(dn+bV))))
	if bY == 7 {
		goto c
	}
	if bY == 246 {
		goto c
	}
	do = 7
	dp = *(*int32)(unsafe.Add(a, _consts[59]))
	aw = int32(uint32(e) >> 13)
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp+aw))))
	switch dq + -1 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
c:
	if j&8 != 0 {
		goto g
	}
	b0 = int32(uint32(g)>>3) & 252
	dy = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[69]))) = int32(int64(dy) | int64(int32(1)<<(uint(g)%32)))
	goto g
n:
	dP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dQ
	Fn1129(m, b+432, b+256)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ay
	dR = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l1))) = dR
	if base.I32_wrap_i64(ay) != 7 {
		goto g
	}
	az = ay
	goto m
b:
	return
i:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_s(j)
	if base.I32_wrap_i64(S) == 1 {
		goto W
	}
	cf = float64(4)
X:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = cf
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = T
	dN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dO
	cp = Fn2607(m, b+288, b+272)
	a = m.M
	switch cp {
	case 0, 2:
		goto d
	default:
		goto g
	}
o:
	if V != aF {
		goto d
	}
	en = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if aE != base.I32_trunc_sat_f64_u(en) {
		goto d
	}
	goto i
A:
	dL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dM != 1 {
		goto d
	}
	em = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.F64_ne(aB, em) != 0 {
		goto d
	}
	goto i
W:
	cf = float64(0)
	goto X
D:
	l = W
	goto E
F:
	ad = X + l
	if X < 4 {
		F = l
		ae = 374761393
		goto Y
	}
	E = l
	aY = 374761393
Z:
	aZ = E + 4
	cr = *(*int32)(unsafe.Add(a, uint32(C+4+E)))
	a0 = base.I32_rotl(cr*-1028477379+aY, int32(17)) * 668265263
	if E+8 <= ad {
		E = aZ
		aY = a0
		goto Z
	}
	F = aZ
	ae = a0
Y:
	if ad == F {
		af = ae
		goto aa
	}
	cs = *(*int32)(unsafe.Add(a, uint32(C+F)+4))
	a1 = -1
	af = base.I32_rotl(cs&int32(int64(a1<<(uint((ad-F)<<3)%32))^int64(a1))*-1028477379+ae, int32(17)) * 668265263
aa:
	a2 = (int32(uint32(af)>>15) ^ af) * -2048144777
	a3 = (int32(uint32(a2)>>13) ^ a2) * -1028477379
	g = int32(uint32(a3)>>16) ^ a3
	goto p
G:
	aJ = aI + l
	aK = 0
	Y = aK
	aL = aK
	r = l + 2
	Z = 374761393
ab:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(C+r+2))))
	aN = int32(int64(aM&255<<(uint(Y)%32)) | int64(aL))
	aO = Y + 8
	if aO != 32 {
		D = aO
		aa = aN
		s = Z
		goto ac
	}
	aP = 0
	D = aP
	aa = aP
	s = base.I32_rotl(aN*-1028477379+Z, int32(17)) * 668265263
ac:
	aQ = int32(uint32(aM) >> 8)
	if aQ == 0 {
		ab = D
		ac = aa
		goto ad
	}
	aR = int32(int64(aQ<<(uint(D)%32)) | int64(aa))
	aS = D + 8
	if aS == 32 {
		goto ae
	}
	ab = aS
	ac = aR
ad:
	if aJ <= r {
		goto af
	}
	aV = ab
	aW = ac
	aX = s
ag:
	Y = aV
	aL = aW
	r = r + 2
	Z = aX
	goto ab
af:
	if ab == 0 {
		t = s
		goto j
	}
	t = base.I32_rotl(ac*-1028477379+s, int32(17)) * 668265263
	goto j
ae:
	aT = base.I32_rotl(aR*-1028477379+s, int32(17)) * 668265263
	aU = 0
	if r < aJ {
		aV = aU
		aW = aU
		aX = aT
		goto ag
	}
	t = aT
	goto j
h:
	c4 = *(*int32)(unsafe.Add(a, _consts[61]))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if o != 0 {
		goto ah
	}
	bI = f + 12
ai:
	c5 = *(*int32)(unsafe.Add(a, uint32(bI)))
	h = Q + -1
	if o != 0 {
		goto aj
	}
	bJ = 20
ak:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c+c5+h*bJ+16))))
	if au&2 != 0 {
		av = o
		goto l
	}
	if au&5 != j&7 {
		goto e
	}
	if au&8 != 0 {
		av = o
		goto l
	}
	if j&8 != 0 {
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o != 0 {
		goto al
	}
	R = b + 432
	c6 = m.G0
	d = c6 - 48
	m.G0 = d
	c7 = *(*int32)(unsafe.Add(a, _consts[0]))
	bL = c7 + (bK + h*20)
	ci = *(*float64)(unsafe.Add(a, uint32(bL)+8))
	z = int64(*(*uint8)(unsafe.Add(a, uint32(bL)+17)))
	if z != 58 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = z
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = ci
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = z
	ca = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ca
	*(*int64)(unsafe.Add(a, uint32(d))) = ca
	Fn2591(m, d+32, d)
	a = m.M
	eb = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(R))) = ec
an:
	m.G0 = d + 48
ao:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cb
	ee = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ef
	Fn1082(m, b+368, b+128, b+112)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto b
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(cd+-1) {
		goto ap
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ck = float64(0)
	if base.F64_gt(cj, ck)|base.F64_lt(cj, ck) == 1 {
		goto s
	}
	goto e
aq:
	Q = aq + 1
	goto h
t:
	if at != 0 {
		Q = at
		goto h
	}
	goto a
u:
	if base.F64_lt(q, float64(0)) != 0 {
		goto ar
	}
	bF = 2147483647
as:
	if base.F64_ne(q, q) != 0 {
		goto at
	}
	bG = bF
au:
	at = bG
	goto t
H:
	if B != 5 {
		goto av
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if bu == 0 {
		goto a
	}
	cL = 0
	cM = *(*int32)(unsafe.Add(a, _consts[61]))
	cN = *(*int32)(unsafe.Add(a, uint32(c+cM+G*24)+8))
	N = cN + c + 17
	aq = cL
aw:
	cO = *(*int32)(unsafe.Add(a, uint32(N+-5)))
	if cO != base.I32_trunc_sat_f64_u(i) {
		goto ax
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cP&255 == 5 {
		goto aq
	}
ax:
	bv = aq + 1
	if bu != bv {
		N = N + 12
		aq = bv
		goto aw
	}
	goto a
f:
	if n == 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	q = base.F64_add(base.F64_div(base.F64_convert_i32_s(n-cK), float64(20)), float64(1))
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto u
	}
	at = base.I32_trunc_sat_f64_s(q)
	goto t
I:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bc&8 != 0 {
		goto ay
	}
	if ag < 1 {
		goto a
	}
	v = u
az:
	ah = c + v
	cw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cw != g {
		goto aA
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if bd == base.I32_trunc_sat_f64_u(i) {
		n = v
		goto f
	}
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(ah+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(bd)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b4
	dS = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dT
	cx = Fn2594(m, b+160, b+144)
	a = m.M
	if cx != 0 {
		n = v
		goto f
	}
aA:
	be = v + 20
	if be < a6 {
		v = be
		goto az
	}
	goto a
J:
	a9 = a7
	goto K
ay:
	if bc&32 == 0 {
		goto aB
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dV
	bf = b + 432
	cy = 0
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	eo = *(*float64)(unsafe.Add(a, uint32(b+208)))
	I = bg + base.I32_trunc_sat_f64_u(eo)
	cz = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ai = bg + cz
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+19)))
	J = aj & 31
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	bi = int32(1) << (uint(aj) % 32)
	if bi < 16 {
		K = cy
		goto v
	}
	if 15 < uint32(J) {
		goto aC
	}
	A = base.F64_convert_i32_u(int32(5) << (uint(J) % 32))
aD:
	if base.F64_gt(A, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto w
	}
	K = base.I32_trunc_sat_f64_s(A)
v:
	ak = int32(int64(ai) + int64(int32(20)<<(uint(aj)%32)))
	if K == 0 {
		goto aE
	}
	base.MemoryFill(m, ak, int32(0), K)
aE:
	if bh < 1 {
		goto aF
	}
	L = 0
aG:
	cB = *(*int32)(unsafe.Add(a, uint32(ai+L*20)))
	bj = cB
aH:
	w = bj & int32(int64(int32(2)<<(uint(J)%32))+int64(int32(-1)))
	if bi < 32769 {
		goto aI
	}
	bk = 2
	bl = ak + int32(uint32(w)>>(uint(bk)%32))*20 + w<<(uint(bk)%32)&12
	cC = *(*int32)(unsafe.Add(a, uint32(bl)))
	if cC != 0 {
		goto x
	}
	bm = L + 1
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	al = bm
aJ:
	if al != bh {
		L = al
		goto aG
	}
aF:
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(bf))) = b5
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = b5
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	cF = cE & 223
	*(*uint8)(unsafe.Add(a, uint32(I)+4)) = uint8(cF)
aB:
	bp = c + u
	am = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+19)))
	bq = int32(int64(bp) + int64(int32(20)<<(uint(am)%32)))
	br = g
aK:
	x = br & int32(int64(int32(2)<<(uint(am)%32))+int64(int32(-1)))
	if int32(1)<<(uint(am)%32) < 32769 {
		goto aL
	}
	bs = 2
	cG = *(*int32)(unsafe.Add(a, uint32(bq+int32(uint32(x)>>(uint(bs)%32))*20+x<<(uint(bs)%32)&12)))
	an = cG
aM:
	if an == 0 {
		goto a
	}
	ao = u + -20 + an*20
	ap = c + ao
	cI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cI != g {
		goto aN
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if bt == base.I32_trunc_sat_f64_u(i) {
		n = ao
		goto f
	}
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(ap)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(bt)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b6
	dW = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dX
	cJ = Fn2594(m, b+192, b+176)
	a = m.M
	if cJ != 0 {
		n = ao
		goto f
	}
aN:
	br = x + 1
	goto aK
w:
	cA = Fn2490(m, A)
	a = m.M
	K = cA
	goto v
aC:
	A = base.F64_convert_i32_s(int32(10) << (uint(J) % 32))
	goto aD
aO:
	bo = L + 1
	*(*uint16)(unsafe.Add(a, uint32(bn))) = uint16(bo)
	al = bo
	goto aJ
x:
	bj = w + 1
	goto aH
aI:
	bn = ak + w>>3*20 + w<<1&14
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(bn))))
	if cD == 0 {
		goto aO
	}
	goto x
aL:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(bq+x>>3*20+x<<1&14))))
	an = cH
	goto aM
av:
	if G == 1 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, _consts[61]))
	bx = G * 24
	by = bw + bx
	bz = c + by
	O = int32(*(*uint16)(unsafe.Add(a, uint32(bz)+6)))
	if 11 < uint32(O) {
		goto aP
	}
	if O == 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	ar = c + cQ + 8
	as = 0
aQ:
	cR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cR == g {
		goto aR
	}
	bA = as + 1
	if O != bA {
		ar = ar + 12
		as = bA
		goto aQ
	}
	goto a
y:
	cT = *(*int32)(unsafe.Add(a, uint32(c+bC+bx)+8))
	bD = c + cT + P*12
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if bE == base.I32_trunc_sat_f64_u(i) {
		Q = P
		goto h
	}
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(bD+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(bE)
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b7
	dY = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dZ
	cU = Fn2594(m, b+240, b+224)
	a = m.M
	if cU == 0 {
		goto a
	}
	Q = P
	goto h
aR:
	P = as + 1
	bC = bw
	goto y
aP:
	bB = Fn1585(m, by, O, g)
	a = m.M
	if bB == 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, _consts[61]))
	P = bB
	bC = cS
	goto y
ar:
	bF = -2147483648
	goto as
at:
	bG = 0
	goto au
q:
	cZ = *(*int32)(unsafe.Add(a, _consts[0]))
	ep = *(*float64)(unsafe.Add(a, uint32(b)+416))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+base.I32_trunc_sat_f64_u(ep))+4)))
	U = base.F64_convert_i32_u(c0 & 1)
	goto k
N:
	d5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d6
	Fn1129(m, b+416, b+32)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if cY != 7 {
		goto P
	}
	goto q
O:
	if base.B2i32(b9 == 0) != 0 {
		U = base.F64_convert_i32_u(int32(1))
		goto k
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d4
	cW = Fn2487(m, b+48)
	a = m.M
	U = base.F64_convert_i32_u(base.B2i32(cW == 0))
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aC
	bO = av & 65535
	if bO == 0 {
		goto aS
	}
	db = *(*int32)(unsafe.Add(a, _consts[61]))
	dc = *(*int32)(unsafe.Add(a, uint32(c+db+bO*24)+8))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(c+dc+h*12+16))))
	if j == dd {
		y = c
		p = h
		goto r
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ej
	Fn1504(m, b+432, b+80)
	a = m.M
aS:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if de&16 == 0 {
		goto aT
	}
	df = 0
	dg = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = dg + 1
aT:
	dh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(c+dh+h*20)+16)) = uint8(j)
	y = c
	p = h
	goto r
ah:
	bI = c + c4 + o*24 + 8
	goto ai
aj:
	bJ = 12
	goto ak
al:
	bM = c + bK
	bN = h << 3
	ed = int64(*(*uint8)(unsafe.Add(a, uint32(bM+h+bN&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ed
	eq = *(*float64)(unsafe.Add(a, uint32(bM+bN+h&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = eq
	goto ao
am:
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = z
	*(*float64)(unsafe.Add(a, uint32(R))) = ci
	goto an
s:
	da = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	av = da
	goto l
ap:
	if cd == 0 {
		goto e
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eh
	c9 = Fn2487(m, b+96)
	a = m.M
	if c9 == 0 {
		goto e
	}
	goto s
Q:
	bS = y + bQ
	bT = p << 3
	*(*float64)(unsafe.Add(a, uint32(bS+bT+p&-8+8))) = cl
	*(*uint8)(unsafe.Add(a, uint32(bS+p+bT&-64))) = uint8(aA)
	goto R
z:
	dx = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*uint8)(unsafe.Add(a, uint32(dx+int32(uint32(e)>>4)))) = uint8(do)
	goto c
V:
	if e&8191 != 0 {
		goto c
	}
	goto z
U:
	dr = 0
	ds = *(*int32)(unsafe.Add(a, _consts[60]))
	ax = ds + aw*12
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+2)))
	if dt&8 == dr {
		bZ = aw
		goto aU
	}
	du = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	bZ = du
aU:
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	dw = base.I32_rem_u_s(e-bZ<<13, dv)
	if dw == 0 {
		goto z
	}
	goto c
	goto c
}
func Fn2477(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, c, e int32
	d = m.G0
	a = d - 128
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+116)) = l0
	c = 0
	*(*int32)(unsafe.Add(b, uint32(a)+120)) = 2147483646
	base.MemoryFill(m, a, c, int32(112))
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(c)
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = -1
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 1182
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = a + 116
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = a + 127
	e = Fn2460(m, a, l1, l2)
	b = m.M
	m.G0 = a + 128
	return e
}
