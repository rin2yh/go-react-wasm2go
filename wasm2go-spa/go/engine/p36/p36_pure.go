package p36

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p35"
	"math"
	"unsafe"
)

func Fn143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var H, bj, bk, bl, bm, bn, bo, I, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, J, K, bA, bB, bC, bD, bE, L, bF, bG, bH, N, O int64
	var bI, bJ, P, bK, bL, bM, bN, bO, Q, bP, bQ, bR, bS, r, bT, bU int64
	var R, S, bV, bW, bX, bY, bZ, T, b0, b1, b2, b3, b4, b5, b6, U int64
	var V, b7, b8, b9, W, p, ca, cb, cc, X, cd, ce, cf, Y, cg, s int64
	var Z, aa, ab, ch, ci, cj, ck, cl, ac, ad, ae, cm, cn, co, cp, cq int64
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, af int64
	var cB, b, cC, cD, f, cE, ag, ah, ai, cF, aj, ak, al, am, cG, an int32
	var ao, t, cH, cI, cJ, ap, aq, ar, as, at, cK, cL, cM, au, av, aw int32
	var cN, ax, ay, cO, cP, cQ, cR, az, aA, aB, aC, aD, cS, cT, aE, cU int32
	var cV, aF, aG, aH, aI, cW, aJ, q, cX, cY, cZ, c0, aK, aL, aM, aN int32
	var c1, c2 int32
	var u, c3, g, aO, v, aP, h, aQ, w, aR, c4, i, aS, x, aT, j float64
	var aU, y, aV, d, k, aW, z, aX, aY, aZ, A, a0, l, a1, B, a2 float64
	var n, a3, C, a4, a5, a6, o, a7, D, a8, a9, E, ba, bb, bc, c5 float64
	var c6, c, bd, F, be, c7, c8, bf, c9, e, bg, G, bh, bi, da float64
	H = 0
	cB = m.G0
	b = cB - 880
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = H
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bm
	Fn129(m, b+864, l1, b+592, b+576)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	u = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = u
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = I
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bp
	cD = *(*int32)(unsafe.Add(a, _consts[0]))
	f = cD + l1
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[1]))))
	c3 = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bq
	if I == 1 {
		ag = b + 864
		goto h
	}
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bs
	Fn1001(m, b+800, b+560)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	ag = b + 800
h:
	g = *(*float64)(unsafe.Add(a, uint32(ag)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
j:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bu
	Fn1001(m, b+784, b+544)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
l:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(ai & (ak ^ -1))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = u
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bw
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))))
	c4 = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bx
	i = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
n:
	by = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bz
	Fn1001(m, b+800, b+528)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
p:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	t = am & (ao ^ -1)
	d = base.F64_convert_i32_s(t)
	*(*float64)(unsafe.Add(a, uint32(l3))) = d
	cH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cH == 0 {
		goto q
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = J
	K = 4680960198779600896
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = K
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = J
	Fn1139(m, b+848, b+512, b+496, -1053101416)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if bC == 1 {
		ap = b + 848
		goto r
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bE
	Fn1001(m, b+800, b+480)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	ap = b + 800
r:
	k = *(*float64)(unsafe.Add(a, uint32(ap)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
t:
	aY = base.F64_abs(d)
	if base.F64_lt(aY, float64(9.223372036854776e+18)) != 0 {
		at = t
		goto u
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		as = 0
		goto v
	}
	aZ = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), aZ)), d)
	if base.F64_lt(A, float64(0)) != 0 {
		goto w
	}
	a0 = A
x:
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a0))
v:
	at = as
u:
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(at | ar)
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = L
	Fn1531(m, b+864, b+464, 90568, b+448, 1141208, 1)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = N
	O = 4680961848047042560
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = O
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = O
	Fn1139(m, b+800, b+432, b+416, 1918158314)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = P
	bK = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bK
	if P == 1 {
		au = b + 848
		goto y
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bM
	Fn1001(m, b+784, b+400)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	au = b + 784
y:
	l = *(*float64)(unsafe.Add(a, uint32(au)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto z
	}
	aw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
A:
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bO
	Fn1001(m, b+704, b+384)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	ay = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
C:
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_s(aw & (ay ^ -1))
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Q
	Fn1531(m, b+800, b+368, 90592, b+352, 1141280, 1)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bS
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = r
	if 1 < uint64(r+-1) {
		goto D
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(l5)))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		goto c
	}
b:
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b6
	Fn2612(m, b+800, b+240, 90712, 1141424)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = V
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l5))) = V
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b8
	bb = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.F64_gt(bb, float64(0)) == 0 {
		goto d
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	aE = base.B2i32(b9 == 1)
	bc = bb
E:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = u
	W = int64(*(*uint8)(unsafe.Add(a, uint32(f)+640)))
	c5 = *(*float64)(unsafe.Add(a, uint32(f)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = W
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	ca = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cc
	Fn1682(m, b+800, b+224, b+208, b+192)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = X
	cd = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cd
	if X == 1 {
		aF = b + 832
		goto F
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cf
	Fn1001(m, b+800, b+176)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	aF = b + 800
F:
	c6 = *(*float64)(unsafe.Add(a, uint32(aF)))
	c = base.F64_sub(float64(31), c6)
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto G
	}
	aH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
H:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = c
	Y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = Y
	cg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cg
	aI = base.I32_wrap_i64(Y)
	if aI == 72 {
		goto I
	}
	if aI != 0 {
		goto J
	}
	Fn2501(m, 42, 67560)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		ah = 0
		goto K
	}
	aO = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), aO)), g)
	if base.F64_lt(v, float64(0)) != 0 {
		goto L
	}
	aP = v
M:
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aP))
K:
	ai = ah
	goto j
L:
	aP = base.F64_add(v, aO)
	goto M
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		aj = 0
		goto N
	}
	aQ = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aQ)), h)
	if base.F64_lt(w, float64(0)) != 0 {
		goto O
	}
	aR = w
P:
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aR))
N:
	ak = aj
	goto l
O:
	aR = base.F64_add(w, aQ)
	goto P
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		al = 0
		goto Q
	}
	aS = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aS)), i)
	if base.F64_lt(x, float64(0)) != 0 {
		goto R
	}
	aT = x
S:
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aT))
Q:
	am = al
	goto n
R:
	aT = base.F64_add(x, aS)
	goto S
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		an = 0
		goto T
	}
	aU = float64(4.294967296e+09)
	y = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), aU)), j)
	if base.F64_lt(y, float64(0)) != 0 {
		goto U
	}
	aV = y
V:
	an = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aV))
T:
	ao = an
	goto p
U:
	aV = base.F64_add(y, aU)
	goto V
q:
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
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		aq = 0
		goto W
	}
	aW = float64(4.294967296e+09)
	z = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), aW)), k)
	if base.F64_lt(z, float64(0)) != 0 {
		goto X
	}
	aX = z
Y:
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aX))
W:
	ar = aq
	goto t
X:
	aX = base.F64_add(z, aW)
	goto Y
w:
	a0 = base.F64_add(A, aZ)
	goto x
z:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		av = 0
		goto Z
	}
	a1 = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), a1)), l)
	if base.F64_lt(B, float64(0)) != 0 {
		goto aa
	}
	a2 = B
ab:
	av = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a2))
Z:
	aw = av
	goto A
aa:
	a2 = base.F64_add(B, a1)
	goto ab
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		ax = 0
		goto ac
	}
	a3 = float64(4.294967296e+09)
	C = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), a3)), n)
	if base.F64_lt(C, float64(0)) != 0 {
		goto ad
	}
	a4 = C
ae:
	ax = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a4))
ac:
	ay = ax
	goto C
ad:
	a4 = base.F64_add(C, a3)
	goto ae
c:
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = R
	S = 4680968994872623104
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = S
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = R
	Fn1139(m, b+832, b+320, b+304, 602325391)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if bX == 1 {
		az = b + 832
		goto af
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bZ
	Fn1001(m, b+784, b+288)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	az = b + 784
af:
	o = *(*float64)(unsafe.Add(a, uint32(az)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto ag
	}
	aB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
ah:
	if base.F64_lt(aY, float64(9.223372036854776e+18)) != 0 {
		aD = t
		goto ai
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		aC = 0
		goto aj
	}
	a9 = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), a9)), d)
	if base.F64_lt(E, float64(0)) != 0 {
		goto ak
	}
	ba = E
al:
	aC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ba))
aj:
	aD = aC
ai:
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_s(aD | aB)
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	Fn1531(m, b+800, b+272, 90696, b+256, 1141352, 1)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b4
	goto b
D:
	if r == 0 {
		goto b
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bU
	cP = Fn2487(m, b+336)
	a = m.M
	if cP == 0 {
		goto b
	}
	goto c
ag:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		aA = 0
		goto am
	}
	a7 = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), a7)), o)
	if base.F64_lt(D, float64(0)) != 0 {
		goto an
	}
	a8 = D
ao:
	aA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a8))
am:
	aB = aA
	goto ah
an:
	a8 = base.F64_add(D, a7)
	goto ao
ak:
	ba = base.F64_add(E, a9)
	goto al
d:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 2
	cu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	da = *(*float64)(unsafe.Add(a, uint32(l4)))
	aN = base.B2i32(cu != 1) | base.F64_ne(da, float64(0))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(aN)
	if aN != 1 {
		goto ap
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cA
	Fn131(m, b+800, l1, b+32, b+16, b)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
ap:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	m.G0 = b + 880
	return
G:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		aG = 0
		goto aq
	}
	bd = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), bd)), c)
	if base.F64_lt(F, float64(0)) != 0 {
		goto ar
	}
	be = F
as:
	aG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(be))
aq:
	aH = aG
	goto H
ar:
	be = base.F64_add(F, bd)
	goto as
e:
	if aE&1 != 0 {
		e = bc
		goto at
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ct
	Fn1001(m, b+800, b+48)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	e = c9
at:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto au
	}
	aL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
av:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	aM = aL & int32(int64(int32(1)<<(uint(aH)%32))^int64(int32(-1)))
	bi = base.F64_convert_i32_s(aM)
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bi
	if 0 < aM {
		aE = 1
		bc = bi
		goto E
	}
	goto d
J:
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ad
	ae = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ae
	cm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cn = *(*int64)(unsafe.Add(a, uint32(l5)))
	co = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cm
	Fn1126(m, b+800, b+96, b+80, b+64)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cr
	goto e
I:
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto f
	}
	q = base.I32_trunc_sat_f64_u(c)
aw:
	if 2147483646 < uint32(q) {
		goto g
	}
	if base.F64_ne(c, base.F64_convert_i32_u(q)) != 0 {
		goto g
	}
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = s
	Z = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	Fn2578(m, base.I32_trunc_sat_f64_u(c7), q, b+112)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	ac = s
	bf = float64(-1)
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bf
	goto e
f:
	if base.F64_gt(c, float64(0)) != 0 {
		goto ay
	}
	aJ = 0
az:
	q = aJ
	goto aw
ay:
	aJ = -1
	goto az
g:
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aa
	ab = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ab
	ch = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ci = *(*int64)(unsafe.Add(a, uint32(l5)))
	cj = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ch
	Fn1126(m, b+800, b+160, b+144, b+128)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+808))
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	ac = cl
	bf = c8
	goto ax
au:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		aK = 0
		goto aA
	}
	bg = float64(4.294967296e+09)
	G = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), bg)), e)
	if base.F64_lt(G, float64(0)) != 0 {
		goto aB
	}
	bh = G
aC:
	aK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bh))
aA:
	aL = aK
	goto av
aB:
	bh = base.F64_add(G, bg)
	goto aC
}
func Fn279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, aJ, aK, i, G, aL, aM, H, aN, aO, I, J, K, L, N, aP int64
	var aQ, aR, aS, aT, aU, aV, aW, aX, O, P, Q, R, aY, aZ, a0, a1 int64
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, S, T, U, be int64
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, V, bq, br, bs, bt int64
	var bu, bv, bw, W, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int64
	var bJ, bK, bL, X, Y, Z, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, aa, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int64
	var cb, cc, ab, ac, ad, cd, ce, cf, cg, ch, ci, cj, ae int64
	var ck, b, cl, af, cm, u, v, e, j, cn, co, cp, cq, cr, cs, f int32
	var ct, k, ag, cu, cv, cw, cx, w, ah, ai, aj, cy, cz, x, y, z int32
	var cA, cB, ak, cC, al, am, A, l, cD, cE, cF, cG, n, cH, cI, o int32
	var an, ao, ap, g, aq, ar, cJ, cK, cL, cM, cN, cO, cP, as, cQ, at int32
	var au, B, p, cR, cS, cT, cU, q, cV, cW, r, av, aw, ax, s, cX int32
	var ay, cY, cZ, c0, c1, c2, c3 int32
	var C, c4, az, aA, c5, c6, D, aB, aC, aD, aE, E, t, aF, aG, d float64
	var F, h, aH, aI, c7, c8, c9, da, db, dc float64
	_ = cm
	c = 0
	ck = m.G0
	b = ck - 1136
	m.G0 = b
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
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aK
	Fn280(m, b+1120, l1, b+880)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	i = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if i != 1 {
		goto m
	}
	if base.F64_ne(C, float64(2)) != 0 {
		goto n
	}
o:
	u = 5232
	v = 5224
e:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	j = e + l1
	G = int64(*(*uint8)(unsafe.Add(a, uint32(j+u))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = G
	c4 = *(*float64)(unsafe.Add(a, uint32(j+v)))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = c4
	if G != 6 {
		goto p
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aM
	Fn1507(m, b+1024, b+752)
	a = m.M
	H = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if 1 < uint64(H+-1) {
		goto q
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) == 1 {
		goto f
	}
g:
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	f = Fn2481(m, cs, 72)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	k = e + f
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f + 16
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a9
	Fn2575(m, f, ag, b+608)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bb
	Fn2575(m, f, 1, b+592)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bd
	Fn2575(m, f, 2, b+576)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 3
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(f)
	T = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = T
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = U
	be = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = S
	bg = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bg
	Fn1138(m, b+1120, b+560, b+544, b+528)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
h:
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bh
	*(*float64)(unsafe.Add(a, uint32(l4))) = c6
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1040)))
	D = *(*float64)(unsafe.Add(a, uint32(j)+1032))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = base.I64_extend_i32_u(w) & 255
	if 1 < uint32((w+-1)&255) {
		goto r
	}
	aB = float64(0)
	ah = base.F64_gt(D, aB) | base.F64_lt(D, aB)
	if ah != 0 {
		goto i
	}
	if ah != 0 {
		goto s
	}
	aC = float64(1)
t:
	d = aC
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = d
	F = float64(0)
	x = base.F64_gt(d, F) | base.F64_lt(d, F)
	if x != 0 {
		goto u
	}
	h = float64(1)
v:
	if x != 0 {
		goto w
	}
	y = 2
x:
	if x != 0 {
		goto y
	}
	z = 0
z:
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(V+-1) {
		goto A
	}
	aH = *(*float64)(unsafe.Add(a, uint32(l5)))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto j
	}
k:
	if z&base.B2i32(base.I32_trunc_sat_f64_u(h) == 0) != 0 {
		goto B
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bU
	Fn2612(m, b+1120, b+208, 82112, 1181672)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bV
	da = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = da
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bX
	as = b + 1040
	cQ = 2
	at = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(at<<1)+uint32(_consts[6]))))
	B = at * 12
	p = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7])))
	cR = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[8])))
	if uint32(cR) <= uint32(p) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7]))) = p + au
	cS = *(*int32)(unsafe.Add(a, _consts[9]))
	cT = 7
	*(*uint8)(unsafe.Add(a, uint32(cS+int32(uint32(p)>>4)))) = uint8(cT)
	q = p
D:
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(as))) = base.F64_convert_i32_u(q)
	cV = 0
	cW = *(*int32)(unsafe.Add(a, _consts[0]))
	r = cW + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(cQ)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(cV)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	av = q + 16
	aw = 2147483647
	if uint32(av) < uint32(aw) {
		goto E
	}
	ax = aw
F:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ax
	db = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	s = e + base.I32_trunc_sat_f64_u(db)
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(s)+24)) = h
	cX = 1
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(cX)
	ay = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	if ay != 0 {
		goto G
	}
	cY = Fn2581(m, 96624)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(cY)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b0
	Fn1456(m, b+1120, b+192, 1062800, b+176)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
H:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ca
	Fn2439(m, b+1120, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
c:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	m.G0 = b + 1136
	return
a:
	return
d:
	u = 5264
	v = 5256
	goto e
l:
	u = 5248
	v = 5240
	goto e
n:
	if base.F64_ne(C, float64(8)) != 0 {
		goto d
	}
	goto l
m:
	af = base.I32_trunc_sat_f64_u(C)
	cm = base.B2i32(base.I32_wrap_i64(i) != 1)
	if base.I32_wrap_i64(i) != 1 {
		goto I
	}
	if af == 2 {
		goto o
	}
I:
	if base.I32_wrap_i64(i) != 1 {
		goto d
	}
	if af == 8 {
		goto l
	}
	goto d
p:
	O = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = O
	Fn2612(m, b+1056, b+864, 69336, 1470824)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	Q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Q
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = R
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a7
	Fn2440(m, b+1120, b+848, b+832, b+816, b+800, b+784, b+768)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto h
f:
	I = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = I
	Fn2612(m, b+1120, b+720, 69336, 1181456)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = c5
	K = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = K
	L = 7
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = L
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = K
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aX
	Fn2440(m, b+1120, b+704, b+688, b+672, b+656, b+640, b+624)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto h
q:
	if H == 0 {
		goto g
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aO
	cn = Fn2487(m, b+736)
	a = m.M
	if cn == 0 {
		goto g
	}
	goto f
i:
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bl
	aj = Fn2593(m, b+496, 90128, 10)
	a = m.M
	if aj == 0 {
		goto J
	}
	if aj != 0 {
		goto K
	}
	aE = float64(1)
L:
	t = aE
M:
	aF = float64(0)
	if base.F64_gt(t, aF)|base.F64_lt(t, aF) != 1 {
		d = t
		goto b
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bp
	cz = Fn2593(m, b+464, 89576, 5)
	a = m.M
	if cz != 0 {
		goto N
	}
	aG = float64(1)
O:
	d = aG
	goto b
r:
	if w&255 != 0 {
		goto P
	}
	d = float64(1)
	goto b
s:
	aC = float64(0)
	goto t
P:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bj
	ai = Fn2487(m, b+512)
	a = m.M
	if ai != 0 {
		goto i
	}
	if ai != 0 {
		goto Q
	}
	aD = float64(1)
R:
	d = aD
	goto b
Q:
	aD = float64(0)
	goto R
J:
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bn
	cy = Fn2593(m, b+480, 90072, 9)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 2
	if cy != 0 {
		goto S
	}
	E = float64(1)
T:
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = E
	t = E
	goto M
K:
	aE = float64(0)
	goto L
S:
	E = float64(0)
	goto T
N:
	aG = float64(0)
	goto O
u:
	h = F
	goto v
w:
	y = 0
	goto x
y:
	z = -1
	goto z
j:
	if z&base.B2i32(base.I32_trunc_sat_f64_u(h) == 0) != 0 {
		goto U
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bt
	Fn2612(m, b+1120, b+432, 82112, 1181528)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bu
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = c7
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bw
	ak = b + 1040
	cC = 2
	al = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[6]))))
	A = al * 12
	l = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[7])))
	cD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[8])))
	if uint32(cD) <= uint32(l) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[7]))) = l + am
	cE = *(*int32)(unsafe.Add(a, _consts[9]))
	cF = 7
	*(*uint8)(unsafe.Add(a, uint32(cE+int32(uint32(l)>>4)))) = uint8(cF)
	n = l
W:
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_convert_i32_u(n)
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	o = cI + n
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(cC)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(cH)
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 65536
	an = n + 16
	ao = 2147483647
	if uint32(an) < uint32(ao) {
		goto X
	}
	ap = ao
Y:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ap
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	g = e + base.I32_trunc_sat_f64_u(c8)
	aq = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	if ar != 0 {
		goto Z
	}
	cJ = Fn2581(m, 96592)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(cJ)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = W
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bz
	Fn1456(m, b+1120, b+416, 1062728, b+400)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
aa:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bJ
	Fn2439(m, b+1120, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto c
A:
	if V == 0 {
		goto k
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = br
	cA = Fn2487(m, b+448)
	a = m.M
	if cA == 0 {
		goto k
	}
	goto j
U:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bL
	Fn2612(m, b+1120, b+304, 82112, 1181600)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = c9
	X = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = X
	Y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Y
	Z = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = X
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	Fn2439(m, b+1120, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto c
V:
	cG = Fn2503(m, am, 7)
	a = m.M
	n = cG
	goto W
X:
	ap = an
	goto Y
Z:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(ar)
	goto aa
B:
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cc
	Fn2612(m, b+1120, b+80, 82112, 1181744)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	dc = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = dc
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ab
	ac = 2
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ac
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	Fn2439(m, b+1120, b+64, b+48, b+32, b+16, b)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto c
C:
	cU = Fn2503(m, au, 7)
	a = m.M
	q = cU
	goto D
E:
	ax = av
	goto F
G:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(ay)
	goto H
}
func Fn319(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, z, G, aR, aS, aT, aU, aV, aW, aX, aY, A, q, H, aZ, a0 int64
	var a1, I, B, a2, a3, J, a4, K, L, N, O, P, a5, a6, a7, a8 int64
	var a9, Q, R, h, S, T, U, ba, e, bb, bc, bd, be, bf, bg, V int64
	var bh, W, X, Y, bi, bj, Z, bk, bl, aa, bm, bn, bo, ab, bp, bq int64
	var br, ac, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, ad, bC, bD, bE int64
	var ae, af, i, ag, ah, ai, bF, aj, ak, f, bG, bH int64
	var bI, b, r, c, bJ, bK, bL, bM, s, bN, bO, bP, al, bQ, am, an int32
	var bR, bS, bT, o, l, bU, j, ao, ap, bV, t, aq, ar, as, C, u int32
	var bW, bX, bY, n, p, bZ, b0, b1, b2, D, b3, at, b4, au, av, b5 int32
	var b6, b7, aw, b8, b9, ca, cb, ax, cc, ay, az, E, v, cd, ce, cf int32
	var cg, w, ch, ci, x, aA, aB, aC, g, cj, ck, aD, cl, cm, cn, F int32
	var aE, co, aF, cp, aG, aH, cq, cr, cs, ct, cu, aI, cv, aJ, aK, cw int32
	var cx, cy, cz, cA, cB, cC, cD int32
	var k, aL, cE, cF, aM, y, cG, aN, cH, cI, cJ, cK, cL, aO, cM, aP float64
	var cN, cO, cP, cQ, cR, cS, cT, cU, aQ, cV, cW, cX, cY float64
	d = 0
	bI = m.G0
	b = bI - 1088
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	k = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	c = r + l1
	aL = *(*float64)(unsafe.Add(a, uint32(c)+2840))
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2848)))
	if z != 7 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(aL) != 0 {
		goto g
	}
	G = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	cE = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = G
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aR
	Fn2612(m, b+1024, b+576, 87824, 1272104)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if bK != 7 {
		goto n
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	if base.I32_trunc_sat_f64_u(cF) == 0 {
		goto o
	}
n:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aT
	Fn2612(m, b+1040, b+560, 87936, 1272176)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aV
	s = b + 1056
h:
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2864)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 37
	aM = *(*float64)(unsafe.Add(a, uint32(c)+2856))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = k
	q = int64(*(*uint32)(unsafe.Add(a, uint32(s)+8)))
	y = *(*float64)(unsafe.Add(a, uint32(s)))
	if A != 7 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(aM) != 0 {
		goto i
	}
	H = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	cG = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = H
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aZ
	Fn2612(m, b+1008, b+528, 87936, 1272320)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
p:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = a1
	I = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = I
	aN = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	B = I & 4294967295
	if B != 7 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(aN) == 0 {
		goto r
	}
q:
	*(*uint8)(unsafe.Add(a, uint32(c)+2864)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(c)+2856)) = aN
	if uint32(base.I32_wrap_i64(B)) < 3 {
		goto b
	}
	bP = 0
	al = *(*int32)(unsafe.Add(a, _consts[12]))
	if al == bP {
		goto b
	}
	if uint32(l1) < uint32(al) {
		goto s
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[13]))
	am = int32(uint32(l1) >> 5)
	an = bQ + am&134217472 + am&224
	a2 = *(*int64)(unsafe.Add(a, uint32(an)))
	a3 = *(*int64)(unsafe.Add(a, uint32(an)+16))
	if a2&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(a3^-1) == 0 {
		goto b
	}
s:
	bR = *(*int32)(unsafe.Add(a, _consts[14]))
	bS = 1
	*(*uint8)(unsafe.Add(a, uint32(bR+int32(uint32(l1)>>9)))) = uint8(bS)
b:
	*(*uint8)(unsafe.Add(a, uint32(c)+2848)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(c)+2840)) = y
	if 3 <= uint32(base.I32_wrap_i64(q)) {
		goto c
	}
d:
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2864)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bE
	cY = *(*float64)(unsafe.Add(a, uint32(c)+2856))
	*(*float64)(unsafe.Add(a, uint32(l0))) = cY
	m.G0 = b + 1088
	return
g:
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = z
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aW
	Fn2612(m, b+928, b+592, 4208, 1272248)
	a = m.M
	bM = m.ExcPending
	if bM == 0 {
		aX = *(*int64)(unsafe.Add(a, uint32(b)+936))
		*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aX
		aY = *(*int64)(unsafe.Add(a, uint32(b)+928))
		*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aY
		s = b + 1024
		goto h
	}
a:
	return
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = 0
	s = b + 1056
	goto h
i:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = A
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a0
	Fn2612(m, b+1008, b+544, 4208, 1272392)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto p
t:
	Fn2501(m, 42, 67560)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn2501(m, 42, 67560)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ae
	af = 4646923167074353152
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ae
	Fn2574(m, n, 0, b+304)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = i
	ag = 4646923167074353152
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ag
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = aO
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	bF = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bF
	Fn776(m, b+928, b+288, b+272, b+256, b+240)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ak
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	Fn984(m, b+816, b+224, b+208, b+192, b+176)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bH
	Fn2499(m, b+160)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cu = 0
	aI = *(*int32)(unsafe.Add(a, _consts[12]))
	if aI == cu {
		goto j
	}
	if uint32(l1) < uint32(aI) {
		goto w
	}
	cv = *(*int32)(unsafe.Add(a, _consts[13]))
	aJ = int32(uint32(l1) >> 5)
	aK = cv + aJ&134217472 + aJ&224
	bC = *(*int64)(unsafe.Add(a, uint32(aK)))
	bD = *(*int64)(unsafe.Add(a, uint32(aK)+16))
	if bC&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bD^-1) == 0 {
		goto j
	}
w:
	cw = *(*int32)(unsafe.Add(a, _consts[14]))
	cx = 1
	*(*uint8)(unsafe.Add(a, uint32(cw+int32(uint32(l1)>>9)))) = uint8(cx)
j:
	goto d
r:
	if q != 7 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(y) != 0 {
		goto k
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	cH = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = cH
	J = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a4
	Fn2612(m, b+928, b+352, 87824, 1272464)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = L
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = N
	O = 7
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = K
	o = b + 336
	l = b + 320
	bU = m.G0
	j = bU - 32
	m.G0 = j
	P = *(*int64)(unsafe.Add(a, uint32(o)+8))
	if P != 1 {
		goto x
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	cI = *(*float64)(unsafe.Add(a, uint32(o)))
	cJ = *(*float64)(unsafe.Add(a, uint32(l)))
	t = base.B2i32(a5 == 1) & base.F64_eq(cI, cJ)
e:
	m.G0 = j + 32
	aq = 72
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[6]))))
	C = ar * 12
	u = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[7])))
	bW = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[8])))
	if uint32(bW) <= uint32(u) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[7]))) = u + as
	bX = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(bX+int32(uint32(u)>>4)))) = uint8(aq)
	n = u
z:
	p = r + n
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	aO = base.F64_convert_i32_u(n)
	if t != 0 {
		goto v
	}
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Q
	R = 4644161193865379840
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	Fn2574(m, n, 0, b+144)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = h
	S = 4644161193865379840
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = h
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = aO
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	ba = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	Fn776(m, b+1072, b+128, b+112, b+96, b+80)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bc
	Fn984(m, b+672, b+64, b+48, b+32, b+16)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = be
	Fn2499(m, b)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*float64)(unsafe.Add(a, uint32(c)+2840)) = y
	D = base.I32_wrap_i64(q)
	*(*uint8)(unsafe.Add(a, uint32(c)+2848)) = uint8(D)
	if uint32(D) < 3 {
		aP = y
		aw = D
		goto A
	}
	b3 = 0
	at = *(*int32)(unsafe.Add(a, _consts[12]))
	if at == b3 {
		goto l
	}
	if uint32(l1) < uint32(at) {
		goto B
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[13]))
	au = int32(uint32(l1) >> 5)
	av = b4 + au&134217472 + au&224
	bf = *(*int64)(unsafe.Add(a, uint32(av)))
	bg = *(*int64)(unsafe.Add(a, uint32(av)+16))
	if bf&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bg^-1) == 0 {
		goto l
	}
B:
	b5 = *(*int32)(unsafe.Add(a, _consts[14]))
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(b5+int32(uint32(l1)>>9)))) = uint8(b6)
l:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2848)))
	cM = *(*float64)(unsafe.Add(a, uint32(c)+2840))
	aP = cM
	aw = b7
A:
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = aP
	V = base.I64_extend_i32_u(aw) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = V
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = V
	Fn2612(m, b+928, b+512, 87936, 1272536)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = X
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2848)))
	cN = *(*float64)(unsafe.Add(a, uint32(c)+2840))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Y
	bi = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bi
	Fn2612(m, b+928, b+496, 88784, 1272608)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+928))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+936))
	cP = *(*float64)(unsafe.Add(a, uint32(c)+2840))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = cP
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2848)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Z
	bk = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bk
	Fn2612(m, b+928, b+480, 88800, 1272680)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+928))
	bl = *(*int64)(unsafe.Add(a, uint32(b)+936))
	cR = *(*float64)(unsafe.Add(a, uint32(c)+2840))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = cR
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2848)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aa
	bm = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bm
	Fn2612(m, b+928, b+464, 88816, 1272752)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+928))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+936))
	ax = b + 944
	cc = 5
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<1)+uint32(_consts[6]))))
	E = ay * 12
	v = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[7])))
	cd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[8])))
	if uint32(cd) <= uint32(v) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[7]))) = v + az
	ce = *(*int32)(unsafe.Add(a, _consts[9]))
	cf = 7
	*(*uint8)(unsafe.Add(a, uint32(ce+int32(uint32(v)>>4)))) = uint8(cf)
	w = v
D:
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_convert_i32_u(w)
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[0]))
	x = ci + w
	*(*uint16)(unsafe.Add(a, uint32(x)+2)) = uint16(cc)
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(ch)
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = 65536
	aA = w + 16
	aB = 2147483647
	if uint32(aA) < uint32(aB) {
		goto E
	}
	aC = aB
F:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aC
	cT = *(*float64)(unsafe.Add(a, uint32(b)+944))
	g = r + base.I32_trunc_sat_f64_u(cT)
	cU = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = cU
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(bn)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bo)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(bl)
	cj = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(cj)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = cO
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = cQ
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = cS
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = 0
	ck = 5
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ck)
	aD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[17])))
	if aD != 0 {
		goto G
	}
	cl = Fn2581(m, 100888)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(cl)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ab
	bp = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = br
	Fn1456(m, b+928, b+448, 1065680, b+432)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
H:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2864)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 37
	aQ = *(*float64)(unsafe.Add(a, uint32(c)+2856))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = k
	if F != 7 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(aQ) != 0 {
		goto m
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+952))
	cV = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	cW = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = cW
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = k
	*(*float64)(unsafe.Add(a, uint32(c)+2856)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = base.I64_extend_i32_u(aE) & 255
	*(*uint8)(unsafe.Add(a, uint32(c)+2864)) = uint8(ac)
	if uint32(base.I32_wrap_i64(ac)) < 3 {
		goto f
	}
	co = 0
	aF = *(*int32)(unsafe.Add(a, _consts[12]))
	if aF == co {
		goto f
	}
	if uint32(l1) < uint32(aF) {
		goto I
	}
	cp = *(*int32)(unsafe.Add(a, _consts[13]))
	aG = int32(uint32(l1) >> 5)
	aH = cp + aG&134217472 + aG&224
	bs = *(*int64)(unsafe.Add(a, uint32(aH)))
	bt = *(*int64)(unsafe.Add(a, uint32(aH)+16))
	if bs&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bt^-1) == 0 {
		goto f
	}
I:
	cq = *(*int32)(unsafe.Add(a, _consts[14]))
	cr = 1
	*(*uint8)(unsafe.Add(a, uint32(cq+int32(uint32(l1)>>9)))) = uint8(cr)
f:
	if aE&255 == 0 {
		goto u
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bx
	Fn1531(m, b+992, b+384, 87936, b+368, 1272824, 1)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto d
x:
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ap = base.I32_wrap_i64(P)
	if ap&-129 != 67 {
		goto J
	}
	if ao&-129 == 67 {
		a6 = *(*int64)(unsafe.Add(a, uint32(o)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = a6
		a7 = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = a7
		a8 = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(j))) = a8
		a9 = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = a9
		bV = Fn2594(m, j+16, j)
		a = m.M
		t = bV
		goto e
	}
J:
	if ap != ao {
		t = 0
		goto e
	}
	cK = *(*float64)(unsafe.Add(a, uint32(o)))
	cL = *(*float64)(unsafe.Add(a, uint32(l)))
	t = base.B2i32(base.I32_trunc_sat_f64_u(cK) == base.I32_trunc_sat_f64_u(cL))
	goto e
y:
	bY = Fn2503(m, as, aq)
	a = m.M
	n = bY
	goto z
C:
	cg = Fn2503(m, az, 7)
	a = m.M
	w = cg
	goto D
E:
	aC = aA
	goto F
G:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(aD)
	goto H
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = base.I64_extend_i32_u(F)
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = aQ
	if F == 0 {
		goto t
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bB
	Fn1531(m, b+992, b+416, 4208, b+400, 1272896, 1)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(c)+2856)) = cX
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*uint8)(unsafe.Add(a, uint32(c)+2864)) = uint8(ad)
	if uint32(base.I32_wrap_i64(ad)) < 3 {
		goto d
	}
	goto c
	goto c
}
func Fn361(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, P, av, aw, ax, Q, ay, az, aA, aB, aC, aD, aE, q, aF, aG int64
	var d, aH, y, R, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var aU, aV, k, S, aW, aX, e, aY, z, T, aZ, a0, A, a1, a2, a3 int64
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, r, bi int64
	var bj, bk, bl, U, bm, bn, bo, bp, bq, br, bs, bt, V, B, f, bu int64
	var C, W, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int64
	var s, bJ, bK, bL, bM, bN, bO, bP, bQ, D, bR, bS, bT, bU, bV, bW int64
	var bX int64
	var bY, b, g, c, bZ, b0, b1, b2, E, t, b3, X, h, Y, F, b4 int32
	var b5, b6, Z, b7, b8, b9, ca, cb, G, aa, i, ab, H, cc, cd, ce int32
	var ac, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, I, ad, ae, j int32
	var af, J, cq, cr, cs, ag, ct, cu, cv, cw, cx, cy, cz int32
	var cA, ah, ai, aj, u, ak, l, cB, al, cC, w, x, am, n, cD, an float64
	var cE, K, cF, L, ao, ap, aq, cG, cH, ar, N, o, cI, as, cJ, v float64
	var at, O, au float64
	_ = b3
	p = 0
	bY = m.G0
	b = bY - 704
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = p
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	c = g + l1
	cA = *(*float64)(unsafe.Add(a, uint32(c)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cA
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+688)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = P
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = av
	Fn1683(m, b+672, b+544, b+528)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(Q+-1) {
		goto H
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+672))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto p
	}
q:
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aD
	Fn2612(m, b+688, b+496, 91752, 1157120)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = aj
	aE = *(*int64)(unsafe.Add(a, uint32(b)+696))
	q = aE
	u = aj
I:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = q
	if 1 < uint64(q+-1) {
		goto J
	}
	ak = float64(0)
	if base.F64_gt(u, ak)|base.F64_lt(u, ak) == 1 {
		goto r
	}
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
g:
	m.G0 = b + 704
	return
a:
	return
p:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	goto g
H:
	if Q == 0 {
		goto q
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = az
	b0 = Fn2487(m, b+512)
	a = m.M
	if b0 == 0 {
		goto q
	}
	goto p
r:
	l = *(*float64)(unsafe.Add(a, uint32(c)+744))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = l
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+752)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = base.I64_extend_i32_u(E) & 255
	t = base.I32_wrap_i64(q)
	b3 = base.B2i32(t != 72)
	if t != 72 {
		goto K
	}
	if E&255 != 1 {
		goto h
	}
	if base.F64_gt(l, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto t
	}
	h = base.I32_trunc_sat_f64_u(l)
L:
	if 2147483646 < uint32(h) {
		goto u
	}
	if base.F64_ne(l, base.F64_convert_i32_u(h)) != 0 {
		goto u
	}
	Y = base.I32_trunc_sat_f64_u(u)
	F = g + Y
	b4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(b4) <= uint32(h) {
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(b5) <= uint32(h) {
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	d = *(*int64)(unsafe.Add(a, uint32(g+b6+h<<3)))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto M
	}
	S = 1
	x = base.F64_reinterpret_i64(d)
N:
	am = float64(0)
	if base.F64_gt(x, am)|base.F64_lt(x, am) != 1 {
		goto i
	}
	r = S
	L = x
v:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = r
	if 1 < uint64(r+-1) {
		goto O
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+672))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto w
	}
x:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	Fn2612(m, b+688, b, 91752, 1157696)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = au
	bX = *(*int64)(unsafe.Add(a, uint32(b)+696))
	q = bX
	u = au
	goto I
J:
	if q == 0 {
		goto s
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aG
	b2 = Fn2487(m, b+480)
	a = m.M
	if b2 == 0 {
		goto s
	}
	goto r
i:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+688)))
	n = *(*float64)(unsafe.Add(a, uint32(c)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = base.I64_extend_i32_u(G) & 255
	if t != 72 {
		goto P
	}
	if G&255 != 1 {
		goto j
	}
	if base.F64_gt(n, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(n, float64(4.294967296e+09)) == 0 {
		goto y
	}
	i = base.I32_trunc_sat_f64_u(n)
Q:
	if 2147483646 < uint32(i) {
		goto z
	}
	if base.F64_ne(n, base.F64_convert_i32_u(i)) != 0 {
		goto z
	}
	ab = base.I32_trunc_sat_f64_u(u)
	H = g + ab
	cc = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(cc) <= uint32(i) {
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(cd) <= uint32(i) {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(H)+4))
	e = *(*int64)(unsafe.Add(a, uint32(g+ce+i<<3)))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto R
	}
	A = 1
	K = base.F64_reinterpret_i64(e)
A:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = K
k:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+616))
	cF = *(*float64)(unsafe.Add(a, uint32(b)+608))
	r = bh
	L = cF
	goto v
S:
	if k == 0 {
		goto i
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aX
	cb = Fn2487(m, b+352)
	a = m.M
	if cb != 0 {
		r = k
		L = w
		goto v
	}
	goto i
B:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = k
	if 1 < uint64(k+-1) {
		goto S
	}
	S = k
	x = w
	goto N
d:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+696))
	cC = *(*float64)(unsafe.Add(a, uint32(b)+688))
	k = aV
	w = cC
	goto B
h:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aU
	Fn1683(m, b+688, b+432, b+416)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto d
K:
	if t&-129 != 67 {
		goto h
	}
	if E&255 != 1 {
		goto h
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aQ
	Fn1086(m, b+688, b+464, b+448)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto d
t:
	if base.F64_gt(l, float64(0)) != 0 {
		goto T
	}
	X = 0
U:
	h = X
	goto L
T:
	X = -1
	goto U
u:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aM
	Fn1683(m, b+688, b+400, b+384)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto d
b:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(Y)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = R
	aI = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aI
	Fn1583(m, b+688, b+368, h)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto d
M:
	if d&4398046511104 == 0 {
		goto V
	}
	Z = b + 688
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+696))
	cB = *(*float64)(unsafe.Add(a, uint32(b)+688))
	y = aH
	al = cB
W:
	if base.I32_wrap_i64(y) != 0 {
		k = y
		w = al
		goto B
	}
	goto b
V:
	y = int64(uint64(d)>>43) & 255
	al = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto W
j:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = be
	Fn1683(m, b+688, b+304, b+288)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bg
	goto k
P:
	if t&-129 != 67 {
		goto j
	}
	if G&255 != 1 {
		goto j
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a8
	Fn1086(m, b+688, b+336, b+320)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ba
	goto k
y:
	if base.F64_gt(n, float64(0)) != 0 {
		goto X
	}
	aa = 0
Y:
	i = aa
	goto Q
X:
	aa = -1
	goto Y
z:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a4
	Fn1683(m, b+608, b+272, b+256)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto k
c:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(ab)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aZ
	Fn1583(m, b+688, b+240, i)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	cE = *(*float64)(unsafe.Add(a, uint32(b)+688))
	A = a0
	K = cE
	goto A
R:
	if e&4398046511104 == 0 {
		goto Z
	}
	ac = b + 688
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+696))
	cD = *(*float64)(unsafe.Add(a, uint32(b)+688))
	z = aY
	an = cD
aa:
	if base.I32_wrap_i64(z) != 0 {
		A = z
		K = an
		goto A
	}
	goto c
Z:
	z = int64(uint64(e)>>43) & 255
	an = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto aa
w:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bl
	Fn2612(m, b+688, b+208, 87824, 1157192)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = U
	aq = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = aq
	bm = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bn
	Fn2612(m, b+688, b+192, 87840, 1157264)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if cm != 7 {
		goto l
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(cG) != 0 {
		goto l
	}
	if base.I32_wrap_i64(U) != 7 {
		goto ab
	}
	if base.I32_trunc_sat_f64_u(aq) == 0 {
		goto m
	}
ab:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bp
	Fn2612(m, b+624, b+176, 87840, 1157336)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if co != 7 {
		goto l
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(cH) == 0 {
		goto m
	}
l:
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = br
	Fn362(m, b+688, b+160)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bt
	ar = *(*float64)(unsafe.Add(a, uint32(l2)))
	V = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if V != 7 {
		goto ac
	}
	if base.I32_trunc_sat_f64_u(ar) == 0 {
		goto m
	}
ac:
	B = V
	N = ar
C:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+688)))
	o = *(*float64)(unsafe.Add(a, uint32(c)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = base.I64_extend_i32_u(I) & 255
	ad = base.I32_wrap_i64(B)
	if ad != 72 {
		goto ad
	}
	if I&255 != 1 {
		goto n
	}
	if base.F64_gt(o, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto D
	}
	j = base.I32_trunc_sat_f64_u(o)
ae:
	if 2147483646 < uint32(j) {
		goto E
	}
	if base.F64_ne(o, base.F64_convert_i32_u(j)) != 0 {
		goto E
	}
	af = base.I32_trunc_sat_f64_u(N)
	J = g + af
	cq = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(cq) <= uint32(j) {
		goto e
	}
	cr = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(cr) <= uint32(j) {
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(J)+4))
	f = *(*int64)(unsafe.Add(a, uint32(g+cs+j<<3)))
	if f == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(f) {
		goto af
	}
	s = 1
	v = base.F64_reinterpret_i64(f)
F:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = s
	if 1 < uint64(s+-1) {
		goto ag
	}
	at = float64(0)
	if base.F64_gt(v, at)|base.F64_lt(v, at) == 1 {
		goto o
	}
G:
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bO
	Fn362(m, b+688, b+16)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bQ
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	D = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if D != 7 {
		B = D
		N = O
		goto C
	}
	if base.I32_trunc_sat_f64_u(O) != 0 {
		B = D
		N = O
		goto C
	}
m:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bS
	goto g
O:
	if r == 0 {
		goto x
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bj
	cj = Fn2487(m, b+224)
	a = m.M
	if cj == 0 {
		goto x
	}
	goto w
f:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+696))
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+688))
	s = bI
	v = cJ
	goto F
n:
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bH
	Fn1683(m, b+688, b+112, b+96)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto f
ad:
	if ad&-129 != 67 {
		goto n
	}
	if I&255 != 1 {
		goto n
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bD
	Fn1086(m, b+688, b+144, b+128)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto f
D:
	if base.F64_gt(o, float64(0)) != 0 {
		goto ah
	}
	ae = 0
ai:
	j = ae
	goto ae
ah:
	ae = -1
	goto ai
E:
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bz
	Fn1683(m, b+688, b+80, b+64)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto f
e:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(af)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	bv = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bv
	Fn1583(m, b+688, b+48, j)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto f
af:
	if f&4398046511104 == 0 {
		goto aj
	}
	ag = b + 688
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+696))
	cI = *(*float64)(unsafe.Add(a, uint32(b)+688))
	C = bu
	as = cI
ak:
	if base.I32_wrap_i64(C) != 0 {
		s = C
		v = as
		goto F
	}
	goto e
aj:
	C = int64(uint64(f)>>43) & 255
	as = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto ak
o:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bM
	goto g
ag:
	if s == 0 {
		goto G
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bK
	cx = Fn2487(m, b+32)
	a = m.M
	if cx == 0 {
		goto G
	}
	goto o
	goto o
}
func Fn388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, w, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, x, aG, aH int64
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, q, aU, aV, aW int64
	var y, z, aX, aY, A, B, aZ, a0, C, a1, a2, D, E, a3, a4, a5 int64
	var a6, a7, a8, a9, ba, h, F, bb, bc, bd, be, G, bf, bg, bh, bi int64
	var i, bj, bk, bl, bm, bn, H, bo, bp, bq, r, br, bs, bt, bu, bv int64
	var bw, bx, by, bz, I, J, bA, bB, bC, bD, K, L, N, O, P, bE int64
	var Q, R, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int64
	var bT, S, bU, bV, bW, T, U, bX, bY, bZ, b0, b1, b2, V int64
	var b3, b, g, d, b4, b5, s, b6, b7, b8, b9, ca, cb, cc, cd, t int32
	var ce, cf, cg, ch, W, ci, X, Y, u, j, cj, ck, cl, cm, k, cn int32
	var co, l, Z, aa, ab, f, ac, ad, cp, cq, cr, cs, ct, cu, cv, cw int32
	var cx, cy, cz, cA, cB, cC, ae, cD, af, ag, v, n, cE, cF, cG, cH int32
	var o, cI, cJ, p, ah, ai, aj, e, cK, cL, cM, ak, cN, cO, cP, cQ int32
	var cR int32
	var cS, cT, al, am, an, ao, ap, aq, cU, ar, as, cV, cW, cX, cY, at float64
	var au, cZ, c0, c1 float64
	c = 0
	b3 = m.G0
	b = b3 - 1232
	m.G0 = b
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = g + l1
	w = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[18]))))
	cS = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = w
	av = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = av
	Fn2612(m, b+1136, b+832, 72304, 1304000)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aD
	Fn1689(m, b+1216, b+816, b+800, b+784, b+768)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 37
	cT = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cT
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[21]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = base.I64_extend_i32_u(s) & 255
	if 1 < uint32((s+-1)&255) {
		goto k
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) == 1 {
		goto g
	}
b:
	cR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cR == 0 {
		goto l
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b2
m:
	m.G0 = b + 1232
	return
a:
	return
g:
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(x+-1) {
		goto n
	}
	an = *(*float64)(unsafe.Add(a, uint32(l4)))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) == 1 {
		goto h
	}
	goto b
k:
	if s&255 == 0 {
		goto b
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aF
	b6 = Fn2487(m, b+752)
	a = m.M
	if b6 == 0 {
		goto b
	}
	goto g
h:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aJ
	Fn155(m, b+1168, l1, b+720)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aL
	Fn2612(m, b+1152, b+704, 104480, 1304072)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aP
	Fn176(m, b+1088, l1, b+688)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aT
	Fn1680(m, b+1072, b+672, b+656)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = q
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aU
	if 1 < uint64(q+-1) {
		goto o
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) != 1 {
		goto c
	}
	goto b
n:
	if x == 0 {
		goto b
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aH
	b7 = Fn2487(m, b+736)
	a = m.M
	if b7 == 0 {
		goto b
	}
	goto h
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = y
	Fn2612(m, b+1216, b+624, 97888, 1304144)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aY
	cU = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	t = *(*int32)(unsafe.Add(a, uint32(b)+1096))
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = A
	if t < 6 {
		goto d
	}
	if base.B2i32(t == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cU) == 0) != 0 {
		goto d
	}
	if t|128 == 195 {
		goto d
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = B
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a0
	C = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = B
	Fn1127(m, b+1216, b+608, b+592)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
p:
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = D
	E = 4681496210698141696
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = D
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a4
	Fn1168(m, b+1056, b+576, b+560)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ba
	Fn1682(m, b+1216, b+544, b+528, b+512)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h
	F = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = h
	if 1 < uint64(h+-1) {
		goto q
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) != 1 {
		goto e
	}
i:
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	ae = b + 1024
	cD = 4
	af = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[6]))))
	v = af * 12
	n = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[7])))
	cE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8])))
	if uint32(cE) <= uint32(n) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[7]))) = n + ag
	cF = *(*int32)(unsafe.Add(a, _consts[9]))
	cG = 7
	*(*uint8)(unsafe.Add(a, uint32(cF+int32(uint32(n)>>4)))) = uint8(cG)
	o = n
s:
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_convert_i32_u(o)
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[0]))
	p = cJ + o
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(cD)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(cI)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 65536
	ah = o + 16
	ai = 2147483647
	if uint32(ah) < uint32(ai) {
		goto t
	}
	aj = ai
u:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aj
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	e = g + base.I32_trunc_sat_f64_u(c1)
	cK = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(cK)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(bT)
	cL = 1793
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(cL)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = c0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4679754584279744512
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	cM = 4
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(cM)
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
	if ak != 0 {
		goto v
	}
	cN = Fn2581(m, 104568)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(cN)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bW
	Fn1456(m, b+1216, b+64, 1067480, b+48)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
w:
	T = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = U
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b0
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn1687(m, b+1216, b+32, b+16, b)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto b
o:
	if q == 0 {
		goto c
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aW
	cc = Fn2487(m, b+640)
	a = m.M
	if cc != 0 {
		goto b
	}
	goto c
d:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = a2
	goto p
e:
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bd
	cV = *(*float64)(unsafe.Add(a, uint32(d)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = cV
	cW = *(*float64)(unsafe.Add(a, uint32(l4)))
	be = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	W = b + 1008
	ci = 2
	X = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[6]))))
	u = X * 12
	j = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	cj = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	if uint32(cj) <= uint32(j) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7]))) = j + Y
	ck = *(*int32)(unsafe.Add(a, _consts[9]))
	cl = 7
	*(*uint8)(unsafe.Add(a, uint32(ck+int32(uint32(j)>>4)))) = uint8(cl)
	k = j
y:
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_convert_i32_u(k)
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	l = co + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(ci)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(cn)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	Z = k + 16
	aa = 2147483647
	if uint32(Z) < uint32(aa) {
		goto z
	}
	ab = aa
A:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ab
	cX = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	f = g + base.I32_trunc_sat_f64_u(cX)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(be)
	ac = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = cW
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	if ad != 0 {
		goto B
	}
	cp = Fn2581(m, 104536)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(cp)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = G
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bh
	Fn1456(m, b+1216, b+480, 1067408, b+464)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
C:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bi
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = i
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bn
	Fn1689(m, l4, b+448, b+432, b+416, b+400)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	cY = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cY
	H = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = H
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bq
	Fn1680(m, l5, b+384, b+368)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = r
	br = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = br
	if 1 < uint64(r+-1) {
		goto D
	}
	at = *(*float64)(unsafe.Add(a, uint32(l5)))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) == 1 {
		goto j
	}
f:
	by = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bz
	Fn2612(m, b+960, b+304, 69736, 1304216)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	I = 4679754584279744512
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = I
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = J
	bA = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bD
	Fn1682(m, b+1216, b+288, b+272, b+256)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = L
	cZ = *(*float64)(unsafe.Add(a, uint32(d)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = cZ
	N = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = N
	O = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = O
	P = int64(*(*uint8)(unsafe.Add(a, uint32(d)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bE
	Fn1685(m, b+1184, b+240, b+224, b+208)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	Q = 4680792523256365056
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = Q
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bI
	Fn283(m, b+1216, l1, b+192, b+176, b+160)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bK
	Fn2612(m, b+944, b+144, 88264, 1304288)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bM
	Fn2612(m, b+928, b+128, 97288, 1304360)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bS
	Fn1682(m, b+1040, b+112, b+96, b+80)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto i
q:
	if h == 0 {
		goto e
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bc
	ch = Fn2487(m, b+496)
	a = m.M
	if ch != 0 {
		goto i
	}
	goto e
x:
	cm = Fn2503(m, Y, 7)
	a = m.M
	k = cm
	goto y
z:
	ab = Z
	goto A
B:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(ad)
	goto C
j:
	bu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bx
	Fn517(m, b+976, b+336, b+320)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto f
D:
	if r == 0 {
		goto f
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bt
	cu = Fn2487(m, b+352)
	a = m.M
	if cu == 0 {
		goto f
	}
	goto j
r:
	cH = Fn2503(m, ag, 7)
	a = m.M
	o = cH
	goto s
t:
	aj = ah
	goto u
v:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(ak)
	goto w
l:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto m
}
func Fn464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, aw, ax, t, ay, az, aA, u, aB, v, e, w, x, y, z, aC int64
	var aD, aE, aF, aG, aH, aI, aJ, A, B, aK, aL, aM, aN, aO, aP, C int64
	var f, D, E, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, F, G, g int64
	var H, I, J, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, p, ba, bb int64
	var bc, bd, be, bf, bg, K, bh, bi, L, bj, bk, N, O, P, Q, bl int64
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, R, S, bz int64
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int64
	var bQ, T, U, V, bR, bS, bT, bU, bV, bW, bX, bY, bZ, W, X, b0 int64
	var b1, Y, Z, b2, b3, aa, ab, ac int64
	var b4, b, b5, b6, ad, i, q, b7, c, ae, b8, af, r, b9, ca, cb int32
	var cc, cd, ce, cf, ag, cg, ah, ai, s, j, ch, ci, cj, ck, k, cl int32
	var cm, l, aj, ak, al, cn, co, cp, cq, cr, cs, ct, cu, cv, am, cw int32
	var cx, cy, cz, an, n, cA, cB, cC, cD, cE, cF, cG, cH, cI, h, cJ int32
	var o, ao, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, ap, aq, cX, ar, as, at, cY, au, av float64
	d = 0
	b4 = m.G0
	b = b4 - 1344
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ax
	Fn2612(m, b+1312, b+952, 105656, 1364768)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = t
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ay
	if base.I32_wrap_i64(t) != 7 {
		goto g
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.I32_trunc_sat_f64_u(cT) != 0 {
		goto g
	}
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aA
	b6 = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = b6 + l1
	cU = *(*float64)(unsafe.Add(a, uint32(ad)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = cU
	u = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[28]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = u
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aB
	i = b + 1168
	q = b + 808
	b7 = m.G0
	c = b7 - 48
	m.G0 = c
	ae = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ae == 6 {
		goto n
	}
	if ae != 33 {
		goto o
	}
	b8 = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	cV = *(*float64)(unsafe.Add(a, uint32(q)))
	r = af + base.I32_trunc_sat_f64_u(cV)
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b9 == b8 {
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ca != 0 {
		goto q
	}
p:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = v
c:
	x = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(c))) = y
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = x
	Fn1221(m, i, c)
	a = m.M
h:
	m.G0 = c + 48
	z = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if 1 < uint64(z+-1) {
		goto r
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto i
	}
j:
	Fn2501(m, 42, 68104)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	m.G0 = b + 1344
	return
k:
	cO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cO != 32 {
		goto s
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bZ
	W = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Fn1421(m, b+1152, b+40, b+24, b+8)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto b
l:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bX
	goto k
e:
	cI = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	h = Fn2481(m, cI, 72)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	o = an + h
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = h + 16
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bM
	Fn2575(m, h, ao, b+216)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bO
	Fn2575(m, h, 1, b+200)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bQ
	Fn2575(m, h, 2, b+184)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 3
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+984)) = base.F64_convert_i32_u(h)
	U = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = U
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	bT = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bT
	Fn1138(m, b+1152, b+168, b+152, b+136)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bV
	goto l
t:
	Fn2501(m, 42, 67560)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a9
	Fn1686(m, b+1152, b+552, b+536)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = p
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ba
	if 1 < uint64(p+-1) {
		goto u
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) != 1 {
		goto f
	}
	goto b
g:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aZ
	Fn1680(m, b+1216, b+936, b+920)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+1224))
	if cv == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = 0
	goto d
n:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	cc = *(*int32)(unsafe.Add(a, _consts[0]))
	cW = *(*float64)(unsafe.Add(a, uint32(q)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+base.I32_trunc_sat_f64_u(cW))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+uint32(_consts[29]))))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(int32(uint32(ce)>>4) & 1)
	goto h
o:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	goto h
q:
	cb = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = *(*int64)(unsafe.Add(a, uint32(af+cb)))
	if e == 0 {
		w = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = w
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = w
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto c
	}
	if e&4398046511104 != 0 {
		Fn2482(m, c+32, e)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
i:
	ag = b + 1280
	cg = 4
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[6]))))
	s = ah * 12
	j = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[7])))
	ch = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8])))
	if uint32(ch) <= uint32(j) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[7]))) = j + ai
	ci = *(*int32)(unsafe.Add(a, _consts[9]))
	cj = 7
	*(*uint8)(unsafe.Add(a, uint32(ci+int32(uint32(j)>>4)))) = uint8(cj)
	k = j
x:
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_convert_i32_u(k)
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	l = cm + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(cg)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(cl)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	aj = k + 16
	ak = 2147483647
	if uint32(aj) < uint32(ak) {
		goto y
	}
	al = ak
z:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = al
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aF
	Fn2612(m, b+1264, b+776, 328, 1364840)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aJ
	Fn1148(m, b+1152, b+760, b+744)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = -2251799813685248
	A = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = B
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = B
	Fn1718(m, b+1248, b+728, b+712, b+696, 0, b+1144)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+1320))
	if cq == 0 {
		goto t
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aP
	Fn1531(m, b+1232, b+680, 105656, b+664, 1364912, 1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = C
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = f
	D = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = f
	E = 4678158093396213760
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f
	Fn1369(m, b+1216, b+648, b+632, b+616)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aS
	Fn1687(m, b+1152, b+600, b+584, b+568)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto d
r:
	if z == 0 {
		goto j
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aD
	cf = Fn2487(m, b+792)
	a = m.M
	if cf == 0 {
		goto j
	}
	goto i
w:
	ck = Fn2503(m, ai, 7)
	a = m.M
	k = ck
	goto x
y:
	al = aj
	goto z
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 2
	cX = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	am = base.I32_trunc_sat_f64_u(cX)
	if am != 0 {
		goto A
	}
	ar = float64(1)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = ar
	if am != 0 {
		goto d
	}
	F = 4678158093396213760
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = F
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = G
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = g
	H = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = g
	Fn1369(m, b+1152, b+904, b+888, b+872)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = J
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a2
	Fn1687(m, b+1152, b+856, b+840, b+824)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = a5
	goto d
A:
	ar = float64(0)
	goto B
f:
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	n = an + l1
	cA = 2
	*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[30]))) = uint8(cA)
	*(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[31]))) = 4607182418800017408
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bg
	Fn1707(m, b+1152, b+504, b+488)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	K = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[32]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = K
	cY = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = cY
	if K != 6 {
		goto C
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bi
	Fn1507(m, b+1032, b+360)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	if 1 < uint64(L+-1) {
		goto D
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+1032))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto m
	}
	goto e
u:
	if p == 0 {
		goto f
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bc
	cz = Fn2487(m, b+520)
	a = m.M
	if cz != 0 {
		goto b
	}
	goto f
C:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = by
	Fn2612(m, b+1184, b+472, 69336, 1480328)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	R = 7
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = R
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = S
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bI
	Fn2440(m, b+1152, b+456, b+440, b+424, b+408, b+392, b+376)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bK
	goto k
m:
	N = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = N
	Fn2612(m, b+1200, b+328, 69336, 1365200)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	P = 7
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = P
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = Q
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bu
	Fn2440(m, b+1152, b+312, b+296, b+280, b+264, b+248, b+232)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bw
	goto l
D:
	if L == 0 {
		goto e
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bk
	cC = Fn2487(m, b+344)
	a = m.M
	if cC == 0 {
		goto e
	}
	goto m
s:
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b1
	Fn2612(m, b+1152, b+120, 31232, 1480400)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	Fn1689(m, b+1152, b+104, b+88, b+72, b+56)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	var G, H, aI, aJ, aK, aL, u, aM, aN, aO, aP, h, aQ, aR, aS, aT int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, I, v, a3, J, a4, a5, K int64
	var q, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, L, N, o, bg, bh int64
	var i, bi, bj, bk, w, x, O, bl, bm, bn, bo, bp, bq, br, bs, bt int64
	var d, bu, bv, bw, bx, P, Q, by, bz, R, bA, bB, bC, S, bD, bE int64
	var bF, e, bG, bH, bI, bJ, bK, bL, T, f, bM, bN, bO, bP, U, bQ int64
	var bR, V, W int64
	var bS, b, bT, bU, bV, bW, bX, X, Y, Z, y, z, aa, r, s, bY int32
	var bZ, b0, b1, b2, ab, j, b3, b4, b5, ac, b6, b7, b8, b9, ca, ad int32
	var cb, ae, af, cc, cd, ce, cf, cg, ch, A, ci, cj, t, ck, cl, cm int32
	var cn, ag, co, cp, cq, cr, cs, ah, ai, ct, cu, cv, aj, ak, al, cw int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var k, am, B, an, cG, g, cH, C, cI, cJ, D, ao, cK, p, l, ap float64
	var E, aq, n, ar, F, as float64
	_, _, _, _, _ = bY, ck, cq, cx, cC
	c = 0
	bS = m.G0
	b = bS - 976
	m.G0 = b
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
	at = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = au
	Fn2612(m, b+928, b+672, 87792, 1249712)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aw
	bU = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if bU != 9 {
		goto o
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ay
	Fn1099(m, b+960, b+640)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aA
p:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if aF == 1 {
		X = b + 928
		goto q
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aH
	Fn1001(m, b+960, b+624)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	X = b + 960
q:
	k = *(*float64)(unsafe.Add(a, uint32(X)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto r
	}
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
s:
	if Z&16 == 0 {
		goto t
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+944))
	y = base.I32_trunc_sat_f64_u(cG)
	G = int64(*(*uint32)(unsafe.Add(a, uint32(b)+952)))
	if G != 7 {
		goto u
	}
	if y == 0 {
		goto g
	}
u:
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = z + l2
	r = z + y
	s = base.I32_wrap_i64(G)
	bY = base.B2i32(s != 72)
	g = float64(0)
v:
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = H
	aI = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = H
	if s != 72 {
		goto w
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(r)))
	u = 1
	C = base.F64_convert_i32_u(bZ)
x:
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = u
	if u != 1 {
		goto y
	}
	if base.F64_lt(g, C) != 0 {
		goto h
	}
g:
	bc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bd
	Fn508(m, b+960, b+416)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
t:
	be = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bf
	Fn2612(m, b+960, b+400, 87840, 1249856)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = N
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l5))) = N
	ch = *(*int32)(unsafe.Add(a, _consts[34]))
	A = ch + 625
	o = 0
z:
	ci = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if ci != 7 {
		goto A
	}
	cK = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(cK) == 0 {
		goto B
	}
A:
	bg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bh
	Fn2612(m, b+960, b+384, 87784, 1249928)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = i
	bi = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bi
	p = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if i != 1 {
		goto C
	}
	if base.F64_eq(p, float64(0)) != 0 {
		goto b
	}
	if base.F64_eq(p, float64(11)) != 0 {
		goto b
	}
	if base.F64_eq(p, float64(15)) != 0 {
		goto b
	}
	if base.F64_eq(p, float64(22)) != 0 {
		goto i
	}
j:
	if o == 6 {
		goto D
	}
	cC = Fn2579(m, A, l2)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
D:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	bM = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	bO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bP
	Fn511(m, b+960, b+368, l2, b+352, b+336, b+320)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
k:
	U = 6
E:
	bQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bR
	Fn2612(m, b+960, b, 87808, 1250288)
	a = m.M
	cF = m.ExcPending
	if cF == 0 {
		V = *(*int64)(unsafe.Add(a, uint32(b)+968))
		*(*int64)(unsafe.Add(a, uint32(b)+936)) = V
		W = *(*int64)(unsafe.Add(a, uint32(b)+960))
		*(*int64)(unsafe.Add(a, uint32(b)+928)) = W
		*(*int64)(unsafe.Add(a, uint32(l5)+8)) = V
		*(*int64)(unsafe.Add(a, uint32(l5))) = W
		o = U
		goto z
	}
a:
	return
o:
	aB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aC
	Fn2612(m, b+960, b+656, 32800, 1249784)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aE
	goto p
r:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		Y = 0
		goto F
	}
	am = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), am)), k)
	if base.F64_lt(B, float64(0)) != 0 {
		goto G
	}
	an = B
H:
	Y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(an))
F:
	Z = Y
	goto s
G:
	an = base.F64_add(B, am)
	goto H
w:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aK
	Fn1690(m, b+960, b+608)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+968))
	cH = *(*float64)(unsafe.Add(a, uint32(b)+960))
	u = aL
	C = cH
	goto x
h:
	if s != 72 {
		goto I
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto l
	}
	j = base.I32_trunc_sat_f64_u(g)
J:
	if 2147483646 < uint32(j) {
		goto m
	}
	if base.F64_ne(g, base.F64_convert_i32_u(j)) != 0 {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(b3) <= uint32(j) {
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(b4) <= uint32(j) {
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = *(*int64)(unsafe.Add(a, uint32(z+b5+j<<3)))
	if h == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(h) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = h
d:
	v = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = v
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a3
	if base.I32_wrap_i64(v) != 0 {
		K = v
		goto L
	}
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(y)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = J
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a4
	Fn1583(m, b+864, b+464, j)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	K = a5
L:
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+864))
	q = K
	D = cJ
M:
	*(*uint8)(unsafe.Add(a, uint32(aa)+3952)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(aa)+3944)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = D
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto e
	}
	ca = 0
	ad = *(*int32)(unsafe.Add(a, _consts[12]))
	if ad == ca {
		goto e
	}
	if uint32(l2) < uint32(ad) {
		goto N
	}
	cb = *(*int32)(unsafe.Add(a, _consts[13]))
	ae = int32(uint32(l2) >> 5)
	af = cb + ae&134217472 + ae&224
	a6 = *(*int64)(unsafe.Add(a, uint32(af)))
	a7 = *(*int64)(unsafe.Add(a, uint32(af)+16))
	if a6&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l2)>>4)))%64))&(a7^-1) == 0 {
		goto e
	}
N:
	cc = *(*int32)(unsafe.Add(a, _consts[14]))
	cd = 1
	*(*uint8)(unsafe.Add(a, uint32(cc+int32(uint32(l2)>>9)))) = uint8(cd)
e:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bb
	Fn872(m, b+960, l2, b+448, b+432)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ao = base.F64_add(g, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ao
	g = ao
	goto v
y:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aP
	b1 = Fn2606(m, b+592, b+576)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != -1 {
		goto g
	}
	goto h
c:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = I
	goto d
f:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	cI = *(*float64)(unsafe.Add(a, uint32(b)+960))
	q = a2
	D = cI
	goto M
I:
	if s&-129 != 67 {
		goto O
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aX
	Fn1086(m, b+960, b+528, b+512)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto f
l:
	if base.F64_gt(g, float64(0)) != 0 {
		goto P
	}
	ab = 0
Q:
	j = ab
	goto J
P:
	ab = -1
	goto Q
m:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aT
	Fn1683(m, b+960, b+496, b+480)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto f
K:
	if h&4398046511104 != 0 {
		ac = b + 960
		*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
O:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a1
	Fn1683(m, b+960, b+560, b+544)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto f
R:
	Fn2501(m, 42, 67560)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	cA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cA == 0 {
		goto S
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bL
T:
	m.G0 = b + 976
	return
n:
	if ai&2 == 0 {
		U = o
		goto E
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if ct == 0 {
		goto R
	}
	P = 4680966246093553664
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = P
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Q
	by = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Q
	Fn1139(m, b+960, b+256, b+240, 1683317157)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = R
	bA = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bA
	if R == 1 {
		aj = b + 864
		goto U
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bC
	Fn1001(m, b+752, b+224)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aj = b + 752
U:
	n = *(*float64)(unsafe.Add(a, uint32(aj)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto V
	}
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
W:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(al & -3)
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = S
	bD = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	bF = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bF
	Fn1531(m, b+960, b+208, 90656, b+192, 1250216, 1)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if o == 6 {
		goto X
	}
	cx = Fn2579(m, A, l2)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
X:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	bG = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	bI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bJ
	Fn511(m, b+960, b+176, l2, b+160, b+144, b+128)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto k
Y:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		ah = 0
		goto Z
	}
	ap = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), ap)), l)
	if base.F64_lt(E, float64(0)) != 0 {
		goto aa
	}
	aq = E
ab:
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aq))
Z:
	ai = ah
	goto n
b:
	bo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bp
	Fn2612(m, b+896, b+112, 4488, 1250000)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bt
	Fn506(m, b+960, l2, float64(8), b+96, b+80)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if o == 6 {
		goto ac
	}
	cq = Fn2579(m, A, l2)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
ac:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	bu = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	bw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bx
	Fn511(m, b+960, b+64, l2, b+48, b+32, b+16)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto k
i:
	bj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bk
	Fn2612(m, b+960, b+304, 87856, 1250072)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	Fn2612(m, b+960, b+288, 90656, 1250144)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = O
	bl = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bl
	if O == 1 {
		ag = b + 896
		goto ad
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bn
	Fn1001(m, b+960, b+272)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ag = b + 960
ad:
	l = *(*float64)(unsafe.Add(a, uint32(ag)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto Y
	}
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
	goto n
C:
	t = base.I32_trunc_sat_f64_u(p)
	ck = base.B2i32(base.I32_wrap_i64(i) != 1)
	if base.I32_wrap_i64(i) != 1 {
		goto ae
	}
	if t == 0 {
		goto b
	}
ae:
	if base.I32_wrap_i64(i) != 1 {
		goto af
	}
	if t == 11 {
		goto b
	}
af:
	if base.I32_wrap_i64(i) != 1 {
		goto ag
	}
	if t == 15 {
		goto b
	}
ag:
	if base.I32_wrap_i64(i) != 1 {
		goto j
	}
	if t != 22 {
		goto j
	}
	goto i
aa:
	aq = base.F64_add(E, ap)
	goto ab
V:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		ak = 0
		goto ah
	}
	ar = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), ar)), n)
	if base.F64_lt(F, float64(0)) != 0 {
		goto ai
	}
	as = F
aj:
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(as))
ah:
	al = ak
	goto W
ai:
	as = base.F64_add(F, ar)
	goto aj
S:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto T
}
func Fn660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aE, b, E, F, aF, aG, aH, aI, G, s, aJ, aK, aL, H, I, aM int32
	var aN, J, t, u, g, K, aO, aP, L, aQ, N, aR, O, P, Q, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, R, a6, S int32
	var T, v, i, a7, a8, a9, ba, j, bb, bc, k, U, V, W, l, d int32
	var bd, be, bf, X, bg, bh, bi, bj, e, bk, bl, bm, bn, bo, bp, h int32
	var bq, n, Y, br, bs, bt, bu, bv, Z, aa, w, o, bw, bx, by, bz int32
	var f, ab, bA, p, bB, bC, bD, bE, x, y, z, bF, ac, ad, A, ae int32
	var af, bG, B, bH int32
	var c, q, bI, bJ, bK, bL, bM, bN, ag, ah, r, bO, bP, bQ, bR, bS int64
	var bT, ai, aj, ak, al, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int64
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, C, cg, ch, am, ci int64
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, an, ct, cu, ao, cv, cw int64
	var cx, cy, ap, aq, ar, cz, cA, cB, cC, cD, cE, cF, cG, cH, as, at int64
	var au, av, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, aw, ax, ay int64
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, az, aA, c4, c5, c6 int64
	var c7, c8, c9, da, db, dc, dd, de int64
	var df, D, aB, dg, dh, di, dj, aC, aD, dk, dl, dm, dn, do float64
	_, _, _, _, _ = aL, aN, aO, aT, aW
	aE = m.G0
	b = aE - 1200
	m.G0 = b
	E = -1
	F = 0
l:
	if E == 1 {
		Q = F
		goto c
	}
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
	Fn631(m, b+1168, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if aG != 0 {
		goto m
	}
	df = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(df) == 0 {
		goto n
	}
m:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = q
	bI = *(*int64)(unsafe.Add(a, uint32(l6)))
	bJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = q
	bK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bL
	Fn1682(m, b+1152, b+712, b+696, b+680)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(l1)
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	G = aI + l1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2800)))
	D = *(*float64)(unsafe.Add(a, uint32(G)+2792))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = base.I64_extend_i32_u(s) & 255
	if 1 < uint32((s+-1)&255) {
		goto o
	}
	aB = float64(0)
	if base.F64_gt(D, aB)|base.F64_lt(D, aB) == 1 {
		goto d
	}
b:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = b1
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+1176))
	if a0 != 0 {
		goto p
	}
	Fn2501(m, 42, 67560)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = b + 1200
	return
q:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = de
	goto f
a:
	bF = int32(m.ExcTag)
	dc = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bF == 0 {
		goto r
	}
	m.ExcPending = 1
s:
	return
n:
	bY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bZ
	goto b
c:
	if Q != 0 {
		goto t
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = r
	bO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l6)))
	bR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = r
	bS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bT
	Fn1682(m, b+928, b+600, b+584, b+568)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = aU + -1
	ai = 2
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ai
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aj
	Fn629(m, b+896, l1, b+552)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
d:
	ag = 2
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ag
	ah = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ah
	Fn629(m, b+960, l1, b+648)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = 0
	H = *(*int32)(unsafe.Add(a, _consts[35]))
	I = H + 1
	*(*int32)(unsafe.Add(a, _consts[35])) = I
	aM = *(*int32)(unsafe.Add(a, _consts[36]))
	if H < aM {
		N = I
		goto g
	}
	aN = 0
	J = *(*int32)(unsafe.Add(a, _consts[35]))
	t = *(*int32)(unsafe.Add(a, _consts[36]))
	if J <= t {
		K = t
		goto u
	}
	u = t
v:
	if u != 0 {
		goto w
	}
	g = 8
x:
	if g < J {
		u = g
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = g
	K = g
u:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[37]))
	L = Fn906(m, aP, K*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[37])) = L
	if L != 0 {
		goto y
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if s&255 == 0 {
		goto b
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bN
	aJ = Fn2487(m, b+664)
	a = m.M
	if aJ == 0 {
		goto b
	}
	goto d
g:
	aR = *(*int32)(unsafe.Add(a, _consts[37]))
	O = aR + N*164 + -164
	P = b + 732
	if P == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	Q = 0
	goto c
y:
	aQ = *(*int32)(unsafe.Add(a, _consts[35]))
	N = aQ
	goto g
w:
	g = u << 1
	goto x
z:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = aX + -1
	ak = 2
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ak
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = al
	bU = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bU
	bV = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = al
	Fn629(m, b+896, l1, b+632)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bX
	Fn2499(m, b+616)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto e
p:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b5
	Fn1531(m, b+1104, b+536, 88784, b+520, 1136096, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+1144))
	if a3 != 0 {
		goto A
	}
	Fn2501(m, 42, 67560)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto e
A:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b9
	Fn1531(m, b+1088, b+504, 87936, b+488, 1136168, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cd
	R = b + 880
	a6 = 5
	S = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[6]))))
	v = S * 12
	i = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[7])))
	a7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8])))
	if uint32(a7) <= uint32(i) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[7]))) = i + T
	a8 = *(*int32)(unsafe.Add(a, _consts[9]))
	a9 = 7
	*(*uint8)(unsafe.Add(a, uint32(a8+int32(uint32(i)>>4)))) = uint8(a9)
	j = i
C:
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_convert_i32_u(j)
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	k = bc + j
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(a6)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(bb)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 65536
	U = j + 16
	V = 2147483647
	if uint32(U) < uint32(V) {
		goto D
	}
	W = V
E:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = W
	ce = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cf
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	dg = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	d = l + base.I32_trunc_sat_f64_u(dg)
	C = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = C
	bd = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bd)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = C
	be = 1793
	*(*uint16)(unsafe.Add(a, uint32(d)+17)) = uint16(be)
	dh = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = dh
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(cg)
	di = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = di
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(ch)
	bf = 5
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bf)
	X = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[40])))
	if X != 0 {
		goto F
	}
	bg = Fn2581(m, 89216)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(bg)
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = am
	Fn1456(m, b+848, b+472, 1059128, b+456)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
G:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(l4))) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cq
	Fn1531(m, b+1136, b+440, 88816, b+424, 1136240, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 37
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cs
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(l1)
	e = l + l1
	an = int64(*(*uint8)(unsafe.Add(a, uint32(e)+3232)))
	dj = *(*float64)(unsafe.Add(a, uint32(e)+3224))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = an
	if an != 6 {
		goto H
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cu
	Fn1507(m, b+832, b+312)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(ao+-1) {
		goto I
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+832))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto h
	}
i:
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cO
	dn = *(*float64)(unsafe.Add(a, uint32(e)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = dn
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	h = Fn2481(m, bp, 72)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	n = l + h
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = h + 16
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cQ
	Fn2575(m, h, Y, b+184)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cS
	Fn2575(m, h, 1, b+168)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 2
	aw = 7
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aw
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ax
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(h)
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aw
	cV = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	Fn1138(m, b+1056, b+152, b+136, b+120)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
J:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cX
K:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c1
	Fn1531(m, l4, b+104, 89152, b+88, 1063664, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = 2
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[6]))))
	w = Z * 12
	o = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[7])))
	bw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[8])))
	if uint32(bw) <= uint32(o) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[7]))) = o + aa
	bx = *(*int32)(unsafe.Add(a, _consts[9]))
	by = 72
	*(*uint8)(unsafe.Add(a, uint32(bx+int32(uint32(o)>>4)))) = uint8(by)
	f = o
M:
	ab = 0
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	p = bA + f
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c3
	Fn2612(m, b+736, b+72, 87936, 1262600)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	Fn2578(m, f, 0, b+56)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c5
	Fn2578(m, f, 1, b+40)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(f)
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bE == 0 {
		goto q
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c9
	x = b + 24
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y < 6 {
		goto j
	}
	if y&2147483519 == 67 {
		goto j
	}
	do = *(*float64)(unsafe.Add(a, uint32(x)))
	if base.B2i32(y != 7)|base.B2i32(base.I32_trunc_sat_f64_u(do) != 0) != 0 {
		z = x
		goto N
	}
j:
	z = b + 8
N:
	da = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = da
	db = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = db
	goto f
B:
	ba = Fn2503(m, T, 7)
	a = m.M
	j = ba
	goto C
D:
	W = U
	goto E
F:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(X)
	goto G
H:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cH
	Fn2612(m, b+768, b+408, 69336, 1475288)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = as
	dl = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = dl
	at = 7
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = at
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = au
	av = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = av
	dm = *(*float64)(unsafe.Add(a, uint32(e)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = av
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = as
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = at
	cM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cN
	Fn2439(m, b+1072, b+392, b+376, b+360, b+344, b+328)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto K
h:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cy
	Fn2612(m, b+1040, b+280, 69336, 1262528)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ap = 7
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ap
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aq
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ar
	dk = *(*float64)(unsafe.Add(a, uint32(e)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ar
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ap
	cE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cF
	Fn2439(m, b+1056, b+264, b+248, b+232, b+216, b+200)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto J
I:
	if ao == 0 {
		goto i
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cw
	bk = Fn2487(m, b+296)
	a = m.M
	if bk == 0 {
		goto i
	}
	goto h
L:
	bz = Fn2503(m, aa, 72)
	a = m.M
	f = bz
	goto M
r:
	ac = int32(dc)
	m.G0 = b
	ad = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	A = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = b + 732
	af = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if af == 0 {
		goto k
	}
	if ae == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(A)))
	if bG == ae {
		goto O
	}
	B = 0
P:
	if B != 0 {
		goto Q
	}
	Fn20(m, A, ad)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	E = B
	F = ad
	goto l
k:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	B = af
	goto P
}
func Fn717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, aC, aD, C, aE, aF, D, aG, aH, aI, E, F, aJ, aK, aL, aM int64
	var G, H, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var a1, a2, a3, a4, a5, a6, a7, I, J, i, n, K, L, a8, a9, ba int64
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int64
	var br, bs, bt, bu, bv, bw, bx, N, by, O, h, P, Q, R, S, bz int64
	var bA, bB, bC, bD, bE, T, U, bF, bG, V, W, X, Y, bH, t, Z int64
	var aa, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, ab, ac, g int64
	var ad, ae, af, bU, e, bV, bW, bX, bY int64
	var bZ, b, b0, b1, b2, f, u, ag, b3, b4, b5, ah, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, j, v, cm, d int32
	var ai, cn, aj, w, co, cp, cq, cr, cs, ct, cu, ak, cv, al, am, x int32
	var o, cw, cx, cy, cz, p, cA, cB, q, an, ao, ap, cC, cD, cE, cF int32
	var cG, y, z, A, cH, cI, aq, ar, as, B, r, cJ, cK, cL, k, s int32
	var at, cM, cN, cO, cP int32
	var au, av, cQ, cR, cS, cT, aw, ax, ay, cU, az, cV, cW, cX, cY, cZ float64
	var c0, c1, c2, c3, c4, c5, c6, aA, aB, l, c7 float64
	c = 0
	bZ = m.G0
	b = bZ - 1232
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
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
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aD
	Fn676(m, b+1216, b+776)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(C+-1) {
		goto n
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto e
	}
f:
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = 72
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[6]))))
	B = ar * 12
	r = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7])))
	cJ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[8])))
	if uint32(cJ) <= uint32(r) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7]))) = r + as
	cK = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(cK+int32(uint32(r)>>4)))) = uint8(aq)
	k = r
p:
	s = cI + k
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = k + 16
	at = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	ab = 4643967679818891264
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ab
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	Fn2574(m, k, at, b+152)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = g
	ad = 4643967679818891264
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = g
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(k)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	bU = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bU
	Fn776(m, b+1200, b+136, b+120, b+104, b+88)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bW
	Fn984(m, b+960, b+72, b+56, b+40, b+24)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bY
	Fn2499(m, b+8)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 2
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = D
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	f = b2 + l1
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aG
	cQ = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = cQ
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[43]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aH
	cR = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = cR
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[45]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aI
	cS = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = cS
	cT = *(*float64)(unsafe.Add(a, uint32(l5)))
	u = base.I32_trunc_sat_f64_u(cT)
	E = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if E == 7 {
		goto q
	}
	ag = base.B2i32(u != 0)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u((base.B2i32(E != 0) | ag) & 1)
s:
	F = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if 1 < uint64(F+-1) {
		goto t
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) == 1 {
		goto g
	}
b:
	I = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = I
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = J
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = i
	n = 7
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = n
	K = 2
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = i
	L = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = L
	c2 = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = c2
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a8
	ba = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = L
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bm
	Fn713(m, l5, l1, b+584, b+568, b+552, b+536, b+520, b+504, b+488, b+472, b+456, b+440, b+424, b+408)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(f)+752)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bn
	c3 = *(*float64)(unsafe.Add(a, uint32(f)+744))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = c3
	bo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bp
	Fn2612(m, b+1088, b+392, 69792, 1314944)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bv
	Fn1685(m, b+896, b+376, b+360, b+344)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bx
	Fn281(m, b+896, l1, b+328)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = c4
	N = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[50]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = N
	by = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = by
	j = b + 800
	v = b + 312
	cm = m.G0
	d = cm - 48
	m.G0 = d
	ai = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if ai == 6 {
		goto u
	}
	if ai != 33 {
		goto v
	}
	cn = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	c5 = *(*float64)(unsafe.Add(a, uint32(v)))
	w = aj + base.I32_trunc_sat_f64_u(c5)
	co = *(*int32)(unsafe.Add(a, uint32(w)))
	if co == cn {
		goto w
	}
	cp = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if cp != 0 {
		goto x
	}
w:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = O
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = O
c:
	Q = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(d))) = R
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Q
	Fn1221(m, j, d)
	a = m.M
h:
	m.G0 = d + 48
	S = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(S+-1) {
		goto y
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto i
	}
j:
	Fn2501(m, 42, 68104)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if C == 0 {
		goto f
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aF
	b1 = Fn2487(m, b+760)
	a = m.M
	if b1 == 0 {
		goto f
	}
	goto e
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 2
	if u != 0 {
		goto z
	}
	aw = float64(0)
A:
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = aw
	if u == 0 {
		goto s
	}
	ag = 1
	goto r
z:
	aw = float64(1)
	goto A
g:
	aL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aM
	Fn2612(m, b+1104, b+728, 105632, 1309904)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if b5 == 2 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = 0
k:
	aN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aO
	Fn2612(m, b+1072, b+712, 99096, 1309976)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if b7 != 0 {
		goto C
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if base.I32_trunc_sat_f64_u(cV) == 0 {
		goto D
	}
C:
	aP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aQ
	Fn2612(m, b+896, b+696, 99096, 1310048)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aR
	cW = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = cW
D:
	aS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aT
	Fn2612(m, b+896, b+680, 91504, 1310120)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if ca != 0 {
		goto E
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.I32_trunc_sat_f64_u(cX) == 0 {
		goto F
	}
E:
	aU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aV
	Fn2612(m, b+896, b+664, 91504, 1310192)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aW
	cY = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = cY
F:
	aX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aY
	Fn2612(m, b+896, b+648, 91648, 1310264)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if cd != 0 {
		goto G
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.I32_trunc_sat_f64_u(cZ) == 0 {
		goto H
	}
G:
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a0
	Fn2612(m, b+896, b+632, 91648, 1310336)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = a1
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = c0
H:
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a3
	Fn2612(m, b+896, b+616, 99488, 1310408)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if cg != 0 {
		goto I
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.I32_trunc_sat_f64_u(c1) == 0 {
		goto b
	}
I:
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a5
	Fn2612(m, b+1056, b+600, 99488, 1310480)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = a7
	goto b
t:
	if F == 0 {
		goto b
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aK
	b3 = Fn2487(m, b+744)
	a = m.M
	if b3 == 0 {
		goto b
	}
	goto g
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 2
	cU = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	ah = base.I32_trunc_sat_f64_u(cU)
	if ah == 1 {
		goto J
	}
	az = float64(0)
K:
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = az
	if ah != 1 {
		goto k
	}
	G = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = G
	H = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = G
	goto k
J:
	az = float64(1)
	goto K
u:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	cr = *(*int32)(unsafe.Add(a, _consts[0]))
	c6 = *(*float64)(unsafe.Add(a, uint32(v)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+base.I32_trunc_sat_f64_u(c6))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+uint32(_consts[29]))))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(int32(uint32(ct)>>4) & 1)
	goto h
v:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto h
x:
	cq = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = *(*int64)(unsafe.Add(a, uint32(aj+cq)))
	if h == 0 {
		P = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = P
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = P
		goto c
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
		goto c
	}
	if h&4398046511104 != 0 {
		Fn2482(m, d+32, h)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto c
i:
	ak = b + 896
	cv = 2
	al = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[6]))))
	x = al * 12
	o = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7])))
	cw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8])))
	if uint32(cw) <= uint32(o) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7]))) = o + am
	cx = *(*int32)(unsafe.Add(a, _consts[9]))
	cy = 7
	*(*uint8)(unsafe.Add(a, uint32(cx+int32(uint32(o)>>4)))) = uint8(cy)
	p = o
M:
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_convert_i32_u(p)
	cA = 0
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	q = cB + p
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(cv)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(cA)
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = 65536
	an = p + 16
	ao = 2147483647
	if uint32(an) < uint32(ao) {
		goto N
	}
	ap = ao
O:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ap
	bB = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bE
	Fn2612(m, b+896, b+280, 328, 1315160)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = U
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = T
	Fn1148(m, b+896, b+264, b+248)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(l5)))
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	W = V + -1
	if 3 < uint64(W) {
		goto d
	}
	switch base.I32_wrap_i64(W) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto P
	}
	X = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(X) {
		goto Q
	}
	Y = X
R:
	t = Y
l:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = t
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aa
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	Fn1718(m, b+896, b+232, b+216, b+200, 1, b+792)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bL
	cG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cG == 0 {
		goto S
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bP
	y = b + 184
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z < 6 {
		goto m
	}
	if z&2147483519 == 67 {
		goto m
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.B2i32(z != 7)|base.B2i32(base.I32_trunc_sat_f64_u(c7) != 0) != 0 {
		A = y
		goto T
	}
m:
	A = b + 168
T:
	bQ = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bR
U:
	m.G0 = b + 1232
	return
y:
	if S == 0 {
		goto j
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bA
	cu = Fn2487(m, b+296)
	a = m.M
	if cu == 0 {
		goto j
	}
	goto i
L:
	cz = Fn2503(m, am, 7)
	a = m.M
	p = cz
	goto M
N:
	ap = an
	goto O
d:
	t = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto l
P:
	if base.F64_ge(l, float64(0)) == 0 {
		goto V
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto d
	}
V:
	bH = Fn2603(m, l)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	t = bH
	goto l
Q:
	Y = 9221120237041090560
	goto R
S:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bT
	goto U
o:
	cL = Fn2503(m, as, aq)
	a = m.M
	k = cL
	goto p
}
func Fn771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var c, O, P, g, Q, R, S, t, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, ad, ae, af, ag, ah, ai, aj, l, n, u, v, ak, al, am int64
	var an, ao, ap, aq, ar, as, at, au, av, w, aw, ax, ay, az, aA, aB int64
	var aC, x, d, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, y int64
	var e, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, z, a1, a2 int64
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, h, i, A int64
	var B, bg, bh, bi, bj, bk, bl, o, C, D, bm, bn, bo, bp, bq, br int64
	var bs, bt, bu, bv, bw, bx, by, E int64
	var bz, b, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, p, q, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, r, s, b5, b6, b7, F, b8, b9, j, ca, G, cb, cc int32
	var f, cd, H, ce, cf, cg int32
	var k, ch, I, J, ci, cj, K, L, N, ck, cl, cm, cn float64
	_, _ = bB, bT
	c = 0
	bz = m.G0
	b = bz - 1040
	m.G0 = b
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
	O = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = P
	Fn2612(m, b+1024, b+816, 87784, 1197224)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	g = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	bB = base.B2i32(g != 1)
	if g != 1 {
		goto g
	}
	if base.F64_ne(k, float64(5))&base.F64_ne(k, float64(6)) != 0 {
		goto g
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = R
	Fn2612(m, b+1024, b+800, 87856, 1197296)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = S
	ch = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = ch
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(t+-1) {
		goto l
	}
	I = *(*float64)(unsafe.Add(a, uint32(l6)))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto h
	}
i:
	a1 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a2
	Fn2612(m, b+1024, b+592, 72672, 1197800)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if a3 != 1 {
		goto j
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	if base.F64_ne(ck, float64(9)) != 0 {
		goto j
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a5
	Fn2612(m, b+976, b+576, 88272, 1197872)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	s = b + 976
m:
	h = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l6))) = h
	i = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = i
	Fn2612(m, b+960, b+496, 97288, 1198160)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = A
	bg = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bj
	Fn1682(m, b+1024, b+480, b+464, b+448)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bl
	Fn2612(m, b+1024, b+432, 97320, 1198232)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = o
	C = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = C
	*(*int64)(unsafe.Add(a, uint32(l7))) = C
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = o
	cl = *(*float64)(unsafe.Add(a, uint32(l7)))
	F = base.I32_trunc_sat_f64_u(cl)
	D = o & 4294967295
	if D != 7 {
		goto n
	}
	if F != 0 {
		goto d
	}
o:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bn
	Fn2612(m, b+1024, b+416, 93920, 1198304)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if ca != 7 {
		f = j
		goto b
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	if base.I32_trunc_sat_f64_u(cm) != 0 {
		f = j
		goto b
	}
	G = j + l2
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(G)+1984)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bo
	cn = *(*float64)(unsafe.Add(a, uint32(G)+1976))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cn
	cb = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if cb == 0 {
		goto p
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bs
	Fn1531(m, b+1024, b+400, 93920, b+384, 1198376, 1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	f = j
b:
	bt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bw
	Fn197(m, b+1024, l2, b+368, b+352)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	H = f + l2
	ce = 2
	*(*uint8)(unsafe.Add(a, uint32(H)+912)) = uint8(ce)
	*(*int64)(unsafe.Add(a, uint32(H)+904)) = 4607182418800017408
c:
	cf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cf == 0 {
		goto q
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = by
r:
	m.G0 = b + 1040
	return
a:
	return
p:
	Fn2501(m, 42, 67560)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if g != 1 {
		goto s
	}
	if base.F64_eq(k, float64(4)) != 0 {
		goto c
	}
s:
	if g != 1 {
		goto e
	}
	if base.F64_ne(k, float64(27)) != 0 {
		goto e
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = at
	Fn197(m, b+1024, l2, b+336, b+320)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l8))) = 0
	au = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = av
	Fn2612(m, b+1024, b+304, 68448, 1198448)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	cj = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = w
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aw
	bP = Fn2593(m, b+288, 88264, 4)
	a = m.M
	if bP == 0 {
		goto e
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ay
	Fn2612(m, b+992, b+272, 87856, 1198520)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
	az = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(l7))) = aA
e:
	aB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aC
	Fn2612(m, b+1024, b+256, 87840, 1198592)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	x = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = x
	*(*float64)(unsafe.Add(a, uint32(l5))) = K
	if base.I32_wrap_i64(x) != 7 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(K) == 0 {
		goto c
	}
t:
	bS = *(*int32)(unsafe.Add(a, _consts[34]))
	bT = Fn2579(m, bS+573, l2)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	aD = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	Fn771(m, b+1024, b+240, l2, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aO
	Fn2612(m, b+1024, b+128, 87808, 1198664)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	y = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = y
	*(*float64)(unsafe.Add(a, uint32(l5))) = L
	if base.I32_wrap_i64(y) != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(L) == 0 {
		goto c
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e
	aP = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	aR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	Fn771(m, b+1024, b+112, l2, b+96, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	Fn2612(m, b+1024, b, 87808, 1198736)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	z = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = z
	*(*float64)(unsafe.Add(a, uint32(l5))) = N
	if base.I32_wrap_i64(z) != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(N) != 0 {
		goto f
	}
	goto c
h:
	V = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = W
	Fn2612(m, b+1024, b+768, 72672, 1197368)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if X != 1 {
		goto k
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	if base.F64_ne(ci, float64(9)) != 0 {
		goto k
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Z
	Fn2612(m, b+976, b+752, 88272, 1197440)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	q = b + 976
u:
	l = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = l
	n = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = l
	Fn2612(m, b+960, b+672, 97272, 1197728)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = v
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = u
	am = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ap
	Fn1689(m, b+1024, b+656, b+640, b+624, b+608)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	f = bM
	goto b
l:
	if t == 0 {
		goto i
	}
	T = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = U
	bD = Fn2487(m, b+784)
	a = m.M
	if bD == 0 {
		goto i
	}
	goto h
k:
	aa = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ab
	Fn2612(m, b+976, b+736, 94288, 1197512)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ad
	bH = Fn2593(m, b+720, 97000, 4)
	a = m.M
	if bH == 0 {
		p = l7
		goto v
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = af
	Fn2612(m, b+944, b+704, 94816, 1197584)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ah
	Fn2612(m, b+928, b+688, 88272, 1197656)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	p = b + 928
v:
	ai = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aj
	q = b + 960
	goto u
j:
	a6 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a7
	Fn2612(m, b+976, b+560, 94288, 1197944)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a9
	b2 = Fn2593(m, b+544, 97000, 4)
	a = m.M
	if b2 == 0 {
		r = l7
		goto w
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bb
	Fn2612(m, b+944, b+528, 94816, 1198016)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bd
	Fn2612(m, b+928, b+512, 88272, 1198088)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	r = b + 928
w:
	be = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bf
	s = b + 960
	goto m
d:
	b8 = *(*int32)(unsafe.Add(a, _consts[0]))
	f = b8
	goto b
n:
	if D != 0 {
		goto d
	}
	if F == 0 {
		goto o
	}
	goto d
q:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto r
}
func Fn916(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, bR, bS, ar, V, bT, bU, as, at, W, au, X, av, aw, t, ax int64
	var ay, az, bV, bW, bX, aA, Y, bY, bZ, aB, aC, Z, aD, aa, aE, aF int64
	var u, aG, aH, aI, b0, aJ, b1, aK, aL, aM, aN, i, b2, b3, aO, aP int64
	var aQ, b4, b5, b6, j, b7, v, ab, ac, ad, aR, b8, aS, b9, ca, cb int64
	var cc, cd, ce, aT, cf, cg, ch, ci, e, aU, cj, ck, cl, aV, aW, cm int64
	var cn, co, cp, cq, cr, cs, ct, f, aX, cu, cv, cw, aY, aZ, cx, cy int64
	var a0, cz, cA, cB, cC, cD, k, cE, p, w, cF, cG, cH, cI, cJ, cK int64
	var cL, x int64
	var cM, b, ae, l, a1, y, a2, a3, cN, n, q, cO, cP, cQ, af, cR int32
	var a4, ag, z, cS, cT, a5, cU, cV, cW, cX, a6, a7, ah, A, cY, cZ int32
	var c0, a8, c1, o, r, c2, c3, c4, ai, c5, a9, aj, B, c6, c7, ba int32
	var c8, c9, da, db, C, dc, dd, bb, D, bc, E, ak, bd, be, de, bf int32
	var bg, bh, df, bi, F, bj, dg, bk, bl, al, G, dh, di, dj, dk, H int32
	var dl, dm, bm, bn, I, am, bo, bp, dn, bq, br, bs, do, dp, bt, dq int32
	var bu, dr, ds, dt, bv, du, bw, dv, g, bx, by, an, J, dw, dx, dy int32
	var dz, s, dA, bz, K, bA, bB, dB, dC, dD, ao, dE, dF, dG, dH, L int32
	var dI, N, bC, dJ, dK, dL, bD, dM, bE, dN, dO, O, dP, P, bF, dQ int32
	var dR, bG, dS, dT, bH, dU, Q, dV, R, bI, dW, dX, bJ, dY, dZ, bK int32
	var d0, d1 int32
	var d2, d, d3, bL, bM, bN, bO, d4, ap, S, aq, d5, bP, d6, h, d7 float64
	var d8, d9, ea, bQ, eb, T, ec, U, ed float64
	_, _, _, _, _, _, _ = cP, cU, cX, c3, c8, db, d1
	c = 0
	cM = m.G0
	b = cM - 768
	m.G0 = b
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
	d2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ae = base.I32_trunc_sat_f64_u(d2) << 4
	d = *(*float64)(unsafe.Add(a, uint32(ae)+uint32(_consts[51])))
	l = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[52])))
	a1 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[53])))
	switch a1 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	default:
	case 8:
		goto z
	case 9:
		goto A
	case 10:
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 2
	if a1 == 7 {
		goto C
	}
	bQ = float64(0)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bQ
	if base.F64_eq(d, float64(0)) != 0 {
		goto E
	}
	bJ = base.I32_trunc_sat_f64_u(d)
	dY = *(*int32)(unsafe.Add(a, _consts[54]))
	if uint32(dY) <= uint32(bJ) {
		goto c
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[55]))
	k = *(*int64)(unsafe.Add(a, uint32(dZ+bJ<<3)))
	if k == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(k) {
		goto F
	}
	x = 1
	U = base.F64_reinterpret_i64(k)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*float64)(unsafe.Add(a, uint32(l0))) = U
b:
	m.G0 = b + 768
	return
g:
	*(*float64)(unsafe.Add(a, _consts[51])) = d
	d1 = 0
	*(*int64)(unsafe.Add(a, _consts[53])) = 6
	ed = *(*float64)(unsafe.Add(a, _consts[56]))
	m.Host.Op(m, base.I32_trunc_sat_f64_u(ed), int32(1))
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = bP
	goto b
B:
	bO = float64(0)
	dt = *(*int32)(unsafe.Add(a, _consts[54]))
	bv = base.I32_trunc_sat_f64_u(d)
	if uint32(dt) <= uint32(bv) {
		ab = c
		S = bO
		goto e
	}
	du = *(*int32)(unsafe.Add(a, _consts[55]))
	j = *(*int64)(unsafe.Add(a, uint32(du+bv<<3)))
	if j == 0 {
		ab = c
		S = bO
		goto e
	}
	if 18444492273895866367 < uint64(j) {
		goto G
	}
	ac = 1
	aq = base.F64_reinterpret_i64(j)
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*float64)(unsafe.Add(a, uint32(l0))) = aq
	goto b
A:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = d
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aO
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aP
	aQ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b4
	Fn917(m, b+592, b+96, b+80)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b6
	Fn2499(m, b+64)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	dp = *(*int32)(unsafe.Add(a, _consts[57]))
	bt = base.I32_trunc_sat_f64_u(d)
	if uint32(dp) <= uint32(bt) {
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, _consts[58]))
	i = *(*int64)(unsafe.Add(a, uint32(dq+bt<<3)))
	if i == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(i) {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = i
i:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b3
	goto b
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	bM = float64(0)
	if base.F64_ne(d, bM) != 0 {
		goto I
	}
	bN = bM
J:
	*(*float64)(unsafe.Add(a, uint32(l0))) = bN
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
t:
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	*(*float64)(unsafe.Add(a, uint32(l0))) = bL
	goto b
x:
	bi = b + 752
	F = base.I32_trunc_sat_f64_u(d)
	bj = l + 4
	if uint32(bj) < 8193 {
		goto K
	}
	dg = Fn2503(m, bj, 195)
	a = m.M
	H = dg
k:
	dl = 0
	dm = *(*int32)(unsafe.Add(a, _consts[0]))
	bm = dm + H
	*(*int32)(unsafe.Add(a, uint32(bm))) = l
	if l == dl {
		goto L
	}
	base.MemoryCopy(m, bm+4, F, l)
L:
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(bi))) = base.F64_convert_i32_u(H)
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if F == 0 {
		goto l
	}
	aK = *(*int64)(unsafe.Add(a, uint32(F+-8)))
	bn = int32(1) << (uint(base.I32_wrap_i64(aK)) % 32)
	I = F - bn
	am = int32(int64(base.I32_wrap_i64(int64(uint64(aK)>>5))) + int64(bn))
	if 32768 < uint32(am+4) {
		goto M
	}
	bo = 32 - base.I32_clz(am+3)
	bp = bo & 65535 << 2
	dn = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(I+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(bo)&65535)%64))+-4))) = dn
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[59]))) = I
N:
	aL = b1
	bL = d3
	goto j
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	goto b
y:
	y = l << 1
	a2 = y + 4
	if uint32(a2) < 8193 {
		goto O
	}
	a3 = 67
	cN = m.G0
	n = cN - 32
	m.G0 = n
	q = a2
m:
	cO = *(*int32)(unsafe.Add(a, _consts[12]))
	if cO != 0 {
		goto P
	}
	Fn2505(m)
	a = m.M
	goto m
f:
	dc = 0
	dd = *(*int32)(unsafe.Add(a, _consts[0]))
	bb = dd + C
	*(*int32)(unsafe.Add(a, uint32(bb))) = l
	D = base.I32_trunc_sat_f64_u(d)
	if y == dc {
		goto Q
	}
	base.MemoryCopy(m, bb+4, D, y)
Q:
	if D == 0 {
		goto n
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(D+-8)))
	bc = int32(1) << (uint(base.I32_wrap_i64(aJ)) % 32)
	E = D - bc
	ak = int32(int64(base.I32_wrap_i64(int64(uint64(aJ)>>5))) + int64(bc))
	if 32768 < uint32(ak+4) {
		goto R
	}
	bd = 32 - base.I32_clz(ak+3)
	be = bd & 65535 << 2
	de = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(E+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(bd)&65535)%64))+-4))) = de
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[59]))) = E
S:
	aL = 67
	bL = base.F64_convert_i32_u(C)
	goto j
O:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+11)>>3))+uint32(_consts[60]))))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a6<<1)+uint32(_consts[6]))))
	ah = a6 * 12
	A = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[7])))
	cY = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[8])))
	if uint32(cY) <= uint32(A) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[7]))) = A + a7
	cZ = *(*int32)(unsafe.Add(a, _consts[9]))
	c0 = 67
	*(*uint8)(unsafe.Add(a, uint32(cZ+int32(uint32(A)>>4)))) = uint8(c0)
	C = A
	goto f
U:
	C = a5
	goto f
V:
	cU = 0
	cV = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = cV
	*(*int32)(unsafe.Add(a, uint32(n))) = q
	bV = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(bV) >> 20)
	cW = *(*int32)(unsafe.Add(a, _consts[63]))
	cX = Fn2475(m, cW, 16784746, n)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = n + 32
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[7]))) = z + a4
	cT = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(cT+int32(uint32(z)>>4)))) = uint8(a3)
	a5 = z
	goto o
P:
	cP = 0
	bR = *(*int64)(unsafe.Add(a, _consts[64]))
	bS = *(*int64)(unsafe.Add(a, _consts[65]))
	ar = bR + bS
	V = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	bT = *(*int64)(unsafe.Add(a, _consts[67]))
	if bT < 51 {
		X = V
		goto X
	}
	bU = *(*int64)(unsafe.Add(a, _consts[68]))
	as = bU << 1
	at = 134217728
	if as < at {
		goto Y
	}
	W = at
Z:
	if V < W {
		goto aa
	}
	au = V
ab:
	X = au
X:
	av = 134217728
	aw = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	if uint64(aw) < uint64(av) {
		goto ac
	}
	t = 0
ad:
	ax = 1048576
	if uint64(ax) < uint64(t) {
		goto ae
	}
	ay = ax
af:
	if uint64(t) < uint64(X) {
		goto ag
	}
	az = X
ah:
	if ar < az {
		goto ai
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn2524(m, ar)
	a = m.M
ai:
	if uint32(q) < 8193 {
		goto aj
	}
	cQ = Fn2525(m, q, a3)
	a = m.M
	a5 = cQ
	goto o
Y:
	W = as
	goto Z
aa:
	au = W
	goto ab
ac:
	t = int64(uint64(av-aw) >> 2)
	goto ad
ae:
	ay = t
	goto af
ag:
	az = ay
	goto ah
aj:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[60]))))
	cR = Fn2523(m, af)
	a = m.M
	if cR == 0 {
		goto V
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[6]))))
	ag = af * 12
	z = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[7])))
	cS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[8])))
	if uint32(cS) <= uint32(z) {
		q = a4
		goto m
	}
	goto W
T:
	a8 = 67
	c1 = m.G0
	o = c1 - 32
	m.G0 = o
	r = a7
p:
	c2 = *(*int32)(unsafe.Add(a, _consts[12]))
	if c2 != 0 {
		goto ak
	}
	Fn2505(m)
	a = m.M
	goto p
al:
	C = ba
	goto f
am:
	c8 = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = c9
	*(*int32)(unsafe.Add(a, uint32(o))) = r
	b0 = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(b0) >> 20)
	da = *(*int32)(unsafe.Add(a, _consts[63]))
	db = Fn2475(m, da, 16784746, o)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = o + 32
	goto al
an:
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[7]))) = B + a9
	c7 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(c7+int32(uint32(B)>>4)))) = uint8(a8)
	ba = B
	goto q
ak:
	c3 = 0
	bW = *(*int64)(unsafe.Add(a, _consts[64]))
	bX = *(*int64)(unsafe.Add(a, _consts[65]))
	aA = bW + bX
	Y = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	bY = *(*int64)(unsafe.Add(a, _consts[67]))
	if bY < 51 {
		aa = Y
		goto ao
	}
	bZ = *(*int64)(unsafe.Add(a, _consts[68]))
	aB = bZ << 1
	aC = 134217728
	if aB < aC {
		goto ap
	}
	Z = aC
aq:
	if Y < Z {
		goto ar
	}
	aD = Y
as:
	aa = aD
ao:
	aE = 134217728
	aF = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	if uint64(aF) < uint64(aE) {
		goto at
	}
	u = 0
au:
	aG = 1048576
	if uint64(aG) < uint64(u) {
		goto av
	}
	aH = aG
aw:
	if uint64(u) < uint64(aa) {
		goto ax
	}
	aI = aa
ay:
	if aA < aI {
		goto az
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn2524(m, aA)
	a = m.M
az:
	if uint32(r) < 8193 {
		goto aA
	}
	c4 = Fn2525(m, r, a8)
	a = m.M
	ba = c4
	goto q
ap:
	Z = aB
	goto aq
ar:
	aD = Z
	goto as
at:
	u = int64(uint64(aE-aF) >> 2)
	goto au
av:
	aH = u
	goto aw
ax:
	aI = aH
	goto ay
aA:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[60]))))
	c5 = Fn2523(m, ai)
	a = m.M
	if c5 == 0 {
		goto am
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[6]))))
	aj = ai * 12
	B = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[7])))
	c6 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[8])))
	if uint32(c6) <= uint32(B) {
		r = a9
		goto p
	}
	goto an
n:
	goto S
R:
	bf = 16
	bg = 32 - base.I32_clz(int32(uint32(ak+65543)>>(uint(bf)%32))+-1)
	bh = bg & 65535 << 2
	df = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(E+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(bg)&65535)%64))<<(uint(bf)%32)+-4))) = df
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[69]))) = E
	goto n
K:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+11)>>3))+uint32(_consts[60]))))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(bk<<1)+uint32(_consts[6]))))
	al = bk * 12
	G = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[7])))
	dh = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[8])))
	if !(uint32(dh) <= uint32(G)) {
		*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[7]))) = G + bl
		di = *(*int32)(unsafe.Add(a, _consts[9]))
		dj = 195
		*(*uint8)(unsafe.Add(a, uint32(di+int32(uint32(G)>>4)))) = uint8(dj)
		H = G
		goto k
	}
	dk = Fn2503(m, bl, 195)
	a = m.M
	H = dk
	goto k
l:
	goto N
M:
	bq = 16
	br = 32 - base.I32_clz(int32(uint32(am+65543)>>(uint(bq)%32))+-1)
	bs = br & 65535 << 2
	do = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(I+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(br)&65535)%64))<<(uint(bq)%32)+-4))) = do
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[69]))) = I
	goto l
I:
	bN = float64(1)
	goto J
H:
	if i&4398046511104 != 0 {
		bu = b + 752
		*(*int64)(unsafe.Add(a, uint32(bu)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bu))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto i
a:
	return
aB:
	dv = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(bx<<1)+uint32(_consts[6]))))
	an = bx * 12
	J = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[7])))
	dw = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[8])))
	if uint32(dw) <= uint32(J) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[7]))) = J + by
	dx = *(*int32)(unsafe.Add(a, _consts[9]))
	dy = 72
	*(*uint8)(unsafe.Add(a, uint32(dx+int32(uint32(J)>>4)))) = uint8(dy)
	s = J
aD:
	dA = 0
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	K = bz + s
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = dA
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 4
	bA = s + 16
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(K))) = dv
	base.MemoryFill(m, bz+bA, int32(0), int32(32))
	bB = g + s
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(bB))) = dB
	*(*float64)(unsafe.Add(a, _consts[51])) = d
	*(*int64)(unsafe.Add(a, _consts[53])) = 6
	*(*float64)(unsafe.Add(a, _consts[71])) = base.F64_convert_i32_u(g + 308)
	*(*int32)(unsafe.Add(a, _consts[72])) = 4
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = d
	dC = *(*int32)(unsafe.Add(a, uint32(g)+304))
	*(*int32)(unsafe.Add(a, _consts[73])) = dC
	d5 = *(*float64)(unsafe.Add(a, _consts[74]))
	m.Host.Op(m, base.I32_trunc_sat_f64_u(d5), int32(2))
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ad
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ad
	bP = base.F64_convert_i32_u(s)
	Fn916(m, b+688, b+448)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	h = float64(0)
r:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = h
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aS
	if b8 != aS {
		goto aE
	}
	if base.F64_lt(h, d6) != 0 {
		goto s
	}
	goto g
e:
	if base.I32_trunc_sat_f64_u(S) == 0 {
		goto aB
	}
	ac = ab
	aq = S
	goto h
G:
	if j&4398046511104 == 0 {
		goto aF
	}
	bw = b + 752
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+752))
	v = b7
	ap = d4
aG:
	if base.I32_wrap_i64(v) != 0 {
		ac = v
		aq = ap
		goto h
	}
	ab = v
	S = ap
	goto e
aF:
	v = int64(uint64(j)>>43) & 255
	ap = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto aG
aC:
	dz = Fn2503(m, by, 72)
	a = m.M
	s = dz
	goto aD
s:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bP
	dG = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if dG == 0 {
		goto aH
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ce
	Fn2612(m, b+672, b+400, 64064, 1050480)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aT
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aT
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = h
	cf = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cg
	L = Fn2481(m, ao, 72)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	N = g + L
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = L + 16
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = bC
	ch = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ci
	Fn2575(m, L, bC, b+384)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(L)
	aU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	cj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aU
	cl = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cl
	Fn1066(m, b+752, b+368, b+352, b+336, b+320)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[53])) = 6
	*(*float64)(unsafe.Add(a, _consts[51])) = d
	dL = *(*int32)(unsafe.Add(a, uint32(b)+760))
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+752))
	bD = g + base.I32_trunc_sat_f64_u(d7)
	dM = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, _consts[73])) = dM
	if dL == 195 {
		goto aI
	}
	bE = 5
aJ:
	*(*int32)(unsafe.Add(a, _consts[72])) = bE
	*(*float64)(unsafe.Add(a, _consts[71])) = base.F64_convert_i32_u(bD + 4)
	d8 = *(*float64)(unsafe.Add(a, _consts[74]))
	m.Host.Op(m, base.I32_trunc_sat_f64_u(d8), int32(2))
	a = m.M
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aV
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aV
	Fn916(m, b+608, b+304)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cr
	Fn1682(m, b+752, b+288, b+272, b+256)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	h = base.F64_add(h, float64(1))
	goto r
aE:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cc
	dE = Fn2606(m, b+432, b+416)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if dE != -1 {
		goto g
	}
	goto s
aH:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = h
	O = Fn2481(m, ao, 72)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	P = g + O
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = O + 16
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = bF
	cs = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ct
	Fn2575(m, O, bF, b+240)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(O)
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f
	aX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	cu = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cw
	Fn1066(m, b+656, b+224, b+208, b+192, b+176)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[53])) = 6
	*(*float64)(unsafe.Add(a, _consts[51])) = d
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	bG = g + base.I32_trunc_sat_f64_u(d9)
	dS = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, _consts[73])) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if dT == 195 {
		goto aK
	}
	bH = 5
aL:
	*(*int32)(unsafe.Add(a, _consts[72])) = bH
	*(*float64)(unsafe.Add(a, _consts[71])) = base.F64_convert_i32_u(bG + 4)
	ea = *(*float64)(unsafe.Add(a, _consts[74]))
	m.Host.Op(m, base.I32_trunc_sat_f64_u(ea), int32(2))
	a = m.M
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aY
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aY
	Fn916(m, b+640, b+160)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	Q = Fn2481(m, ao, 72)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	R = g + Q
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = Q + 16
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = bI
	cx = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cy
	Fn2575(m, Q, bI, b+144)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(Q)
	a0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	cz = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cB
	Fn1136(m, b+752, b+128, b+112)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	h = base.F64_add(h, float64(1))
	goto r
aI:
	bE = 4
	goto aJ
aK:
	bH = 4
	goto aL
C:
	bQ = float64(1)
	goto D
E:
	cC = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cC
	cD = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cD
	goto b
c:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	cF = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b))) = cI
	cJ = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cJ
	cK = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cK
	Fn1689(m, b+752, b+48, b+32, b+16, b)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+760))
	ec = *(*float64)(unsafe.Add(a, uint32(b)+752))
	x = cL
	U = ec
	goto d
F:
	if k&4398046511104 == 0 {
		goto aM
	}
	bK = b + 752
	*(*int64)(unsafe.Add(a, uint32(bK)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	cE = *(*int64)(unsafe.Add(a, uint32(b)+760))
	eb = *(*float64)(unsafe.Add(a, uint32(b)+752))
	p = cE
	T = eb
aN:
	if p == 0 {
		goto c
	}
	if p != 7 {
		x = p
		U = T
		goto d
	}
	if base.I32_trunc_sat_f64_u(T) != 0 {
		x = p
		U = T
		goto d
	}
	goto c
aM:
	p = int64(uint64(k)>>43) & 255
	T = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto aN
}
func Fn936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, aF, aG, aH, aI, r, aJ, aK, s, t, aL, aM, aN, aO, u, v int64
	var aP, aQ, aR, aS, w, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int64
	var a4, a5, a6, a7, a8, a9, ba, x, e, y, z, bb, bc, bd, be, bf int64
	var A, h, bg, bh, bi, bj, bk, i, bl, bm, bn, bo, bp, bq, B, br int64
	var bs, C, D, bt, bu, E, F, G, bv, bw, bx, by, bz, bA, H, bB int64
	var bC, bD, bE, bF, I, J, bG, bH, K, bI, bJ, bK, bL, bM, bN, L int64
	var N, bO, bP, O, P, j, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int64
	var Q, R, b0, b1, S, T, k, b2, b3, U, V, b4, b5, b6, b7, W int64
	var X, b8, b9, Y, Z, ca, cb, cc, cd, aa, ab, ce, cf, ac, ad, cg int64
	var ch, ci, cj int64
	var ck, b, cl, cm, cn, ae, af, co, ag, ah, cp, cq, cr, cs, ct, cu int32
	var ai, f, cv, cw, c, aj, p, cx, cy, cz, ak, cA, cB, cC, cD, cE int32
	var cF, al, cG, am, an, q, l, cH, cI, cJ, cK, n, cL, cM, o, ao int32
	var ap, aq, ar, g, cN, as, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, c2 int32
	var at, au, av, aw, ax, ay, c3, c4, az, aA, aB, aC, c5, c6, c7, aD float64
	var aE float64
	_, _ = cs, ct
	d = 0
	ck = m.G0
	b = ck - 1216
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	cl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cl == 5 {
		goto f
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aI
	Fn921(m, b+1200, b+832, b+816)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if 1 < uint64(r+-1) {
		goto m
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) == 1 {
		goto f
	}
i:
	cs = 0
	aZ = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aZ
	ct = 8
	a0 = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = a0
	a1 = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = a1
	a2 = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	a5 = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a5
	a6 = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a3
	Fn1121(m, b+1152, b+784, b+768)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = a8
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ai != 33 {
		goto n
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ba
	f = b + 1072
	cv = 0
	cw = m.G0
	c = cw - 48
	m.G0 = c
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	c3 = *(*float64)(unsafe.Add(a, uint32(b+752)))
	p = aj + base.I32_trunc_sat_f64_u(c3)
	cx = *(*int32)(unsafe.Add(a, uint32(p)))
	if cx == cv {
		goto o
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if cy != 0 {
		goto p
	}
o:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = x
e:
	z = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = z
	bb = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bb
	ak = base.I32_wrap_i64(z)
	if ak == 33 {
		goto q
	}
	if ak != 6 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665034322607079424
j:
	m.G0 = c + 48
	be = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bf
	cA = Fn2593(m, b+736, 64280, 8)
	a = m.M
	aA = base.F64_convert_i32_s(cA)
s:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = aA
	A = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = A
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = h
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = A
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bk
	Fn1689(m, b+1104, b+720, b+704, b+688, b+672)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = i
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bq
	Fn1689(m, b+1168, b+656, b+640, b+624, b+608)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if 1 < uint64(B+-1) {
		goto t
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) != 1 {
		goto g
	}
u:
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = D
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bu
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = D
	Fn1683(m, b+1184, b+576, b+560)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = F
	G = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = F
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bw
	Fn1683(m, b+1200, b+544, b+528)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	al = b + 992
	cG = 2
	am = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[6]))))
	q = am * 12
	l = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[7])))
	cH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8])))
	if uint32(cH) <= uint32(l) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[7]))) = l + an
	cI = *(*int32)(unsafe.Add(a, _consts[9]))
	cJ = 7
	*(*uint8)(unsafe.Add(a, uint32(cI+int32(uint32(l)>>4)))) = uint8(cJ)
	n = l
w:
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_convert_i32_u(n)
	cL = 0
	cM = *(*int32)(unsafe.Add(a, _consts[0]))
	o = cM + n
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(cG)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(cL)
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 65536
	ao = n + 16
	ap = 2147483647
	if uint32(ao) < uint32(ap) {
		goto x
	}
	aq = ap
y:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aq
	bx = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = by
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	g = ar + base.I32_trunc_sat_f64_u(c5)
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = c6
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bz)
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = c7
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bA)
	cN = 2
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(cN)
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[85])))
	if as != 0 {
		goto z
	}
	cO = Fn2581(m, 64368)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(cO)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = H
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bD
	Fn1456(m, b+992, b+512, 1049832, b+496)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
A:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bF
	I = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = I
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = J
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = J
	Fn1683(m, b+960, b+480, b+464)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(K+-1) {
		goto B
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+960))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) == 1 {
		goto h
	}
k:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = b7
	W = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = W
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = X
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	Fn1683(m, b+992, b+208, b+192)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = Z
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	Fn1531(m, b+992, b+176, 4392, b+160, 1050048, 1)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cd
	aa = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aa
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cf
	Fn1683(m, b+992, b+144, b+128)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ad
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	Fn1531(m, b+992, b+112, 6232, b+96, 1050120, 1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
C:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cj
l:
	m.G0 = b + 1216
	return
f:
	av = *(*float64)(unsafe.Add(a, uint32(l3)))
	s = *(*int64)(unsafe.Add(a, _consts[79]))
	aw = *(*float64)(unsafe.Add(a, _consts[80]))
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if t != 1 {
		goto D
	}
	if s != 1 {
		goto b
	}
	if base.F64_ne(av, aw) != 0 {
		goto b
	}
c:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = w
E:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto l
a:
	return
m:
	if r == 0 {
		goto i
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aK
	cn = Fn2487(m, b+800)
	a = m.M
	if cn == 0 {
		goto i
	}
	goto f
d:
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn1141(m, b+1184, b+16, b)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto E
b:
	ax = *(*float64)(unsafe.Add(a, uint32(l3)))
	u = *(*int64)(unsafe.Add(a, _consts[81]))
	ay = *(*float64)(unsafe.Add(a, _consts[82]))
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if v != 1 {
		goto F
	}
	if u != 1 {
		goto d
	}
	if base.F64_ne(ax, ay) != 0 {
		goto d
	}
	goto c
D:
	ae = base.I32_wrap_i64(s)
	af = base.I32_wrap_i64(t)
	if af&-129 != 67 {
		goto G
	}
	if ae&-129 == 67 {
		goto H
	}
G:
	if af != ae {
		goto b
	}
	if base.I32_trunc_sat_f64_u(av) != base.I32_trunc_sat_f64_u(aw) {
		goto b
	}
	goto c
H:
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	co = Fn2594(m, b+80, b+64)
	a = m.M
	if co != 0 {
		goto c
	}
	goto b
F:
	ag = base.I32_wrap_i64(u)
	ah = base.I32_wrap_i64(v)
	if ah&-129 != 67 {
		goto I
	}
	if ag&-129 == 67 {
		goto J
	}
I:
	if ah != ag {
		goto d
	}
	if base.I32_trunc_sat_f64_u(ax) == base.I32_trunc_sat_f64_u(ay) {
		goto c
	}
	goto d
J:
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aQ
	cp = 0
	aR = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	cq = Fn2594(m, b+48, b+32)
	a = m.M
	if cq == cp {
		goto d
	}
	goto c
n:
	if ai == 6 {
		goto K
	}
	az = float64(0)
L:
	aA = az
	goto s
p:
	cz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = *(*int64)(unsafe.Add(a, uint32(aj+cz)))
	if e == 0 {
		y = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = y
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = y
		goto e
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto e
	}
	if e&4398046511104 != 0 {
		Fn2482(m, c+32, e)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto e
r:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665051914793123840
	goto j
q:
	bc = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bd
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	c4 = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(c4))
	goto j
K:
	az = float64(1)
	goto L
g:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto l
t:
	if B == 0 {
		goto g
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bs
	cD = Fn2487(m, b+592)
	a = m.M
	if cD != 0 {
		goto u
	}
	goto g
v:
	cK = Fn2503(m, an, 7)
	a = m.M
	n = cK
	goto w
x:
	aq = ao
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(as)
	goto A
h:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bL
	bM = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bM
	bN = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bN
	L = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = L
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = N
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = N
	Fn1683(m, b+992, b+432, b+416)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = P
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = O
	Fn1682(m, b+1136, b+400, b+384, b+368)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bV
	Fn1531(m, b+992, b+352, 63808, b+336, 1049904, 1)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bX
	bY = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bY
	bZ = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bZ
	Q = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = Q
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = R
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b1
	Fn1683(m, b+992, b+320, b+304)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = T
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = T
	Fn1682(m, b+992, b+288, b+272, b+256)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = V
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = U
	Fn1531(m, b+992, b+240, 63800, b+224, 1049976, 1)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto C
B:
	if K == 0 {
		goto k
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bJ
	cS = Fn2487(m, b+448)
	a = m.M
	if cS == 0 {
		goto k
	}
	goto h
	goto h
}
func Fn949(m *base.Module, l0 int32) {
	a := m.M
	var bE, bF, b, ad, bG, K, e, p, q, ae, af, bH, g, l, bI, bJ int32
	var bK, L, bL, ag, N, r, bM, bN, ah, bO, bP, bQ, bR, ai, aj, O int32
	var s, bS, bT, bU, ak, bV, h, n, bW, bX, bY, P, bZ, al, Q, t int32
	var b0, b1, am, b2, b3, b4, b5, u, b6, b7, an, b8, b9, ao, ca, R int32
	var cb, ap, cc, aq, cd, ar, as, S, v, ce, cf, cg, ch, w, ci, cj int32
	var x, at, au, av, ck, cl, cm, aw, cn, ax, co, ay, az, T, y, cp int32
	var cq, cr, cs, z, ct, cu, aA, cv, cw, aB, aC, U, A, cx, cy, cz int32
	var cA, i, cB, aD, cC, aE, cD, aF, cE, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, cN, aG, cO, aH, aI, V, B, cP, cQ, cR, cS, C, cT, cU, D int32
	var aJ, aK, aL, cV, cW, cX, cY, cZ, c0, aM, aN, aO, W, E, c1, c2 int32
	var c3, c4, o, c5, aP, F, aQ, aR, aS, c6, c7, c8, c9, da, db, G int32
	var dc, H, aT, dd, de, df, dg, dh, di int32
	var c, dj, dk, aU, X, dl, dm, aV, aW, Y, aX, Z, aY, aZ, I, a0 int64
	var a1, a2, dn, do, dp, a3, aa, dq, dr, a4, a5, ab, a6, ac, a7, a8 int64
	var J, a9, ba, bb, ds, j, dt, du, f, dv, dw, bc, bd, be, bf, dx int64
	var dy, dz, dA, bg, bh, dB, dC, dD, dE, dF, dG, bi, bj, dH, dI, bk int64
	var bl, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX int64
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed int64
	var ee, ef, eg, eh, ei, bm, bn, ej, ek, el, em, en, eo, ep, eq, bo int64
	var er, es, et, eu, ev, bp, k, bq, br, ew, ex, ey, ez, bs, bt, eA int64
	var eB, eC, eD, eE, eF, bu int64
	var d, eG, bv, bw, bx, by, bz, bA, bB, bC, bD float64
	_, _, _, _, _, _, _ = bE, bJ, bO, bR, bX, b2, b5
	bE = 0
	c = 0
	bF = m.G0
	b = bF - 880
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	ad = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = ad + 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	bG = *(*int32)(unsafe.Add(a, _consts[89]))
	K = bG + ad<<4
	d = *(*float64)(unsafe.Add(a, uint32(K)+8))
	e = *(*int32)(unsafe.Add(a, uint32(K)+4))
	p = *(*int32)(unsafe.Add(a, uint32(K)))
	switch p + -4 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	case 11:
		goto p
	}
	if p&-2 != 16 {
		goto q
	}
	ca = *(*int32)(unsafe.Add(a, _consts[90]))
	R = base.I32_trunc_sat_f64_u(d)
	if uint32(ca) <= uint32(R) {
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, _consts[91]))
	f = *(*int64)(unsafe.Add(a, uint32(cb+R<<3)))
	if f == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(f) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
f:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dw
e:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if cc != 0 {
		goto g
	}
	eG = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.I32_trunc_sat_f64_u(eG) != 0 {
		goto g
	}
	if p != 16 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = d
	aq = b + 816
	cd = 2
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[6]))))
	S = ar * 12
	v = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[7])))
	ce = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[8])))
	if uint32(ce) <= uint32(v) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[7]))) = v + as
	cf = *(*int32)(unsafe.Add(a, _consts[9]))
	cg = 7
	*(*uint8)(unsafe.Add(a, uint32(cf+int32(uint32(v)>>4)))) = uint8(cg)
	w = v
u:
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_convert_i32_u(w)
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[0]))
	x = cj + w
	*(*uint16)(unsafe.Add(a, uint32(x)+2)) = uint16(cd)
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(ci)
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = 65536
	at = w + 16
	au = 2147483647
	if uint32(at) < uint32(au) {
		goto v
	}
	av = au
w:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = av
	bc = 6
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bc
	bd = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bd
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = be
	bf = 4682995394802614272
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = be
	Fn1139(m, b+656, b+112, b+96, 132808088)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dA
	Fn1148(m, b+672, b+80, b+64)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	bg = 4682995394802614272
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bg
	bh = 6
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	dB = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dE
	Fn1715(m, b+848, b+48, b+32, b+16)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
x:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bj
	*(*int64)(unsafe.Add(a, uint32(b))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bi
	Fn2634(m, R, b)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
g:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dI
b:
	m.G0 = b + 880
	return
y:
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(l0))) = bu
	goto b
z:
	Fn949(m, b+848)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bp = 6
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bp
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = k
	bq = 7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = k
	br = 4678145998768308224
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = k
	ew = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ex
	Fn984(m, b+688, b+528, b+512, b+496, b+480)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ez
	Fn949(m, b+832)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bs
	bt = 4679166345558884352
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bs
	eA = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eD
	Fn1142(m, b+672, b+464, b+448, b+432, 1390467095)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eF
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	bC = float64(0)
	if base.F64_ne(d, bC) != 0 {
		goto C
	}
	bD = bC
D:
	*(*float64)(unsafe.Add(a, uint32(l0))) = bD
	goto b
E:
	c0 = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[6]))))
	W = aN * 12
	E = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[7])))
	c1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[8])))
	if uint32(c1) <= uint32(E) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[7]))) = E + aO
	c2 = *(*int32)(unsafe.Add(a, _consts[9]))
	c3 = 72
	*(*uint8)(unsafe.Add(a, uint32(c2+int32(uint32(E)>>4)))) = uint8(c3)
	o = E
G:
	c5 = 0
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	F = aP + o
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = c5
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 4
	aQ = o + 16
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(F))) = c0
	base.MemoryFill(m, aP+aQ, int32(0), int32(32))
	aR = aM + o
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	by = float64(0)
	bz = base.F64_convert_i32_u(o)
	if base.F64_gt(d, by) == aS {
		goto H
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	bA = by
I:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bz
	c7 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if c7 == 0 {
		goto J
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bm
	Fn2612(m, b+800, b+416, 64064, 1051416)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	Fn949(m, b+704)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eo
	Fn1682(m, b+832, b+400, b+384, b+368)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
K:
	bB = base.F64_add(bA, float64(1))
	if base.F64_lt(bB, d) != 0 {
		bA = bB
		goto I
	}
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = bz
	goto b
L:
	aG = b + 848
	cO = 2
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1)+uint32(_consts[6]))))
	V = aH * 12
	B = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[7])))
	cP = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[8])))
	if uint32(cP) <= uint32(B) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[7]))) = B + aI
	cQ = *(*int32)(unsafe.Add(a, _consts[9]))
	cR = 7
	*(*uint8)(unsafe.Add(a, uint32(cQ+int32(uint32(B)>>4)))) = uint8(cR)
	C = B
N:
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aG))) = base.F64_convert_i32_u(C)
	cT = 0
	cU = *(*int32)(unsafe.Add(a, _consts[0]))
	D = cU + C
	*(*uint16)(unsafe.Add(a, uint32(D)+2)) = uint16(cO)
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(cT)
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = 65536
	aJ = C + 16
	aK = 2147483647
	if uint32(aJ) < uint32(aK) {
		goto O
	}
	aL = aK
P:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aL
	dX = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dY
	bv = float64(0)
	if base.F64_gt(d, bv) == 0 {
		goto Q
	}
	bw = bv
R:
	Fn949(m, b+720)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d2
	Fn949(m, b+816)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if cX != 1 {
		goto S
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d8
	Fn1126(m, b+800, b+256, b+240, b+224)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
T:
	bx = base.F64_add(bw, float64(1))
	if base.F64_lt(bx, d) != 0 {
		bw = bx
		goto R
	}
Q:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ei
	goto b
U:
	Fn949(m, b+784)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	Fn949(m, b+768)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bk
	bl = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bk
	Fn2612(m, b+832, b+208, 64984, 1051344)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dM
	Fn949(m, b+752)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dW
	Fn2439(m, l0, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto b
s:
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1)+uint32(_consts[6]))))
	U = aB * 12
	A = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[7])))
	cx = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[8])))
	if uint32(cx) <= uint32(A) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[7]))) = A + aC
	cy = *(*int32)(unsafe.Add(a, _consts[9]))
	cz = 37
	*(*uint8)(unsafe.Add(a, uint32(cy+int32(uint32(A)>>4)))) = uint8(cz)
	i = A
W:
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cB+i))) = cv
	aD = 0
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = cC + i + aD
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aE)+16)) = uint8(aD)
	cD = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cD+i)+4)) = 1
	aF = cw + i
	cE = 1
	*(*uint8)(unsafe.Add(a, uint32(aF)+16)) = uint8(cE)
	*(*float64)(unsafe.Add(a, uint32(aF)+8)) = d
	cF = *(*int32)(unsafe.Add(a, _consts[93]))
	cG = Fn2579(m, cF+51, i)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(cG)
	goto x
c:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dG
	goto b
n:
	aw = b + 864
	cn = *(*int32)(unsafe.Add(a, _consts[94]))
	ax = e + 4
	if uint32(ax) < 8193 {
		goto X
	}
	co = Fn2503(m, ax, 195)
	a = m.M
	z = co
h:
	ct = 0
	cu = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = cu + z
	*(*int32)(unsafe.Add(a, uint32(aA))) = e
	if e == ct {
		goto Y
	}
	base.MemoryCopy(m, aA+4, cn+base.I32_trunc_sat_f64_u(d), e)
Y:
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(aw))) = base.F64_convert_i32_u(z)
	goto c
p:
	b9 = *(*int32)(unsafe.Add(a, _consts[95]))
	j = *(*int64)(unsafe.Add(a, uint32(b9+base.I32_trunc_sat_f64_u(d)<<3)))
	if 18444492273895866367 < uint64(j) {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = j
i:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = du
	goto c
o:
	q = e << 1
	ae = q + 4
	if uint32(ae) < 8193 {
		goto aa
	}
	af = 67
	bH = m.G0
	g = bH - 32
	m.G0 = g
	l = ae
j:
	bI = *(*int32)(unsafe.Add(a, _consts[12]))
	if bI != 0 {
		goto ab
	}
	Fn2505(m)
	a = m.M
	goto j
d:
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	an = b7 + u
	*(*int32)(unsafe.Add(a, uint32(an))) = e
	if q == b6 {
		goto ac
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[94]))
	base.MemoryCopy(m, an+4, b8+base.I32_trunc_sat_f64_u(d), q)
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 67
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(u)
	goto c
aa:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+11)>>3))+uint32(_consts[60]))))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[6]))))
	O = ai * 12
	s = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[7])))
	bS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[8])))
	if uint32(bS) <= uint32(s) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[7]))) = s + aj
	bT = *(*int32)(unsafe.Add(a, _consts[9]))
	bU = 67
	*(*uint8)(unsafe.Add(a, uint32(bT+int32(uint32(s)>>4)))) = uint8(bU)
	u = s
	goto d
ae:
	u = ah
	goto d
af:
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = bP
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	dn = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(dn) >> 20)
	bQ = *(*int32)(unsafe.Add(a, _consts[63]))
	bR = Fn2475(m, bQ, 16784746, g)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = g + 32
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[7]))) = r + ag
	bN = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(r)>>4)))) = uint8(af)
	ah = r
	goto k
ab:
	bJ = 0
	dj = *(*int64)(unsafe.Add(a, _consts[64]))
	dk = *(*int64)(unsafe.Add(a, _consts[65]))
	aU = dj + dk
	X = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	dl = *(*int64)(unsafe.Add(a, _consts[67]))
	if dl < 51 {
		Z = X
		goto ah
	}
	dm = *(*int64)(unsafe.Add(a, _consts[68]))
	aV = dm << 1
	aW = 134217728
	if aV < aW {
		goto ai
	}
	Y = aW
aj:
	if X < Y {
		goto ak
	}
	aX = X
al:
	Z = aX
ah:
	aY = 134217728
	aZ = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	if uint64(aZ) < uint64(aY) {
		goto am
	}
	I = 0
an:
	a0 = 1048576
	if uint64(a0) < uint64(I) {
		goto ao
	}
	a1 = a0
ap:
	if uint64(I) < uint64(Z) {
		goto aq
	}
	a2 = Z
ar:
	if aU < a2 {
		goto as
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn2524(m, aU)
	a = m.M
as:
	if uint32(l) < 8193 {
		goto at
	}
	bK = Fn2525(m, l, af)
	a = m.M
	ah = bK
	goto k
ai:
	Y = aV
	goto aj
ak:
	aX = Y
	goto al
am:
	I = int64(uint64(aY-aZ) >> 2)
	goto an
ao:
	a1 = I
	goto ap
aq:
	a2 = a1
	goto ar
at:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[60]))))
	bL = Fn2523(m, L)
	a = m.M
	if bL == 0 {
		goto af
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[6]))))
	N = L * 12
	r = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[7])))
	bM = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[8])))
	if uint32(bM) <= uint32(r) {
		l = ag
		goto j
	}
	goto ag
ad:
	ak = 67
	bV = m.G0
	h = bV - 32
	m.G0 = h
	n = aj
l:
	bW = *(*int32)(unsafe.Add(a, _consts[12]))
	if bW != 0 {
		goto au
	}
	Fn2505(m)
	a = m.M
	goto l
av:
	u = am
	goto d
aw:
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = b3
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	ds = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(ds) >> 20)
	b4 = *(*int32)(unsafe.Add(a, _consts[63]))
	b5 = Fn2475(m, b4, 16784746, h)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = h + 32
	goto av
ax:
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[7]))) = t + al
	b1 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(t)>>4)))) = uint8(ak)
	am = t
	goto m
au:
	bX = 0
	do = *(*int64)(unsafe.Add(a, _consts[64]))
	dp = *(*int64)(unsafe.Add(a, _consts[65]))
	a3 = do + dp
	aa = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	dq = *(*int64)(unsafe.Add(a, _consts[67]))
	if dq < 51 {
		ac = aa
		goto ay
	}
	dr = *(*int64)(unsafe.Add(a, _consts[68]))
	a4 = dr << 1
	a5 = 134217728
	if a4 < a5 {
		goto az
	}
	ab = a5
aA:
	if aa < ab {
		goto aB
	}
	a6 = aa
aC:
	ac = a6
ay:
	a7 = 134217728
	a8 = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	if uint64(a8) < uint64(a7) {
		goto aD
	}
	J = 0
aE:
	a9 = 1048576
	if uint64(a9) < uint64(J) {
		goto aF
	}
	ba = a9
aG:
	if uint64(J) < uint64(ac) {
		goto aH
	}
	bb = ac
aI:
	if a3 < bb {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn2524(m, a3)
	a = m.M
aJ:
	if uint32(n) < 8193 {
		goto aK
	}
	bY = Fn2525(m, n, ak)
	a = m.M
	am = bY
	goto m
az:
	ab = a4
	goto aA
aB:
	a6 = ab
	goto aC
aD:
	J = int64(uint64(a7-a8) >> 2)
	goto aE
aF:
	ba = J
	goto aG
aH:
	bb = ba
	goto aI
aK:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[60]))))
	bZ = Fn2523(m, P)
	a = m.M
	if bZ == 0 {
		goto aw
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[6]))))
	Q = P * 12
	t = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[7])))
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[8])))
	if uint32(b0) <= uint32(t) {
		n = al
		goto l
	}
	goto ax
Z:
	if j&4398046511104 != 0 {
		ao = b + 672
		*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto i
q:
	switch p + -1 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto aL
	default:
		goto y
	case 11:
		goto E
	case 12:
		goto L
	case 13:
		goto U
	case 14:
		goto c
	case 17:
		goto z
	}
r:
	if f&4398046511104 != 0 {
		ap = b + 672
		*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto f
t:
	ch = Fn2503(m, as, 7)
	a = m.M
	w = ch
	goto u
v:
	av = at
	goto w
a:
	return
aL:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	goto b
X:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+11)>>3))+uint32(_consts[60]))))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<1)+uint32(_consts[6]))))
	T = ay * 12
	y = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[7])))
	cp = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[8])))
	if !(uint32(cp) <= uint32(y)) {
		*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[7]))) = y + az
		cq = *(*int32)(unsafe.Add(a, _consts[9]))
		cr = 195
		*(*uint8)(unsafe.Add(a, uint32(cq+int32(uint32(y)>>4)))) = uint8(cr)
		z = y
		goto h
	}
	cs = Fn2503(m, az, 195)
	a = m.M
	z = cs
	goto h
V:
	cA = Fn2503(m, aC, 37)
	a = m.M
	i = cA
	goto W
M:
	cS = Fn2503(m, aI, 7)
	a = m.M
	C = cS
	goto N
O:
	aL = aJ
	goto P
S:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ee
	Fn1126(m, b+672, b+304, b+288, b+272)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eg
	goto T
F:
	c4 = Fn2503(m, aO, 72)
	a = m.M
	o = c4
	goto G
J:
	Fn949(m, b+816)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	G = Fn2481(m, c6, 72)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	H = aM + G
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = G + 16
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = aT
	ep = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eq
	Fn2575(m, G, aT, b+352)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(G)
	bo = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bo
	er = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = et
	Fn1136(m, b+672, b+336, b+320)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ev
	goto K
C:
	bD = float64(1)
	goto D
}
func Fn1011(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, dU, dV, bu, bv, bw, k, bx, dW, dX, dY, by, dZ, d0, l, bz int64
	var d1, d2, d3, d4, d5, bA, d6, d7, v, d8, d9, ea, eb, ec, ed, ee int64
	var ef, w, bB, X, eg, eh, ei, ej, bC, aB, ek, el, bD, bE, aC, bF int64
	var aD, bG, bH, Y, bI, bJ, bK, em, en, eo, bL, aE, ep, eq, bM, bN int64
	var aF, bO, aG, bP, bQ, Z, bR, bS, bT, er, bU, es, et, eu, ev, bV int64
	var aH, n, bW, ew, ex, ey, ez, o, eA, aI, p, bX, eB, eC, eD, eE int64
	var q, eF, aJ int64
	var eG, b, bY, L, eH, eI, eJ, aK, bZ, b0, b1, aL, eK, eL, aM, aN int32
	var b2, aO, aa, ab, eM, b3, b4, b5, b6, aP, ac, b7, aQ, b8, b9, aR int32
	var aS, ca, aT, cb, cc, cd, ce, aU, cf, cg, aV, ad, eN, eO, eP, eQ int32
	var ae, eR, ch, af, ci, eS, cj, ck, aW, ag, eT, eU, eV, eW, ah, eX int32
	var cl, ai, cm, eY, eZ, cn, e0, e1, co, aX, e2, cp, r, e3, cq, aj int32
	var aY, x, e4, e5, e6, e7, e8, e9, fa, N, cr, aZ, fb, cs, ct, fc int32
	var cu, d, fd, fe, cv, cw, s, cx, a0, t, ak, cy, ff, fg, cz, fh int32
	var cA, cB, cC, a1, fi, fj, fk, cD, fl, fm, cE, y, fn, fo, fp, cF int32
	var fq, fr, cG, cH, cI, cJ, cK, fs, ft, cL, fu, cM, cN, al, fv, fw int32
	var am, h, an, fx, cO, fy, fz, fA, cP, cQ, a2, a3, cR, ao, cS, fB int32
	var cT, a4, cU, fC, cV, cW, a5, cX, cY, cZ, fD, fE, c0, c1, c2, z int32
	var g, c3, fF, fG, c, c4, c5, ap, fH, fI, fJ, c6, c7, c8, a6, c9 int32
	var da, db, fK, fL, A, dc, dd, a7, de, df, dg, dh, a8, a9, fM, di int32
	var dj, dk, O, P, dl, dm, fN, B, Q, fO, fP, fQ, ba, fR, aq, bb int32
	var C, fS, fT, fU, fV, fW, bc, fX, fY, fZ, f0, dn, ar, bd, D, f1 int32
	var f2, f3, f4, f5, E, R, f6, f7, f8, be, f9, as, bf, F, ga, gb int32
	var gc, gd, ge, bg, gf, gg, gh, gi, S, do, bh, dp, bi, f, gj, gk int32
	var gl, at, dq, gm, dr, i, ds, dt, du, bj, au, av, dv, aw, ax, dw int32
	var gn, dx, dy, bk, ay, gp, gq, gr, gs, u, dz, dA, az, dB, dC, j int32
	var aA, dD, gt, gu, dE, gv, gw, bl, gx, gy, gz, dF, gA, gB, dG, dH int32
	var gC, gD int32
	var gE, gF, T, dI, gG, gH, gI, bm, G, U, bn, gJ, e, gK, dJ, dK float64
	var dL, dM, gL, gM, gN, gO, V, gP, gQ, dN, dO, dP, gR, gS, H, gT float64
	var gU, gV, dQ, bo, gW, bp, gX, gY, gZ, dR, I, dS, bq, br, g0, J float64
	var bs, g1, K, dT, bt float64
	_, _, _, _, _, _, _, _, _, _, _, _ = e0, fc, fv, fw, fF, fP, fX, f0, f7, gf, gi, gC
	W = 0
	eG = m.G0
	b = eG - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
	dU = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dV
	bY = b + 384
	L = Fn1197(m, b+224, l1)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = 0
	eJ = m.G0
	aK = eJ - 16
	m.G0 = aK
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	b0 = bZ + L*24
	gE = *(*float64)(unsafe.Add(a, _consts[96]))
	b1 = base.I32_trunc_sat_f64_u(gE)
	aL = b0 + b1
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if eK != 6 {
		aM = eI
		aN = 65535
		goto I
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	aM = 1
	aN = eL
I:
	b2 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if b2 == -1 {
		aT = aM
		cb = aN
		cc = b1
		goto J
	}
	aO = b2
	aa = aM
	ab = aN
K:
	Fn1176(m, aK, aO)
	a = m.M
	eM = 0
	gF = *(*float64)(unsafe.Add(a, _consts[96]))
	b3 = base.I32_trunc_sat_f64_u(gF)
	b4 = bZ + aO*24 + b3
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+20))
	b6 = int32(uint32(b5) >> 16)
	if b6 == eM {
		aR = aa
		aS = ab
		goto L
	}
	aP = b5 & 65535
	if aP < ab {
		goto M
	}
	ac = ab
N:
	b7 = ac + aa
	aQ = aP + b6
	if aQ < b7 {
		goto O
	}
	b8 = aQ
P:
	if aa != 0 {
		goto Q
	}
	b9 = aQ
R:
	aR = b9 - ac
	aS = ac
L:
	ca = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	if ca != -1 {
		aO = ca
		aa = aR
		ab = aS
		goto K
	}
	aT = aR
	cb = aS
	cc = b3
J:
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(bY))) = bu
	*(*int64)(unsafe.Add(a, uint32(bY)+8)) = bu
	if aT != 0 {
		goto S
	}
	cd = 0
T:
	ce = 16
	*(*int32)(unsafe.Add(a, uint32(b0+cc)+20)) = cd | aT<<(uint(ce)%32)
	m.G0 = aK + ce
	aU = 0
	*(*int32)(unsafe.Add(a, _consts[97])) = aU
	*(*int32)(unsafe.Add(a, _consts[98])) = aU
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(cf<<1)+uint32(_consts[6]))))
	aV = cf * 12
	ad = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[7])))
	eN = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[8])))
	if uint32(eN) <= uint32(ad) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[7]))) = ad + cg
	eO = *(*int32)(unsafe.Add(a, _consts[9]))
	eP = 72
	*(*uint8)(unsafe.Add(a, uint32(eO+int32(uint32(ad)>>4)))) = uint8(eP)
	ae = ad
V:
	eR = 0
	ch = *(*int32)(unsafe.Add(a, _consts[0]))
	af = ch + ae
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = eR
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = 16
	ci = ae + 16
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ci
	*(*int32)(unsafe.Add(a, uint32(af))) = aU
	base.MemoryFill(m, ch+ci, int32(0), int32(128))
	*(*int64)(unsafe.Add(a, _consts[100])) = 72
	eS = 0
	*(*float64)(unsafe.Add(a, _consts[101])) = base.F64_convert_i32_u(ae)
	cj = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(cj<<1)+uint32(_consts[6]))))
	aW = cj * 12
	ag = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[7])))
	eT = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[8])))
	if uint32(eT) <= uint32(ag) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[7]))) = ag + ck
	eU = *(*int32)(unsafe.Add(a, _consts[9]))
	eV = 72
	*(*uint8)(unsafe.Add(a, uint32(eU+int32(uint32(ag)>>4)))) = uint8(eV)
	ah = ag
X:
	eX = 0
	cl = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = cl + ah
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = eX
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = 16
	cm = ah + 16
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(ai))) = eS
	base.MemoryFill(m, cl+cm, int32(0), int32(128))
	*(*int64)(unsafe.Add(a, _consts[102])) = 72
	eY = 0
	*(*float64)(unsafe.Add(a, _consts[103])) = base.F64_convert_i32_u(ah)
	Fn1189(m, b+384, L, eY)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	cn = b + 384
	e0 = 0
	e1 = *(*int32)(unsafe.Add(a, _consts[97]))
	co = e1 + 1
	aX = *(*int32)(unsafe.Add(a, _consts[104]))
	if co <= aX {
		goto Y
	}
	if aX != 0 {
		goto Z
	}
	T = float64(4096)
aa:
	if base.F64_gt(T, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(T, float64(2.147483648e+09)) == 0 {
		goto r
	}
	cp = base.I32_trunc_sat_f64_s(T)
ab:
	r = cp
ac:
	if r < co {
		r = r << 1
		goto ac
	}
	if uint32(r) < 8193 {
		goto ad
	}
	e3 = Fn2503(m, r, 0)
	a = m.M
	N = e3
j:
	cr = 2147483647
	if uint32(N) < uint32(cr) {
		goto ae
	}
	aZ = cr
af:
	dI = *(*float64)(unsafe.Add(a, _consts[105]))
	if base.F64_eq(dI, float64(0)) != 0 {
		goto s
	}
	fb = 0
	cs = *(*int32)(unsafe.Add(a, _consts[97]))
	if cs == fb {
		goto s
	}
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ct+aZ, ct+base.I32_trunc_sat_f64_u(dI), cs)
s:
	*(*int64)(unsafe.Add(a, _consts[106])) = 195
	fc = 0
	*(*float64)(unsafe.Add(a, _consts[105])) = base.F64_convert_i32_u(aZ)
	*(*int32)(unsafe.Add(a, _consts[104])) = r
Y:
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(cn)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(cn))) = bv
	cu = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	gG = *(*float64)(unsafe.Add(a, _consts[105]))
	fd = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(gG)+fd))) = uint8(cu)
	fe = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = fe + 1
	bw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bw
	gH = *(*float64)(unsafe.Add(a, _consts[101]))
	cv = base.I32_trunc_sat_f64_u(gH)
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(cv)
	gI = *(*float64)(unsafe.Add(a, _consts[103]))
	cw = base.I32_trunc_sat_f64_u(gI)
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(cw)
	s = d + cw
	cx = *(*int32)(unsafe.Add(a, uint32(s)))
	if cx == cu {
		goto ag
	}
	a0 = d + cv
	t = 0
	ak = d
	cy = cx
	bm = float64(0)
ah:
	if base.F64_ne(bm, base.F64_convert_i32_u(t)) != 0 {
		goto ai
	}
	if uint32(cy) <= uint32(t) {
		goto k
	}
	ff = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(ff) <= uint32(t) {
		goto k
	}
	fg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	k = *(*int64)(unsafe.Add(a, uint32(ak+fg)))
	if k == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(k) {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k
l:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d0
ak:
	G = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto t
	}
	cC = base.I32_trunc_sat_f64_s(G)
al:
	a1 = t + 1
	if t == 2147483646 {
		goto am
	}
	fi = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(fi) <= uint32(a1) {
		goto m
	}
	fj = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(fj) <= uint32(a1) {
		goto m
	}
	fk = *(*int32)(unsafe.Add(a, uint32(s)+4))
	l = *(*int64)(unsafe.Add(a, uint32(ak+fk+8)))
	if l == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(l) {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = l
n:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d7
ao:
	fm = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if fm != 1 {
		goto ap
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.F64_gt(U, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(U, float64(4.294967296e+09)) == 0 {
		goto u
	}
	y = base.I32_trunc_sat_f64_u(U)
aq:
	if 2147483646 < uint32(y) {
		goto v
	}
	if base.F64_ne(U, base.F64_convert_i32_u(y)) != 0 {
		goto v
	}
	bn = float64(0)
	fn = *(*int32)(unsafe.Add(a, uint32(a0)))
	if uint32(fn) <= uint32(y) {
		e = bn
		goto d
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if uint32(fo) <= uint32(y) {
		e = bn
		goto d
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	v = *(*int64)(unsafe.Add(a, uint32(d+fp+y<<3)))
	if v == 0 {
		e = bn
		goto d
	}
	if 18444492273895866367 < uint64(v) {
		goto ar
	}
	e = base.F64_reinterpret_i64(v)
d:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto w
	}
	cI = base.I32_trunc_sat_f64_s(e)
as:
	gK = *(*float64)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(gK)+cC))) = cI
	cJ = t + 2
	dJ = base.F64_convert_i32_u(cJ)
	cK = *(*int32)(unsafe.Add(a, uint32(s)))
	if base.F64_lt(dJ, base.F64_convert_i32_u(cK)) != 0 {
		t = cJ
		ak = ak + 16
		cy = cK
		bm = dJ
		goto ah
	}
ag:
	fs = 0
	dK = *(*float64)(unsafe.Add(a, _consts[107]))
	if base.F64_ne(dK, float64(0)) != 0 {
		dM = dK
		goto at
	}
	ft = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	cL = Fn2481(m, ft, 0)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[108])) = 195
	cM = 2147483647
	if uint32(cL) < uint32(cM) {
		goto au
	}
	cN = cM
av:
	dL = base.F64_convert_i32_u(cN)
	*(*float64)(unsafe.Add(a, _consts[107])) = dL
	dM = dL
at:
	al = d + base.I32_trunc_sat_f64_u(dM)
	w = 0
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(al))) = w
	fv = 8
	bB = 2
	*(*int64)(unsafe.Add(a, _consts[109])) = bB
	fw = 0
	*(*int64)(unsafe.Add(a, _consts[110])) = w
	*(*int64)(unsafe.Add(a, _consts[111])) = bB
	*(*int64)(unsafe.Add(a, _consts[112])) = w
	Fn1191(m, b+384, L)
	a = m.M
	gL = *(*float64)(unsafe.Add(a, uint32(b)+384))
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	gM = *(*float64)(unsafe.Add(a, _consts[96]))
	h = am + L*24 + base.I32_trunc_sat_f64_u(gM)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch an + -1 {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2:
		z = 1
		goto c
	default:
	}
	if an&251 != 0 {
		goto ay
	}
	g = 0
b:
	c3 = b + 384
	fF = 0
	fG = m.G0
	c = fG - 64
	m.G0 = c
	c4 = *(*int32)(unsafe.Add(a, _consts[0]))
	gQ = *(*float64)(unsafe.Add(a, _consts[96]))
	c5 = L
az:
	dN = float64(0)
	ap = c4 + base.I32_trunc_sat_f64_u(gQ) + c5*24
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	switch fH + -4 {
	case 0:
		goto aA
	default:
		H = dN
	case 2, 5:
		goto aB
	case 4:
		goto aC
	}
e:
	*(*int64)(unsafe.Add(a, uint32(c3)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(c3))) = H
	m.G0 = c + 64
	gT = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.F64_ne(gT, float64(0)) != 0 {
		O = 1
		P = fs
		goto h
	}
	db = 0
	if base.F64_eq(gL, float64(0)) != 0 {
		goto aD
	}
	O = db
	P = 0
h:
	dl = *(*int32)(unsafe.Add(a, _consts[97]))
	dm = dl + 40
	if uint32(dm) < 8193 {
		goto aE
	}
	fN = m.G0
	B = fN - 32
	m.G0 = B
	Q = dm
x:
	fO = *(*int32)(unsafe.Add(a, _consts[12]))
	if fO != 0 {
		goto aF
	}
	Fn2505(m)
	a = m.M
	goto x
a:
	return 0
M:
	ac = aP
	goto N
O:
	b8 = b7
	goto P
Q:
	b9 = b8
	goto R
S:
	cd = cb
	goto T
U:
	eQ = Fn2503(m, cg, 72)
	a = m.M
	ae = eQ
	goto V
W:
	eW = Fn2503(m, ck, 72)
	a = m.M
	ah = eW
	goto X
r:
	e2 = Fn2490(m, T)
	a = m.M
	cp = e2
	goto ab
Z:
	T = base.F64_convert_i32_s(aX)
	goto aa
ad:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[60]))))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(cq<<1)+uint32(_consts[6]))))
	aY = cq * 12
	x = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[7])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[8])))
	if uint32(e4) <= uint32(x) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[7]))) = x + aj
	e5 = 0
	e6 = *(*int32)(unsafe.Add(a, _consts[9]))
	e7 = 254
	*(*uint8)(unsafe.Add(a, uint32(e6+int32(uint32(x)>>4)))) = uint8(e7)
	if aj == e5 {
		N = x
		goto j
	}
	e8 = 0
	e9 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, e9+x, e8, aj)
	N = x
	goto j
aG:
	fa = Fn2503(m, aj, 0)
	a = m.M
	N = fa
	goto j
ae:
	aZ = N
	goto af
k:
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = by
	goto l
ai:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = bm
	bx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bx
	dW = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bx
	dY = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dY
	Fn1121(m, b+320, b+208, b+192)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	goto ak
aj:
	if k&4398046511104 != 0 {
		cz = b + 384
		*(*int64)(unsafe.Add(a, uint32(cz)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cz))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto l
t:
	if base.F64_lt(G, float64(0)) != 0 {
		goto aH
	}
	cA = 2147483647
aI:
	if base.F64_ne(G, G) != 0 {
		goto aJ
	}
	cB = cA
aK:
	cC = cB
	goto al
aH:
	cA = -2147483648
	goto aI
aJ:
	cB = 0
	goto aK
m:
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bA
	goto n
am:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(a1)
	bz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bz
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bz
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d3
	Fn1121(m, b+384, b+176, b+160)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d5
	goto ao
an:
	if l&4398046511104 != 0 {
		cD = b + 384
		*(*int64)(unsafe.Add(a, uint32(cD)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto n
o:
	gJ = *(*float64)(unsafe.Add(a, uint32(b)+384))
	e = gJ
	goto d
ap:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ef
	Fn1121(m, b+384, b+144, b+128)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	goto o
u:
	if base.F64_gt(U, float64(0)) != 0 {
		goto aL
	}
	cE = 0
aM:
	y = cE
	goto aq
aL:
	cE = -1
	goto aM
v:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eb
	Fn1121(m, b+384, b+112, b+96)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto o
ar:
	if v&4398046511104 != 0 {
		cF = b + 384
		*(*int64)(unsafe.Add(a, uint32(cF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto o
	}
	e = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto d
w:
	if base.F64_lt(e, float64(0)) != 0 {
		goto aN
	}
	cG = 2147483647
aO:
	if base.F64_ne(e, e) != 0 {
		goto aP
	}
	cH = cG
aQ:
	cI = cH
	goto as
aN:
	cG = -2147483648
	goto aO
aP:
	cH = 0
	goto aQ
au:
	cN = cL
	goto av
c:
	g = z
	goto b
ax:
	fy = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fy != 0 {
		goto aR
	}
	g = 65535
	goto b
aw:
	fx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 65535 < fx {
		goto aS
	}
	cO = 1
aT:
	g = cO
	goto b
aS:
	cO = 2
	goto aT
aR:
	gN = *(*float64)(unsafe.Add(a, _consts[113]))
	fz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(am+base.I32_trunc_sat_f64_u(gN)+fz<<3)))
	if 65535 < fA {
		goto aU
	}
	cP = 1
aV:
	g = cP
	goto b
aU:
	cP = 2
	goto aV
ay:
	if an&253 == 5 {
		g = 0
		goto b
	}
	switch an + -6 {
	case 0, 3:
		goto aW
	default:
		z = 0
		goto c
	case 2:
		goto aX
	case 4:
	}
	cY = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cZ == cY {
		z = cY
		goto c
	}
	fD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fE = Fn1190(m, fD)
	a = m.M
	c0 = fE * cZ
	c1 = 65535
	if c0 < c1 {
		goto aY
	}
	c2 = c1
aZ:
	z = c2
	goto c
aW:
	cT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cT == -1 {
		z = 0
		goto c
	}
	a4 = cT
	cU = 0
a0:
	fC = Fn1190(m, a4)
	a = m.M
	cV = fC + cU
	cW = 65535
	if cV < cW {
		goto a1
	}
	a5 = cW
a2:
	gP = *(*float64)(unsafe.Add(a, _consts[96]))
	cX = *(*int32)(unsafe.Add(a, uint32(am+a4*24+base.I32_trunc_sat_f64_u(gP))+16))
	if cX != -1 {
		a4 = cX
		cU = a5
		goto a0
	}
	z = a5
	goto c
aX:
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cQ == -1 {
		goto y
	}
	a2 = cQ
	a3 = 65535
a3:
	cR = Fn1190(m, a2)
	a = m.M
	if cR < a3 {
		goto a4
	}
	ao = a3
a5:
	gO = *(*float64)(unsafe.Add(a, _consts[96]))
	cS = *(*int32)(unsafe.Add(a, uint32(am+a2*24+base.I32_trunc_sat_f64_u(gO))+16))
	if cS != -1 {
		a2 = cS
		a3 = ao
		goto a3
	}
	if ao == 65535 {
		goto y
	}
	V = base.F64_convert_i32_s(ao)
a6:
	if base.F64_gt(V, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(V, float64(2.147483648e+09)) == 0 {
		goto z
	}
	g = base.I32_trunc_sat_f64_s(V)
	goto b
y:
	V = float64(0)
	goto a6
a4:
	ao = cR
	goto a5
z:
	fB = Fn2490(m, V)
	a = m.M
	g = fB
	goto b
a1:
	a5 = cV
	goto a2
aY:
	c2 = c0
	goto aZ
a7:
	H = dN
	goto e
aB:
	da = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if da != -1 {
		c5 = da
		goto az
	}
	goto a7
aC:
	c8 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if c8 != -1 {
		goto a8
	}
	H = float64(1)
	goto e
aA:
	fI = *(*int32)(unsafe.Add(a, _consts[114]))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(fJ)
	if fI&4 != 0 {
		goto a9
	}
	dO = float64(0)
ba:
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = dO
	X = 1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = X
	eg = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c))) = eh
	c6 = Fn2607(m, c+16, c)
	a = m.M
	if c6 == 2 {
		goto bb
	}
	c7 = c6
bc:
	H = base.F64_convert_i32_s(c7)
	goto e
a9:
	dO = float64(16)
	goto ba
bb:
	c7 = 0
	goto bc
a8:
	a6 = c8
bd:
	Fn1175(m, c+48, a6)
	a = m.M
	dP = float64(0)
	gR = *(*float64)(unsafe.Add(a, uint32(c)+48))
	if base.F64_eq(gR, dP) != 0 {
		H = dP
		goto e
	}
	gS = *(*float64)(unsafe.Add(a, _consts[96]))
	c9 = *(*int32)(unsafe.Add(a, uint32(c4+a6*24+base.I32_trunc_sat_f64_u(gS))+16))
	if c9 != -1 {
		a6 = c9
		goto bd
	}
	H = float64(1)
	goto e
aD:
	fK = 0
	gU = *(*float64)(unsafe.Add(a, _consts[112]))
	if base.F64_ne(gU, float64(0)) != 0 {
		O = db
		P = fK
		goto h
	}
	fL = 0
	gV = *(*float64)(unsafe.Add(a, _consts[107]))
	A = 1
	dc = fL
	dd = -1
be:
	a7 = A + -1
	de = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(gV)+int32(uint32(a7)>>3)))))
	df = int32(uint32(de)>>(uint(a7&6)%32)) & 1
	if df != 0 {
		goto bf
	}
	dg = dd
bg:
	dh = int32(uint32(de)>>(uint(A&7)%32)) & 1
	if dh != 0 {
		goto bh
	}
	a8 = dg
bi:
	a9 = dc + df + dh
	if A != 255 {
		A = A + 2
		dc = a9
		dd = a8
		goto be
	}
	fM = 0
	dQ = *(*float64)(unsafe.Add(a, _consts[110]))
	if a9 != 1 {
		goto A
	}
	if base.F64_ne(dQ, float64(0)) != 0 {
		goto A
	}
	O = 2
	P = a8
	goto h
bf:
	dg = a7
	goto bg
bh:
	a8 = A
	goto bi
A:
	di = 3
	if base.F64_ne(dQ, float64(0)) != 0 {
		goto bj
	}
	dj = 0
bk:
	if a9 != 0 {
		goto bl
	}
	dk = dj
bm:
	O = dk
	P = fM
	goto h
bj:
	dj = di
	goto bk
bl:
	dk = di
	goto bm
i:
	bU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bU
	do = 65535
	if g < do {
		goto bn
	}
	bh = do
bo:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_s(bh)
	dp = 2147483647
	if uint32(S) < uint32(dp) {
		goto bp
	}
	bi = dp
bq:
	f = d + bi
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	bo = float64(0)
	gW = *(*float64)(unsafe.Add(a, _consts[110]))
	if base.F64_ne(gW, bo) != 0 {
		goto br
	}
	bp = bo
bs:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bp
	gj = base.I32_trunc_sat_f64_s(bp)
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(gj)
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(P)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bh)
	gk = 0
	gl = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(gl)
	gX = *(*float64)(unsafe.Add(a, _consts[107]))
	at = d + base.I32_trunc_sat_f64_u(gX)
	es = *(*int64)(unsafe.Add(a, uint32(at)))
	et = *(*int64)(unsafe.Add(a, uint32(at)+8))
	eu = *(*int64)(unsafe.Add(a, uint32(at)+16))
	ev = *(*int64)(unsafe.Add(a, uint32(at)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ev
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = eu
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = et
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = es
	dq = *(*int32)(unsafe.Add(a, _consts[97]))
	if dq == gk {
		goto bt
	}
	gY = *(*float64)(unsafe.Add(a, _consts[105]))
	base.MemoryCopy(m, f+40, d+base.I32_trunc_sat_f64_u(gY), dq)
bt:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 72
	gm = 0
	gZ = *(*float64)(unsafe.Add(a, _consts[115]))
	dr = base.I32_trunc_sat_f64_u(gZ)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(dr)
	i = d + dr
	ds = *(*int32)(unsafe.Add(a, uint32(i)))
	if ds == gm {
		aJ = bU
		bt = bo
		goto B
	}
	dR = base.F64_div(base.F64_convert_i32_u(ds), float64(3))
	I = base.F64_add(dR, dR)
	if base.F64_gt(I, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(I, float64(2.147483648e+09)) == 0 {
		goto C
	}
	bj = base.I32_trunc_sat_f64_s(I)
bu:
	au = 0
	if au < bj {
		goto bv
	}
	av = au
bw:
	dv = 4
	if dv < av {
		goto bx
	}
	aw = dv
by:
	if 16777217 <= av {
		goto bz
	}
	ax = aw << 3
	dw = ax + 16
	if uint32(dw) < 8193 {
		goto bA
	}
	gn = Fn2503(m, dw, 72)
	a = m.M
	u = gn
D:
	dz = 0
	dA = *(*int32)(unsafe.Add(a, _consts[0]))
	az = dA + u
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = dz
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = aw
	dB = u + 16
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = dB
	*(*int32)(unsafe.Add(a, uint32(az))) = au
	if ax == dz {
		goto bB
	}
	base.MemoryFill(m, dA+dB, int32(0), ax)
bB:
	dS = base.F64_convert_i32_u(u)
	bV = 72
	dC = *(*int32)(unsafe.Add(a, uint32(i)))
	if dC == 0 {
		aJ = bV
		bt = dS
		goto B
	}
	j = au
	aA = d
	dD = dC
	bq = float64(0)
bC:
	if j == 2147483647 {
		goto E
	}
	if base.F64_ne(bq, base.F64_convert_i32_u(j)) != 0 {
		goto E
	}
	br = float64(0)
	aH = 0
	if uint32(dD) <= uint32(j) {
		J = br
		o = aH
		goto f
	}
	gt = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(gt) <= uint32(j) {
		J = br
		o = aH
		goto f
	}
	gu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = *(*int64)(unsafe.Add(a, uint32(aA+gu)))
	if n == 0 {
		J = br
		o = aH
		goto f
	}
	if 18444492273895866367 < uint64(n) {
		goto bD
	}
	J = base.F64_reinterpret_i64(n)
	o = 1
f:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	eA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eA
	Fn2586(m, b+384, u, b+48)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	bl = j + 1
	if j == 2147483646 {
		goto bE
	}
	bs = float64(0)
	aI = 0
	gx = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(gx) <= uint32(bl) {
		K = bs
		q = aI
		goto g
	}
	gy = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(gy) <= uint32(bl) {
		K = bs
		q = aI
		goto g
	}
	gz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p = *(*int64)(unsafe.Add(a, uint32(aA+gz+8)))
	if p == 0 {
		K = bs
		q = aI
		goto g
	}
	if 18444492273895866367 < uint64(p) {
		goto bF
	}
	K = base.F64_reinterpret_i64(p)
	q = 1
g:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	eF = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = eF
	Fn2586(m, b+384, u, b)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	dG = j + 3
	dT = base.F64_convert_i32_u(dG)
	dH = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(dT, base.F64_convert_i32_u(dH)) != 0 {
		j = dG
		aA = aA + 24
		dD = dH
		bq = dT
		goto bC
	}
	aJ = bV
	bt = dS
B:
	*(*int64)(unsafe.Add(a, _consts[116])) = aJ
	gC = 0
	*(*float64)(unsafe.Add(a, _consts[117])) = bt
	gD = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[119])) = gD
	m.G0 = b + 400
	return bi
aE:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(dl+47)>>3))+uint32(_consts[60]))))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(dn<<1)+uint32(_consts[6]))))
	bd = dn * 12
	D = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[7])))
	f1 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[8])))
	if uint32(f1) <= uint32(D) {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[7]))) = D + ar
	f2 = 0
	f3 = *(*int32)(unsafe.Add(a, _consts[9]))
	f4 = 254
	*(*uint8)(unsafe.Add(a, uint32(f3+int32(uint32(D)>>4)))) = uint8(f4)
	if ar == f2 {
		S = D
		goto i
	}
	base.MemoryFill(m, d+D, int32(0), ar)
	S = D
	goto i
bH:
	S = bc
	goto i
bI:
	fX = 0
	fY = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(B+16))) = fY
	*(*int32)(unsafe.Add(a, uint32(B))) = Q
	em = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = int64(uint64(em) >> 20)
	fZ = *(*int32)(unsafe.Add(a, _consts[63]))
	f0 = Fn2475(m, fZ, 16784746, B)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = B + 32
	goto bH
bJ:
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[7]))) = C + aq
	fT = *(*int32)(unsafe.Add(a, _consts[9]))
	fU = -2
	*(*uint8)(unsafe.Add(a, uint32(fT+int32(uint32(C)>>4)))) = uint8(fU)
	if aq == 0 {
		bc = C
		goto p
	}
	fV = 0
	fW = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, fW+C, fV, aq)
	bc = C
	goto p
aF:
	fP = 0
	ei = *(*int64)(unsafe.Add(a, _consts[64]))
	ej = *(*int64)(unsafe.Add(a, _consts[65]))
	bC = ei + ej
	aB = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	ek = *(*int64)(unsafe.Add(a, _consts[67]))
	if ek < 51 {
		aD = aB
		goto bK
	}
	el = *(*int64)(unsafe.Add(a, _consts[68]))
	bD = el << 1
	bE = 134217728
	if bD < bE {
		goto bL
	}
	aC = bE
bM:
	if aB < aC {
		goto bN
	}
	bF = aB
bO:
	aD = bF
bK:
	bG = 134217728
	bH = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	if uint64(bH) < uint64(bG) {
		goto bP
	}
	Y = 0
bQ:
	bI = 1048576
	if uint64(bI) < uint64(Y) {
		goto bR
	}
	bJ = bI
bS:
	if uint64(Y) < uint64(aD) {
		goto bT
	}
	bK = aD
bU:
	if bC < bK {
		goto bV
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn2524(m, bC)
	a = m.M
bV:
	if uint32(Q) < 8193 {
		goto bW
	}
	fQ = Fn2525(m, Q, 0)
	a = m.M
	bc = fQ
	goto p
bL:
	aC = bD
	goto bM
bN:
	bF = aC
	goto bO
bP:
	Y = int64(uint64(bG-bH) >> 2)
	goto bQ
bR:
	bJ = Y
	goto bS
bT:
	bK = bJ
	goto bU
bW:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q+7)>>3))+uint32(_consts[60]))))
	fR = Fn2523(m, ba)
	a = m.M
	if fR == 0 {
		goto bI
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ba<<1)+uint32(_consts[6]))))
	bb = ba * 12
	C = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[7])))
	fS = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[8])))
	if uint32(fS) <= uint32(C) {
		Q = aq
		goto x
	}
	goto bJ
bG:
	f5 = m.G0
	E = f5 - 32
	m.G0 = E
	R = ar
F:
	f6 = *(*int32)(unsafe.Add(a, _consts[12]))
	if f6 != 0 {
		goto bX
	}
	Fn2505(m)
	a = m.M
	goto F
bY:
	S = bg
	goto i
bZ:
	gf = 0
	gg = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(E+16))) = gg
	*(*int32)(unsafe.Add(a, uint32(E))) = R
	er = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = int64(uint64(er) >> 20)
	gh = *(*int32)(unsafe.Add(a, _consts[63]))
	gi = Fn2475(m, gh, 16784746, E)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = E + 32
	goto bY
b0:
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[7]))) = F + as
	gb = *(*int32)(unsafe.Add(a, _consts[9]))
	gc = -2
	*(*uint8)(unsafe.Add(a, uint32(gb+int32(uint32(F)>>4)))) = uint8(gc)
	if as == 0 {
		bg = F
		goto q
	}
	gd = 0
	ge = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, ge+F, gd, as)
	bg = F
	goto q
bX:
	f7 = 0
	en = *(*int64)(unsafe.Add(a, _consts[64]))
	eo = *(*int64)(unsafe.Add(a, _consts[65]))
	bL = en + eo
	aE = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	ep = *(*int64)(unsafe.Add(a, _consts[67]))
	if ep < 51 {
		aG = aE
		goto b1
	}
	eq = *(*int64)(unsafe.Add(a, _consts[68]))
	bM = eq << 1
	bN = 134217728
	if bM < bN {
		goto b2
	}
	aF = bN
b3:
	if aE < aF {
		goto b4
	}
	bO = aE
b5:
	aG = bO
b1:
	bP = 134217728
	bQ = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	if uint64(bQ) < uint64(bP) {
		goto b6
	}
	Z = 0
b7:
	bR = 1048576
	if uint64(bR) < uint64(Z) {
		goto b8
	}
	bS = bR
b9:
	if uint64(Z) < uint64(aG) {
		goto ca
	}
	bT = aG
cb:
	if bL < bT {
		goto cc
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn2524(m, bL)
	a = m.M
cc:
	if uint32(R) < 8193 {
		goto cd
	}
	f8 = Fn2525(m, R, 0)
	a = m.M
	bg = f8
	goto q
b2:
	aF = bM
	goto b3
b4:
	bO = aF
	goto b5
b6:
	Z = int64(uint64(bP-bQ) >> 2)
	goto b7
b8:
	bS = Z
	goto b9
ca:
	bT = bS
	goto cb
cd:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R+7)>>3))+uint32(_consts[60]))))
	f9 = Fn2523(m, be)
	a = m.M
	if f9 == 0 {
		goto bZ
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(be<<1)+uint32(_consts[6]))))
	bf = be * 12
	F = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[7])))
	ga = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[8])))
	if uint32(ga) <= uint32(F) {
		R = as
		goto F
	}
	goto b0
bn:
	bh = g
	goto bo
bp:
	bi = S
	goto bq
br:
	bp = float64(1)
	goto bs
C:
	if base.F64_lt(I, float64(0)) != 0 {
		goto ce
	}
	dt = 2147483647
cf:
	if base.F64_ne(I, I) != 0 {
		goto cg
	}
	du = dt
ch:
	bj = du
	goto bu
ce:
	dt = -2147483648
	goto cf
cg:
	du = 0
	goto ch
bv:
	av = bj
	goto bw
bx:
	aw = av
	goto by
bz:
	Fn2571(m, base.I64_extend_i32_u(aw))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax+23)>>3))+uint32(_consts[60]))))
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(dx<<1)+uint32(_consts[6]))))
	bk = dx * 12
	ay = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[7])))
	gp = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[8])))
	if !(uint32(gp) <= uint32(ay)) {
		*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[7]))) = ay + dy
		gq = *(*int32)(unsafe.Add(a, _consts[9]))
		gr = 72
		*(*uint8)(unsafe.Add(a, uint32(gq+int32(uint32(ay)>>4)))) = uint8(gr)
		u = ay
		goto D
	}
	gs = Fn2503(m, dy, 72)
	a = m.M
	u = gs
	goto D
G:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+392))
	g0 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	J = g0
	o = ez
	goto f
E:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = bq
	bW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bW
	ew = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bW
	ey = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ey
	Fn1121(m, b+384, b+80, b+64)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	goto G
bD:
	if n&4398046511104 != 0 {
		dE = b + 384
		*(*int64)(unsafe.Add(a, uint32(dE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(dE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto G
	}
	J = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	o = int64(uint64(n)>>43) & 255
	goto f
H:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	g1 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	K = g1
	q = eE
	goto g
bE:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(bl)
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bX
	eB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bX
	eD = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eD
	Fn1121(m, b+384, b+32, b+16)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	goto H
bF:
	if p&4398046511104 != 0 {
		dF = b + 384
		*(*int64)(unsafe.Add(a, uint32(dF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(dF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto H
	}
	K = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	q = int64(uint64(p)>>43) & 255
	goto g
}
func Fn1033(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, C, P, aU, aV, aW, aX, aY, aZ, a0, a1, a2, Q, a3, a4, R int64
	var a5, a6, a7, a8, S, T, a9, ba, bb, bc, bd, be, bf, U, V, bg int64
	var bh, bi, bj, bk, bl, D, bm, bn, bo, bp, bq, br, bs, bt, bu, W int64
	var X, bv, bw, bx, by, bz, bA, bB, bC, E, Y, g, Z, aa, ab, ac int64
	var bD, bE, ad, bF, ae, bG, bH, bI, bJ, F, bK, bL, bM, af, ag, bN int64
	var bO, bP, ah, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, ai, aj int64
	var ak, b1, b2, b3, b4 int64
	var b5, b, G, b6, al, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, f, cj, am, ck, cl, an, ao, H, q, cm, cn, co, cp, h, cq int32
	var ap, r, aq, cr, I, cs, ct, cu, ar, cv, cw, cx, cy, s, as, cz int32
	var t, u, n, at, au, o, J, av, aw, K, ax, ay, az, L, cA, aA int32
	var cB, cC, cD, cE, aB, v, cF, p, aC, aD, aE, cG, aF, cH, cI, aG int32
	var aH, cJ, cK, cL, N, cM, aI, aJ, cN, cO int32
	var aK, cP, cQ, cR, aL, aM, cS, w, aN, x, i, e, cT, cU, cV, j float64
	var O, aO, aP, y, aQ, aR, k, cW, z, l, cX, cY, A, aS, aT, B float64
	var cZ, c float64
	d = 0
	b5 = m.G0
	b = b5 - 720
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
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	G = base.I32_wrap_i64(C)
	if G&-129 == 67 {
		goto h
	}
	if G < 6 {
		goto h
	}
	P = C & 4294967295
	aK = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(P == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aK) == 0) != 0 {
		goto h
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aU&4294967167 != 67 {
		goto w
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aW
x:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a0
	if G != 9 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = aK
	if P != 9 {
		goto c
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a2
	Fn1507(m, b+704, b+496)
	a = m.M
	cP = *(*float64)(unsafe.Add(a, uint32(b)+704))
	al = base.I32_trunc_sat_f64_u(cP)
	if al == 0 {
		goto y
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(b7+al))))
	if b8 != 0 {
		goto c
	}
y:
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Q
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a4
	R = 4674180060326920192
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Q
	Fn1164(m, b+688, b+480, b+464)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if ca != 6 {
		goto c
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(cQ) != 62872 {
		goto c
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	Fn1016(m, l0, b+16, b)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
i:
	m.G0 = b + 720
	return
h:
	Fn2501(m, 42, 37352)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aY
	Fn982(m, b+704, b+512)
	a = m.M
	b6 = m.ExcPending
	if b6 == 0 {
		goto x
	}
a:
	return
c:
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = S
	T = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = T
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = S
	Fn1164(m, b+608, b+448, b+432)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if bb&4294967167 != 67 {
		goto z
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bd
A:
	U = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U
	Fn1093(m, b+704, b+400, 103)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cR = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.F64_ne(cR, float64(0)) != 0 {
		goto B
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bj
	Fn1536(m, l0, b+48, b+32)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto i
z:
	be = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bf
	Fn982(m, b+704, b+416)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto A
B:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bl
	Fn1093(m, b+704, b+384, 117)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = D
	bm = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bm
	if 1 < uint64(D+-1) {
		goto C
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) != 1 {
		goto j
	}
m:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cj != 9 {
		goto n
	}
	cS = *(*float64)(unsafe.Add(a, uint32(l1)))
	am = f + base.I32_trunc_sat_f64_u(cS)
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(am)+20)))
	if ck != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = 0
D:
	an = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[6]))))
	H = an * 12
	q = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[7])))
	cm = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[8])))
	if uint32(cm) <= uint32(q) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[7]))) = q + ao
	cn = *(*int32)(unsafe.Add(a, _consts[9]))
	co = 72
	*(*uint8)(unsafe.Add(a, uint32(cn+int32(uint32(q)>>4)))) = uint8(co)
	h = q
F:
	cq = 0
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	r = ap + h
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 4
	aq = h + 16
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	base.MemoryFill(m, ap+aq, int32(0), int32(32))
d:
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bC
	Fn1536(m, b+704, b+288, b+272)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+704))
	E = *(*int64)(unsafe.Add(a, uint32(b)+712))
	Y = E & 4294967295
	if Y != 7 {
		goto G
	}
	if base.I32_trunc_sat_f64_u(w) == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = w
o:
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ac
	bD = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bE
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	Fn1121(m, b+528, b+256, b+240)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
I:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bF
	ae = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ae
	if ae&4294967167 != 67 {
		goto J
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bH
K:
	F = *(*int64)(unsafe.Add(a, uint32(b)+712))
	aN = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	bK = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bK
	Fn2586(m, b+704, h, b+208)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	s = f + base.I32_trunc_sat_f64_u(aN)
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if as != -1 {
		L = as
		goto p
	}
	x = float64(0)
	cz = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	u = *(*int32)(unsafe.Add(a, uint32(f+(cz-t)+-4)))
	if u < 0 {
		e = x
		goto e
	}
	n = base.I32_wrap_i64(F)
	if 83 <= n {
		goto L
	}
	o = 1
k:
	J = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if -1 < J {
		goto M
	}
	if u < t {
		e = x
		goto e
	}
	i = base.F64_floor(base.F64_div(base.F64_convert_i32_s(u-t), base.F64_convert_i32_u(o)))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto q
	}
	K = base.I32_trunc_sat_f64_s(i)
N:
	if K < 0 {
		e = x
		goto e
	}
	ax = K
O:
	e = base.F64_convert_i32_u(ax)
e:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto r
	}
	L = base.I32_trunc_sat_f64_s(e)
p:
	if L != 0 {
		goto d
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bM
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cA != 9 {
		goto s
	}
	cT = *(*float64)(unsafe.Add(a, uint32(l1)))
	aA = f + base.I32_trunc_sat_f64_u(cT)
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+20)))
	if cB != 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	cC = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(cC)
P:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bP
	ah = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ah
	if base.I32_wrap_i64(ah) != 1 {
		goto Q
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+576))
	j = cU
R:
	O = float64(0)
	if base.F64_gt(j, O)|base.F64_lt(j, O) != 1 {
		k = O
		goto f
	}
	if base.F64_eq(base.F64_abs(j), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		y = j
		goto S
	}
	aO = float64(0)
	aP = base.F64_trunc(j)
	if base.F64_eq(aP, aO) != 0 {
		k = aO
		goto f
	}
	y = aP
S:
	aQ = float64(0)
	if base.F64_le(y, aQ) != 0 {
		k = aQ
		goto f
	}
	aR = float64(9.007199254740991e+15)
	if base.F64_gt(y, aR) != 0 {
		k = aR
		goto f
	}
	k = y
f:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = k
	cW = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_ne(cW, float64(0)) != 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_add(k, float64(1))
U:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b0
	ai = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ai
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cL != 9 {
		goto b
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = f + base.I32_trunc_sat_f64_u(cZ)
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(N)+20)))
	if cM != 0 {
		goto b
	}
	if ai&4294967295 != 1 {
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
		goto V
	}
	if base.F64_lt(base.F64_div(float64(1), c), float64(0)) != 0 {
		goto b
	}
V:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = base.I32_trunc_sat_f64_s(c)
	goto d
j:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bq
	Fn1093(m, b+704, b+352, 118)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bs
	goto m
C:
	if D == 0 {
		goto j
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bo
	ch = Fn2487(m, b+368)
	a = m.M
	if ch != 0 {
		goto m
	}
	goto j
n:
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = W
	X = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = X
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = W
	bx = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = by
	Fn1126(m, b+688, b+336, b+320, b+304)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto D
E:
	cp = Fn2503(m, ao, 72)
	a = m.M
	h = cp
	goto F
g:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aa
	goto I
u:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Z
	goto g
H:
	cv = *(*int32)(unsafe.Add(a, uint32(f+h)))
	if cv != 0 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto i
G:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = w
	if Y != 72 {
		goto o
	}
	I = f + base.I32_trunc_sat_f64_u(w)
	cs = *(*int32)(unsafe.Add(a, uint32(I)))
	if cs == 0 {
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if ct == 0 {
		goto u
	}
	cu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	g = *(*int64)(unsafe.Add(a, uint32(f+cu)))
	if g == 0 {
		goto u
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = g
		goto g
	}
	if g&4398046511104 != 0 {
		ar = b + 688
		*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
W:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(h)
	goto i
J:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bJ
	Fn982(m, b+704, b+224)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto K
L:
	if !(85 <= uint32(n)) {
		o = 2
		goto k
	}
	if !(87 <= uint32(n)) {
		o = 4
		goto k
	}
	if n == 90 {
		goto X
	}
	at = 8
Y:
	if n == 89 {
		goto Z
	}
	au = at
aa:
	o = au
	goto k
X:
	at = 4
	goto Y
Z:
	au = 2
	goto aa
q:
	if base.F64_lt(i, float64(0)) != 0 {
		goto ab
	}
	av = 2147483647
ac:
	if base.F64_ne(i, i) != 0 {
		goto ad
	}
	aw = av
ae:
	K = aw
	goto N
M:
	if J*o+t <= u {
		ax = J
		goto O
	}
	e = x
	goto e
ab:
	av = -2147483648
	goto ac
ad:
	aw = 0
	goto ae
r:
	if base.F64_lt(e, float64(0)) != 0 {
		goto af
	}
	ay = 2147483647
ag:
	if base.F64_ne(e, e) != 0 {
		goto ah
	}
	az = ay
ai:
	L = az
	goto p
af:
	ay = -2147483648
	goto ag
ah:
	az = 0
	goto ai
s:
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = af
	ag = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ag
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	Fn1121(m, b+688, b+192, b+176)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto P
Q:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bR
	Fn989(m, b+704, b+160)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+704))
	j = cV
	goto R
T:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bX
	aB = b + 688
	v = b + 144
	cF = m.G0
	p = cF - 16
	m.G0 = p
	z = *(*float64)(unsafe.Add(a, uint32(b+128)))
	l = base.F64_add(z, float64(1))
	cX = *(*float64)(unsafe.Add(a, uint32(b+112)))
	if base.F64_eq(cX, float64(0)) != 0 {
		B = l
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	cY = *(*float64)(unsafe.Add(a, uint32(v)))
	aD = base.I32_trunc_sat_f64_u(cY)
	aE = *(*int32)(unsafe.Add(a, uint32(aC+aD)))
	if aE != -1 {
		aF = aE
		goto aj
	}
	bY = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(p))) = bZ
	cG = Fn1067(m, p)
	a = m.M
	aF = cG
aj:
	if base.F64_ge(l, base.F64_convert_i32_s(aF)) != 0 {
		B = l
		goto l
	}
	cH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if cH != 67 {
		B = l
		goto l
	}
	A = base.F64_add(base.F64_add(z, z), base.F64_convert_i32_u(aD))
	if base.F64_gt(A, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto v
	}
	aG = base.I32_trunc_sat_f64_s(A)
ak:
	aH = aC + aG
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+6)))
	if uint32((cJ+8192)&65535) < 64512 {
		goto al
	}
	aS = base.F64_add(z, float64(2))
am:
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+4)))
	if cK&64512 != 55296 {
		goto an
	}
	aT = aS
ao:
	B = aT
l:
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(aB))) = B
	m.G0 = p + 16
	goto U
v:
	cI = Fn2490(m, A)
	a = m.M
	aG = cI
	goto ak
al:
	aS = l
	goto am
an:
	aT = l
	goto ao
b:
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aj
	ak = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ak
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b4
	Fn1126(m, b+688, b+96, b+80, b+64)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto d
t:
	if base.F64_lt(c, float64(0)) != 0 {
		goto ap
	}
	aI = 2147483647
aq:
	if base.F64_ne(c, c) != 0 {
		goto ar
	}
	aJ = aI
as:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aJ
	goto d
ap:
	aI = -2147483648
	goto aq
ar:
	aJ = 0
	goto as
}
func Fn1151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, aa, eP, b, I, bW, ab, ac, ad, eQ, eR, eS, eT, eU, n, J int32
	var eV, eW, eX, aM, eY, ae, aN, o, eZ, e0, e1, e2, e3, aO, e4, e5 int32
	var e6, e7, e8, e9, bX, fa, aP, fb, c, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, fc, p, b6, q, b7, i, af, K, fd, fe, ff, b8, b9, fg, fh int32
	var fi, fj, fk, j, k, r, ca, cb, cc, cd, ce, fl, cf, fm, fn, cg int32
	var ch, ag, fo, aQ, ci, fp, cj, fq, ck, aR, cl, ah, cm, fr, cn, co int32
	var aS, aT, fs, cp, aU, cq, cr, L, l, cs, ai, ct, ft, cu, N, aV int32
	var fu, cv, fv, cw, cx, fw, cy, aj, fx, aW, aX, ak, cz, cA, fy, al int32
	var aY, am, fz, cB, O, cC, cD, fA, cE, cF, fB, cG, aZ, fC, fD, cH int32
	var a0, cI, cJ, P, cK, fE, fF, a1, a2, a3, fG, cL, fH, Q, fI, cM int32
	var cN, cO, cP, an, fJ, a4, a5, fK, cQ, cR, fL, cS, cT, fM, cU, cV int32
	var fN, cW, cX, cY, cZ, fO, fP, c0, fQ, c1, c2, fR, a6, fS, s, R int32
	var fT, fU, fV, a7, fW, ao, a8, t, fX, fY, fZ, f0, f1, a9, f2, f3 int32
	var f4, f5, c3, ap, ba, u, f6, f7, f8, f9, ga, v, S, gb, gc, gd int32
	var bb, ge, aq, bc, w, gf, gg, gh, gi, gj, bd, gk, gl, gm, gn, T int32
	var c4, ar, gp, gq, c5, gr, gs, gt, gu, c6, f, c7, c8, c9, g, gv int32
	var be, h, da, gw, gx, gy, db, gz, bf, bg, gA, gB, dc, dd, bh, de int32
	var gC, x, U, gD, gE, gF, bi, gG, as, bj, y, gH, gI, gJ, gK, gL int32
	var at, gM, gN, gO, gP, df, dg, dh, au, bk, z, gQ, gR, gS, gT, gU int32
	var A, V, gV, gW, gX, bl, gY, av, bm, B, gZ, g0, g1, g2, g3, bn int32
	var g4, g5, g6, g7, aw, di, bo, ax, dj, dk, ay, bp, dl, dm, az, g8 int32
	var g9, bq, br, ha, C, W, hb, hc, hd, bs, he, aA, bt, D, hf, hg int32
	var hh, hi, hj, bu, hk, hl, hm, hn, dn, aB, bv, E, ho, hp, hq, hr int32
	var hs, F, X, ht, hu, hv, bw, hw, aC, bx, G, hx, hy, hz, hA, hB int32
	var by, hC, hD, hE, hF, Y, hG, do, dp, hH, hI, dq, hJ, aD, bz, hK int32
	var dr, hL, hM, ds, dt, du, dv, dw, hN, dx, dy, dz, dA, hO, dB, dC int32
	var d int32
	var bA, hP, Z, H float64
	var aE, hQ, hR, dD, bB, hS, hT, dE, dF, bC, dG, bD, dH, dI, aF, dJ int64
	var dK, dL, hU, dM, hV, hW, dN, dO, dP, hX, hY, hZ, dQ, dR, dS, dT int64
	var h0, dU, dV, dW, h1, h2, h3, dX, bE, h4, h5, dY, dZ, bF, d0, bG int64
	var d1, d2, aG, d3, d4, d5, h6, h7, h8, d6, bH, h9, ia, d7, d8, bI int64
	var d9, bJ, ea, eb, aH, ec, ed, ee, ib, ic, id, ie, ig, ef, bK, ih int64
	var ii, eg, eh, bL, ei, bM, ej, ek, aI, el, em, en, ij, ik, il, eo int64
	var bN, im, in, ep, eq, bO, er, bP, es, et, aJ, eu, ev, ew, io, ip int64
	var iq, ex, bQ, ir, is, ey, ez, bR, eA, bS, eB, eC, aK, eD, eE, eF int64
	var it, iu, iv, eG, bT, iw, ix, eH, eI, bU, eJ, bV, eK, eL, aL, eM int64
	var eN, eO, iy int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eW, e4, e7, fh, fQ, fU, f2, f5, gc, gk, gn, gs, gE, gM, gP, gW
	_, _, _, _, _, _, _, _, _, _, _ = g4, g7, g8, hc, hk, hn, hu, hC, hF, hG, hH
	e = l0
	aa = l3
	eP = m.G0
	b = eP - 208
	m.G0 = b
	bA = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = base.I32_trunc_sat_f64_u(bA)
	bW = 2147483647
	if uint32(I) < uint32(bW) {
		goto K
	}
	ab = bW
L:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ac = base.I32_wrap_i64(aE)
	if ac == 5 {
		goto M
	}
	ad = l2
N:
	eQ = 0
	eR = *(*int32)(unsafe.Add(a, _consts[120]))
	if eR == eQ {
		goto O
	}
	eS = *(*int32)(unsafe.Add(a, _consts[121]))
	aP = eS
P:
	fb = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = *(*int32)(unsafe.Add(a, _consts[122]))
	bZ = 16
	b0 = aa<<8 ^ e<<(uint(bZ)%32) ^ ad
	b1 = (int32(uint32(b0)>>15) ^ b0) * -2048144777
	b2 = (int32(uint32(b1)>>13) ^ b1) * -1028477379
	b3 = (bY + -1) & (int32(uint32(b2)>>(uint(bZ)%32)) ^ b2)
	b4 = b3 << 1
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+aP+b4))))
	if b5 == fb {
		ce = b4
		goto Q
	}
	fc = *(*int32)(unsafe.Add(a, _consts[120]))
	p = aP
	b6 = b5
	q = bY
	b7 = b3
	i = fc
R:
	af = b6 & 65535
	K = c + i + af*24
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(K)+4)))
	if e != fd {
		j = p
		k = q
		r = i
		goto d
	}
	fe = *(*int32)(unsafe.Add(a, uint32(K)))
	if fe != ad {
		j = p
		k = q
		r = i
		goto d
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(K)+20)))
	if aa != ff {
		j = p
		k = q
		r = i
		goto d
	}
	if e&-2 == 2 {
		d = af
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if b8 == I {
		d = af
		goto a
	}
	if ac == 5 {
		j = p
		k = q
		r = i
		goto d
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+21)))
	if b9&255 == 5 {
		j = p
		k = q
		r = i
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = bA
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(b8)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aE
	dM = base.I64_extend_i32_u(b9) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dM
	hV = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hW
	fg = Fn2594(m, b+144, b+128)
	a = m.M
	if fg != 0 {
		d = af
		goto a
	}
	fh = 0
	fi = *(*int32)(unsafe.Add(a, _consts[121]))
	fj = *(*int32)(unsafe.Add(a, _consts[122]))
	fk = *(*int32)(unsafe.Add(a, _consts[120]))
	j = fi
	k = fj
	r = fk
d:
	ca = 1
	cb = (k + -1) & (b7 + ca)
	cc = cb << (uint(ca) % 32)
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(c+j+cc))))
	if cd != 0 {
		p = j
		b6 = cd
		q = k
		b7 = cb
		i = r
		goto R
	}
	ce = cc
Q:
	fl = *(*int32)(unsafe.Add(a, _consts[123]))
	if fl <= 65534 {
		goto S
	}
	d = 0
a:
	m.G0 = b + 208
	return d
K:
	ab = I
	goto L
M:
	ad = ab
	goto N
O:
	eT = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = 4
	*(*int32)(unsafe.Add(a, _consts[124])) = 1024
	eU = m.G0
	n = eU - 32
	m.G0 = n
	J = 24576
p:
	eV = *(*int32)(unsafe.Add(a, _consts[12]))
	if eV != 0 {
		goto T
	}
	Fn2505(m)
	a = m.M
	goto p
U:
	e8 = 0
	*(*int32)(unsafe.Add(a, _consts[122])) = 4096
	*(*int32)(unsafe.Add(a, _consts[120])) = aO
	e9 = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	bX = Fn2481(m, e9, e8)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = bX
	aP = bX
	goto P
V:
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = e5
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	hU = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(hU) >> 20)
	e6 = *(*int32)(unsafe.Add(a, _consts[63]))
	e7 = Fn2475(m, e6, 16784746, n)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = n + 32
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[7]))) = o + ae
	e0 = *(*int32)(unsafe.Add(a, _consts[9]))
	e1 = -2
	*(*uint8)(unsafe.Add(a, uint32(e0+int32(uint32(o)>>4)))) = uint8(e1)
	if ae == 0 {
		aO = o
		goto h
	}
	e2 = 0
	e3 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, e3+o, e2, ae)
	aO = o
	goto h
T:
	eW = 0
	hQ = *(*int64)(unsafe.Add(a, _consts[64]))
	hR = *(*int64)(unsafe.Add(a, _consts[65]))
	dD = hQ + hR
	bB = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	hS = *(*int64)(unsafe.Add(a, _consts[67]))
	if hS < 51 {
		bD = bB
		goto X
	}
	hT = *(*int64)(unsafe.Add(a, _consts[68]))
	dE = hT << 1
	dF = 134217728
	if dE < dF {
		goto Y
	}
	bC = dF
Z:
	if bB < bC {
		goto aa
	}
	dG = bB
ab:
	bD = dG
X:
	dH = 134217728
	dI = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	if uint64(dI) < uint64(dH) {
		goto ac
	}
	aF = 0
ad:
	dJ = 1048576
	if uint64(dJ) < uint64(aF) {
		goto ae
	}
	dK = dJ
af:
	if uint64(aF) < uint64(bD) {
		goto ag
	}
	dL = bD
ah:
	if dD < dL {
		goto ai
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn2524(m, dD)
	a = m.M
ai:
	if uint32(J) < 8193 {
		goto aj
	}
	eX = Fn2525(m, J, eT)
	a = m.M
	aO = eX
	goto h
Y:
	bC = dE
	goto Z
aa:
	dG = bC
	goto ab
ac:
	aF = int64(uint64(dH-dI) >> 2)
	goto ad
ae:
	dK = aF
	goto af
ag:
	dL = dK
	goto ah
aj:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J+7)>>3))+uint32(_consts[60]))))
	eY = Fn2523(m, aM)
	a = m.M
	if eY == 0 {
		goto V
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<1)+uint32(_consts[6]))))
	aN = aM * 12
	o = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[7])))
	eZ = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[8])))
	if uint32(eZ) <= uint32(o) {
		J = ae
		goto p
	}
	goto W
q:
	return 0
S:
	cf = e + -4
	if 4294967293 < uint32(cf) {
		goto r
	}
	if e == 1 {
		goto b
	}
	fm = 0
	fn = *(*int32)(unsafe.Add(a, _consts[120]))
	cg = fn + e*24
	ch = c + cg
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(ch)+6)))
	if 11 < uint32(ag) {
		goto ak
	}
	if ag == 0 {
		goto b
	}
	fo = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	aQ = c + fo + 8
	ci = ag
al:
	fp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if fp == l2 {
		goto am
	}
	cj = ci + -1
	if cj == 0 {
		goto r
	}
	aQ = aQ + 12
	ci = cj
	goto al
b:
	fQ = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[123]))
	c2 = *(*int32)(unsafe.Add(a, _consts[124]))
	if c2 <= c1 {
		goto an
	}
	fR = *(*int32)(unsafe.Add(a, _consts[120]))
	c6 = fR
	f = c1
ao:
	c7 = f + 1
	if c7 < f {
		goto ap
	}
	c8 = c7
aq:
	*(*int32)(unsafe.Add(a, _consts[123])) = c8
	c9 = c + c6
	g = c9 + f*24
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(e)
	gv = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*uint16)(unsafe.Add(a, uint32(c+gv+ce))) = uint16(f)
	if 4294967293 < uint32(cf) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ab
	*(*uint8)(unsafe.Add(a, uint32(g)+21)) = uint8(ac)
	be = c9 + e*24
	h = int32(*(*uint16)(unsafe.Add(a, uint32(be)+6)))
	da = h + 1
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(da)
	ic = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = id
	gw = Fn1083(m, b)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto q
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(be)+22)))
	db = 0
	gz = base.B2i32(gw != -1) | base.B2i32(gy != db)
	*(*uint8)(unsafe.Add(a, uint32(g)+22)) = uint8(gz)
	bf = *(*int32)(unsafe.Add(a, uint32(be)+8))
	bg = c + bf
	if bf == db {
		goto t
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bg)))
	if gA != h {
		goto t
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if gB != h {
		bp = bf
		goto u
	}
t:
	dc = h << 1
	dd = 4
	if uint32(dd) < uint32(dc) {
		goto ar
	}
	bh = dd
as:
	de = bh * 12
	if uint32(h) < 342 {
		goto at
	}
	gC = m.G0
	x = gC - 32
	m.G0 = x
	U = de + 8
v:
	gD = *(*int32)(unsafe.Add(a, _consts[12]))
	if gD != 0 {
		goto au
	}
	Fn2505(m)
	a = m.M
	goto v
r:
	if e != 2 {
		goto b
	}
	if I == 0 {
		goto b
	}
	ck = 16
	aR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cl = aR + ck
	if aR < 4 {
		aS = ck
		aT = 374761393
		goto av
	}
	ah = 20
	cm = 374761393
aw:
	fr = *(*int32)(unsafe.Add(a, uint32(c+ah)))
	cn = base.I32_rotl(fr*-1028477379+cm, int32(17)) * 668265263
	co = ah + 4
	if co <= cl {
		ah = co
		cm = cn
		goto aw
	}
	aS = ah + 0
	aT = cn
av:
	if aS == cl {
		aU = aT
		goto ax
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c+aS)+4))
	cp = -1
	aU = base.I32_rotl(fs&int32(int64(cp<<(uint(aR<<3)%32))^int64(cp))*-1028477379+aT, int32(17)) * 668265263
ax:
	cq = (int32(uint32(aU)>>15) ^ aU) * -2048144777
	cr = (int32(uint32(cq)>>13) ^ cq) * -1028477379
	L = int32(uint32(cr)>>16) ^ cr
	l = c + I
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	switch cs {
	case 0:
		goto ay
	case 1:
		goto c
	default:
	}
	cM = *(*int32)(unsafe.Add(a, _consts[120]))
	cN = cs * 24
	cO = cM + cN
	cP = c + cO
	an = int32(*(*uint16)(unsafe.Add(a, uint32(cP)+6)))
	if 11 < uint32(an) {
		goto az
	}
	if an == 0 {
		goto c
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	a4 = c + fJ + 8
	a5 = 0
aA:
	fK = *(*int32)(unsafe.Add(a, uint32(a4)))
	if fK == L {
		goto aB
	}
	cQ = a5 + 1
	if an != cQ {
		a4 = a4 + 12
		a5 = cQ
		goto aA
	}
c:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if cZ&64 != 0 {
		goto aC
	}
	fO = cZ | 64
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(fO)
	d = 0
	goto a
ak:
	fq = Fn1585(m, cg, ag, l2)
	a = m.M
	if fq == 0 {
		goto b
	}
	d = fm
	goto a
am:
	d = 0
	goto a
w:
	if cY != 0 {
		goto b
	}
	goto c
x:
	if base.F64_lt(H, float64(0)) != 0 {
		goto aD
	}
	cW = 2147483647
aE:
	if base.F64_ne(H, H) != 0 {
		goto aF
	}
	cX = cW
aG:
	cY = cX
	goto w
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = bA
	ai = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ct&8 != 0 {
		goto aH
	}
	ft = *(*int32)(unsafe.Add(a, uint32(l)))
	cu = ft * 20
	if cu < 1 {
		goto c
	}
	N = ai
aI:
	aV = c + N
	fu = *(*int32)(unsafe.Add(a, uint32(aV)))
	if fu != L {
		goto aJ
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	if cv == 16 {
		Q = N
		goto e
	}
	dN = int64(*(*uint8)(unsafe.Add(a, uint32(aV+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(cv)
	dO = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dO
	dP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dN
	hX = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hX
	fv = Fn2594(m, b+64, b+48)
	a = m.M
	if fv != 0 {
		Q = N
		goto e
	}
aJ:
	cw = N + 20
	if cw < cu+ai {
		N = cw
		goto aI
	}
	goto c
e:
	if Q == 0 {
		goto c
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	H = base.F64_add(base.F64_div(base.F64_convert_i32_s(Q-fI), float64(20)), float64(1))
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto x
	}
	cY = base.I32_trunc_sat_f64_s(H)
	goto w
aH:
	if ct&32 == 0 {
		goto aK
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hZ
	cx = b + 192
	fw = 0
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	hP = *(*float64)(unsafe.Add(a, uint32(b+112)))
	aj = cy + base.I32_trunc_sat_f64_u(hP)
	fx = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	aW = cy + fx
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+19)))
	ak = aX & 31
	cz = *(*int32)(unsafe.Add(a, uint32(aj)))
	cA = int32(1) << (uint(aX) % 32)
	if cA < 16 {
		al = fw
		goto y
	}
	if 15 < uint32(ak) {
		goto aL
	}
	Z = base.F64_convert_i32_u(int32(5) << (uint(ak) % 32))
aM:
	if base.F64_gt(Z, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(Z, float64(2.147483648e+09)) == 0 {
		goto z
	}
	al = base.I32_trunc_sat_f64_s(Z)
y:
	aY = int32(int64(aW) + int64(int32(20)<<(uint(aX)%32)))
	if al == 0 {
		goto aN
	}
	base.MemoryFill(m, aY, int32(0), al)
aN:
	if cz < 1 {
		goto aO
	}
	am = 0
aP:
	fz = *(*int32)(unsafe.Add(a, uint32(aW+am*20)))
	cB = fz
aQ:
	O = cB & int32(int64(int32(2)<<(uint(ak)%32))+int64(int32(-1)))
	if cA < 32769 {
		goto aR
	}
	cC = 2
	cD = aY + int32(uint32(O)>>(uint(cC)%32))*20 + O<<(uint(cC)%32)&12
	fA = *(*int32)(unsafe.Add(a, uint32(cD)))
	if fA != 0 {
		goto A
	}
	cE = am + 1
	*(*int32)(unsafe.Add(a, uint32(cD))) = cE
	aZ = cE
aS:
	if aZ != cz {
		am = aZ
		goto aP
	}
aO:
	dQ = 0
	*(*int64)(unsafe.Add(a, uint32(cx))) = dQ
	*(*int64)(unsafe.Add(a, uint32(cx)+8)) = dQ
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	fD = fC & 223
	*(*uint8)(unsafe.Add(a, uint32(aj)+4)) = uint8(fD)
aK:
	cH = c + ai
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+19)))
	cI = int32(int64(cH) + int64(int32(20)<<(uint(a0)%32)))
	cJ = L
aT:
	P = cJ & int32(int64(int32(2)<<(uint(a0)%32))+int64(int32(-1)))
	if int32(1)<<(uint(a0)%32) < 32769 {
		goto aU
	}
	cK = 2
	fE = *(*int32)(unsafe.Add(a, uint32(cI+int32(uint32(P)>>(uint(cK)%32))*20+P<<(uint(cK)%32)&12)))
	a1 = fE
aV:
	if a1 == 0 {
		goto c
	}
	a2 = ai + -20 + a1*20
	a3 = c + a2
	fG = *(*int32)(unsafe.Add(a, uint32(a3)))
	if fG != L {
		goto aW
	}
	cL = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if cL == 16 {
		Q = a2
		goto e
	}
	dR = int64(*(*uint8)(unsafe.Add(a, uint32(a3)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(cL)
	dS = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dS
	dT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dR
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h0
	fH = Fn2594(m, b+96, b+80)
	a = m.M
	if fH != 0 {
		Q = a2
		goto e
	}
aW:
	cJ = P + 1
	goto aT
z:
	fy = Fn2490(m, Z)
	a = m.M
	al = fy
	goto y
aL:
	Z = base.F64_convert_i32_s(int32(10) << (uint(ak) % 32))
	goto aM
aX:
	cG = am + 1
	*(*uint16)(unsafe.Add(a, uint32(cF))) = uint16(cG)
	aZ = cG
	goto aS
A:
	cB = O + 1
	goto aQ
aR:
	cF = aY + O>>3*20 + O<<1&14
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(cF))))
	if fB == 0 {
		goto aX
	}
	goto A
aU:
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(cI+P>>3*20+P<<1&14))))
	a1 = fF
	goto aV
B:
	fM = *(*int32)(unsafe.Add(a, uint32(c+cS+cN)+8))
	cU = c + fM + cT*12
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	if cV == 16 {
		goto b
	}
	dU = int64(*(*uint8)(unsafe.Add(a, uint32(cU+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(cV)
	dV = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dV
	dW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dU
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h1
	fN = Fn2594(m, b+32, b+16)
	a = m.M
	if fN == 0 {
		goto c
	}
	goto b
aB:
	cS = cM
	cT = a5 + 1
	goto B
az:
	cR = Fn1585(m, cO, an, L)
	a = m.M
	if cR == 0 {
		goto c
	}
	fL = *(*int32)(unsafe.Add(a, _consts[120]))
	cS = fL
	cT = cR
	goto B
aD:
	cW = -2147483648
	goto aE
aF:
	cX = 0
	goto aG
aC:
	fP = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[126]))
	if 2047 < c0 {
		d = fP
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[126])) = c0 + 1
	goto b
an:
	a6 = c2 * 48
	if uint32(a6) < 8193 {
		goto aY
	}
	fS = m.G0
	s = fS - 32
	m.G0 = s
	R = a6
C:
	fT = *(*int32)(unsafe.Add(a, _consts[12]))
	if fT != 0 {
		goto aZ
	}
	Fn2505(m)
	a = m.M
	goto C
f:
	c4 = 2147483647
	if uint32(T) < uint32(c4) {
		goto a0
	}
	ar = c4
a1:
	gp = 0
	gq = *(*int32)(unsafe.Add(a, _consts[124]))
	c5 = gq * 24
	if c5 == gp {
		goto a2
	}
	gr = *(*int32)(unsafe.Add(a, _consts[120]))
	base.MemoryCopy(m, c+ar, c+gr, c5)
a2:
	gs = 0
	*(*int32)(unsafe.Add(a, _consts[120])) = ar
	gt = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, _consts[124])) = gt << 1
	gu = *(*int32)(unsafe.Add(a, _consts[123]))
	c6 = ar
	f = gu
	goto ao
aY:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a6)>>3))+uint32(_consts[60]))))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c3<<1)+uint32(_consts[6]))))
	ba = c3 * 12
	u = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[7])))
	f6 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[8])))
	if uint32(f6) <= uint32(u) {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[7]))) = u + ap
	f7 = 0
	f8 = *(*int32)(unsafe.Add(a, _consts[9]))
	f9 = 254
	*(*uint8)(unsafe.Add(a, uint32(f8+int32(uint32(u)>>4)))) = uint8(f9)
	if ap == f7 {
		T = u
		goto f
	}
	base.MemoryFill(m, c+u, int32(0), ap)
	T = u
	goto f
a4:
	T = a9
	goto f
a5:
	f2 = 0
	f3 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(s+16))) = f3
	*(*int32)(unsafe.Add(a, uint32(s))) = R
	h6 = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = int64(uint64(h6) >> 20)
	f4 = *(*int32)(unsafe.Add(a, _consts[63]))
	f5 = Fn2475(m, f4, 16784746, s)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = s + 32
	goto a4
a6:
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[7]))) = t + ao
	fY = *(*int32)(unsafe.Add(a, _consts[9]))
	fZ = -2
	*(*uint8)(unsafe.Add(a, uint32(fY+int32(uint32(t)>>4)))) = uint8(fZ)
	if ao == 0 {
		a9 = t
		goto i
	}
	f0 = 0
	f1 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, f1+t, f0, ao)
	a9 = t
	goto i
aZ:
	fU = 0
	h2 = *(*int64)(unsafe.Add(a, _consts[64]))
	h3 = *(*int64)(unsafe.Add(a, _consts[65]))
	dX = h2 + h3
	bE = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	h4 = *(*int64)(unsafe.Add(a, _consts[67]))
	if h4 < 51 {
		bG = bE
		goto a7
	}
	h5 = *(*int64)(unsafe.Add(a, _consts[68]))
	dY = h5 << 1
	dZ = 134217728
	if dY < dZ {
		goto a8
	}
	bF = dZ
a9:
	if bE < bF {
		goto ba
	}
	d0 = bE
bb:
	bG = d0
a7:
	d1 = 134217728
	d2 = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	if uint64(d2) < uint64(d1) {
		goto bc
	}
	aG = 0
bd:
	d3 = 1048576
	if uint64(d3) < uint64(aG) {
		goto be
	}
	d4 = d3
bf:
	if uint64(aG) < uint64(bG) {
		goto bg
	}
	d5 = bG
bh:
	if dX < d5 {
		goto bi
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn2524(m, dX)
	a = m.M
bi:
	if uint32(R) < 8193 {
		goto bj
	}
	fV = Fn2525(m, R, 0)
	a = m.M
	a9 = fV
	goto i
a8:
	bF = dY
	goto a9
ba:
	d0 = bF
	goto bb
bc:
	aG = int64(uint64(d1-d2) >> 2)
	goto bd
be:
	d4 = aG
	goto bf
bg:
	d5 = d4
	goto bh
bj:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R+7)>>3))+uint32(_consts[60]))))
	fW = Fn2523(m, a7)
	a = m.M
	if fW == 0 {
		goto a5
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(a7<<1)+uint32(_consts[6]))))
	a8 = a7 * 12
	t = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[7])))
	fX = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[8])))
	if uint32(fX) <= uint32(t) {
		R = ao
		goto C
	}
	goto a6
a3:
	ga = m.G0
	v = ga - 32
	m.G0 = v
	S = ap
D:
	gb = *(*int32)(unsafe.Add(a, _consts[12]))
	if gb != 0 {
		goto bk
	}
	Fn2505(m)
	a = m.M
	goto D
bl:
	T = bd
	goto f
bm:
	gk = 0
	gl = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(v+16))) = gl
	*(*int32)(unsafe.Add(a, uint32(v))) = S
	ib = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = int64(uint64(ib) >> 20)
	gm = *(*int32)(unsafe.Add(a, _consts[63]))
	gn = Fn2475(m, gm, 16784746, v)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = v + 32
	goto bl
bn:
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[7]))) = w + aq
	gg = *(*int32)(unsafe.Add(a, _consts[9]))
	gh = -2
	*(*uint8)(unsafe.Add(a, uint32(gg+int32(uint32(w)>>4)))) = uint8(gh)
	if aq == 0 {
		bd = w
		goto j
	}
	gi = 0
	gj = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, gj+w, gi, aq)
	bd = w
	goto j
bk:
	gc = 0
	h7 = *(*int64)(unsafe.Add(a, _consts[64]))
	h8 = *(*int64)(unsafe.Add(a, _consts[65]))
	d6 = h7 + h8
	bH = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	h9 = *(*int64)(unsafe.Add(a, _consts[67]))
	if h9 < 51 {
		bJ = bH
		goto bo
	}
	ia = *(*int64)(unsafe.Add(a, _consts[68]))
	d7 = ia << 1
	d8 = 134217728
	if d7 < d8 {
		goto bp
	}
	bI = d8
bq:
	if bH < bI {
		goto br
	}
	d9 = bH
bs:
	bJ = d9
bo:
	ea = 134217728
	eb = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	if uint64(eb) < uint64(ea) {
		goto bt
	}
	aH = 0
bu:
	ec = 1048576
	if uint64(ec) < uint64(aH) {
		goto bv
	}
	ed = ec
bw:
	if uint64(aH) < uint64(bJ) {
		goto bx
	}
	ee = bJ
by:
	if d6 < ee {
		goto bz
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn2524(m, d6)
	a = m.M
bz:
	if uint32(S) < 8193 {
		goto bA
	}
	gd = Fn2525(m, S, 0)
	a = m.M
	bd = gd
	goto j
bp:
	bI = d7
	goto bq
br:
	d9 = bI
	goto bs
bt:
	aH = int64(uint64(ea-eb) >> 2)
	goto bu
bv:
	ed = aH
	goto bw
bx:
	ee = ed
	goto by
bA:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S+7)>>3))+uint32(_consts[60]))))
	ge = Fn2523(m, bb)
	a = m.M
	if ge == 0 {
		goto bm
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[6]))))
	bc = bb * 12
	w = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[7])))
	gf = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[8])))
	if uint32(gf) <= uint32(w) {
		S = aq
		goto D
	}
	goto bn
a0:
	ar = T
	goto a1
ap:
	c8 = 2147483647
	goto aq
s:
	g8 = 0
	g9 = *(*int32)(unsafe.Add(a, _consts[123]))
	bq = *(*int32)(unsafe.Add(a, _consts[122]))
	if g9<<1 <= bq {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[122])) = bq << 1
	br = bq << 2
	if uint32(br) < 8193 {
		goto bB
	}
	ha = m.G0
	C = ha - 32
	m.G0 = C
	W = br
E:
	hb = *(*int32)(unsafe.Add(a, _consts[12]))
	if hb != 0 {
		goto bC
	}
	Fn2505(m)
	a = m.M
	goto E
u:
	dl = c + bp
	*(*int32)(unsafe.Add(a, uint32(dl))) = da
	dm = 12
	az = dl + h*dm
	*(*uint8)(unsafe.Add(a, uint32(az+17))) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(az+16))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(az+dm))) = ab
	*(*int32)(unsafe.Add(a, uint32(az+8))) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bp
	goto s
ar:
	bh = dc
	goto as
k:
	*(*int32)(unsafe.Add(a, uint32(c+ay)+4)) = bh
	bp = ay
	goto u
F:
	dj = h * 12
	if dj == 0 {
		ay = ax
		goto k
	}
	dk = 8
	base.MemoryCopy(m, c+ax+dk, bg+dk, dj)
	ay = ax
	goto k
at:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(de+15)>>3))+uint32(_consts[60]))))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(dh<<1)+uint32(_consts[6]))))
	bk = dh * 12
	z = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[7])))
	gQ = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[8])))
	if uint32(gQ) <= uint32(z) {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[7]))) = z + au
	gR = 0
	gS = *(*int32)(unsafe.Add(a, _consts[9]))
	gT = 254
	*(*uint8)(unsafe.Add(a, uint32(gS+int32(uint32(z)>>4)))) = uint8(gT)
	if au == gR {
		aw = z
		goto G
	}
	base.MemoryFill(m, c+z, int32(0), au)
	aw = z
G:
	di = 2147483647
	if uint32(aw) < uint32(di) {
		goto bE
	}
	bo = di
bF:
	if h == 0 {
		ay = bo
		goto k
	}
	ax = bo
	goto F
bG:
	df = 2147483647
	if uint32(at) < uint32(df) {
		goto bH
	}
	dg = df
bI:
	ax = dg
	goto F
bJ:
	gM = 0
	gN = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(x+16))) = gN
	*(*int32)(unsafe.Add(a, uint32(x))) = U
	ij = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = int64(uint64(ij) >> 20)
	gO = *(*int32)(unsafe.Add(a, _consts[63]))
	gP = Fn2475(m, gO, 16784746, x)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = x + 32
	goto bG
bK:
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[7]))) = y + as
	gI = *(*int32)(unsafe.Add(a, _consts[9]))
	gJ = -2
	*(*uint8)(unsafe.Add(a, uint32(gI+int32(uint32(y)>>4)))) = uint8(gJ)
	if as == 0 {
		at = y
		goto l
	}
	gK = 0
	gL = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, gL+y, gK, as)
	at = y
	goto l
au:
	gE = 0
	ie = *(*int64)(unsafe.Add(a, _consts[64]))
	ig = *(*int64)(unsafe.Add(a, _consts[65]))
	ef = ie + ig
	bK = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	ih = *(*int64)(unsafe.Add(a, _consts[67]))
	if ih < 51 {
		bM = bK
		goto bL
	}
	ii = *(*int64)(unsafe.Add(a, _consts[68]))
	eg = ii << 1
	eh = 134217728
	if eg < eh {
		goto bM
	}
	bL = eh
bN:
	if bK < bL {
		goto bO
	}
	ei = bK
bP:
	bM = ei
bL:
	ej = 134217728
	ek = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	if uint64(ek) < uint64(ej) {
		goto bQ
	}
	aI = 0
bR:
	el = 1048576
	if uint64(el) < uint64(aI) {
		goto bS
	}
	em = el
bT:
	if uint64(aI) < uint64(bM) {
		goto bU
	}
	en = bM
bV:
	if ef < en {
		goto bW
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn2524(m, ef)
	a = m.M
bW:
	if uint32(U) < 8193 {
		goto bX
	}
	gF = Fn2525(m, U, 0)
	a = m.M
	at = gF
	goto l
bM:
	bL = eg
	goto bN
bO:
	ei = bL
	goto bP
bQ:
	aI = int64(uint64(ej-ek) >> 2)
	goto bR
bS:
	em = aI
	goto bT
bU:
	en = em
	goto bV
bX:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U+7)>>3))+uint32(_consts[60]))))
	gG = Fn2523(m, bi)
	a = m.M
	if gG == 0 {
		goto bJ
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(bi<<1)+uint32(_consts[6]))))
	bj = bi * 12
	y = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[7])))
	gH = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[8])))
	if uint32(gH) <= uint32(y) {
		U = as
		goto v
	}
	goto bK
bH:
	dg = at
	goto bI
bD:
	gU = m.G0
	A = gU - 32
	m.G0 = A
	V = au
H:
	gV = *(*int32)(unsafe.Add(a, _consts[12]))
	if gV != 0 {
		goto bY
	}
	Fn2505(m)
	a = m.M
	goto H
bZ:
	aw = bn
	goto G
b0:
	g4 = 0
	g5 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(A+16))) = g5
	*(*int32)(unsafe.Add(a, uint32(A))) = V
	io = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = int64(uint64(io) >> 20)
	g6 = *(*int32)(unsafe.Add(a, _consts[63]))
	g7 = Fn2475(m, g6, 16784746, A)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = A + 32
	goto bZ
b1:
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[7]))) = B + av
	g0 = *(*int32)(unsafe.Add(a, _consts[9]))
	g1 = -2
	*(*uint8)(unsafe.Add(a, uint32(g0+int32(uint32(B)>>4)))) = uint8(g1)
	if av == 0 {
		bn = B
		goto m
	}
	g2 = 0
	g3 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, g3+B, g2, av)
	bn = B
	goto m
bY:
	gW = 0
	ik = *(*int64)(unsafe.Add(a, _consts[64]))
	il = *(*int64)(unsafe.Add(a, _consts[65]))
	eo = ik + il
	bN = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	im = *(*int64)(unsafe.Add(a, _consts[67]))
	if im < 51 {
		bP = bN
		goto b2
	}
	in = *(*int64)(unsafe.Add(a, _consts[68]))
	ep = in << 1
	eq = 134217728
	if ep < eq {
		goto b3
	}
	bO = eq
b4:
	if bN < bO {
		goto b5
	}
	er = bN
b6:
	bP = er
b2:
	es = 134217728
	et = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	if uint64(et) < uint64(es) {
		goto b7
	}
	aJ = 0
b8:
	eu = 1048576
	if uint64(eu) < uint64(aJ) {
		goto b9
	}
	ev = eu
ca:
	if uint64(aJ) < uint64(bP) {
		goto cb
	}
	ew = bP
cc:
	if eo < ew {
		goto cd
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn2524(m, eo)
	a = m.M
cd:
	if uint32(V) < 8193 {
		goto ce
	}
	gX = Fn2525(m, V, 0)
	a = m.M
	bn = gX
	goto m
b3:
	bO = ep
	goto b4
b5:
	er = bO
	goto b6
b7:
	aJ = int64(uint64(es-et) >> 2)
	goto b8
b9:
	ev = aJ
	goto ca
cb:
	ew = ev
	goto cc
ce:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V+7)>>3))+uint32(_consts[60]))))
	gY = Fn2523(m, bl)
	a = m.M
	if gY == 0 {
		goto b0
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(bl<<1)+uint32(_consts[6]))))
	bm = bl * 12
	B = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[7])))
	gZ = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[8])))
	if uint32(gZ) <= uint32(B) {
		V = av
		goto H
	}
	goto b1
bE:
	bo = aw
	goto bF
g:
	hG = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = Y
	do = *(*int32)(unsafe.Add(a, _consts[123]))
	if do < 5 {
		d = f
		goto a
	}
	dp = c + Y
	hH = 0
	hI = *(*int32)(unsafe.Add(a, _consts[122]))
	dq = hI + -1
	hJ = *(*int32)(unsafe.Add(a, _consts[120]))
	aD = 4
cf:
	bz = c + hJ + aD*24
	hK = int32(*(*uint16)(unsafe.Add(a, uint32(bz)+4)))
	dr = 16
	hL = *(*int32)(unsafe.Add(a, uint32(bz)))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+20)))
	ds = hK<<(uint(dr)%32) ^ hL ^ hM<<8
	dt = (int32(uint32(ds)>>15) ^ ds) * -2048144777
	du = (int32(uint32(dt)>>13) ^ dt) * -1028477379
	dv = (int32(uint32(du)>>(uint(dr)%32)) ^ du) & dq
	dw = dp + dv<<1
	hN = int32(*(*uint16)(unsafe.Add(a, uint32(dw))))
	if hN == 0 {
		dB = dw
		goto cg
	}
	dx = dv
ch:
	dy = 1
	dz = (dx + dy) & dq
	dA = dp + dz<<(uint(dy)%32)
	hO = int32(*(*uint16)(unsafe.Add(a, uint32(dA))))
	if hO != 0 {
		dx = dz
		goto ch
	}
	dB = dA
cg:
	*(*uint16)(unsafe.Add(a, uint32(dB))) = uint16(aD)
	dC = aD + 1
	if dC < do {
		aD = dC
		goto cf
	}
	d = f
	goto a
bB:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(br+7)>>3))+uint32(_consts[60]))))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(dn<<1)+uint32(_consts[6]))))
	bv = dn * 12
	E = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[7])))
	ho = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[8])))
	if uint32(ho) <= uint32(E) {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[7]))) = E + aB
	hp = 0
	hq = *(*int32)(unsafe.Add(a, _consts[9]))
	hr = 254
	*(*uint8)(unsafe.Add(a, uint32(hq+int32(uint32(E)>>4)))) = uint8(hr)
	if aB == hp {
		Y = E
		goto g
	}
	base.MemoryFill(m, c+E, int32(0), aB)
	Y = E
	goto g
cj:
	Y = bu
	goto g
ck:
	hk = 0
	hl = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(C+16))) = hl
	*(*int32)(unsafe.Add(a, uint32(C))) = W
	it = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = int64(uint64(it) >> 20)
	hm = *(*int32)(unsafe.Add(a, _consts[63]))
	hn = Fn2475(m, hm, 16784746, C)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = C + 32
	goto cj
cl:
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[7]))) = D + aA
	hg = *(*int32)(unsafe.Add(a, _consts[9]))
	hh = -2
	*(*uint8)(unsafe.Add(a, uint32(hg+int32(uint32(D)>>4)))) = uint8(hh)
	if aA == 0 {
		bu = D
		goto n
	}
	hi = 0
	hj = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, hj+D, hi, aA)
	bu = D
	goto n
bC:
	hc = 0
	ip = *(*int64)(unsafe.Add(a, _consts[64]))
	iq = *(*int64)(unsafe.Add(a, _consts[65]))
	ex = ip + iq
	bQ = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	ir = *(*int64)(unsafe.Add(a, _consts[67]))
	if ir < 51 {
		bS = bQ
		goto cm
	}
	is = *(*int64)(unsafe.Add(a, _consts[68]))
	ey = is << 1
	ez = 134217728
	if ey < ez {
		goto cn
	}
	bR = ez
co:
	if bQ < bR {
		goto cp
	}
	eA = bQ
cq:
	bS = eA
cm:
	eB = 134217728
	eC = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	if uint64(eC) < uint64(eB) {
		goto cr
	}
	aK = 0
cs:
	eD = 1048576
	if uint64(eD) < uint64(aK) {
		goto ct
	}
	eE = eD
cu:
	if uint64(aK) < uint64(bS) {
		goto cv
	}
	eF = bS
cw:
	if ex < eF {
		goto cx
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn2524(m, ex)
	a = m.M
cx:
	if uint32(W) < 8193 {
		goto cy
	}
	hd = Fn2525(m, W, 0)
	a = m.M
	bu = hd
	goto n
cn:
	bR = ey
	goto co
cp:
	eA = bR
	goto cq
cr:
	aK = int64(uint64(eB-eC) >> 2)
	goto cs
ct:
	eE = aK
	goto cu
cv:
	eF = eE
	goto cw
cy:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(W+7)>>3))+uint32(_consts[60]))))
	he = Fn2523(m, bs)
	a = m.M
	if he == 0 {
		goto ck
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(bs<<1)+uint32(_consts[6]))))
	bt = bs * 12
	D = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[7])))
	hf = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[8])))
	if uint32(hf) <= uint32(D) {
		W = aA
		goto E
	}
	goto cl
ci:
	hs = m.G0
	F = hs - 32
	m.G0 = F
	X = aB
I:
	ht = *(*int32)(unsafe.Add(a, _consts[12]))
	if ht != 0 {
		goto cz
	}
	Fn2505(m)
	a = m.M
	goto I
cA:
	Y = by
	goto g
cB:
	hC = 0
	hD = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(F+16))) = hD
	*(*int32)(unsafe.Add(a, uint32(F))) = X
	iy = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = int64(uint64(iy) >> 20)
	hE = *(*int32)(unsafe.Add(a, _consts[63]))
	hF = Fn2475(m, hE, 16784746, F)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = F + 32
	goto cA
J:
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[7]))) = G + aC
	hy = *(*int32)(unsafe.Add(a, _consts[9]))
	hz = -2
	*(*uint8)(unsafe.Add(a, uint32(hy+int32(uint32(G)>>4)))) = uint8(hz)
	if aC == 0 {
		by = G
		goto o
	}
	hA = 0
	hB = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, hB+G, hA, aC)
	by = G
	goto o
cz:
	hu = 0
	iu = *(*int64)(unsafe.Add(a, _consts[64]))
	iv = *(*int64)(unsafe.Add(a, _consts[65]))
	eG = iu + iv
	bT = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	iw = *(*int64)(unsafe.Add(a, _consts[67]))
	if iw < 51 {
		bV = bT
		goto cC
	}
	ix = *(*int64)(unsafe.Add(a, _consts[68]))
	eH = ix << 1
	eI = 134217728
	if eH < eI {
		goto cD
	}
	bU = eI
cE:
	if bT < bU {
		goto cF
	}
	eJ = bT
cG:
	bV = eJ
cC:
	eK = 134217728
	eL = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	if uint64(eL) < uint64(eK) {
		goto cH
	}
	aL = 0
cI:
	eM = 1048576
	if uint64(eM) < uint64(aL) {
		goto cJ
	}
	eN = eM
cK:
	if uint64(aL) < uint64(bV) {
		goto cL
	}
	eO = bV
cM:
	if eG < eO {
		goto cN
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn2524(m, eG)
	a = m.M
cN:
	if uint32(X) < 8193 {
		goto cO
	}
	hv = Fn2525(m, X, 0)
	a = m.M
	by = hv
	goto o
cD:
	bU = eH
	goto cE
cF:
	eJ = bU
	goto cG
cH:
	aL = int64(uint64(eK-eL) >> 2)
	goto cI
cJ:
	eN = aL
	goto cK
cL:
	eO = eN
	goto cM
cO:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(X+7)>>3))+uint32(_consts[60]))))
	hw = Fn2523(m, bw)
	a = m.M
	if hw == 0 {
		goto cB
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(bw<<1)+uint32(_consts[6]))))
	bx = bw * 12
	G = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[7])))
	hx = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[8])))
	if uint32(hx) <= uint32(G) {
		X = aC
		goto I
	}
	goto J
	goto J
}
func Fn1216(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aa, b6, aE, o, f, g, b, aF, t, u, aG, aH, b7, b8, aI, aJ int32
	var aK, aL, aM, b9, ca, cb, aN, cc, cd, ab, aO, h, ac, aP, aQ, S int32
	var ce, aR, aS, ad, ae, cf, aT, af, aU, aV, H, d, e, T, v, aW int32
	var ag, I, aX, aY, J, ah, cg, aZ, ch, a0, ai, aj, U, a1, a2, ak int32
	var al, V, am, W, ci, a3, K, a4, a5, cj, a6, a7, ck, a8, an, cl int32
	var cm, L, a9, ao, ba, bb, N, bc, cn, co, ap, aq, ar, cp, bd, cq int32
	var w, O, cr, be, bf, bg, bh, X, cs, as, at, ct, bi, bj, cu, bk int32
	var bl, cv, bm, bn, cw, bo, au, bp, av, j, k, bq, br, z, A, cx int32
	var bs, cy, aw, ax, cz, bt, bu, cA, cB, bv, ay, az, P, bw, cC, cD int32
	var bx, cE, by, cF, bz, bA, p, l, n, c, B, C, bB, cG, cH, cI int32
	var cJ, bC, cK, cL, cM, cN, cO, cP, cQ, q, r, s, i, cR, bD, bE int32
	var aA, bF, bG, cS, aB, cT, cU, cV, x, D int32
	var Y, Q, Z, cW, cX, cY, bH, bI, bJ, bK, bL, E, bM, bN, cZ, c0 int64
	var c1, c2, bO, bP, F, bQ, bR, bS, c3, bT, bU, bV, c4, bW, bX, bY int64
	var c5, bZ, R, c6, c7, c8, c9, da, db, dc, dd, b0, b1, de, df, dg int64
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw int64
	var b2 int64
	var b3, b4, aC, aD, dx, b5, y, G, dy float64
	_, _, _, _, _, _, _ = b7, b8, cz, cB, cC, cH, cN
	aa = 0
	b6 = m.G0
	aE = b6 - 768
	m.G0 = aE
	o = l0
	f = l1
	g = l2
	b = aE
	aF = -1
	t = aa
	u = aa
	aG = aa
v:
	if aF == 1 {
		p = o
		l = f
		n = g
		c = b
		B = t
		C = u
		bB = aG
		goto g
	}
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Y
	Q = *(*int64)(unsafe.Add(a, uint32(f)+8))
	b3 = *(*float64)(unsafe.Add(a, uint32(f)))
	Z = *(*int64)(unsafe.Add(a, uint32(g)+8))
	b4 = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Q
	cW = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cY
	aH = Fn2607(m, b+416, b+400)
	a = m.M
	if aH != 2 {
		aN = aH
		goto h
	}
	b7 = base.B2i32(base.I32_wrap_i64(Z) == 2)
	if base.I32_wrap_i64(Z) == 2 {
		goto w
	}
	aC = b4
x:
	b8 = base.B2i32(base.I32_wrap_i64(Q) == 2)
	if base.I32_wrap_i64(Q) == 2 {
		goto y
	}
	aD = b3
z:
	if base.I32_wrap_i64(Z) == 2 {
		goto A
	}
	bH = Z
B:
	aI = base.I32_wrap_i64(bH)
	if base.I32_wrap_i64(Q) == 2 {
		goto C
	}
	bI = Q
D:
	aJ = base.I32_wrap_i64(bI)
	if aJ&-129 != 67 {
		goto i
	}
	if aI != 1 {
		goto i
	}
	if base.F64_ne(aC, float64(0)) != 0 {
		goto c
	}
	aK = base.I32_trunc_sat_f64_u(aD)
	if aK != 0 {
		aM = aK
		goto j
	}
k:
	bJ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bJ
	bK = 4678162491442724864
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bK
	bL = 7
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bL
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = E
	bM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bM
	bN = 4674296608559464448
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	Fn1372(m, b+648, b+224, b+208, b+192, b+176)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		q = o
		r = f
		s = g
		i = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = u
	cZ = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c2
	Fn1039(m, b+552, b+160, b+144)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		q = o
		r = f
		s = g
		i = b
		goto b
	}
	x = o
	D = b
d:
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = b2
	*(*int64)(unsafe.Add(a, uint32(x))) = b2
	m.G0 = D + 768
	return
b:
	cR = int32(m.ExcTag)
	dw = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cR == 0 {
		goto E
	}
	m.ExcPending = 1
F:
	return
g:
	if bB != 0 {
		goto G
	}
	b0 = 195
	*(*int64)(unsafe.Add(a, uint32(c)+496)) = b0
	b1 = 4674314200745508864
	*(*int64)(unsafe.Add(a, uint32(c)+488)) = b1
	*(*int32)(unsafe.Add(a, uint32(c)+760)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+764)) = C
	de = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = df
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = b1
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = b0
	Fn1121(m, c+504, c+96, c+80)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		q = p
		r = l
		s = n
		i = c
		goto b
	}
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = cI + -1
	dg = *(*int64)(unsafe.Add(a, uint32(c)+512))
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(c)+504))
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = dh
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+640))
	if cJ != 6 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+764)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+760)) = B
	di = *(*int64)(unsafe.Add(a, uint32(c)+640))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(c)+632))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dl
	bC = Fn1217(m, c+32, c+16, 0)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		q = p
		r = l
		s = n
		i = c
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cL+bC)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+760)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+764)) = C
	dm = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c))) = dn
	Fn1218(m, c+456, bC, c)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		q = p
		r = l
		s = n
		i = c
		goto b
	}
	x = p
	D = c
	goto d
c:
	bO = *(*int64)(unsafe.Add(a, uint32(f)+8))
	bP = bO & 4294967295
	ab = base.I32_wrap_i64(bO)
	if ab != 7 {
		goto I
	}
	aO = 31232
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	aP = ac + aO
	if ac < 4 {
		ad = 374761393
		ae = aO
		goto J
	}
	aQ = 374761393
	S = 31236
K:
	ce = *(*int32)(unsafe.Add(a, uint32(h+S)))
	aR = base.I32_rotl(ce*-1028477379+aQ, int32(17)) * 668265263
	aS = S + 4
	if aS <= aP {
		aQ = aR
		S = aS
		goto K
	}
	ad = aR
	ae = S
J:
	if ae == aP {
		af = ad
		goto L
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h+ae)+4))
	aT = -1
	af = base.I32_rotl(cf&int32(int64(aT<<(uint(ac<<3)%32))^int64(aT))*-1028477379+ad, int32(17)) * 668265263
L:
	aU = (int32(uint32(af)>>15) ^ af) * -2048144777
	aV = (int32(uint32(aU)>>13) ^ aU) * -1028477379
	H = int32(uint32(aV)>>16) ^ aV
	dx = *(*float64)(unsafe.Add(a, uint32(f)))
	d = t
	e = u
	F = bP
	b5 = dx
M:
	if F&255 != 7 {
		z = d
		A = e
		R = F
		goto e
	}
	T = base.I32_trunc_sat_f64_u(b5)
	if T == 0 {
		j = d
		k = e
		goto a
	}
	v = h + T
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(v)+6)))
	switch aW {
	case 0:
		goto N
	case 1:
		j = d
		k = e
		goto a
	default:
	}
	be = *(*int32)(unsafe.Add(a, _consts[120]))
	bf = aW * 24
	bg = be + bf
	bh = h + bg
	X = int32(*(*uint16)(unsafe.Add(a, uint32(bh)+6)))
	if 11 < uint32(X) {
		goto O
	}
	if X == 0 {
		j = d
		k = e
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	as = h + cs + 8
	at = 0
P:
	ct = *(*int32)(unsafe.Add(a, uint32(as)))
	if ct == H {
		goto Q
	}
	bi = at + 1
	if X != bi {
		as = as + 12
		at = bi
		goto P
	}
	j = d
	k = e
a:
	bq = h + T
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(bq)+5)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if br != T {
		d = j
		e = k
		F = bZ
		b5 = base.F64_convert_i32_s(br)
		goto M
	}
	z = j
	A = k
	R = bZ
e:
	if base.I32_wrap_i64(R) == 7 {
		aw = z
		ax = A
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = A
	c6 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c9
	Fn1038(m, b+536, b+256, b+240)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		q = o
		r = f
		s = g
		i = b
		goto b
	}
	x = o
	D = b
	goto d
h:
	if aN == 0 {
		goto c
	}
	goto k
w:
	aC = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(b4))
	goto x
y:
	aD = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(b3))
	goto z
A:
	bH = 1
	goto B
j:
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+aM)))
	aN = base.B2i32(cb == b9)
	goto h
i:
	if aJ != 1 {
		goto c
	}
	if aI&-129 != 67 {
		goto c
	}
	if base.F64_ne(aD, float64(0)) != 0 {
		goto c
	}
	aL = base.I32_trunc_sat_f64_u(aC)
	if aL == 0 {
		goto k
	}
	aM = aL
	goto j
C:
	bI = 1
	goto D
l:
	cz = 0
	bt = *(*int32)(unsafe.Add(a, _consts[35]))
	bu = bt + 1
	*(*int32)(unsafe.Add(a, _consts[35])) = bu
	cA = *(*int32)(unsafe.Add(a, _consts[36]))
	if bt < cA {
		by = bu
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = aw
	cB = 0
	bv = *(*int32)(unsafe.Add(a, _consts[35]))
	ay = *(*int32)(unsafe.Add(a, _consts[36]))
	if bv <= ay {
		bw = ay
		goto R
	}
	az = ay
S:
	if az != 0 {
		goto T
	}
	P = 8
U:
	if P < bv {
		az = P
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = P
	bw = P
R:
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[37]))
	bx = Fn906(m, cD, bw*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[37])) = bx
	if bx != 0 {
		goto V
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if ab&-129 == 67 {
		goto n
	}
	if ab < 6 {
		goto n
	}
	dy = *(*float64)(unsafe.Add(a, uint32(f)))
	bs = 0
	if base.B2i32(bP == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dy) == bs) == bs {
		aw = t
		ax = u
		goto l
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = u
	da = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = da
	db = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dd
	Fn1038(m, b+520, b+384, b+368)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		q = o
		r = f
		s = g
		i = b
		goto b
	}
	x = o
	D = b
	goto d
o:
	if bp != 0 {
		z = av
		A = w
		R = F
		goto e
	}
	j = av
	k = w
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = d
	if base.F64_lt(G, float64(0)) != 0 {
		goto W
	}
	bo = 2147483647
X:
	if base.F64_ne(G, G) != 0 {
		goto Y
	}
	au = bo
Z:
	bp = au
	av = au
	goto o
N:
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	I = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if aX&8 != 0 {
		goto aa
	}
	aY = ag * 20
	if aY < 1 {
		j = d
		k = e
		goto a
	}
	J = I
ab:
	ah = h + J
	cg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cg != H {
		goto ac
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if aZ == 31232 {
		w = e
		O = J
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = e
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(ah)+18)))
	bR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bR
	bS = 4674314200745508864
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bQ
	*(*float64)(unsafe.Add(a, uint32(b)+712)) = base.F64_convert_i32_s(aZ)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bS
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bQ
	ch = Fn2594(m, b+320, b+304)
	a = m.M
	if ch != 0 {
		w = e
		O = J
		goto f
	}
ac:
	a0 = J + 20
	if a0 < aY+I {
		J = a0
		goto ab
	}
	j = d
	k = e
	goto a
f:
	if O == 0 {
		j = d
		k = w
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(v)+12))
	G = base.F64_add(base.F64_div(base.F64_convert_i32_s(O-cr), float64(20)), float64(1))
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto p
	}
	bp = base.I32_trunc_sat_f64_s(G)
	av = d
	goto o
aa:
	if aX&32 == 0 {
		L = e
		goto ad
	}
	ai = h + I
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+19)))
	U = aj & 31
	a1 = int32(1) << (uint(aj) % 32)
	if a1 < 16 {
		al = e
		V = 0
		goto q
	}
	if 15 < uint32(U) {
		goto ae
	}
	y = base.F64_convert_i32_u(int32(5) << (uint(U) % 32))
af:
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto r
	}
	al = e
	V = base.I32_trunc_sat_f64_s(y)
q:
	am = int32(int64(ai) + int64(int32(20)<<(uint(aj)%32)))
	if V == 0 {
		goto ag
	}
	base.MemoryFill(m, am, int32(0), V)
ag:
	if ag < 1 {
		goto ah
	}
	W = 0
ai:
	ci = *(*int32)(unsafe.Add(a, uint32(ai+W*20)))
	a3 = ci
aj:
	K = a3 & int32(int64(int32(2)<<(uint(U)%32))+int64(int32(-1)))
	if a1 < 32769 {
		goto ak
	}
	a4 = 2
	a5 = am + int32(uint32(K)>>(uint(a4)%32))*20 + K<<(uint(a4)%32)&12
	cj = *(*int32)(unsafe.Add(a, uint32(a5)))
	if cj != 0 {
		goto s
	}
	a6 = W + 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	an = a6
al:
	if an != ag {
		W = an
		goto ai
	}
ah:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	cm = cl & 223
	*(*uint8)(unsafe.Add(a, uint32(v)+4)) = uint8(cm)
	L = al
ad:
	a9 = h + I
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+19)))
	ba = int32(int64(a9) + int64(int32(20)<<(uint(ao)%32)))
	bb = H
am:
	N = bb & int32(int64(int32(2)<<(uint(ao)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ao)%32) < 32769 {
		goto an
	}
	bc = 2
	cn = *(*int32)(unsafe.Add(a, uint32(ba+int32(uint32(N)>>(uint(bc)%32))*20+N<<(uint(bc)%32)&12)))
	ap = cn
ao:
	if ap == 0 {
		j = d
		k = L
		goto a
	}
	aq = I + -20 + ap*20
	ar = h + aq
	cp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cp != H {
		goto ap
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if bd == 31232 {
		w = L
		O = aq
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = L
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(ar)+18)))
	bU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bU
	bV = 4674314200745508864
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bT
	*(*float64)(unsafe.Add(a, uint32(b)+680)) = base.F64_convert_i32_s(bd)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bV
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bT
	cq = Fn2594(m, b+352, b+336)
	a = m.M
	if cq != 0 {
		w = L
		O = aq
		goto f
	}
ap:
	bb = N + 1
	goto am
r:
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = d
	if base.F64_lt(y, float64(0)) != 0 {
		goto aq
	}
	a2 = 2147483647
ar:
	if base.F64_ne(y, y) != 0 {
		goto as
	}
	ak = a2
at:
	al = ak
	V = ak
	goto q
ae:
	y = base.F64_convert_i32_s(int32(10) << (uint(U) % 32))
	goto af
aq:
	a2 = -2147483648
	goto ar
as:
	ak = 0
	goto at
au:
	a8 = W + 1
	*(*uint16)(unsafe.Add(a, uint32(a7))) = uint16(a8)
	an = a8
	goto al
s:
	a3 = K + 1
	goto aj
ak:
	a7 = am + K>>3*20 + K<<1&14
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	if ck == 0 {
		goto au
	}
	goto s
an:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(ba+N>>3*20+N<<1&14))))
	ap = co
	goto ao
t:
	cv = *(*int32)(unsafe.Add(a, uint32(h+bl+bf)+8))
	bm = h + cv + bk*12
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if bn == 31232 {
		z = d
		A = e
		R = F
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = e
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(bm+5))))
	bX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bX
	bY = 4674314200745508864
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bW
	*(*float64)(unsafe.Add(a, uint32(b)+744)) = base.F64_convert_i32_s(bn)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bY
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bW
	cw = Fn2594(m, b+288, b+272)
	a = m.M
	if cw == 0 {
		j = d
		k = e
		goto a
	}
	z = d
	A = e
	R = F
	goto e
Q:
	bk = at + 1
	bl = be
	goto t
O:
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = d
	bj = Fn1585(m, bg, X, H)
	a = m.M
	if bj == 0 {
		j = d
		k = e
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, _consts[120]))
	bk = bj
	bl = cu
	goto t
W:
	bo = -2147483648
	goto X
Y:
	au = 0
	goto Z
m:
	cF = *(*int32)(unsafe.Add(a, _consts[37]))
	bz = cF + by*164 + -164
	bA = b + 436
	if bA == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	p = o
	l = f
	n = g
	c = b
	B = aw
	C = ax
	bB = 0
	goto g
V:
	cE = *(*int32)(unsafe.Add(a, _consts[35]))
	by = cE
	goto m
T:
	P = az << 1
	goto U
av:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(c)+760)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+764)) = C
	ds = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = dv
	Fn1038(m, c+440, c+64, c+48)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		q = p
		r = l
		s = n
		i = c
		goto b
	}
	x = p
	D = c
	goto d
G:
	cN = 0
	cO = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = cO + -1
	*(*int32)(unsafe.Add(a, uint32(c)+760)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+764)) = C
	do = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = dp
	dq = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = dq
	dr = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = dr
	Fn1039(m, c+472, c+128, c+112)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		q = p
		r = l
		s = n
		i = c
		goto b
	}
	x = p
	D = c
	goto d
E:
	bD = int32(dw)
	m.G0 = i
	bE = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = i + 436
	bG = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if bG == 0 {
		goto u
	}
	if bF == 0 {
		goto u
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if cS == bF {
		goto aw
	}
	aB = 0
ax:
	if aB != 0 {
		cT = *(*int32)(unsafe.Add(a, uint32(i)+764))
		cU = *(*int32)(unsafe.Add(a, uint32(i)+760))
		o = q
		f = r
		g = s
		b = i
		aF = aB
		t = cU
		u = cT
		aG = bE
		goto v
	}
	Fn20(m, aA, bE)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	aB = bG
	goto ax
}
func Fn1315(m *base.Module) int32 {
	b := m.M
	var aL, a, e, aM, aN, d, aO, c, f, g, h, i, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, j int32
	var k, l, n, o, p, bh, q, r, s, t, bi, bj, u, v, w, x int64
	var bk, bl, y, z, A, B, bm, bn, C, D, E, F, bo, bp, G, H int64
	var I, J, bq, br, K, L, N, O, bs, bt, P, Q, R, S, bu, bv int64
	var T, U, V, W, bw, bx, X, Y, Z, aa, by, bz, ab, ac, ad, ae int64
	var bA, bB, af, ag, ah, ai, bC, bD, aj, ak, al, am, bE, bF, an, ao int64
	var ap, aq, bG, bH, ar, as, at, au, bI, bJ, av, aw, ax, ay, bK, bL int64
	var az, aA, aB, aC, bM, bN, aD, aE, bO, bP, bQ, bR, aF, aG, aH, aI int64
	var bS, bT, bU, bV, bW, bX, bY, bZ, aJ, aK, b0, b1, b2, b3 int64
	_ = bd
	aL = m.G0
	a = aL - 1680
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, _consts[128]))
	if e != 0 {
		j = e
		goto b
	}
	aM = *(*int32)(unsafe.Add(b, _consts[0]))
	aN = int32(*(*uint8)(unsafe.Add(b, _consts[129])))
	d = Fn2481(m, aN, 7)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	c = aM + d
	f = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	*(*uint8)(unsafe.Add(b, uint32(c)+5)) = uint8(f)
	g = d + 16
	h = 2147483647
	if uint32(g) < uint32(h) {
		goto c
	}
	i = h
d:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(b, _consts[128])) = d
	aP = 1
	*(*uint16)(unsafe.Add(b, uint32(c)+6)) = uint16(aP)
	*(*int32)(unsafe.Add(b, uint32(c))) = 3145728
	aQ = 2
	*(*uint8)(unsafe.Add(b, uint32(c)+4)) = uint8(aQ)
	k = 4678180083628769280
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = k
	l = 4676139390047617024
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = l
	n = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = n
	*(*float64)(unsafe.Add(b, uint32(a)+1664)) = base.F64_convert_i32_u(d)
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = o
	p = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = n
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bh
	Fn1312(m, a+1616, a+992, a+976, a+960, 10)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	q = 4676140489559244800
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = q
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = r
	s = 4678178984117141504
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = t
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bj
	Fn1312(m, a+1616, a+944, a+928, a+912, 10)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	u = 4676141589070872576
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = v
	w = 4678182282652024832
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = w
	x = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = x
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bl
	Fn1312(m, a+1616, a+896, a+880, a+864, 10)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	y = 4676143788094128128
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = z
	A = 4678187780210163712
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = B
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bn
	Fn1312(m, a+1616, a+848, a+832, a+816, 10)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	C = 4676145987117383680
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = D
	E = 4678183382163652608
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = E
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = F
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bp
	Fn1312(m, a+1616, a+800, a+784, a+768, 10)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	G = 4676148186140639232
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = H
	I = 4678185581186908160
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = I
	J = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = J
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = br
	Fn1312(m, a+1616, a+752, a+736, a+720, 10)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	K = 4676150385163894784
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = L
	N = 4678175685582258176
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = N
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = O
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bt
	Fn1312(m, a+1616, a+704, a+688, a+672, 10)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	P = 4676152584187150336
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = Q
	R = 4678174586070630400
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = R
	S = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = S
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bv
	Fn1312(m, a+1616, a+656, a+640, a+624, 10)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	T = 4676154783210405888
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = T
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = U
	V = 4678171287535747072
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = V
	W = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = W
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bx
	Fn1312(m, a+1616, a+608, a+592, a+576, 10)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	X = 4676156982233661440
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = X
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = Y
	Z = 4678173486559002624
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = Z
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aa
	by = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bz
	Fn1312(m, a+1616, a+560, a+544, a+528, 10)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ab = 4676159181256916992
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = ab
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = ac
	ad = 4678172387047374848
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = ad
	ae = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ae
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bB
	Fn1312(m, a+1616, a+512, a+496, a+480, 10)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	af = 4676161380280172544
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = af
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ag
	ah = 4678177884605513728
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = ah
	ai = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ai
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bD
	Fn1312(m, a+1616, a+464, a+448, a+432, 10)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	aj = 4676162479791800320
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = aj
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ak
	al = 4678184481675280384
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = al
	am = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = am
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bF
	Fn1312(m, a+1616, a+416, a+400, a+384, 10)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	an = 4676163579303428096
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = ao
	ap = 4678181183140397056
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ap
	aq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aq
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bH
	Fn1312(m, a+1616, a+368, a+352, a+336, 10)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ar = 4674792488303591424
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ar
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = as
	at = 4678176785093885952
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = at
	au = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = au
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bJ
	Fn1312(m, a+1616, a+320, a+304, a+288, 10)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	av = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = av
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aw
	ax = 4678186680698535936
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = ax
	ay = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ay
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bL
	Fn1312(m, a+1616, a+272, a+256, a+240, 10)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	az = 4657584031817269248
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = az
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aA
	aB = 4678188879721791488
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = aB
	aC = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aC
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bN
	Fn1312(m, a+1616, a+224, a+208, a+192, 10)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aD = 4678170188024119296
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = aD
	aE = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aE
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bP
	bQ = *(*int64)(unsafe.Add(b, _consts[130]))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bQ
	bR = *(*int64)(unsafe.Add(b, _consts[131]))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bR
	Fn1312(m, a+1616, a+176, a+160, a+144, 10)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aF = 4644055640749113344
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = aF
	aG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = aG
	aH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = aH
	aI = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aI
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bT
	Fn1312(m, a+1616, a+128, a+112, a+96, 8)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn1508(m, a+1040)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bV
	bW = *(*int64)(unsafe.Add(b, _consts[132]))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bW
	bX = *(*int64)(unsafe.Add(b, _consts[133]))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bZ
	Fn1312(m, a+1616, a+80, a+64, a+48, 2)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = 4625196817309499392
	bc = *(*int32)(unsafe.Add(b, _consts[134]))
	if bc != 0 {
		goto e
	}
	bd = Fn1314(m)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
e:
	aJ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = aJ
	aK = 4678142700233424896
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = aK
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = b3
	*(*int64)(unsafe.Add(b, uint32(a))) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aJ
	Fn1312(m, a+1616, a+32, a+16, a, 10)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(b, _consts[128]))
	j = bg
b:
	m.G0 = a + 1680
	return j
a:
	return 0
c:
	i = g
	goto d
}
func Fn1337(m *base.Module) int32 {
	b := m.M
	var aI, a, p, aJ, aK, c, aL, o, q, r, s, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, t int32
	var u, v, w, x, y, d, a8, z, A, B, C, a9, ba, D, E, F int64
	var G, e, bb, bc, H, I, J, K, f, bd, be, L, N, O, P, g int64
	var bf, bg, Q, R, S, T, h, bh, bi, U, V, W, X, i, bj, bk int64
	var Y, Z, aa, ab, j, bl, bm, ac, ad, ae, af, k, bn, bo, ag, ah int64
	var ai, aj, l, bp, bq, ak, al, am, an, n, br, bs, ao, ap, aq, ar int64
	var bt, bu, as, at, au, av, bv, bw, aw, ax, ay, az, bx, by, aA, aB int64
	var bz, bA, bB, bC, aC, aD, bD, bE, bF, bG, aE, aF, bH, bI, bJ, bK int64
	var aG, aH, bL, bM, bN, bO int64
	_ = a4
	aI = m.G0
	a = aI - 1744
	m.G0 = a
	p = *(*int32)(unsafe.Add(b, _consts[135]))
	if p != 0 {
		t = p
		goto b
	}
	aJ = *(*int32)(unsafe.Add(b, _consts[0]))
	aK = int32(*(*uint8)(unsafe.Add(b, _consts[136])))
	c = Fn2481(m, aK, 7)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	o = aJ + c
	*(*int32)(unsafe.Add(b, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(o))) = 281474978283520
	q = c + 16
	r = 2147483647
	if uint32(q) < uint32(r) {
		goto c
	}
	s = r
d:
	*(*int32)(unsafe.Add(b, uint32(o)+12)) = s
	*(*int32)(unsafe.Add(b, _consts[135])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+1728)) = base.F64_convert_i32_u(c)
	u = 4674738612233830400
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = u
	v = 4678881572047290368
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = v
	w = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = x
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = y
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = y
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = d
	Fn1519(m, a+1664, a+1008, a+992, a+976, a+960, 3)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	z = 4676096509094133760
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = A
	B = 4678879373024034816
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = B
	C = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = C
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ba
	Fn1312(m, a+1664, a+944, a+928, a+912, 10)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	D = 4674740811257085952
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = D
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = E
	F = 4678874974977523712
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = F
	G = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = G
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = e
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bc
	Fn1519(m, a+1664, a+896, a+880, a+864, a+848, 3)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	H = 4675286169024462848
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = H
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = I
	J = 4678876074489151488
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = J
	K = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = K
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = f
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = be
	Fn1519(m, a+1664, a+832, a+816, a+800, a+784, 3)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	L = 4675288368047718400
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = N
	O = 4678878273512407040
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = O
	P = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = P
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = g
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bg
	Fn1519(m, a+1664, a+768, a+752, a+736, a+720, 3)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Q = 4675290567070973952
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = R
	S = 4678880472535662592
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = S
	T = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = T
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = h
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bi
	Fn1519(m, a+1664, a+704, a+688, a+672, a+656, 3)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	U = 4675292766094229504
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = U
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = V
	W = 4678872775954268160
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = W
	X = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = X
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = i
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bk
	Fn1519(m, a+1664, a+640, a+624, a+608, a+592, 3)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Y = 4675294965117485056
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = Y
	Z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = Z
	aa = 4678885970093801472
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aa
	ab = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ab
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = j
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bm
	Fn1519(m, a+1664, a+576, a+560, a+544, a+528, 3)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ac = 4675299363163996160
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = ac
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = ad
	ae = 4678882671558918144
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = ae
	af = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = af
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = k
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bo
	Fn1519(m, a+1664, a+512, a+496, a+480, a+464, 3)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ag = 4675283970001207296
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = ag
	ah = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ah
	ai = 4678877174000779264
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = ai
	aj = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aj
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = l
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bq
	Fn1519(m, a+1664, a+448, a+432, a+416, a+400, 3)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ak = 4675297164140740608
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ak
	al = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = al
	am = 4678887069605429248
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = am
	an = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = an
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = n
	br = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bs
	Fn1519(m, a+1664, a+384, a+368, a+352, a+336, 3)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ao = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ao
	ap = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ap
	aq = 4678884870582173696
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aq
	ar = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ar
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bu
	Fn1312(m, a+1664, a+320, a+304, a+288, 10)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	as = 4674180060326920192
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = as
	at = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = at
	au = 4678873875465895936
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = au
	av = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = av
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bw
	Fn1312(m, a+1664, a+272, a+256, a+240, 10)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aw = 4676099807629017088
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = aw
	ax = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = ax
	ay = 4678883771070545920
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = ay
	az = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = az
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = by
	Fn1312(m, a+1664, a+224, a+208, a+192, 10)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	aA = 4678869477419384832
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = aA
	aB = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aB
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bA
	bB = *(*int64)(unsafe.Add(b, _consts[137]))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bB
	bC = *(*int64)(unsafe.Add(b, _consts[138]))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bC
	Fn1312(m, a+1664, a+176, a+160, a+144, 10)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aC = 4678870576931012608
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = aC
	aD = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aD
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bE
	bF = *(*int64)(unsafe.Add(b, _consts[139]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bF
	bG = *(*int64)(unsafe.Add(b, _consts[140]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bG
	Fn1312(m, a+1664, a+128, a+112, a+96, 10)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	aE = 4678871676442640384
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = aE
	aF = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aF
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bI
	bJ = *(*int64)(unsafe.Add(b, _consts[141]))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bJ
	bK = *(*int64)(unsafe.Add(b, _consts[142]))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bK
	Fn1312(m, a+1664, a+80, a+64, a+48, 10)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = 4625196817309499392
	a3 = *(*int32)(unsafe.Add(b, _consts[143]))
	if a3 != 0 {
		goto e
	}
	a4 = Fn1336(m)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
e:
	aG = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = aG
	aH = 4678156993884585984
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = aH
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bO
	*(*int64)(unsafe.Add(b, uint32(a))) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aG
	Fn1312(m, a+1664, a+32, a+16, a, 10)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(b, _consts[135]))
	t = a7
b:
	m.G0 = a + 1744
	return t
a:
	return 0
c:
	s = q
	goto d
}
func Fn1604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, am, an, ao, ap, r, s, aq, ar, t, u, as, at, v, au, av int64
	var w, x, aw, ax, ay, az, y, z, aA, aB, A, aC, aD, B, C, aE int64
	var aF, D, E, aG, aH, F, G, aI, aJ, aK, aL, H, I, aM, aN, J int64
	var aO, aP, K, L, aQ, aR, N, O, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, b, bb, bc, bd, P, Q, R, be, o, bf, bg, S, T, U, bh int32
	var p, bi, V, W, X, bj, Y, Z, aa, bk, bl, ab, ac, ad, bm, q int32
	var bn, bo, ae, bp, af, l, bq, br, bs int32
	var d, bt, e, ag, ah, f, ai, aj, g, h, i, ak, al, n, bu, j float64
	var bv, c float64
	k = 0
	ba = m.G0
	b = ba - 736
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = k
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ap
	Fn1091(m, b+688, b+496, b+480)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	d = float64(0)
	bt = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_eq(bt, d) != 0 {
		c = d
		goto b
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = r
	s = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = s
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = r
	Fn1139(m, b+720, b+464, b+448, 378559351)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = t
	u = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = u
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = u
	Fn1090(m, b+688, b+432, b+416)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto c
	}
	R = base.I32_trunc_sat_f64_s(e)
m:
	v = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(v+-1) {
		goto n
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+720))
	ah = float64(0)
	o = base.F64_gt(ag, ah) | base.F64_lt(ag, ah) ^ 1
d:
	if o == 0 {
		goto o
	}
	if R&1 != 0 {
		c = d
		goto b
	}
o:
	w = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = x
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	Fn1139(m, b+688, b+384, b+368, -2091850227)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = az
	y = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = z
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	Fn1090(m, b+688, b+352, b+336)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto e
	}
	U = base.I32_trunc_sat_f64_s(f)
p:
	A = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(A+-1) {
		goto q
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+720))
	aj = float64(0)
	p = base.F64_gt(ai, aj) | base.F64_lt(ai, aj) ^ 1
f:
	if p == 0 {
		goto r
	}
	if U&1 != 0 {
		c = d
		goto b
	}
r:
	B = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = C
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	Fn1090(m, b+688, b+304, b+288)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto g
	}
	X = base.I32_trunc_sat_f64_s(g)
s:
	D = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = E
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	Fn1090(m, b+592, b+272, b+256)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto h
	}
	aa = base.I32_trunc_sat_f64_s(h)
t:
	if aa|X != 0 {
		c = d
		goto b
	}
	F = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = G
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	Fn1139(m, b+688, b+240, b+224, 1217607948)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aL
	H = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = I
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	Fn1090(m, b+688, b+208, b+192)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto i
	}
	ad = base.I32_trunc_sat_f64_s(i)
u:
	J = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(J+-1) {
		goto v
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+720))
	al = float64(0)
	q = base.F64_gt(ak, al) | base.F64_lt(ak, al) ^ 1
j:
	if q == 0 {
		goto w
	}
	if ad&1 != 0 {
		c = d
		goto b
	}
w:
	K = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = L
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	Fn1090(m, b+688, b+160, b+144)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	n = float64(1)
	bu = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_eq(bu, float64(0)) != 0 {
		c = n
		goto b
	}
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = N
	O = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = O
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aT
	j = *(*float64)(unsafe.Add(a, uint32(l2)))
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	Fn1139(m, b+704, b+128, b+112, 344506837)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if ae == 72 {
		goto x
	}
	if ae != 0 {
		goto y
	}
	Fn2501(m, 42, 42488)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 736
	return
c:
	if base.F64_lt(e, float64(0)) != 0 {
		goto z
	}
	P = 2147483647
A:
	if base.F64_ne(e, e) != 0 {
		goto B
	}
	Q = P
C:
	R = Q
	goto m
z:
	P = -2147483648
	goto A
B:
	Q = 0
	goto C
n:
	if base.B2i32(v == 0) != 0 {
		o = 1
		goto d
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = av
	be = Fn2487(m, b+400)
	a = m.M
	o = base.B2i32(be == 0)
	goto d
e:
	if base.F64_lt(f, float64(0)) != 0 {
		goto D
	}
	S = 2147483647
E:
	if base.F64_ne(f, f) != 0 {
		goto F
	}
	T = S
G:
	U = T
	goto p
D:
	S = -2147483648
	goto E
F:
	T = 0
	goto G
q:
	if base.B2i32(A == 0) != 0 {
		p = 1
		goto f
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aD
	bh = Fn2487(m, b+320)
	a = m.M
	p = base.B2i32(bh == 0)
	goto f
g:
	if base.F64_lt(g, float64(0)) != 0 {
		goto H
	}
	V = 2147483647
I:
	if base.F64_ne(g, g) != 0 {
		goto J
	}
	W = V
K:
	X = W
	goto s
H:
	V = -2147483648
	goto I
J:
	W = 0
	goto K
h:
	if base.F64_lt(h, float64(0)) != 0 {
		goto L
	}
	Y = 2147483647
M:
	if base.F64_ne(h, h) != 0 {
		goto N
	}
	Z = Y
O:
	aa = Z
	goto t
L:
	Y = -2147483648
	goto M
N:
	Z = 0
	goto O
i:
	if base.F64_lt(i, float64(0)) != 0 {
		goto P
	}
	ab = 2147483647
Q:
	if base.F64_ne(i, i) != 0 {
		goto R
	}
	ac = ab
S:
	ad = ac
	goto u
P:
	ab = -2147483648
	goto Q
R:
	ac = 0
	goto S
v:
	if base.B2i32(J == 0) != 0 {
		q = 1
		goto j
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aP
	bm = Fn2487(m, b+176)
	a = m.M
	q = base.B2i32(bm == 0)
	goto j
y:
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b))) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	Fn1126(m, b+688, b+32, b+16, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	c = n
	goto b
x:
	bv = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_gt(j, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto k
	}
	l = base.I32_trunc_sat_f64_u(j)
T:
	if 2147483646 < uint32(l) {
		goto l
	}
	if base.F64_ne(j, base.F64_convert_i32_u(l)) != 0 {
		goto l
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aX
	Fn2578(m, base.I32_trunc_sat_f64_u(bv), l, b+48)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	c = n
	goto b
k:
	if base.F64_gt(j, float64(0)) != 0 {
		goto U
	}
	af = 0
V:
	l = af
	goto T
U:
	af = -1
	goto V
l:
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	Fn1126(m, b+688, b+96, b+80, b+64)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	c = n
	goto b
}
