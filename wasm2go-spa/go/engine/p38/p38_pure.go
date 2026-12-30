package p38

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p37"
	"math"
	"unsafe"
)

func Fn31(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, T, U, k, V, W, X, Y, Z, aa, ab, ac, l, ad, ae, e int64
	var af, ag, ah, ai, aj, n, ak, al, am, an, ao, ap, o, aq, ar, as int64
	var at, au, p, q, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, r, aK, aL, aM, s, aN, aO, aP, aQ, aR, aS, aT, t int64
	var u, v, w, aU, aV, aW, aX, aY, aZ, x, a0, a1, y, a2, a3, a4 int64
	var f, a5, a6, a7, a8, a9, ba, bb, g, h, bc, bd, z, be, bf, bg int64
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int64
	var br, a, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var bG, A, B, C, bH, bI, bJ, bK, bL, D, E, bM, bN, bO, F, bP int32
	var bQ, G, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, i, H, I, J, K, L, b4, d, N, j, O, b5 float64
	var P, Q, b6, R, b7, S, b8, b9, ca float64
	c = 0
	br = m.G0
	a = br - 608
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = c
	T = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = U
k:
	k = int64(*(*uint32)(unsafe.Add(b, uint32(a)+600)))
	if k != 7 {
		goto p
	}
	b0 = *(*float64)(unsafe.Add(b, uint32(a)+592))
	if base.I32_trunc_sat_f64_u(b0) == 0 {
		goto d
	}
p:
	V = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = W
	Fn2612(m, a+528, a+512, 87784, 1391192)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+536))
	if X != 1 {
		goto l
	}
	b1 = *(*float64)(unsafe.Add(b, uint32(a)+528))
	if base.F64_ne(b1, float64(13)) != 0 {
		goto l
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = Z
	Fn2612(m, a+576, a+496, 87936, 1391264)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(b, uint32(a)+584))
	if bu != 7 {
		goto q
	}
	b2 = *(*float64)(unsafe.Add(b, uint32(a)+576))
	if base.I32_trunc_sat_f64_u(b2) == 0 {
		goto b
	}
q:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ab
	Fn2612(m, a+528, a+480, 94056, 1391336)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ac
	l = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = 2
	b3 = *(*float64)(unsafe.Add(b, uint32(a)+576))
	i = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(l) == 7) & base.B2i32(base.I32_trunc_sat_f64_u(b3) == 0))
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = i
	H = float64(0)
	if base.F64_gt(i, H)|base.F64_lt(i, H) != 0 {
		goto r
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ae
	Fn32(m, a+560, a+464)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
r:
	e = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = e
	af = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = af
	if 1 < uint64(e+-1) {
		goto s
	}
	I = *(*float64)(unsafe.Add(b, uint32(a)+560))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) != 1 {
		goto g
	}
m:
	n = *(*int64)(unsafe.Add(b, uint32(a)+552))
	if 1 < uint64(n+-1) {
		goto t
	}
	K = *(*float64)(unsafe.Add(b, uint32(a)+544))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto n
	}
b:
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	P = *(*float64)(unsafe.Add(b, uint32(l2)))
	Q = *(*float64)(unsafe.Add(b, uint32(a)+592))
	w = *(*int64)(unsafe.Add(b, uint32(a)+600))
	if w != 1 {
		goto u
	}
	if v != 1 {
		goto e
	}
	if base.F64_eq(Q, P) != 0 {
		goto d
	}
e:
	aY = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aZ
	Fn2612(m, a+528, a+176, 87808, 1392416)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(b, uint32(a)+536))
	if bO != 7 {
		goto f
	}
	b6 = *(*float64)(unsafe.Add(b, uint32(a)+528))
	if base.I32_trunc_sat_f64_u(b6) != 0 {
		goto f
	}
	R = *(*float64)(unsafe.Add(b, uint32(l2)))
	x = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	F = base.I32_wrap_i64(x)
v:
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = a1
	Fn2612(m, a+528, a+160, 4488, 1392488)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = y
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = a2
	if base.I32_wrap_i64(y) != 7 {
		goto w
	}
	b7 = *(*float64)(unsafe.Add(b, uint32(a)+576))
	if base.I32_trunc_sat_f64_u(b7) == 0 {
		goto h
	}
w:
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = a4
	Fn2612(m, a+528, a+144, 4488, 1392560)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = f
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = a5
	S = *(*float64)(unsafe.Add(b, uint32(a)+560))
	if f != 1 {
		goto x
	}
	if x != 1 {
		goto c
	}
	if base.F64_ne(S, R) != 0 {
		goto c
	}
h:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
i:
	m.G0 = a + 608
	return
d:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto i
o:
	Fn2501(m, 42, 67560)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
l:
	ao = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ap
	Fn2612(m, a+528, a+400, 87784, 1391840)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = o
	aq = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aq
	if o != 1 {
		goto j
	}
	b4 = *(*float64)(unsafe.Add(b, uint32(a)+576))
	if base.F64_ne(b4, float64(19)) != 0 {
		goto j
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = as
	Fn2612(m, a+560, a+384, 87976, 1391912)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = au
	Fn2612(m, a+528, a+368, 109632, 1391984)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = p
	bD = Fn2593(m, a+352, 109648, 11)
	b = m.M
	if bD != 0 {
		goto j
	}
	if k != 9 {
		goto y
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aw
	Fn1099(m, a+528, a+320)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ay
z:
	aD = *(*int64)(unsafe.Add(b, uint32(a)+568))
	if aD == 1 {
		A = a + 560
		goto A
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aF
	Fn1001(m, a+528, a+304)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	A = a + 528
A:
	d = *(*float64)(unsafe.Add(b, uint32(A)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
C:
	if C&128 == 0 {
		goto b
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aH
	goto i
g:
	ai = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aj
	Fn253(m, a+544, a+432)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto m
s:
	if e == 0 {
		goto g
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ah
	bx = Fn2487(m, a+448)
	b = m.M
	if bx != 0 {
		goto m
	}
	goto g
n:
	am = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(l0))) = an
	goto i
t:
	if n == 0 {
		goto b
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = al
	bz = Fn2487(m, a+416)
	b = m.M
	if bz == 0 {
		goto b
	}
	goto n
j:
	aI = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aJ
	Fn2612(m, a+528, a+288, 87840, 1392128)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = r
	aK = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aK
	if base.I32_wrap_i64(r) != 7 {
		goto D
	}
	b5 = *(*float64)(unsafe.Add(b, uint32(a)+560))
	if base.I32_trunc_sat_f64_u(b5) == 0 {
		goto b
	}
D:
	aL = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aM
	Fn2612(m, a+528, a+272, 87840, 1392200)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = s
	aN = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aN
	if base.I32_wrap_i64(s) == 0 {
		goto E
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aR
	Fn1531(m, a+528, a+256, 4488, a+240, 1392272, 1)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aT
	Fn2612(m, a+528, a+224, 87840, 1392344)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = t
	goto k
y:
	az = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aA
	Fn2612(m, a+528, a+336, 32800, 1392056)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aC
	goto z
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		B = 0
		goto F
	}
	N = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), N)), d)
	if base.F64_lt(j, float64(0)) != 0 {
		goto G
	}
	O = j
H:
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(O))
F:
	C = B
	goto C
G:
	O = base.F64_add(j, N)
	goto H
E:
	Fn2501(m, 42, 67560)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	D = base.I32_wrap_i64(v)
	E = base.I32_wrap_i64(w)
	if E&-129 != 67 {
		goto I
	}
	if D&-129 == 67 {
		goto J
	}
I:
	if E != D {
		goto e
	}
	if base.I32_trunc_sat_f64_u(Q) != base.I32_trunc_sat_f64_u(P) {
		goto e
	}
	goto d
J:
	aU = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aX
	bM = Fn2594(m, a+208, a+192)
	b = m.M
	if bM != 0 {
		goto d
	}
	goto e
f:
	bc = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bd
	Fn2612(m, a+528, a+64, 87808, 1392704)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = z
	b9 = *(*float64)(unsafe.Add(b, uint32(a)+528))
	*(*float64)(unsafe.Add(b, uint32(a)+576)) = b9
	be = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bf
	Fn2612(m, a+528, a+48, 4488, 1392776)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bh
	if base.I32_wrap_i64(z) == 0 {
		goto o
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bl
	Fn1531(m, a+528, a+32, 4488, a+16, 1392848, 1)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a))) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bp
	Fn2612(m, a+528, a, 87808, 1392920)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bq
	ca = *(*float64)(unsafe.Add(b, uint32(a)+528))
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = ca
	goto k
c:
	ba = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bb
	Fn2612(m, a+528, a+96, 4488, 1392632)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = g
	h = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = g
	Fn2612(m, a+528, a+80, 87808, 1392416)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(b, uint32(a)+536))
	if bU != 7 {
		goto f
	}
	b8 = *(*float64)(unsafe.Add(b, uint32(a)+528))
	if base.I32_trunc_sat_f64_u(b8) == 0 {
		goto v
	}
	goto f
x:
	G = base.I32_wrap_i64(f)
	if G&-129 != 67 {
		goto K
	}
	if F&-129 == 67 {
		goto L
	}
K:
	if G != F {
		goto c
	}
	if base.I32_trunc_sat_f64_u(S) == base.I32_trunc_sat_f64_u(R) {
		goto h
	}
	goto c
L:
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = a9
	bR = Fn2594(m, a+128, a+112)
	b = m.M
	if bR == 0 {
		goto c
	}
	goto h
	goto o
}
func Fn67(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var D, E, g, F, G, H, aS, c, aT, aU, aV, aW, aX, aY, I, aZ int64
	var a0, J, K, h, L, N, O, a1, P, Q, d, a2, a3, a4, a5, R int64
	var a6, a7, S, T, i, U, V, W, a8, X, Y, e, a9, ba, bb, bc int64
	var Z, bd, be, aa, ab, j, ac, ad, ae, bf, af, ag, f, bg, bh, bi int64
	var bj int64
	var bk, b, bl, bm, y, bn, bo, bp, bq, ah, ai, aj, z, q, br, bs int32
	var bt, k, r, ak, bu, bv, bw, bx, by, bz, bA, al, am, an, A, s int32
	var bB, bC, bD, l, t, ao, bE, bF, bG, bH, bI, bJ, bK, ap, aq, ar int32
	var B, u, bL, bM, bN, n, v, as, bO, bP, bQ, bR, bS, bT, bU, at int32
	var au, av, C, w, bV, bW, bX, o, x, aw, bY, bZ, b0, b1 int32
	var b2, ax, ay, az, aA, aB, aC float64
	p = 0
	bk = m.G0
	b = bk - 1456
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = p
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = p
	aF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aG
	Fn2612(m, b+1424, b+800, 72672, 1200608)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if aH != 1 {
		goto f
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	if base.F64_eq(b2, float64(9)) != 0 {
		y = b + 1408
		goto g
	}
f:
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aJ
	Fn2612(m, b+1440, b+784, 94816, 1200680)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	y = b + 1440
g:
	aK = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aN
	bn = Fn2593(m, b+768, 88256, 4)
	a = m.M
	if bn != 0 {
		goto h
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aP
	bo = Fn2593(m, b+560, 88264, 4)
	a = m.M
	if bo != 0 {
		goto i
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aR
	bp = Fn2593(m, b+352, 88272, 4)
	a = m.M
	if bp != 0 {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = 72
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[2]))))
	z = ai * 12
	q = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3])))
	br = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
	if uint32(br) <= uint32(q) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3]))) = q + aj
	bs = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bs+int32(uint32(q)>>4)))) = uint8(ah)
	k = q
l:
	r = bq + k
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = k + 16
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	D = 4646641692097642496
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = D
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	Fn2574(m, k, ak, b+144)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = g
	F = 4646641692097642496
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(k)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	aS = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	Fn776(m, b+1392, b+128, b+112, b+96, b+80)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	Fn984(m, b+864, b+64, b+48, b+32, b+16)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b))) = aW
	Fn2499(m, b)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bj
	m.G0 = b + 1456
	return
j:
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bc
	Fn2612(m, b+1392, b+336, 88272, 1380680)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if 1 < uint64(Z+-1) {
		goto m
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) == 1 {
		goto b
	}
d:
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	at = 72
	au = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[2]))))
	C = au * 12
	w = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3])))
	bV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	if uint32(bV) <= uint32(w) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3]))) = w + av
	bW = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bW+int32(uint32(w)>>4)))) = uint8(at)
	o = w
o:
	x = bU + o
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = o + 16
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = aw
	aa = 4646694468655775744
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aa
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aa
	Fn2574(m, o, aw, b+304)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = j
	ac = 4646694468655775744
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ac
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(o)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bf
	Fn776(m, b+1440, b+288, b+272, b+256, b+240)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ag
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	Fn984(m, b+1008, b+224, b+208, b+192, b+176)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bh
	Fn2499(m, b+160)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a5
	Fn2612(m, b+1392, b+544, 88264, 1380608)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if 1 < uint64(R+-1) {
		goto p
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) == 1 {
		goto b
	}
e:
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = 72
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[2]))))
	B = aq * 12
	u = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3])))
	bL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4])))
	if uint32(bL) <= uint32(u) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3]))) = u + ar
	bM = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bM+int32(uint32(u)>>4)))) = uint8(ap)
	n = u
r:
	v = bK + n
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = n + 16
	as = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	S = 4646676876469731328
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = S
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = S
	Fn2574(m, n, as, b+512)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = i
	U = 4646676876469731328
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = U
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(n)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = W
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a8
	Fn776(m, b+1440, b+496, b+480, b+464, b+448)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = Y
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	Fn984(m, b+1152, b+432, b+416, b+400, b+384)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ba
	Fn2499(m, b+368)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aY
	Fn2612(m, b+1392, b+752, 97168, 1380536)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if 1 < uint64(I+-1) {
		goto s
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) != 1 {
		goto c
	}
	goto b
k:
	bt = Fn2503(m, aj, ah)
	a = m.M
	k = bt
	goto l
c:
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	al = 72
	am = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[2]))))
	A = am * 12
	s = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3])))
	bB = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	if uint32(bB) <= uint32(s) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3]))) = s + an
	bC = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bC+int32(uint32(s)>>4)))) = uint8(al)
	l = s
u:
	t = bA + l
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l + 16
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	J = 4646659284283686912
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = J
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = J
	Fn2574(m, l, ao, b+720)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = h
	L = 4646659284283686912
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = L
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(l)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = O
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a1
	Fn776(m, b+1440, b+704, b+688, b+672, b+656)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = Q
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	Fn984(m, b+1296, b+640, b+624, b+608, b+592)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a3
	Fn2499(m, b+576)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if I == 0 {
		goto c
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a0
	bz = Fn2487(m, b+736)
	a = m.M
	if bz != 0 {
		goto b
	}
	goto c
t:
	bD = Fn2503(m, an, al)
	a = m.M
	l = bD
	goto u
p:
	if R == 0 {
		goto e
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a7
	bJ = Fn2487(m, b+528)
	a = m.M
	if bJ != 0 {
		goto b
	}
	goto e
q:
	bN = Fn2503(m, ar, ap)
	a = m.M
	n = bN
	goto r
m:
	if Z == 0 {
		goto d
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = be
	bT = Fn2487(m, b+320)
	a = m.M
	if bT != 0 {
		goto b
	}
	goto d
n:
	bX = Fn2503(m, av, at)
	a = m.M
	o = bX
	goto o
}
func Fn251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, ax, b, F, G, w, H, I, ay, h, k, az, r, o, J, aA int32
	var aB, aC, aD, K, L, aE, aF, N, x, y, p, O, aG, aH, P, aI int32
	var Q, aJ, R, S, c, g, e, z, A, l, aK, aL, d, T, B, aM int32
	var aN, aO, U, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, V, W, C, X, Y, ba, D, bb int32
	var bc, bd, be, bf int32
	var Z, bg, i, E, aa, bh, f, bi, bj, ab, ac, ad, bk, bl, bm, bn float64
	var bo float64
	var n, ae, bp, af, bq, br, bs, bt, ag, ah, ai, bu, bv, aj, bw, bx int64
	var ak, j, al, am, by, bz, bA, bB, bC, an, bD, bE, bF, bG, bH, bI int64
	var ao, ap, bJ, bK, bL, bM, bN, bO, aq, ar, bP, bQ, as, at, s, au int64
	var bR, bS, bT, bU, bV, bW, t, bX, bY, bZ, u, b0, b1, v, av, b2 int64
	var b3, b4, b5, b6, b7, aw int64
	_, _, _, _, _ = aD, aF, aG, a1, a3
	q = 0
	ax = m.G0
	b = ax - 800
	m.G0 = b
	F = -1
	G = q
	w = q
	H = q
	Z = float64(0)
	I = q
l:
	if F == 1 {
		c = G
		g = w
		e = H
		f = Z
		z = I
		goto g
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = n
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	h = ay + l1
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	bg = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+744)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = w
	k = b + 752
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = h
	i = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+792)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ae
	bp = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bp
	Fn2612(m, b+728, b+416, 107240, 1349216)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+712)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 37
	E = *(*float64)(unsafe.Add(a, uint32(h)+120))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = base.I64_extend_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+760)) = E
	o = b + 720
	aa = *(*float64)(unsafe.Add(a, uint32(b)+728))
	af = *(*int64)(unsafe.Add(a, uint32(b)+736))
	if af != 1 {
		goto m
	}
	if r != 1 {
		goto b
	}
	if base.F64_eq(aa, E) != 0 {
		goto e
	}
b:
	aD = 0
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	L = K + 1
	*(*int32)(unsafe.Add(a, _consts[6])) = L
	aE = *(*int32)(unsafe.Add(a, _consts[7]))
	if K < aE {
		Q = L
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+792)) = i
	aF = 0
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	if N <= x {
		O = x
		goto n
	}
	y = x
o:
	if y != 0 {
		goto p
	}
	p = 8
q:
	if p < N {
		y = p
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = p
	O = p
n:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[8]))
	P = Fn906(m, aH, O*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[8])) = P
	if P != 0 {
		goto r
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bf == 0 {
		goto t
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b7
u:
	m.G0 = b + 800
	return
a:
	a9 = int32(m.ExcTag)
	b5 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if a9 == 0 {
		goto v
	}
	m.ExcPending = 1
w:
	return
g:
	if z != 0 {
		goto x
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = base.I32_wrap_i64(aj)
	if A != 33 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+792)) = f
	bw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bx
	l = b + 616
	aK = 0
	aL = m.G0
	d = aL - 48
	m.G0 = d
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	bi = *(*float64)(unsafe.Add(a, uint32(b+336)))
	B = T + base.I32_trunc_sat_f64_u(bi)
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if aM == aK {
		goto z
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if aN != 0 {
		goto A
	}
z:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ak
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ak
c:
	am = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = am
	by = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = by
	U = base.I32_wrap_i64(am)
	if U == 33 {
		goto B
	}
	if U != 6 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665034322607079424
j:
	m.G0 = d + 48
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+792)) = f
	bB = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bC
	aP = Fn2593(m, b+320, 7576, 6)
	a = m.M
	ab = base.F64_convert_i32_s(aP)
D:
	an = aj & 4294967295
	ac = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_eq(ab, float64(0)) != 0 {
		goto d
	}
	if an != 7 {
		goto E
	}
	if base.I32_trunc_sat_f64_u(ac) == 0 {
		goto d
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+792)) = f
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bE
	Fn2612(m, b+744, b+304, 320, 1349360)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+792)) = f
	bF = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bG
	aR = Fn2593(m, b+288, 108232, 17)
	a = m.M
	if aR == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+792)) = f
	bH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bI
	Fn2612(m, b+600, b+272, 344, 1349432)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+792)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ap
	aT = Fn2593(m, b+256, 108256, 72)
	a = m.M
	if aT != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+792)) = f
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bK
	Fn2612(m, b+712, b+240, 344, 1349504)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+792)) = f
	bL = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bM
	aV = Fn2593(m, b+224, 108336, 77)
	a = m.M
	if aV != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+792)) = f
	bN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bO
	Fn2612(m, b+584, b+208, 344, 1349576)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+792)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
	aX = Fn2593(m, b+192, 108424, 55)
	a = m.M
	if aX != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+792)) = f
	bP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bQ
	Fn2612(m, b+568, b+176, 344, 1349648)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+792)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	aZ = Fn2593(m, b+160, 108488, 47)
	a = m.M
	if aZ == 0 {
		goto d
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	ad = float64(0)
F:
	if base.I32_trunc_sat_f64_u(ad) == 0 {
		goto G
	}
H:
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+744)) = f
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = c
	au = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = au
	bk = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+792)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	bR = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	bS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bT
	Fn1682(m, b+536, b+144, b+128, b+112)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
G:
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = a2 + -1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = c
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bW
	bl = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+744)) = bl
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+792)) = f
	bX = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	Fn1693(m, b+504, b+96, b+80)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = 37
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = c
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(g))) = bZ
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = f
	bm = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+712)) = bm
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+792)) = f
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	Fn1693(m, b+472, b+64, b+48)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = c
	av = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = av
	bn = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+696)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+792)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	Fn1693(m, b+440, b+32, b+16)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if z == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+792)) = f
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b))) = b4
	Fn2499(m, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto i
e:
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+696)) = i
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ag
	bh = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+680)) = bh
	if ag != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+792)) = i
	Fn2501(m, 42, 67560)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto i
m:
	J = base.I32_wrap_i64(af)
	if J&-129 != 67 {
		goto K
	}
	if r&127 == 67 {
		goto L
	}
K:
	if J != r {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aa) == base.I32_trunc_sat_f64_u(E) {
		goto e
	}
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+792)) = i
	bq = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bt
	aA = Fn2594(m, b+400, b+384)
	a = m.M
	if aA == 0 {
		goto b
	}
	goto e
J:
	ah = 7
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ah
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+792)) = i
	bu = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ah
	Fn1531(m, b+648, b+368, 107240, b+352, 1349288, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
h:
	aJ = *(*int32)(unsafe.Add(a, _consts[8]))
	R = aJ + Q*164 + -164
	S = b + 436
	if S == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	c = h
	g = o
	e = k
	f = i
	z = 0
	goto g
r:
	aI = *(*int32)(unsafe.Add(a, _consts[6]))
	Q = aI
	goto h
p:
	p = y << 1
	goto q
M:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = a4 + -1
	bU = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bU
	bV = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bV
	goto I
y:
	ab = base.F64_convert_i32_u(base.B2i32(2 < uint32(A&-5)) & base.B2i32(A&-129 != 67))
	goto D
A:
	aO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	j = *(*int64)(unsafe.Add(a, uint32(T+aO)))
	if j == 0 {
		al = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = al
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = al
		goto c
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = j
		goto c
	}
	if j&4398046511104 != 0 {
		Fn2482(m, d+32, j)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto c
C:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665051914793123840
	goto j
B:
	bz = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bA
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	bj = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bj))
	goto j
d:
	if an != 7 {
		goto H
	}
	ad = ac
	goto F
v:
	V = int32(b5)
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(V+4)))
	C = *(*int32)(unsafe.Add(a, uint32(V)))
	X = b + 436
	Y = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if Y == 0 {
		goto k
	}
	if X == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if ba == X {
		goto N
	}
	D = 0
O:
	if D != 0 {
		bo = *(*float64)(unsafe.Add(a, uint32(b)+792))
		bb = *(*int32)(unsafe.Add(a, uint32(b)+788))
		bc = *(*int32)(unsafe.Add(a, uint32(b)+784))
		bd = *(*int32)(unsafe.Add(a, uint32(b)+780))
		F = D
		G = bb
		w = bd
		H = bc
		Z = bo
		I = W
		goto l
	}
	Fn20(m, C, W)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	D = Y
	goto O
t:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto u
}
func Fn315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var e, ap, aq, v, ar, as, at, au, w, x, y, av, aw, z, A, B int64
	var C, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, D, E, F int64
	var G, H, I, aJ, aK, aL, aM, aN, aO, J, K, aP, aQ, L, aR, aS int64
	var N, aT, aU, O, P, aV, aW, aX, aY, aZ, a0, Q, R, a1, a2, f int64
	var S, T, U, a3, V, W, c, a4, a5, X, Y, g, Z, aa, ab, a6 int64
	var d, a7, a8, a9, ba int64
	var bb, a, bc, p, ac, j, ad, bd, be, bf, bg, bh, bi, bj, bk, q int32
	var bl, bm, r, bn, bo, ae, af, ag, s, k, bp, bq, br, h, l, ah int32
	var bs, bt, bu, bv, bw, ai, aj, ak, t, n, bx, by, bz, i, o, al int32
	var bA, bB, bC, bD int32
	var u, am, an, ao, bE, bF float64
	e = 0
	bb = m.G0
	a = bb - 1200
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = e
	ap = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aq
	Fn2612(m, a+1168, a+688, 68240, 1129400)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1152)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = 37
	p = *(*int32)(unsafe.Add(b, _consts[0]))
	ac = p + l1
	u = *(*float64)(unsafe.Add(b, uint32(ac)+2504))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(ac)+2512)))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = base.I64_extend_i32_u(j)
	*(*float64)(unsafe.Add(b, uint32(a)+1184)) = u
	am = *(*float64)(unsafe.Add(b, uint32(a)+1168))
	v = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	if v != 1 {
		goto h
	}
	if j != 1 {
		goto b
	}
	if base.F64_eq(am, u) != 0 {
		goto c
	}
b:
	w = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = w
	x = 4678319721605496832
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = w
	Fn1507(m, a+928, a+480)
	b = m.M
	y = *(*int64)(unsafe.Add(b, uint32(a)+936))
	if 1 < uint64(y+-1) {
		goto i
	}
	an = *(*float64)(unsafe.Add(b, uint32(a)+928))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) == 1 {
		goto f
	}
g:
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aE
	Fn1693(m, a+1152, a+384, a+368)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
j:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aG
	bi = Fn2593(m, a+352, 68672, 15)
	b = m.M
	if bi == 0 {
		goto k
	}
	aH = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aI
	Fn1486(m, a+1184, a+336)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = E
	F = 4679458815651872768
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = F
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = D
	Fn1069(m, a+1136, a+320, a+304)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(a)+1144))
	if q < 6 {
		goto d
	}
	bE = *(*float64)(unsafe.Add(b, uint32(a)+1136))
	if base.B2i32(q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bE) == 0) != 0 {
		goto d
	}
	if q|128 == 195 {
		goto d
	}
	H = 4674111890605998080
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = H
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = I
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = I
	Fn1127(m, a+1184, a+288, a+272)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = aM
l:
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = J
	K = 4679457166384431104
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = J
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aQ
	Fn1168(m, a+1104, a+256, a+240)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(a)+1112))
	if r < 6 {
		goto e
	}
	bF = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	if base.B2i32(r == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bF) == 0) != 0 {
		goto e
	}
	if r|128 == 195 {
		goto e
	}
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = L
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aS
	N = 4674111890605998080
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = L
	Fn1127(m, a+1088, a+224, a+208)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
m:
	O = 4679459365407686656
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = O
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = P
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = P
	Fn1168(m, a+1184, a+192, a+176)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aY
n:
	ae = 72
	af = int32(*(*uint8)(unsafe.Add(b, _consts[1])))
	ag = int32(*(*uint16)(unsafe.Add(b, uint32(af<<1)+uint32(_consts[2]))))
	s = af * 12
	k = *(*int32)(unsafe.Add(b, uint32(s)+uint32(_consts[3])))
	bp = *(*int32)(unsafe.Add(b, uint32(s)+uint32(_consts[4])))
	if uint32(bp) <= uint32(k) {
		goto o
	}
	*(*int32)(unsafe.Add(b, uint32(s)+uint32(_consts[3]))) = k + ag
	bq = *(*int32)(unsafe.Add(b, _consts[5]))
	*(*uint8)(unsafe.Add(b, uint32(bq+int32(uint32(k)>>4)))) = uint8(ae)
	h = k
p:
	l = p + h
	*(*int64)(unsafe.Add(b, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(l)+4)) = h + 16
	ah = 0
	*(*int32)(unsafe.Add(b, uint32(l))) = ah
	Q = 4629418941960159232
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = Q
	R = 1
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = Q
	Fn2574(m, h, ah, a+160)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = a2
	Fn2575(m, h, 1, a+144)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l))) = 2
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = f
	S = 4629418941960159232
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = S
	T = 1
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = T
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = base.F64_convert_i32_u(h)
	U = 72
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = U
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a3
	Fn776(m, a+1184, a+128, a+112, a+96, a+80)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = W
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	Fn984(m, a+752, a+64, a+48, a+32, a+16)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a))) = a5
	Fn2499(m, a)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	ai = 72
	aj = int32(*(*uint8)(unsafe.Add(b, _consts[1])))
	ak = int32(*(*uint16)(unsafe.Add(b, uint32(aj<<1)+uint32(_consts[2]))))
	t = aj * 12
	n = *(*int32)(unsafe.Add(b, uint32(t)+uint32(_consts[3])))
	bx = *(*int32)(unsafe.Add(b, uint32(t)+uint32(_consts[4])))
	if uint32(bx) <= uint32(n) {
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(t)+uint32(_consts[3]))) = n + ak
	by = *(*int32)(unsafe.Add(b, _consts[5]))
	*(*uint8)(unsafe.Add(b, uint32(by+int32(uint32(n)>>4)))) = uint8(ai)
	i = n
r:
	o = p + i
	*(*int64)(unsafe.Add(b, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(o)+4)) = i + 16
	al = 0
	*(*int32)(unsafe.Add(b, uint32(o))) = al
	X = 4647829164655640576
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = X
	Y = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = X
	Fn2574(m, i, al, a+640)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(o))) = 1
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = g
	Z = 4647829164655640576
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = g
	aa = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = aa
	*(*float64)(unsafe.Add(b, uint32(a)+1008)) = base.F64_convert_i32_u(i)
	ab = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ab
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = a6
	Fn776(m, a+1136, a+624, a+608, a+592, a+576)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = d
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = a8
	Fn984(m, a+992, a+560, a+544, a+528, a+512)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ba
	Fn2499(m, a+496)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ad = base.I32_wrap_i64(v)
	if ad&-129 != 67 {
		goto s
	}
	if j&127 == 67 {
		goto t
	}
s:
	if ad != j {
		goto b
	}
	if base.I32_trunc_sat_f64_u(am) != base.I32_trunc_sat_f64_u(u) {
		goto b
	}
	goto c
t:
	ar = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = au
	bd = Fn2594(m, a+672, a+656)
	b = m.M
	if bd != 0 {
		goto c
	}
	goto b
f:
	z = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = z
	Fn2612(m, a+1120, a+448, 67040, 1129472)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = C
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aA
	Fn1682(m, a+1152, a+432, a+416, a+400)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto j
i:
	if y == 0 {
		goto g
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aw
	be = Fn2487(m, a+464)
	b = m.M
	if be == 0 {
		goto g
	}
	goto f
k:
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = a0
	goto n
d:
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = aO
	goto l
e:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = aU
	goto m
o:
	br = Fn2503(m, ag, ae)
	b = m.M
	h = br
	goto p
q:
	bz = Fn2503(m, ak, ai)
	b = m.M
	i = bz
	goto r
}
func Fn410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bt, b, bu, bv, bw, bx, by, V, W, u, bz, X, Y, Z, bA, bB int32
	var aa, ab, ac, bC, bD, bE, ad, ae, af, bF, bG, ag, ah, bH, ai, aj int32
	var ak, bI, al, bJ, bK, am, an, bL, ao, ap, aq, v, bM, ar, as, bN int32
	var bO, at, au, bP, av, aw, bQ, ax, ay, bR, az, aA, bS, aB, aC, aD int32
	var bT, aE, aF, aG, aH, aI, w int32
	var bU, bV, q, aJ, bW, bX, aK, bY, bZ, x, b0, b1, b2, b3, b4, b5 int64
	var b6, b7, b8, b9, ca, cb, cc, y, cd, ce, cf, cg, ch, ci, cj, ck int64
	var cl, cm, aL, cn, z, co, cp, cq, cr, cs, ct, cu, cv, aM, cw, aN int64
	var aO, aP, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int64
	var cL, cM, cN, cO, cP, A int64
	var r, aQ, aR, B, cQ, cR, c, aS, C, aT, k, aU, D, aV, cS, d float64
	var aW, E, aX, F, aY, l, aZ, G, a0, cT, e, a1, H, a2, n, a3 float64
	var I, a4, J, a5, cU, f, a6, K, a7, o, a8, L, a9, cV, ba, bb float64
	var bc, cW, g, bd, N, be, cX, h, bf, O, bg, cY, cZ, i, bh, P float64
	var bi, bj, s, bk, Q, bl, c0, c1, j, bm, R, bn, bo, t, bp, S float64
	var bq, p, br, T, bs, c2, U float64
	bt = m.G0
	b = bt - 544
	m.G0 = b
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bV
	Fn2612(m, b+528, b+416, 87720, 1142864)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = q
	r = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = r
	aJ = 1
	aQ = float64(0)
	if q != aJ {
		goto j
	}
	if base.F64_eq(r, float64(0)) != 0 {
		A = aJ
		U = aQ
		goto g
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bX
	Fn2612(m, b+528, b+400, 90568, 1142936)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aK
	aR = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aR
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bZ
	Fn2612(m, b+528, b+384, 90592, 1143008)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	B = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = B
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b1
	Fn2612(m, b+528, b+368, 90696, 1143080)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+528))
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = b2
	*(*float64)(unsafe.Add(a, uint32(l2))) = cQ
	if q == 1 {
		c = r
		goto k
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b4
	Fn1001(m, b+528, b+352)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cR = *(*float64)(unsafe.Add(a, uint32(b)+528))
	c = cR
k:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto l
	}
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
m:
	u = W & 134217727
	if u == 0 {
		goto n
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b6
	Fn1001(m, b+528, b+336)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	Y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
p:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	Z = u & (Y ^ -1)
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(Z)
	if Z == 0 {
		goto q
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b8
	Fn409(m, b+496, b+320)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
b:
	aM = 1
	cw = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if cw != aM {
		goto r
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_eq(cV, float64(0)) != 0 {
		A = aM
		U = aQ
		goto g
	}
r:
	ba = *(*float64)(unsafe.Add(a, uint32(l3)))
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aN != 1 {
		goto s
	}
	if base.F64_eq(ba, float64(0)) != 0 {
		goto c
	}
s:
	bb = *(*float64)(unsafe.Add(a, uint32(l3)))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+504))
	bc = *(*float64)(unsafe.Add(a, uint32(b)+496))
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aP != 1 {
		goto t
	}
	if aO != 1 {
		goto d
	}
	if base.F64_ne(bb, bc) != 0 {
		goto d
	}
c:
	w = b + 496
h:
	cP = *(*int64)(unsafe.Add(a, uint32(w)+8))
	c2 = *(*float64)(unsafe.Add(a, uint32(w)))
	A = cP
	U = c2
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*float64)(unsafe.Add(a, uint32(l0))) = U
	m.G0 = b + 544
	return
a:
	return
l:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		V = 0
		goto u
	}
	aS = float64(4.294967296e+09)
	C = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), aS)), c)
	if base.F64_lt(C, float64(0)) != 0 {
		goto v
	}
	aT = C
w:
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aT))
u:
	W = V
	goto m
v:
	aT = base.F64_add(C, aS)
	goto w
n:
	if q == 1 {
		e = r
		goto x
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ck
	Fn1001(m, b+528, b+224)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+528))
	e = cT
x:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto y
	}
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
z:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cm
	Fn1001(m, b+448, b+208)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto A
	}
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
B:
	ak = ah & (aj ^ -1)
	if ak == 0 {
		goto C
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(ak)
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aL
	cn = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cn
	Fn409(m, b+496, b+192)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		X = 0
		goto D
	}
	aU = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), aU)), k)
	if base.F64_lt(D, float64(0)) != 0 {
		goto E
	}
	aV = D
F:
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aV))
D:
	Y = X
	goto p
E:
	aV = base.F64_add(D, aU)
	goto F
q:
	if x == 1 {
		d = B
		goto G
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ca
	Fn1001(m, b+528, b+304)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+528))
	d = cS
G:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto H
	}
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
I:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	ac = ab & u
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(ac)
	if ac == 0 {
		goto J
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cc
	Fn409(m, b+496, b+288)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
H:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		aa = 0
		goto K
	}
	aW = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), aW)), d)
	if base.F64_lt(E, float64(0)) != 0 {
		goto L
	}
	aX = E
M:
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aX))
K:
	ab = aa
	goto I
L:
	aX = base.F64_add(E, aW)
	goto M
J:
	F = *(*float64)(unsafe.Add(a, uint32(l4)))
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = F
	if 1 < uint64(y+-1) {
		goto N
	}
	aY = float64(0)
	if base.F64_gt(F, aY)|base.F64_lt(F, aY) == 1 {
		goto b
	}
i:
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cg
	Fn1001(m, b+528, b+256)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto O
	}
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
P:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	af = u & (ae ^ -1)
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_convert_i32_u(af)
	if af == 0 {
		goto b
	}
	ch = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ci
	Fn409(m, b+496, b+240)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
N:
	if y == 0 {
		goto i
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ce
	bD = Fn2487(m, b+272)
	a = m.M
	if bD != 0 {
		goto b
	}
	goto i
O:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		ad = 0
		goto Q
	}
	aZ = float64(4.294967296e+09)
	G = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), aZ)), l)
	if base.F64_lt(G, float64(0)) != 0 {
		goto R
	}
	a0 = G
S:
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a0))
Q:
	ae = ad
	goto P
R:
	a0 = base.F64_add(G, aZ)
	goto S
y:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		ag = 0
		goto T
	}
	a1 = float64(4.294967296e+09)
	H = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), a1)), e)
	if base.F64_lt(H, float64(0)) != 0 {
		goto U
	}
	a2 = H
V:
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a2))
T:
	ah = ag
	goto z
U:
	a2 = base.F64_add(H, a1)
	goto V
A:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		ai = 0
		goto W
	}
	a3 = float64(4.294967296e+09)
	I = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), a3)), n)
	if base.F64_lt(I, float64(0)) != 0 {
		goto X
	}
	a4 = I
Y:
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a4))
W:
	aj = ai
	goto B
X:
	a4 = base.F64_add(I, a3)
	goto Y
C:
	al = b + 464
	if x != 1 {
		v = al
		goto e
	}
	if base.F64_ne(B, float64(0)) != 0 {
		v = al
		goto e
	}
	J = *(*float64)(unsafe.Add(a, uint32(l4)))
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = J
	if 1 < uint64(z+-1) {
		goto Z
	}
	a5 = float64(0)
	if base.F64_gt(J, a5)|base.F64_lt(J, a5) != 1 {
		goto f
	}
	goto b
e:
	cu = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cv
	Fn409(m, b+496, b+128)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto b
f:
	if q == 1 {
		f = r
		goto aa
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cr
	Fn1001(m, b+528, b+160)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+528))
	f = cU
aa:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto ab
	}
	an = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
ac:
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ct
	Fn1001(m, b+448, b+144)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto ad
	}
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
ae:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	aq = an & (ap ^ -1)
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_convert_i32_s(aq)
	if aq == 0 {
		goto b
	}
	v = l4
	goto e
Z:
	if z == 0 {
		goto f
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cp
	bJ = Fn2487(m, b+176)
	a = m.M
	if bJ != 0 {
		goto b
	}
	goto f
ab:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		am = 0
		goto af
	}
	a6 = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), a6)), f)
	if base.F64_lt(K, float64(0)) != 0 {
		goto ag
	}
	a7 = K
ah:
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a7))
af:
	an = am
	goto ac
ag:
	a7 = base.F64_add(K, a6)
	goto ah
ad:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		ao = 0
		goto ai
	}
	a8 = float64(4.294967296e+09)
	L = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), a8)), o)
	if base.F64_lt(L, float64(0)) != 0 {
		goto aj
	}
	a9 = L
ak:
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a9))
ai:
	ap = ao
	goto ae
aj:
	a9 = base.F64_add(L, a8)
	goto ak
d:
	if aN == 1 {
		g = ba
		goto al
	}
	cB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cC
	Fn1001(m, b+528, b+80)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+528))
	g = cW
al:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto am
	}
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
an:
	if aK == 1 {
		h = aR
		goto ao
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cE
	Fn1001(m, b+448, b+64)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+448))
	h = cX
ao:
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto ap
	}
	aw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
aq:
	if aw&au != 0 {
		goto c
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if cF != 1 {
		goto ar
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+496))
	i = cY
as:
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto at
	}
	ay = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
au:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cJ
	Fn1001(m, b+448, b+32)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+448))
	s = base.F64_neg(bj)
	if base.F64_lt(base.F64_abs(bj), float64(9.223372036854776e+18)) == 0 {
		goto av
	}
	aA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
aw:
	cK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cK != 1 {
		goto ax
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = c0
ay:
	aB = aA & ay
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto az
	}
	aD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
aA:
	cN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cO
	Fn1001(m, b+448, b)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+448))
	t = base.F64_neg(bo)
	if base.F64_lt(base.F64_abs(bo), float64(9.223372036854776e+18)) == 0 {
		goto aB
	}
	aF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
aC:
	aG = aF & aD
	p = base.F64_convert_i32_s(aG)
	if base.F64_ge(base.F64_convert_i32_s(aB), p) != 0 {
		w = l3
		goto h
	}
	if aB != 32 {
		goto c
	}
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) != 0 {
		aI = aG
		goto aD
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		aH = 0
		goto aE
	}
	br = float64(4.294967296e+09)
	T = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), br)), p)
	if base.F64_lt(T, float64(0)) != 0 {
		goto aF
	}
	bs = T
aG:
	aH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bs))
aE:
	aI = aH
aD:
	if aI&4194048 != 0 {
		w = l3
		goto h
	}
	goto c
t:
	ar = base.I32_wrap_i64(aO)
	as = base.I32_wrap_i64(aP)
	if as&-129 != 67 {
		goto aH
	}
	if ar&-129 == 67 {
		goto aI
	}
aH:
	if as != ar {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bb) != base.I32_trunc_sat_f64_u(bc) {
		goto d
	}
	goto c
aI:
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cA
	bN = Fn2594(m, b+112, b+96)
	a = m.M
	if bN != 0 {
		goto c
	}
	goto d
am:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		at = 0
		goto aJ
	}
	bd = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), bd)), g)
	if base.F64_lt(N, float64(0)) != 0 {
		goto aK
	}
	be = N
aL:
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(be))
aJ:
	au = at
	goto an
aK:
	be = base.F64_add(N, bd)
	goto aL
ap:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		av = 0
		goto aM
	}
	bf = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), bf)), h)
	if base.F64_lt(O, float64(0)) != 0 {
		goto aN
	}
	bg = O
aO:
	av = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bg))
aM:
	aw = av
	goto aq
aN:
	bg = base.F64_add(O, bf)
	goto aO
ar:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cH
	Fn1001(m, b+528, b+48)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+528))
	i = cZ
	goto as
at:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		ax = 0
		goto aP
	}
	bh = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), bh)), i)
	if base.F64_lt(P, float64(0)) != 0 {
		goto aQ
	}
	bi = P
aR:
	ax = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bi))
aP:
	ay = ax
	goto au
aQ:
	bi = base.F64_add(P, bh)
	goto aR
av:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		az = 0
		goto aS
	}
	bk = float64(4.294967296e+09)
	Q = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), bk)), s)
	if base.F64_lt(Q, float64(0)) != 0 {
		goto aT
	}
	bl = Q
aU:
	az = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bl))
aS:
	aA = az
	goto aw
aT:
	bl = base.F64_add(Q, bk)
	goto aU
ax:
	cL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cM
	Fn1001(m, b+528, b+16)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	j = c1
	goto ay
az:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		aC = 0
		goto aV
	}
	bm = float64(4.294967296e+09)
	R = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), bm)), j)
	if base.F64_lt(R, float64(0)) != 0 {
		goto aW
	}
	bn = R
aX:
	aC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bn))
aV:
	aD = aC
	goto aA
aW:
	bn = base.F64_add(R, bm)
	goto aX
aB:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		aE = 0
		goto aY
	}
	bp = float64(4.294967296e+09)
	S = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), bp)), t)
	if base.F64_lt(S, float64(0)) != 0 {
		goto aZ
	}
	bq = S
a0:
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bq))
aY:
	aF = aE
	goto aC
aZ:
	bq = base.F64_add(S, bp)
	goto a0
aF:
	bs = base.F64_add(T, br)
	goto aG
}
func Fn461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, o, p, aj, ak, al int64
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, j, az, aA int64
	var aB, aC, aD, aE, aF, k, aG, aH, aI, aJ, aK, aL, aM, l, aN, aO int64
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, q, aY, aZ, a0, a1, a2, a3 int64
	var a4, r, s, a5, a6, a7, a8, a9, ba, t, bb, bc, bd, be, bf, bg int64
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var u, bx, by, bz int64
	var bA, b, bB, bC, bD, v, bE, bF, w, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, x, y, b9, z, A, n, f, ca, cb, cc int32
	var cd, g, ce, cf, h, B, C, D, E, d, F, cg, G, ch, ci, cj int32
	var H, I, i, J, K, L, N, O, P, Q, R, S, T, U, V, ck float64
	var W, X, Y, cl, cm, cn, co, e, cp, cq, cr float64
	c = 0
	bA = m.G0
	b = bA - 816
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aa
	Fn2612(m, b+768, b+576, 94816, 1335752)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ac
	Fn2612(m, b+752, b+560, 94840, 1335824)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ai
	Fn2612(m, b+800, b+544, 107576, 1335896)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = o
	v = Fn2593(m, b+528, 107592, 8)
	a = m.M
	if v != 0 {
		w = v
		goto l
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ak
	Fn2612(m, b+736, b+512, 107576, 1335968)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = am
	bF = Fn2593(m, b+496, 107608, 5)
	a = m.M
	w = bF
l:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 2
	H = base.F64_convert_i32_s(w)
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = H
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ao
	Fn2612(m, b+720, b+480, 75896, 1336040)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aq
	bH = Fn2593(m, b+464, 98440, 4)
	a = m.M
	if bH != 0 {
		goto m
	}
	i = float64(1)
n:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = i
	J = float64(0)
	if base.F64_gt(i, J)|base.F64_lt(i, J) != 0 {
		goto o
	}
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aw
	Fn2612(m, b+688, b+416, 107656, 1336184)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ay
	bL = Fn2593(m, b+400, 98440, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 2
	if bL != 0 {
		goto p
	}
	K = float64(1)
q:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = K
o:
	j = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = j
	az = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = az
	if 1 < uint64(j+-1) {
		goto r
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+704))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) != 1 {
		goto c
	}
f:
	k = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = k
	aG = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aG
	if 1 < uint64(k+-1) {
		goto s
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+688))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) != 1 {
		goto d
	}
g:
	l = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = l
	aN = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aN
	if 1 < uint64(l+-1) {
		goto t
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+672))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) != 1 {
		goto e
	}
h:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aX
	Fn2612(m, b+624, b+240, 103984, 1336472)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = 0
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = q
	aY = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if aY != q {
		goto u
	}
	V = float64(0)
	ck = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.F64_ge(ck, V) == 0 {
		e = V
		goto b
	}
v:
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a4
	Fn2612(m, b+800, b+192, 107704, 1336544)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+800))
	r = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = W
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = s
	if r != s {
		goto w
	}
	X = float64(0)
	if base.F64_ge(W, X) == 0 {
		e = X
		goto b
	}
x:
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ba
	Fn2612(m, b+800, b+144, 98920, 1336616)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+800))
	t = *(*int64)(unsafe.Add(a, uint32(b)+808))
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bc
	Fn2612(m, l0, b+128, 104000, 1336688)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = Y
	if t != 1 {
		goto i
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if bd != 1 {
		goto i
	}
	cl = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_le(Y, cl) != 0 {
		goto j
	}
	e = float64(0)
b:
	y = b + 800
	b9 = 4
	z = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[2]))))
	n = z * 12
	f = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3])))
	ca = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4])))
	if uint32(ca) <= uint32(f) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3]))) = f + A
	cb = *(*int32)(unsafe.Add(a, _consts[5]))
	cc = 7
	*(*uint8)(unsafe.Add(a, uint32(cb+int32(uint32(f)>>4)))) = uint8(cc)
	g = f
z:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_convert_i32_u(g)
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[0]))
	h = cf + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(b9)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ce)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	B = g + 16
	C = 2147483647
	if uint32(B) < uint32(C) {
		goto A
	}
	D = C
B:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = D
	bt = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bu
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	cp = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = E + base.I32_trunc_sat_f64_u(cp)
	cq = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = cq
	bv = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = H
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bv)
	F = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(F)
	cr = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = cr
	bw = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(bw)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = e
	cg = 4
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(cg)
	G = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[12])))
	if G != 0 {
		goto C
	}
	ch = Fn2581(m, 107752)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(ch)
	bx = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn1456(m, b+800, b+16, 1070144, b)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
D:
	m.G0 = b + 816
	return
a:
	return
m:
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = as
	Fn2612(m, b+704, b+448, 107624, 1336112)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = au
	bJ = Fn2593(m, b+432, 107640, 7)
	a = m.M
	if bJ != 0 {
		goto E
	}
	I = float64(1)
F:
	i = I
	goto n
E:
	I = float64(0)
	goto F
p:
	K = float64(0)
	goto q
c:
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aD
	Fn2612(m, b+672, b+368, 107672, 1336256)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aF
	bO = Fn2593(m, b+352, 98440, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 2
	if bO != 0 {
		goto G
	}
	O = float64(1)
H:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = O
	goto f
r:
	if j == 0 {
		goto c
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aB
	bM = Fn2487(m, b+384)
	a = m.M
	if bM != 0 {
		goto f
	}
	goto c
G:
	O = float64(0)
	goto H
d:
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aK
	Fn2612(m, b+656, b+320, 107672, 1336328)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aM
	bR = Fn2593(m, b+304, 98440, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 2
	if bR != 0 {
		goto I
	}
	R = float64(1)
J:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = R
	goto g
s:
	if k == 0 {
		goto d
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aI
	bP = Fn2487(m, b+336)
	a = m.M
	if bP != 0 {
		goto g
	}
	goto d
I:
	R = float64(0)
	goto J
e:
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aR
	Fn2612(m, b+640, b+272, 107680, 1336400)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aT
	bU = Fn2593(m, b+256, 107696, 3)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 2
	if bU != 0 {
		goto K
	}
	U = float64(1)
L:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = U
	goto h
t:
	if l == 0 {
		goto e
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aP
	bS = Fn2487(m, b+288)
	a = m.M
	if bS != 0 {
		goto h
	}
	goto e
K:
	U = float64(0)
	goto L
u:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a2
	bW = Fn2606(m, b+224, b+208)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW <= 0 {
		goto v
	}
	e = float64(0)
	goto b
w:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a8
	bZ = Fn2606(m, b+176, b+160)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ <= 0 {
		goto x
	}
	e = float64(0)
	goto b
j:
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bj
	Fn2612(m, b+800, b+80, 98912, 1336760)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+800))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
	*(*float64)(unsafe.Add(a, uint32(l0))) = cm
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	Fn2612(m, b+608, b+64, 107720, 1336832)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if bn != 1 {
		goto k
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if bo != 1 {
		goto k
	}
	cn = *(*float64)(unsafe.Add(a, uint32(l0)))
	co = *(*float64)(unsafe.Add(a, uint32(b)+608))
	x = base.F64_le(cn, co)
M:
	e = base.F64_convert_i32_u(x)
	goto b
i:
	be = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bh
	b3 = Fn2606(m, b+112, b+96)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 <= 0 {
		goto j
	}
	e = float64(0)
	goto b
k:
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bs
	b7 = Fn2606(m, b+48, b+32)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	x = base.B2i32(b7 < 1)
	goto M
y:
	cd = Fn2503(m, A, 7)
	a = m.M
	g = cd
	goto z
A:
	D = B
	goto B
C:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(G)
	goto D
}
func Fn507(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ad, b, o, p, ae, af, ag, ah, q, r, ai, aj, s, g, h, e int32
	var t, ak, al, u, am, v, an, w, x, y, f, ao, d, ap, aq, ar int32
	var z, as, at, au, av, A, aw, ax, ay, B, az, aA, aB, aC, C, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, D, E, i, F, G, aY, j, aZ, a0, a1 int32
	var c, a2, a3, a4, a5, a6, a7, H, I, a8, a9, J, K, L, N, ba int64
	var bb, O, P, bc, bd, Q, R, be, bf, S, T, bg, bh, bi, bj, k int64
	var bk, U, V, bl, bm, bn, bo, l, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int64
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, n, bW, bX, bY, bZ, b0, b1 int64
	var b2, b3, b4, b5, b6, b7, b8, b9, W int64
	var ca, X, Y, Z, aa, ab, ac float64
	_, _, _, _, _ = ah, aj, ak, aN, a0
	ad = m.G0
	b = ad - 880
	m.G0 = b
	o = -1
	p = 0
m:
	if o == 1 {
		y = p
		goto e
	}
	c = 0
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
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a3
	Fn2612(m, b+848, b+504, 68448, 1238120)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a7
	Fn2612(m, b+688, b+488, 87976, 1238192)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = H
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a9
	Fn2612(m, b+672, b+472, 87856, 1238264)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = 0
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = q + 1
	*(*int32)(unsafe.Add(a, _consts[6])) = r
	J = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = J
	ai = *(*int32)(unsafe.Add(a, _consts[7]))
	if q < ai {
		v = r
		goto f
	}
	aj = 0
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	if s <= g {
		t = g
		goto n
	}
	h = g
o:
	if h != 0 {
		goto p
	}
	e = 8
q:
	if e < s {
		h = e
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = e
	t = e
n:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[8]))
	u = Fn906(m, al, t*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[8])) = u
	if u != 0 {
		goto r
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 880
	return
a:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = a1 + -1
	goto h
s:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b9
	goto a
b:
	aX = int32(m.ExcTag)
	b7 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aX == 0 {
		goto t
	}
	m.ExcPending = 1
u:
	return
e:
	if y != 0 {
		goto v
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if f|128 != 195 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	ca = *(*float64)(unsafe.Add(a, uint32(b)+864))
	d = ao + base.I32_trunc_sat_f64_u(ca)
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	switch ap + -3 {
	case 0:
		goto w
	default:
		goto a
	case 2:
		goto x
	case 3:
		goto y
	case 5:
		goto z
	}
f:
	an = *(*int32)(unsafe.Add(a, _consts[8]))
	w = an + v*164 + -164
	x = b + 524
	if x == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	y = 0
	goto e
r:
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	v = am
	goto f
p:
	e = h << 1
	goto q
A:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bV
	Fn2612(m, b+784, b+280, 97664, 1238696)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = n
	bW = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bW
	if 1 < uint64(n+-1) {
		goto B
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+784))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) == 1 {
		goto i
	}
	goto a
v:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = aO + -1
	bI = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bI
	bJ = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bN
	Fn2612(m, b+800, b+456, 4488, 1238912)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bT
	Fn711(m, b+528, l1, b+440, b+424, b+408)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	goto h
j:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bD
	Fn2612(m, b+768, b+328, 88248, 1238552)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if aK != 0 {
		goto C
	}
	Fn2501(m, 42, 67560)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	goto g
D:
	if l == 0 {
		goto d
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bz
	aI = Fn2487(m, b+344)
	a = m.M
	if aI == 0 {
		goto d
	}
	goto j
k:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bt
	Fn2612(m, b+784, b+40, 89560, 1238408)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bx
	Fn1693(m, b+560, b+24, b+8)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto a
E:
	if k == 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = br
	aF = Fn2487(m, b+56)
	a = m.M
	if aF == 0 {
		goto a
	}
	goto k
w:
	if f != 195 {
		goto F
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = aB
G:
	if C != 105 {
		goto a
	}
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = U
	V = 4681429140488847360
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = V
	bl = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = U
	aD = Fn2594(m, b+392, b+376)
	a = m.M
	if aD == 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bo
	Fn2612(m, b+544, b+360, 88248, 1238480)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = l
	bp = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bp
	if 1 < uint64(l+-1) {
		goto D
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+848))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto j
	}
	goto d
c:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	Fn2612(m, b+576, b+72, 92360, 1238336)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = k
	bk = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bk
	if 1 < uint64(k+-1) {
		goto E
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+848))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto k
	}
	goto a
z:
	if f != 195 {
		goto H
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	B = ax
I:
	if B != 116 {
		goto a
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = S
	T = 4681147115756322816
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = T
	bg = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = S
	az = Fn2594(m, b+200, b+184)
	a = m.M
	if az == 0 {
		goto a
	}
	goto c
x:
	if f != 195 {
		goto J
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	A = au
K:
	if A != 105 {
		goto a
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Q
	R = 4674215244699009024
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = R
	be = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	aw = Fn2594(m, b+168, b+152)
	a = m.M
	if aw != 0 {
		goto c
	}
	goto a
y:
	if f != 195 {
		goto L
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	z = aq
M:
	switch z&65535 + -98 {
	case 0:
		goto N
	default:
		goto a
	case 17:
		goto O
	}
L:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	z = ar
	goto M
O:
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = O
	P = 4680882133454028800
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = P
	bc = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	at = Fn2594(m, b+136, b+120)
	a = m.M
	if at != 0 {
		goto c
	}
	goto a
N:
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = L
	N = 4680438480512221184
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = N
	ba = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	as = Fn2594(m, b+104, b+88)
	a = m.M
	if as != 0 {
		goto c
	}
	goto a
J:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	A = av
	goto K
H:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	B = ay
	goto I
F:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	C = aC
	goto G
C:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bH
	Fn1531(m, b+752, b+312, 88248, b+296, 1238624, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	goto a
i:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b2
	Fn2612(m, b+736, b+248, 97664, 1238768)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if aU != 0 {
		goto P
	}
	Fn2501(m, 42, 67560)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	goto g
B:
	if n == 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bY
	aS = Fn2487(m, b+264)
	a = m.M
	if aS == 0 {
		goto a
	}
	goto i
P:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b6
	Fn1531(m, b+720, b+232, 99320, b+216, 1238840, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	goto s
t:
	D = int32(b7)
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(D+4)))
	i = *(*int32)(unsafe.Add(a, uint32(D)))
	F = b + 524
	G = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if G == 0 {
		goto l
	}
	if F == 0 {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if aY == F {
		goto Q
	}
	j = 0
R:
	if j != 0 {
		goto S
	}
	Fn20(m, i, E)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	o = j
	p = E
	goto m
l:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	j = G
	goto R
}
func Fn690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var d, ax, ay, D, az, aA, aB, aC, E, aD, aE, aF, aG, aH, aI, aJ int64
	var w, F, aK, aL, aM, aN, x, aO, aP, G, aQ, aR, aS, l, H, I int64
	var aT, aU, J, K, aV, aW, n, aX, aY, aZ, a0, a1, a2, a3, a4, y int64
	var L, N, a5, a6, a7, a8, O, P, a9, ba, bb, bc, bd, be, bf, bg int64
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, Q, R, S, g, T, U, V, bB, e, bC, bD, bE int64
	var bF int64
	var bG, b, h, W, X, z, o, bH, bI, bJ, bK, f, bL, Y, bM, Z int32
	var bN, i, bO, bP, bQ, bR, aa, ab, A, p, bS, bT, bU, bV, j, bW int32
	var ac, q, ad, bX, bY, bZ, b0, ae, b1, af, ag, B, r, b2, b3, b4 int32
	var b5, s, b6, b7, t, ah, ai, aj, c, b8, b9, ca, ak, cb, cc, cd int32
	var ce, al, cf, am, an, cg, ch, ao, ap, ci, cj, ck, cl, cm, cn, co int32
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, aq int32
	var ar, as, C, u, cE, cF, cG, k, v, at, cH, cI, cJ, cK int32
	var au, av, cL, aw, cM, cN, cO, cP, cQ, cR, cS float64
	d = 0
	bG = m.G0
	b = bG - 960
	m.G0 = b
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	W = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[2]))))
	z = W * 12
	o = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3])))
	bH = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
	if uint32(bH) <= uint32(o) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3]))) = o + X
	bI = *(*int32)(unsafe.Add(a, _consts[5]))
	bJ = 37
	*(*uint8)(unsafe.Add(a, uint32(bI+int32(uint32(o)>>4)))) = uint8(bJ)
	f = o
g:
	bL = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bL+f))) = l1
	Y = 0
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = bM + f + Y
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(Z)+16)) = uint8(Y)
	bN = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bN+f)+4)) = 1
	i = h + f
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ay
	Fn691(m, b+944, bO, b+592)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(D+-1) {
		goto h
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+944))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) != 1 {
		goto b
	}
i:
	aq = 72
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[2]))))
	C = ar * 12
	u = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3])))
	cE = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	if uint32(cE) <= uint32(u) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3]))) = u + as
	cF = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(cF+int32(uint32(u)>>4)))) = uint8(aq)
	k = u
k:
	v = h + k
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = k + 16
	at = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	R = 4647239826423152640
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = R
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = R
	Fn2574(m, k, at, b+560)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g
	T = 4647239826423152640
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(k)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = V
	bB = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bB
	Fn776(m, b+928, b+544, b+528, b+512, b+496)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	bC = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bD
	Fn984(m, b+752, b+480, b+464, b+448, b+432)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bF
	Fn2499(m, b+416)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bK = Fn2503(m, X, 37)
	a = m.M
	f = bK
	goto g
a:
	return
b:
	aB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aC
	Fn2612(m, b+928, b+400, 73920, 1266848)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = E
	aD = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(l4))) = aD
	if base.I32_wrap_i64(E) != 7 {
		goto l
	}
	cL = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(cL) == 0 {
		goto d
	}
l:
	aE = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aH
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[2]))))
	A = aa * 12
	p = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3])))
	bS = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	if uint32(bS) <= uint32(p) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3]))) = p + ab
	bT = *(*int32)(unsafe.Add(a, _consts[5]))
	bU = 72
	*(*uint8)(unsafe.Add(a, uint32(bT+int32(uint32(p)>>4)))) = uint8(bU)
	j = p
n:
	bW = 0
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	q = ac + j
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bW
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 4
	ad = j + 16
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	base.MemoryFill(m, ac+ad, int32(0), int32(32))
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(h+j))) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 72
	aw = base.F64_convert_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aw
	bY = *(*int32)(unsafe.Add(a, _consts[15]))
	bZ = Fn2579(m, bY+419, f)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ae = b + 880
	b1 = 16
	af = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[2]))))
	B = af * 12
	r = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3])))
	b2 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4])))
	if uint32(b2) <= uint32(r) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3]))) = r + ag
	b3 = *(*int32)(unsafe.Add(a, _consts[5]))
	b4 = 7
	*(*uint8)(unsafe.Add(a, uint32(b3+int32(uint32(r)>>4)))) = uint8(b4)
	s = r
p:
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_convert_i32_u(s)
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	t = b7 + s
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(b1)
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(b6)
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = 65536
	ah = s + 16
	ai = 2147483647
	if uint32(ah) < uint32(ai) {
		goto q
	}
	aj = ai
r:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aj
	cM = *(*float64)(unsafe.Add(a, uint32(b)+880))
	c = h + base.I32_trunc_sat_f64_u(cM)
	cN = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = cN
	aI = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aI)
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(aJ)
	b8 = 519
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(b8)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1208420291
	b9 = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(b9)
	cO = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = cO
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4679450569314664448
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = w
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = aw
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = base.F64_convert_i32_u(bZ)
	ca = 9
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ca)
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	if ak != 0 {
		goto s
	}
	cb = Fn2581(m, 100384)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(cb)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F
	aK = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aM
	Fn1456(m, b+672, b+384, 1064600, b+368)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
t:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+880))
	x = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aN
	cP = *(*float64)(unsafe.Add(a, uint32(b)+912))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = x
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto c
	}
	ce = 0
	al = *(*int32)(unsafe.Add(a, _consts[18]))
	if al == ce {
		goto c
	}
	if uint32(f) < uint32(al) {
		goto u
	}
	cf = *(*int32)(unsafe.Add(a, _consts[19]))
	am = int32(uint32(f) >> 5)
	an = cf + am&134217472 + am&224
	aO = *(*int64)(unsafe.Add(a, uint32(an)))
	aP = *(*int64)(unsafe.Add(a, uint32(an)+16))
	if aO&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(aP^-1) == 0 {
		goto c
	}
u:
	cg = *(*int32)(unsafe.Add(a, _consts[20]))
	ch = 1
	*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(f)>>9)))) = uint8(ch)
c:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(ao)
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	ap = h + ao
	cQ = *(*float64)(unsafe.Add(a, uint32(ap)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = cQ
	G = int64(*(*uint8)(unsafe.Add(a, uint32(ap)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = G
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aQ
	Fn2612(m, b+944, b+352, 67848, 1267064)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if cj != 7 {
		goto v
	}
	cR = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if base.I32_trunc_sat_f64_u(cR) == 0 {
		goto w
	}
v:
	aR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aS
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = l
	H = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = H
	I = 2
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = I
	aT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = I
	Fn1682(m, b+672, b+336, b+320, b+304)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
x:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = n
	aX = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a2
	Fn1682(m, b+672, b+256, b+240, b+224)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a4
	Fn2612(m, b+672, b+208, 68600, 1267136)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = y
	L = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = L
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l6))) = L
	N = y & 4294967295
	if N != 7 {
		goto e
	}
	cS = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(cS) != 0 {
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if co == 0 {
		goto y
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	Fn1531(m, b+672, b+80, 68600, b+64, 1267208, 1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = P
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	Fn1531(m, b+672, b+48, 4208, b+32, 1064744, 1)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(i)))
	bb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be
	Fn450(m, b+672, cr, b+16, b)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
d:
	cz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cz == 0 {
		goto z
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bA
A:
	m.G0 = b + 960
	return
h:
	if D == 0 {
		goto b
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aA
	bQ = Fn2487(m, b+576)
	a = m.M
	if bQ != 0 {
		goto i
	}
	goto b
B:
	Fn2501(m, 42, 67560)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn2501(m, 42, 67560)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn2501(m, 42, 67560)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn2501(m, 42, 67560)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bV = Fn2503(m, ab, 72)
	a = m.M
	j = bV
	goto n
o:
	b5 = Fn2503(m, ag, 7)
	a = m.M
	s = b5
	goto p
q:
	aj = ah
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(ak)
	goto t
w:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = J
	K = 2
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = K
	aV = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	Fn1531(m, b+672, b+288, 100368, b+272, 1064672, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto x
e:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bi
	Fn2612(m, b+672, b+192, 4208, 1269224)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bk
	cu = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if cu == 0 {
		goto D
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bo
	Fn1531(m, b+672, b+176, 4208, b+160, 1269296, 1)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bq
	if N == 0 {
		goto C
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bu
	Fn1531(m, b+864, b+144, 4208, b+128, 1269368, 1)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if cx == 0 {
		goto B
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	Fn1531(m, b+848, b+112, 68600, b+96, 1269440, 1)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto d
z:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto A
j:
	cG = Fn2503(m, as, aq)
	a = m.M
	k = cG
	goto k
}
func Fn790(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, ac, j, bF, ad, l, ae, af, ag, ah, bG, bH, bI, bJ, bK, bL int64
	var bM, bN, ai, aj, ak, bO, J, al, am, bP, bQ, bR, an, bS, ao, n int64
	var ap, aq, ar, as, bT, bU, bV, bW, bX, bY, bZ, b0, at, au, av, b1 int64
	var K, aw, ax, b2, b3, b4, ay, b5, az, o, aA, aB, aC, aD, b6, b7 int64
	var b8, b9, ca, cb, cc, cd, aE, aF, aG, ce, L, aH, aI, cf, cg, ch int64
	var aJ, ci, aK, p, aL, aM, aN, aO, cj, ck, cl, cm, cn, co, cp, cq int64
	var aP, aQ, aR, cr, N, aS, aT, cs, ct, cu, aU, cv, cw, cx int64
	var cy, b, O, k, q, P, cz, e, aV, cA, aW, Q, cB, cC, cD, cE int32
	var cF, cG, cH, aX, cI, aY, aZ, R, u, cJ, cK, cL, cM, v, cN, cO int32
	var w, a0, a1, a2, cP, cQ, cR, cS, r, S, cT, f, a3, cU, a4, T int32
	var cV, cW, cX, cY, cZ, c0, c1, a5, c2, a6, a7, U, x, c3, c4, c5 int32
	var c6, y, c7, c8, z, a8, a9, ba, c9, da, db, dc, s, V, dd, g int32
	var bb, de, bc, W, df, dg, dh, di, dj, dk, dl, bd, dm, be, bf, X int32
	var A, dn, do, dp, dq, B, dr, ds, C, bg, bh, bi, dt, du, dv, dw int32
	var t, Y, dx, h, bj, dy, bk, Z, dz, dA, dB, dC, dD, dE, dF, bl int32
	var dG, bm, bn, aa, D, dH, dI, dJ, dK, E, dL, dM, F, bo, bp, bq int32
	var dN, dO, dP, dQ, dR, br, bs, ab, G, dS, dT, dU, dV, H, dW, dX int32
	var I, bt, bu, bv, i, dY, bw, dZ, d0, d1, d2, d3, d4, d5 int32
	var d, d6, d7, d8, bx, by, d9, ea, eb, ec, bz, bA, ed, ee, ef, eg float64
	var bB, bC, eh, ei, ej, ek, bD, bE, el, em float64
	c = 0
	cy = m.G0
	b = cy - 896
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	k = O + l1
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[21]))))
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	d6 = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ac
	bF = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bF
	q = b + 688
	P = b + 528
	cz = m.G0
	e = cz - 48
	m.G0 = e
	aV = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if aV == 6 {
		goto z
	}
	if aV != 33 {
		goto A
	}
	cA = 0
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	d7 = *(*float64)(unsafe.Add(a, uint32(P)))
	Q = aW + base.I32_trunc_sat_f64_u(d7)
	cB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cB == cA {
		goto B
	}
	cC = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if cC != 0 {
		goto C
	}
B:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ad
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ad
b:
	af = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ag
	*(*int64)(unsafe.Add(a, uint32(e))) = ag
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = af
	Fn1221(m, q, e)
	a = m.M
j:
	m.G0 = e + 48
	ah = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(ah+-1) {
		goto D
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+688))
	by = float64(0)
	if base.F64_gt(bx, by)|base.F64_lt(bx, by) == 1 {
		goto k
	}
l:
	Fn2501(m, 42, 68104)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	cE = *(*int32)(unsafe.Add(a, _consts[0]))
	d8 = *(*float64)(unsafe.Add(a, uint32(P)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE+base.I32_trunc_sat_f64_u(d8))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[23]))))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(int32(uint32(cG)>>4) & 1)
	goto j
A:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	goto j
C:
	cD = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	l = *(*int64)(unsafe.Add(a, uint32(aW+cD)))
	if l == 0 {
		ae = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = ae
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = ae
		goto b
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = l
		goto b
	}
	if l&4398046511104 != 0 {
		Fn2482(m, e+32, l)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto b
k:
	aX = b + 864
	cI = 2
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(aY<<1)+uint32(_consts[2]))))
	R = aY * 12
	u = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[3])))
	cJ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4])))
	if uint32(cJ) <= uint32(u) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[3]))) = u + aZ
	cK = *(*int32)(unsafe.Add(a, _consts[5]))
	cL = 7
	*(*uint8)(unsafe.Add(a, uint32(cK+int32(uint32(u)>>4)))) = uint8(cL)
	v = u
F:
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aX))) = base.F64_convert_i32_u(v)
	cN = 0
	cO = *(*int32)(unsafe.Add(a, _consts[0]))
	w = cO + v
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(cI)
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(cN)
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = 65536
	a0 = v + 16
	a1 = 2147483647
	if uint32(a0) < uint32(a1) {
		goto G
	}
	a2 = a1
H:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = a2
	bI = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bJ
	Fn2612(m, b+848, b+496, 328, 1234808)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bN
	Fn1148(m, b+672, b+480, b+464)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = -536561674255488
	ai = j + -1
	if 3 < uint64(ai) {
		goto f
	}
	switch base.I32_wrap_i64(ai) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto I
	}
	aj = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(aj) {
		goto J
	}
	ak = aj
K:
	J = ak
m:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = J
	al = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = am
	bP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = am
	Fn1718(m, b+672, b+448, b+432, b+416, 2, b+656)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+680))
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	ea = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = ea
	an = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[21]))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = an
	bS = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bS
	r = b + 640
	S = b + 400
	cT = m.G0
	f = cT - 48
	m.G0 = f
	a3 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if a3 == 6 {
		goto L
	}
	if a3 != 33 {
		goto M
	}
	cU = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	eb = *(*float64)(unsafe.Add(a, uint32(S)))
	T = a4 + base.I32_trunc_sat_f64_u(eb)
	cV = *(*int32)(unsafe.Add(a, uint32(T)))
	if cV == cU {
		goto N
	}
	cW = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if cW != 0 {
		goto O
	}
N:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = ao
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ao
c:
	aq = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ar
	*(*int64)(unsafe.Add(a, uint32(f))) = ar
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aq
	Fn1221(m, r, f)
	a = m.M
n:
	m.G0 = f + 48
	as = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(as+-1) {
		goto P
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+640))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) == 1 {
		goto o
	}
p:
	Fn2501(m, 42, 68104)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if ah == 0 {
		goto l
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bH
	cH = Fn2487(m, b+512)
	a = m.M
	if cH == 0 {
		goto l
	}
	goto k
E:
	cM = Fn2503(m, aZ, 7)
	a = m.M
	v = cM
	goto F
G:
	a2 = a0
	goto H
a:
	return
f:
	J = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto m
I:
	if base.F64_ge(d, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto f
	}
Q:
	bO = Fn2603(m, d)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	J = bO
	goto m
J:
	ak = 9221120237041090560
	goto K
L:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	cY = *(*int32)(unsafe.Add(a, _consts[0]))
	ec = *(*float64)(unsafe.Add(a, uint32(S)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY+base.I32_trunc_sat_f64_u(ec))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+uint32(_consts[23]))))
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(int32(uint32(c0)>>4) & 1)
	goto n
M:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	goto n
O:
	cX = *(*int32)(unsafe.Add(a, uint32(T)+4))
	n = *(*int64)(unsafe.Add(a, uint32(a4+cX)))
	if n == 0 {
		ap = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = ap
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = ap
		goto c
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = n
		goto c
	}
	if n&4398046511104 != 0 {
		Fn2482(m, f+32, n)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto c
o:
	a5 = b + 816
	c2 = 2
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a6<<1)+uint32(_consts[2]))))
	U = a6 * 12
	x = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[3])))
	c3 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[4])))
	if uint32(c3) <= uint32(x) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[3]))) = x + a7
	c4 = *(*int32)(unsafe.Add(a, _consts[5]))
	c5 = 7
	*(*uint8)(unsafe.Add(a, uint32(c4+int32(uint32(x)>>4)))) = uint8(c5)
	y = x
S:
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(a5))) = base.F64_convert_i32_u(y)
	c7 = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[0]))
	z = c8 + y
	*(*uint16)(unsafe.Add(a, uint32(z)+2)) = uint16(c2)
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(c7)
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = 65536
	a8 = y + 16
	a9 = 2147483647
	if uint32(a8) < uint32(a9) {
		goto T
	}
	ba = a9
U:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ba
	bV = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bW
	Fn2612(m, b+800, b+368, 328, 1234880)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b0
	Fn1148(m, b+672, b+352, b+336)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = -536561674255472
	at = j + -1
	if 3 < uint64(at) {
		goto g
	}
	switch base.I32_wrap_i64(at) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto V
	}
	au = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(au) {
		goto W
	}
	av = au
X:
	K = av
q:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = K
	aw = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ax
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	Fn1718(m, b+672, b+320, b+304, b+288, 2, b+624)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	ed = *(*float64)(unsafe.Add(a, uint32(b)+672))
	ee = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = ee
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[21]))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ay
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b5
	s = b + 608
	V = b + 272
	dd = m.G0
	g = dd - 48
	m.G0 = g
	bb = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if bb == 6 {
		goto Y
	}
	if bb != 33 {
		goto Z
	}
	de = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	ef = *(*float64)(unsafe.Add(a, uint32(V)))
	W = bc + base.I32_trunc_sat_f64_u(ef)
	df = *(*int32)(unsafe.Add(a, uint32(W)))
	if df == de {
		goto aa
	}
	dg = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if dg != 0 {
		goto ab
	}
aa:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = az
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = az
d:
	aB = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aC
	*(*int64)(unsafe.Add(a, uint32(g))) = aC
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aB
	Fn1221(m, s, g)
	a = m.M
r:
	m.G0 = g + 48
	aD = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(aD+-1) {
		goto ac
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+608))
	bC = float64(0)
	if base.F64_gt(bB, bC)|base.F64_lt(bB, bC) == 1 {
		goto s
	}
t:
	Fn2501(m, 42, 68104)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if as == 0 {
		goto p
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bU
	c1 = Fn2487(m, b+384)
	a = m.M
	if c1 == 0 {
		goto p
	}
	goto o
R:
	c6 = Fn2503(m, a7, 7)
	a = m.M
	y = c6
	goto S
T:
	ba = a8
	goto U
g:
	K = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto q
V:
	if base.F64_ge(d, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto g
	}
ad:
	b1 = Fn2603(m, d)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	K = b1
	goto q
W:
	av = 9221120237041090560
	goto X
Y:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	di = *(*int32)(unsafe.Add(a, _consts[0]))
	eg = *(*float64)(unsafe.Add(a, uint32(V)))
	dj = *(*int32)(unsafe.Add(a, uint32(di+base.I32_trunc_sat_f64_u(eg))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+uint32(_consts[23]))))
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(int32(uint32(dk)>>4) & 1)
	goto r
Z:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	goto r
ab:
	dh = *(*int32)(unsafe.Add(a, uint32(W)+4))
	o = *(*int64)(unsafe.Add(a, uint32(bc+dh)))
	if o == 0 {
		aA = 0
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = aA
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = aA
		goto d
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = o
		goto d
	}
	if o&4398046511104 != 0 {
		Fn2482(m, g+32, o)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto d
s:
	bd = b + 768
	dm = 2
	be = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(be<<1)+uint32(_consts[2]))))
	X = be * 12
	A = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3])))
	dn = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4])))
	if uint32(dn) <= uint32(A) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3]))) = A + bf
	do = *(*int32)(unsafe.Add(a, _consts[5]))
	dp = 7
	*(*uint8)(unsafe.Add(a, uint32(do+int32(uint32(A)>>4)))) = uint8(dp)
	B = A
af:
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bd))) = base.F64_convert_i32_u(B)
	dr = 0
	ds = *(*int32)(unsafe.Add(a, _consts[0]))
	C = ds + B
	*(*uint16)(unsafe.Add(a, uint32(C)+2)) = uint16(dm)
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(dr)
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = 65536
	bg = B + 16
	bh = 2147483647
	if uint32(bg) < uint32(bh) {
		goto ag
	}
	bi = bh
ah:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bi
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b9
	Fn2612(m, b+752, b+240, 328, 1234952)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cd
	Fn1148(m, b+672, b+224, b+208)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = -536561674255456
	aE = j + -1
	if 3 < uint64(aE) {
		goto h
	}
	switch base.I32_wrap_i64(aE) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto ai
	}
	aF = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(aF) {
		goto aj
	}
	aG = aF
ak:
	L = aG
u:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = L
	aH = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aI
	cf = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	Fn1718(m, b+672, b+192, b+176, b+160, 2, b+592)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+680))
	eh = *(*float64)(unsafe.Add(a, uint32(b)+672))
	ei = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = ei
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[21]))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	ci = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ci
	t = b + 576
	Y = b + 144
	dx = m.G0
	h = dx - 48
	m.G0 = h
	bj = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if bj == 6 {
		goto al
	}
	if bj != 33 {
		goto am
	}
	dy = 0
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	ej = *(*float64)(unsafe.Add(a, uint32(Y)))
	Z = bk + base.I32_trunc_sat_f64_u(ej)
	dz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if dz == dy {
		goto an
	}
	dA = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if dA != 0 {
		goto ao
	}
an:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = aK
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = aK
e:
	aM = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aN
	*(*int64)(unsafe.Add(a, uint32(h))) = aN
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aM
	Fn1221(m, t, h)
	a = m.M
v:
	m.G0 = h + 48
	aO = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(aO+-1) {
		goto ap
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+576))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) == 1 {
		goto w
	}
x:
	Fn2501(m, 42, 68104)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	if aD == 0 {
		goto t
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b7
	dl = Fn2487(m, b+256)
	a = m.M
	if dl == 0 {
		goto t
	}
	goto s
ae:
	dq = Fn2503(m, bf, 7)
	a = m.M
	B = dq
	goto af
ag:
	bi = bg
	goto ah
h:
	L = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto u
ai:
	if base.F64_ge(d, float64(0)) == 0 {
		goto aq
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto h
	}
aq:
	ce = Fn2603(m, d)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	L = ce
	goto u
aj:
	aG = 9221120237041090560
	goto ak
al:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	dC = *(*int32)(unsafe.Add(a, _consts[0]))
	ek = *(*float64)(unsafe.Add(a, uint32(Y)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC+base.I32_trunc_sat_f64_u(ek))))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(dD)+uint32(_consts[23]))))
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(int32(uint32(dE)>>4) & 1)
	goto v
am:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	goto v
ao:
	dB = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	p = *(*int64)(unsafe.Add(a, uint32(bk+dB)))
	if p == 0 {
		aL = 0
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = aL
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = aL
		goto e
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = p
		goto e
	}
	if p&4398046511104 != 0 {
		Fn2482(m, h+32, p)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto e
w:
	bl = b + 720
	dG = 2
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(bm<<1)+uint32(_consts[2]))))
	aa = bm * 12
	D = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[3])))
	dH = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4])))
	if uint32(dH) <= uint32(D) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[3]))) = D + bn
	dI = *(*int32)(unsafe.Add(a, _consts[5]))
	dJ = 7
	*(*uint8)(unsafe.Add(a, uint32(dI+int32(uint32(D)>>4)))) = uint8(dJ)
	E = D
as:
	*(*int64)(unsafe.Add(a, uint32(bl)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bl))) = base.F64_convert_i32_u(E)
	dL = 0
	dM = *(*int32)(unsafe.Add(a, _consts[0]))
	F = dM + E
	*(*uint16)(unsafe.Add(a, uint32(F)+2)) = uint16(dG)
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(dL)
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = 65536
	bo = E + 16
	bp = 2147483647
	if uint32(bo) < uint32(bp) {
		goto at
	}
	bq = bp
au:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bq
	cl = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cm
	Fn2612(m, b+704, b+112, 328, 1235024)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cq
	Fn1148(m, b+672, b+96, b+80)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = -536561674255448
	aP = j + -1
	if 3 < uint64(aP) {
		goto i
	}
	switch base.I32_wrap_i64(aP) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto av
	}
	aQ = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(aQ) {
		goto aw
	}
	aR = aQ
ax:
	N = aR
y:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = N
	aS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	cs = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	Fn1718(m, b+672, b+64, b+48, b+32, 2, b+560)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	el = *(*float64)(unsafe.Add(a, uint32(b)+672))
	cu = *(*int64)(unsafe.Add(a, uint32(b)+680))
	dR = 5
	br = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br<<1)+uint32(_consts[2]))))
	ab = br * 12
	G = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[3])))
	dS = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[4])))
	if uint32(dS) <= uint32(G) {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[3]))) = G + bs
	dT = *(*int32)(unsafe.Add(a, _consts[5]))
	dU = 7
	*(*uint8)(unsafe.Add(a, uint32(dT+int32(uint32(G)>>4)))) = uint8(dU)
	H = G
az:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(H)
	dW = 0
	dX = *(*int32)(unsafe.Add(a, _consts[0]))
	I = dX + H
	*(*uint16)(unsafe.Add(a, uint32(I)+2)) = uint16(dR)
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(dW)
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = 65536
	bt = H + 16
	bu = 2147483647
	if uint32(bt) < uint32(bu) {
		goto aA
	}
	bv = bu
aB:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bv
	em = *(*float64)(unsafe.Add(a, uint32(l0)))
	i = O + base.I32_trunc_sat_f64_u(em)
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(ch)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(bR)
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(b4)
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(cu)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = d9
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = d
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = ed
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = eh
	*(*float64)(unsafe.Add(a, uint32(i)+56)) = el
	dY = 5
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(dY)
	bw = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[26])))
	if bw != 0 {
		goto aC
	}
	dZ = Fn2581(m, 99264)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	aU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aU
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(dZ)
	cv = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn1456(m, b+672, b+16, 1063520, b)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
aD:
	m.G0 = b + 896
	return
ap:
	if aO == 0 {
		goto x
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ck
	dF = Fn2487(m, b+128)
	a = m.M
	if dF == 0 {
		goto x
	}
	goto w
ar:
	dK = Fn2503(m, bn, 7)
	a = m.M
	E = dK
	goto as
at:
	bq = bo
	goto au
i:
	N = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto y
av:
	if base.F64_ge(d, float64(0)) == 0 {
		goto aE
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto i
	}
aE:
	cr = Fn2603(m, d)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	N = cr
	goto y
aw:
	aR = 9221120237041090560
	goto ax
ay:
	dV = Fn2503(m, bs, 7)
	a = m.M
	H = dV
	goto az
aA:
	bv = bt
	goto aB
aC:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(bw)
	goto aD
}
func Fn810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var c, y, z, A, B, C, D, E, F, G, i, j, H, I, J, K int64
	var k, l, n, o, L, N, O, P, Q, R, d, p, S, T, U, V int64
	var W, X, Y, Z, aa, ab, q, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int64
	var aB, aC, aD, e, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, r int64
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int64
	var bl, bm, s, t, bn, bo, bp, bq int64
	var br, a, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, f int32
	var g, h int32
	var bV, bW, u, v, bX, w, x, bY float64
	c = 0
	br = m.G0
	a = br - 1008
	m.G0 = a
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
	y = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = z
	Fn2612(m, a+864, a+800, 87784, 1292480)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+872))
	if A != 1 {
		goto d
	}
	bV = *(*float64)(unsafe.Add(b, uint32(a)+864))
	if base.F64_ne(bV, float64(6)) != 0 {
		goto d
	}
	B = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = B
	C = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = C
	Fn2612(m, a+992, a+784, 87856, 1292552)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(l4)+8)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(l4))) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = G
	Fn2612(m, a+864, a+768, 94816, 1292624)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = i
	Fn2612(m, a+960, a+752, 98792, 1292696)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = K
	Fn1693(m, a+976, a+736, a+720)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = k
	Fn2612(m, a+864, a+704, 103528, 1292768)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = n
	L = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = N
	O = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = O
	P = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = P
	Fn1682(m, a+864, a+688, a+672, a+656)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = R
	Fn2612(m, a+864, a+640, 68512, 1292840)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = d
	p = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = p
	if d == 0 {
		goto e
	}
	if d != 7 {
		goto k
	}
	bW = *(*float64)(unsafe.Add(b, uint32(a)+960))
	if base.I32_trunc_sat_f64_u(bW) == 0 {
		goto e
	}
k:
	S = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = S
	T = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = V
	Fn2612(m, a+928, a+624, 103504, 1292912)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = Z
	Fn1693(m, a+912, a+608, a+592)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if base.I32_wrap_i64(d) != 6 {
		goto l
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ab
	Fn1507(m, a+848, a+496)
	b = m.M
	q = *(*int64)(unsafe.Add(b, uint32(a)+856))
	if 1 < uint64(q+-1) {
		goto m
	}
	u = *(*float64)(unsafe.Add(b, uint32(a)+848))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto f
	}
g:
	bh = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bm
	Fn1565(m, a+864, a+384, a+368, a+352)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
b:
	bU = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if bU == 0 {
		goto n
	}
	s = 2
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = s
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = s
	bn = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bo
	f = a + 16
	g = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if g < 6 {
		goto h
	}
	if g&2147483519 == 67 {
		goto h
	}
	bY = *(*float64)(unsafe.Add(b, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bY) != 0) != 0 {
		h = f
		goto o
	}
h:
	h = a
o:
	bp = *(*int64)(unsafe.Add(b, uint32(h)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(h)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bq
p:
	m.G0 = a + 1008
	return
a:
	return
c:
	bb = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bg
	Fn1565(m, a+864, a+64, a+48, a+32)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
i:
	Fn2501(m, 42, 68376)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2501(m, 42, 68376)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ay = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = az
	Fn783(m, a+864, a, a+336)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(l4)+8)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(l4))) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aD
	Fn2612(m, a+992, a+320, 68512, 1293056)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = e
	aE = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = aE
	if e == 0 {
		goto i
	}
	if e != 7 {
		goto q
	}
	bX = *(*float64)(unsafe.Add(b, uint32(a)+960))
	if base.I32_trunc_sat_f64_u(bX) == 0 {
		goto i
	}
q:
	aF = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aI
	Fn2612(m, a+928, a+304, 103504, 1293128)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aM
	Fn1693(m, a+912, a+288, a+272)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if base.I32_wrap_i64(e) != 6 {
		goto r
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aO
	Fn1507(m, a+832, a+176)
	b = m.M
	r = *(*int64)(unsafe.Add(b, uint32(a)+840))
	if 1 < uint64(r+-1) {
		goto s
	}
	w = *(*float64)(unsafe.Add(b, uint32(a)+832))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) == 1 {
		goto j
	}
	goto c
l:
	ao = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ap
	Fn2612(m, a+880, a+576, 7544, 1477736)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = at
	au = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	av = *(*int64)(unsafe.Add(b, uint32(l5)))
	aw = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = au
	Fn1689(m, a+864, a+560, a+544, a+528, a+512)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
f:
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = af
	Fn2612(m, a+896, a+464, 7544, 1292984)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	al = *(*int64)(unsafe.Add(b, uint32(l5)))
	am = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ak
	Fn1689(m, a+864, a+448, a+432, a+416, a+400)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto b
m:
	if q == 0 {
		goto g
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ad
	bC = Fn2487(m, a+480)
	b = m.M
	if bC == 0 {
		goto g
	}
	goto f
r:
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = a2
	Fn2612(m, a+880, a+256, 7544, 1477808)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	a8 = *(*int64)(unsafe.Add(b, uint32(l5)))
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = a7
	Fn1689(m, a+864, a+240, a+224, a+208, a+192)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto b
j:
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aS
	Fn2612(m, a+896, a+144, 7544, 1293200)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	aY = *(*int64)(unsafe.Add(b, uint32(l5)))
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aX
	Fn1689(m, a+864, a+128, a+112, a+96, a+80)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
s:
	if r == 0 {
		goto c
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aQ
	bL = Fn2487(m, a+160)
	b = m.M
	if bL == 0 {
		goto c
	}
	goto j
n:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto p
}
func Fn872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, g, D, ak, i, al, am, an, ao, ap, aq, ar, as, at, au, av int64
	var aw, E, F, G, H, o, ax, ay, az, I, aA, aB, aC, aD, aE, aF int64
	var aG, aH, aI, aJ, aK, J, K, L, N, aL, aM, p, aN, aO, aP, aQ int64
	var aR, aS, O, l, aT, P, Q, aU, aV, q, aW, e, aX, aY, aZ, a0 int64
	var a1, a2, a3, a4, r, a5, a6, a7, a8, a9, ba, R, s, bb, bc, h int64
	var S int64
	var bd, b, be, d, T, bf, t, bg, n, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, U, br, bs, bt, bu, bv, bw, bx, by, bz, u, bA, V int32
	var W, v, w, bB, bC, bD, bE, bF, X, bG, bH, bI, Y, bJ, Z, aa int32
	var bK, bL, ab, x, ac, bM, bN, ad, bO, ae, af, bP, bQ, y, bR, bS int32
	var ag, j, z, f, bT, bU, bV, bW, A, ah, ai, k, bX, aj, B, C float64
	_, _ = bh, bD
	c = 0
	bd = m.G0
	b = bd - 656
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	d = be + l1
	ag = *(*float64)(unsafe.Add(a, uint32(d)+3944))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3952)))
	if T != 7 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(ag) == 0 {
		goto o
	}
n:
	bf = *(*int32)(unsafe.Add(a, _consts[15]))
	j = base.F64_convert_i32_u(l1)
	z = ag
	t = T
	g = 0
j:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = z
	D = base.I64_extend_i32_u(t) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = D
	ak = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = D
	Fn2612(m, b+496, b+448, 87784, 1246256)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+496))
	i = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if i == 1 {
		goto p
	}
	n = base.I32_trunc_sat_f64_u(f)
	bh = base.B2i32(i&4294967295 != 1)
	if i&4294967295 != 1 {
		goto q
	}
	if base.B2i32(n == 0)|base.B2i32(n&-5 == 11) != 0 {
		goto d
	}
q:
	if i&4294967295 != 1 {
		goto r
	}
	if n&-2 == 22 {
		goto f
	}
r:
	if i&4294967295 != 1 {
		goto b
	}
	if n != 24 {
		goto b
	}
s:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	Fn2612(m, b+496, b+240, 87936, 1246904)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	Fn2612(m, b+496, b+224, 69344, 1246976)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	Fn850(m, b+496, l1, b+208)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
b:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aM
	Fn2612(m, b+496, b+192, 87840, 1247048)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = p
	A = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = A
	u = base.I32_wrap_i64(p)
	if u != 7 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(A) == 0 {
		goto u
	}
t:
	if u == 0 {
		goto v
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ
	Fn1531(m, b+496, b+176, 4488, b+160, 1247120, 1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = j
	*(*uint8)(unsafe.Add(a, uint32(d)+3952)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(d)+3944)) = A
	if 2 < uint32(u) {
		s = g
		goto g
	}
	h = g
e:
	C = *(*float64)(unsafe.Add(a, uint32(d)+3944))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3952)))
	if y != 7 {
		z = C
		t = y
		g = h
		goto j
	}
	if base.I32_trunc_sat_f64_u(C) != 0 {
		z = C
		t = y
		g = h
		goto j
	}
o:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	m.G0 = b + 656
	return
v:
	Fn2501(m, 42, 67560)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn2501(m, 42, 67560)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aq
	Fn2612(m, b+624, b+400, 87936, 1246328)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if bk != 7 {
		goto x
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(bT) == 0 {
		goto b
	}
x:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = as
	Fn2612(m, b+608, b+384, 87936, 1246400)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = au
	Fn2612(m, b+592, b+368, 99552, 1246472)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if bn != 7 {
		goto y
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.I32_trunc_sat_f64_u(bU) == 0 {
		goto b
	}
y:
	av = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aw
	Fn2612(m, b+496, b+352, 87936, 1246544)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = E
	Fn2612(m, b+496, b+336, 99552, 1246616)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = G
	Fn2612(m, b+560, b+320, 99568, 1246688)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = o
	ax = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ax
	if o != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = 0
	goto b
d:
	al = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ao
	Fn506(m, b+496, l1, float64(8), b+432, b+416)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
p:
	if base.F64_eq(f, float64(15)) != 0 {
		goto d
	}
	if base.F64_eq(f, float64(0)) != 0 {
		goto d
	}
	if base.F64_eq(f, float64(11)) != 0 {
		goto d
	}
	if base.F64_eq(f, float64(23)) != 0 {
		goto f
	}
	if base.F64_eq(f, float64(22)) != 0 {
		goto f
	}
	if base.F64_eq(f, float64(24)) != 0 {
		goto s
	}
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 2
	bV = *(*float64)(unsafe.Add(a, uint32(b)+576))
	U = base.B2i32(o != 7) | base.B2i32(base.I32_trunc_sat_f64_u(bV) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(U)
	if U != 1 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = az
	Fn2612(m, b+496, b+304, 99432, 1246760)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = I
	aA = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aA
	if base.I32_wrap_i64(I) != 1 {
		goto A
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aC
B:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
	bW = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_add(bW, float64(1))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if bt == 0 {
		goto C
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aI
	Fn1531(m, b+496, b+272, 99432, b+256, 1246832, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
A:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aE
	Fn989(m, b+496, b+288)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto B
C:
	Fn2501(m, 42, 67560)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bN = 0
	ad = *(*int32)(unsafe.Add(a, _consts[18]))
	if ad == bN {
		goto k
	}
	if uint32(l1) < uint32(ad) {
		goto D
	}
	bO = *(*int32)(unsafe.Add(a, _consts[19]))
	ae = int32(uint32(l1) >> 5)
	af = bO + ae&134217472 + ae&224
	bb = *(*int64)(unsafe.Add(a, uint32(af)))
	bc = *(*int64)(unsafe.Add(a, uint32(af)+16))
	if bb&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bc^-1) == 0 {
		goto k
	}
D:
	bP = *(*int32)(unsafe.Add(a, _consts[20]))
	bQ = 1
	*(*uint8)(unsafe.Add(a, uint32(bP+int32(uint32(l1)>>9)))) = uint8(bQ)
k:
	h = s
	goto e
u:
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aS
	ah = *(*float64)(unsafe.Add(a, uint32(d)+3944))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3952)))
	if V != 7 {
		goto E
	}
	if base.I32_trunc_sat_f64_u(ah) == 0 {
		h = g
		goto e
	}
E:
	ai = *(*float64)(unsafe.Add(a, uint32(l2)))
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	W = base.I32_wrap_i64(O)
	k = ah
	v = V
	w = base.B2i32(g == 6)
l:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = j
	l = base.I64_extend_i32_u(v) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = l
	aT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	Fn2612(m, b+496, b+144, 87808, 1247192)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = P
	aU = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aV
	Fn2612(m, b+496, b+128, 4488, 1247264)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = q
	aW = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aW
	bX = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if w&1 != 0 {
		goto F
	}
	bD = Fn2579(m, bf+597, l1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
F:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	aX = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	Fn863(m, b+496, b+112, l1, b+96, b+80, b+64)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if l != 1 {
		goto G
	}
	if O != 1 {
		goto c
	}
	if base.F64_ne(k, ai) != 0 {
		goto c
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = j
	bH = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+3952)) = uint8(bH)
	*(*int64)(unsafe.Add(a, uint32(d)+3944)) = 0
	s = 6
	goto g
m:
	ac = base.I32_wrap_i64(r)
	if ac == 0 {
		goto w
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
	Fn1531(m, b+496, b+16, 4488, b, 1248416, 1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = j
	*(*uint8)(unsafe.Add(a, uint32(d)+3952)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(d)+3944)) = aj
	R = 6
	if uint32(ac) <= 2 {
		h = R
		goto e
	}
	s = R
	goto g
H:
	h = 6
	goto e
c:
	aj = *(*float64)(unsafe.Add(a, uint32(b)+528))
	r = int64(*(*uint32)(unsafe.Add(a, uint32(b)+536)))
	if r != 7 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(aj) != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = j
	*(*uint8)(unsafe.Add(a, uint32(d)+3952)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(d)+3944)) = bX
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto i
	}
	bI = 0
	Y = *(*int32)(unsafe.Add(a, _consts[18]))
	if Y == bI {
		goto i
	}
	if uint32(l1) < uint32(Y) {
		goto I
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[19]))
	Z = int32(uint32(l1) >> 5)
	aa = bJ + Z&134217472 + Z&224
	a5 = *(*int64)(unsafe.Add(a, uint32(aa)))
	a6 = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	if a5&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(a6^-1) == 0 {
		goto i
	}
I:
	bK = *(*int32)(unsafe.Add(a, _consts[20]))
	bL = 1
	*(*uint8)(unsafe.Add(a, uint32(bK+int32(uint32(l1)>>9)))) = uint8(bL)
i:
	B = *(*float64)(unsafe.Add(a, uint32(d)+3944))
	ab = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3952)))
	if x != 7 {
		k = B
		v = x
		w = ab
		goto l
	}
	if base.I32_trunc_sat_f64_u(B) != 0 {
		k = B
		v = x
		w = ab
		goto l
	}
	goto H
G:
	X = base.I32_wrap_i64(l)
	if X&127 != 67 {
		goto J
	}
	if W&-129 == 67 {
		goto K
	}
J:
	if X != W {
		goto c
	}
	if base.I32_trunc_sat_f64_u(k) == base.I32_trunc_sat_f64_u(ai) {
		goto h
	}
	goto c
K:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a4
	bG = Fn2594(m, b+48, b+32)
	a = m.M
	if bG == 0 {
		goto c
	}
	goto h
	goto h
}
func Fn937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, an, ao, ap, aq, ar, as, at, au, av, aw, C, ax, ay, az, aA int64
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, f, aL, u, D, aM, aN int64
	var g, E, aO, aP, aQ, aR, aS, aT, h, aU, v, F, aV, aW, w, aX int64
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int64
	var bu, bv, bw, bx, by, bz, G, i, H, I, bA, bB, bC, bD, bE, J int64
	var n, bF, bG, bH, bI, bJ, o, bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS, b, K, bT, bU, bV, bW, bX, bY, L, bZ, b0, N, b1, O, P int32
	var x, p, b2, b3, b4, b5, q, b6, b7, r, Q, R, S, T, b8, s int32
	var t, U, V, y, W, l, X, z, b9, ca, Y, cb, cc, Z, j, cd int32
	var ce, cf, aa, cg, ch, ci, cj, ck, cl, cm, ab, ac, cn, co, cp, ad int32
	var k, cq, cr, c, ae, A, cs, ct, cu, af, cv, cw, cx int32
	var ag, ah, cy, ai, cz, cA, aj, cB, e, cC, cD, ak, cE, B, cF, cG float64
	var cH, al, am float64
	_, _ = cn, co
	d = 0
	bS = m.G0
	b = bS - 848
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
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K != 5 {
		goto p
	}
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	Fn1140(m, b+832, b+32, b+16, b)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	m.G0 = b + 848
	return
p:
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aw
	Fn921(m, b+832, b+624, b+608)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(C+-1) {
		goto q
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+832))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto h
	}
i:
	N = b + 800
	b1 = 2
	O = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[2]))))
	x = O * 12
	p = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3])))
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	if uint32(b2) <= uint32(p) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3]))) = p + P
	b3 = *(*int32)(unsafe.Add(a, _consts[5]))
	b4 = 7
	*(*uint8)(unsafe.Add(a, uint32(b3+int32(uint32(p)>>4)))) = uint8(b4)
	q = p
s:
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_convert_i32_u(q)
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	r = b7 + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(b1)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(b6)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	Q = q + 16
	R = 2147483647
	if uint32(Q) < uint32(R) {
		goto t
	}
	S = R
u:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = S
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aK
	T = Fn2581(m, 64400)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 72
	ai = base.F64_convert_i32_u(T)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ai
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	t = T + s
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if U < 1 {
		goto v
	}
	cz = *(*float64)(unsafe.Add(a, uint32(l4)))
	V = base.I32_trunc_sat_f64_u(cz)
	y = s + V
	W = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	l = 0
	X = U
	z = s
w:
	if uint32(X) <= uint32(l) {
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(b9) <= uint32(l) {
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f = *(*int64)(unsafe.Add(a, uint32(z+ca)))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto x
	}
	g = 1
	e = base.F64_reinterpret_i64(f)
j:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = g
	E = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = E
	aO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	Fn1090(m, b+832, b+480, b+464)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.F64_eq(cC, float64(0)) != 0 {
		goto k
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aT
	if W != 72 {
		goto y
	}
	if g != 1 {
		goto f
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto l
	}
	j = base.I32_trunc_sat_f64_u(e)
z:
	if 2147483646 < uint32(j) {
		goto m
	}
	if base.F64_ne(e, base.F64_convert_i32_u(j)) != 0 {
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(cd) <= uint32(j) {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(ce) <= uint32(j) {
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h = *(*int64)(unsafe.Add(a, uint32(s+cf+j<<3)))
	if h == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(h) {
		goto A
	}
	w = 1
	B = base.F64_reinterpret_i64(h)
n:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = B
g:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if ck != 1 {
		goto B
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bi
	Fn1126(m, b+832, b+288, b+272, b+256)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
k:
	ab = l + 1
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if ab < ac {
		l = ab
		X = ac
		z = z + 8
		goto w
	}
v:
	cn = 8
	bp = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bp
	co = 0
	bq = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bq
	br = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = br
	bs = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bu
	bv = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bv
	bw = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bw
	Fn1121(m, b+832, b+240, b+224)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bx
	cF = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = cF
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ad != 33 {
		goto C
	}
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bz
	k = b + 672
	cq = 0
	cr = m.G0
	c = cr - 48
	m.G0 = c
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	cG = *(*float64)(unsafe.Add(a, uint32(b+208)))
	A = ae + base.I32_trunc_sat_f64_u(cG)
	cs = *(*int32)(unsafe.Add(a, uint32(A)))
	if cs == cq {
		goto D
	}
	ct = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if ct != 0 {
		goto E
	}
D:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = G
d:
	I = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = I
	bA = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bA
	af = base.I32_wrap_i64(I)
	if af == 33 {
		goto F
	}
	if af != 6 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665034322607079424
o:
	m.G0 = c + 48
	bD = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bE
	cv = Fn2593(m, b+192, 64280, 8)
	a = m.M
	am = base.F64_convert_i32_s(cv)
H:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = am
	J = 2
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = J
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = n
	bF = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	bH = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bJ
	Fn1689(m, b+736, b+176, b+160, b+144, b+128)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	bK = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bR
	Fn2439(m, b+832, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	cx = m.ExcPending
	if cx == 0 {
		goto e
	}
a:
	return
h:
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aE
	Fn1140(m, b+832, b+576, b+560, b+544)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if K&-129 != 67 {
		goto e
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aG
	aH = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aH
	aI = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aI
	Fn1121(m, b+832, b+528, b+512)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, _consts[33]))
	cy = *(*float64)(unsafe.Add(a, uint32(b)+832))
	L = bY + base.I32_trunc_sat_f64_u(cy)
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	b0 = bZ | 1
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(b0)
	goto e
q:
	if C == 0 {
		goto i
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ay
	bV = Fn2487(m, b+592)
	a = m.M
	if bV == 0 {
		goto i
	}
	goto h
r:
	b5 = Fn2503(m, P, 7)
	a = m.M
	q = b5
	goto s
t:
	S = Q
	goto u
b:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ai
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = D
	aM = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aM
	Fn1583(m, b+832, b+496, l)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+840))
	cB = *(*float64)(unsafe.Add(a, uint32(b)+832))
	g = aN
	e = cB
	goto j
x:
	if f&4398046511104 == 0 {
		goto I
	}
	Y = b + 832
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+840))
	cA = *(*float64)(unsafe.Add(a, uint32(b)+832))
	u = aL
	aj = cA
J:
	if base.I32_wrap_i64(u) != 0 {
		g = u
		e = aj
		goto j
	}
	goto b
I:
	u = int64(uint64(f)>>43) & 255
	aj = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto J
f:
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ba
	Fn1683(m, b+832, b+416, b+400)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bc
	goto g
y:
	if W&-129 != 67 {
		goto f
	}
	if g != 1 {
		goto f
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a4
	Fn1086(m, b+832, b+448, b+432)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a6
	goto g
l:
	if base.F64_gt(e, float64(0)) != 0 {
		goto K
	}
	Z = 0
L:
	j = Z
	goto z
K:
	Z = -1
	goto L
m:
	aX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a0
	Fn1683(m, b+720, b+384, b+368)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto g
c:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(V)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	aV = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aV
	Fn1583(m, b+832, b+352, j)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+840))
	cE = *(*float64)(unsafe.Add(a, uint32(b)+832))
	w = aW
	B = cE
	goto n
A:
	if h&4398046511104 == 0 {
		goto M
	}
	aa = b + 832
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	aU = *(*int64)(unsafe.Add(a, uint32(b)+840))
	cD = *(*float64)(unsafe.Add(a, uint32(b)+832))
	v = aU
	ak = cD
N:
	if base.I32_wrap_i64(v) != 0 {
		w = v
		B = ak
		goto n
	}
	goto c
M:
	v = int64(uint64(h)>>43) & 255
	ak = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto N
B:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bo
	Fn1126(m, b+832, b+336, b+320, b+304)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto k
C:
	if ad == 6 {
		goto O
	}
	al = float64(0)
P:
	am = al
	goto H
E:
	cu = *(*int32)(unsafe.Add(a, uint32(A)+4))
	i = *(*int64)(unsafe.Add(a, uint32(ae+cu)))
	if i == 0 {
		H = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = H
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = H
		goto d
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
		goto d
	}
	if i&4398046511104 != 0 {
		Fn2482(m, c+32, i)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto d
G:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665051914793123840
	goto o
F:
	bB = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bC
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	cH = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cH))
	goto o
O:
	al = float64(1)
	goto P
}
func Fn1098(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cr, c, y, a7, z, a8, r, a9, ba, cs, bb, R, ct, S, T, bc int32
	var J, bd, be, K, af, cu, ag, ah, cv, bf, s, ai, cw, bg, bh, g int32
	var aj, t, bi, bj, bk, i, bl, bm, f, bn, bo, U, cx, A, L, cy int32
	var cz, cA, ak, cB, V, al, B, cC, cD, cE, cF, cG, am, cH, cI, cJ int32
	var cK, bp, W, an, C, cL, cM, cN, cO, cP, D, N, cQ, cR, cS, ao int32
	var cT, X, ap, E, cU, cV, cW, cX, cY, aq, cZ, c0, c1, c2, O, bq int32
	var Y, e, c3, P, c4, br, d, h, c5, c6, c7, c8, bs, c9, da, db int32
	var bt, bu, b, u, dc, dd, de, df, bv, dg, dh, di, bw, bx, Z, ar int32
	var by, dj, dk, bz, bA, dl, dm, bB, as, at, au, av, aw, bC, bD, ax int32
	var ay, bE, az, aa, aA, aB, aC, aD, aE, v, bF, bG, bH, j, bI, aF int32
	var dn, do, dp, dq, bJ, dr, aG, bK, bL, ds, dt, bM, bN, du, dv, bO int32
	var aH, aI, aJ, aK, aL, bP, bQ, aM, aN, bR, aO, aP, aQ, aR, aS, aT int32
	var k, o, p, bS, aU, bT, dw int32
	var dx, dy, dz, dA, bU, dB, dC, dD, dE, dF, bV, aV, dG, dH, bW, bX int64
	var aW, bY, aX, bZ, b0, ab, b1, b2, b3, dI, dJ, dK, b4, aY, dL, dM int64
	var b5, b6, aZ, b7, a0, b8, b9, ac, ca, cb, cc, dN, cd, dO, dP, dQ int64
	var ce, dR, dS, dT, cf int64
	var dU, ad, dV, ae, q, cg, F, ch, Q, G, ci, cj, a1, l, ck, a2 float64
	var cl, cm, a3, dW, w, H, cn, a4, n, co, a5, cp, cq, a6, dX, x float64
	var I float64
	_, _, _, _, _, _, _, _, _, _ = cz, cH, cK, cR, cZ, c2, c3, c4, c5, dc
	cr = m.G0
	c = cr - 176
	m.G0 = c
	dx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	y = base.I32_wrap_i64(dx)
	if y&-129 != 67 {
		goto I
	}
	a7 = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	dU = *(*float64)(unsafe.Add(a, uint32(l1)))
	a8 = base.I32_trunc_sat_f64_u(dU)
	r = z + a8
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a9 != -1 {
		s = a9
		goto J
	}
	dy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = dz
	ba = c + 96
	ad = float64(0)
	cs = 0
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	dV = *(*float64)(unsafe.Add(a, uint32(ba)))
	R = bb + base.I32_trunc_sat_f64_u(dV)
	ct = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	T = *(*int32)(unsafe.Add(a, uint32(bb+(ct-S)+-4)))
	if T < cs {
		q = ad
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(R)))
	if -1 < bc {
		ah = bc
		goto q
	}
	dA = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	J = base.I32_wrap_i64(dA)
	if 83 <= J {
		goto K
	}
	K = 1
m:
	af = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if -1 < af {
		goto L
	}
	if T < S {
		q = ad
		goto f
	}
	ae = base.F64_floor(base.F64_div(base.F64_convert_i32_s(T-S), base.F64_convert_i32_u(K)))
	if base.F64_gt(ae, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(ae, float64(2.147483648e+09)) == 0 {
		goto r
	}
	ag = base.I32_trunc_sat_f64_s(ae)
M:
	if ag < 0 {
		q = ad
		goto f
	}
	ah = ag
q:
	q = base.F64_convert_i32_u(ah)
f:
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto s
	}
	bf = base.I32_trunc_sat_f64_s(q)
N:
	s = bf
J:
	cg = float64(6)
	if y != 67 {
		f = a7
		Q = cg
		goto g
	}
	if s < 1 {
		f = a7
		Q = cg
		goto g
	}
	ai = 0
O:
	bU = 1
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = bU
	*(*float64)(unsafe.Add(a, uint32(c)+144)) = base.F64_convert_i32_u(ai)
	dB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dD
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bU
	Fn1063(m, c+160, c+80, c+64)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto d
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)+160))
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto t
	}
	g = base.I32_trunc_sat_f64_s(F)
P:
	if g < 256 {
		goto Q
	}
	aj = 1
	ch = float64(12)
	switch g + -36 {
	case 0, 4, 5, 6, 7, 10, 11, 27, 55, 56, 57, 58, 87, 88, 89:
		i = aj
		goto a
	default:
	}
	if 5 <= uint32(g+-9) {
		goto R
	}
	bl = 2
S:
	if g&2147481600 == 55296 {
		f = aj
		Q = ch
		goto g
	}
	if bl == 0 {
		f = aj
		Q = ch
		goto g
	}
Q:
	bm = ai + 1
	if s != bm {
		ai = bm
		goto O
	}
	f = 0
	Q = float64(6)
g:
	G = base.F64_add(base.F64_mul(Q, base.F64_convert_i32_s(s)), float64(8))
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto u
	}
	U = base.I32_trunc_sat_f64_s(G)
T:
	if uint32(U) < 8193 {
		goto U
	}
	cx = m.G0
	A = cx - 32
	m.G0 = A
	L = U
v:
	cy = *(*int32)(unsafe.Add(a, _consts[18]))
	if cy != 0 {
		goto V
	}
	Fn2505(m)
	a = m.M
	goto v
I:
	Fn2501(m, 42, 45176)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if !(85 <= uint32(J)) {
		K = 2
		goto m
	}
	if !(87 <= uint32(J)) {
		K = 4
		goto m
	}
	if J == 90 {
		goto W
	}
	bd = 8
X:
	if J == 89 {
		goto Y
	}
	be = bd
Z:
	K = be
	goto m
W:
	bd = 4
	goto X
Y:
	be = 2
	goto Z
r:
	cu = Fn2490(m, ae)
	a = m.M
	ag = cu
	goto M
L:
	if af*K+S <= T {
		ah = af
		goto q
	}
	q = ad
	goto f
s:
	cv = Fn2490(m, q)
	a = m.M
	bf = cv
	goto N
d:
	return
t:
	if base.F64_lt(F, float64(0)) != 0 {
		goto aa
	}
	bg = 2147483647
ab:
	if base.F64_ne(F, F) != 0 {
		goto ac
	}
	bh = bg
ad:
	g = bh
	goto P
aa:
	bg = -2147483648
	goto ab
ac:
	bh = 0
	goto ad
a:
	bl = i
	goto S
R:
	t = 3
	if g&-18 == 44 {
		i = t
		goto a
	}
	if 8231 < g {
		goto ae
	}
	switch g + -32 {
	case 0, 1, 2, 3, 5, 6, 7, 26, 27, 30, 32, 64, 94, 128:
		i = t
		goto a
	case 4, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 28, 29, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 122, 123, 124, 125, 126, 127:
		goto h
	default:
	}
	if g == 5760 {
		i = t
		goto a
	}
h:
	if g&-2048 != 55296 {
		goto af
	}
	bj = 3
ag:
	if uint32(g+-8203) < 4294967285 {
		goto ah
	}
	bk = 3
ai:
	i = bk
	goto a
ae:
	if 8286 < g {
		goto aj
	}
	bi = g + -8232
	if 7 < uint32(bi) {
		goto h
	}
	if int32(1)<<(uint(bi)%32)&131 == 0 {
		goto h
	}
	i = t
	goto a
aj:
	if g == 8287 {
		i = t
		goto a
	}
	if g == 12288 {
		i = t
		goto a
	}
	if g == 65279 {
		i = t
		goto a
	}
	goto h
af:
	bj = 0
	goto ag
ah:
	bk = bj
	goto ai
u:
	if base.F64_lt(G, float64(0)) != 0 {
		goto ak
	}
	bn = 2147483647
al:
	if base.F64_ne(G, G) != 0 {
		goto am
	}
	bo = bn
an:
	U = bo
	goto T
ak:
	bn = -2147483648
	goto al
am:
	bo = 0
	goto an
i:
	bq = 2147483647
	if uint32(O) < uint32(bq) {
		goto ao
	}
	Y = bq
ap:
	if 1 <= s {
		goto aq
	}
	bT = 0
ar:
	if f != 0 {
		goto as
	}
	cf = 195
at:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cf
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(Y)
	*(*int32)(unsafe.Add(a, uint32(z+Y))) = bT
	m.G0 = c + 176
	return
U:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U+7)>>3))+uint32(_consts[34]))))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<1)+uint32(_consts[2]))))
	an = bp * 12
	C = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[3])))
	cL = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[4])))
	if uint32(cL) <= uint32(C) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[3]))) = C + W
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[5]))
	cO = 254
	*(*uint8)(unsafe.Add(a, uint32(cN+int32(uint32(C)>>4)))) = uint8(cO)
	if W == cM {
		O = C
		goto i
	}
	base.MemoryFill(m, z+C, int32(0), W)
	O = C
	goto i
av:
	O = am
	goto i
aw:
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(A+16))) = cI
	*(*int32)(unsafe.Add(a, uint32(A))) = L
	dI = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = int64(uint64(dI) >> 20)
	cJ = *(*int32)(unsafe.Add(a, _consts[37]))
	cK = Fn2475(m, cJ, 16784746, A)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = A + 32
	goto av
ax:
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[3]))) = B + V
	cD = *(*int32)(unsafe.Add(a, _consts[5]))
	cE = -2
	*(*uint8)(unsafe.Add(a, uint32(cD+int32(uint32(B)>>4)))) = uint8(cE)
	if V == 0 {
		am = B
		goto n
	}
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, cG+B, cF, V)
	am = B
	goto n
V:
	cz = 0
	dE = *(*int64)(unsafe.Add(a, _consts[38]))
	dF = *(*int64)(unsafe.Add(a, _consts[39]))
	bV = dE + dF
	aV = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	dG = *(*int64)(unsafe.Add(a, _consts[41]))
	if dG < 51 {
		aX = aV
		goto ay
	}
	dH = *(*int64)(unsafe.Add(a, _consts[42]))
	bW = dH << 1
	bX = 134217728
	if bW < bX {
		goto az
	}
	aW = bX
aA:
	if aV < aW {
		goto aB
	}
	bY = aV
aC:
	aX = bY
ay:
	bZ = 134217728
	b0 = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
	if uint64(b0) < uint64(bZ) {
		goto aD
	}
	ab = 0
aE:
	b1 = 1048576
	if uint64(b1) < uint64(ab) {
		goto aF
	}
	b2 = b1
aG:
	if uint64(ab) < uint64(aX) {
		goto aH
	}
	b3 = aX
aI:
	if bV < b3 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	Fn2524(m, bV)
	a = m.M
aJ:
	if uint32(L) < 8193 {
		goto aK
	}
	cA = Fn2525(m, L, 0)
	a = m.M
	am = cA
	goto n
az:
	aW = bW
	goto aA
aB:
	bY = aW
	goto aC
aD:
	ab = int64(uint64(bZ-b0) >> 2)
	goto aE
aF:
	b2 = ab
	goto aG
aH:
	b3 = b2
	goto aI
aK:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+7)>>3))+uint32(_consts[34]))))
	cB = Fn2523(m, ak)
	a = m.M
	if cB == 0 {
		goto aw
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[2]))))
	al = ak * 12
	B = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[3])))
	cC = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[4])))
	if uint32(cC) <= uint32(B) {
		L = V
		goto v
	}
	goto ax
au:
	cP = m.G0
	D = cP - 32
	m.G0 = D
	N = W
w:
	cQ = *(*int32)(unsafe.Add(a, _consts[18]))
	if cQ != 0 {
		goto aL
	}
	Fn2505(m)
	a = m.M
	goto w
aM:
	O = aq
	goto i
aN:
	cZ = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(D+16))) = c0
	*(*int32)(unsafe.Add(a, uint32(D))) = N
	dN = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = int64(uint64(dN) >> 20)
	c1 = *(*int32)(unsafe.Add(a, _consts[37]))
	c2 = Fn2475(m, c1, 16784746, D)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = D + 32
	goto aM
aO:
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[3]))) = E + X
	cV = *(*int32)(unsafe.Add(a, _consts[5]))
	cW = -2
	*(*uint8)(unsafe.Add(a, uint32(cV+int32(uint32(E)>>4)))) = uint8(cW)
	if X == 0 {
		aq = E
		goto o
	}
	cX = 0
	cY = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, cY+E, cX, X)
	aq = E
	goto o
aL:
	cR = 0
	dJ = *(*int64)(unsafe.Add(a, _consts[38]))
	dK = *(*int64)(unsafe.Add(a, _consts[39]))
	b4 = dJ + dK
	aY = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	dL = *(*int64)(unsafe.Add(a, _consts[41]))
	if dL < 51 {
		a0 = aY
		goto aP
	}
	dM = *(*int64)(unsafe.Add(a, _consts[42]))
	b5 = dM << 1
	b6 = 134217728
	if b5 < b6 {
		goto aQ
	}
	aZ = b6
aR:
	if aY < aZ {
		goto aS
	}
	b7 = aY
aT:
	a0 = b7
aP:
	b8 = 134217728
	b9 = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
	if uint64(b9) < uint64(b8) {
		goto aU
	}
	ac = 0
aV:
	ca = 1048576
	if uint64(ca) < uint64(ac) {
		goto aW
	}
	cb = ca
aX:
	if uint64(ac) < uint64(a0) {
		goto aY
	}
	cc = a0
aZ:
	if b4 < cc {
		goto a0
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	Fn2524(m, b4)
	a = m.M
a0:
	if uint32(N) < 8193 {
		goto a1
	}
	cS = Fn2525(m, N, 0)
	a = m.M
	aq = cS
	goto o
aQ:
	aZ = b5
	goto aR
aS:
	b7 = aZ
	goto aT
aU:
	ac = int64(uint64(b8-b9) >> 2)
	goto aV
aW:
	cb = ac
	goto aX
aY:
	cc = cb
	goto aZ
a1:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N+7)>>3))+uint32(_consts[34]))))
	cT = Fn2523(m, ao)
	a = m.M
	if cT == 0 {
		goto aN
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[2]))))
	ap = ao * 12
	E = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[3])))
	cU = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[4])))
	if uint32(cU) <= uint32(E) {
		N = X
		goto w
	}
	goto aO
ao:
	Y = O
	goto ap
aq:
	e = z + Y
	ci = base.F64_convert_i32_u(a8)
	c3 = base.B2i32(y != 195)
	P = y & 255
	c4 = base.B2i32(P == 67)
	br = 0
	d = br
	h = br
a2:
	c5 = base.B2i32(h < 0)
	if h < 0 {
		goto x
	}
	if y != 195 {
		goto x
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(r)))
	cj = base.F64_convert_i32_s(c6)
	if base.F64_lt(base.F64_convert_i32_u(h), cj) == 0 {
		a1 = cj
		goto y
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(r+h)+4)))
	w = base.F64_convert_i32_u(c7)
z:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		H = w
		goto j
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		H = w
		goto j
	}
	b = base.I32_trunc_sat_f64_s(w)
a3:
	if b&-1024 != 55296 {
		goto p
	}
	u = h + 1
	if s <= u {
		goto p
	}
	dc = base.B2i32(h < -1)
	if h < -1 {
		goto A
	}
	if y != 195 {
		goto A
	}
	dd = *(*int32)(unsafe.Add(a, uint32(r)))
	cn = base.F64_convert_i32_s(dd)
	if base.F64_lt(base.F64_convert_i32_u(u), cn) == 0 {
		a4 = cn
		goto B
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(r+u)+4)))
	x = base.F64_convert_i32_u(de)
C:
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		I = x
		goto k
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		I = x
		goto k
	}
	Z = base.I32_trunc_sat_f64_s(x)
a4:
	if Z&-1024 != 56320 {
		goto p
	}
	if f == 0 {
		goto a5
	}
	ar = 1
	*(*uint16)(unsafe.Add(a, uint32(e+d<<(uint(ar)%32))+4)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(e+(d+ar)<<(uint(ar)%32))+4)) = uint16(Z)
	o = d + 2
	p = u
e:
	bS = p + 1
	if bS < p {
		goto a6
	}
	aU = bS
a7:
	if aU < s {
		d = o
		h = aU
		goto a2
	}
	bT = o
	goto ar
j:
	if base.F64_lt(H, float64(0)) != 0 {
		goto a8
	}
	bt = 2147483647
a9:
	if base.F64_ne(H, H) != 0 {
		goto ba
	}
	bu = bt
bb:
	b = bu
	goto a3
bc:
	cd = 1
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = cd
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = base.F64_convert_i32_s(h)
	dO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dP = *(*int64)(unsafe.Add(a, uint32(l1)))
	dQ = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = dQ
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cd
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = dP
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = dO
	Fn1063(m, c+160, c+48, c+32)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto d
	}
	dW = *(*float64)(unsafe.Add(a, uint32(c)+160))
	w = dW
	goto z
bd:
	Fn2501(m, 42, 45216)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	l = base.F64_convert_i32_s(h)
	if h < 0 {
		goto D
	}
	if base.F64_gt(a1, l) == 0 {
		goto D
	}
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) != 0 {
		a3 = l
		goto E
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		bs = 0
		goto be
	}
	ck = float64(4.294967296e+09)
	a2 = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), ck)), l)
	if base.F64_lt(a2, float64(0)) != 0 {
		goto bf
	}
	cl = a2
bg:
	bs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cl))
be:
	a3 = base.F64_convert_i32_s(bs)
E:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(z+base.I32_trunc_sat_f64_u(base.F64_add(a3, ci)))+4)))
	w = base.F64_convert_i32_u(c9)
	goto z
x:
	if P == 67 {
		goto bc
	}
	if P != 195 {
		goto bd
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(r)))
	a1 = base.F64_convert_i32_s(c8)
	goto y
D:
	cm = math.Float64frombits(uint64(0x7ff8000000000000))
	if h < 0 {
		H = cm
		goto j
	}
	if base.F64_le(a1, l) != 0 {
		H = cm
		goto j
	}
	a3 = l
	goto E
bf:
	cl = base.F64_add(a2, ck)
	goto bg
a8:
	bt = -2147483648
	goto a9
ba:
	bu = 0
	goto bb
p:
	if h != 0 {
		goto F
	}
	if 4294967285 < uint32(b+-58) {
		goto bh
	}
	if uint32(b&-33+-91) < 4294967270 {
		goto F
	}
bh:
	if f == 0 {
		goto bi
	}
	by = e + d<<1
	dj = 92
	*(*uint16)(unsafe.Add(a, uint32(by)+4)) = uint16(dj)
	dk = base.B2i32(b < 256)
	if b < 256 {
		goto bj
	}
	bz = 117
bk:
	*(*uint16)(unsafe.Add(a, uint32(by+6))) = uint16(bz)
	as = dk
bl:
	if as != 0 {
		goto bm
	}
	at = 3
bn:
	au = at << 2
	av = b >> (uint(au) % 32) & 15
	if uint32(av) < 10 {
		goto bo
	}
	aw = av + 87
bp:
	bC = d + 2
	if f == 0 {
		goto bq
	}
	*(*uint16)(unsafe.Add(a, uint32(e+bC<<1)+4)) = uint16(aw)
br:
	bD = at + -1
	ax = b >> (uint(bD<<2) % 32) & 15
	if uint32(ax) < 10 {
		goto bs
	}
	ay = ax + 87
bt:
	bE = d + 3
	if f != 0 {
		goto bu
	}
	*(*uint8)(unsafe.Add(a, uint32(e+bE)+4)) = uint8(ay)
bv:
	az = d + 4
	aa = 0
	if bD != 0 {
		goto bw
	}
	o = az
	p = aa
	goto e
k:
	if base.F64_lt(I, float64(0)) != 0 {
		goto bx
	}
	bw = 2147483647
by:
	if base.F64_ne(I, I) != 0 {
		goto bz
	}
	bx = bw
bA:
	Z = bx
	goto a4
bB:
	ce = 1
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = ce
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = base.F64_convert_i32_s(u)
	dR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dS = *(*int64)(unsafe.Add(a, uint32(l1)))
	dT = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c))) = dT
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ce
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dS
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dR
	Fn1063(m, c+160, c+16, c)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto d
	}
	dX = *(*float64)(unsafe.Add(a, uint32(c)+160))
	x = dX
	goto C
bC:
	Fn2501(m, 42, 45216)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	n = base.F64_convert_i32_s(u)
	if h < -1 {
		goto G
	}
	if base.F64_gt(a4, n) == 0 {
		goto G
	}
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) != 0 {
		a6 = n
		goto H
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		bv = 0
		goto bD
	}
	co = float64(4.294967296e+09)
	a5 = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), co)), n)
	if base.F64_lt(a5, float64(0)) != 0 {
		goto bE
	}
	cp = a5
bF:
	bv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cp))
bD:
	a6 = base.F64_convert_i32_s(bv)
H:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(z+base.I32_trunc_sat_f64_u(base.F64_add(a6, ci)))+4)))
	x = base.F64_convert_i32_u(dg)
	goto C
A:
	if P == 67 {
		goto bB
	}
	if P != 195 {
		goto bC
	}
	df = *(*int32)(unsafe.Add(a, uint32(r)))
	a4 = base.F64_convert_i32_s(df)
	goto B
G:
	cq = math.Float64frombits(uint64(0x7ff8000000000000))
	if h < -1 {
		I = cq
		goto k
	}
	if base.F64_le(a4, n) != 0 {
		I = cq
		goto k
	}
	a6 = n
	goto H
bE:
	cp = base.F64_add(a5, co)
	goto bF
bx:
	bw = -2147483648
	goto by
bz:
	bx = 0
	goto bA
a5:
	*(*uint8)(unsafe.Add(a, uint32(e+d)+4)) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(e+(d+1))+4)) = uint8(Z)
	o = d + 2
	p = u
	goto e
F:
	switch b + -36 {
	case 0, 4, 5, 6, 7, 10, 11, 27, 55, 56, 57, 58, 87, 88, 89:
		j = 1
		goto b
	default:
	}
	if 5 <= uint32(b+-9) {
		goto bG
	}
	bI = 2
bH:
	switch bI + -1 {
	case 0:
		goto bI
	case 1:
		goto bJ
	case 2:
		goto bK
	default:
	}
	if f == 0 {
		goto bL
	}
	*(*uint16)(unsafe.Add(a, uint32(e+d<<1)+4)) = uint16(b)
bM:
	k = d + 1
c:
	o = k
	p = h
	goto e
bi:
	bA = e + d
	dl = 92
	*(*uint8)(unsafe.Add(a, uint32(bA)+4)) = uint8(dl)
	dm = base.B2i32(b < 256)
	if b < 256 {
		goto bN
	}
	bB = 117
bO:
	*(*uint8)(unsafe.Add(a, uint32(bA+5))) = uint8(bB)
	as = dm
	goto bl
bj:
	bz = 120
	goto bk
bN:
	bB = 120
	goto bO
bm:
	at = 1
	goto bn
bo:
	aw = av | 48
	goto bp
bq:
	*(*uint8)(unsafe.Add(a, uint32(e+bC)+4)) = uint8(aw)
	goto br
bs:
	ay = ax | 48
	goto bt
bu:
	*(*uint16)(unsafe.Add(a, uint32(e+bE<<1)+4)) = uint16(ay)
	goto bv
bw:
	aA = b >> (uint(au+24) % 32) & 15
	if uint32(aA) < 10 {
		goto bP
	}
	aB = aA + 87
bQ:
	if f != 0 {
		goto bR
	}
	*(*uint8)(unsafe.Add(a, uint32(e+az)+4)) = uint8(aB)
bS:
	aC = d + 5
	if as == 0 {
		goto bT
	}
	o = aC
	p = aa
	goto e
bP:
	aB = aA | 48
	goto bQ
bR:
	*(*uint16)(unsafe.Add(a, uint32(e+az<<1)+4)) = uint16(aB)
	goto bS
bT:
	aD = b >> (uint((au+20)&24) % 32) & 15
	if uint32(aD) < 10 {
		goto bU
	}
	aE = aD + 87
bV:
	if f != 0 {
		goto bW
	}
	*(*uint8)(unsafe.Add(a, uint32(e+aC)+4)) = uint8(aE)
	o = d + 6
	p = aa
	goto e
bU:
	aE = aD | 48
	goto bV
bW:
	*(*uint16)(unsafe.Add(a, uint32(e+aC<<1)+4)) = uint16(aE)
	o = d + 6
	p = aa
	goto e
bK:
	if f == 0 {
		goto bX
	}
	bL = e + d<<1
	ds = 92
	*(*uint16)(unsafe.Add(a, uint32(bL)+4)) = uint16(ds)
	dt = base.B2i32(b < 256)
	if b < 256 {
		goto bY
	}
	bM = 117
bZ:
	*(*uint16)(unsafe.Add(a, uint32(bL+6))) = uint16(bM)
	aH = dt
b0:
	if aH != 0 {
		goto b1
	}
	aI = 3
b2:
	aJ = aI << 2
	aK = b >> (uint(aJ) % 32) & 15
	if uint32(aK) < 10 {
		goto b3
	}
	aL = aK + 87
b4:
	bP = d + 2
	if f == 0 {
		goto b5
	}
	*(*uint16)(unsafe.Add(a, uint32(e+bP<<1)+4)) = uint16(aL)
b6:
	bQ = aI + -1
	aM = b >> (uint(bQ<<2) % 32) & 15
	if uint32(aM) < 10 {
		goto b7
	}
	aN = aM + 87
b8:
	bR = d + 3
	if f != 0 {
		goto b9
	}
	*(*uint8)(unsafe.Add(a, uint32(e+bR)+4)) = uint8(aN)
ca:
	aO = d + 4
	if bQ != 0 {
		goto cb
	}
	k = aO
	goto c
bJ:
	if f == 0 {
		goto cc
	}
	dp = 92
	*(*uint16)(unsafe.Add(a, uint32(e+d<<1)+4)) = uint16(dp)
cd:
	bJ = b + -9
	if 3 < uint32(bJ) {
		aG = 114
		goto ce
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bJ<<2)+uint32(_consts[43])))
	aG = dr
ce:
	bK = d + 1
	if f == 0 {
		goto cf
	}
	*(*uint16)(unsafe.Add(a, uint32(e+bK<<1)+4)) = uint16(aG)
	k = d + 2
	goto c
bI:
	if f == 0 {
		goto cg
	}
	aF = 1
	dn = 92
	*(*uint16)(unsafe.Add(a, uint32(e+d<<(uint(aF)%32))+4)) = uint16(dn)
	*(*uint16)(unsafe.Add(a, uint32(e+(d+aF)<<(uint(aF)%32))+4)) = uint16(b)
	k = d + 2
	goto c
b:
	bI = j
	goto bH
bG:
	v = 3
	if b&-18 == 44 {
		j = v
		goto b
	}
	if 8231 < b {
		goto ch
	}
	switch b + -32 {
	case 0, 1, 2, 3, 5, 6, 7, 26, 27, 30, 32, 64, 94, 128:
		j = v
		goto b
	case 4, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 28, 29, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 122, 123, 124, 125, 126, 127:
		goto l
	default:
	}
	if b == 5760 {
		j = v
		goto b
	}
l:
	if b&-2048 != 55296 {
		goto ci
	}
	bG = 3
cj:
	if uint32(b+-8203) < 4294967285 {
		goto ck
	}
	bH = 3
cl:
	j = bH
	goto b
ch:
	if 8286 < b {
		goto cm
	}
	bF = b + -8232
	if 7 < uint32(bF) {
		goto l
	}
	if int32(1)<<(uint(bF)%32)&131 == 0 {
		goto l
	}
	j = v
	goto b
cm:
	if b == 8287 {
		j = v
		goto b
	}
	if b == 12288 {
		j = v
		goto b
	}
	if b == 65279 {
		j = v
		goto b
	}
	goto l
ci:
	bG = 0
	goto cj
ck:
	bH = bG
	goto cl
cg:
	do = 92
	*(*uint8)(unsafe.Add(a, uint32(e+d)+4)) = uint8(do)
	*(*uint8)(unsafe.Add(a, uint32(e+(d+1))+4)) = uint8(b)
	k = d + 2
	goto c
cc:
	dq = 92
	*(*uint8)(unsafe.Add(a, uint32(e+d)+4)) = uint8(dq)
	goto cd
cf:
	*(*uint8)(unsafe.Add(a, uint32(e+bK)+4)) = uint8(aG)
	k = d + 2
	goto c
bX:
	bN = e + d
	du = 92
	*(*uint8)(unsafe.Add(a, uint32(bN)+4)) = uint8(du)
	dv = base.B2i32(b < 256)
	if b < 256 {
		goto cn
	}
	bO = 117
co:
	*(*uint8)(unsafe.Add(a, uint32(bN+5))) = uint8(bO)
	aH = dv
	goto b0
bY:
	bM = 120
	goto bZ
cn:
	bO = 120
	goto co
b1:
	aI = 1
	goto b2
b3:
	aL = aK | 48
	goto b4
b5:
	*(*uint8)(unsafe.Add(a, uint32(e+bP)+4)) = uint8(aL)
	goto b6
b7:
	aN = aM | 48
	goto b8
b9:
	*(*uint16)(unsafe.Add(a, uint32(e+bR<<1)+4)) = uint16(aN)
	goto ca
cb:
	aP = b >> (uint(aJ+24) % 32) & 15
	if uint32(aP) < 10 {
		goto cp
	}
	aQ = aP + 87
cq:
	if f != 0 {
		goto cr
	}
	*(*uint8)(unsafe.Add(a, uint32(e+aO)+4)) = uint8(aQ)
cs:
	aR = d + 5
	if aH == 0 {
		goto ct
	}
	k = aR
	goto c
cp:
	aQ = aP | 48
	goto cq
cr:
	*(*uint16)(unsafe.Add(a, uint32(e+aO<<1)+4)) = uint16(aQ)
	goto cs
ct:
	aS = b >> (uint((aJ+20)&24) % 32) & 15
	if uint32(aS) < 10 {
		goto cu
	}
	aT = aS + 87
cv:
	if f != 0 {
		goto cw
	}
	*(*uint8)(unsafe.Add(a, uint32(e+aR)+4)) = uint8(aT)
	k = d + 6
	goto c
cu:
	aT = aS | 48
	goto cv
cw:
	*(*uint16)(unsafe.Add(a, uint32(e+aR<<1)+4)) = uint16(aT)
	k = d + 6
	goto c
bL:
	*(*uint8)(unsafe.Add(a, uint32(e+d)+4)) = uint8(b)
	goto bM
a6:
	aU = 2147483647
	goto a7
as:
	cf = 67
	goto at
}
func Fn1173(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, bn, b, F, aq, c, v, ar, L, as, N, O, at, bo, au, av int32
	var X, P, bp, bq, br, bs, h, aw, ax, Q, ay, bt, G, az, w, bu int32
	var bv, bw, aA, bx, by, aB, Y, bz, i, aC, j, aD, e, bA, bB, aE int32
	var bC, bD, H, bE, bF, bG, aF, bH, aG, k, bI, bJ, aH, aI, Z, d int32
	var x, bK, bL, bM, aJ, bN, bO, bP, aK, aL, bQ, R, bR, aM, aa, aN int32
	var aO, aP, bS, aQ, I, bT, bU, bV, aR, bW, bX, bY, aS, bZ, b0, aT int32
	var b1, S, b2, aU, ab, aV, aW, aX, b3, aY, b4, aZ, a0, b5, b6, b7 int32
	var T, a1, ac, l, a2, b8, b9, ca, cb, n, cc, ad, o, a3, cd, ce int64
	var cf, cg, p, ch, ci, cj, y, a4, ck, cl, cm, ae, q, cn, f, r int64
	var a5, z, a6, co, a7, af, s, cp, A, t, a8, cq, cr, cs, a9, ct int64
	var cu, cv, cw, ba, cx, cy, U, cz, J, cA, bb, bc, bd, cB, cC, be int64
	var cD, cE, cF, bf int64
	var cG, cH, V, ag, cI, B, bg, ah, ai, cJ, C, aj, cK, D, bh, bi float64
	var u, ak, cL, g, bj, al, am, an, cM, E, bk, cN, W, bl, ao, ap float64
	var bm float64
	_, _, _, _ = bQ, bR, b1, b2
	K = 0
	T = 0
	bn = m.G0
	b = bn - 544
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = T
	a1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a1
	cG = *(*float64)(unsafe.Add(a, _consts[44]))
	F = base.I32_trunc_sat_f64_u(cG)
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(F)
	cH = *(*float64)(unsafe.Add(a, _consts[45]))
	aq = base.I32_trunc_sat_f64_u(cH)
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(aq)
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	v = c + aq
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if K < ar {
		goto C
	}
	L = K
D:
	as = 4
	if as < L {
		goto E
	}
	N = as
F:
	if 16777217 <= L {
		goto G
	}
	O = N << 3
	at = O + 16
	if uint32(at) < 8193 {
		goto H
	}
	bo = Fn2503(m, at, 72)
	a = m.M
	h = bo
m:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = ax + h
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = N
	ay = h + 16
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(Q))) = K
	if O == aw {
		goto I
	}
	base.MemoryFill(m, ax+ay, int32(0), O)
I:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(h)
	bt = *(*int32)(unsafe.Add(a, uint32(v)))
	if bt == 0 {
		goto J
	}
	G = K
	V = float64(0)
K:
	if -1 < G {
		w = G
		goto L
	}
	if base.F64_gt(V, float64(0)) != 0 {
		goto M
	}
	az = 0
N:
	w = az
L:
	if 2147483646 < uint32(w) {
		goto n
	}
	if base.F64_ne(V, base.F64_convert_i32_u(w)) != 0 {
		goto n
	}
	ag = float64(0)
	ac = 0
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(bu) <= uint32(w) {
		B = ag
		n = ac
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(bv) <= uint32(w) {
		B = ag
		n = ac
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+bw+w<<3)))
	if l == 0 {
		B = ag
		n = ac
		goto d
	}
	if 18444492273895866367 < uint64(l) {
		goto O
	}
	B = base.F64_reinterpret_i64(l)
	n = 1
d:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	cc = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cc
	Fn2586(m, b+528, h, b+288)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aB = G + 1
	if aB < G {
		goto P
	}
	Y = aB
Q:
	bg = base.F64_convert_i32_s(Y)
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if base.F64_lt(bg, base.F64_convert_i32_u(bz)) != 0 {
		G = Y
		V = bg
		goto K
	}
J:
	i = c + F
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if aC == 0 {
		goto o
	}
	j = c + h
	aD = aC
	ah = float64(0)
	e = 0
R:
	if e == 2147483647 {
		goto p
	}
	if base.F64_ne(ah, base.F64_convert_i32_u(e)) != 0 {
		goto p
	}
	ai = float64(0)
	ad = 0
	if uint32(aD) <= uint32(e) {
		C = ai
		p = ad
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(bA) <= uint32(e) {
		C = ai
		p = ad
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	o = *(*int64)(unsafe.Add(a, uint32(c+bB+e<<3)))
	if o == 0 {
		C = ai
		p = ad
		goto e
	}
	if 18444492273895866367 < uint64(o) {
		goto S
	}
	C = base.F64_reinterpret_i64(o)
	p = 1
e:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	ch = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cj
	bD = Fn2594(m, b+240, b+224)
	a = m.M
	if bD == 0 {
		goto b
	}
	H = e + 2
	if H == 2147483647 {
		goto T
	}
	aj = float64(0)
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bE) <= uint32(H) {
		D = aj
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(bF) <= uint32(H) {
		D = aj
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	y = *(*int64)(unsafe.Add(a, uint32(c+bG+H<<3)))
	if y == 0 {
		D = aj
		goto f
	}
	if 18444492273895866367 < uint64(y) {
		goto U
	}
	D = base.F64_reinterpret_i64(y)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 72
	aG = base.I32_trunc_sat_f64_u(D)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(aG)
	k = c + aG
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	bh = base.F64_convert_i32_u(bI)
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	bi = base.F64_convert_i32_u(bJ)
	if base.F64_lt(bh, bi) != 0 {
		goto V
	}
	u = bi
W:
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto q
	}
	Z = base.I32_trunc_sat_f64_s(u)
X:
	if Z < 2 {
		goto c
	}
	d = 0
	x = c
Y:
	ak = float64(0)
	ae = 0
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(bK) <= uint32(d) {
		g = ak
		f = ae
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(bL) <= uint32(d) {
		g = ak
		f = ae
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	q = *(*int64)(unsafe.Add(a, uint32(x+bM)))
	if q == 0 {
		g = ak
		f = ae
		goto g
	}
	if 18444492273895866367 < uint64(q) {
		goto Z
	}
	g = base.F64_reinterpret_i64(q)
	f = 1
g:
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(bN) <= uint32(d) {
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(bO) <= uint32(d) {
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	r = *(*int64)(unsafe.Add(a, uint32(x+bP)))
	if r == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(r) {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = r
j:
	z = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a6
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	co = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = co
	bj = *(*float64)(unsafe.Add(a, uint32(b)+432))
	aL = Fn2607(m, b+176, b+160)
	a = m.M
	if aL != 2 {
		aQ = aL
		goto r
	}
	bQ = base.B2i32(base.I32_wrap_i64(z) == 2)
	if base.I32_wrap_i64(z) == 2 {
		goto ab
	}
	al = bj
ac:
	R = base.I32_wrap_i64(f)
	bR = base.B2i32(R == 2)
	if R == 2 {
		goto ad
	}
	am = g
ae:
	if base.I32_wrap_i64(z) == 2 {
		goto af
	}
	a7 = z
ag:
	aM = base.I32_wrap_i64(a7)
	if R == 2 {
		goto ah
	}
	aa = R
ai:
	if aa&-129 != 67 {
		goto s
	}
	if aM != 1 {
		goto s
	}
	if base.F64_ne(al, float64(0)) != 0 {
		goto c
	}
	aN = base.I32_trunc_sat_f64_u(am)
	if aN != 0 {
		aP = aN
		goto t
	}
u:
	I = d + 1
	if d == 2147483646 {
		goto aj
	}
	an = float64(0)
	af = 0
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(bT) <= uint32(I) {
		E = an
		A = af
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(bU) <= uint32(I) {
		E = an
		A = af
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	s = *(*int64)(unsafe.Add(a, uint32(x+bV+8)))
	if s == 0 {
		E = an
		A = af
		goto h
	}
	if 18444492273895866367 < uint64(s) {
		goto ak
	}
	E = base.F64_reinterpret_i64(s)
	A = 1
h:
	bW = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(bW) <= uint32(I) {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(bX) <= uint32(I) {
		goto k
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	t = *(*int64)(unsafe.Add(a, uint32(x+bY+8)))
	if t == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(t) {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = t
l:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cy
	W = E
	U = A
am:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	cz = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cz
	J = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	cA = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cA
	bl = *(*float64)(unsafe.Add(a, uint32(b)+432))
	aT = Fn2607(m, b+80, b+64)
	a = m.M
	if aT != 2 {
		aY = aT
		goto v
	}
	b1 = base.B2i32(base.I32_wrap_i64(J) == 2)
	if base.I32_wrap_i64(J) == 2 {
		goto an
	}
	ao = bl
ao:
	S = base.I32_wrap_i64(U)
	b2 = base.B2i32(S == 2)
	if S == 2 {
		goto ap
	}
	ap = W
aq:
	if base.I32_wrap_i64(J) == 2 {
		goto ar
	}
	bb = J
as:
	aU = base.I32_wrap_i64(bb)
	if S == 2 {
		goto at
	}
	ab = S
au:
	if ab&-129 != 67 {
		goto w
	}
	if aU != 1 {
		goto w
	}
	if base.F64_ne(ao, float64(0)) != 0 {
		goto b
	}
	aV = base.I32_trunc_sat_f64_u(ap)
	if aV != 0 {
		aX = aV
		goto x
	}
y:
	if d+3 < Z {
		d = d + 2
		x = x + 16
		goto Y
	}
c:
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bc
	bd = 4673760046885109760
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	Fn1174(m, b, b+48)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	L = ar
	goto D
E:
	N = L
	goto F
G:
	Fn2571(m, base.I64_extend_i32_u(N))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O+23)>>3))+uint32(_consts[34]))))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[2]))))
	X = au * 12
	P = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3])))
	bp = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4])))
	if !(uint32(bp) <= uint32(P)) {
		*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3]))) = P + av
		bq = *(*int32)(unsafe.Add(a, _consts[5]))
		br = 72
		*(*uint8)(unsafe.Add(a, uint32(bq+int32(uint32(P)>>4)))) = uint8(br)
		h = P
		goto m
	}
	bs = Fn2503(m, av, 72)
	a = m.M
	h = bs
	goto m
M:
	az = -1
	goto N
z:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+536))
	cI = *(*float64)(unsafe.Add(a, uint32(b)+528))
	B = cI
	n = cb
	goto d
n:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = V
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a2
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a2
	ca = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ca
	Fn1121(m, b+528, b+320, b+304)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto z
O:
	if l&4398046511104 != 0 {
		aA = b + 528
		*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aA))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto z
	}
	B = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	n = int64(uint64(l)>>43) & 255
	goto d
a:
	return
P:
	Y = 2147483647
	goto Q
o:
	cB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cC
	Fn2586(m, b+528, F, b+32)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_s(l2)
	be = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	cD = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cD
	Fn2586(m, b+528, F, b+16)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cF
	Fn2586(m, b+528, F, b)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
	m.G0 = b + 544
	return
A:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+536))
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+528))
	C = cJ
	p = cg
	goto e
p:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ah
	a3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a3
	cd = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a3
	cf = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cf
	Fn1121(m, b+528, b+272, b+256)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto A
S:
	if o&4398046511104 != 0 {
		aE = b + 528
		*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto A
	}
	C = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	p = int64(uint64(o)>>43) & 255
	goto e
b:
	aZ = e + 3
	bm = base.F64_convert_i32_u(aZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(bm, base.F64_convert_i32_u(a0)) != 0 {
		aD = a0
		ah = bm
		e = aZ
		goto R
	}
	goto o
B:
	cK = *(*float64)(unsafe.Add(a, uint32(b)+528))
	D = cK
	goto f
T:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(H)
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a4
	ck = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a4
	cm = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cm
	Fn1121(m, b+528, b+208, b+192)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto B
U:
	if y&4398046511104 != 0 {
		aF = b + 528
		*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto B
	}
	D = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto f
q:
	if base.F64_lt(u, float64(0)) != 0 {
		goto av
	}
	aH = 2147483647
aw:
	if base.F64_ne(u, u) != 0 {
		goto ax
	}
	aI = aH
ay:
	Z = aI
	goto X
V:
	u = bh
	goto W
av:
	aH = -2147483648
	goto aw
ax:
	aI = 0
	goto ay
Z:
	if q&4398046511104 != 0 {
		aJ = b + 528
		*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aJ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		cn = *(*int64)(unsafe.Add(a, uint32(b)+536))
		cL = *(*float64)(unsafe.Add(a, uint32(b)+528))
		g = cL
		f = cn
		goto g
	}
	g = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	f = int64(uint64(q)>>43) & 255
	goto g
i:
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a5
	goto j
aa:
	if r&4398046511104 != 0 {
		aK = b + 528
		*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto j
r:
	if aQ == 0 {
		goto c
	}
	goto u
ab:
	al = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bj))
	goto ac
ad:
	am = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(g))
	goto ae
af:
	a7 = 1
	goto ag
t:
	bS = *(*int32)(unsafe.Add(a, uint32(c+aP)))
	aQ = base.B2i32(bS == 0)
	goto r
s:
	if aa != 1 {
		goto c
	}
	if aM&-129 != 67 {
		goto c
	}
	if base.F64_ne(am, float64(0)) != 0 {
		goto c
	}
	aO = base.I32_trunc_sat_f64_u(al)
	if aO == 0 {
		goto u
	}
	aP = aO
	goto t
ah:
	aa = 1
	goto ai
k:
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ba
	goto l
aj:
	bk = base.F64_convert_i32_u(I)
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bk
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a8
	cq = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a8
	cs = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cs
	Fn1121(m, b+528, b+144, b+128)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bk
	a9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	ct = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+536))
	cN = *(*float64)(unsafe.Add(a, uint32(b)+528))
	Fn1121(m, b+432, b+112, b+96)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	W = cN
	U = cw
	goto am
ak:
	if s&4398046511104 != 0 {
		aR = b + 528
		*(*int64)(unsafe.Add(a, uint32(aR)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aR))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		cp = *(*int64)(unsafe.Add(a, uint32(b)+536))
		cM = *(*float64)(unsafe.Add(a, uint32(b)+528))
		E = cM
		A = cp
		goto h
	}
	E = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	A = int64(uint64(s)>>43) & 255
	goto h
al:
	if t&4398046511104 != 0 {
		aS = b + 528
		*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto l
v:
	if aY == 0 {
		goto b
	}
	goto y
an:
	ao = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bl))
	goto ao
ap:
	ap = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(W))
	goto aq
ar:
	bb = 1
	goto as
x:
	b3 = *(*int32)(unsafe.Add(a, uint32(c+aX)))
	aY = base.B2i32(b3 == 0)
	goto v
w:
	if ab != 1 {
		goto b
	}
	if aU&-129 != 67 {
		goto b
	}
	if base.F64_ne(ap, float64(0)) != 0 {
		goto b
	}
	aW = base.I32_trunc_sat_f64_u(ao)
	if aW == 0 {
		goto y
	}
	aX = aW
	goto x
at:
	ab = 1
	goto au
}
func Fn1199(m *base.Module) int32 {
	a := m.M
	var fy, fz, b, aD, fA, fB, by, fC, fD, fE, bz, fF, c, j, fG, bA int32
	var g, bB, fH, fI, H, bC, fJ, I, fK, fL, bD, bE, aE, bF, bG, bH int32
	var aF, aG, bI, fM, fN, fO, fP, fQ, bJ, bK, J, fR, fS, bL, bM, fT int32
	var bN, fU, fV, bO, h, n, fW, o, e, p, fX, bP, K, aH, aI, bQ int32
	var fY, fZ, aJ, aK, L, N, f0, f1, bR, bS, f2, bT, bU, bV, bW, f3 int32
	var bX, bY, q, f4, f5, aL, f6, f7, f8, O, P, f9, bZ, b0, b1, b2 int32
	var ga, gb, aM, gc, b3, b4, gd, ge, gf, b5, b6, b7, gg, b8, b9, gh int32
	var aN, r, ca, gi, cb, gj, gk, aO, gl, Q, gm, gn, aP, R, aQ, gp int32
	var gq, aR, cc, k, gr, aS, gs, gt, gu, S, T, gv, cd, ce, cf, cg int32
	var gw, gx, aT, gy, ch, ci, gz, gA, gB, cj, ck, cl, gC, cm, cn, v int32
	var gD, aU, gE, gF, gG, U, V, gH, co, cp, cq, cr, gI, gJ, aV, gK int32
	var cs, ct, gL, gM, gN, cu, cv, cw, gO, cx, cy, gP, gQ, gR, aW, aX int32
	var gS, cz, aY, gT, gU, gV, gW, w, gX, aZ, gY, gZ, g0, W, X, g1 int32
	var cA, cB, cC, cD, g2, g3, a0, g4, cE, cF, g5, g6, g7, cG, cH, cI int32
	var g8, cJ, cK, g9, Y, x, y, ha, a1, hb, hc, hd, Z, aa, he, cL int32
	var cM, cN, cO, hf, hg, a2, hh, cP, cQ, hi, hj, hk, cR, cS, cT, hl int32
	var cU, cV, z, hm, a3, hn, ho, hp, ab, ac, hq, cW, cX, cY, cZ, hr int32
	var hs, a4, ht, c0, c1, hu, hv, hw, c2, c3, c4, hx, c5, c6, A, hy int32
	var a5, hz, hA, hB, ad, ae, hC, c7, c8, c9, da, hD, hE, a6, hF, db int32
	var dc, hG, hH, hI, dd, de, df, hJ, dg, dh, B, hK, a7, hL, hM, hN int32
	var af, ag, hO, di, dj, dk, dl, hP, hQ, a8, hR, dm, dn, hS, hT, hU int32
	var do, dp, dq, hV, dr, ds, C, hW, a9, hX, hY, hZ, ah, ai, h0, dt int32
	var du, dv, dw, h1, h2, ba, h3, dx, dy, h4, h5, h6, dz, dA, dB, h7 int32
	var dC, dD, s, h8, bb, h9, ia, ib, aj, ak, ic, dE, dF, dG, dH, id int32
	var ie, bc, ig, dI, dJ, ih, ii, ij, dK, dL, dM, ik, dN, dO, D, il int32
	var bd, im, in, io, al, am, ip, dP, dQ, dR, dS, iq, ir, be, is, dT int32
	var dU, it, iu, iv, dV, dW, dX, iw, dY, dZ, t, ix, bf, iy, iz, iA int32
	var an, ao, iB, d0, d1, d2, d3, iC, iD, bg, iE, d4, d5, iF, iG, iH int32
	var d6, d7, d8, iI, d9, ea, E, iJ, bh, iK, iL, iM, ap, aq, iN, eb int32
	var ec, ed, ee, iO, iP, bi, iQ, ef, eg, iR, iS, iT, eh, ei, ej, iU int32
	var ek, el, iV, iW, iX, iY, iZ, i0, i1, i2, em, bj, i3, en, F, i4 int32
	var bk, i5, i6, i7, ar, as, i8, eo, ep, eq, er, i9, ja, bl, jb, es int32
	var et, jc, jd, je, eu, ev, ew, jf, ex, ey, jg, G, jh, bm, ji, jj int32
	var jk, at, au, jl, ez, eA, eB, eC, jm, jn, bn, jo, eD, eE, jp, jq int32
	var jr, eF, eG, eH, js, eI, eJ, eK, eL, eM, jt, u, ju, eN, jv, jw int32
	var jx, jy, jz, jA, l, jB, jC, bo, jD, jE, jF, jG, jH, jI, bp, i int32
	var jJ, jK, jL, jM, bq, jN, jO, jP, av, aw, jQ, eO, eP, eQ, eR, jR int32
	var jS, br, jT, eS, eT, jU, jV, jW, eU, eV, eW, jX, eX, eY, jY, jZ int32
	var j0, j1, j2, j3, j4, bs, ax, bt, j5, j6, bu, ay, az, j7, j8, bv int32
	var eZ, f, j9, bw, ka, kb, kc, aA, aB, kd, e0, e1, e2, e3, ke, kf int32
	var bx, kg, e4, e5, kh, ki, kj, e6, e7, e8, kk, e9, fa, d int32
	var fb, fc, fd, fe, ff, fg, fh, kl, km, fi, kn, ko, fj, kp, fk, fl int64
	var fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int64
	var kq, kr, ks, kt, ku, kv, kw, kx, ky, aC, kz, kA, kB, kC, kD, kE float64
	var kF, kG, fw, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT float64
	var kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9 float64
	var la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp float64
	var lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF float64
	var lG, lH, fx, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU float64
	var lV, lW float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fy, fB, fE, fG, fR, fS, fW, fX, f4, f8, gh, gi, gl, gu, gG, gP
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gS, g0, g9, hd, hp, hB, hN, hZ, ib, io, iA, iM, iX, i0, i3, i7
	_, _, _, _, _, _, _, _, _, _ = jg, jk, ju, jv, jy, jD, jG, jJ, jP, kc
	fy = 0
	fb = 0
	fz = m.G0
	b = fz - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fb
	aD = *(*int32)(unsafe.Add(a, _consts[46]))
	fA = *(*int32)(unsafe.Add(a, _consts[47]))
	if fA <= aD {
		goto I
	}
	kq = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(kq, float64(0)) != 0 {
		goto J
	}
	fB = 0
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	kr = *(*float64)(unsafe.Add(a, _consts[49]))
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(by+base.I32_trunc_sat_f64_u(kr)+aD<<1)+4)))
	c = fC
	j = by
K:
	fG = 0
	bA = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, _consts[51])) = 1
	*(*int64)(unsafe.Add(a, _consts[52])) = 0
	g = *(*int32)(unsafe.Add(a, _consts[53]))
	bB = Fn1600(m, c)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto b
	}
	if bB < 0 {
		goto L
	}
	fe = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fe
	ff = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fe
	fI = 0
	H = Fn1179(m, g, bB)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, _consts[50]))
	if bC&2 == fI {
		I = H
		goto h
	}
	if H < 1 {
		I = H
		goto h
	}
	fJ = Fn1178(m, g, H, base.B2i32(bC&144 == 0))
	a = m.M
	I = fJ
h:
	kt = *(*float64)(unsafe.Add(a, uint32(b+32)))
	if base.F64_ne(kt, float64(0)) != 0 {
		goto M
	}
	fK = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = I
	aG = fK
N:
	if aF != 1 {
		goto e
	}
	kv = *(*float64)(unsafe.Add(a, _consts[54]))
	bI = aG + base.I32_trunc_sat_f64_u(kv) + g<<3
	fM = *(*int32)(unsafe.Add(a, uint32(bI)))
	if fM != 0 {
		goto e
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if fN < 1114111 {
		goto e
	}
	fO = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = g
	fP = Fn1018(m, 3, fO)
	a = m.M
	J = fP
O:
	fg = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = fg
	fh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fh
	fR = 0
	kl = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kl
	fS = 8
	km = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = km
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fg
	kx = *(*float64)(unsafe.Add(a, _consts[52]))
	fi = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
	bL = Fn2607(m, b+16, b)
	a = m.M
	if bL != 2 {
		bN = bL
		goto P
	}
	if fi == 2 {
		goto i
	}
	if fi&4294967167 != 67 {
		goto i
	}
	bM = base.I32_trunc_sat_f64_u(kx)
	if bM == 0 {
		d = J
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(j+bM)))
	bN = base.B2i32(fT == 0)
P:
	if bN != 0 {
		d = J
		goto a
	}
i:
	fU = Fn1029(m, J)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto b
	}
	d = fU
a:
	m.G0 = b + 368
	return d
J:
	fE = 0
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	ks = *(*float64)(unsafe.Add(a, _consts[49]))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(bz+base.I32_trunc_sat_f64_u(ks)+aD)+4)))
	c = fF
	j = bz
	goto K
I:
	fc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fc
	fd = 4665412554607034368
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fc
	Fn1174(m, b, b+176)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
L:
	bO = 1
	h = int32(uint32(bA)>>7) & bO
	n = int32(uint32(bA)>>4) & bO
	if 8 < uint32(c+-49) {
		goto Q
	}
	fW = 0
	ky = *(*float64)(unsafe.Add(a, _consts[49]))
	o = j + base.I32_trunc_sat_f64_u(ky)
	aC = *(*float64)(unsafe.Add(a, _consts[48]))
	e = *(*int32)(unsafe.Add(a, _consts[46]))
	p = *(*int32)(unsafe.Add(a, _consts[47]))
	fX = base.B2i32(p <= e)
	if p <= e {
		N = -1
		goto j
	}
	bP = o + 4
	K = 0
	aH = e
	aI = e << 1
	bQ = -1
R:
	if base.F64_eq(aC, float64(0)) != 0 {
		goto S
	}
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(bP+aI))))
	aJ = fY
T:
	if uint32(aJ+-58) < 4294967286 {
		N = bQ
		goto j
	}
	aK = aH + 1
	*(*int32)(unsafe.Add(a, _consts[46])) = aK
	if K < 214748364 {
		goto U
	}
	L = K
V:
	if p != aK {
		K = L
		aH = aK
		aI = aI + 2
		bQ = L
		goto R
	}
	N = L
j:
	f0 = *(*int32)(unsafe.Add(a, _consts[55]))
	if f0 < N {
		goto W
	}
	f1 = 0
	bR = Fn1018(m, 5, f1)
	a = m.M
	kz = *(*float64)(unsafe.Add(a, _consts[56]))
	bS = j + bR*24 + base.I32_trunc_sat_f64_u(kz)
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = N
	f2 = *(*int32)(unsafe.Add(a, _consts[50]))
	bT = 1
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = int32(uint32(f2)>>(uint(bT)%32)) & bT
	d = bR
	goto a
M:
	fL = 0
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = Fn1179(m, g, I)
	a = m.M
	aE = Fn1181(m, g, bE, 1114111)
	a = m.M
	bF = aE << 3
	if bF == fL {
		goto X
	}
	ku = *(*float64)(unsafe.Add(a, _consts[54]))
	bG = bD + base.I32_trunc_sat_f64_u(ku)
	bH = 3
	base.MemoryCopy(m, bG+g<<(uint(bH)%32), bG+(bE+g)<<(uint(bH)%32), bF)
X:
	*(*int32)(unsafe.Add(a, _consts[53])) = aE + g
	aF = aE
	aG = bD
	goto N
e:
	fQ = 0
	bJ = Fn1018(m, 2, fQ)
	a = m.M
	kw = *(*float64)(unsafe.Add(a, _consts[56]))
	bK = aG + bJ*24 + base.I32_trunc_sat_f64_u(kw)
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = g
	J = bJ
	goto O
c:
	j9 = m.G0
	bw = j9 - 16
	m.G0 = bw
	ka = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if ka&2 != 0 {
		goto Y
	}
	kb = *(*int32)(unsafe.Add(a, _consts[0]))
	e8 = kb
Z:
	kk = 0
	e9 = Fn1018(m, 1, kk)
	a = m.M
	lW = *(*float64)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(e8+e9*24+base.I32_trunc_sat_f64_u(lW))+4)) = f
	fa = e9
aa:
	m.G0 = bw + 16
	d = fa
	goto a
k:
	if uint32(bs+-56) < 4294967288 {
		f = bU
		goto c
	}
	ax = e + 1
	*(*int32)(unsafe.Add(a, _consts[46])) = ax
	bt = bs + -48
	if p <= ax {
		f = bt
		goto c
	}
	if base.F64_ne(aC, float64(0)) != 0 {
		goto ab
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(o+ax)+4)))
	bu = j5
ac:
	if uint32(bu+-56) < 4294967288 {
		f = bt
		goto c
	}
	ay = e + 2
	*(*int32)(unsafe.Add(a, _consts[46])) = ay
	az = bu + bt<<3 + -48
	if p <= ay {
		f = az
		goto c
	}
	if base.F64_ne(aC, float64(0)) != 0 {
		goto ad
	}
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(o+ay)+4)))
	bv = j7
ae:
	if uint32(bv+-56) < 4294967288 {
		f = az
		goto c
	}
	eZ = bv + az<<3 + -48
	if 255 < uint32(eZ) {
		f = az
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = e + 3
	f = eZ
	goto c
af:
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+4)))
	bs = j4
	goto k
ag:
	fu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fu
	fv = 4673713867396743168
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fu
	Fn1174(m, b, b+64)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	fs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fs
	ft = 4673702872280465408
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fs
	Fn1174(m, b, b+112)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	fq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fq
	fr = 4673691877164187648
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fq
	Fn1174(m, b, b+96)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	fo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fo
	fp = 4673680882047909888
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fo
	Fn1174(m, b, b+80)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	fm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fm
	fn = 4673603916233965568
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fm
	Fn1174(m, b, b+128)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	fk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fk
	fl = 4673592921117687808
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fk
	Fn1174(m, b, b+48)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if c == 107 {
		goto am
	}
	if c != 48 {
		goto an
	}
	gh = 0
	aN = *(*int32)(unsafe.Add(a, _consts[46]))
	r = aN + 1
	*(*int32)(unsafe.Add(a, _consts[46])) = r
	ca = *(*int32)(unsafe.Add(a, _consts[47]))
	if ca <= r {
		goto f
	}
	gi = 0
	kE = *(*float64)(unsafe.Add(a, _consts[49]))
	cb = j + base.I32_trunc_sat_f64_u(kE)
	kF = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(kF, float64(0)) != 0 {
		goto ao
	}
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(cb+r<<1)+4)))
	aO = gj
ap:
	if 9 < uint32(aO+-48) {
		goto f
	}
	if n|h != 0 {
		goto ak
	}
	if 55 < uint32(aO) {
		goto f
	}
	gl = 0
	kG = *(*float64)(unsafe.Add(a, _consts[49]))
	Q = j + base.I32_trunc_sat_f64_u(kG)
	fw = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(fw, float64(0)) != 0 {
		goto aq
	}
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(Q+r<<1)+4)))
	aP = gm
ar:
	if uint32(aP+-56) < 4294967288 {
		k = 0
		goto g
	}
	R = aN + 2
	*(*int32)(unsafe.Add(a, _consts[46])) = R
	aQ = aP + -48
	if ca <= R {
		k = aQ
		goto g
	}
	if base.F64_ne(fw, float64(0)) != 0 {
		goto as
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(Q+R)+4)))
	aR = gp
at:
	if uint32(aR+-56) < 4294967288 {
		k = aQ
		goto g
	}
	cc = 3
	*(*int32)(unsafe.Add(a, _consts[46])) = aN + cc
	k = aR + aQ<<(uint(cc)%32) + -48
g:
	gr = m.G0
	aS = gr - 16
	m.G0 = aS
	gs = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if gs&2 != 0 {
		goto au
	}
	gt = *(*int32)(unsafe.Add(a, _consts[0]))
	cl = gt
av:
	gC = 0
	cm = Fn1018(m, 1, gC)
	a = m.M
	kK = *(*float64)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(cl+cm*24+base.I32_trunc_sat_f64_u(kK))+4)) = k
	cn = cm
aw:
	m.G0 = aS + 16
	d = cn
	goto a
S:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(bP+aH))))
	aJ = fZ
	goto T
U:
	L = K*10 + aJ + -48
	goto V
W:
	if n|h != 0 {
		goto al
	}
	bU = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = e
	if p <= e {
		f = bU
		goto c
	}
	if base.F64_eq(aC, float64(0)) != 0 {
		goto ax
	}
	bV = o + e<<1
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(bV)+4)))
	if 56 <= uint32(bW) {
		q = bW
		goto l
	}
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(bV)+4)))
	bs = f3
	goto k
l:
	f4 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = e + 1
	f5 = m.G0
	aL = f5 - 16
	m.G0 = aL
	f6 = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if f6&2 != 0 {
		goto ay
	}
	f7 = *(*int32)(unsafe.Add(a, _consts[0]))
	b7 = f7
az:
	gg = 0
	b8 = Fn1018(m, 1, gg)
	a = m.M
	kD = *(*float64)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b7+b8*24+base.I32_trunc_sat_f64_u(kD))+4)) = q
	b9 = b8
aA:
	m.G0 = aL + 16
	d = b9
	goto a
ax:
	bX = o + e
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+4)))
	if uint32(bY) < 56 {
		goto af
	}
	q = bY
	goto l
ay:
	f8 = 0
	O = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn1020(m, aL, 1)
	a = m.M
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	f9 = *(*int32)(unsafe.Add(a, _consts[53]))
	kA = *(*float64)(unsafe.Add(a, _consts[54]))
	bZ = f9<<3 + base.I32_trunc_sat_f64_u(kA)
	b0 = 2147483647
	if uint32(bZ) < uint32(b0) {
		goto aB
	}
	b1 = b0
aC:
	b2 = P + b1
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b2))) = q
	ga = 0
	gb = *(*int32)(unsafe.Add(a, _consts[53]))
	aM = 1
	*(*int32)(unsafe.Add(a, _consts[53])) = gb + aM
	gc = *(*int32)(unsafe.Add(a, _consts[50]))
	b3 = Fn1178(m, O, aM, base.B2i32(gc&144 == ga))
	a = m.M
	if aM < b3 {
		goto m
	}
	kB = *(*float64)(unsafe.Add(a, _consts[54]))
	b4 = P + base.I32_trunc_sat_f64_u(kB) + O<<3
	gd = *(*int32)(unsafe.Add(a, uint32(b4)))
	if gd != q {
		goto m
	}
	ge = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	if ge == q {
		goto aD
	}
m:
	gf = 0
	b5 = Fn1018(m, 2, gf)
	a = m.M
	kC = *(*float64)(unsafe.Add(a, _consts[56]))
	b6 = P + b5*24 + base.I32_trunc_sat_f64_u(kC)
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = O
	b9 = b5
	goto aA
aB:
	b1 = bZ
	goto aC
aD:
	*(*int32)(unsafe.Add(a, _consts[53])) = O
	b7 = P
	goto az
an:
	g9 = 0
	Y = *(*int32)(unsafe.Add(a, _consts[46]))
	x = Y + 1
	*(*int32)(unsafe.Add(a, _consts[46])) = x
	switch c + -99 {
	case 0:
		goto aE
	default:
	case 3:
		goto aF
	case 11:
		goto aG
	case 15:
		goto aH
	case 17:
		goto aI
	case 18:
		goto aJ
	case 19:
		goto aK
	case 21:
		goto aL
	}
	if n|h == 0 {
		u = Y
		goto aM
	}
	if h != 0 {
		goto aN
	}
	fx = base.F64_convert_i32_u(h)
aO:
	eM = b + 352
	*(*int64)(unsafe.Add(a, uint32(eM)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(eM))) = base.F64_convert_i32_u((base.B2i32(uint32(c+-123) < 3) | (base.B2i32(c == 93) | (base.B2i32(c == 91) | (base.B2i32(c&-2 == 40) | (base.B2i32(c == 63) | (base.B2i32(c == 43) | (base.B2i32(c&-5 == 42) | (base.B2i32(c == 36) | base.B2i32(c&-3 == 92))))))))) & 1)
	if c == 47 {
		goto n
	}
	lI = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_ne(lI, float64(0)) != 0 {
		goto n
	}
	if base.F64_eq(fx, float64(0)) != 0 {
		goto ag
	}
n:
	jt = *(*int32)(unsafe.Add(a, _consts[46]))
	u = jt + -1
aM:
	ju = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = u
	eN = *(*int32)(unsafe.Add(a, _consts[47]))
	if eN <= u {
		l = -1
		goto o
	}
	lJ = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(lJ, float64(0)) != 0 {
		goto aP
	}
	jv = 0
	jw = *(*int32)(unsafe.Add(a, _consts[0]))
	lK = *(*float64)(unsafe.Add(a, _consts[49]))
	jx = int32(*(*uint16)(unsafe.Add(a, uint32(jw+base.I32_trunc_sat_f64_u(lK)+u<<1)+4)))
	l = jx
o:
	*(*int32)(unsafe.Add(a, _consts[57])) = 1
	if l&-1024 != 55296 {
		i = l
		goto d
	}
	jB = 0
	jC = *(*int32)(unsafe.Add(a, _consts[50]))
	if jC&144 == jB {
		i = l
		goto d
	}
	bo = u + 1
	if eN <= bo {
		i = l
		goto d
	}
	lM = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(lM, float64(0)) != 0 {
		goto aQ
	}
	jD = 0
	jE = *(*int32)(unsafe.Add(a, _consts[0]))
	lN = *(*float64)(unsafe.Add(a, _consts[49]))
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(jE+base.I32_trunc_sat_f64_u(lN)+bo<<1)+4)))
	bp = jF
aR:
	if bp&64512 != 56320 {
		i = l
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = 2
	i = l<<10 + bp + -56613888
d:
	jJ = 0
	jK = *(*int32)(unsafe.Add(a, _consts[57]))
	jL = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[46])) = jK + jL
	jM = m.G0
	bq = jM - 16
	m.G0 = bq
	jN = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if jN&2 != 0 {
		goto aS
	}
	jO = *(*int32)(unsafe.Add(a, _consts[0]))
	eW = jO
aT:
	jX = 0
	eX = Fn1018(m, 1, jX)
	a = m.M
	lS = *(*float64)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(eW+eX*24+base.I32_trunc_sat_f64_u(lS))+4)) = i
	eY = eX
aU:
	m.G0 = bq + 16
	d = eY
	goto a
am:
	gP = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[46])) = gQ + 1
	kP = *(*float64)(unsafe.Add(a, _consts[58]))
	if base.F64_ne(kP, float64(0)) != 0 {
		goto p
	}
	if n != 0 {
		goto p
	}
	if h == 0 {
		goto aV
	}
p:
	Fn1200(m, b+320)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto b
	}
	aW = 1
	aX = Fn1018(m, 5, aW)
	a = m.M
	gS = 0
	kQ = *(*float64)(unsafe.Add(a, _consts[56]))
	cz = j + aX*24 + base.I32_trunc_sat_f64_u(kQ)
	kR = *(*float64)(unsafe.Add(a, _consts[59]))
	aY = base.I32_trunc_sat_f64_u(kR)
	gT = *(*int32)(unsafe.Add(a, uint32(j+aY)))
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = gT
	gU = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = int32(uint32(gU)>>(uint(aW)%32)) & aW
	kn = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ko
	Fn2586(m, b+352, aY, b+160)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_s(aX)
	fj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fj
	kp = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kp
	Fn2586(m, b+352, aY, b+144)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto b
	}
	d = aX
	goto a
f:
	v = 0
	gD = m.G0
	aU = gD - 16
	m.G0 = aU
	gE = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if gE&2 != 0 {
		goto aW
	}
	gF = *(*int32)(unsafe.Add(a, _consts[0]))
	cw = gF
aX:
	gO = 0
	cx = Fn1018(m, 1, gO)
	a = m.M
	kO = *(*float64)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(cw+cx*24+base.I32_trunc_sat_f64_u(kO))+4)) = v
	cy = cx
aY:
	m.G0 = aU + 16
	d = cy
	goto a
ao:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(cb+r)+4)))
	aO = gk
	goto ap
aq:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(Q+r)+4)))
	aP = gn
	goto ar
as:
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(Q+R<<1)+4)))
	aR = gq
	goto at
au:
	gu = 0
	S = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn1020(m, aS, 1)
	a = m.M
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	gv = *(*int32)(unsafe.Add(a, _consts[53]))
	kH = *(*float64)(unsafe.Add(a, _consts[54]))
	cd = gv<<3 + base.I32_trunc_sat_f64_u(kH)
	ce = 2147483647
	if uint32(cd) < uint32(ce) {
		goto aZ
	}
	cf = ce
a0:
	cg = T + cf
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(cg))) = k
	gw = 0
	gx = *(*int32)(unsafe.Add(a, _consts[53]))
	aT = 1
	*(*int32)(unsafe.Add(a, _consts[53])) = gx + aT
	gy = *(*int32)(unsafe.Add(a, _consts[50]))
	ch = Fn1178(m, S, aT, base.B2i32(gy&144 == gw))
	a = m.M
	if aT < ch {
		goto q
	}
	kI = *(*float64)(unsafe.Add(a, _consts[54]))
	ci = T + base.I32_trunc_sat_f64_u(kI) + S<<3
	gz = *(*int32)(unsafe.Add(a, uint32(ci)))
	if gz != k {
		goto q
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if gA == k {
		goto a1
	}
q:
	gB = 0
	cj = Fn1018(m, 2, gB)
	a = m.M
	kJ = *(*float64)(unsafe.Add(a, _consts[56]))
	ck = T + cj*24 + base.I32_trunc_sat_f64_u(kJ)
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = S
	cn = cj
	goto aw
aZ:
	cf = cd
	goto a0
a1:
	*(*int32)(unsafe.Add(a, _consts[53])) = S
	cl = T
	goto av
aW:
	gG = 0
	U = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn1020(m, aU, 1)
	a = m.M
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	gH = *(*int32)(unsafe.Add(a, _consts[53]))
	kL = *(*float64)(unsafe.Add(a, _consts[54]))
	co = gH<<3 + base.I32_trunc_sat_f64_u(kL)
	cp = 2147483647
	if uint32(co) < uint32(cp) {
		goto a2
	}
	cq = cp
a3:
	cr = V + cq
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(cr))) = v
	gI = 0
	gJ = *(*int32)(unsafe.Add(a, _consts[53]))
	aV = 1
	*(*int32)(unsafe.Add(a, _consts[53])) = gJ + aV
	gK = *(*int32)(unsafe.Add(a, _consts[50]))
	cs = Fn1178(m, U, aV, base.B2i32(gK&144 == gI))
	a = m.M
	if aV < cs {
		goto r
	}
	kM = *(*float64)(unsafe.Add(a, _consts[54]))
	ct = V + base.I32_trunc_sat_f64_u(kM) + U<<3
	gL = *(*int32)(unsafe.Add(a, uint32(ct)))
	if gL != v {
		goto r
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if gM == v {
		goto a4
	}
r:
	gN = 0
	cu = Fn1018(m, 2, gN)
	a = m.M
	kN = *(*float64)(unsafe.Add(a, _consts[56]))
	cv = V + cu*24 + base.I32_trunc_sat_f64_u(kN)
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = U
	cy = cu
	goto aY
a2:
	cq = co
	goto a3
a4:
	*(*int32)(unsafe.Add(a, _consts[53])) = U
	cw = V
	goto aX
aV:
	w = 107
	gX = m.G0
	aZ = gX - 16
	m.G0 = aZ
	gY = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if gY&2 != 0 {
		goto a5
	}
	gZ = *(*int32)(unsafe.Add(a, _consts[0]))
	cI = gZ
a6:
	g8 = 0
	cJ = Fn1018(m, 1, g8)
	a = m.M
	kV = *(*float64)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(cI+cJ*24+base.I32_trunc_sat_f64_u(kV))+4)) = w
	cK = cJ
a7:
	m.G0 = aZ + 16
	d = cK
	goto a
a5:
	g0 = 0
	W = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn1020(m, aZ, 1)
	a = m.M
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	g1 = *(*int32)(unsafe.Add(a, _consts[53]))
	kS = *(*float64)(unsafe.Add(a, _consts[54]))
	cA = g1<<3 + base.I32_trunc_sat_f64_u(kS)
	cB = 2147483647
	if uint32(cA) < uint32(cB) {
		goto a8
	}
	cC = cB
a9:
	cD = X + cC
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(cD))) = w
	g2 = 0
	g3 = *(*int32)(unsafe.Add(a, _consts[53]))
	a0 = 1
	*(*int32)(unsafe.Add(a, _consts[53])) = g3 + a0
	g4 = *(*int32)(unsafe.Add(a, _consts[50]))
	cE = Fn1178(m, W, a0, base.B2i32(g4&144 == g2))
	a = m.M
	if a0 < cE {
		goto s
	}
	kT = *(*float64)(unsafe.Add(a, _consts[54]))
	cF = X + base.I32_trunc_sat_f64_u(kT) + W<<3
	g5 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if g5 != w {
		goto s
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if g6 == w {
		goto ba
	}
s:
	g7 = 0
	cG = Fn1018(m, 2, g7)
	a = m.M
	kU = *(*float64)(unsafe.Add(a, _consts[56]))
	cH = X + cG*24 + base.I32_trunc_sat_f64_u(kU)
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = W
	cK = cG
	goto a7
a8:
	cC = cA
	goto a9
ba:
	*(*int32)(unsafe.Add(a, _consts[53])) = W
	cI = X
	goto a6
aE:
	iV = *(*int32)(unsafe.Add(a, _consts[47]))
	if iV <= x {
		goto t
	}
	iW = *(*int32)(unsafe.Add(a, _consts[47]))
	if iW <= x {
		em = -1
		goto u
	}
	lw = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(lw, float64(0)) != 0 {
		goto bb
	}
	iX = 0
	iY = *(*int32)(unsafe.Add(a, _consts[0]))
	lx = *(*float64)(unsafe.Add(a, _consts[49]))
	iZ = int32(*(*uint16)(unsafe.Add(a, uint32(iY+base.I32_trunc_sat_f64_u(lx)+x<<1)+4)))
	bj = iZ
bc:
	if uint32(bj&-33+-91) < 4294967270 {
		goto t
	}
	i3 = 0
	en = 2
	*(*int32)(unsafe.Add(a, _consts[46])) = Y + en
	F = bj & 31
	i4 = m.G0
	bk = i4 - 16
	m.G0 = bk
	i5 = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if i5&en != 0 {
		goto bd
	}
	i6 = *(*int32)(unsafe.Add(a, _consts[0]))
	ew = i6
be:
	jf = 0
	ex = Fn1018(m, 1, jf)
	a = m.M
	lC = *(*float64)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(ew+ex*24+base.I32_trunc_sat_f64_u(lC))+4)) = F
	ey = ex
bf:
	m.G0 = bk + 16
	d = ey
	goto a
aJ:
	t = Fn1597(m, 117)
	a = m.M
	if t < 0 {
		goto bg
	}
	ix = m.G0
	bf = ix - 16
	m.G0 = bf
	iy = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if iy&2 != 0 {
		goto bh
	}
	iz = *(*int32)(unsafe.Add(a, _consts[0]))
	d8 = iz
bi:
	iI = 0
	d9 = Fn1018(m, 1, iI)
	a = m.M
	lr = *(*float64)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(d8+d9*24+base.I32_trunc_sat_f64_u(lr))+4)) = t
	ea = d9
bj:
	m.G0 = bf + 16
	d = ea
	goto a
aL:
	s = Fn1597(m, 120)
	a = m.M
	if s < 0 {
		goto bk
	}
	h8 = m.G0
	bb = h8 - 16
	m.G0 = bb
	h9 = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if h9&2 != 0 {
		goto bl
	}
	ia = *(*int32)(unsafe.Add(a, _consts[0]))
	dM = ia
bm:
	ik = 0
	dN = Fn1018(m, 1, ik)
	a = m.M
	lj = *(*float64)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(dM+dN*24+base.I32_trunc_sat_f64_u(lj))+4)) = s
	dO = dN
bn:
	m.G0 = bb + 16
	d = dO
	goto a
aF:
	C = 12
	hW = m.G0
	a9 = hW - 16
	m.G0 = a9
	hX = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if hX&2 != 0 {
		goto bo
	}
	hY = *(*int32)(unsafe.Add(a, _consts[0]))
	dB = hY
bp:
	h7 = 0
	dC = Fn1018(m, 1, h7)
	a = m.M
	lf = *(*float64)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(dB+dC*24+base.I32_trunc_sat_f64_u(lf))+4)) = C
	dD = dC
bq:
	m.G0 = a9 + 16
	d = dD
	goto a
aK:
	B = 11
	hK = m.G0
	a7 = hK - 16
	m.G0 = a7
	hL = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if hL&2 != 0 {
		goto br
	}
	hM = *(*int32)(unsafe.Add(a, _consts[0]))
	dq = hM
bs:
	hV = 0
	dr = Fn1018(m, 1, hV)
	a = m.M
	lb = *(*float64)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(dq+dr*24+base.I32_trunc_sat_f64_u(lb))+4)) = B
	ds = dr
bt:
	m.G0 = a7 + 16
	d = ds
	goto a
aI:
	A = 9
	hy = m.G0
	a5 = hy - 16
	m.G0 = a5
	hz = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if hz&2 != 0 {
		goto bu
	}
	hA = *(*int32)(unsafe.Add(a, _consts[0]))
	df = hA
bv:
	hJ = 0
	dg = Fn1018(m, 1, hJ)
	a = m.M
	k7 = *(*float64)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(df+dg*24+base.I32_trunc_sat_f64_u(k7))+4)) = A
	dh = dg
bw:
	m.G0 = a5 + 16
	d = dh
	goto a
aH:
	z = 13
	hm = m.G0
	a3 = hm - 16
	m.G0 = a3
	hn = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if hn&2 != 0 {
		goto bx
	}
	ho = *(*int32)(unsafe.Add(a, _consts[0]))
	c4 = ho
by:
	hx = 0
	c5 = Fn1018(m, 1, hx)
	a = m.M
	k3 = *(*float64)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(c4+c5*24+base.I32_trunc_sat_f64_u(k3))+4)) = z
	c6 = c5
bz:
	m.G0 = a3 + 16
	d = c6
	goto a
aG:
	y = 10
	ha = m.G0
	a1 = ha - 16
	m.G0 = a1
	hb = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if hb&2 != 0 {
		goto bA
	}
	hc = *(*int32)(unsafe.Add(a, _consts[0]))
	cT = hc
bB:
	hl = 0
	cU = Fn1018(m, 1, hl)
	a = m.M
	kZ = *(*float64)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(cT+cU*24+base.I32_trunc_sat_f64_u(kZ))+4)) = y
	cV = cU
bC:
	m.G0 = a1 + 16
	d = cV
	goto a
bA:
	hd = 0
	Z = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn1020(m, a1, 1)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	he = *(*int32)(unsafe.Add(a, _consts[53]))
	kW = *(*float64)(unsafe.Add(a, _consts[54]))
	cL = he<<3 + base.I32_trunc_sat_f64_u(kW)
	cM = 2147483647
	if uint32(cL) < uint32(cM) {
		goto bD
	}
	cN = cM
bE:
	cO = aa + cN
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(cO))) = y
	hf = 0
	hg = *(*int32)(unsafe.Add(a, _consts[53]))
	a2 = 1
	*(*int32)(unsafe.Add(a, _consts[53])) = hg + a2
	hh = *(*int32)(unsafe.Add(a, _consts[50]))
	cP = Fn1178(m, Z, a2, base.B2i32(hh&144 == hf))
	a = m.M
	if a2 < cP {
		goto v
	}
	kX = *(*float64)(unsafe.Add(a, _consts[54]))
	cQ = aa + base.I32_trunc_sat_f64_u(kX) + Z<<3
	hi = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if hi != y {
		goto v
	}
	hj = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	if hj == y {
		goto bF
	}
v:
	hk = 0
	cR = Fn1018(m, 2, hk)
	a = m.M
	kY = *(*float64)(unsafe.Add(a, _consts[56]))
	cS = aa + cR*24 + base.I32_trunc_sat_f64_u(kY)
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = Z
	cV = cR
	goto bC
bD:
	cN = cL
	goto bE
bF:
	*(*int32)(unsafe.Add(a, _consts[53])) = Z
	cT = aa
	goto bB
bx:
	hp = 0
	ab = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn1020(m, a3, 1)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	hq = *(*int32)(unsafe.Add(a, _consts[53]))
	k0 = *(*float64)(unsafe.Add(a, _consts[54]))
	cW = hq<<3 + base.I32_trunc_sat_f64_u(k0)
	cX = 2147483647
	if uint32(cW) < uint32(cX) {
		goto bG
	}
	cY = cX
bH:
	cZ = ac + cY
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(cZ))) = z
	hr = 0
	hs = *(*int32)(unsafe.Add(a, _consts[53]))
	a4 = 1
	*(*int32)(unsafe.Add(a, _consts[53])) = hs + a4
	ht = *(*int32)(unsafe.Add(a, _consts[50]))
	c0 = Fn1178(m, ab, a4, base.B2i32(ht&144 == hr))
	a = m.M
	if a4 < c0 {
		goto w
	}
	k1 = *(*float64)(unsafe.Add(a, _consts[54]))
	c1 = ac + base.I32_trunc_sat_f64_u(k1) + ab<<3
	hu = *(*int32)(unsafe.Add(a, uint32(c1)))
	if hu != z {
		goto w
	}
	hv = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if hv == z {
		goto bI
	}
w:
	hw = 0
	c2 = Fn1018(m, 2, hw)
	a = m.M
	k2 = *(*float64)(unsafe.Add(a, _consts[56]))
	c3 = ac + c2*24 + base.I32_trunc_sat_f64_u(k2)
	*(*int32)(unsafe.Add(a, uint32(c3)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = ab
	c6 = c2
	goto bz
bG:
	cY = cW
	goto bH
bI:
	*(*int32)(unsafe.Add(a, _consts[53])) = ab
	c4 = ac
	goto by
bu:
	hB = 0
	ad = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn1020(m, a5, 1)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	hC = *(*int32)(unsafe.Add(a, _consts[53]))
	k4 = *(*float64)(unsafe.Add(a, _consts[54]))
	c7 = hC<<3 + base.I32_trunc_sat_f64_u(k4)
	c8 = 2147483647
	if uint32(c7) < uint32(c8) {
		goto bJ
	}
	c9 = c8
bK:
	da = ae + c9
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(da))) = A
	hD = 0
	hE = *(*int32)(unsafe.Add(a, _consts[53]))
	a6 = 1
	*(*int32)(unsafe.Add(a, _consts[53])) = hE + a6
	hF = *(*int32)(unsafe.Add(a, _consts[50]))
	db = Fn1178(m, ad, a6, base.B2i32(hF&144 == hD))
	a = m.M
	if a6 < db {
		goto x
	}
	k5 = *(*float64)(unsafe.Add(a, _consts[54]))
	dc = ae + base.I32_trunc_sat_f64_u(k5) + ad<<3
	hG = *(*int32)(unsafe.Add(a, uint32(dc)))
	if hG != A {
		goto x
	}
	hH = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	if hH == A {
		goto bL
	}
x:
	hI = 0
	dd = Fn1018(m, 2, hI)
	a = m.M
	k6 = *(*float64)(unsafe.Add(a, _consts[56]))
	de = ae + dd*24 + base.I32_trunc_sat_f64_u(k6)
	*(*int32)(unsafe.Add(a, uint32(de)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = ad
	dh = dd
	goto bw
bJ:
	c9 = c7
	goto bK
bL:
	*(*int32)(unsafe.Add(a, _consts[53])) = ad
	df = ae
	goto bv
br:
	hN = 0
	af = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn1020(m, a7, 1)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	hO = *(*int32)(unsafe.Add(a, _consts[53]))
	k8 = *(*float64)(unsafe.Add(a, _consts[54]))
	di = hO<<3 + base.I32_trunc_sat_f64_u(k8)
	dj = 2147483647
	if uint32(di) < uint32(dj) {
		goto bM
	}
	dk = dj
bN:
	dl = ag + dk
	*(*int32)(unsafe.Add(a, uint32(dl)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(dl))) = B
	hP = 0
	hQ = *(*int32)(unsafe.Add(a, _consts[53]))
	a8 = 1
	*(*int32)(unsafe.Add(a, _consts[53])) = hQ + a8
	hR = *(*int32)(unsafe.Add(a, _consts[50]))
	dm = Fn1178(m, af, a8, base.B2i32(hR&144 == hP))
	a = m.M
	if a8 < dm {
		goto y
	}
	k9 = *(*float64)(unsafe.Add(a, _consts[54]))
	dn = ag + base.I32_trunc_sat_f64_u(k9) + af<<3
	hS = *(*int32)(unsafe.Add(a, uint32(dn)))
	if hS != B {
		goto y
	}
	hT = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	if hT == B {
		goto bO
	}
y:
	hU = 0
	do = Fn1018(m, 2, hU)
	a = m.M
	la = *(*float64)(unsafe.Add(a, _consts[56]))
	dp = ag + do*24 + base.I32_trunc_sat_f64_u(la)
	*(*int32)(unsafe.Add(a, uint32(dp)+8)) = dm
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = af
	ds = do
	goto bt
bM:
	dk = di
	goto bN
bO:
	*(*int32)(unsafe.Add(a, _consts[53])) = af
	dq = ag
	goto bs
bo:
	hZ = 0
	ah = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn1020(m, a9, 1)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	h0 = *(*int32)(unsafe.Add(a, _consts[53]))
	lc = *(*float64)(unsafe.Add(a, _consts[54]))
	dt = h0<<3 + base.I32_trunc_sat_f64_u(lc)
	du = 2147483647
	if uint32(dt) < uint32(du) {
		goto bP
	}
	dv = du
bQ:
	dw = ai + dv
	*(*int32)(unsafe.Add(a, uint32(dw)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(dw))) = C
	h1 = 0
	h2 = *(*int32)(unsafe.Add(a, _consts[53]))
	ba = 1
	*(*int32)(unsafe.Add(a, _consts[53])) = h2 + ba
	h3 = *(*int32)(unsafe.Add(a, _consts[50]))
	dx = Fn1178(m, ah, ba, base.B2i32(h3&144 == h1))
	a = m.M
	if ba < dx {
		goto z
	}
	ld = *(*float64)(unsafe.Add(a, _consts[54]))
	dy = ai + base.I32_trunc_sat_f64_u(ld) + ah<<3
	h4 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if h4 != C {
		goto z
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	if h5 == C {
		goto bR
	}
z:
	h6 = 0
	dz = Fn1018(m, 2, h6)
	a = m.M
	le = *(*float64)(unsafe.Add(a, _consts[56]))
	dA = ai + dz*24 + base.I32_trunc_sat_f64_u(le)
	*(*int32)(unsafe.Add(a, uint32(dA)+8)) = dx
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = ah
	dD = dz
	goto bq
bP:
	dv = dt
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, _consts[53])) = ah
	dB = ai
	goto bp
bk:
	if n|h != 0 {
		goto aj
	}
	D = 120
	il = m.G0
	bd = il - 16
	m.G0 = bd
	im = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if im&2 != 0 {
		goto bS
	}
	in = *(*int32)(unsafe.Add(a, _consts[0]))
	dX = in
bT:
	iw = 0
	dY = Fn1018(m, 1, iw)
	a = m.M
	ln = *(*float64)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(dX+dY*24+base.I32_trunc_sat_f64_u(ln))+4)) = D
	dZ = dY
bU:
	m.G0 = bd + 16
	d = dZ
	goto a
bl:
	ib = 0
	aj = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn1020(m, bb, 1)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	ic = *(*int32)(unsafe.Add(a, _consts[53]))
	lg = *(*float64)(unsafe.Add(a, _consts[54]))
	dE = ic<<3 + base.I32_trunc_sat_f64_u(lg)
	dF = 2147483647
	if uint32(dE) < uint32(dF) {
		goto bV
	}
	dG = dF
bW:
	dH = ak + dG
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(dH))) = s
	id = 0
	ie = *(*int32)(unsafe.Add(a, _consts[53]))
	bc = 1
	*(*int32)(unsafe.Add(a, _consts[53])) = ie + bc
	ig = *(*int32)(unsafe.Add(a, _consts[50]))
	dI = Fn1178(m, aj, bc, base.B2i32(ig&144 == id))
	a = m.M
	if bc < dI {
		goto A
	}
	lh = *(*float64)(unsafe.Add(a, _consts[54]))
	dJ = ak + base.I32_trunc_sat_f64_u(lh) + aj<<3
	ih = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if ih != s {
		goto A
	}
	ii = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	if ii == s {
		goto bX
	}
A:
	ij = 0
	dK = Fn1018(m, 2, ij)
	a = m.M
	li = *(*float64)(unsafe.Add(a, _consts[56]))
	dL = ak + dK*24 + base.I32_trunc_sat_f64_u(li)
	*(*int32)(unsafe.Add(a, uint32(dL)+8)) = dI
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = aj
	dO = dK
	goto bn
bV:
	dG = dE
	goto bW
bX:
	*(*int32)(unsafe.Add(a, _consts[53])) = aj
	dM = ak
	goto bm
bS:
	io = 0
	al = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn1020(m, bd, 1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	ip = *(*int32)(unsafe.Add(a, _consts[53]))
	lk = *(*float64)(unsafe.Add(a, _consts[54]))
	dP = ip<<3 + base.I32_trunc_sat_f64_u(lk)
	dQ = 2147483647
	if uint32(dP) < uint32(dQ) {
		goto bY
	}
	dR = dQ
bZ:
	dS = am + dR
	*(*int32)(unsafe.Add(a, uint32(dS)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(dS))) = D
	iq = 0
	ir = *(*int32)(unsafe.Add(a, _consts[53]))
	be = 1
	*(*int32)(unsafe.Add(a, _consts[53])) = ir + be
	is = *(*int32)(unsafe.Add(a, _consts[50]))
	dT = Fn1178(m, al, be, base.B2i32(is&144 == iq))
	a = m.M
	if be < dT {
		goto B
	}
	ll = *(*float64)(unsafe.Add(a, _consts[54]))
	dU = am + base.I32_trunc_sat_f64_u(ll) + al<<3
	it = *(*int32)(unsafe.Add(a, uint32(dU)))
	if it != D {
		goto B
	}
	iu = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	if iu == D {
		goto b0
	}
B:
	iv = 0
	dV = Fn1018(m, 2, iv)
	a = m.M
	lm = *(*float64)(unsafe.Add(a, _consts[56]))
	dW = am + dV*24 + base.I32_trunc_sat_f64_u(lm)
	*(*int32)(unsafe.Add(a, uint32(dW)+8)) = dT
	*(*int32)(unsafe.Add(a, uint32(dW)+4)) = al
	dZ = dV
	goto bU
bY:
	dR = dP
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, _consts[53])) = al
	dX = am
	goto bT
bg:
	if n|h != 0 {
		goto ai
	}
	E = 117
	iJ = m.G0
	bh = iJ - 16
	m.G0 = bh
	iK = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if iK&2 != 0 {
		goto b1
	}
	iL = *(*int32)(unsafe.Add(a, _consts[0]))
	ej = iL
b2:
	iU = 0
	ek = Fn1018(m, 1, iU)
	a = m.M
	lv = *(*float64)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(ej+ek*24+base.I32_trunc_sat_f64_u(lv))+4)) = E
	el = ek
b3:
	m.G0 = bh + 16
	d = el
	goto a
bh:
	iA = 0
	an = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn1020(m, bf, 1)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	iB = *(*int32)(unsafe.Add(a, _consts[53]))
	lo = *(*float64)(unsafe.Add(a, _consts[54]))
	d0 = iB<<3 + base.I32_trunc_sat_f64_u(lo)
	d1 = 2147483647
	if uint32(d0) < uint32(d1) {
		goto b4
	}
	d2 = d1
b5:
	d3 = ao + d2
	*(*int32)(unsafe.Add(a, uint32(d3)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(d3))) = t
	iC = 0
	iD = *(*int32)(unsafe.Add(a, _consts[53]))
	bg = 1
	*(*int32)(unsafe.Add(a, _consts[53])) = iD + bg
	iE = *(*int32)(unsafe.Add(a, _consts[50]))
	d4 = Fn1178(m, an, bg, base.B2i32(iE&144 == iC))
	a = m.M
	if bg < d4 {
		goto C
	}
	lp = *(*float64)(unsafe.Add(a, _consts[54]))
	d5 = ao + base.I32_trunc_sat_f64_u(lp) + an<<3
	iF = *(*int32)(unsafe.Add(a, uint32(d5)))
	if iF != t {
		goto C
	}
	iG = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	if iG == t {
		goto b6
	}
C:
	iH = 0
	d6 = Fn1018(m, 2, iH)
	a = m.M
	lq = *(*float64)(unsafe.Add(a, _consts[56]))
	d7 = ao + d6*24 + base.I32_trunc_sat_f64_u(lq)
	*(*int32)(unsafe.Add(a, uint32(d7)+8)) = d4
	*(*int32)(unsafe.Add(a, uint32(d7)+4)) = an
	ea = d6
	goto bj
b4:
	d2 = d0
	goto b5
b6:
	*(*int32)(unsafe.Add(a, _consts[53])) = an
	d8 = ao
	goto bi
b1:
	iM = 0
	ap = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn1020(m, bh, 1)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	iN = *(*int32)(unsafe.Add(a, _consts[53]))
	ls = *(*float64)(unsafe.Add(a, _consts[54]))
	eb = iN<<3 + base.I32_trunc_sat_f64_u(ls)
	ec = 2147483647
	if uint32(eb) < uint32(ec) {
		goto b7
	}
	ed = ec
b8:
	ee = aq + ed
	*(*int32)(unsafe.Add(a, uint32(ee)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(ee))) = E
	iO = 0
	iP = *(*int32)(unsafe.Add(a, _consts[53]))
	bi = 1
	*(*int32)(unsafe.Add(a, _consts[53])) = iP + bi
	iQ = *(*int32)(unsafe.Add(a, _consts[50]))
	ef = Fn1178(m, ap, bi, base.B2i32(iQ&144 == iO))
	a = m.M
	if bi < ef {
		goto D
	}
	lt = *(*float64)(unsafe.Add(a, _consts[54]))
	eg = aq + base.I32_trunc_sat_f64_u(lt) + ap<<3
	iR = *(*int32)(unsafe.Add(a, uint32(eg)))
	if iR != E {
		goto D
	}
	iS = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	if iS == E {
		goto b9
	}
D:
	iT = 0
	eh = Fn1018(m, 2, iT)
	a = m.M
	lu = *(*float64)(unsafe.Add(a, _consts[56]))
	ei = aq + eh*24 + base.I32_trunc_sat_f64_u(lu)
	*(*int32)(unsafe.Add(a, uint32(ei)+8)) = ef
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = ap
	el = eh
	goto b3
b7:
	ed = eb
	goto b8
b9:
	*(*int32)(unsafe.Add(a, _consts[53])) = ap
	ej = aq
	goto b2
t:
	if n|h != 0 {
		goto ah
	}
	jg = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = Y
	G = 92
	jh = m.G0
	bm = jh - 16
	m.G0 = bm
	ji = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if ji&2 != 0 {
		goto ca
	}
	jj = *(*int32)(unsafe.Add(a, _consts[0]))
	eH = jj
cb:
	js = 0
	eI = Fn1018(m, 1, js)
	a = m.M
	lG = *(*float64)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(eH+eI*24+base.I32_trunc_sat_f64_u(lG))+4)) = G
	eJ = eI
cc:
	m.G0 = bm + 16
	d = eJ
	goto a
u:
	bj = em
	goto bc
bb:
	i0 = 0
	i1 = *(*int32)(unsafe.Add(a, _consts[0]))
	ly = *(*float64)(unsafe.Add(a, _consts[49]))
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(i1+base.I32_trunc_sat_f64_u(ly)+x)+4)))
	em = i2
	goto u
bd:
	i7 = 0
	ar = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn1020(m, bk, 1)
	a = m.M
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	i8 = *(*int32)(unsafe.Add(a, _consts[53]))
	lz = *(*float64)(unsafe.Add(a, _consts[54]))
	eo = i8<<3 + base.I32_trunc_sat_f64_u(lz)
	ep = 2147483647
	if uint32(eo) < uint32(ep) {
		goto cd
	}
	eq = ep
ce:
	er = as + eq
	*(*int32)(unsafe.Add(a, uint32(er)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(er))) = F
	i9 = 0
	ja = *(*int32)(unsafe.Add(a, _consts[53]))
	bl = 1
	*(*int32)(unsafe.Add(a, _consts[53])) = ja + bl
	jb = *(*int32)(unsafe.Add(a, _consts[50]))
	es = Fn1178(m, ar, bl, base.B2i32(jb&144 == i9))
	a = m.M
	if bl < es {
		goto E
	}
	lA = *(*float64)(unsafe.Add(a, _consts[54]))
	et = as + base.I32_trunc_sat_f64_u(lA) + ar<<3
	jc = *(*int32)(unsafe.Add(a, uint32(et)))
	if jc != F {
		goto E
	}
	jd = *(*int32)(unsafe.Add(a, uint32(et)+4))
	if jd == F {
		goto cf
	}
E:
	je = 0
	eu = Fn1018(m, 2, je)
	a = m.M
	lB = *(*float64)(unsafe.Add(a, _consts[56]))
	ev = as + eu*24 + base.I32_trunc_sat_f64_u(lB)
	*(*int32)(unsafe.Add(a, uint32(ev)+8)) = es
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = ar
	ey = eu
	goto bf
cd:
	eq = eo
	goto ce
cf:
	*(*int32)(unsafe.Add(a, _consts[53])) = ar
	ew = as
	goto be
ca:
	jk = 0
	at = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn1020(m, bm, 1)
	a = m.M
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	jl = *(*int32)(unsafe.Add(a, _consts[53]))
	lD = *(*float64)(unsafe.Add(a, _consts[54]))
	ez = jl<<3 + base.I32_trunc_sat_f64_u(lD)
	eA = 2147483647
	if uint32(ez) < uint32(eA) {
		goto cg
	}
	eB = eA
ch:
	eC = au + eB
	*(*int32)(unsafe.Add(a, uint32(eC)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(eC))) = G
	jm = 0
	jn = *(*int32)(unsafe.Add(a, _consts[53]))
	bn = 1
	*(*int32)(unsafe.Add(a, _consts[53])) = jn + bn
	jo = *(*int32)(unsafe.Add(a, _consts[50]))
	eD = Fn1178(m, at, bn, base.B2i32(jo&144 == jm))
	a = m.M
	if bn < eD {
		goto F
	}
	lE = *(*float64)(unsafe.Add(a, _consts[54]))
	eE = au + base.I32_trunc_sat_f64_u(lE) + at<<3
	jp = *(*int32)(unsafe.Add(a, uint32(eE)))
	if jp != G {
		goto F
	}
	jq = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	if jq == G {
		goto ci
	}
F:
	jr = 0
	eF = Fn1018(m, 2, jr)
	a = m.M
	lF = *(*float64)(unsafe.Add(a, _consts[56]))
	eG = au + eF*24 + base.I32_trunc_sat_f64_u(lF)
	*(*int32)(unsafe.Add(a, uint32(eG)+8)) = eD
	*(*int32)(unsafe.Add(a, uint32(eG)+4)) = at
	eJ = eF
	goto cc
cg:
	eB = ez
	goto ch
ci:
	*(*int32)(unsafe.Add(a, _consts[53])) = at
	eH = au
	goto cb
aN:
	eK = b + 352
	*(*int64)(unsafe.Add(a, uint32(eK)+8)) = 2
	eL = 3
	*(*float64)(unsafe.Add(a, uint32(eK))) = base.F64_convert_i32_u((base.B2i32(c == 126) | (base.B2i32(c == 96) | (base.B2i32(c == 94) | (base.B2i32(uint32(c+-58) < 7) | (base.B2i32(c == 46) | (base.B2i32(uint32(c+-36) < uint32(eL)) | base.B2i32(uint32(c+-42) < uint32(eL)) | base.B2i32(c&-3 == 33))))))) & 1)
	lH = *(*float64)(unsafe.Add(a, uint32(b)+352))
	fx = lH
	goto aO
aP:
	jy = 0
	jz = *(*int32)(unsafe.Add(a, _consts[0]))
	lL = *(*float64)(unsafe.Add(a, _consts[49]))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(jz+base.I32_trunc_sat_f64_u(lL)+u)+4)))
	l = jA
	goto o
aQ:
	jG = 0
	jH = *(*int32)(unsafe.Add(a, _consts[0]))
	lO = *(*float64)(unsafe.Add(a, _consts[49]))
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(jH+base.I32_trunc_sat_f64_u(lO)+bo)+4)))
	bp = jI
	goto aR
aS:
	jP = 0
	av = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn1020(m, bq, 1)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	jQ = *(*int32)(unsafe.Add(a, _consts[53]))
	lP = *(*float64)(unsafe.Add(a, _consts[54]))
	eO = jQ<<3 + base.I32_trunc_sat_f64_u(lP)
	eP = 2147483647
	if uint32(eO) < uint32(eP) {
		goto cj
	}
	eQ = eP
ck:
	eR = aw + eQ
	*(*int32)(unsafe.Add(a, uint32(eR)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(eR))) = i
	jR = 0
	jS = *(*int32)(unsafe.Add(a, _consts[53]))
	br = 1
	*(*int32)(unsafe.Add(a, _consts[53])) = jS + br
	jT = *(*int32)(unsafe.Add(a, _consts[50]))
	eS = Fn1178(m, av, br, base.B2i32(jT&144 == jR))
	a = m.M
	if br < eS {
		goto G
	}
	lQ = *(*float64)(unsafe.Add(a, _consts[54]))
	eT = aw + base.I32_trunc_sat_f64_u(lQ) + av<<3
	jU = *(*int32)(unsafe.Add(a, uint32(eT)))
	if jU != i {
		goto G
	}
	jV = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	if jV == i {
		goto cl
	}
G:
	jW = 0
	eU = Fn1018(m, 2, jW)
	a = m.M
	lR = *(*float64)(unsafe.Add(a, _consts[56]))
	eV = aw + eU*24 + base.I32_trunc_sat_f64_u(lR)
	*(*int32)(unsafe.Add(a, uint32(eV)+8)) = eS
	*(*int32)(unsafe.Add(a, uint32(eV)+4)) = av
	eY = eU
	goto aU
cj:
	eQ = eO
	goto ck
cl:
	*(*int32)(unsafe.Add(a, _consts[53])) = av
	eW = aw
	goto aT
ab:
	j6 = int32(*(*uint16)(unsafe.Add(a, uint32(o+ax<<1)+4)))
	bu = j6
	goto ac
ad:
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(o+ay<<1)+4)))
	bv = j8
	goto ae
Y:
	kc = 0
	aA = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn1020(m, bw, 1)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	kd = *(*int32)(unsafe.Add(a, _consts[53]))
	lT = *(*float64)(unsafe.Add(a, _consts[54]))
	e0 = kd<<3 + base.I32_trunc_sat_f64_u(lT)
	e1 = 2147483647
	if uint32(e0) < uint32(e1) {
		goto cm
	}
	e2 = e1
cn:
	e3 = aB + e2
	*(*int32)(unsafe.Add(a, uint32(e3)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e3))) = f
	ke = 0
	kf = *(*int32)(unsafe.Add(a, _consts[53]))
	bx = 1
	*(*int32)(unsafe.Add(a, _consts[53])) = kf + bx
	kg = *(*int32)(unsafe.Add(a, _consts[50]))
	e4 = Fn1178(m, aA, bx, base.B2i32(kg&144 == ke))
	a = m.M
	if bx < e4 {
		goto H
	}
	lU = *(*float64)(unsafe.Add(a, _consts[54]))
	e5 = aB + base.I32_trunc_sat_f64_u(lU) + aA<<3
	kh = *(*int32)(unsafe.Add(a, uint32(e5)))
	if kh != f {
		goto H
	}
	ki = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	if ki == f {
		goto co
	}
H:
	kj = 0
	e6 = Fn1018(m, 2, kj)
	a = m.M
	lV = *(*float64)(unsafe.Add(a, _consts[56]))
	e7 = aB + e6*24 + base.I32_trunc_sat_f64_u(lV)
	*(*int32)(unsafe.Add(a, uint32(e7)+8)) = e4
	*(*int32)(unsafe.Add(a, uint32(e7)+4)) = aA
	fa = e6
	goto aa
cm:
	e2 = e0
	goto cn
co:
	*(*int32)(unsafe.Add(a, _consts[53])) = aA
	e8 = aB
	goto Z
}
func Fn1219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, z, t, e, af, ag, ah, ai, A, B, C, D, aj, ak, p, al int64
	var E, am, g, F, an, ao, ap, G, aq, ar, as, H, at, au, av, I int64
	var aw, ax, ay, az, J, aA, aB, aC, aD, aE, aF, aG, aH, aI, u, aJ int64
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, K, aY int64
	var aZ, a0, L, a1, a2, a3, N, O, P, a4, a5, a6, a7, a8, a9, ba int64
	var Q, bb, bc, R, bd, be, bf, bg int64
	var bh, b, bi, v, bj, bk, bl, bm, q, w, bn, S, j, f, bo, bp int32
	var bq, T, k, br, bs, bt, U, bu, bv, bw, bx, by, V, r, bz, bA int32
	var W, x, bB, bC, bD, bE, bF, bG, bH int32
	var bI, s, y, bJ, X, h, d, bK, Y, Z, l, aa, ab, n, i, bL float64
	var ac, ad, o, ae float64
	c = 0
	bh = m.G0
	b = bh - 816
	m.G0 = b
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
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bi != 0 {
		goto o
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l3))) = z
o:
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		goto i
	}
	if t != 7 {
		goto p
	}
	bI = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bI) == 0 {
		goto i
	}
p:
	v = base.I32_wrap_i64(t)
	if uint32(v+-1) < 2 {
		goto j
	}
	if v == 195 {
		goto j
	}
	if v != 67 {
		goto q
	}
j:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ag
	Fn1365(m, b+640, b+544, b+528, b+512)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
r:
	A = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = B
	Fn1122(m, b+800, b+496)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bl != 6 {
		goto s
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+800))
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = C
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = D
	aj = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = D
	Fn1220(m, b+800, b+480, b+464)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+800))
	p = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if base.I32_wrap_i64(p) != 72 {
		goto d
	}
	al = int64(*(*uint32)(unsafe.Add(a, uint32(b)+776)))
	if al != 72 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	w = base.I32_trunc_sat_f64_u(y)
	bn = *(*int32)(unsafe.Add(a, uint32(q+w)+12))
	if bn != 0 {
		goto d
	}
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(w)
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+768))
	S = base.I32_trunc_sat_f64_u(bJ)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(S)
	if base.F64_gt(s, float64(0)) == 0 {
		goto t
	}
	j = q + S
	X = float64(0)
	f = 0
	h = X
	d = X
u:
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(bo) <= uint32(f) {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(bp) <= uint32(f) {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	am = *(*int64)(unsafe.Add(a, uint32(q+bq+f<<3)))
	if am == 0 {
		goto e
	}
	if -1 < f {
		k = f
		goto v
	}
	if base.F64_gt(h, float64(0)) != 0 {
		goto w
	}
	T = 0
x:
	k = T
v:
	if 2147483646 < uint32(k) {
		goto k
	}
	if base.F64_ne(h, base.F64_convert_i32_u(k)) != 0 {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(br) <= uint32(k) {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(bs) <= uint32(k) {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g = *(*int64)(unsafe.Add(a, uint32(q+bt+k<<3)))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = g
g:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ax
z:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = az
A:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = h
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = J
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	aH = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	Fn2439(m, b+800, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = u
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aJ
	if 1 < uint64(u+-1) {
		goto B
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+704))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto l
	}
	l = d
b:
	W = f + 1
	if W < f {
		goto C
	}
	x = W
D:
	aa = base.F64_convert_i32_s(x)
	if base.F64_gt(s, aa) != 0 {
		f = x
		h = aa
		d = l
		goto u
	}
t:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
E:
	m.G0 = b + 816
	return
d:
	if base.F64_gt(s, float64(0)) == 0 {
		goto F
	}
	ab = float64(0)
	n = ab
	i = ab
G:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = n
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = K
	aY = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = K
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a0
	Fn1123(m, b+800, b+448, b+432)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_eq(bL, float64(0)) != 0 {
		o = i
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = n
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = L
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = L
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a3
	Fn1124(m, b+800, b+416, b+400)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = n
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = P
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = N
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = P
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ba
	Fn2439(m, b+688, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(Q+-1) {
		goto H
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+688))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto h
	}
	o = i
c:
	ae = base.F64_add(n, float64(1))
	if base.F64_lt(ae, s) != 0 {
		n = ae
		i = o
		goto G
	}
F:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	goto E
i:
	Fn2501(m, 42, 5200)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ai
	goto r
a:
	return
s:
	Fn2501(m, 42, 5904)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = I
	goto g
e:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = h
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = G
	aq = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	as = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	Fn1123(m, b+800, b+208, b+192)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_eq(bK, float64(0)) != 0 {
		l = d
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = h
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = H
	at = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	av = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	Fn1121(m, b+720, b+176, b+160)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto A
w:
	T = -1
	goto x
k:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = h
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = F
	an = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	ap = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	Fn1121(m, b+704, b+240, b+224)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto z
y:
	if g&4398046511104 != 0 {
		U = b + 800
		*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
l:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = d
	if base.F64_gt(d, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto m
	}
	r = base.I32_trunc_sat_f64_u(d)
I:
	if 2147483646 < uint32(r) {
		goto n
	}
	if base.F64_ne(d, base.F64_convert_i32_u(r)) != 0 {
		goto n
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	Fn2578(m, w, r, b)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aP
J:
	l = base.F64_add(d, float64(1))
	goto b
B:
	if u == 0 {
		l = d
		goto b
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	by = Fn2487(m, b+64)
	a = m.M
	if by == 0 {
		l = d
		goto b
	}
	goto l
m:
	if base.F64_gt(d, float64(0)) != 0 {
		goto K
	}
	V = 0
L:
	r = V
	goto I
K:
	V = -1
	goto L
n:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	Fn1126(m, b+672, b+48, b+32, b+16)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto J
C:
	x = 2147483647
	goto D
h:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = p
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	bd = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = i
	bg = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bg
	Fn1125(m, b+800, b+288, b+272, b+256)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	o = base.F64_add(i, float64(1))
	goto c
H:
	if Q == 0 {
		o = i
		goto c
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bc
	bG = Fn2487(m, b+304)
	a = m.M
	if bG == 0 {
		o = i
		goto c
	}
	goto h
	goto h
}
func Fn1264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	cu = Fn1514(m, b+16, b, g, 10)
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
	bz = *(*int32)(unsafe.Add(a, _consts[18]))
	if bz == cH {
		goto b
	}
	bA = int32(uint32(d) >> 4)
	if uint32(d) < uint32(bz) {
		goto K
	}
	cI = *(*int32)(unsafe.Add(a, _consts[19]))
	bB = int32(uint32(d) >> 5)
	bC = cI + bB&134217472 + bB&224
	dn = *(*int64)(unsafe.Add(a, uint32(bC)))
	do = *(*int64)(unsafe.Add(a, uint32(bC)+16))
	if dn&(int64(1)<<(uint(base.I64_extend_i32_u(bA))%64))&(do^-1) == 0 {
		goto L
	}
K:
	cJ = *(*int32)(unsafe.Add(a, _consts[20]))
	cK = 1
	*(*uint8)(unsafe.Add(a, uint32(cJ+int32(uint32(d)>>9)))) = uint8(cK)
L:
	cL = *(*int32)(unsafe.Add(a, _consts[5]))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(cL+bA))))
	if bD == 7 {
		goto b
	}
	if bD == 246 {
		goto b
	}
	cM = 7
	cN = *(*int32)(unsafe.Add(a, _consts[60]))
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
	Fn2501(m, 42, 38880)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn2501(m, 42, 38824)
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
	cD = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = cD + 1
aA:
	cE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cF = 10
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
	if bt == 10 {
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
	cV = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(cV+int32(uint32(d)>>4)))) = uint8(cM)
	goto b
N:
	if d&8191 != 0 {
		goto b
	}
	goto s
M:
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[63]))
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
func Fn1374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, J, aT, aU, K, L, aV, N, O, aW, aX, aY, aZ, h, a0, a1 int64
	var i, P, Q, a2, a3, a4, R, j, S, a5, a6, a7, a8, T, a9, ba int64
	var bb, U, k, V, W, bc, bd, be, bf, X, Y, bg, bh, bi, bj, bk int64
	var bl, Z, aa, bm, bn, bo, bp, ab, bq, br, ac, ad, ae, af, l, ag int64
	var ah, ai, bs, bt, bu, bv, bw, bx, aj, by, bz, ak, al, bA, bB, bC int64
	var bD, bE, bF int64
	var bG, b, bH, am, an, w, q, bI, bJ, bK, bL, n, bM, ao, r, ap int32
	var aq, ar, x, s, bN, bO, bP, bQ, o, bR, as, t, at, bS, e, bT int32
	var au, av, aw, f, u, ax, ay, az, bU, aA, aB, bV, aC, aD, bW, bX int32
	var bY, aE, bZ, b0, y, b1, b2, b3, z, b4, b5, aF, b6, b7, b8, b9 int32
	var ca, A, g, aG, cb, cc, aH, cd, B, ce, cf, cg, aI, ch, ci, cj int32
	var d, aJ, C, ck, cl, cm, cn, co, v, p, D, aK, E, cp, cq, cr int32
	var aL, cs, ct, cu, cv, cw, F, cx, cy, cz, aM, cA, cB, cC, cD, G int32
	var aN, cE int32
	var H, I, aO, cF, cG, cH, aP, aQ, cI, cJ, cK, aR, aS, cL, cM float64
	_, _ = ci, cn
	c = 0
	bG = m.G0
	b = bG - 576
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bH == 0 {
		goto w
	}
	am = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[2]))))
	w = am * 12
	q = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3])))
	bI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	if uint32(bI) <= uint32(q) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3]))) = q + an
	bJ = *(*int32)(unsafe.Add(a, _consts[5]))
	bK = 72
	*(*uint8)(unsafe.Add(a, uint32(bJ+int32(uint32(q)>>4)))) = uint8(bK)
	n = q
y:
	bM = 0
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	r = ao + n
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 4
	ap = n + 16
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	base.MemoryFill(m, ao+ap, int32(0), int32(32))
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[2]))))
	x = aq * 12
	s = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3])))
	bN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	if uint32(bN) <= uint32(s) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3]))) = s + ar
	bO = *(*int32)(unsafe.Add(a, _consts[5]))
	bP = 72
	*(*uint8)(unsafe.Add(a, uint32(bO+int32(uint32(s)>>4)))) = uint8(bP)
	o = s
A:
	bR = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	t = as + o
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bR
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 4
	at = o + 16
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	base.MemoryFill(m, as+at, int32(0), int32(32))
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	e = Fn2481(m, bS, 0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if -1 < n {
		aw = n
		goto B
	}
	H = base.F64_convert_i32_u(n)
	if base.F64_lt(H, float64(0)) != 0 {
		goto C
	}
	au = 2147483647
D:
	if base.F64_ne(H, H) != 0 {
		goto E
	}
	av = au
F:
	aw = av
B:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	u = f + e
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if -1 < o {
		az = o
		goto G
	}
	I = base.F64_convert_i32_u(o)
	if base.F64_lt(I, float64(0)) != 0 {
		goto H
	}
	ax = 2147483647
I:
	if base.F64_ne(I, I) != 0 {
		goto J
	}
	ay = ax
K:
	az = ay
G:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = az
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 31
	aO = base.F64_convert_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aO
	if e == 0 {
		goto b
	}
	bU = 0
	aA = *(*int32)(unsafe.Add(a, _consts[18]))
	if aA == bU {
		goto b
	}
	aB = int32(uint32(e) >> 4)
	if uint32(e) < uint32(aA) {
		goto L
	}
	bV = *(*int32)(unsafe.Add(a, _consts[19]))
	aC = int32(uint32(e) >> 5)
	aD = bV + aC&134217472 + aC&224
	aT = *(*int64)(unsafe.Add(a, uint32(aD)))
	aU = *(*int64)(unsafe.Add(a, uint32(aD)+16))
	if aT&(int64(1)<<(uint(base.I64_extend_i32_u(aB))%64))&(aU^-1) == 0 {
		goto M
	}
L:
	bW = *(*int32)(unsafe.Add(a, _consts[20]))
	bX = 1
	*(*uint8)(unsafe.Add(a, uint32(bW+int32(uint32(e)>>9)))) = uint8(bX)
M:
	bY = *(*int32)(unsafe.Add(a, _consts[5]))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(bY+aB))))
	if aE == 31 {
		goto b
	}
	if aE == 246 {
		goto b
	}
	bZ = 31
	b0 = *(*int32)(unsafe.Add(a, _consts[60]))
	y = int32(uint32(e) >> 13)
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0+y))))
	switch b1 + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
b:
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if K == 0 {
		goto d
	}
	if K != 7 {
		goto P
	}
	cF = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(cF) == 0 {
		goto d
	}
P:
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aV
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = N
	O = L & 4294967295
	if O == 72 {
		goto Q
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aX
	Fn1512(m, b+496, b+320)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aZ
	Fn2582(m, b+304)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
Q:
	cG = *(*float64)(unsafe.Add(a, uint32(l0)))
	A = f + base.I32_trunc_sat_f64_u(cG)
	g = 0
R:
	if O != 72 {
		goto S
	}
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if aG <= g {
		goto g
	}
	if uint32(aG) <= uint32(g) {
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(cb) <= uint32(g) {
		goto h
	}
	cc = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h = *(*int64)(unsafe.Add(a, uint32(f+cc+g<<3)))
	if h == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(h) {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = h
i:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ba
	v = g + 1
j:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bb
	U = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = U
	p = base.I32_wrap_i64(U)
	if p&-129 == 67 {
		goto k
	}
	if p < 6 {
		goto k
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+480))
	D = base.I32_trunc_sat_f64_u(cK)
	if base.B2i32(p == 7)&base.B2i32(D == 0) != 0 {
		goto k
	}
	aK = p + -67
	switch aK {
	case 0:
		goto r
	case 1, 2, 3, 4:
		goto U
	case 5:
		goto V
	default:
	}
	if p == 195 {
		goto r
	}
U:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = V
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = W
	bc = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	Fn1121(m, b+560, b+208, b+192)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bf
W:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bl
	switch aK {
	case 0:
		goto s
	case 1, 2, 3, 4:
		goto X
	case 5:
		goto t
	default:
	}
	if p == 195 {
		goto s
	}
X:
	Z = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Z
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aa
	bm = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	Fn1121(m, b+560, b+144, b+128)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bp
u:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bx
	Fn1375(m, b+560, b+112, b+96, b+80)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	g = v
	goto R
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 31
	*(*float64)(unsafe.Add(a, uint32(l0))) = aO
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(aj+-1) {
		goto Y
	}
	aR = *(*float64)(unsafe.Add(a, uint32(l1)))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) == 1 {
		goto l
	}
c:
	m.G0 = b + 576
	return
w:
	Fn2501(m, 42, 4032)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bL = Fn2503(m, an, 72)
	a = m.M
	n = bL
	goto y
z:
	bQ = Fn2503(m, ar, 72)
	a = m.M
	o = bQ
	goto A
a:
	return
C:
	au = -2147483648
	goto D
E:
	av = 0
	goto F
H:
	ax = -2147483648
	goto I
J:
	ay = 0
	goto K
v:
	b8 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(b8+int32(uint32(e)>>4)))) = uint8(bZ)
	goto b
O:
	if e&8191 != 0 {
		goto b
	}
	goto v
N:
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[63]))
	z = b3 + y*12
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	if b4&8 == b2 {
		aF = y
		goto Z
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aF = b5
Z:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	b7 = base.I32_rem_u_s(e-aF<<13, b6)
	if b7 == 0 {
		goto v
	}
	goto b
h:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = T
	goto i
g:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if a4 != 0 {
		goto aa
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(cI) == 0 {
		goto d
	}
aa:
	ci = 0
	cj = m.G0
	d = cj - 16
	m.G0 = d
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	cJ = *(*float64)(unsafe.Add(a, _consts[64]))
	C = aJ + base.I32_trunc_sat_f64_u(cJ)
	ck = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(ck) < 5 {
		goto ab
	}
	cl = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if 4 < uint32(cl) {
		goto ac
	}
ab:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(d))) = R
e:
	cn = 0
	a5 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, _consts[65])) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, _consts[64])) = a6
	m.G0 = d + 16
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a8
	Fn983(m, b+560, b+256)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto d
S:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a1
	Fn1088(m, b+464, b+288)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+496))
	B = f + base.I32_trunc_sat_f64_u(cH)
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(ce) < 3 {
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(cf) <= 2 {
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(B)+4))
	i = *(*int64)(unsafe.Add(a, uint32(f+cg)+16))
	if i == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(i) {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
n:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(Q+-1) {
		goto ae
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+400))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) != 1 {
		v = g
		goto j
	}
	goto g
T:
	if h&4398046511104 != 0 {
		aH = b + 560
		*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto i
m:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = P
	goto n
ad:
	if i&4398046511104 != 0 {
		aI = b + 400
		*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto n
ae:
	if Q == 0 {
		v = g
		goto j
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a3
	ch = Fn2487(m, b+272)
	a = m.M
	if ch == 0 {
		v = g
		goto j
	}
	goto g
ac:
	cm = *(*int32)(unsafe.Add(a, uint32(C)+4))
	j = *(*int64)(unsafe.Add(a, uint32(aJ+cm)+32))
	if j == 0 {
		S = 0
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = S
		*(*int64)(unsafe.Add(a, uint32(d))) = S
		goto e
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(d))) = j
		goto e
	}
	if j&4398046511104 != 0 {
		Fn2482(m, d, j)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto e
t:
	F = f + D
	cx = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(cx) < 2 {
		goto o
	}
	cy = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(cy) <= 1 {
		goto o
	}
	cz = *(*int32)(unsafe.Add(a, uint32(F)+4))
	l = *(*int64)(unsafe.Add(a, uint32(f+cz)+8))
	if l == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(l) {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = l
p:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ah
	goto u
f:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ae
	goto t
q:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ad
	goto f
r:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = X
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Y
	bg = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	Fn1086(m, b+560, b+240, b+224)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bj
	goto W
k:
	Fn2501(m, 42, 4456)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	E = f + D
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	if cp == 0 {
		goto q
	}
	cq = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if cq == 0 {
		goto q
	}
	cr = *(*int32)(unsafe.Add(a, uint32(E)+4))
	k = *(*int64)(unsafe.Add(a, uint32(f+cr)))
	if k == 0 {
		goto q
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+560)) = k
		goto f
	}
	if k&4398046511104 != 0 {
		aL = b + 560
		*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto f
s:
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ab
	bq = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = br
	ac = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	Fn1086(m, b+432, b+176, b+160)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto u
o:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ag
	goto p
af:
	if l&4398046511104 != 0 {
		aM = b + 560
		*(*int64)(unsafe.Add(a, uint32(aM)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto p
l:
	cL = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cL) == 57712 {
		goto c
	}
	ak = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ak
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = al
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	Fn1139(m, b+560, b+48, b+32, 132808088)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if G&-129 == 67 {
		goto c
	}
	if G < 6 {
		goto c
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+560))
	aN = 0
	if base.B2i32(G != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cM) != aN) == aN {
		goto c
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bF
	Fn1148(m, b+528, b+16, b)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto c
Y:
	if aj == 0 {
		goto c
	}
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bz
	cC = Fn2487(m, b+64)
	a = m.M
	if cC == 0 {
		goto c
	}
	goto l
	goto l
}
func Fn1376(m *base.Module, l0 int32) int32 {
	a := m.M
	var aA, b, p, q, F, d, j, r, G, H, I, J, s, f, K, t int32
	var L, N, O, P, k, u, g, Q, R, S, v, w, T, U, V, W int32
	var X, Y, aB, x, Z, y, aa, aC, aD, aE, ab, ac, ad, aF, aG, aH int32
	var ae, aI, af, ag, ah, z, ai, aj, ak, A, al, B, am, l, an, aJ int32
	var ao, C, n, aK, ap, D, aq, ar, h, as, at, c int32
	var au, i, aL, aM, aN, av, aw, ax, ay, aO, aP, aQ, aR int64
	var aS, az, o, aT, E, e, aU float64
	_ = aB
	aA = m.G0
	b = aA - 96
	m.G0 = b
	au = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	p = base.I32_wrap_i64(au)
	if p&-129 != 67 {
		goto j
	}
	aS = *(*float64)(unsafe.Add(a, uint32(l0)))
	q = base.I32_trunc_sat_f64_u(aS)
	F = 2147483647
	if uint32(q) < uint32(F) {
		goto k
	}
	d = F
l:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*int32)(unsafe.Add(a, uint32(j+q)))
	if p != 67 {
		goto m
	}
	G = 1
	H = r << (uint(G) % 32)
	if G <= H {
		goto n
	}
	h = 374761393
b:
	as = (int32(uint32(h)>>15) ^ h) * -2048144777
	at = (int32(uint32(as)>>13) ^ as) * -1028477379
	c = int32(uint32(at)>>16) ^ at
a:
	m.G0 = b + 96
	return c
m:
	B = d + r
	if r < 4 {
		C = 374761393
		n = d
		goto o
	}
	am = 374761393
	l = d
p:
	an = l + 4
	aJ = *(*int32)(unsafe.Add(a, uint32(j+4+l)))
	ao = base.I32_rotl(aJ*-1028477379+am, int32(17)) * 668265263
	if l+8 <= B {
		am = ao
		l = an
		goto p
	}
	C = ao
	n = an
o:
	if B == n {
		D = C
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j+n)+4))
	ap = -1
	D = base.I32_rotl(aK&int32(int64(ap<<(uint((B-n)<<3)%32))^int64(ap))*-1028477379+C, int32(17)) * 668265263
q:
	aq = (int32(uint32(D)>>15) ^ D) * -2048144777
	ar = (int32(uint32(aq)>>13) ^ aq) * -1028477379
	c = int32(uint32(ar)>>16) ^ ar
	goto a
j:
	if p != 1 {
		goto r
	}
	az = *(*float64)(unsafe.Add(a, uint32(l0)))
	i = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	aL = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	Y = Fn2607(m, b+64, b+48)
	a = m.M
	if Y != 2 {
		ab = Y
		goto d
	}
	aB = base.B2i32(base.I32_wrap_i64(i) == 2)
	if base.I32_wrap_i64(i) == 2 {
		goto s
	}
	o = az
t:
	if base.I32_wrap_i64(i) == 2 {
		goto u
	}
	av = i
v:
	x = base.I32_wrap_i64(av)
	Z = x & -129
	if Z != 67 {
		goto e
	}
	if x != 1 {
		goto e
	}
	if base.F64_eq(o, float64(0)) != 0 {
		goto f
	}
	c = 32760
	goto a
k:
	d = q
	goto l
n:
	I = H + d
	J = 0
	s = J
	f = d + 2
	K = J
	t = 374761393
w:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(j+f+2))))
	N = int32(int64(L&255<<(uint(s)%32)) | int64(K))
	O = s + 8
	if O != 32 {
		k = O
		u = N
		g = t
		goto x
	}
	P = 0
	k = P
	u = P
	g = base.I32_rotl(N*-1028477379+t, int32(17)) * 668265263
x:
	Q = int32(uint32(L) >> 8)
	if Q == 0 {
		v = k
		w = u
		goto y
	}
	R = int32(int64(Q<<(uint(k)%32)) | int64(u))
	S = k + 8
	if S == 32 {
		goto z
	}
	v = S
	w = R
y:
	if I <= f {
		goto A
	}
	V = v
	W = w
	X = g
B:
	s = V
	f = f + 2
	K = W
	t = X
	goto w
A:
	if v == 0 {
		h = g
		goto b
	}
	h = base.I32_rotl(w*-1028477379+g, int32(17)) * 668265263
	goto b
z:
	T = base.I32_rotl(R*-1028477379+g, int32(17)) * 668265263
	U = 0
	if f < I {
		V = U
		W = U
		X = T
		goto B
	}
	h = T
	goto b
r:
	aU = *(*float64)(unsafe.Add(a, uint32(l0)))
	aj = base.I32_trunc_sat_f64_u(aU)
	ak = 2147483647
	if uint32(aj) < uint32(ak) {
		goto C
	}
	A = ak
D:
	al = (int32(uint32(A)>>3) ^ int32(uint32(A)>>19)) * 2146121005
	c = int32(uint32(al)>>15) ^ al
	goto a
g:
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	aT = *(*float64)(unsafe.Add(a, uint32(l0)))
	aO = *(*int64)(unsafe.Add(a, uint32(l0)))
	aP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	ac = Fn2607(m, b+32, b+16)
	a = m.M
	if ac != 2 {
		ae = ac
		goto h
	}
	if ay == 2 {
		goto c
	}
	if ay&4294967167 != 67 {
		goto c
	}
	ad = base.I32_trunc_sat_f64_u(aT)
	if ad != 0 {
		goto E
	}
	c = 0
	goto a
d:
	if ab != 0 {
		goto g
	}
	c = 32760
	goto a
s:
	o = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(az))
	goto t
f:
	aa = base.I32_trunc_sat_f64_u(o)
	if aa == 0 {
		goto g
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+aa)))
	ab = base.B2i32(aE == aC)
	goto d
e:
	y = 32760
	if x != 1 {
		c = y
		goto a
	}
	if Z != 67 {
		c = y
		goto a
	}
	if base.F64_ne(o, float64(0)) != 0 {
		c = y
		goto a
	}
	goto f
u:
	av = 1
	goto v
c:
	if au == 1 {
		af = l0
		goto F
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	Fn1001(m, b+80, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto G
	}
	af = b + 80
F:
	E = *(*float64)(unsafe.Add(a, uint32(af)))
	e = base.F64_copysign(base.F64_add(E, base.F64_mul(base.F64_trunc(base.F64_mul(E, float64(4.656612873077393e-10))), float64(-2.147483648e+09))), E)
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto i
	}
	z = base.I32_trunc_sat_f64_s(e)
H:
	ai = (int32(uint32(z)>>16) ^ z) * 2146121005
	c = int32(uint32(ai)>>15) ^ ai
	goto a
h:
	if ae == 0 {
		goto c
	}
	c = 0
	goto a
E:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+ad)))
	ae = base.B2i32(aH == aF)
	goto h
G:
	return 0
i:
	if base.F64_lt(e, float64(0)) != 0 {
		goto I
	}
	ag = 2147483647
J:
	if base.F64_ne(e, e) != 0 {
		goto K
	}
	ah = ag
L:
	z = ah
	goto H
I:
	ag = -2147483648
	goto J
K:
	ah = 0
	goto L
C:
	A = aj
	goto D
}
func Fn1494(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, a5, b, J, y, z, K, a6, e, a7, f, j, a8, a9, ba, L int32
	var bb, N, bc, O, P, A, l, bd, be, bf, bg, n, bh, bi, o, Q int32
	var R, S, bj, bk, bl, bm, bn, bo, T, bp, U, V, bq, br, W, B int32
	var C, k, X, bs, bt, Y, bu, Z, bv, aa, ab, d, c, ac, bw, bx int32
	var by, D, bz, bA, bB, ad, bC, bD, bE, bF, bG, ae, bH, af, ag, E int32
	var p, bI, bJ, bK, bL, q, bM, bN, r, ah, ai, aj, bO, bP, bQ, ak int32
	var bR, al, am, F, s, bS, bT, bU, bV, t, bW, bX, u, an, ao, ap int32
	var bY, bZ, b0, aq, ar, G, as, at, b1, H, b2, b3, b4 int32
	var v, b5, b6, g, au, av, aw, ax, ay, az, aA, aB, aC, b7, b8, b9 int64
	var aD, aE, ca, cb, cc, cd, aF, aG, h, aH, ce, cf, w, cg, ch, ci int64
	var cj, ck, cl, i, aI, aJ, cm, cn, co, cp, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, cq, cr, cs, aT, aU, ct, cu, cv, cw, aV, aW, cx, cy int64
	var aX, aY, aZ, cz, cA, cB, a0, a1, cC, cD, cE, cF, cG int64
	var cH, cI, a2, cJ, a3, cK, a4, I float64
	_, _, _ = bp, br, bs
	x = 0
	a5 = m.G0
	b = a5 - 1120
	m.G0 = b
	J = -1
	y = x
	z = x
	K = x
l:
	if J == 1 {
		d = y
		c = z
		ac = K
		goto h
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = z
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b6
	Fn1495(m, b+616, b+464)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 72
	cH = *(*float64)(unsafe.Add(a, uint32(b)+616))
	e = base.I32_trunc_sat_f64_u(cH)
	*(*float64)(unsafe.Add(a, uint32(b)+680)) = base.F64_convert_i32_u(e)
	a7 = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	j = f + e
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a8 == a7 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if a9 == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g = *(*int64)(unsafe.Add(a, uint32(f+ba)))
	if g == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(g) {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
c:
	av = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = e
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ax
	ay = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ax
	bb = Fn2607(m, b+448, b+432)
	a = m.M
	switch bb {
	case 0, 2:
		goto n
	default:
	}
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 4607182418800017408
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = e
	N = b + 808
	bc = 2
	O = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[2]))))
	A = O * 12
	l = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3])))
	bd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	if uint32(bd) <= uint32(l) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3]))) = l + P
	be = *(*int32)(unsafe.Add(a, _consts[5]))
	bf = 7
	*(*uint8)(unsafe.Add(a, uint32(be+int32(uint32(l)>>4)))) = uint8(bf)
	n = l
p:
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_convert_i32_u(n)
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	o = bi + n
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(bc)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(bh)
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 65536
	Q = n + 16
	R = 2147483647
	if uint32(Q) < uint32(R) {
		goto q
	}
	S = R
r:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = S
	aA = 7
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aA
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aB
	aC = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aC
	cI = *(*float64)(unsafe.Add(a, uint32(b)+808))
	a2 = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cI))
	*(*float64)(unsafe.Add(a, uint32(b)+824)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aA
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aB
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b9
	Fn1142(m, b+776, b+400, b+384, b+368, 344506837)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aD
	aE = 4661542273677262848
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = e
	ca = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aD
	cc = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cd
	Fn1142(m, b+744, b+352, b+336, b+320, 931225541)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	I = a2
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = b + 1120
	return
a:
	b0 = int32(m.ExcTag)
	cG = int64(m.ExcVals[0])
	m.ExcPending = 0
	if b0 == 0 {
		goto s
	}
	m.ExcPending = 1
t:
	return
h:
	if ac != 0 {
		goto u
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = c
	cg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	ci = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cj
	Fn1682(m, b+552, b+272, b+256, b+240)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = by + -1
	ck = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cl
	D = d + c
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if bz == bx {
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if bA == 0 {
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+bB)))
	if i == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(i) {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = i
e:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = c
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aN
	aO = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	bG = Fn2607(m, b+224, b+208)
	a = m.M
	switch bG {
	case 0, 2:
		goto w
	default:
	}
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 4607182418800017408
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = c
	ae = b + 952
	bH = 2
	af = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[2]))))
	E = af * 12
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	bI = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4])))
	if uint32(bI) <= uint32(p) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3]))) = p + ag
	bJ = *(*int32)(unsafe.Add(a, _consts[5]))
	bK = 7
	*(*uint8)(unsafe.Add(a, uint32(bJ+int32(uint32(p)>>4)))) = uint8(bK)
	q = p
y:
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_convert_i32_u(q)
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[0]))
	r = bN + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(bH)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(bM)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	ah = q + 16
	ai = 2147483647
	if uint32(ah) < uint32(ai) {
		goto z
	}
	aj = ai
A:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aj
	aQ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aQ
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aR
	aS = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aS
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+952))
	a3 = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cJ))
	*(*float64)(unsafe.Add(a, uint32(b)+968)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	cq = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	cr = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cs
	Fn1142(m, b+920, b+80, b+64, b+48, 344506837)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aT
	aU = 4661542273677262848
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = c
	ct = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	cv = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b))) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cw
	Fn1142(m, b+888, b+32, b+16, b, 931225541)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	I = a3
	goto i
b:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = au
	goto c
m:
	if g&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1116)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+1112)) = f
		L = b + 600
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+600)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
n:
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aF
	aG = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aG
	Fn2578(m, e, 0, b+416)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(bm) < 2 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(bn) <= 1 {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h = *(*int64)(unsafe.Add(a, uint32(f+bo)+8))
	if h == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(h) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h
g:
	bp = 0
	U = *(*int32)(unsafe.Add(a, _consts[6]))
	V = U + 1
	*(*int32)(unsafe.Add(a, _consts[6])) = V
	ce = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cf
	bq = *(*int32)(unsafe.Add(a, _consts[7]))
	if U < bq {
		Z = V
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = f
	br = 0
	W = *(*int32)(unsafe.Add(a, _consts[6]))
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	if W <= B {
		X = B
		goto C
	}
	C = B
D:
	if C != 0 {
		goto E
	}
	k = 8
F:
	if k < W {
		C = k
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = k
	X = k
C:
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[8]))
	Y = Fn906(m, bt, X*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[8])) = Y
	if Y != 0 {
		goto G
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bg = Fn2503(m, P, 7)
	a = m.M
	n = bg
	goto p
q:
	S = Q
	goto r
f:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aH
	goto g
B:
	if h&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1116)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+1112)) = f
		T = b + 568
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+568)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
j:
	bv = *(*int32)(unsafe.Add(a, _consts[8]))
	aa = bv + Z*164 + -164
	ab = b + 484
	if ab == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	d = f
	c = e
	ac = 0
	goto h
G:
	bu = *(*int32)(unsafe.Add(a, _consts[6]))
	Z = bu
	goto j
E:
	k = C << 1
	goto F
H:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aK
	goto e
u:
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = bD + -1
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aI
	aJ = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = c
	cm = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cm
	cn = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aJ
	Fn2578(m, c, bC, b+304)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = d
	co = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cp
	Fn2499(m, b+288)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if i&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1116)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+1112)) = d
		ad = b + 504
		*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+504)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
w:
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aV
	aW = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aW
	Fn2578(m, c, 0, b+192)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = c
	ak = b + 1080
	bR = 2
	al = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[2]))))
	F = al * 12
	s = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[3])))
	bS = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
	if uint32(bS) <= uint32(s) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[3]))) = s + am
	bT = *(*int32)(unsafe.Add(a, _consts[5]))
	bU = 7
	*(*uint8)(unsafe.Add(a, uint32(bT+int32(uint32(s)>>4)))) = uint8(bU)
	t = s
J:
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_convert_i32_u(t)
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	u = bX + t
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(bR)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(bW)
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = 65536
	an = t + 16
	ao = 2147483647
	if uint32(an) < uint32(ao) {
		goto K
	}
	ap = ao
L:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ap
	aX = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aX
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aY
	aZ = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aZ
	cK = *(*float64)(unsafe.Add(a, uint32(b)+1080))
	a4 = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cK))
	*(*float64)(unsafe.Add(a, uint32(b)+1096)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aY
	cA = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cB
	Fn1142(m, b+1048, b+176, b+160, b+144, 344506837)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a0
	a1 = 4661542273677262848
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = c
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cF
	Fn1142(m, b+1016, b+128, b+112, b+96, 931225541)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	I = a4
	goto i
x:
	bL = Fn2503(m, ag, 7)
	a = m.M
	q = bL
	goto y
z:
	aj = ah
	goto A
I:
	bV = Fn2503(m, am, 7)
	a = m.M
	t = bV
	goto J
K:
	ap = an
	goto L
s:
	aq = int32(cG)
	m.G0 = b
	ar = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	G = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = b + 484
	at = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if at == 0 {
		goto k
	}
	if as == 0 {
		goto k
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if b1 == as {
		goto M
	}
	H = 0
N:
	if H != 0 {
		b2 = *(*int32)(unsafe.Add(a, uint32(b)+1116))
		b3 = *(*int32)(unsafe.Add(a, uint32(b)+1112))
		J = H
		y = b3
		z = b2
		K = ar
		goto l
	}
	Fn20(m, G, ar)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	H = at
	goto N
}
func Fn1526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c8, c, b, e, a9, ba, A, bb, bc, bd, ae, be, w, af, bf, bg int32
	var bh, bi, bj, ag, B, ah, bk, bl, bm, bn, ai, P, C, bo, bp, bq int32
	var aj, ak, br, bs, bt, bu, bv, al, Q, bw, bx, c9, by, R, am, da int32
	var bz, an, bA, bB, D, bC, bD, S, bE, d, db, dc, bF, dd, de, df int32
	var bG, dg, bH, dh, ao, bI, ap, bJ, bK, bL, di, bM, bN, T, aq, bO int32
	var dj, ar, dk, dl, dm, dn, do, bP, bQ, bR, bS, bT, bU, bV, k, r int32
	var h, as, at, bW, bX, bY, j, s, U, V, dp, t, x, dq, W, E int32
	var bZ, au, b0, dr, ds, b1, b2, av, b3, dt, aw, F, b4, ax, du, dv int32
	var dw, dx, dy, dz, dA, b5, b6, dB, l, X, b7, ay, az, dC, dD, dE int32
	var dF, dG, dH, b8, b9, ca, dI, dJ, f, dK, cb, dL, cc, cd, dM, ce int32
	var cf, cg, ch, ci, cj, y, dN, dO, G, Y, ck, cl, aA, dP, cm, dQ int32
	var cn, co, cp, cq, aB, H, u, Z, aC, I, aa, aD, aE, ab, cr, dR int32
	var dS, dT, dU, dV, cs, ct, dW, cu, dX, dY, cv, z, J, dZ, aF, cw int32
	var d0, cx, cy, d1, d2, cz, cA, cB, ac, aG, v, ad, cC, aH, aI, d3 int32
	var d4, d5, d6, d7, d8, cD, cE, cF, d9, ea, g, eb, cG, ec, cH, cI int32
	var ed, ee, ef, n, o, aJ, aK, aL, eg, eh, aM, aN, aO, ei, ej, aP int32
	var aQ, aR, ek, el, aS, aT, aU, em, en, aV, aW, aX, eo, ep, aY, aZ int32
	var a0, eq, er, a1, a2, a3, es, et, a4, a5, a6, eu, ev, ew, p, i int32
	var q, cJ, cK, cL, cM, ex, cN, cO, cP, cQ, ey, cR, cS, cT, cU, cV int32
	var cW, K, cX, cY int32
	var ez, eA, L, eB, eC, cZ, c0, eD, eE, eF, eG, N, c1, eH, eI, eJ int64
	var eK, a7, c2, c3, eL, eM, eN, eO, O, c4, eP, eQ, eR, eS, eT, eU int64
	var eV, c5, eW int64
	var eX, eY, eZ, a8, e0, e1, e2, c6, e3, e4, e5, c7, e6, e7, e8 float64
	_ = dm
	c8 = m.G0
	c = c8 - 128
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	e = b + l3
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if a9 != 0 {
		d = a9
		goto C
	}
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = eA
	ba = c + 96
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	bb = A + l3
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+64))
	if bc != 0 {
		bE = bc
		goto D
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if bd == 5 {
		S = 0
		goto q
	}
	eX = *(*float64)(unsafe.Add(a, uint32(ba)))
	ae = base.I32_trunc_sat_f64_u(eX)
	be = 2147483647
	if uint32(ae) < uint32(be) {
		goto E
	}
	w = be
F:
	af = *(*int32)(unsafe.Add(a, uint32(A+ae)))
	if bd != 67 {
		goto G
	}
	bf = 1
	bg = af << (uint(bf) % 32)
	if bf <= bg {
		goto H
	}
	D = 374761393
g:
	bC = (int32(uint32(D)>>15) ^ D) * -2048144777
	bD = (int32(uint32(bC)>>13) ^ bC) * -1028477379
	S = int32(uint32(bD)>>16) ^ bD
q:
	*(*int32)(unsafe.Add(a, uint32(bb)+64)) = S
	bE = S
D:
	d = bE
C:
	db = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch db + -6 {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
b:
	eS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eV
	Fn1268(m, l0, c+16, c, d, l3)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto r
	}
a:
	m.G0 = c + 128
	return
E:
	w = ae
	goto F
G:
	al = w + af
	if af < 4 {
		R = w
		am = 374761393
		goto K
	}
	Q = w
	bw = 374761393
L:
	bx = Q + 4
	c9 = *(*int32)(unsafe.Add(a, uint32(A+4+Q)))
	by = base.I32_rotl(c9*-1028477379+bw, int32(17)) * 668265263
	if Q+8 <= al {
		Q = bx
		bw = by
		goto L
	}
	R = bx
	am = by
K:
	if al == R {
		an = am
		goto M
	}
	da = *(*int32)(unsafe.Add(a, uint32(A+R)+4))
	bz = -1
	an = base.I32_rotl(da&int32(int64(bz<<(uint((al-R)<<3)%32))^int64(bz))*-1028477379+am, int32(17)) * 668265263
M:
	bA = (int32(uint32(an)>>15) ^ an) * -2048144777
	bB = (int32(uint32(bA)>>13) ^ bA) * -1028477379
	S = int32(uint32(bB)>>16) ^ bB
	goto q
H:
	bh = w + bg
	bi = 0
	bj = bi
	ag = bi
	B = w + 2
	ah = 374761393
N:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(A+B+2))))
	bl = int32(int64(bk&255<<(uint(ag)%32)) | int64(bj))
	bm = ag + 8
	if bm != 32 {
		ai = bl
		P = bm
		C = ah
		goto O
	}
	bn = 0
	ai = bn
	P = bn
	C = base.I32_rotl(bl*-1028477379+ah, int32(17)) * 668265263
O:
	bo = int32(uint32(bk) >> 8)
	if bo == 0 {
		aj = ai
		ak = P
		goto P
	}
	bp = int32(int64(bo<<(uint(P)%32)) | int64(ai))
	bq = P + 8
	if bq == 32 {
		goto Q
	}
	aj = bp
	ak = bq
P:
	if bh <= B {
		goto R
	}
	bt = aj
	bu = ak
	bv = C
S:
	bj = bt
	ag = bu
	B = B + 2
	ah = bv
	goto N
R:
	if ak == 0 {
		D = C
		goto g
	}
	D = base.I32_rotl(aj*-1028477379+C, int32(17)) * 668265263
	goto g
Q:
	br = base.I32_rotl(bp*-1028477379+C, int32(17)) * 668265263
	bs = 0
	if B < bh {
		bt = bs
		bu = bs
		bv = br
		goto S
	}
	D = br
	goto g
c:
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if cJ != base.I32_trunc_sat_f64_u(e7) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e+h<<2&28))) = i | h<<16
	cK = c + 112
	cL = 0
	cM = *(*int32)(unsafe.Add(a, _consts[66]))
	if cM == cL {
		goto U
	}
	ex = *(*int32)(unsafe.Add(a, _consts[0]))
	cR = cM
	cS = ex
V:
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(cK))) = c5
	*(*int64)(unsafe.Add(a, uint32(cK)+8)) = c5
	cT = 15
	cU = d ^ j<<(uint(cT)%32)
	cV = (int32(uint32(cU)>>(uint(cT)%32)) ^ cU) * -2048144777
	cW = (int32(uint32(cV)>>13) ^ cV) * -1028477379
	K = cS + cR + (int32(uint32(cW)>>16)^cW)&4095*20
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = cJ
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = -3
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(K))) = j
T:
	cX = b + as
	cY = i << 3
	eW = int64(*(*uint8)(unsafe.Add(a, uint32(cX+i+cY&524224))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eW
	e8 = *(*float64)(unsafe.Add(a, uint32(cX+cY+p&65528+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e8
	goto a
s:
	if k == 0 {
		goto b
	}
	r = b + k
	h = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	if h == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bU != 0 {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(e+h<<2&28)))
	if int32(uint32(at)>>16) != h {
		goto t
	}
	bW = b + as
	bX = at & 65535
	bY = bX << 3
	eB = int64(*(*uint8)(unsafe.Add(a, uint32(bW+bX+bY&524224))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eB
	e1 = *(*float64)(unsafe.Add(a, uint32(bW+bY+at&65528+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e1
	goto a
J:
	e0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bR = base.I32_trunc_sat_f64_u(e0)
	bS = 2147483647
	if uint32(bR) < uint32(bS) {
		goto W
	}
	bT = bS
X:
	bU = 1
	bV = 0
	k = bT
	goto s
I:
	dc = 0
	bF = *(*int32)(unsafe.Add(a, _consts[67]))
	if bF == dc {
		goto b
	}
	dd = 0
	de = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if de&64 == dd {
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(b+bF)))
	if df == 0 {
		goto b
	}
	eY = *(*float64)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, _consts[69]))
	if bG != 0 {
		bH = bG
		goto Y
	}
	Fn1222(m, c+112)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, _consts[69]))
	bH = dg
Y:
	dh = *(*int32)(unsafe.Add(a, _consts[70]))
	ao = base.I32_trunc_sat_f64_u(eY)
	bI = 2147483647
	if uint32(ao) < uint32(bI) {
		goto Z
	}
	ap = bI
aa:
	bJ = (int32(uint32(ap)>>16) ^ ap) * 2146121005
	bK = (dh + -1) & (int32(uint32(bJ)>>15) ^ bJ ^ 6)
	bL = *(*int32)(unsafe.Add(a, uint32(b+bH+bK<<2)))
	if bL == 0 {
		goto b
	}
	di = *(*int32)(unsafe.Add(a, _consts[67]))
	bM = bL
	bN = bK
	T = di
ab:
	aq = b + T + bM<<4
	L = *(*int64)(unsafe.Add(a, uint32(aq+-8)))
	if 18444492273895866367 < uint64(L) {
		goto ac
	}
	a8 = base.F64_reinterpret_i64(L)
	ar = T
u:
	if base.I32_trunc_sat_f64_u(a8) != ao {
		goto v
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+4))))
	if dk&255 != 6 {
		goto v
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aq)))
	bU = 0
	bV = 65536
	k = dl
	goto s
Z:
	ap = ao
	goto aa
ac:
	if L&4398046511104 != 0 {
		bO = c + 112
		*(*int64)(unsafe.Add(a, uint32(bO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
		dj = *(*int32)(unsafe.Add(a, _consts[67]))
		eZ = *(*float64)(unsafe.Add(a, uint32(c)+112))
		a8 = eZ
		ar = dj
		goto u
	}
	a8 = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	ar = T
	goto u
v:
	dm = 0
	dn = *(*int32)(unsafe.Add(a, _consts[69]))
	do = *(*int32)(unsafe.Add(a, _consts[70]))
	bP = (do + -1) & (bN + 1)
	bQ = *(*int32)(unsafe.Add(a, uint32(b+dn+bP<<2)))
	if bQ != 0 {
		bM = bQ
		bN = bP
		T = ar
		goto ab
	}
	goto b
W:
	bT = bR
	goto X
t:
	j = bV | h
	s = l3 + 32
	U = s
ad:
	V = b + U
	dp = *(*int32)(unsafe.Add(a, uint32(V)))
	if dp == j {
		goto ae
	}
	if !(l3+48 <= U) {
		U = U + 16
		goto ad
	}
d:
	dM = 0
	ce = *(*int32)(unsafe.Add(a, _consts[66]))
	if ce == dM {
		goto f
	}
	cf = 15
	cg = j<<(uint(cf)%32) ^ d
	ch = (int32(uint32(cg)>>(uint(cf)%32)) ^ cg) * -2048144777
	ci = (int32(uint32(ch)>>13) ^ ch) * -1028477379
	cj = ce + (int32(uint32(ci)>>16)^ci)&4095*20
	y = b + cj
	dN = *(*int32)(unsafe.Add(a, uint32(y)))
	if dN != j {
		goto f
	}
	dO = *(*int32)(unsafe.Add(a, uint32(y)+16))
	e4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if dO != base.I32_trunc_sat_f64_u(e4) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if G != -3 {
		goto af
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(e+h<<2&28))) = Y | h<<16
	ck = b + as
	cl = Y << 3
	eK = int64(*(*uint8)(unsafe.Add(a, uint32(Y+ck+cl&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eK
	e5 = *(*float64)(unsafe.Add(a, uint32(ck+cl+Y&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e5
	goto a
ae:
	t = *(*int32)(unsafe.Add(a, uint32(V+4)))
	x = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dq = base.B2i32(t == x)
	W = *(*int32)(unsafe.Add(a, uint32(V+12)))
	E = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if E < 65536 {
		goto h
	}
	if W != -1 {
		goto h
	}
	bZ = 0
	if dq|base.B2i32(x == bZ) == bZ {
		goto h
	}
	au = E & 65535
	b0 = b + t
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(b0)+6)))
	if int32(uint32(E)>>16) != dr {
		b3 = au
		goto w
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	b1 = b + ds
	b2 = au << 3
	eC = int64(*(*uint8)(unsafe.Add(a, uint32(b1+au+b2&524224))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eC
	e2 = *(*float64)(unsafe.Add(a, uint32(b1+b2+E&65528+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e2
	goto a
x:
	X = b + t
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(X)+6)))
	if b7 != 0 {
		goto ag
	}
	ay = *(*int32)(unsafe.Add(a, uint32(X)+12))
	az = l * 20
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b+ay+az+16))))
	if dC&1 == 0 {
		goto ah
	}
	b8 = ay
	b9 = az + 8
ai:
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 6
	ca = *(*int32)(unsafe.Add(a, uint32(b+b9+b8)))
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = base.F64_convert_i32_u(ca)
	if ca != 0 {
		goto aj
	}
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c0
	goto a
y:
	dB = *(*int32)(unsafe.Add(a, uint32(b5+b6*F)))
	if dB != d {
		goto d
	}
	l = F
	goto x
ak:
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	if uint32(dy) <= uint32(F) {
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, _consts[61]))
	dA = *(*int32)(unsafe.Add(a, uint32(b+dz+aw&65535*24)+8))
	b5 = b + dA + 8
	b6 = 12
	goto y
al:
	dw = *(*int32)(unsafe.Add(a, _consts[62]))
	if W != dw {
		goto d
	}
	if x == 0 {
		goto am
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(b+x)+4)))
	if dx&16 == 0 {
		goto d
	}
am:
	if t != 0 {
		l = av
		goto x
	}
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cZ
	*(*int64)(unsafe.Add(a, uint32(l0))) = cZ
	goto a
z:
	ax = b + b4
	if aw&65535 != 0 {
		goto ak
	}
	du = *(*int32)(unsafe.Add(a, uint32(ax)))
	if du <= F {
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	b5 = b + dv
	b6 = 20
	goto y
w:
	if t == x {
		goto an
	}
	if x != 0 {
		goto d
	}
an:
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(b+t)+6)))
	aw = dt
	F = b3
	b4 = t
	goto z
h:
	av = E & 65535
	if -1 < W {
		goto al
	}
	if W == -2 {
		aw = h
		F = av
		b4 = k
		goto z
	}
	b3 = av
	goto w
ao:
	dL = *(*int32)(unsafe.Add(a, uint32(X)+12))
	cc = b + dL
	cd = l << 3
	eJ = int64(*(*uint8)(unsafe.Add(a, uint32(cc+l+cd&524224))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eJ
	e3 = *(*float64)(unsafe.Add(a, uint32(cc+cd+l&65528+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e3
	goto a
ah:
	dJ = m.G0
	f = dJ - 48
	m.G0 = f
	dK = *(*int32)(unsafe.Add(a, _consts[0]))
	cb = dK + (ay + az)
	c6 = *(*float64)(unsafe.Add(a, uint32(cb)+8))
	N = int64(*(*uint8)(unsafe.Add(a, uint32(cb)+17)))
	if N != 58 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = N
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = c6
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = N
	c1 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = c1
	*(*int64)(unsafe.Add(a, uint32(f))) = c1
	Fn2591(m, f+32, f)
	a = m.M
	eH = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eI
aq:
	m.G0 = f + 48
	goto a
ag:
	dD = 0
	dE = *(*int32)(unsafe.Add(a, _consts[61]))
	dF = *(*int32)(unsafe.Add(a, uint32(b+dE+b7*24)+8))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b+dF+l*12+16))))
	if dG&1 == dD {
		goto ao
	}
	dH = *(*int32)(unsafe.Add(a, uint32(X)+12))
	b8 = dH
	b9 = l<<3 + l&65528 + 8
	goto ai
aj:
	eD = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = eG
	Fn1693(m, l0, c+80, c+64)
	a = m.M
	dI = m.ExcPending
	if dI == 0 {
		goto a
	}
r:
	return
ap:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*float64)(unsafe.Add(a, uint32(l0))) = c6
	goto aq
f:
	ed = 0
	ee = *(*int32)(unsafe.Add(a, _consts[61]))
	ef = *(*int32)(unsafe.Add(a, uint32(b+ee+h*24)+8))
	n = b + ef + 8
	o = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aJ == ed {
		goto i
	}
	aK = aJ & 65535
	if uint32(o) <= uint32(aK) {
		goto i
	}
	aL = n + aK*12
	eg = *(*int32)(unsafe.Add(a, uint32(aL)))
	if eg != d {
		goto i
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+8)))
	if eh&1 == 0 {
		p = aJ
		i = aK
		q = aL
		goto c
	}
i:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aM == 0 {
		goto j
	}
	aN = aM & 65535
	if uint32(o) <= uint32(aN) {
		goto j
	}
	aO = n + aN*12
	ei = *(*int32)(unsafe.Add(a, uint32(aO)))
	if ei != d {
		goto j
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+8)))
	if ej&1 == 0 {
		p = aM
		i = aN
		q = aO
		goto c
	}
j:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aP == 0 {
		goto k
	}
	aQ = aP & 65535
	if uint32(o) <= uint32(aQ) {
		goto k
	}
	aR = n + aQ*12
	ek = *(*int32)(unsafe.Add(a, uint32(aR)))
	if ek != d {
		goto k
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+8)))
	if el&1 == 0 {
		p = aP
		i = aQ
		q = aR
		goto c
	}
k:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aS == 0 {
		goto l
	}
	aT = aS & 65535
	if uint32(o) <= uint32(aT) {
		goto l
	}
	aU = n + aT*12
	em = *(*int32)(unsafe.Add(a, uint32(aU)))
	if em != d {
		goto l
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+8)))
	if en&1 == 0 {
		p = aS
		i = aT
		q = aU
		goto c
	}
l:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aV == 0 {
		goto m
	}
	aW = aV & 65535
	if uint32(o) <= uint32(aW) {
		goto m
	}
	aX = n + aW*12
	eo = *(*int32)(unsafe.Add(a, uint32(aX)))
	if eo != d {
		goto m
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+8)))
	if ep&1 == 0 {
		p = aV
		i = aW
		q = aX
		goto c
	}
m:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aY == 0 {
		goto n
	}
	aZ = aY & 65535
	if uint32(o) <= uint32(aZ) {
		goto n
	}
	a0 = n + aZ*12
	eq = *(*int32)(unsafe.Add(a, uint32(a0)))
	if eq != d {
		goto n
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+8)))
	if er&1 == 0 {
		p = aY
		i = aZ
		q = a0
		goto c
	}
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if a1 == 0 {
		goto o
	}
	a2 = a1 & 65535
	if uint32(o) <= uint32(a2) {
		goto o
	}
	a3 = n + a2*12
	es = *(*int32)(unsafe.Add(a, uint32(a3)))
	if es != d {
		goto o
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+8)))
	if et&1 == 0 {
		p = a1
		i = a2
		q = a3
		goto c
	}
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if a4 == 0 {
		goto b
	}
	a5 = a4 & 65535
	if uint32(o) <= uint32(a5) {
		goto b
	}
	a6 = n + a5*12
	eu = *(*int32)(unsafe.Add(a, uint32(a6)))
	if eu != d {
		goto b
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+8)))
	if ev&1 == 0 {
		p = a4
		i = a5
		q = a6
		goto c
	}
	goto b
af:
	aA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aA != 0 {
		goto p
	}
	dP = *(*int32)(unsafe.Add(a, _consts[62]))
	if G != dP {
		goto p
	}
	cm = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+cm)+4)))
	cn = 0
	if (int32(uint32(dQ)>>4)|base.B2i32(cm == cn))&1 == cn {
		goto p
	}
	co = *(*int32)(unsafe.Add(a, uint32(b+s)))
	if co != 0 {
		goto ar
	}
	cp = s
as:
	if co != j {
		goto at
	}
	cq = s
au:
	aB = b + cq
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = G
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(aB)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(aB))) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	goto a
p:
	H = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*int32)(unsafe.Add(a, uint32(u+k)+8))
	aC = u + cj
	I = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+8)))
	aa = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if -1 < aD {
		goto av
	}
	if aD == -2 {
		aE = k
		goto A
	}
	if aa != Z {
		goto aw
	}
	aE = aa
A:
	ab = u + aE
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+6)))
	if cr != 0 {
		goto ax
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if dR <= I {
		z = H
		goto e
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	cs = u + dS
	ct = 20
ay:
	dW = *(*int32)(unsafe.Add(a, uint32(cs+ct*I)))
	if dW == d {
		goto az
	}
	cu = 0
aA:
	J = cu
aB:
	if J == 0 {
		goto f
	}
	if G != -2 {
		goto aC
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[61]))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	if aF != 0 {
		goto aD
	}
	cw = r + 12
aE:
	d0 = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = J + -1
	if aF != 0 {
		goto aF
	}
	cy = 20
aG:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(b+d0+cx*cy+16))))
	if d1&1 != 0 {
		aG = k
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e+h<<2&28))) = cx | h<<16
	aG = k
B:
	if J != -1 {
		goto aH
	}
	c2 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c2
	*(*int64)(unsafe.Add(a, uint32(l0))) = c2
	goto a
ar:
	cp = l3 + 48
	goto as
at:
	cq = cp
	goto au
e:
	J = z
	goto aB
av:
	dX = *(*int32)(unsafe.Add(a, _consts[62]))
	if aD != dX {
		z = H
		goto e
	}
	if Z == 0 {
		goto aI
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(u+Z)+4)))
	if dY&16 == 0 {
		z = H
		goto e
	}
aI:
	if aa != 0 {
		goto aJ
	}
	cv = -1
aK:
	z = cv
	goto e
aw:
	if Z != 0 {
		z = H
		goto e
	}
	aE = aa
	goto A
ax:
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if uint32(dT) <= uint32(I) {
		z = H
		goto e
	}
	dU = *(*int32)(unsafe.Add(a, _consts[61]))
	dV = *(*int32)(unsafe.Add(a, uint32(u+dU+cr*24)+8))
	cs = u + dV + 8
	ct = 12
	goto ay
az:
	cu = I + 1
	goto aA
aJ:
	cv = I + 1
	goto aK
aC:
	d2 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(b+s)))
	if cz != 0 {
		goto aL
	}
	cA = s
aM:
	if cz != j {
		goto aN
	}
	cB = s
aO:
	ac = b + cB
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = d2
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(ac))) = j
	aG = aA
	goto B
aD:
	cw = b + dZ + aF*24 + 8
	goto aE
aF:
	cy = 12
	goto aG
aL:
	cA = l3 + 48
	goto aM
aN:
	cB = cA
	goto aO
aH:
	v = J + -1
	ad = b + aG
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+6)))
	if cC != 0 {
		goto aP
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	aI = v * 20
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+aH+aI+16))))
	if d3&1 == 0 {
		goto aQ
	}
	cD = aI + 8
	cE = aH
aR:
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 6
	cF = *(*int32)(unsafe.Add(a, uint32(b+cD+cE)))
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = base.F64_convert_i32_u(cF)
	if cF != 0 {
		goto aS
	}
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c3
	*(*int64)(unsafe.Add(a, uint32(l0))) = c3
	goto a
aT:
	ec = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	cH = b + ec
	cI = v << 3
	eR = int64(*(*uint8)(unsafe.Add(a, uint32(cH+v+cI&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eR
	e6 = *(*float64)(unsafe.Add(a, uint32(cH+cI+v&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e6
	goto a
aQ:
	ea = m.G0
	g = ea - 48
	m.G0 = g
	eb = *(*int32)(unsafe.Add(a, _consts[0]))
	cG = eb + (aH + aI)
	c7 = *(*float64)(unsafe.Add(a, uint32(cG)+8))
	O = int64(*(*uint8)(unsafe.Add(a, uint32(cG)+17)))
	if O != 58 {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = O
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = c7
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = O
	c4 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = c4
	*(*int64)(unsafe.Add(a, uint32(g))) = c4
	Fn2591(m, g+32, g)
	a = m.M
	eP = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eQ
aV:
	m.G0 = g + 48
	goto a
aP:
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[61]))
	d6 = *(*int32)(unsafe.Add(a, uint32(b+d5+cC*24)+8))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(b+d6+v*12+16))))
	if d7&1 == d4 {
		goto aT
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	cD = v<<3 + v&-8 + 8
	cE = d8
	goto aR
aS:
	eL = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = eO
	Fn1693(m, l0, c+48, c+32)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto r
	}
	goto a
aU:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*float64)(unsafe.Add(a, uint32(l0))) = c7
	goto aV
U:
	cN = 0
	cO = 81920
	cP = Fn2503(m, cO, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[66])) = cP
	cQ = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, cP+cQ, cN, cO)
	ey = *(*int32)(unsafe.Add(a, _consts[66]))
	cR = ey
	cS = cQ
	goto V
}
func Fn1700(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, F, G, p, H, I, J, K, L, N, O, P, Q, R, c, S int64
	var T, U, V, W, X, Y, Z, q, aa, ab, ac, ad, ae, af, ag, ah int64
	var ai, aj, d, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, e, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var f, aM, aN, aO, aP, aQ, aR, h, aS, aT, aU, aV, aW, aX, i, aY int64
	var aZ, a0, a1, a2, a3, j, a4, a5, a6, a7, a8, a9 int64
	var ba, b, r, bb, bc, bd, be, bf, s, t, bg, bh, bi, bj, bk, bl int32
	var bm, u, v, bn, bo, bp, bq, br, bs, w, x, bt, bu, bv, k, bw int32
	var bx, by, l, bz, bA, bB, n, bC, bD, bE, y, bF, bG, bH, bI, z int32
	var A, bJ, bK, bL, bM, o, bN, bO, bP, bQ int32
	var B, C, bR, D, E, bS, bT, bU, bV float64
	_, _, _, _ = bx, bA, bD, bO
	g = 0
	ba = m.G0
	b = ba - 976
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = g
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch r + -11 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	if r == 72 {
		goto k
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	Fn2612(m, b+880, b+128, 119712, 1483424)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if bq == 6 {
		goto l
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	Fn1681(m, b+848, b+112, b+96, b+80)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
m:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
b:
	m.G0 = b + 976
	return
e:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9
	goto b
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = j
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	Fn1621(m, b+912, b+176, b+160, b+144)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto e
f:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a3
	goto b
d:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	Fn1568(m, b+912, b+400, b+384, b+368)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto f
k:
	bE = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	bU = *(*float64)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(y+base.I32_trunc_sat_f64_u(bU))+12))
	if bF == bE {
		goto n
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aF
	Fn2612(m, b+896, b+768, 119712, 1481984)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if bH == 6 {
		goto o
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aL
	Fn1681(m, b+848, b+752, b+736, b+720)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
g:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aR
p:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
	goto b
q:
	bB = m.G0
	n = bB - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(n))) = 16784570
	bC = *(*int32)(unsafe.Add(a, _consts[37]))
	bD = Fn2475(m, bC, 16784588, n)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	by = m.G0
	l = by - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(l))) = 16784570
	bz = *(*int32)(unsafe.Add(a, _consts[37]))
	bA = Fn2475(m, bz, 16784588, l)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bv = m.G0
	k = bv - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(k))) = 16784570
	bw = *(*int32)(unsafe.Add(a, _consts[37]))
	bx = Fn2475(m, bw, 16784588, k)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Z
	Fn1507(m, b+816, b+576)
	a = m.M
	q = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(q+-1) {
		goto t
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+816))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto h
	}
	goto d
i:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = G
	Fn1507(m, b+864, b+352)
	a = m.M
	p = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if 1 < uint64(p+-1) {
		goto u
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+864))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) != 1 {
		goto c
	}
v:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = K
	Fn2612(m, b+896, b+320, 119712, 1481840)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if bd == 6 {
		goto w
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	Fn1681(m, b+848, b+304, b+288, b+272)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
x:
	W = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = X
	goto e
u:
	if p == 0 {
		goto c
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	bb = Fn2487(m, b+336)
	a = m.M
	if bb == 0 {
		goto c
	}
	goto v
a:
	return
w:
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = *(*float64)(unsafe.Add(a, uint32(b)+896))
	s = base.I32_trunc_sat_f64_u(bR)
	t = *(*int32)(unsafe.Add(a, uint32(bf+s)))
	if 1843 <= uint32(t) {
		goto s
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	bg = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[71])))
	m.T0[bg].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+848, base.I64_extend_i32_u(s)|4294967296, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto x
h:
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ad
	Fn2612(m, b+896, b+544, 119712, 1481912)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if bk == 6 {
		goto y
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aj
	Fn1681(m, b+848, b+528, b+512, b+496)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
z:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ap
	goto f
t:
	if q == 0 {
		goto d
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ab
	bi = Fn2487(m, b+560)
	a = m.M
	if bi == 0 {
		goto d
	}
	goto h
y:
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	bS = *(*float64)(unsafe.Add(a, uint32(b)+896))
	u = base.I32_trunc_sat_f64_u(bS)
	v = *(*int32)(unsafe.Add(a, uint32(bm+u)))
	if 1843 <= uint32(v) {
		goto r
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	bn = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[71])))
	m.T0[bn].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+848, base.I64_extend_i32_u(u)|4294967296, b+480, b+464, b+448, b+432, b+416)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto z
l:
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	bT = *(*float64)(unsafe.Add(a, uint32(b)+880))
	w = base.I32_trunc_sat_f64_u(bT)
	x = *(*int32)(unsafe.Add(a, uint32(bs+w)))
	if 1843 <= uint32(x) {
		goto q
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	bt = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[71])))
	m.T0[bt].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+848, base.I64_extend_i32_u(w)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto m
A:
	bM = m.G0
	o = bM - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(o))) = 16784570
	bN = *(*int32)(unsafe.Add(a, _consts[37]))
	bO = Fn2475(m, bN, 16784588, o)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = h
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = h
	Fn1223(m, b+912, b+624, b+608, b+592)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto p
o:
	bV = *(*float64)(unsafe.Add(a, uint32(b)+896))
	z = base.I32_trunc_sat_f64_u(bV)
	A = *(*int32)(unsafe.Add(a, uint32(y+z)))
	if 1843 <= uint32(A) {
		goto A
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = f
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	bJ = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[71])))
	m.T0[bJ].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+848, base.I64_extend_i32_u(z)|4294967296, b+704, b+688, b+672, b+656, b+640)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn1713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, C, D, l, E, F, G, H, I, J, K, L, N, O, P, Q int64
	var d, R, S, T, U, V, W, X, Y, Z, aa, n, ab, ac, ad, ae int64
	var af, ag, ah, ai, aj, ak, al, am, e, an, ao, ap, aq, ar, as, at int64
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, f, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, g, aX int64
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int64
	var bt, b, o, bu, bv, bw, bx, by, p, q, bz, bA, bB, bC, bD, bE int32
	var bF, r, s, bG, bH, bI, bJ, bK, bL, t, u, bM, bN, bO, h, bP int32
	var bQ, bR, i, bS, bT, bU, j, bV, bW, bX, v, bY, bZ, b0, b1, w int32
	var x, b2, b3, b4, b5, k, b6, b7, b8, b9 int32
	var y, z, ca, A, B, cb, cc, cd, ce float64
	_, _, _, _ = bQ, bT, bW, b7
	c = 0
	bt = m.G0
	b = bt - 976
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch o + -11 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	if o == 72 {
		goto k
	}
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aw
	Fn2612(m, b+896, b+144, 119712, 1484360)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if bJ == 6 {
		goto l
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	Fn1688(m, b+864, b+128, b+112, b+96, b+80)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
m:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
b:
	m.G0 = b + 976
	return
e:
	br = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bs
	goto b
c:
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bq
	Fn1621(m, b+928, b+192, b+176, b+160)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto e
f:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
	goto b
d:
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bi
	Fn1568(m, b+928, b+432, b+416, b+400)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto f
k:
	bX = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	cd = *(*float64)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(v+base.I32_trunc_sat_f64_u(cd))+12))
	if bY == bX {
		goto n
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aO
	Fn2612(m, b+912, b+832, 119712, 1482200)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if b0 == 6 {
		goto o
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aW
	Fn1688(m, b+864, b+816, b+800, b+784, b+768)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
g:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a4
p:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bc
	goto b
q:
	bU = m.G0
	j = bU - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(j))) = 16784570
	bV = *(*int32)(unsafe.Add(a, _consts[37]))
	bW = Fn2475(m, bV, 16784588, j)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bR = m.G0
	i = bR - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(i))) = 16784570
	bS = *(*int32)(unsafe.Add(a, _consts[37]))
	bT = Fn2475(m, bS, 16784588, i)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bO = m.G0
	h = bO - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(h))) = 16784570
	bP = *(*int32)(unsafe.Add(a, _consts[37]))
	bQ = Fn2475(m, bP, 16784588, h)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aa
	Fn1507(m, b+848, b+624)
	a = m.M
	n = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(n+-1) {
		goto t
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+848))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto h
	}
	goto d
i:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = D
	Fn1507(m, b+880, b+384)
	a = m.M
	l = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(l+-1) {
		goto u
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+880))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) != 1 {
		goto c
	}
v:
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = H
	Fn2612(m, b+912, b+352, 119712, 1482056)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if bw == 6 {
		goto w
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Q
	Fn1688(m, b+864, b+336, b+320, b+304, b+288)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
x:
	X = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Y
	goto e
u:
	if l == 0 {
		goto c
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = F
	bu = Fn2487(m, b+368)
	a = m.M
	if bu == 0 {
		goto c
	}
	goto v
a:
	return
w:
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	ca = *(*float64)(unsafe.Add(a, uint32(b)+912))
	p = base.I32_trunc_sat_f64_u(ca)
	q = *(*int32)(unsafe.Add(a, uint32(by+p)))
	if 1843 <= uint32(q) {
		goto s
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	bz = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[71])))
	m.T0[bz].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+864, base.I64_extend_i32_u(p)|8589934592, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto x
h:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ae
	Fn2612(m, b+912, b+592, 119712, 1482128)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if bD == 6 {
		goto y
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = am
	Fn1688(m, b+864, b+576, b+560, b+544, b+528)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
z:
	at = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = au
	goto f
t:
	if n == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ac
	bB = Fn2487(m, b+608)
	a = m.M
	if bB == 0 {
		goto d
	}
	goto h
y:
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	cb = *(*float64)(unsafe.Add(a, uint32(b)+912))
	r = base.I32_trunc_sat_f64_u(cb)
	s = *(*int32)(unsafe.Add(a, uint32(bF+r)))
	if 1843 <= uint32(s) {
		goto r
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	bG = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[71])))
	m.T0[bG].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+864, base.I64_extend_i32_u(r)|8589934592, b+512, b+496, b+480, b+464, b+448)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto z
l:
	bL = *(*int32)(unsafe.Add(a, _consts[0]))
	cc = *(*float64)(unsafe.Add(a, uint32(b)+896))
	t = base.I32_trunc_sat_f64_u(cc)
	u = *(*int32)(unsafe.Add(a, uint32(bL+t)))
	if 1843 <= uint32(u) {
		goto q
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = f
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	bM = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[71])))
	m.T0[bM].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+864, base.I64_extend_i32_u(t)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto m
A:
	b5 = m.G0
	k = b5 - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(k))) = 16784570
	b6 = *(*int32)(unsafe.Add(a, _consts[37]))
	b7 = Fn2475(m, b6, 16784588, k)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ba
	Fn1223(m, b+928, b+672, b+656, b+640)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto p
o:
	ce = *(*float64)(unsafe.Add(a, uint32(b)+912))
	w = base.I32_trunc_sat_f64_u(ce)
	x = *(*int32)(unsafe.Add(a, uint32(v+w)))
	if 1843 <= uint32(x) {
		goto A
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g
	b2 = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[71])))
	m.T0[b2].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+864, base.I64_extend_i32_u(w)|8589934592, b+752, b+736, b+720, b+704, b+688)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn2602(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var fa, b, fb, W, fc, fd, b3, b4, b5, fe, ff, fg, o, p, fh, fi int32
	var fj, b6, fk, X, b7, h, D, E, b8, b9, fl, q, F, fm, fn, fo int32
	var aJ, fp, ca, aK, Y, fq, fr, cb, fs, ft, fu, fv, cc, cd, aL, Z int32
	var fw, fx, fy, ce, fz, r, G, fA, fB, fC, aM, fD, cf, aN, aa, fE int32
	var fF, cg, fG, fH, fI, fJ, H, fK, ch, ci, cj, ck, cl, cm, cn, co int32
	var fL, s, I, fM, fN, fO, aO, fP, cp, aP, ab, fQ, fR, cq, fS, fT int32
	var fU, fV, cr, cs, aQ, ac, fW, fX, fY, ct, fZ, t, J, f0, f1, f2 int32
	var aR, f3, cu, aS, ad, f4, f5, cv, f6, f7, f8, f9, f, ga, ae, cw int32
	var af, cx, cy, gb, cz, aT, aU, ag, aV, ah, gc, cA, gd, cB, ge, gf int32
	var aW, aX, cC, aY, aZ, cD, gg, cE, ai, cF, a0, gh, gi, gj, cG, gk int32
	var u, v, cH, g, d, K, gl, cI, cJ, gm, w, L, gn, gp, gq, a1 int32
	var gr, cK, a2, aj, gs, gt, cL, gu, gv, gw, gx, cM, cN, a3, ak, gy int32
	var gz, gA, cO, gB, x, N, gC, gD, gE, a4, gF, cP, a5, al, gG, gH int32
	var cQ, gI, gJ, gK, gL, O, gM, cR, cS, cT, cU, cV, cW, cX, cY, gN int32
	var y, P, gO, gP, gQ, a6, gR, cZ, a7, am, gS, gT, c0, gU, gV, gW int32
	var gX, c1, c2, a8, an, gY, gZ, g0, c3, g1, z, Q, g2, g3, g4, a9 int32
	var g5, c4, ba, ao, g6, g7, c5, g8, g9, ha, hb, c, i, c6, c7, c8 int32
	var bb, bc, c9, ap, aq, ar, hc, da, hd, db, he, hf, bd, be, dc, bf int32
	var bg, dd, hg, de, df, bh, dg, hh, dh, bi, bj, as, bk, at, hi, di int32
	var hj, dj, hk, hl, bl, bm, dk, bn, bo, dl, hm, dm, dn, hn, R, do int32
	var dp, dq, S, A, ho, bp, dr, ds, hp, B, T, hq, hr, hs, bq, ht int32
	var dt, br, au, hu, hv, du, hw, hx, hy, hz, dv, dw, bs, av, hA, hB int32
	var hC, dx, hD, C, U, hE, hF, hG, bt, hH, dy, bu, aw, hI, hJ, dz int32
	var hK, hL, hM, hN, ax, hO, hP, dA int32
	var dB, hQ, hR, bv, hS, hT, dC, bw, hU, hV, dD, dE, bx, dF, by, dG int64
	var dH, ay, dI, dJ, dK, hW, hX, hY, dL, bz, hZ, h0, dM, dN, bA, dO int64
	var bB, dP, dQ, az, dR, dS, dT, h1, h2, h3, dU, bC, h4, h5, dV, dW int64
	var bD, dX, bE, dY, dZ, aA, d0, d1, d2, h6, h7, h8, d3, bF, h9, ia int64
	var d4, d5, bG, d6, bH, d7, d8, aB, d9, ea, eb, ib, bI, aC, e, j int64
	var ic, ec, ed, id, ie, ee, ig, ih, ef, bJ, ii, ij, eg, eh, bK, ei int64
	var bL, ej, ek, aD, el, em, en, ik, il, im, eo, bM, in, io, ep, eq int64
	var bN, er, bO, es, et, aE, eu, ev, ew, ip, iq, ir, ex, bP, is, it int64
	var ey, ez, bQ, eA, bR, eB, eC, aF, eD, eE, eF, iu, iv, iw, eG, bS int64
	var ix, iy, eH, eI, bT, eJ, bU, eK, eL, aG, eM, eN, eO, iz, bV, V int64
	var k, eP, iA, iB, eQ, bW, iC, iD, eR, eS, bX, eT, bY, eU, eV, aH int64
	var eW, eX, eY, iE, iF, iG, eZ, bZ, iH, iI, e0, e1, b0, e2, b1, e3 int64
	var e4, aI, e5, e6, e7, iJ int64
	var iK, iL, e8, b2, l, iM, iN, n, e9, iO, iP float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fi, fn, fs, fv, fB, fG, fJ, fN, fS, fV, f1, f6, f9, gl, gp, gu
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gx, gD, gI, gL, gP, gU, gX, g3, g8, hb, hr, hw, hz, hF, hK, hN
	fa = m.G0
	b = fa - 64
	m.G0 = b
	dB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dB != 1 {
		goto L
	}
	iK = *(*float64)(unsafe.Add(a, uint32(l1)))
	Fn2599(m, l0, iK)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto c
	}
g:
	m.G0 = b + 64
	return
L:
	W = base.I32_wrap_i64(dB)
	if W&-129 != 67 {
		goto M
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hR
	goto g
c:
	return
M:
	switch W {
	case 0:
		S = 16784488
		goto d
	case 1, 3, 4, 5, 6:
		goto h
	case 2:
		goto N
	case 7:
		goto O
	default:
	}
	if W != 72 {
		goto h
	}
	fc = 0
	fd = *(*int32)(unsafe.Add(a, _consts[0]))
	iL = *(*float64)(unsafe.Add(a, uint32(l1)))
	b3 = base.I32_trunc_sat_f64_u(iL)
	b4 = *(*int32)(unsafe.Add(a, uint32(fd+b3)))
	b5 = Fn2481(m, fc, 195)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto c
	}
	ff = 0
	fg = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b5+fg))) = ff
	e8 = base.F64_convert_i32_u(b5)
	if 1 <= b4 {
		goto P
	}
	eP = 195
	e9 = e8
Q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eP
	*(*float64)(unsafe.Add(a, uint32(l0))) = e9
	goto g
d:
	A = 0
R:
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(S+A))))
	if ho != 0 {
		A = A + 1
		goto R
	}
	bp = A + 0
	dr = A + 4
	if uint32(dr) < 8193 {
		goto S
	}
	ds = 195
	hp = m.G0
	B = hp - 32
	m.G0 = B
	T = dr
n:
	hq = *(*int32)(unsafe.Add(a, _consts[18]))
	if hq != 0 {
		goto T
	}
	Fn2505(m)
	a = m.M
	goto n
h:
	if W == 6 {
		goto U
	}
	dq = 16784510
V:
	S = dq
	goto d
O:
	iP = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(iP) != 0 {
		goto h
	}
	S = 16784372
	goto d
N:
	iO = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(iO) != 0 {
		goto W
	}
	dp = 16784386
X:
	S = dp
	goto d
P:
	bv = 195
	b2 = e8
	o = 0
Y:
	if o == 0 {
		e = bv
		l = b2
		goto o
	}
	p = Fn2481(m, 0, 195)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto c
	}
	fi = 0
	fj = *(*int32)(unsafe.Add(a, _consts[0]))
	b6 = p + fj
	*(*int32)(unsafe.Add(a, uint32(b6))) = 1
	fk = 44
	*(*uint8)(unsafe.Add(a, uint32(b6+4))) = uint8(fk)
	X = base.I32_trunc_sat_f64_u(b2)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(b7+p)))
	D = *(*int32)(unsafe.Add(a, uint32(b7+X)))
	E = h + D
	if bv != 195 {
		goto Z
	}
	b8 = E + 4
	if uint32(b8) < 8193 {
		goto aa
	}
	b9 = 195
	fl = m.G0
	q = fl - 32
	m.G0 = q
	F = b8
p:
	fm = *(*int32)(unsafe.Add(a, _consts[18]))
	if fm != 0 {
		goto ab
	}
	Fn2505(m)
	a = m.M
	goto p
ac:
	eP = k
	e9 = n
	goto Q
o:
	cF = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = cF + b3
	gh = *(*int32)(unsafe.Add(a, uint32(a0)))
	if uint32(gh) <= uint32(o) {
		k = e
		n = l
		goto a
	}
	gi = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if uint32(gi) <= uint32(o) {
		k = e
		n = l
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	j = *(*int64)(unsafe.Add(a, uint32(cF+gj+o<<3)))
	if j == 0 {
		k = e
		n = l
		goto a
	}
	if 18444492273895866367 < uint64(j) {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
q:
	id = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ie
	Fn2602(m, b+24, b+8)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto c
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+32))
	iN = *(*float64)(unsafe.Add(a, uint32(b)+24))
	u = base.I32_trunc_sat_f64_u(l)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	v = base.I32_trunc_sat_f64_u(iN)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	cH = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*int32)(unsafe.Add(a, uint32(cH+v)))
	d = *(*int32)(unsafe.Add(a, uint32(cH+u)))
	K = g + d
	gl = base.B2i32(e != 195)
	if e != 195 {
		goto r
	}
	if ee != 195 {
		goto r
	}
	cI = K + 4
	if uint32(cI) < 8193 {
		goto ae
	}
	cJ = 195
	gm = m.G0
	w = gm - 32
	m.G0 = w
	L = cI
s:
	gn = *(*int32)(unsafe.Add(a, _consts[18]))
	if gn != 0 {
		goto af
	}
	Fn2505(m)
	a = m.M
	goto s
e:
	e = aC
	l = base.F64_convert_i32_u(ai)
	goto o
Z:
	cm = E << 1
	cn = cm + 4
	if uint32(cn) < 8193 {
		goto ag
	}
	co = 67
	fL = m.G0
	s = fL - 32
	m.G0 = s
	I = cn
t:
	fM = *(*int32)(unsafe.Add(a, _consts[18]))
	if fM != 0 {
		goto ah
	}
	Fn2505(m)
	a = m.M
	goto t
i:
	fK = 0
	ch = *(*int32)(unsafe.Add(a, _consts[0]))
	ci = ch + H
	*(*int32)(unsafe.Add(a, uint32(ci))) = E
	if D == fK {
		goto ai
	}
	cj = 4
	base.MemoryCopy(m, ci+cj, ch+X+cj, D)
ai:
	if h == 0 {
		goto aj
	}
	ck = *(*int32)(unsafe.Add(a, _consts[0]))
	cl = 4
	base.MemoryCopy(m, ck+H+D+cl, ck+p+cl, h)
aj:
	aC = 195
	ai = H
	goto e
aa:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E+11)>>3))+uint32(_consts[34]))))
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(cc<<1)+uint32(_consts[2]))))
	aL = cc * 12
	Z = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[3])))
	fw = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[4])))
	if uint32(fw) <= uint32(Z) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[3]))) = Z + cd
	fx = *(*int32)(unsafe.Add(a, _consts[5]))
	fy = 195
	*(*uint8)(unsafe.Add(a, uint32(fx+int32(uint32(Z)>>4)))) = uint8(fy)
	H = Z
	goto i
al:
	H = cb
	goto i
am:
	fs = 0
	ft = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(q+16))) = ft
	*(*int32)(unsafe.Add(a, uint32(q))) = F
	hW = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = int64(uint64(hW) >> 20)
	fu = *(*int32)(unsafe.Add(a, _consts[37]))
	fv = Fn2475(m, fu, 16784746, q)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.G0 = q + 32
	goto al
an:
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[3]))) = Y + ca
	fr = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(fr+int32(uint32(Y)>>4)))) = uint8(b9)
	cb = Y
	goto u
ab:
	fn = 0
	hS = *(*int64)(unsafe.Add(a, _consts[38]))
	hT = *(*int64)(unsafe.Add(a, _consts[39]))
	dC = hS + hT
	bw = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	hU = *(*int64)(unsafe.Add(a, _consts[41]))
	if hU < 51 {
		by = bw
		goto ao
	}
	hV = *(*int64)(unsafe.Add(a, _consts[42]))
	dD = hV << 1
	dE = 134217728
	if dD < dE {
		goto ap
	}
	bx = dE
aq:
	if bw < bx {
		goto ar
	}
	dF = bw
as:
	by = dF
ao:
	dG = 134217728
	dH = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
	if uint64(dH) < uint64(dG) {
		goto at
	}
	ay = 0
au:
	dI = 1048576
	if uint64(dI) < uint64(ay) {
		goto av
	}
	dJ = dI
aw:
	if uint64(ay) < uint64(by) {
		goto ax
	}
	dK = by
ay:
	if dC < dK {
		goto az
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	Fn2524(m, dC)
	a = m.M
az:
	if uint32(F) < 8193 {
		goto aA
	}
	fo = Fn2525(m, F, b9)
	a = m.M
	cb = fo
	goto u
ap:
	bx = dD
	goto aq
ar:
	dF = bx
	goto as
at:
	ay = int64(uint64(dG-dH) >> 2)
	goto au
av:
	dJ = ay
	goto aw
ax:
	dK = dJ
	goto ay
aA:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F+7)>>3))+uint32(_consts[34]))))
	fp = Fn2523(m, aJ)
	a = m.M
	if fp == 0 {
		goto am
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[2]))))
	aK = aJ * 12
	Y = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[3])))
	fq = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[4])))
	if uint32(fq) <= uint32(Y) {
		F = ca
		goto p
	}
	goto an
ak:
	ce = 195
	fz = m.G0
	r = fz - 32
	m.G0 = r
	G = cd
v:
	fA = *(*int32)(unsafe.Add(a, _consts[18]))
	if fA != 0 {
		goto aB
	}
	Fn2505(m)
	a = m.M
	goto v
aC:
	H = cg
	goto i
aD:
	fG = 0
	fH = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(r+16))) = fH
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	h1 = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = int64(uint64(h1) >> 20)
	fI = *(*int32)(unsafe.Add(a, _consts[37]))
	fJ = Fn2475(m, fI, 16784746, r)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.G0 = r + 32
	goto aC
aE:
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[3]))) = aa + cf
	fF = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(fF+int32(uint32(aa)>>4)))) = uint8(ce)
	cg = aa
	goto w
aB:
	fB = 0
	hX = *(*int64)(unsafe.Add(a, _consts[38]))
	hY = *(*int64)(unsafe.Add(a, _consts[39]))
	dL = hX + hY
	bz = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	hZ = *(*int64)(unsafe.Add(a, _consts[41]))
	if hZ < 51 {
		bB = bz
		goto aF
	}
	h0 = *(*int64)(unsafe.Add(a, _consts[42]))
	dM = h0 << 1
	dN = 134217728
	if dM < dN {
		goto aG
	}
	bA = dN
aH:
	if bz < bA {
		goto aI
	}
	dO = bz
aJ:
	bB = dO
aF:
	dP = 134217728
	dQ = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
	if uint64(dQ) < uint64(dP) {
		goto aK
	}
	az = 0
aL:
	dR = 1048576
	if uint64(dR) < uint64(az) {
		goto aM
	}
	dS = dR
aN:
	if uint64(az) < uint64(bB) {
		goto aO
	}
	dT = bB
aP:
	if dL < dT {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	Fn2524(m, dL)
	a = m.M
aQ:
	if uint32(G) < 8193 {
		goto aR
	}
	fC = Fn2525(m, G, ce)
	a = m.M
	cg = fC
	goto w
aG:
	bA = dM
	goto aH
aI:
	dO = bA
	goto aJ
aK:
	az = int64(uint64(dP-dQ) >> 2)
	goto aL
aM:
	dS = az
	goto aN
aO:
	dT = dS
	goto aP
aR:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G+7)>>3))+uint32(_consts[34]))))
	fD = Fn2523(m, aM)
	a = m.M
	if fD == 0 {
		goto aD
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<1)+uint32(_consts[2]))))
	aN = aM * 12
	aa = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[3])))
	fE = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[4])))
	if uint32(fE) <= uint32(aa) {
		G = cf
		goto v
	}
	goto aE
j:
	ga = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	cw = ae + f
	*(*int32)(unsafe.Add(a, uint32(cw))) = E
	af = D << 1
	if af == ga {
		goto aS
	}
	cx = 4
	base.MemoryCopy(m, cw+cx, ae+X+cx, af)
aS:
	bI = 67
	if h == 0 {
		aC = bI
		ai = f
		goto e
	}
	cy = h & 3
	gb = 0
	cz = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h) < 4 {
		aX = gb
		goto aT
	}
	aT = 0
	aU = ae + af
aU:
	ag = aU + f
	aV = 4
	ah = cz + p + aT
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(ah+aV))))
	*(*uint16)(unsafe.Add(a, uint32(ag+aV))) = uint16(gc)
	cA = 6
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(ah+5))))
	*(*uint16)(unsafe.Add(a, uint32(ag+cA))) = uint16(gd)
	cB = 8
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(ah+cA))))
	*(*uint16)(unsafe.Add(a, uint32(ag+cB))) = uint16(ge)
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ah+7))))
	*(*uint16)(unsafe.Add(a, uint32(ag+10))) = uint16(gf)
	aW = aT + aV
	if h&-4 != aW {
		aT = aW
		aU = aU + cB
		goto aU
	}
	if cy == 0 {
		aC = bI
		ai = f
		goto e
	}
	aX = aW
aT:
	cC = 4
	aY = ae + (f + aX<<1 + af) + cC
	aZ = cz + (aX + p) + cC
	cD = cy
aV:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	*(*uint16)(unsafe.Add(a, uint32(aY))) = uint16(gg)
	cE = cD + -1
	if cE != 0 {
		aY = aY + 2
		aZ = aZ + 1
		cD = cE
		goto aV
	}
	aC = bI
	ai = f
	goto e
ag:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cm+11)>>3))+uint32(_consts[34]))))
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(cr<<1)+uint32(_consts[2]))))
	aQ = cr * 12
	ac = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[3])))
	fW = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[4])))
	if uint32(fW) <= uint32(ac) {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[3]))) = ac + cs
	fX = *(*int32)(unsafe.Add(a, _consts[5]))
	fY = 67
	*(*uint8)(unsafe.Add(a, uint32(fX+int32(uint32(ac)>>4)))) = uint8(fY)
	f = ac
	goto j
aX:
	f = cq
	goto j
aY:
	fS = 0
	fT = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(s+16))) = fT
	*(*int32)(unsafe.Add(a, uint32(s))) = I
	h6 = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = int64(uint64(h6) >> 20)
	fU = *(*int32)(unsafe.Add(a, _consts[37]))
	fV = Fn2475(m, fU, 16784746, s)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.G0 = s + 32
	goto aX
aZ:
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[3]))) = ab + cp
	fR = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(fR+int32(uint32(ab)>>4)))) = uint8(co)
	cq = ab
	goto x
ah:
	fN = 0
	h2 = *(*int64)(unsafe.Add(a, _consts[38]))
	h3 = *(*int64)(unsafe.Add(a, _consts[39]))
	dU = h2 + h3
	bC = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	h4 = *(*int64)(unsafe.Add(a, _consts[41]))
	if h4 < 51 {
		bE = bC
		goto a0
	}
	h5 = *(*int64)(unsafe.Add(a, _consts[42]))
	dV = h5 << 1
	dW = 134217728
	if dV < dW {
		goto a1
	}
	bD = dW
a2:
	if bC < bD {
		goto a3
	}
	dX = bC
a4:
	bE = dX
a0:
	dY = 134217728
	dZ = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
	if uint64(dZ) < uint64(dY) {
		goto a5
	}
	aA = 0
a6:
	d0 = 1048576
	if uint64(d0) < uint64(aA) {
		goto a7
	}
	d1 = d0
a8:
	if uint64(aA) < uint64(bE) {
		goto a9
	}
	d2 = bE
ba:
	if dU < d2 {
		goto bb
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	Fn2524(m, dU)
	a = m.M
bb:
	if uint32(I) < 8193 {
		goto bc
	}
	fO = Fn2525(m, I, co)
	a = m.M
	cq = fO
	goto x
a1:
	bD = dV
	goto a2
a3:
	dX = bD
	goto a4
a5:
	aA = int64(uint64(dY-dZ) >> 2)
	goto a6
a7:
	d1 = aA
	goto a8
a9:
	d2 = d1
	goto ba
bc:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I+7)>>3))+uint32(_consts[34]))))
	fP = Fn2523(m, aO)
	a = m.M
	if fP == 0 {
		goto aY
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<1)+uint32(_consts[2]))))
	aP = aO * 12
	ab = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[3])))
	fQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[4])))
	if uint32(fQ) <= uint32(ab) {
		I = cp
		goto t
	}
	goto aZ
aW:
	ct = 67
	fZ = m.G0
	t = fZ - 32
	m.G0 = t
	J = cs
y:
	f0 = *(*int32)(unsafe.Add(a, _consts[18]))
	if f0 != 0 {
		goto bd
	}
	Fn2505(m)
	a = m.M
	goto y
be:
	f = cv
	goto j
bf:
	f6 = 0
	f7 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(t+16))) = f7
	*(*int32)(unsafe.Add(a, uint32(t))) = J
	ib = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = int64(uint64(ib) >> 20)
	f8 = *(*int32)(unsafe.Add(a, _consts[37]))
	f9 = Fn2475(m, f8, 16784746, t)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.G0 = t + 32
	goto be
bg:
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[3]))) = ad + cu
	f5 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(f5+int32(uint32(ad)>>4)))) = uint8(ct)
	cv = ad
	goto z
bd:
	f1 = 0
	h7 = *(*int64)(unsafe.Add(a, _consts[38]))
	h8 = *(*int64)(unsafe.Add(a, _consts[39]))
	d3 = h7 + h8
	bF = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	h9 = *(*int64)(unsafe.Add(a, _consts[41]))
	if h9 < 51 {
		bH = bF
		goto bh
	}
	ia = *(*int64)(unsafe.Add(a, _consts[42]))
	d4 = ia << 1
	d5 = 134217728
	if d4 < d5 {
		goto bi
	}
	bG = d5
bj:
	if bF < bG {
		goto bk
	}
	d6 = bF
bl:
	bH = d6
bh:
	d7 = 134217728
	d8 = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
	if uint64(d8) < uint64(d7) {
		goto bm
	}
	aB = 0
bn:
	d9 = 1048576
	if uint64(d9) < uint64(aB) {
		goto bo
	}
	ea = d9
bp:
	if uint64(aB) < uint64(bH) {
		goto bq
	}
	eb = bH
br:
	if d3 < eb {
		goto bs
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	Fn2524(m, d3)
	a = m.M
bs:
	if uint32(J) < 8193 {
		goto bt
	}
	f2 = Fn2525(m, J, ct)
	a = m.M
	cv = f2
	goto z
bi:
	bG = d4
	goto bj
bk:
	d6 = bG
	goto bl
bm:
	aB = int64(uint64(d7-d8) >> 2)
	goto bn
bo:
	ea = aB
	goto bp
bq:
	eb = ea
	goto br
bt:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J+7)>>3))+uint32(_consts[34]))))
	f3 = Fn2523(m, aR)
	a = m.M
	if f3 == 0 {
		goto bf
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[2]))))
	aS = aR * 12
	ad = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[3])))
	f4 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[4])))
	if uint32(f4) <= uint32(ad) {
		J = cu
		goto y
	}
	goto bg
a:
	do = o + 1
	if do != b4 {
		bv = k
		b2 = n
		o = do
		goto Y
	}
	goto ac
ad:
	if j&4398046511104 == 0 {
		goto bu
	}
	cG = b + 40
	*(*int64)(unsafe.Add(a, uint32(cG)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(cG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	ic = *(*int64)(unsafe.Add(a, uint32(b)+48))
	ed = ic
bv:
	switch base.I32_wrap_i64(ed) {
	case 0:
		k = e
		n = l
		goto a
	default:
		goto q
	case 7:
		goto bw
	}
bu:
	ec = int64(uint64(j)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ec
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	ed = ec
	goto bv
bw:
	iM = *(*float64)(unsafe.Add(a, uint32(b)+40))
	if base.I32_trunc_sat_f64_u(iM) == 0 {
		k = e
		n = l
		goto a
	}
	goto q
b:
	k = V
	n = base.F64_convert_i32_u(R)
	goto a
r:
	cW = K << 1
	cX = cW + 4
	if uint32(cX) < 8193 {
		goto bx
	}
	cY = 67
	gN = m.G0
	y = gN - 32
	m.G0 = y
	P = cX
A:
	gO = *(*int32)(unsafe.Add(a, _consts[18]))
	if gO != 0 {
		goto by
	}
	Fn2505(m)
	a = m.M
	goto A
k:
	gM = 0
	cR = *(*int32)(unsafe.Add(a, _consts[0]))
	cS = cR + O
	*(*int32)(unsafe.Add(a, uint32(cS))) = K
	if d == gM {
		goto bz
	}
	cT = 4
	base.MemoryCopy(m, cS+cT, cR+u+cT, d)
bz:
	if g == 0 {
		goto bA
	}
	cU = *(*int32)(unsafe.Add(a, _consts[0]))
	cV = 4
	base.MemoryCopy(m, cU+O+d+cV, cU+v+cV, g)
bA:
	V = 195
	R = O
	goto b
ae:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+11)>>3))+uint32(_consts[34]))))
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(cM<<1)+uint32(_consts[2]))))
	a3 = cM * 12
	ak = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[3])))
	gy = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[4])))
	if uint32(gy) <= uint32(ak) {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[3]))) = ak + cN
	gz = *(*int32)(unsafe.Add(a, _consts[5]))
	gA = 195
	*(*uint8)(unsafe.Add(a, uint32(gz+int32(uint32(ak)>>4)))) = uint8(gA)
	O = ak
	goto k
bC:
	O = cL
	goto k
bD:
	gu = 0
	gv = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = gv
	*(*int32)(unsafe.Add(a, uint32(w))) = L
	ik = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(ik) >> 20)
	gw = *(*int32)(unsafe.Add(a, _consts[37]))
	gx = Fn2475(m, gw, 16784746, w)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.G0 = w + 32
	goto bC
bE:
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[3]))) = aj + cK
	gt = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(gt+int32(uint32(aj)>>4)))) = uint8(cJ)
	cL = aj
	goto B
af:
	gp = 0
	ig = *(*int64)(unsafe.Add(a, _consts[38]))
	ih = *(*int64)(unsafe.Add(a, _consts[39]))
	ef = ig + ih
	bJ = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	ii = *(*int64)(unsafe.Add(a, _consts[41]))
	if ii < 51 {
		bL = bJ
		goto bF
	}
	ij = *(*int64)(unsafe.Add(a, _consts[42]))
	eg = ij << 1
	eh = 134217728
	if eg < eh {
		goto bG
	}
	bK = eh
bH:
	if bJ < bK {
		goto bI
	}
	ei = bJ
bJ:
	bL = ei
bF:
	ej = 134217728
	ek = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
	if uint64(ek) < uint64(ej) {
		goto bK
	}
	aD = 0
bL:
	el = 1048576
	if uint64(el) < uint64(aD) {
		goto bM
	}
	em = el
bN:
	if uint64(aD) < uint64(bL) {
		goto bO
	}
	en = bL
bP:
	if ef < en {
		goto bQ
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	Fn2524(m, ef)
	a = m.M
bQ:
	if uint32(L) < 8193 {
		goto bR
	}
	gq = Fn2525(m, L, cJ)
	a = m.M
	cL = gq
	goto B
bG:
	bK = eg
	goto bH
bI:
	ei = bK
	goto bJ
bK:
	aD = int64(uint64(ej-ek) >> 2)
	goto bL
bM:
	em = aD
	goto bN
bO:
	en = em
	goto bP
bR:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+7)>>3))+uint32(_consts[34]))))
	gr = Fn2523(m, a1)
	a = m.M
	if gr == 0 {
		goto bD
	}
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<1)+uint32(_consts[2]))))
	a2 = a1 * 12
	aj = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[3])))
	gs = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[4])))
	if uint32(gs) <= uint32(aj) {
		L = cK
		goto s
	}
	goto bE
bB:
	cO = 195
	gB = m.G0
	x = gB - 32
	m.G0 = x
	N = cN
C:
	gC = *(*int32)(unsafe.Add(a, _consts[18]))
	if gC != 0 {
		goto bS
	}
	Fn2505(m)
	a = m.M
	goto C
bT:
	O = cQ
	goto k
bU:
	gI = 0
	gJ = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(x+16))) = gJ
	*(*int32)(unsafe.Add(a, uint32(x))) = N
	ip = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = int64(uint64(ip) >> 20)
	gK = *(*int32)(unsafe.Add(a, _consts[37]))
	gL = Fn2475(m, gK, 16784746, x)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.G0 = x + 32
	goto bT
bV:
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[3]))) = al + cP
	gH = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(gH+int32(uint32(al)>>4)))) = uint8(cO)
	cQ = al
	goto D
bS:
	gD = 0
	il = *(*int64)(unsafe.Add(a, _consts[38]))
	im = *(*int64)(unsafe.Add(a, _consts[39]))
	eo = il + im
	bM = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	in = *(*int64)(unsafe.Add(a, _consts[41]))
	if in < 51 {
		bO = bM
		goto bW
	}
	io = *(*int64)(unsafe.Add(a, _consts[42]))
	ep = io << 1
	eq = 134217728
	if ep < eq {
		goto bX
	}
	bN = eq
bY:
	if bM < bN {
		goto bZ
	}
	er = bM
b0:
	bO = er
bW:
	es = 134217728
	et = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
	if uint64(et) < uint64(es) {
		goto b1
	}
	aE = 0
b2:
	eu = 1048576
	if uint64(eu) < uint64(aE) {
		goto b3
	}
	ev = eu
b4:
	if uint64(aE) < uint64(bO) {
		goto b5
	}
	ew = bO
b6:
	if eo < ew {
		goto b7
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	Fn2524(m, eo)
	a = m.M
b7:
	if uint32(N) < 8193 {
		goto b8
	}
	gE = Fn2525(m, N, cO)
	a = m.M
	cQ = gE
	goto D
bX:
	bN = ep
	goto bY
bZ:
	er = bN
	goto b0
b1:
	aE = int64(uint64(es-et) >> 2)
	goto b2
b3:
	ev = aE
	goto b4
b5:
	ew = ev
	goto b6
b8:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N+7)>>3))+uint32(_consts[34]))))
	gF = Fn2523(m, a4)
	a = m.M
	if gF == 0 {
		goto bU
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<1)+uint32(_consts[2]))))
	a5 = a4 * 12
	al = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[3])))
	gG = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[4])))
	if uint32(gG) <= uint32(al) {
		N = cP
		goto C
	}
	goto bV
l:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c6 = i + c
	*(*int32)(unsafe.Add(a, uint32(c6))) = K
	c7 = c6 + 4
	if e != 195 {
		goto b9
	}
	if d == 0 {
		goto f
	}
	c8 = d & 3
	if uint32(d) < 4 {
		be = 0
		goto ca
	}
	bb = c
	bc = u
	c9 = 0
cb:
	ap = i + bb
	aq = 4
	ar = i + bc
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(ar+aq))))
	*(*uint16)(unsafe.Add(a, uint32(ap+aq))) = uint16(hc)
	da = 6
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(ar+5))))
	*(*uint16)(unsafe.Add(a, uint32(ap+da))) = uint16(hd)
	db = 8
	he = int32(*(*uint8)(unsafe.Add(a, uint32(ar+da))))
	*(*uint16)(unsafe.Add(a, uint32(ap+db))) = uint16(he)
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(ar+7))))
	*(*uint16)(unsafe.Add(a, uint32(ap+10))) = uint16(hf)
	bd = c9 + aq
	if d&-4 != bd {
		bb = bb + db
		bc = bc + aq
		c9 = bd
		goto cb
	}
	if c8 == 0 {
		goto f
	}
	be = bd
ca:
	dc = i + 4
	bf = dc + (be + u)
	bg = dc + (c + be<<1)
	dd = c8
cc:
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	*(*uint16)(unsafe.Add(a, uint32(bg))) = uint16(hg)
	de = dd + -1
	if de != 0 {
		bf = bf + 1
		bg = bg + 2
		dd = de
		goto cc
	}
f:
	bh = d << 1
	if ee != 195 {
		goto cd
	}
	bV = 67
	if g == 0 {
		V = bV
		R = c
		goto b
	}
	dg = g & 3
	hh = 0
	dh = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g) < 4 {
		bm = hh
		goto ce
	}
	bi = 0
	bj = i + bh
cf:
	as = bj + c
	bk = 4
	at = dh + v + bi
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(at+bk))))
	*(*uint16)(unsafe.Add(a, uint32(as+bk))) = uint16(hi)
	di = 6
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(at+5))))
	*(*uint16)(unsafe.Add(a, uint32(as+di))) = uint16(hj)
	dj = 8
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(at+di))))
	*(*uint16)(unsafe.Add(a, uint32(as+dj))) = uint16(hk)
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(at+7))))
	*(*uint16)(unsafe.Add(a, uint32(as+10))) = uint16(hl)
	bl = bi + bk
	if g&-4 != bl {
		bi = bl
		bj = bj + dj
		goto cf
	}
	if dg == 0 {
		V = bV
		R = c
		goto b
	}
	bm = bl
ce:
	dk = 4
	bn = i + (c + bm<<1 + bh) + dk
	bo = dh + (bm + v) + dk
	dl = dg
cg:
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	*(*uint16)(unsafe.Add(a, uint32(bn))) = uint16(hm)
	dm = dl + -1
	if dm != 0 {
		bn = bn + 2
		bo = bo + 1
		dl = dm
		goto cg
	}
	V = bV
	R = c
	goto b
bx:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cW+11)>>3))+uint32(_consts[34]))))
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(c1<<1)+uint32(_consts[2]))))
	a8 = c1 * 12
	an = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[3])))
	gY = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[4])))
	if uint32(gY) <= uint32(an) {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[3]))) = an + c2
	gZ = *(*int32)(unsafe.Add(a, _consts[5]))
	g0 = 67
	*(*uint8)(unsafe.Add(a, uint32(gZ+int32(uint32(an)>>4)))) = uint8(g0)
	c = an
	goto l
ci:
	c = c0
	goto l
cj:
	gU = 0
	gV = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(y+16))) = gV
	*(*int32)(unsafe.Add(a, uint32(y))) = P
	iu = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = int64(uint64(iu) >> 20)
	gW = *(*int32)(unsafe.Add(a, _consts[37]))
	gX = Fn2475(m, gW, 16784746, y)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.G0 = y + 32
	goto ci
ck:
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[3]))) = am + cZ
	gT = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(gT+int32(uint32(am)>>4)))) = uint8(cY)
	c0 = am
	goto E
by:
	gP = 0
	iq = *(*int64)(unsafe.Add(a, _consts[38]))
	ir = *(*int64)(unsafe.Add(a, _consts[39]))
	ex = iq + ir
	bP = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	is = *(*int64)(unsafe.Add(a, _consts[41]))
	if is < 51 {
		bR = bP
		goto cl
	}
	it = *(*int64)(unsafe.Add(a, _consts[42]))
	ey = it << 1
	ez = 134217728
	if ey < ez {
		goto cm
	}
	bQ = ez
cn:
	if bP < bQ {
		goto co
	}
	eA = bP
cp:
	bR = eA
cl:
	eB = 134217728
	eC = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
	if uint64(eC) < uint64(eB) {
		goto cq
	}
	aF = 0
cr:
	eD = 1048576
	if uint64(eD) < uint64(aF) {
		goto cs
	}
	eE = eD
ct:
	if uint64(aF) < uint64(bR) {
		goto cu
	}
	eF = bR
cv:
	if ex < eF {
		goto cw
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	Fn2524(m, ex)
	a = m.M
cw:
	if uint32(P) < 8193 {
		goto cx
	}
	gQ = Fn2525(m, P, cY)
	a = m.M
	c0 = gQ
	goto E
cm:
	bQ = ey
	goto cn
co:
	eA = bQ
	goto cp
cq:
	aF = int64(uint64(eB-eC) >> 2)
	goto cr
cs:
	eE = aF
	goto ct
cu:
	eF = eE
	goto cv
cx:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P+7)>>3))+uint32(_consts[34]))))
	gR = Fn2523(m, a6)
	a = m.M
	if gR == 0 {
		goto cj
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(a6<<1)+uint32(_consts[2]))))
	a7 = a6 * 12
	am = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[3])))
	gS = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[4])))
	if uint32(gS) <= uint32(am) {
		P = cZ
		goto A
	}
	goto ck
ch:
	c3 = 67
	g1 = m.G0
	z = g1 - 32
	m.G0 = z
	Q = c2
F:
	g2 = *(*int32)(unsafe.Add(a, _consts[18]))
	if g2 != 0 {
		goto cy
	}
	Fn2505(m)
	a = m.M
	goto F
cz:
	c = c5
	goto l
cA:
	g8 = 0
	g9 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(z+16))) = g9
	*(*int32)(unsafe.Add(a, uint32(z))) = Q
	iz = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = int64(uint64(iz) >> 20)
	ha = *(*int32)(unsafe.Add(a, _consts[37]))
	hb = Fn2475(m, ha, 16784746, z)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.G0 = z + 32
	goto cz
cB:
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[3]))) = ao + c4
	g7 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(g7+int32(uint32(ao)>>4)))) = uint8(c3)
	c5 = ao
	goto G
cy:
	g3 = 0
	iv = *(*int64)(unsafe.Add(a, _consts[38]))
	iw = *(*int64)(unsafe.Add(a, _consts[39]))
	eG = iv + iw
	bS = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	ix = *(*int64)(unsafe.Add(a, _consts[41]))
	if ix < 51 {
		bU = bS
		goto cC
	}
	iy = *(*int64)(unsafe.Add(a, _consts[42]))
	eH = iy << 1
	eI = 134217728
	if eH < eI {
		goto cD
	}
	bT = eI
cE:
	if bS < bT {
		goto cF
	}
	eJ = bS
cG:
	bU = eJ
cC:
	eK = 134217728
	eL = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
	if uint64(eL) < uint64(eK) {
		goto cH
	}
	aG = 0
cI:
	eM = 1048576
	if uint64(eM) < uint64(aG) {
		goto cJ
	}
	eN = eM
cK:
	if uint64(aG) < uint64(bU) {
		goto cL
	}
	eO = bU
cM:
	if eG < eO {
		goto cN
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	Fn2524(m, eG)
	a = m.M
cN:
	if uint32(Q) < 8193 {
		goto cO
	}
	g4 = Fn2525(m, Q, c3)
	a = m.M
	c5 = g4
	goto G
cD:
	bT = eH
	goto cE
cF:
	eJ = bT
	goto cG
cH:
	aG = int64(uint64(eK-eL) >> 2)
	goto cI
cJ:
	eN = aG
	goto cK
cL:
	eO = eN
	goto cM
cO:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q+7)>>3))+uint32(_consts[34]))))
	g5 = Fn2523(m, a9)
	a = m.M
	if g5 == 0 {
		goto cA
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(a9<<1)+uint32(_consts[2]))))
	ba = a9 * 12
	ao = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[3])))
	g6 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[4])))
	if uint32(g6) <= uint32(ao) {
		Q = c4
		goto F
	}
	goto cB
b9:
	df = d << 1
	if df == 0 {
		goto f
	}
	base.MemoryCopy(m, c7, i+u+4, df)
	goto f
cd:
	dn = g << 1
	if dn == 0 {
		goto cP
	}
	hn = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, c7+bh, hn+v+4, dn)
cP:
	V = 67
	R = c
	goto b
W:
	dp = 16784381
	goto X
U:
	dq = 16784332
	goto V
m:
	hO = 0
	hP = *(*int32)(unsafe.Add(a, _consts[0]))
	dA = hP + ax
	*(*int32)(unsafe.Add(a, uint32(dA))) = bp
	if bp == hO {
		goto cQ
	}
	base.MemoryCopy(m, dA+4, S, bp)
cQ:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ax)
	goto g
S:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A+11)>>3))+uint32(_consts[34]))))
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(dv<<1)+uint32(_consts[2]))))
	bs = dv * 12
	av = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[3])))
	hA = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[4])))
	if uint32(hA) <= uint32(av) {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[3]))) = av + dw
	hB = *(*int32)(unsafe.Add(a, _consts[5]))
	hC = 195
	*(*uint8)(unsafe.Add(a, uint32(hB+int32(uint32(av)>>4)))) = uint8(hC)
	ax = av
	goto m
cS:
	ax = du
	goto m
cT:
	hw = 0
	hx = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(B+16))) = hx
	*(*int32)(unsafe.Add(a, uint32(B))) = T
	iE = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = int64(uint64(iE) >> 20)
	hy = *(*int32)(unsafe.Add(a, _consts[37]))
	hz = Fn2475(m, hy, 16784746, B)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.G0 = B + 32
	goto cS
cU:
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[3]))) = au + dt
	hv = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(hv+int32(uint32(au)>>4)))) = uint8(ds)
	du = au
	goto H
T:
	hr = 0
	iA = *(*int64)(unsafe.Add(a, _consts[38]))
	iB = *(*int64)(unsafe.Add(a, _consts[39]))
	eQ = iA + iB
	bW = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	iC = *(*int64)(unsafe.Add(a, _consts[41]))
	if iC < 51 {
		bY = bW
		goto cV
	}
	iD = *(*int64)(unsafe.Add(a, _consts[42]))
	eR = iD << 1
	eS = 134217728
	if eR < eS {
		goto cW
	}
	bX = eS
cX:
	if bW < bX {
		goto cY
	}
	eT = bW
cZ:
	bY = eT
cV:
	eU = 134217728
	eV = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
	if uint64(eV) < uint64(eU) {
		goto c0
	}
	aH = 0
c1:
	eW = 1048576
	if uint64(eW) < uint64(aH) {
		goto c2
	}
	eX = eW
c3:
	if uint64(aH) < uint64(bY) {
		goto c4
	}
	eY = bY
c5:
	if eQ < eY {
		goto c6
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	Fn2524(m, eQ)
	a = m.M
c6:
	if uint32(T) < 8193 {
		goto c7
	}
	hs = Fn2525(m, T, ds)
	a = m.M
	du = hs
	goto H
cW:
	bX = eR
	goto cX
cY:
	eT = bX
	goto cZ
c0:
	aH = int64(uint64(eU-eV) >> 2)
	goto c1
c2:
	eX = aH
	goto c3
c4:
	eY = eX
	goto c5
c7:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T+7)>>3))+uint32(_consts[34]))))
	ht = Fn2523(m, bq)
	a = m.M
	if ht == 0 {
		goto cT
	}
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(bq<<1)+uint32(_consts[2]))))
	br = bq * 12
	au = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[3])))
	hu = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[4])))
	if uint32(hu) <= uint32(au) {
		T = dt
		goto n
	}
	goto cU
cR:
	dx = 195
	hD = m.G0
	C = hD - 32
	m.G0 = C
	U = dw
I:
	hE = *(*int32)(unsafe.Add(a, _consts[18]))
	if hE != 0 {
		goto c8
	}
	Fn2505(m)
	a = m.M
	goto I
c9:
	ax = dz
	goto m
da:
	hK = 0
	hL = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(C+16))) = hL
	*(*int32)(unsafe.Add(a, uint32(C))) = U
	iJ = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = int64(uint64(iJ) >> 20)
	hM = *(*int32)(unsafe.Add(a, _consts[37]))
	hN = Fn2475(m, hM, 16784746, C)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.G0 = C + 32
	goto c9
K:
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[3]))) = aw + dy
	hJ = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(hJ+int32(uint32(aw)>>4)))) = uint8(dx)
	dz = aw
	goto J
c8:
	hF = 0
	iF = *(*int64)(unsafe.Add(a, _consts[38]))
	iG = *(*int64)(unsafe.Add(a, _consts[39]))
	eZ = iF + iG
	bZ = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	iH = *(*int64)(unsafe.Add(a, _consts[41]))
	if iH < 51 {
		b1 = bZ
		goto db
	}
	iI = *(*int64)(unsafe.Add(a, _consts[42]))
	e0 = iI << 1
	e1 = 134217728
	if e0 < e1 {
		goto dc
	}
	b0 = e1
dd:
	if bZ < b0 {
		goto de
	}
	e2 = bZ
df:
	b1 = e2
db:
	e3 = 134217728
	e4 = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
	if uint64(e4) < uint64(e3) {
		goto dg
	}
	aI = 0
dh:
	e5 = 1048576
	if uint64(e5) < uint64(aI) {
		goto di
	}
	e6 = e5
dj:
	if uint64(aI) < uint64(b1) {
		goto dk
	}
	e7 = b1
dl:
	if eZ < e7 {
		goto dm
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	Fn2524(m, eZ)
	a = m.M
dm:
	if uint32(U) < 8193 {
		goto dn
	}
	hG = Fn2525(m, U, dx)
	a = m.M
	dz = hG
	goto J
dc:
	b0 = e0
	goto dd
de:
	e2 = b0
	goto df
dg:
	aI = int64(uint64(e3-e4) >> 2)
	goto dh
di:
	e6 = aI
	goto dj
dk:
	e7 = e6
	goto dl
dn:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U+7)>>3))+uint32(_consts[34]))))
	hH = Fn2523(m, bt)
	a = m.M
	if hH == 0 {
		goto da
	}
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(bt<<1)+uint32(_consts[2]))))
	bu = bt * 12
	aw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[3])))
	hI = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[4])))
	if uint32(hI) <= uint32(aw) {
		U = dy
		goto I
	}
	goto K
	goto K
}
