package p69

import (
	base "github.com/rin2yh/goreact/internal/enginedev/base"
	_ "github.com/rin2yh/goreact/internal/enginedev/p68"
	"unsafe"
)

func Fn294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var R, b, S, T, U, V, W, d, h, q, X, j, Y, Z, aa, r int32
	var ab, s, ac, ad, ae, af, ag, t, ah, u, v, ai, w, x, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var c, aA, aB, y, aC, aD, i, aE, aF, aG, aH, aI, aJ, e, z, aK int64
	var aL, aM, aN, aO, A, aP, B, C, aQ, aR, aS, aT, aU, aV, D, aW int64
	var aX, aY, aZ, a0, a1, E, a2, F, a3, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int64
	var G, H, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG int64
	var I, k, l, n, J, bH, K, L, bI, f, N, o, O, bJ, g, P float64
	var p, Q, bK, bL float64
	R = m.G0
	b = R - 2848
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(S-(b+784)) < 131073 {
		goto e
	}
	Fn1438(m, b+784)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	c = 0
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
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aB
	Fn3828(m, b+2832, b+560, 146216, 1159136)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = y
	I = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = I
	if base.I32_wrap_i64(y) != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(I) != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
g:
	m.G0 = b + 2848
	return
a:
	return
j:
	Fn3716(m, 42, 85048)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn3716(m, 42, 85048)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn3716(m, 42, 85048)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn3716(m, 42, 85048)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aD
	Fn3828(m, b+2832, b+544, 146232, 1159208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = i
	k = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = k
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	d = W + l1
	l = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = base.I64_extend_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = l
	if h != 1 {
		goto n
	}
	if i != 1 {
		goto b
	}
	if base.F64_eq(l, k) != 0 {
		goto c
	}
b:
	D = int64(*(*uint8)(unsafe.Add(a, uint32(d)+4064)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = D
	K = *(*float64)(unsafe.Add(a, uint32(d)+4056))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = K
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4080)))
	L = *(*float64)(unsafe.Add(a, uint32(d)+4072))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = base.I64_extend_i32_u(t) & 255
	if D == 1 {
		f = K
		goto o
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aX
	Fn1534(m, b+2832, b+320)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	f = bI
o:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
q:
	if t&255 == 1 {
		g = L
		goto r
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aZ
	Fn1534(m, b+592, b+304)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+592))
	g = bJ
r:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
t:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[4]))))
	if aj != 1 {
		goto u
	}
	bK = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	if base.F64_eq(bK, base.F64_convert_i32_s(x&v)) != 0 {
		goto v
	}
u:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a1
	Fn3828(m, b+688, b+208, 88760, 1159424)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = E
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a2
	F = E & 4294967295
	if F != 7 {
		goto h
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.I32_trunc_sat_f64_u(bL) != 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al == 0 {
		goto m
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	Fn1570(m, b+672, b+112, 5336, b+96, 1159496, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
i:
	if base.I32_wrap_i64(i) == 0 {
		goto j
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bm
	Fn1570(m, b+2832, b+80, 88760, b+64, 1159784, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	Fn471(m, l3, l1, b+48)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	G = 7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = G
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = H
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	bt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bu
	Fn958(m, b+2832, l1, b+32, b+16, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
	goto g
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[6]))))
	n = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = base.I64_extend_i32_u(j) & 255
	if 1 < uint32((j+-1)&255) {
		goto w
	}
	J = float64(0)
	if base.F64_gt(n, J)|base.F64_lt(n, J) != 1 {
		goto d
	}
	goto b
n:
	q = base.I32_wrap_i64(i)
	if h&127 != 67 {
		goto x
	}
	if q&-129 == 67 {
		goto y
	}
x:
	if h != q {
		goto b
	}
	if base.I32_trunc_sat_f64_u(l) == base.I32_trunc_sat_f64_u(k) {
		goto c
	}
	goto b
y:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aH
	X = Fn3809(m, b+528, b+512)
	a = m.M
	if X == 0 {
		goto b
	}
	goto c
d:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[8]))
	r = Fn3696(m, Z, 6)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	s = r + ab
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(s))) = aa + 211
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(r)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	aK = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aM
	Fn66(m, b+752, b+480, l1, b+464, b+448, b+432)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aN
	aO = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aO
	Fn3828(m, b+2832, b+416, 84560, 1159280)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bH
	A = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = A
	aP = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aP
	Fn3828(m, b+704, b+400, 84576, 1159352)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = B
	C = 4684265055854788608
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aV
	Fn2480(m, b+2832, b+384, b+368, b+352, b+336)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[6]))) = uint8(ag)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[7]))) = 4607182418800017408
	goto b
w:
	if j&255 == 0 {
		goto d
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aJ
	Y = Fn3702(m, b+496)
	a = m.M
	if Y != 0 {
		goto b
	}
	goto d
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		u = 0
		goto z
	}
	N = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), N)), f)
	if base.F64_lt(o, float64(0)) != 0 {
		goto A
	}
	O = o
B:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(O))
z:
	v = u
	goto q
A:
	O = base.F64_add(o, N)
	goto B
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		w = 0
		goto C
	}
	P = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), P)), g)
	if base.F64_lt(p, float64(0)) != 0 {
		goto D
	}
	Q = p
E:
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Q))
C:
	x = w
	goto t
D:
	Q = base.F64_add(p, P)
	goto E
v:
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bE
	Fn892(m, b+2832, l1, b+288, b+272, b+256, b+240)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bG
	Fn471(m, l0, l1, b+224)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto g
h:
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ba
	Fn3828(m, b+656, b+192, 5336, 1159568)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if ao == 0 {
		goto l
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = be
	Fn1570(m, b+2832, b+176, 5336, b+160, 1159640, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if F == 0 {
		goto k
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bi
	Fn1570(m, b+2832, b+144, 5336, b+128, 1159712, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn366(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, b, W, X, Y, n, Z, o, f, aa, ab, ac, g, d, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, p, e, q, ao, ap, r, s int32
	var t, aq, u, ar, as, at int32
	var c, au, av, v, aw, w, ax, ay, az, aA, aB, aC, x, aD, aE, aF int64
	var aG, aH, y, aI, z, h, aJ, aK, aL, aM, A, B, aN, aO, aP, aQ int64
	var aR, aS, C, D, aT, aU, E, F, aV, aW, aX, aY, G, H, aZ, a0 int64
	var I, J, a1, a2, a3, a4, a5, a6, K, a7, a8, a9, k, ba, L, bb int64
	var bc, bd, be, N, bf, bg, bh, bi, bj, O, bk, bl, bm, bn, bo, P int64
	var bp, Q, R, bq, br, l, bs, S, bt, bu, bv, i, j, T, U, bw float64
	var bx float64
	_ = aq
	V = m.G0
	b = V - 4800
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(W-(b+640)) < 131073 {
		goto d
	}
	Fn1438(m, b+640)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = av
	Fn3828(m, b+608, b+464, 148144, 1586096)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = v
	aw = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aw
	if base.I32_wrap_i64(v) == 7 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = 4607182418800017408
h:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	R = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = R
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	f = o + l1
	w = int64(*(*uint8)(unsafe.Add(a, uint32(f)+656)))
	bq = *(*float64)(unsafe.Add(a, uint32(f)+648))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bq
	ax = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = w
	Fn3828(m, b+560, b+448, 148144, 1586168)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if w == 0 {
		goto i
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aC
	Fn1570(m, b+544, b+432, 90768, b+416, 1586240, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	br = *(*float64)(unsafe.Add(a, uint32(f)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = br
	x = int64(*(*uint8)(unsafe.Add(a, uint32(f)+672)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	aD = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aH
	Fn380(m, b+2752, l1, b+400, b+384, b+368)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	l = R
	g = o
j:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 37
	d = g + l1
	bs = *(*float64)(unsafe.Add(a, uint32(d)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bs
	y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+592)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	aI = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aI
	Fn3828(m, b+576, b+352, 91560, 1586312)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+576))
	z = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 33030144 <= uint32(b+2752) {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+2752)) < 131073 {
		goto e
	}
	Fn1438(m, b+2752)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
e:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = h
	if base.I32_wrap_i64(z) != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(S) != 0 {
		goto f
	}
	aJ = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aJ
	aK = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aK
	Fn3828(m, b+2736, b+336, 84560, 1355696)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aM
	Fn3828(m, b+2720, b+320, 84576, 1355768)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = A
	B = 4685390955761631232
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aQ
	Fn2475(m, b+2688, b+304, b+288, b+272)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = S
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aS
	Fn3828(m, b+2752, b+256, 86568, 1586384)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = C
	aT = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aU
	Fn3828(m, b+2752, b+240, 85088, 1586456)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	aV = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aW
	Fn383(m, b+496, l1, b+224, b+208)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aY
	Fn3828(m, b+2752, b+192, 179120, 1586528)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a0
	Fn1086(m, b+2752, l1, b+176, b+160)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = J
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = I
	p = 2
	Fn1522(m, b+2752, p)
	a = m.M
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a4
	bt = *(*float64)(unsafe.Add(a, uint32(b)+576))
	e = g + base.I32_trunc_sat_f64_u(bt)
	bu = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bu
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(a5)
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(a6)
	bv = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bv
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	if q != 0 {
		goto k
	}
	ao = Fn3796(m, 217320)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(ao)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9
	Fn2031(m, b+2752, b+144, 1083896, b+128)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
l:
	k = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k
	ba = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ba
	i = *(*float64)(unsafe.Add(a, uint32(b)+624))
	j = *(*float64)(unsafe.Add(a, uint32(b)+576))
	L = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if L != 1 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 2
	r = base.B2i32(k != 1) | base.F64_ne(i, j)
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(r)
	if r != 0 {
		goto b
	}
c:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	m.G0 = b + 4800
	return
a:
	return
i:
	Fn3716(m, 42, 85048)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 2
	bp = *(*float64)(unsafe.Add(a, uint32(b)+624))
	n = base.I32_trunc_sat_f64_u(bp)
	if n != 0 {
		goto n
	}
	Q = float64(0)
o:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = Q
	if n != 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	l = base.F64_convert_i32_u(l1)
	g = Z
	goto j
n:
	Q = float64(1)
	goto o
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(q)
	goto l
b:
	N = int64(*(*uint8)(unsafe.Add(a, uint32(d)+576)))
	bw = *(*float64)(unsafe.Add(a, uint32(d)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	bf = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	Fn380(m, b+2752, l1, b+80, b+64, b+48)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = l
	O = int64(*(*uint8)(unsafe.Add(a, uint32(d)+592)))
	bx = *(*float64)(unsafe.Add(a, uint32(d)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = O
	bk = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	bm = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bo
	Fn380(m, b+2752, l1, b+32, b+16, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
m:
	s = base.I32_wrap_i64(k)
	t = base.I32_wrap_i64(L)
	if t&-129 != 67 {
		goto p
	}
	if s&-129 == 67 {
		goto q
	}
p:
	if t == s {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = 4607182418800017408
	goto b
q:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = be
	u = Fn3809(m, b+112, b+96)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 2
	if u != 0 {
		goto s
	}
	U = float64(1)
t:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = U
	if u != 0 {
		goto c
	}
	goto b
r:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 2
	aq = base.B2i32(base.I32_trunc_sat_f64_u(i) != base.I32_trunc_sat_f64_u(j))
	if base.I32_trunc_sat_f64_u(i) != base.I32_trunc_sat_f64_u(j) {
		goto u
	}
	T = float64(0)
v:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = T
	if base.I32_trunc_sat_f64_u(i) != base.I32_trunc_sat_f64_u(j) {
		goto b
	}
	goto c
u:
	T = float64(1)
	goto v
s:
	U = float64(0)
	goto t
}
func Fn381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, b, S, T, h, c, U, V, W, X, o, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, p, d, q, an, ao, ap int32
	var aq int32
	var f, r, ar, as, at, au, av, s, aw, ax, ay, az, aA, t, u, v int64
	var aB, aC, aD, aE, aF, e, aG, aH, i, aI, aJ, aK, aL, j, aM, aN int64
	var aO, aP, aQ, aR, aS, k, aT, aU, aV, aW, aX, aY, l, aZ, a0, a1 int64
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int64
	var bi, w, x, y, z, A, B, bj, bk, bl, bm, C, bn, bo, bp, D int64
	var bq, br, bs, E, bt, bu, bv, bw, bx, F int64
	var by, bz, bA, g, n, G, H, I, bB, J, K, L, N, bC, bD, O float64
	var bE, P, Q, bF, bG, bH, bI, bJ, bK, bL, bM float64
	_ = Y
	R = m.G0
	b = R - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(S-(b+640)) < 131073 {
		goto e
	}
	Fn1438(m, b+640)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+560)))
	by = *(*float64)(unsafe.Add(a, uint32(c)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = r
	ar = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = av
	Fn380(m, b+576, l1, b+512, b+496, b+480)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	bz = *(*float64)(unsafe.Add(a, uint32(c)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	aw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aA
	Fn380(m, b+576, l1, b+464, b+448, b+432)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+592)))
	bA = *(*float64)(unsafe.Add(a, uint32(c)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bA
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = t
	v = 7
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	aB = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aD
	Fn380(m, b+576, l1, b+416, b+400, b+384)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aF
	Fn3828(m, b+576, b+368, 94944, 1583360)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+576))
	n = base.F64_convert_i32_u(l1)
	e = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if e != 1 {
		goto k
	}
	if base.F64_eq(g, float64(9)) != 0 {
		goto b
	}
	if base.F64_eq(g, float64(11)) != 0 {
		goto b
	}
f:
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aV
	Fn3828(m, b+576, b+352, 173872, 1583576)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aW
	bE = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bE
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aY
	Fn3828(m, b+624, b+336, 169744, 1583648)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = l
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aZ
	if 1 < uint64(l+-1) {
		goto l
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+624))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto g
	}
h:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bb
	aj = Fn3808(m, b+256, 166416, 3)
	a = m.M
	if aj != 0 {
		goto m
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bd
	ak = Fn3808(m, b+240, 214776, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = n
	if ak == 0 {
		goto n
	}
	be = int64(*(*uint8)(unsafe.Add(a, uint32(c)+640)))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = be
	bF = *(*float64)(unsafe.Add(a, uint32(c)+632))
	*(*float64)(unsafe.Add(a, uint32(l3))) = bF
c:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bi
	Fn2491(m, b+576, b+144)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = x
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = y
	z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	Fn1086(m, b+576, l1, b+128, b+112)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = A
	bI = *(*float64)(unsafe.Add(a, uint32(l3)))
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	p = 2
	Fn1522(m, b+576, p)
	a = m.M
	bk = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bl
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+592))
	d = h + base.I32_trunc_sat_f64_u(bJ)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bj)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bI
	bK = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = bK
	bm = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(bm)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[12])))
	if q != 0 {
		goto o
	}
	an = Fn3796(m, 217176)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(an)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	bn = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	Fn2031(m, b+576, b+96, 1083824, b+80)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
p:
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+592)))
	bL = *(*float64)(unsafe.Add(a, uint32(c)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	bq = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	Fn379(m, b+576, l1, b+64, b+48)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+592)))
	bM = *(*float64)(unsafe.Add(a, uint32(c)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	bt = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bx
	Fn380(m, b+576, l1, b+32, b+16, b)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		F = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
		*(*int64)(unsafe.Add(a, uint32(l0))) = F
		m.G0 = b + 2688
		return
	}
a:
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 195
	G = float64(217112)
	if base.F64_ne(g, float64(9)) != 0 {
		goto q
	}
	H = float64(148728)
r:
	if e != 1 {
		goto s
	}
	I = H
t:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = I
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aH
	Fn3828(m, b+576, b+224, 161056, 1583432)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+576))
	i = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = i
	*(*float64)(unsafe.Add(a, uint32(l3))) = bB
	if 1 < uint64(i+-1) {
		goto u
	}
	J = *(*float64)(unsafe.Add(a, uint32(l3)))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto i
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = n
d:
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(c)+608)))
	bD = *(*float64)(unsafe.Add(a, uint32(c)+600))
	k = aS
	O = bD
v:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = O
	aT = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = k
	goto c
k:
	o = base.I32_trunc_sat_f64_u(g)
	Y = base.B2i32(base.I32_wrap_i64(e) != 1)
	if base.I32_wrap_i64(e) != 1 {
		goto w
	}
	if o == 9 {
		goto b
	}
w:
	if base.I32_wrap_i64(e) != 1 {
		goto f
	}
	if o != 11 {
		goto f
	}
	goto b
q:
	H = G
	goto r
s:
	I = G
	goto t
i:
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aL
	Fn3828(m, b+592, b+192, 169744, 1583504)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = j
	aM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aM
	if 1 < uint64(j+-1) {
		goto x
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+592))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) != 1 {
		goto d
	}
y:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ
	Fn382(m, b+576, l1, b+160)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+584))
	bC = *(*float64)(unsafe.Add(a, uint32(b)+576))
	k = aR
	O = bC
	goto v
u:
	if i == 0 {
		goto j
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aJ
	aa = Fn3702(m, b+208)
	a = m.M
	if aa == 0 {
		goto j
	}
	goto i
x:
	if j == 0 {
		goto d
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aO
	ac = Fn3702(m, b+176)
	a = m.M
	if ac == 0 {
		goto d
	}
	goto y
g:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a3
	Fn382(m, l3, l1, b+304)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a7
	Fn383(m, b+576, l1, b+288, b+272)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a9
	goto c
l:
	if l == 0 {
		goto h
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a1
	ag = Fn3702(m, b+320)
	a = m.M
	if ag == 0 {
		goto h
	}
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = n
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(c)+624)))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bg
	bH = *(*float64)(unsafe.Add(a, uint32(c)+616))
	*(*float64)(unsafe.Add(a, uint32(l3))) = bH
	goto c
n:
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(c)+608)))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bf
	bG = *(*float64)(unsafe.Add(a, uint32(c)+600))
	*(*float64)(unsafe.Add(a, uint32(l3))) = bG
	goto c
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto p
}
func Fn433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var D, b, E, F, G, H, I, J, i, e, K, c, L, N, O, j int32
	var P, Q, R, k, S, T, U, l, V, W, X, Y, Z, n, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj int32
	var d, ak, al, o, am, an, p, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, q, ay, az, r, s, aA, aB, t, u, aC, aD, v, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, aN, w, aO, aP, x, aQ, aR, f, y, z int64
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, bb, bc, bd, be, bf, g, h, bg, bh, bi, bj, bk, bl int64
	var A int64
	var B, C, bm, bn float64
	D = m.G0
	b = D - 2816
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+768)) < 131073 {
		goto f
	}
	Fn1438(m, b+768)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = al
	Fn431(m, b+688, l1, b+560)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(o+-1) {
		goto j
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+688))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto g
	}
d:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 2816
	return
a:
	return
g:
	p = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if p != 7 {
		goto h
	}
	bm = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(bm) != 0 {
		goto h
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	Fn3828(m, b+736, b+48, 149856, 1226528)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	Fn2475(m, b+672, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
j:
	if o == 0 {
		goto d
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = an
	H = Fn3702(m, b+544)
	a = m.M
	if H == 0 {
		goto d
	}
	goto g
h:
	i = base.I32_wrap_i64(p)
	switch i {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 33:
		goto q
	case 67:
		goto i
	default:
	}
	if i == 195 {
		goto i
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = 4673071752606121984
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if e|128 != 195 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	bn = *(*float64)(unsafe.Add(a, uint32(b)+752))
	c = K + base.I32_trunc_sat_f64_u(bn)
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	switch L + -6 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	default:
	}
b:
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bb
	Fn428(m, b+672, b, b+160, b+144)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bf
	Fn3828(m, b+672, b+128, 138280, 1226744)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	Fn2480(m, b+672, b+112, b+96, b+80, b+64)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = 4658498825491578880
	goto c
q:
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ax
	Fn1907(m, b+752, b+528)
	a = m.M
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = 4680518744861048832
	goto c
p:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = 4673067354559610880
	goto c
k:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = 4647925921678884864
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = 4680517645349421056
	goto c
l:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = 4641803840935428096
	goto c
s:
	if e != 195 {
		goto v
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	n = Y
w:
	if n != 98 {
		goto b
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = w
	aO = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aP
	x = 4680517645349421056
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = w
	aa = Fn3809(m, b+512, b+496)
	a = m.M
	if aa == 0 {
		goto b
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aR
	Fn2491(m, b+736, b+480)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	y = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	aS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aT
	Fn2478(m, b+704, b+464, b+448, b+432)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aV
	ad = Fn3808(m, b+416, 160416, 5)
	a = m.M
	if ad != 0 {
		goto b
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aX
	ae = Fn3808(m, b+400, 160432, 5)
	a = m.M
	if ae != 0 {
		goto b
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a1
	Fn3828(m, b+720, b+384, 149856, 1226672)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a7
	Fn2475(m, b+672, b+368, b+352, b+336)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto d
e:
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aH
	Fn3828(m, b+720, b+224, 149856, 1226600)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	Fn2475(m, b+672, b+208, b+192, b+176)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto d
r:
	if e != 195 {
		goto x
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = T
y:
	if l != 115 {
		goto b
	}
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = u
	aC = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aD
	v = 4680518744861048832
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	V = Fn3809(m, b+320, b+304)
	a = m.M
	if V == 0 {
		goto b
	}
	goto e
t:
	if e != 195 {
		goto z
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = Q
A:
	if k != 102 {
		goto b
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = s
	aA = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aB
	t = 4673067354559610880
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	S = Fn3809(m, b+288, b+272)
	a = m.M
	if S != 0 {
		goto e
	}
	goto b
u:
	if e != 195 {
		goto B
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = N
C:
	if j != 117 {
		goto b
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = q
	ay = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = az
	r = 4647925921678884864
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	P = Fn3809(m, b+256, b+240)
	a = m.M
	if P == 0 {
		goto b
	}
	goto e
B:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = O
	goto C
z:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = R
	goto A
x:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = U
	goto y
v:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	n = Z
	goto w
}
func Fn493(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ae, b, af, ag, n, o, j, i, ah, ai, aj, ak, e, al, p, am int32
	var q, an, ao, ap, aq, h, f, r, s, ar, as, t, u, at, au, v int32
	var w, av, x, y, aw, ax, z, A, ay, az, aA, B, C, aB, D, aC int32
	var aD, aE, E, aF, F, aG, aH, G, H, aI int32
	var I, aJ, aK, aL, aM, k, aN, aO, aP, J, aQ, aR, aS, K, L, aT int64
	var aU, aV, aW, aX, aY, aZ, a0, l, a1, N, a2, a3, a4, a5, O, a6 int64
	var a7, a8, P, a9, ba, Q, R, S, bb, bc, bd, g, be, bf, T, bg int64
	var bh, U, c, bi, bj, bk, V, d, bl, bm, bn, W, bo, bp, bq, br int64
	var bs, X int64
	var bt, bu, bv, Y, Z, aa, ab, bw, ac, ad, bx, by, bz float64
	ae = m.G0
	b = ae - 2928
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(af-(b+880)) < 131073 {
		goto f
	}
	Fn1438(m, b+880)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
f:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = I
	n = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[14]))))
	j = n * 12
	i = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	if uint32(ah) <= uint32(i) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15]))) = i + o
	ai = *(*int32)(unsafe.Add(a, _consts[17]))
	aj = 37
	*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(i)>>4)))) = uint8(aj)
	e = i
h:
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(al+e))) = l1
	p = 0
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	q = am + e + p
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(p)
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(an+e)+4)) = 1
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aK
	Fn3828(m, b+848, b+560, 158616, 1310984)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aM
	Fn3828(m, b+832, b+544, 368, 1311056)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = k
	aN = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aN
	if k == 0 {
		goto a
	}
	if k != 7 {
		goto i
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.I32_trunc_sat_f64_u(bt) == 0 {
		goto a
	}
i:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aP
	aq = Fn3808(m, b+528, 161216, 4)
	a = m.M
	if aq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	f = h + e
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(r)
	s = h + r
	J = int64(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[18]))))
	bu = *(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = J
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aS
	Fn2492(m, b+816, b+512, b+496)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if as != 0 {
		goto j
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.I32_trunc_sat_f64_u(bv) == 0 {
		goto k
	}
j:
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Y = *(*float64)(unsafe.Add(a, uint32(l2)))
	Z = *(*float64)(unsafe.Add(a, uint32(b)+816))
	L = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if L != 1 {
		goto l
	}
	if K != 1 {
		goto c
	}
	if base.F64_ne(Z, Y) != 0 {
		goto c
	}
a:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	m.G0 = b + 2928
	return
b:
	return
g:
	ak = Fn3718(m, o, 37)
	a = m.M
	e = ak
	goto h
k:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(G)
	H = h + G
	W = int64(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[18]))))
	bz = *(*float64)(unsafe.Add(a, uint32(H)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = W
	bo = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	bq = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bs
	Fn2495(m, b+800, b+32, b+16, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	goto a
c:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a0
	Fn3828(m, b+800, b+448, 146928, 1311128)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = l
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a1
	aa = *(*float64)(unsafe.Add(a, uint32(b)+816))
	ab = *(*float64)(unsafe.Add(a, uint32(b)+832))
	N = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if N != 1 {
		goto m
	}
	if l != 1 {
		goto d
	}
	if base.F64_ne(aa, ab) != 0 {
		goto d
	}
	goto a
l:
	t = base.I32_wrap_i64(K)
	u = base.I32_wrap_i64(L)
	if u&-129 != 67 {
		goto n
	}
	if t&-129 == 67 {
		goto o
	}
n:
	if u != t {
		goto c
	}
	if base.I32_trunc_sat_f64_u(Z) != base.I32_trunc_sat_f64_u(Y) {
		goto c
	}
	goto a
o:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aW
	at = Fn3809(m, b+480, b+464)
	a = m.M
	if at != 0 {
		goto a
	}
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(x)
	y = h + x
	O = int64(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[20]))))
	bw = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = O
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a8
	Fn2482(m, b+784, b+400, b+384)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(P+-1) {
		goto p
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+784))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) != 1 {
		goto e
	}
	goto a
m:
	v = base.I32_wrap_i64(l)
	w = base.I32_wrap_i64(N)
	if w&-129 != 67 {
		goto q
	}
	if v&-129 == 67 {
		goto r
	}
q:
	if w != v {
		goto d
	}
	if base.I32_trunc_sat_f64_u(aa) != base.I32_trunc_sat_f64_u(ab) {
		goto d
	}
	goto a
r:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a5
	av = Fn3809(m, b+432, b+416)
	a = m.M
	if av != 0 {
		goto a
	}
	goto d
e:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(z)
	A = h + z
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[20]))))
	bx = *(*float64)(unsafe.Add(a, uint32(A)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bx
	R = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = R
	S = 2
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Q
	bb = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	bd = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bd
	Fn2477(m, b+800, b+352, b+336, b+320)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	be = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bf
	Fn1597(m, b+800, b+304, b+288, b+272)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+800))
	T = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = by
	if uint32(base.I32_wrap_i64(T)) < 3 {
		goto s
	}
	Fn3745(m, e)
	a = m.M
s:
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bh
	aA = 0
	B = *(*int32)(unsafe.Add(a, _consts[8]))
	C = Fn3696(m, aA, 6)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	D = C + aB
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(D))) = B + 774
	U = 6
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = U
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(C)
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	Fn467(m, b+800, aC, b+256, b+240, b+224, b+208, b+192, b+176, b+160)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	aE = 0
	E = Fn3696(m, aE, 6)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	F = E + aF
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(F))) = B + 775
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(E)
	V = 6
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = V
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	bl = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	bn = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	Fn467(m, b+800, aG, b+144, b+128, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto a
p:
	if P == 0 {
		goto e
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ba
	ax = Fn3702(m, b+368)
	a = m.M
	if ax != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var Z, b, aa, ab, ac, ad, x, y, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, z, ar, as, at, A, au, av, aw, k, l, n int32
	var ax, ay, o, p, q, B, az, aA, aB, r, s, t, aC int32
	var f, aD, aE, C, g, d, aF, aG, aH, aI, D, E, aJ, aK, aL, aM int64
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	var a3, a4, e, a5, a6, a7, a8, a9, ba, bb, bc, F, bd, be, u, G int64
	var bf, bg, bh, H, I, J, K, bi, bj, bk, bl, L, bm, bn, N, O int64
	var bo, bp, bq, br, bs, bt, bu, bv, P, Q, bw, bx, by, bz, v, R int64
	var S, bA, bB, bC, bD, bE, bF, bG, bH, c, bI, bJ, h, T, U, bK int64
	var bL, bM, bN int64
	var bO, bP, bQ, V, i, bR, bS, bT, bU, bV, W, X, w, Y, bW, bX float64
	var bY, j, bZ float64
	Z = m.G0
	b = Z - 2816
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aa-(b+752)) < 131073 {
		goto g
	}
	Fn1438(m, b+752)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
g:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
	ac = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if ac != 7 {
		goto p
	}
	bO = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.I32_trunc_sat_f64_u(bO) == 0 {
		goto q
	}
p:
	ad = *(*int32)(unsafe.Add(a, _consts[8]))
	aD = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	bP = *(*float64)(unsafe.Add(a, uint32(l7)))
	aE = int64(*(*uint32)(unsafe.Add(a, uint32(l8)+8)))
	bQ = *(*float64)(unsafe.Add(a, uint32(l5)))
	V = *(*float64)(unsafe.Add(a, uint32(l6)))
	C = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	x = base.I32_wrap_i64(C)
	g = aD
	i = bP
	d = 0
h:
	if g != 1 {
		goto r
	}
	if C != 1 {
		goto c
	}
	if base.F64_ne(i, V) != 0 {
		goto c
	}
i:
	if aE == 0 {
		goto s
	}
	D = 2
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = D
	E = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = E
	aJ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aJ
	Fn1570(m, b+2800, b+512, 196648, b+496, 1433672, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	c = d
b:
	bI = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bJ
	Fn3828(m, b+2800, b+32, 148128, 1434248)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	h = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(l7))) = j
	if base.I32_wrap_i64(h) != 7 {
		g = h
		i = j
		d = c
		goto h
	}
	if base.I32_trunc_sat_f64_u(j) != 0 {
		g = h
		i = j
		d = c
		goto h
	}
q:
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aB == 0 {
		goto t
	}
	T = 2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = T
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	bK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	r = b + 16
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto j
	}
	if s&2147483519 == 67 {
		goto j
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bZ) != 0) != 0 {
		t = r
		goto u
	}
j:
	t = b
u:
	bM = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bN
d:
	m.G0 = b + 2816
	return
a:
	return
v:
	Fn3716(m, 42, 85048)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aL = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aM
	Fn3828(m, b+2800, b+480, 86328, 1433744)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if aN != 1 {
		goto w
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	if base.F64_eq(bR, float64(5)) != 0 {
		goto e
	}
w:
	aO = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aP
	Fn3828(m, b+2800, b+464, 86328, 1433816)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if aQ != 1 {
		goto x
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	if base.F64_eq(bS, float64(27)) != 0 {
		goto e
	}
x:
	aR = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aS
	Fn3828(m, b+2800, b+448, 86328, 1433888)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if aT != 1 {
		goto y
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	if base.F64_eq(bT, float64(6)) != 0 {
		goto e
	}
y:
	aU = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aV
	Fn3828(m, b+2800, b+240, 86328, 1434032)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if aW != 1 {
		goto k
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	if base.F64_ne(bU, float64(22)) != 0 {
		goto k
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aY
	Fn3828(m, b+736, b+224, 148144, 1434104)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if am != 7 {
		c = d
		goto b
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.I32_trunc_sat_f64_u(bV) != 0 {
		c = d
		goto b
	}
k:
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a2
	Fn3828(m, b+720, b+208, 145080, 1434176)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if d != 6 {
		ao = 0
		ap = Fn3696(m, ao, 6)
		a = m.M
		aq = *(*int32)(unsafe.Add(a, _consts[1]))
		z = ap + aq
		*(*int32)(unsafe.Add(a, uint32(z)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(z))) = ad + 202
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a4
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
	Fn511(m, b+624, b+192, l2, b+176, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(F+-1) {
		goto z
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+624))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto l
	}
	c = 6
	goto b
r:
	y = base.I32_wrap_i64(g)
	if y&-129 != 67 {
		goto A
	}
	if x&-129 == 67 {
		goto B
	}
A:
	if y != x {
		goto c
	}
	if base.I32_trunc_sat_f64_u(i) == base.I32_trunc_sat_f64_u(V) {
		goto i
	}
	goto c
B:
	aF = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aI
	ae = Fn3809(m, b+544, b+528)
	a = m.M
	if ae == 0 {
		goto c
	}
	goto i
s:
	Fn3716(m, 42, 85048)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	B = base.I32_wrap_i64(v)
	if B == 72 {
		goto C
	}
	if B == 0 {
		goto v
	}
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = R
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = S
	bA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bA
	bC = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bD
	Fn1775(m, b+2800, b+288, b+272, b+256)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	c = d
	goto b
m:
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay == 0 {
		goto D
	}
	P = 2
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = P
	Q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = P
	bw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bx
	o = b + 336
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p < 6 {
		goto n
	}
	if p&2147483519 == 67 {
		goto n
	}
	bY = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.B2i32(p != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bY) != 0) != 0 {
		q = o
		goto E
	}
n:
	q = b + 320
E:
	by = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bz
	goto d
F:
	Fn3716(m, 42, 85048)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bX = *(*float64)(unsafe.Add(a, uint32(l5)))
	bs = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bt
	Fn3793(m, base.I32_trunc_sat_f64_u(bX), 1, b+400)
	a = m.M
	bu = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bv
	goto m
l:
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw == 0 {
		goto H
	}
	N = 2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = N
	O = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	bo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	k = b + 64
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l < 6 {
		goto o
	}
	if l&2147483519 == 67 {
		goto o
	}
	bW = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bW) != 0) != 0 {
		n = k
		goto I
	}
o:
	n = b + 48
I:
	bq = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
	goto d
z:
	L = 6
	if F == 0 {
		c = L
		goto b
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	av = Fn3702(m, b+80)
	a = m.M
	if av == 0 {
		c = L
		goto b
	}
	goto l
e:
	bd = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = be
	Fn3828(m, b+2800, b+432, 196648, 1433960)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	u = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = w
	if 1 < uint64(u+-1) {
		goto J
	}
	G = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	Y = float64(0)
	if base.F64_gt(w, Y)|base.F64_lt(w, Y) != 1 {
		v = G
		goto f
	}
	I = G
K:
	A = base.I32_wrap_i64(I)
	if A == 72 {
		goto G
	}
	if A == 0 {
		goto F
	}
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = J
	K = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = K
	bi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = J
	bk = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bl
	Fn1775(m, b+736, b+384, b+368, b+352)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto m
J:
	if u == 0 {
		bf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
		v = bf
		goto f
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bh
	at = Fn3702(m, b+416)
	a = m.M
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if at == 0 {
		v = H
		goto f
	}
	I = H
	goto K
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
D:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
C:
	bE = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bF
	Fn3793(m, base.I32_trunc_sat_f64_u(bQ), 0, b+304)
	a = m.M
	bG = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bH
	c = d
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
}
func Fn526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var as, b, at, au, av, A, B, q, k, aw, ax, ay, az, d, aA, l int32
	var C, D, aB, E, aC, F, G, aD, c, aE, H, I, aF, J, K, L int32
	var aG, N, i, aH, aI, aJ, aK, O, aL, aM, aN, aO, aP, P, aQ, aR int32
	var aS, aT, aU, aV, aW, Q, aX, n, aY, aZ, R, a0, S, a1, a2 int32
	var e, T, U, o, V, j, a3, a4, a5, a6, r, a7, a8, a9, W, ba int64
	var bb, X, Y, s, bc, bd, be, bf, bg, bh, bi, bj, bk, Z, bl, bm int64
	var bn, bo, aa, bp, bq, ab, ac, t, br, bs, bt, bu, bv, bw, bx, by int64
	var bz, bA, bB, u, bC, bD, bE, ad, bF, bG, ae, af, bH, bI, bJ, bK int64
	var bL, ag, ah, f, bM, ai int64
	var bN, v, bO, aj, bP, g, ak, w, al, bQ, h, am, x, an, y, z float64
	var ao, bR, ap, aq, bS, ar, p, bT float64
	_, _ = aG, aH
	as = m.G0
	b = as - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(at-(b+448)) < 131073 {
		goto i
	}
	Fn1438(m, b+448)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
i:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	A = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[14]))))
	q = A * 12
	k = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[15])))
	aw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[16])))
	if uint32(aw) <= uint32(k) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[15]))) = k + B
	ax = *(*int32)(unsafe.Add(a, _consts[17]))
	ay = 37
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(k)>>4)))) = uint8(ay)
	d = k
m:
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aA+d))) = l1
	l = d + 32
	C = 0
n:
	D = 0
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	E = aB + l
	*(*uint8)(unsafe.Add(a, uint32(E+-16))) = uint8(D)
	T = 0
	*(*int64)(unsafe.Add(a, uint32(E+-24))) = T
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	F = aC + l
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(F+-8))) = T
	G = C + 2
	if 4 != G {
		l = l + 32
		C = G
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aD+d)+4)) = 4
	c = av + d
	bN = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bN
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(U)
	if uint32(base.I32_wrap_i64(U)) < 3 {
		goto o
	}
	Fn3745(m, d)
	a = m.M
o:
	v = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = v
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto p
	}
	Fn3745(m, d)
	a = m.M
p:
	bO = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bO
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(V)
	if uint32(base.I32_wrap_i64(V)) < 3 {
		goto q
	}
	Fn3745(m, d)
	a = m.M
q:
	j = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	aj = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = aj
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto r
	}
	Fn3745(m, d)
	a = m.M
r:
	if o == 1 {
		g = v
		goto s
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a4
	Fn1534(m, b+368, b+320)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+368))
	g = bP
s:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
u:
	if I&1 != 0 {
		goto c
	}
	if o == 1 {
		h = v
		goto v
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a6
	Fn1534(m, b+368, b+304)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+368))
	h = bQ
v:
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
x:
	if K&2 != 0 {
		goto c
	}
	L = base.I32_trunc_sat_f64_u(aj)
	aG = base.B2i32(j&4294967295 != 7)
	if j&4294967295 != 7 {
		goto y
	}
	if L == 0 {
		goto c
	}
y:
	if j&4294967295 != 7 {
		goto z
	}
	if L == 0 {
		goto d
	}
z:
	y = *(*float64)(unsafe.Add(a, uint32(l6)))
	N = base.I32_trunc_sat_f64_u(y)
	r = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	i = base.I32_wrap_i64(r)
	aH = base.B2i32(i&-129 == 67)
j:
	a7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a8
	Fn3828(m, b+416, b+288, 86328, 1185560)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a9
	W = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = W
	if W != 1 {
		goto f
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.F64_ne(z, float64(3))&base.F64_ne(z, float64(4)) != 0 {
		goto f
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bb
	Fn3828(m, b+368, b+272, 146200, 1185632)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	Fn3828(m, b+384, b+256, 95008, 1185704)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	bc = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bc
	ao = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if s != 1 {
		goto A
	}
	if r != 1 {
		goto e
	}
	if base.F64_eq(ao, y) != 0 {
		goto c
	}
e:
	if base.F64_ne(z, float64(4)) != 0 {
		goto g
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bi
	Fn3828(m, b+368, b+208, 5712, 1185776)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bk
B:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Z
	bl = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bl
	if base.I32_wrap_i64(Z) != 7 {
		goto C
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.I32_trunc_sat_f64_u(bR) == 0 {
		goto g
	}
C:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bn
	Fn3828(m, b+368, b+192, 86328, 1185848)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bo
	aa = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aa
	if aa != 1 {
		goto b
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_ne(ap, float64(3))&base.F64_ne(ap, float64(4)) != 0 {
		goto b
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bq
	Fn3828(m, b+368, b+176, 146200, 1185920)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	Fn3828(m, b+368, b+160, 95008, 1185992)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	br = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = br
	aq = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if t != 1 {
		goto D
	}
	if r != 1 {
		goto b
	}
	if base.F64_ne(aq, y) != 0 {
		goto b
	}
d:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	m.G0 = b + 2496
	return
a:
	return
l:
	az = Fn3718(m, B, 37)
	a = m.M
	d = az
	goto m
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		H = 0
		goto E
	}
	ak = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), ak)), g)
	if base.F64_lt(w, float64(0)) != 0 {
		goto F
	}
	al = w
G:
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(al))
E:
	I = H
	goto u
F:
	al = base.F64_add(w, ak)
	goto G
c:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[8]))
	R = Fn3696(m, aY, 6)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	S = R + a0
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(S))) = aZ + 905
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(R)
	ah = 6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ah
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	bM = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bM
	Fn515(m, b+368, a1, b+32, b+16, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto d
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		J = 0
		goto H
	}
	am = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), am)), h)
	if base.F64_lt(x, float64(0)) != 0 {
		goto I
	}
	an = x
J:
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(an))
H:
	K = J
	goto x
I:
	an = base.F64_add(x, am)
	goto J
h:
	bL = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = bL
	ag = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = ag
	if base.I32_wrap_i64(ag) != 7 {
		goto j
	}
	bT = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(bT) != 0 {
		goto j
	}
	goto d
f:
	bH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	Fn3828(m, b+368, b+48, 5712, 1186280)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bK
	n = b + 416
	goto h
A:
	O = base.I32_wrap_i64(s)
	if O&-129 != 67 {
		goto K
	}
	if i&-129 == 67 {
		goto L
	}
K:
	if O != i {
		goto e
	}
	if base.I32_trunc_sat_f64_u(ao) != N {
		goto e
	}
	goto c
L:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bg
	aL = Fn3809(m, b+240, b+224)
	a = m.M
	if aL != 0 {
		goto c
	}
	goto e
g:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if aS != 7 {
		goto M
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.I32_trunc_sat_f64_u(bS) == 0 {
		goto f
	}
M:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	bA = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bB
	Fn513(m, b+432, aT, b+96)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+432))
	u = int64(*(*uint32)(unsafe.Add(a, uint32(b)+440)))
	if u != 7 {
		goto N
	}
	if base.I32_trunc_sat_f64_u(ar) == 0 {
		goto d
	}
N:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bD
	Fn3828(m, b+368, b+80, 86328, 1186136)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bE
	ad = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ad
	if ad != 1 {
		goto O
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_ne(p, float64(5))&base.F64_ne(p, float64(6))&base.F64_ne(p, float64(26))&base.F64_ne(p, float64(27)) == 0 {
		goto k
	}
O:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	Fn3828(m, b+368, b+64, 148168, 1186208)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ae
	goto g
b:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bx
	Fn3828(m, b+368, b+112, 5712, 1186064)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bz
	goto B
D:
	P = base.I32_wrap_i64(t)
	if P&-129 != 67 {
		goto P
	}
	if i&-129 == 67 {
		goto Q
	}
P:
	if P != i {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aq) != N {
		goto b
	}
	goto d
Q:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bv
	aQ = Fn3809(m, b+144, b+128)
	a = m.M
	if aQ != 0 {
		goto d
	}
	goto b
k:
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ar
	Q = b + 432
	if uint32(base.I32_wrap_i64(u)) < 3 {
		n = Q
		goto h
	}
	Fn3745(m, d)
	a = m.M
	n = Q
	goto h
	goto k
}
func Fn537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var V, b, W, X, n, t, u, o, h, Y, Z, aa, ab, e, ac, i int32
	var v, w, ad, x, ae, y, z, af, j, ag, p, q, k, ah, ai, aj int32
	var ak, al, am, A, f, an, ao, ap, B, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, C, aA, aB, D, aC, E, aD, aE, aF, aG, aH int32
	var c, F, G, H, aI, aJ, I, aK, aL, J, K, aM, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, aX, g, aY, aZ, a0, a1, a2, L, r, a3 int64
	var N, a4, a5, O, P, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, l, Q, bA, bB, bC, bD, bE, s, bF, bG, bH, bI, bJ int64
	var bK, bL, R int64
	var bM, bN, S, d, T, bO, bP, U, bQ, bR, bS, bT, bU float64
	V = m.G0
	b = V - 2688
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(W-(b+608)) < 131073 {
		goto h
	}
	Fn1438(m, b+608)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[14]))))
	o = t * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	Y = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[16])))
	if uint32(Y) <= uint32(h) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15]))) = h + u
	Z = *(*int32)(unsafe.Add(a, _consts[17]))
	aa = 37
	*(*uint8)(unsafe.Add(a, uint32(Z+int32(uint32(h)>>4)))) = uint8(aa)
	e = h
o:
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ac+e))) = l1
	i = e + 32
	v = 0
p:
	w = 0
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	x = ad + i
	*(*uint8)(unsafe.Add(a, uint32(x+-16))) = uint8(w)
	F = 0
	*(*int64)(unsafe.Add(a, uint32(x+-24))) = F
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	y = ae + i
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(y+-8))) = F
	z = v + 2
	if 2 != z {
		i = i + 32
		v = z
		goto p
	}
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(af+e)+4)) = 2
	j = n + e
	bM = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = bM
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(j)+32)) = uint8(G)
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto q
	}
	Fn3745(m, e)
	a = m.M
q:
	bN = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = bN
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(H)
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto r
	}
	Fn3745(m, e)
	a = m.M
r:
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aJ
	Fn3828(m, b+2672, b+448, 148200, 1168640)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = I
	S = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = S
	p = base.I32_trunc_sat_f64_u(S)
	q = base.I32_wrap_i64(I)
	if q != 7 {
		goto s
	}
	if p == 0 {
		goto e
	}
s:
	k = n + p
	d = float64(0)
t:
	if q == 72 {
		goto u
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aL
	Fn2476(m, b+2672, b+432)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	J = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = T
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = K
	if J != K {
		goto v
	}
	if base.F64_lt(d, T) != 0 {
		goto i
	}
e:
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bv
	Fn3828(m, b+2672, b+112, 94944, 1169360)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	if bw != 1 {
		goto w
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	if base.F64_eq(bS, float64(3)) != 0 {
		goto b
	}
w:
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	Fn3828(m, b+560, b+96, 148328, 1169432)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bz
	l = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = l
	if base.I32_wrap_i64(l) != 7 {
		goto x
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+592))
	C = base.I32_trunc_sat_f64_u(bT)
	if C == 0 {
		goto j
	}
	if l != 7 {
		goto c
	}
	if C != 0 {
		goto c
	}
y:
	Fn3716(m, 42, 87936)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
n:
	ab = Fn3718(m, u, 37)
	a = m.M
	e = ab
	goto o
k:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = U
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a9
	Fn3828(m, b+2672, b+272, 134328, 1168712)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ba
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bQ
	bb = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bc
	Fn3828(m, b+2672, b+256, 86568, 1168784)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bd
	bR = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bR
	be = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bf
	Fn3828(m, b+512, b+240, 148224, 1168856)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bh
	Fn3828(m, b+496, b+224, 148304, 1169288)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bj
	Fn521(m, b+480, b+208)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	bo = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bm
	bs = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bt
	Fn3655(m, b+2672, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = base.F64_add(d, float64(1))
	goto t
d:
	r = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = r
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a3
	if base.I32_wrap_i64(r) != 0 {
		O = r
		goto z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(p)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a4
	Fn2168(m, b+544, b+288, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	O = a5
z:
	bP = *(*float64)(unsafe.Add(a, uint32(b)+544))
	P = O
	U = bP
	goto k
f:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = L
	goto d
g:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	bO = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	P = a2
	U = bO
	goto k
u:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(d, base.F64_convert_i32_u(am)) == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = d
	if base.F64_gt(d, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto l
	}
	f = base.I32_trunc_sat_f64_u(d)
A:
	if 2147483646 < uint32(f) {
		goto m
	}
	if base.F64_ne(d, base.F64_convert_i32_u(f)) != 0 {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(an) <= uint32(f) {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(ao) <= uint32(f) {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = *(*int64)(unsafe.Add(a, uint32(n+ap+f<<3)))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = g
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = d
	if q&-129 != 67 {
		goto C
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aT
	Fn1690(m, b+2672, b+352, b+336)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto g
v:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aP
	ai = Fn3822(m, b+416, b+400)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != -1 {
		goto e
	}
	goto i
C:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aX
	Fn2482(m, b+2672, b+384, b+368)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto g
l:
	if base.F64_gt(d, float64(0)) != 0 {
		goto D
	}
	A = 0
E:
	f = A
	goto A
D:
	A = -1
	goto E
m:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a1
	Fn2482(m, b+2672, b+320, b+304)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto g
B:
	if g&4398046511104 != 0 {
		B = b + 2672
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
b:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	m.G0 = b + 2688
	return
j:
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	Fn3828(m, b+2672, b+48, 148512, 1170008)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = s
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bF
	if s == 0 {
		goto b
	}
	if s != 7 {
		goto F
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(bU) == 0 {
		goto b
	}
F:
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bH
	Fn3828(m, b+528, b+32, 148512, 1170080)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	Fn2509(m, b+2672, b+16, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
c:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[8]))
	D = Fn3696(m, aA, 6)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	E = D + aC
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(E))) = aB + 1005
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(D)
	Q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	bA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	Fn2502(m, b+2672, b+80, b+64)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
x:
	if l == 0 {
		goto y
	}
	goto c
	goto c
}
func Fn557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var I, a, J, K, L, j, d, N, O, e, P, Q, R, f, g, S int32
	var T, U, h, V, W, X, Y, Z, aa, i, ab, ac, ad, ae, af int32
	var c, ag, ah, k, l, ai, aj, n, ak, al, am, o, an, ao, ap, aq int64
	var ar, p, q, r, as, at, au, av, aw, ax, ay, az, aA, aB, aC, s int64
	var aD, aE, t, aF, aG, u, aH, aI, v, w, aJ, aK, aL, x, aM, aN int64
	var aO, aP, aQ, aR, aS, aT, aU, y, aV, aW, z, aX, aY, A, aZ, a0 int64
	var B, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, C, bb, bc, D int64
	var E, F, bd, be, G, H, bf, bg, bh, bi, bj, bk, bl, bm, bn float64
	I = m.G0
	a = I - 2864
	m.G0 = a
	if 33030144 <= uint32(a+816) {
		goto f
	}
	J = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(J-(a+816)) < 131073 {
		goto f
	}
	Fn1438(m, a+816)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = c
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
	ag = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ah
	L = Fn3808(m, a+448, 90728, 8)
	b = m.M
	if L != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[1]))
	d = j + l1
	k = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = k
	E = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = E
	if k != 1 {
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = base.F64_add(E, float64(1))
	e = a + 784
g:
	F = *(*float64)(unsafe.Add(b, uint32(e)))
	o = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	if base.I32_wrap_i64(o) != 72 {
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = 1
	bd = *(*float64)(unsafe.Add(b, uint32(l4)))
	P = *(*int32)(unsafe.Add(b, uint32(j+base.I32_trunc_sat_f64_u(bd))))
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = base.F64_convert_i32_u(P)
	f = a + 752
h:
	be = *(*float64)(unsafe.Add(b, uint32(f)))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = 37
	G = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = base.I64_extend_i32_u(g) & 255
	p = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = p
	H = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = H
	if p != 1 {
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = base.F64_add(H, float64(1))
n:
	aw = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ax
	Fn547(m, a+736, a+320)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if o != 1 {
		goto i
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+744))
	if ay != 1 {
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = 1
	bf = *(*float64)(unsafe.Add(b, uint32(a)+736))
	bg = *(*float64)(unsafe.Add(b, uint32(l4)))
	*(*float64)(unsafe.Add(b, uint32(a)+720)) = base.F64_add(bf, bg)
c:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aG
o:
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = u
	aH = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aI
	v = 4680776030581948416
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = u
	Fn1721(m, a+688, a+240, a+224)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	bi = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+672)) = bi
	w = int64(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = w
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aL
	Fn2482(m, a+656, a+208, a+192)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = base.F64_add(base.F64_sub(base.F64_sub(float64(120), base.F64_add(F, F)), be), float64(-1))
	x = 1
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = x
	Y = *(*int32)(unsafe.Add(b, uint32(d)))
	aM = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = x
	aO = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aO
	Fn553(m, a+624, Y, a+176, a+160)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+696))
	if aP != 1 {
		goto j
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+632))
	if aQ != 1 {
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = 1
	bj = *(*float64)(unsafe.Add(b, uint32(a)+688))
	bk = *(*float64)(unsafe.Add(b, uint32(a)+624))
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = base.F64_add(bj, bk)
d:
	aX = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aY
p:
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = A
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a0
	B = 4684204307837353984
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = A
	Fn1721(m, a+576, a+80, a+64)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if g&127 != 67 {
		goto q
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+584))
	if a1&4294967167 != 67 {
		goto e
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a))) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = a5
	Fn3802(m, a+544, a+16, a)
	b = m.M
r:
	bn = *(*float64)(unsafe.Add(b, uint32(a)+544))
	C = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*uint8)(unsafe.Add(b, uint32(d)+32)) = uint8(C)
	*(*float64)(unsafe.Add(b, uint32(d)+24)) = bn
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto b
	}
	Fn3745(m, l1)
	b = m.M
b:
	af = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if af == 0 {
		goto s
	}
	bb = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bc
t:
	m.G0 = a + 2864
	return
a:
	return
k:
	l = 1
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = l
	ai = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aj
	n = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = l
	Fn1985(m, a+784, a+432, a+416)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+792))
	if ak == 1 {
		e = a + 784
		goto g
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = am
	Fn1534(m, a+544, a+400)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = a + 544
	goto g
l:
	an = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ao
	Fn2476(m, a+752, a+384)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+760))
	if ap == 1 {
		f = a + 752
		goto h
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ar
	Fn1534(m, a+544, a+368)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = a + 544
	goto h
m:
	q = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = q
	r = 1
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = r
	as = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = r
	Fn1985(m, a+544, a+352, a+336)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = av
	goto n
i:
	az = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aC
	Fn1985(m, a+720, a+304, a+288)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)+728))
	if h < 6 {
		goto c
	}
	bh = *(*float64)(unsafe.Add(b, uint32(a)+720))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bh) == 0) != 0 {
		goto c
	}
	if h|128 == 195 {
		goto c
	}
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = s
	aD = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aE
	t = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = s
	Fn1776(m, a+704, a+272, a+256)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto o
j:
	aR = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aU
	Fn1985(m, a+608, a+144, a+128)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(a)+616))
	if i < 6 {
		goto d
	}
	bl = *(*float64)(unsafe.Add(b, uint32(a)+608))
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bl) == 0) != 0 {
		goto d
	}
	if i|128 == 195 {
		goto d
	}
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = y
	aV = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aW
	z = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = y
	Fn1776(m, a+592, a+112, a+96)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto p
e:
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ba
	Fn1604(m, a+544, a+48, a+32)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto r
q:
	if g&255 != 1 {
		goto e
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+584))
	if a6 != 1 {
		goto e
	}
	bm = *(*float64)(unsafe.Add(b, uint32(a)+576))
	ad = 1
	*(*uint8)(unsafe.Add(b, uint32(d)+32)) = uint8(ad)
	*(*float64)(unsafe.Add(b, uint32(d)+24)) = base.F64_add(G, bm)
	goto b
s:
	D = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(b, uint32(l0))) = D
	goto t
}
func Fn580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var S, b, T, U, V, W, X, Y, Z, aa, ab, ac, k, ad, ae, af int32
	var f, d, ag, ah, ai, l, aj, ak, al, am, n, an, ao, ap, o, aq int32
	var ar, as, at, au, p, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var e, aE, aF, g, aG, aH, aI, aJ, aK, aL, h, aM, aN, aO, aP, aQ int64
	var aR, aS, q, aT, aU, r, s, t, u, aV, aW, v, aX, w, aY, aZ int64
	var x, y, a0, a1, z, A, a2, a3, B, C, a4, a5, D, E, a6, a7 int64
	var F, c, a8, a9, ba, bb, bc, bd, G, be, bf, H, bg, bh, I, J int64
	var bi, bj, bk, bl, bm, bn, i, j, bo, bp, bq, br, bs, bt, K int64
	var L, N, bu, O, P, Q, R, bv float64
	S = m.G0
	b = S - 2816
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(T-(b+768)) < 131073 {
		goto g
	}
	Fn1438(m, b+768)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	aE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aF
	Fn3828(m, b+736, b+496, 149808, 1490840)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g
	aG = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aG
	if 1 < uint64(g+-1) {
		goto l
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+736))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) == 1 {
		goto h
	}
d:
	h = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = h
	aM = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aM
	if 1 < uint64(h+-1) {
		goto m
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+736))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto i
	}
e:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[8]))
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	k = aa
c:
	q = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(q+-1) {
		goto n
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+752))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		goto j
	}
k:
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD == 0 {
		goto o
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
p:
	m.G0 = b + 2816
	return
a:
	return
h:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aK
	Fn3828(m, b+720, b+464, 94944, 1490912)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 2
	aL = *(*int64)(unsafe.Add(a, uint32(b)+728))
	bu = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.B2i32(aL == 1) & base.F64_eq(bu, float64(10)))
	goto d
l:
	if g == 0 {
		goto d
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aI
	W = Fn3702(m, b+480)
	a = m.M
	if W == 0 {
		goto d
	}
	goto h
i:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aQ
	Fn3828(m, b+704, b+432, 160648, 1490984)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aS
	goto e
m:
	if h == 0 {
		goto e
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aO
	Y = Fn3702(m, b+448)
	a = m.M
	if Y == 0 {
		goto e
	}
	goto i
j:
	r = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	Fn3828(m, b+656, b+400, 160648, 1491056)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = t
	aV = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aW
	Fn3828(m, b+656, b+384, 155192, 1491128)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = v
	aX = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aX
	f = base.I32_wrap_i64(v)
	if f|128 != 195 {
		goto b
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+736))
	d = ac + base.I32_trunc_sat_f64_u(bv)
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	switch ag + -4 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
b:
	bk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
	Fn3828(m, b+656, b+48, 148184, 1491272)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	bo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b))) = br
	Fn2475(m, b+656, b+32, b+16, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
n:
	if q == 0 {
		goto k
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aU
	ad = Fn3702(m, b+416)
	a = m.M
	if ad == 0 {
		goto k
	}
	goto j
t:
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = G
	be = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bf
	H = 4684775779005890560
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	ax = Fn3809(m, b+304, b+288)
	a = m.M
	if ax == 0 {
		goto b
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bh
	Fn3828(m, b+656, b+272, 120608, 1491200)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = I
	Fn2491(m, b+512, b+256)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bj
	aA = Fn3808(m, b+240, 161120, 10)
	a = m.M
	if aA != 0 {
		goto c
	}
	goto b
f:
	if k&1 == 0 {
		as = 0
		at = Fn3696(m, as, 6)
		a = m.M
		au = *(*int32)(unsafe.Add(a, _consts[1]))
		p = at + au
		*(*int32)(unsafe.Add(a, uint32(p)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(p))) = ab + 1006
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	ba = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	Fn580(m, b+656, b+128, l2, b+112, b+96, b+80)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	Fn560(m, b+656, l2, b+64)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	k = 1
	goto c
u:
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = E
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a7
	F = 4686374743790583808
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	ar = Fn3809(m, b+224, b+208)
	a = m.M
	if ar == 0 {
		goto b
	}
	goto f
r:
	if f != 195 {
		goto v
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	o = ao
w:
	if o != 83 {
		goto b
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = C
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a5
	D = 4684775229250076672
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = C
	aq = Fn3809(m, b+368, b+352)
	a = m.M
	if aq != 0 {
		goto c
	}
	goto b
s:
	if f != 195 {
		goto x
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	n = al
y:
	if n != 83 {
		goto b
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = A
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a3
	B = 4684774679494262784
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = A
	an = Fn3809(m, b+336, b+320)
	a = m.M
	if an != 0 {
		goto c
	}
	goto b
q:
	if f != 195 {
		goto z
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	l = ah
A:
	switch l&65535 + -66 {
	case 0:
		goto u
	default:
		goto b
	case 6:
		goto B
	case 10:
		goto t
	}
z:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	l = ai
	goto A
B:
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = w
	aY = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aZ
	x = 4684759561209380864
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	aj = Fn3809(m, b+192, b+176)
	a = m.M
	if aj != 0 {
		goto f
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = y
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a1
	z = 4686374468912676864
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	ak = Fn3809(m, b+160, b+144)
	a = m.M
	if ak != 0 {
		goto f
	}
	goto b
x:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	n = am
	goto y
v:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	o = ap
	goto w
o:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto p
}
func Fn633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aR, b, aS, aT, aU, G, H, I, J, aV, K, L, N, aW, O, P int32
	var Q, aX, aY, aZ, R, S, a0, T, U, V, W, q, X, Y, r, Z int32
	var a1, a2, aa, ab, ac, ad, d, a3, a4, a5, ae, a6, a7, a8, a9, ba int32
	var af, ag, ah, bb, ai, aj, ak, al, am, an int32
	var h, s, bc, bd, be, ao, bf, bg, bh, bi, ap, aq, bj, bk, bl, t int64
	var bm, bn, ar, as, bo, bp, bq, br, p, at, bs, bt, bu, bv, bw, bx int64
	var by, bz, e, bA, u, au, bB, bC, v, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int64
	var b0, b1, b2 int64
	var i, av, w, aw, j, ax, x, ay, k, az, y, aA, aB, b3, f, aC float64
	var z, aD, l, aE, A, aF, aG, b4, g, b5, b6, c, aH, B, aI, b7 float64
	var aJ, b8, C, n, aK, D, aL, o, aM, E, aN, aO, F, aP, aQ float64
	aR = m.G0
	b = aR - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aS-(b+448)) < 131073 {
		goto d
	}
	Fn1438(m, b+448)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if s == 1 {
		G = l3
		goto i
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bd
	Fn1534(m, b+368, b+304)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	G = b + 368
i:
	i = *(*float64)(unsafe.Add(a, uint32(G)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto j
	}
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
k:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	J = int32(uint32(I)>>3) & 1
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(J)
	if J == 0 {
		aq = s
		goto l
	}
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = be
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ao
	if ao == 1 {
		K = b + 416
		goto m
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bg
	Fn1534(m, b+368, b+288)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	K = b + 368
m:
	j = *(*float64)(unsafe.Add(a, uint32(K)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
o:
	if s == 1 {
		O = l3
		goto p
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bi
	Fn1534(m, b+352, b+272)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	O = b + 352
p:
	k = *(*float64)(unsafe.Add(a, uint32(O)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	Q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
r:
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ap
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(Q&32 | N)
	aq = ap
l:
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bk
	Fn3828(m, b+432, b+256, 158808, 1219976)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bl
	t = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	aB = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if t != 1 {
		goto s
	}
	if base.F64_eq(aB, float64(0)) != 0 {
		goto e
	}
s:
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bn
	Fn3828(m, b+368, b+240, 158832, 1220048)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = as
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(l2))) = as
	if t == 1 {
		f = aB
		goto t
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bp
	Fn1534(m, b+368, b+224)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	f = b3
t:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
v:
	if aq == 1 {
		T = l3
		goto w
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = br
	Fn1534(m, b+352, b+208)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	T = b + 352
w:
	l = *(*float64)(unsafe.Add(a, uint32(T)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto x
	}
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
y:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	W = V & S
	aG = base.F64_convert_i32_s(W)
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aG
	if W < 1 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	X = q + l1
	b4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = base.I32_trunc_sat_f64_u(b4)
	r = q + Y
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	g = aG
z:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 37
	b5 = *(*float64)(unsafe.Add(a, uint32(X)+1080))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = b5
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	at = int64(*(*uint8)(unsafe.Add(a, uint32(X)+1088)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	bs = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bu
	Fn2475(m, b+384, b+192, b+176, b+160)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if bv == 1 {
		aa = b + 384
		goto A
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bx
	Fn1534(m, b+368, b+144)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	aa = b + 368
A:
	b6 = *(*float64)(unsafe.Add(a, uint32(aa)))
	c = base.F64_sub(float64(31), b6)
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	ac = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
C:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = c
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bz
	if Z != 72 {
		goto D
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto f
	}
	d = base.I32_trunc_sat_f64_u(c)
E:
	if 2147483646 < uint32(d) {
		goto g
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(a3) <= uint32(d) {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(a4) <= uint32(d) {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = *(*int64)(unsafe.Add(a, uint32(q+a5+d<<3)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto F
	}
	v = 1
	C = base.F64_reinterpret_i64(e)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = C
c:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if bV == 1 {
		af = b + 432
		goto G
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bX
	Fn1534(m, b+368, b+16)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	af = b + 368
G:
	n = *(*float64)(unsafe.Add(a, uint32(af)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto H
	}
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
I:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if bY == 1 {
		ai = b + 384
		goto J
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = b0
	Fn1534(m, b+352, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ai = b + 352
J:
	o = *(*float64)(unsafe.Add(a, uint32(ai)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto K
	}
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
L:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(ak | ah)
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto M
	}
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
N:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	an = am & int32(int64(int32(1)<<(uint(ac)%32))^int64(int32(-1)))
	aQ = base.F64_convert_i32_s(an)
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aQ
	if 0 < an {
		g = aQ
		goto z
	}
e:
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b2
	m.G0 = b + 2496
	return
a:
	return
j:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		H = 0
		goto O
	}
	av = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), av)), i)
	if base.F64_lt(w, float64(0)) != 0 {
		goto P
	}
	aw = w
Q:
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aw))
O:
	I = H
	goto k
P:
	aw = base.F64_add(w, av)
	goto Q
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		L = 0
		goto R
	}
	ax = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), ax)), j)
	if base.F64_lt(x, float64(0)) != 0 {
		goto S
	}
	ay = x
T:
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ay))
R:
	N = L
	goto o
S:
	ay = base.F64_add(x, ax)
	goto T
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		P = 0
		goto U
	}
	az = float64(4.294967296e+09)
	y = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), az)), k)
	if base.F64_lt(y, float64(0)) != 0 {
		goto V
	}
	aA = y
W:
	P = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aA))
U:
	Q = P
	goto r
V:
	aA = base.F64_add(y, az)
	goto W
u:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		R = 0
		goto X
	}
	aC = float64(4.294967296e+09)
	z = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), aC)), f)
	if base.F64_lt(z, float64(0)) != 0 {
		goto Y
	}
	aD = z
Z:
	R = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aD))
X:
	S = R
	goto v
Y:
	aD = base.F64_add(z, aC)
	goto Z
x:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		U = 0
		goto aa
	}
	aE = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), aE)), l)
	if base.F64_lt(A, float64(0)) != 0 {
		goto ab
	}
	aF = A
ac:
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aF))
aa:
	V = U
	goto y
ab:
	aF = base.F64_add(A, aE)
	goto ac
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		ab = 0
		goto ad
	}
	aH = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), aH)), c)
	if base.F64_lt(B, float64(0)) != 0 {
		goto ae
	}
	aI = B
af:
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aI))
ad:
	ac = ab
	goto C
ae:
	aI = base.F64_add(B, aH)
	goto af
D:
	if Z&-129 != 67 {
		goto ag
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bM
	Fn1690(m, b+368, b+96, b+80)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bO
	goto c
f:
	if base.F64_gt(c, float64(0)) != 0 {
		goto ah
	}
	ad = 0
ai:
	d = ad
	goto E
ah:
	ad = -1
	goto ai
g:
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	Fn2482(m, b+368, b+64, b+48)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bI
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(Y)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	bB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bB
	Fn2168(m, b+368, b+32, d)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+376))
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	v = bC
	C = b8
	goto h
F:
	if e&4398046511104 == 0 {
		goto aj
	}
	ae = b + 368
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	bA = *(*int64)(unsafe.Add(a, uint32(b)+376))
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	u = bA
	aJ = b7
ak:
	if base.I32_wrap_i64(u) != 0 {
		v = u
		C = aJ
		goto h
	}
	goto b
aj:
	u = int64(uint64(e)>>43) & 255
	aJ = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto ak
ag:
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bS
	Fn2482(m, b+368, b+128, b+112)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bU
	goto c
H:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		ag = 0
		goto al
	}
	aK = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), aK)), n)
	if base.F64_lt(D, float64(0)) != 0 {
		goto am
	}
	aL = D
an:
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aL))
al:
	ah = ag
	goto I
am:
	aL = base.F64_add(D, aK)
	goto an
K:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		aj = 0
		goto ao
	}
	aM = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), aM)), o)
	if base.F64_lt(E, float64(0)) != 0 {
		goto ap
	}
	aN = E
aq:
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aN))
ao:
	ak = aj
	goto L
ap:
	aN = base.F64_add(E, aM)
	goto aq
M:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		al = 0
		goto ar
	}
	aO = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), aO)), g)
	if base.F64_lt(F, float64(0)) != 0 {
		goto as
	}
	aP = F
at:
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aP))
ar:
	am = al
	goto N
as:
	aP = base.F64_add(F, aO)
	goto at
}
func Fn776(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, b, T, U, i, c, k, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, p, q, e, aj, ak, r, al, am, g, an, s int32
	var d, t, ao, ap, aq, ar, j, as, at int32
	var h, au, av, aw, ax, u, ay, az, v, w, aA, aB, x, aC, aD, y int64
	var z, aE, aF, A, aG, aH, B, C, aI, aJ, D, aK, aL, E, F, aM int64
	var aN, G, aO, aP, H, I, aQ, aR, J, aS, aT, K, L, aU, aV, N int64
	var aW, aX, l, O, aY, aZ, a0, a1, a2, a3, P, a4, a5, a6, a7, a8 int64
	var a9, ba, bb, bc, bd, be, Q int64
	var n, bf, bg, bh, bi, bj, bk, bl, R, f, bm, bn, bo, o, bp float64
	S = m.G0
	b = S - 2512
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(T-(b+448)) < 131073 {
		goto b
	}
	Fn1438(m, b+448)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	c = i + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+696))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+704)))
	if k != 1 {
		o = n
		j = k
		goto c
	}
	if base.F64_ne(n, float64(0)) != 0 {
		o = n
		j = k
		goto c
	}
	au = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = au
	av = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = av
	Fn3828(m, b+432, b+336, 84560, 1154672)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ax
	Fn3828(m, b+416, b+320, 45816, 1154744)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(c)+712)) = bf
	u = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(c)+720)) = uint8(u)
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto e
	}
	Fn3745(m, l1)
	a = m.M
e:
	ay = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	az = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = az
	Fn3828(m, b+2496, b+304, 84560, 1154816)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	Fn3828(m, b+2496, b+288, 145120, 1154888)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aB
	bg = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(c)+728)) = bg
	x = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(c)+736)) = uint8(x)
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto f
	}
	Fn3745(m, l1)
	a = m.M
f:
	aC = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aC
	aD = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aD
	Fn3828(m, b+2496, b+272, 84560, 1154960)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	Fn3828(m, b+2496, b+256, 85584, 1155032)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aF
	bh = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(c)+744)) = bh
	A = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(c)+752)) = uint8(A)
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto g
	}
	Fn3745(m, l1)
	a = m.M
g:
	aG = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aG
	aH = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aH
	Fn3828(m, b+2496, b+240, 84560, 1155104)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	Fn3828(m, b+2496, b+224, 84576, 1155176)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aJ
	bi = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(c)+760)) = bi
	D = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(c)+768)) = uint8(D)
	if uint32(base.I32_wrap_i64(D)) < 3 {
		goto h
	}
	Fn3745(m, l1)
	a = m.M
h:
	aK = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aK
	aL = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aL
	Fn3828(m, b+2496, b+208, 84560, 1155248)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	Fn3828(m, b+2496, b+192, 145128, 1155320)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aN
	bj = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(c)+776)) = bj
	G = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(c)+784)) = uint8(G)
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto i
	}
	Fn3745(m, l1)
	a = m.M
i:
	aO = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aO
	aP = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	Fn3828(m, b+2496, b+176, 84560, 1155392)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	Fn3828(m, b+2496, b+160, 145144, 1155464)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aR
	bk = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(c)+792)) = bk
	J = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(c)+800)) = uint8(J)
	if uint32(base.I32_wrap_i64(J)) < 3 {
		goto j
	}
	Fn3745(m, l1)
	a = m.M
j:
	aS = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aS
	aT = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aT
	Fn3828(m, b+2496, b+144, 84560, 1155536)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	Fn3828(m, b+2496, b+128, 145168, 1155608)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aV
	bl = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(c)+808)) = bl
	N = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(c)+816)) = uint8(N)
	if uint32(base.I32_wrap_i64(N)) < 3 {
		goto k
	}
	Fn3745(m, l1)
	a = m.M
k:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+832)))
	R = *(*float64)(unsafe.Add(a, uint32(c)+824))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = base.I64_extend_i32_u(p) & 255
	q = 4
	Fn1522(m, b+2496, q)
	a = m.M
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aX
	f = *(*float64)(unsafe.Add(a, uint32(b)+416))
	e = i + base.I32_trunc_sat_f64_u(f)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(p)
	aj = 514
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(aj)
	ak = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(ak)
	l = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = R
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = l
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[24])))
	if r != 0 {
		goto l
	}
	al = Fn3796(m, 145184)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(al)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	aY = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	Fn2031(m, b+2496, b+112, 1062080, b+96)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
m:
	a1 = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a1
	a2 = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+424)))
	Fn3828(m, b+2496, b+80, 84560, 1155680)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a3
	bm = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bm
	s = 7
	Fn1522(m, b+400, s)
	a = m.M
	bn = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = i + base.I32_trunc_sat_f64_u(bn)
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = f
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = f
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = f
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = f
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[25])))
	if t != 0 {
		goto n
	}
	ao = Fn3796(m, 145232)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ao)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a6
	Fn2031(m, b+2496, b+64, 1062152, b+48)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
o:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba
	Fn1545(m, b+2496, b+32, b+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+704)))
	bo = *(*float64)(unsafe.Add(a, uint32(c)+696))
	o = bo
	j = ar
c:
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = base.I64_extend_i32_u(j) & 255
	if j&255 != 1 {
		goto p
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bc
d:
	bp = *(*float64)(unsafe.Add(a, uint32(b)+352))
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+704)) = uint8(at)
	*(*float64)(unsafe.Add(a, uint32(c)+696)) = base.F64_add(bp, float64(1))
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	m.G0 = b + 2512
	return
a:
	return
l:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(r)
	goto m
n:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(t)
	goto o
p:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b))) = be
	Fn1525(m, b+352, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, ab, ac, ad, ae, af, k, l, ag, ah, ai, aj, n int32
	var o, ak, al, p, q, am, an, ao, ap, aq, r, ar, as, at, au, av int32
	var aw, s, t, u, h, e, ax, ay, az, aA, d, aB, v, f, w, i int32
	var x, aC, aD, aE, aF, aG, aH, aI, y, z, aJ, aK, aL int32
	var c, aM, aN, aO, aP, aQ, A, B, aR, aS, aT, aU, C, D, aV, aW int64
	var aX, aY, aZ, a0, E, F, G, H, a1, a2, j, a3, I, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, J, bo, bp, bq, br, bs, bt, bu, g, K, bv, bw, bx, by, bz int64
	var bA, bB, bC, L, N, bD, bE, O, P, bF, bG, bH, bI, bJ, bK, bL int64
	var bM, Q, R, bN, bO, bP, bQ, bR int64
	var bS, bT, S, T, U, V, bU, W, X, bV float64
	Y = m.G0
	b = Y - 2688
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Z-(b+576)) < 131073 {
		goto e
	}
	Fn1438(m, b+576)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab != 7 {
		goto h
	}
	bS = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bS) == 0 {
		goto b
	}
h:
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aN
	Fn3828(m, b+560, b+480, 86328, 1373840)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if aO != 1 {
		goto b
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_ne(bT, float64(4)) != 0 {
		goto b
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aQ
	Fn3828(m, b+2672, b+464, 146200, 1373912)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = A
	Fn3828(m, b+544, b+448, 95008, 1373984)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aU
	Fn3828(m, b+512, b+432, 95008, 1374056)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+544))
	C = *(*int64)(unsafe.Add(a, uint32(b)+520))
	T = *(*float64)(unsafe.Add(a, uint32(b)+512))
	D = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if D != 1 {
		goto i
	}
	if C != 1 {
		goto b
	}
	if base.F64_eq(S, T) != 0 {
		goto c
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(l1)
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bb
	Fn3828(m, b+528, b+112, 122232, 1374344)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = p + l1
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	bc = *(*int64)(unsafe.Add(a, uint32(l4)))
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	be = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bc
	bf = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	Fn1301(m, l3, am, b+96, b+80, b+64)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao == 0 {
		goto j
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	Fn1570(m, b+2672, b+48, 5712, b+32, 1374416, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bn
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	r = p + aq
	bU = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bU
	J = int64(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = J
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn1570(m, b+2672, b+16, 88368, b, 1374488, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
k:
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bR
	m.G0 = b + 2688
	return
a:
	return
l:
	Fn3716(m, 42, 85048)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn3716(m, 42, 85048)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bu
	Fn3828(m, b+2672, b+304, 90728, 1374560)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	K = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	if 1 < uint64(g+-1) {
		goto n
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+544))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto f
	}
g:
	aw = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[14]))))
	h = t * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	if uint32(ax) <= uint32(e) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15]))) = e + u
	ay = *(*int32)(unsafe.Add(a, _consts[17]))
	az = 72
	*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(e)>>4)))) = uint8(az)
	d = e
p:
	aB = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	f = v + d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	w = d + 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	base.MemoryFill(m, v+w, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(s+d))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(d)
	i = s
q:
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = by
	x = i + l1
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bz
	Fn1299(m, b+2624, aC, b+272, b+256)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+2632))
	if aE == 0 {
		goto m
	}
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = L
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = N
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	Fn1570(m, b+2672, b+240, 46744, b+224, 1366280, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = O
	P = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bG
	Fn1570(m, b+2672, b+208, 148128, b+192, 1366352, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bI
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH == 0 {
		goto l
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bM
	Fn1570(m, b+2672, b+176, 5712, b+160, 1374632, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Q = 37
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Q
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(y)
	z = i + y
	R = int64(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[27]))))
	bV = *(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = R
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	Fn1570(m, b+2672, b+144, 88368, b+128, 1374704, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto k
c:
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a0
	Fn3828(m, b+2672, b+384, 146200, 1374128)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = E
	Fn3828(m, b+2672, b+368, 95032, 1374200)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = G
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a2
	Fn3828(m, b+2672, b+352, 95032, 1374272)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a3
	U = *(*float64)(unsafe.Add(a, uint32(b)+544))
	V = *(*float64)(unsafe.Add(a, uint32(b)+512))
	I = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if I != 1 {
		goto r
	}
	if j != 1 {
		goto b
	}
	if base.F64_eq(U, V) != 0 {
		goto d
	}
	goto b
i:
	k = base.I32_wrap_i64(C)
	l = base.I32_wrap_i64(D)
	if l&-129 != 67 {
		goto s
	}
	if k&-129 == 67 {
		goto t
	}
s:
	if l != k {
		goto b
	}
	if base.I32_trunc_sat_f64_u(S) == base.I32_trunc_sat_f64_u(T) {
		goto c
	}
	goto b
t:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aY
	ag = Fn3809(m, b+416, b+400)
	a = m.M
	if ag == 0 {
		goto b
	}
	goto c
r:
	n = base.I32_wrap_i64(j)
	o = base.I32_wrap_i64(I)
	if o&-129 != 67 {
		goto u
	}
	if n&-129 == 67 {
		goto v
	}
u:
	if o != n {
		goto b
	}
	if base.I32_trunc_sat_f64_u(U) != base.I32_trunc_sat_f64_u(V) {
		goto b
	}
	goto d
v:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a7
	ak = Fn3809(m, b+336, b+320)
	a = m.M
	if ak != 0 {
		goto d
	}
	goto b
j:
	Fn3716(m, 42, 85048)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	i = av
	goto q
n:
	if g == 0 {
		goto g
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bw
	au = Fn3702(m, b+288)
	a = m.M
	if au == 0 {
		goto g
	}
	goto f
o:
	aA = Fn3718(m, u, 72)
	a = m.M
	d = aA
	goto p
}
func Fn995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ax, b, ay, az, u, v, l, h, aA, aB, aC, aD, e, aE, i, w int32
	var x, aF, y, aG, z, A, aH, aI, aJ, n, B, aK, C, c, d, aL int32
	var o, D, E, F, aM, aN, G, H, aO, aP, aQ, aR, aS, I, aT, aU int32
	var aV, aW, aX, J, K, L, aY, N, aZ, O, a0, a1, a2, P, a3, Q int32
	var a4, R, a5, a6, a7, S, T, a8, a9, ba, U, bb, V, W, X, Y int32
	var bc, bd, Z, aa, be, bf, ab, bg, ac, bh, p, q, r, bi int32
	var f, ad, bj, bk, bl, bm, ae, bn, bo, bp, bq, j, br, bs, bt, bu int64
	var bv, bw, af, ag, bx, ah, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int64
	var bI, bJ, ai, aj, ak, bK, al, bL, bM, bN, bO, bP, s, bQ, bR, bS int64
	var bT, k, bU, bV, bW, bX, bY, bZ, am, an, b0, b1, b2, b3, b4, b5 int64
	var b6, b7, b8, b9, ca, cb, cc, cd int64
	var ao, ap, ce, cf, aq, cg, ch, g, ar, as, ci, cj, at, ck, au, av float64
	var cl, t, aw, cm, cn, co float64
	ax = m.G0
	b = ax - 2672
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ay-(b+592)) < 131073 {
		goto b
	}
	Fn1438(m, b+592)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
	u = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[14]))))
	l = u * 12
	h = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15])))
	aA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16])))
	if uint32(aA) <= uint32(h) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15]))) = h + v
	aB = *(*int32)(unsafe.Add(a, _consts[17]))
	aC = 37
	*(*uint8)(unsafe.Add(a, uint32(aB+int32(uint32(h)>>4)))) = uint8(aC)
	e = h
k:
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aE+e))) = l1
	i = e + 32
	w = 0
l:
	x = 0
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	y = aF + i
	*(*uint8)(unsafe.Add(a, uint32(y+-16))) = uint8(x)
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(y+-24))) = ad
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	z = aG + i
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(z+-8))) = ad
	A = w + 2
	if 2 != A {
		i = i + 32
		w = A
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aH+e)+4)) = 2
	bj = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bj
	bk = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bk
	Fn3828(m, b+576, b+400, 99232, 1516328)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bm
	aJ = 0
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	B = Fn3696(m, aJ, 6)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	C = B + aK
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(C))) = n + 1059
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(B)
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d = c + e
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	o = c + aL
	ao = *(*float64)(unsafe.Add(a, uint32(o)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = ao
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(D)
	E = c + D
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ae
	ap = *(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ap
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = base.I64_extend_i32_u(F) & 255
	if ae != 1 {
		goto c
	}
	if F&255 != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_add(ap, ao)
m:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	br = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	bt = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bw
	Fn2480(m, b+2656, b+352, b+336, b+320, b+304)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ce = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	af = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(af)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = ce
	if uint32(base.I32_wrap_i64(af)) < 3 {
		goto n
	}
	Fn3745(m, e)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(G)
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	H = c + G
	cf = *(*float64)(unsafe.Add(a, uint32(H)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = cf
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ag
	bx = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bx
	Fn3828(m, b+544, b+288, 209648, 1516760)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 0
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = ah
	by = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if by != ah {
		goto o
	}
	aq = float64(0)
	cg = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.F64_gt(cg, aq) != 0 {
		goto d
	}
	g = aq
e:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = g
	ar = float64(0)
	if base.F64_gt(g, ar)|base.F64_lt(g, ar) != 1 {
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = *(*int32)(unsafe.Add(a, uint32(c+aU)))
	Fn991(m, b+480, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 37
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(c+aX)))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(J)
	K = c + J
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[31]))))
	as = *(*float64)(unsafe.Add(a, uint32(K)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = base.I64_extend_i32_u(L) & 255
	bD = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if bD == 1 {
		N = b + 480
		goto q
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bF
	Fn1534(m, b+2656, b+240)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	N = b + 2656
q:
	ci = *(*float64)(unsafe.Add(a, uint32(N)))
	if L&255 == 1 {
		at = as
		goto r
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bH
	Fn1534(m, b+2640, b+224)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	at = cj
r:
	O = c + aV
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[33]))) = uint8(a0)
	*(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[34]))) = base.F64_mul(base.F64_mul(ci, float64(125)), at)
p:
	bI = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bI
	bJ = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bJ
	Fn3828(m, b+2656, b+208, 99232, 1518128)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ai
	a2 = 0
	P = Fn3696(m, a2, 6)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = P + a3
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(Q))) = n + 1060
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(P)
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 6
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	R = c + a4
	ck = *(*float64)(unsafe.Add(a, uint32(R)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = ck
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	bK = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bK
	Fn3828(m, b+2656, b+192, 209648, 1518704)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	a7 = *(*int32)(unsafe.Add(a, uint32(c+a6)))
	S = c + a7
	av = *(*float64)(unsafe.Add(a, uint32(S)+uint32(_consts[34])))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[33]))))
	al = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = base.I64_extend_i32_u(T) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = av
	if al != 1 {
		goto f
	}
	if T&255 != 1 {
		goto f
	}
	if base.F64_gt(au, av) != 0 {
		goto g
	}
s:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	bb = *(*int32)(unsafe.Add(a, uint32(c+U)))
	V = c + bb
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[35]))))
	cl = *(*float64)(unsafe.Add(a, uint32(V)+uint32(_consts[36])))
	W = U
	t = cl
	s = bP
t:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = t
	X = c + W
	aw = *(*float64)(unsafe.Add(a, uint32(X)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = base.I64_extend_i32_u(Y) & 255
	if s != 1 {
		goto h
	}
	if Y&255 != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_add(aw, t)
u:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	bU = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	bW = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bZ
	Fn2480(m, b+2656, b+112, b+96, b+80, b+64)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	am = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = cm
	if uint32(base.I32_wrap_i64(am)) < 3 {
		goto v
	}
	Fn3745(m, e)
	a = m.M
v:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(Z)
	aa = c + Z
	an = int64(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = an
	cn = *(*float64)(unsafe.Add(a, uint32(aa)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = cn
	if an == 0 {
		goto w
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b3
	Fn1570(m, b+2656, b+48, 209720, b+32, 1518776, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b5
	bf = 0
	ab = Fn3696(m, bf, 6)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = ab + bg
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(ac))) = n + 1061
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(ab)
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bh == 0 {
		goto x
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b9
	p = b + 16
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if q < 6 {
		goto i
	}
	if q&2147483519 == 67 {
		goto i
	}
	co = *(*float64)(unsafe.Add(a, uint32(p)))
	if base.B2i32(q != 7)|base.B2i32(base.I32_trunc_sat_f64_u(co) != 0) != 0 {
		r = p
		goto y
	}
i:
	r = b
y:
	ca = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cb
z:
	m.G0 = b + 2672
	return
a:
	return
j:
	aD = Fn3718(m, v, 37)
	a = m.M
	e = aD
	goto k
c:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bq
	Fn1985(m, b+480, b+384, b+368)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto m
d:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = *(*int32)(unsafe.Add(a, uint32(c+aR)))
	I = c + aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[33]))))
	ch = *(*float64)(unsafe.Add(a, uint32(I)+uint32(_consts[34])))
	g = base.F64_convert_i32_u(base.B2i32(aT == 1) & base.F64_eq(ch, float64(0)))
	goto e
o:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bC
	aP = Fn3822(m, b+272, b+256)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != -1 {
		g = float64(0)
		goto e
	}
	goto d
g:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	W = ba
	t = float64(50)
	s = 1
	goto t
f:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bO
	a8 = Fn3822(m, b+176, b+160)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 1 {
		goto s
	}
	goto g
h:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bT
	Fn1985(m, b+448, b+144, b+128)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto u
w:
	Fn3716(m, 42, 85048)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cd
	goto z
}
func Fn1288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var C, b, D, E, F, G, H, I, g, h, d, J, K, L, N, O int32
	var P, Q, e, R, c, S, T, U, i, V, W, X, j, Y, Z, aa int32
	var k, ab, ac, ad, l, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, n, o, ao, ap, aq, ar, as, at int64
	var au, av, f, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, p, q, aK, aL, aM, aN, r, s, aO, aP, aQ, aR, aS, aT, t int64
	var aU, aV, u, v, aW, aX, w, x, aY, aZ, y, z, a0, a1, A, a2 int64
	var a3, a4, a5, a6, a7, a8, a9, B int64
	var ba, bb, bc float64
	C = m.G0
	b = C - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+672)) < 131073 {
		goto g
	}
	Fn1438(m, b+672)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
g:
	ag = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aj
	Fn2509(m, b+656, b+480, b+464)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = an
	Fn3828(m, b+640, b+448, 156944, 1649744)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = n
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ar
	Fn2475(m, b+608, b+432, b+416, b+400)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l2))) = at
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if I != 7 {
		goto h
	}
	ba = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ba) != 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	switch g {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 33:
		goto q
	case 67:
		goto i
	default:
	}
	if g == 195 {
		goto i
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4673071752606121984
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if e|128 != 195 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	bc = *(*float64)(unsafe.Add(a, uint32(b)+656))
	c = R + base.I32_trunc_sat_f64_u(bc)
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	switch S + -6 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	default:
	}
a:
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	Fn1285(m, b+608, l1, b+48, b+32, b+16, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
e:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 2720
	return
b:
	return
i:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4658498825491578880
	goto c
h:
	f = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if f == 0 {
		goto a
	}
	bb = *(*float64)(unsafe.Add(a, uint32(l5)))
	h = base.I32_trunc_sat_f64_u(bb)
	if f != 7 {
		goto v
	}
	if h == 0 {
		goto a
	}
v:
	d = base.I32_wrap_i64(f)
	switch d {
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
		goto j
	default:
	}
	if d == 195 {
		goto j
	}
z:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4673071752606121984
d:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = az
	J = Fn3808(m, b+368, 26696, 8)
	a = m.M
	if J != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aB
	K = Fn3808(m, b+352, 84144, 6)
	a = m.M
	if K != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aD
	L = Fn3808(m, b+336, 84128, 7)
	a = m.M
	if L != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aH
	Fn428(m, b+608, l1, b+320, b+304)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aJ
	if d < 6 {
		goto f
	}
	if h != 0 {
		goto D
	}
	if d == 7 {
		goto f
	}
D:
	if d|128 == 195 {
		goto f
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = p
	q = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = q
	aK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	Fn1776(m, b+624, b+288, b+272)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
E:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = r
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	aO = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aP
	Fn1721(m, b+512, b+256, b+240)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aT
	Q = Fn3826(m, b+224, b+208)
	a = m.M
	if Q != 0 {
		goto e
	}
	goto a
q:
	au = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = av
	Fn1907(m, b+656, b+192)
	a = m.M
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4680518744861048832
	goto c
p:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4673067354559610880
	goto c
k:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4647925921678884864
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4680517645349421056
	goto c
l:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4641803840935428096
	goto c
j:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4658498825491578880
	goto d
C:
	aw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ax
	Fn1907(m, b+656, b+384)
	a = m.M
	goto d
A:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4680518744861048832
	goto d
B:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4673067354559610880
	goto d
w:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4647925921678884864
	goto d
y:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4680517645349421056
	goto d
x:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4641803840935428096
	goto d
f:
	aM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aN
	goto E
s:
	if e != 195 {
		goto F
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = ac
G:
	if l != 98 {
		goto a
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = z
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a1
	A = 4680517645349421056
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	ae = Fn3809(m, b+176, b+160)
	a = m.M
	if ae != 0 {
		goto e
	}
	goto a
r:
	if e != 195 {
		goto H
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = Z
I:
	if k != 115 {
		goto a
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	aY = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aZ
	y = 4680518744861048832
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	ab = Fn3809(m, b+144, b+128)
	a = m.M
	if ab == 0 {
		goto a
	}
	goto e
t:
	if e != 195 {
		goto J
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = W
K:
	if j != 102 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	aW = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aX
	w = 4673067354559610880
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Y = Fn3809(m, b+112, b+96)
	a = m.M
	if Y == 0 {
		goto a
	}
	goto e
u:
	if e != 195 {
		goto L
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = T
M:
	if i != 117 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = t
	aU = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	u = 4647925921678884864
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	V = Fn3809(m, b+80, b+64)
	a = m.M
	if V == 0 {
		goto a
	}
	goto e
L:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = U
	goto M
J:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = X
	goto K
H:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = aa
	goto I
F:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = ad
	goto G
}
func Fn1292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var C, b, D, E, F, G, H, I, g, h, d, J, K, L, N, O int32
	var P, Q, R, e, S, c, T, U, V, i, W, X, Y, j, Z, aa int32
	var ab, k, ac, ad, ae, l, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, n, o, ap, aq, ar, as, at, au int64
	var av, aw, f, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, p int64
	var q, aJ, aK, aL, aM, aN, aO, r, s, aP, aQ, aR, aS, aT, aU, aV int64
	var aW, t, aX, aY, u, v, aZ, a0, w, x, a1, a2, y, z, a3, a4 int64
	var A, a5, a6, a7, a8, a9, ba, bb, bc, B int64
	var bd, be, bf float64
	C = m.G0
	b = C - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+672)) < 131073 {
		goto g
	}
	Fn1438(m, b+672)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
g:
	ah = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ak
	Fn2509(m, b+656, b+496, b+480)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ao
	Fn3828(m, b+640, b+464, 156944, 1650392)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = n
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = as
	Fn2475(m, b+608, b+448, b+432, b+416)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l2))) = au
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if I != 7 {
		goto h
	}
	bd = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bd) != 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	switch g {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 33:
		goto q
	case 67:
		goto i
	default:
	}
	if g == 195 {
		goto i
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4673071752606121984
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if e|128 != 195 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	bf = *(*float64)(unsafe.Add(a, uint32(b)+656))
	c = S + base.I32_trunc_sat_f64_u(bf)
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	switch T + -6 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	default:
	}
a:
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	Fn1285(m, b+608, l1, b+48, b+32, b+16, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
e:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 2720
	return
b:
	return
i:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4658498825491578880
	goto c
h:
	f = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if f == 0 {
		goto a
	}
	be = *(*float64)(unsafe.Add(a, uint32(l5)))
	h = base.I32_trunc_sat_f64_u(be)
	if f != 7 {
		goto v
	}
	if h == 0 {
		goto a
	}
v:
	d = base.I32_wrap_i64(f)
	switch d {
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
		goto j
	default:
	}
	if d == 195 {
		goto j
	}
z:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4673071752606121984
d:
	az = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aA
	J = Fn3808(m, b+384, 26696, 8)
	a = m.M
	if J != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aC
	K = Fn3808(m, b+368, 84144, 6)
	a = m.M
	if K != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aE
	L = Fn3808(m, b+352, 84128, 7)
	a = m.M
	if L != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aI
	Fn428(m, b+608, l1, b+336, b+320)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if d < 6 {
		goto f
	}
	if h != 0 {
		goto D
	}
	if d == 7 {
		goto f
	}
D:
	if d|128 == 195 {
		goto f
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = p
	q = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = q
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aJ
	Fn1776(m, b+608, b+304, b+288)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aM
E:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = r
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	aP = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aQ
	Fn1721(m, b+624, b+272, b+256)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aS
	Fn450(m, l4, l1, b+240)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aW
	R = Fn3826(m, b+224, b+208)
	a = m.M
	if R != 0 {
		goto e
	}
	goto a
q:
	av = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aw
	Fn1907(m, b+656, b+192)
	a = m.M
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4680518744861048832
	goto c
p:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4673067354559610880
	goto c
k:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4647925921678884864
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4680517645349421056
	goto c
l:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4641803840935428096
	goto c
j:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4658498825491578880
	goto d
C:
	ax = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ay
	Fn1907(m, b+656, b+400)
	a = m.M
	goto d
A:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4680518744861048832
	goto d
B:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4673067354559610880
	goto d
w:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4647925921678884864
	goto d
y:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4680517645349421056
	goto d
x:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4641803840935428096
	goto d
f:
	aN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aO
	goto E
s:
	if e != 195 {
		goto F
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = ad
G:
	if l != 98 {
		goto a
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = z
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a4
	A = 4680517645349421056
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	af = Fn3809(m, b+176, b+160)
	a = m.M
	if af != 0 {
		goto e
	}
	goto a
r:
	if e != 195 {
		goto H
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = aa
I:
	if k != 115 {
		goto a
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a2
	y = 4680518744861048832
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	ac = Fn3809(m, b+144, b+128)
	a = m.M
	if ac == 0 {
		goto a
	}
	goto e
t:
	if e != 195 {
		goto J
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = X
K:
	if j != 102 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	w = 4673067354559610880
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Z = Fn3809(m, b+112, b+96)
	a = m.M
	if Z == 0 {
		goto a
	}
	goto e
u:
	if e != 195 {
		goto L
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = U
M:
	if i != 117 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = t
	aX = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	u = 4647925921678884864
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	W = Fn3809(m, b+80, b+64)
	a = m.M
	if W == 0 {
		goto a
	}
	goto e
L:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = V
	goto M
J:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = Y
	goto K
H:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = ab
	goto I
F:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = ae
	goto G
}
func Fn1495(m *base.Module) {
	a := m.M
	var am, b, w, x, o, j, an, ao, ap, aq, k, ar, y, as, z, at int32
	var A, p, q, au, av, aw, ax, ay, B, C, r, l, az, aA, aB, aC int32
	var g, aD, D, n, E, aE, aF, s, d, F, t, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, G int32
	var H, i, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, I, a8, a9, ba, J, K, L, N, bb, bc, O, bd, P int64
	var h, Q, R, be, S, bf, bg, bh, T, U, V, W, X, Y, Z, bi int64
	var c, u, bj, bk, bl, bm, bn, bo, bp, bq, e, aa, ab, br, bs, ac int64
	var ad, ae, af, ag, ah, bt, bu, bv, bw, bx, by, v, ai, bz, bA, bB int64
	var bC, bD, f, aj, ak, bE, bF int64
	var bG, bH, al, bI, bJ, bK float64
	_, _, _, _, _, _ = aM, aN, aP, aQ, aV, aW
	am = m.G0
	b = am - 640
	m.G0 = b
	w = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[14]))))
	o = w * 12
	j = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	an = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[16])))
	if uint32(an) <= uint32(j) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15]))) = j + x
	ao = *(*int32)(unsafe.Add(a, _consts[17]))
	ap = 37
	*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(j)>>4)))) = uint8(ap)
	k = j
d:
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ar+k))) = 0
	y = 0
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	z = as + k + y
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+16)) = uint8(y)
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(at+k)+4)) = 1
	A = 2
	Fn1522(m, b+624, A)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a6
	Fn1522(m, b+592, A)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	bG = *(*float64)(unsafe.Add(a, uint32(b)+592))
	q = p + base.I32_trunc_sat_f64_u(bG)
	bH = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = bH
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	au = 1
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(au)
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(a7)
	av = Fn3796(m, 80744)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(av)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = I
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ba
	Fn2031(m, b+560, b+336, 1049752, b+320)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, _consts[37])) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, _consts[38])) = K
	L = 4680283999128518656
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = L
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = K
	Fn1788(m, b+560, b+304, b+288, -1057653075)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[39])) = bb
	ay = 0
	bc = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[40])) = bc
	B = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[14]))))
	r = B * 12
	l = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[15])))
	az = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[16])))
	if uint32(az) <= uint32(l) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[15]))) = l + C
	aA = *(*int32)(unsafe.Add(a, _consts[17]))
	aB = 72
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(l)>>4)))) = uint8(aB)
	g = l
f:
	aD = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	n = D + g
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 4
	E = g + 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	base.MemoryFill(m, D+E, int32(0), int32(32))
	aE = Fn1872(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(aE)
	O = 7
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = O
	bd = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bd
	s = 0
	Fn3793(m, g, s, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+g))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	al = base.F64_convert_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = al
	d = b + 560
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	t = F + g
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(aG) <= uint32(s) {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(s) < uint32(aH) {
		goto h
	}
g:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(d))) = P
b:
	R = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = R
	be = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = be
	if base.I32_wrap_i64(R) != 0 {
		goto i
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = al
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	bf = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bf
	Fn2168(m, b+560, b+256, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bh
i:
	T = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, _consts[41])) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, _consts[42])) = U
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = T
	aK = Fn1872(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = 0
	V = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, _consts[9])) = V
	aN = 8
	W = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, _consts[10])) = W
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(aK)
	X = 7
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = X
	Y = 4680286747907588096
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Y
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = W
	bi = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bi
	Fn1775(m, b+560, b+240, b+224, b+208)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = 8
	c = 1
	*(*int64)(unsafe.Add(a, _consts[43])) = c
	aQ = 0
	*(*int64)(unsafe.Add(a, _consts[44])) = 4607182418800017408
	*(*int64)(unsafe.Add(a, _consts[45])) = c
	*(*int64)(unsafe.Add(a, _consts[46])) = 4611686018427387904
	*(*int64)(unsafe.Add(a, _consts[47])) = c
	*(*int64)(unsafe.Add(a, _consts[48])) = 4613937818241073152
	*(*int64)(unsafe.Add(a, _consts[49])) = c
	*(*int64)(unsafe.Add(a, _consts[50])) = 4616189618054758400
	*(*int64)(unsafe.Add(a, _consts[51])) = c
	*(*int64)(unsafe.Add(a, _consts[52])) = 4617315517961601024
	*(*int64)(unsafe.Add(a, _consts[53])) = c
	*(*int64)(unsafe.Add(a, _consts[54])) = 4618441417868443648
	*(*int64)(unsafe.Add(a, _consts[55])) = c
	*(*int64)(unsafe.Add(a, _consts[56])) = 4620693217682128896
	*(*int64)(unsafe.Add(a, _consts[57])) = c
	*(*int64)(unsafe.Add(a, _consts[58])) = 4621256167635550208
	*(*int64)(unsafe.Add(a, _consts[59])) = c
	*(*int64)(unsafe.Add(a, _consts[60])) = 4621819117588971520
	*(*int64)(unsafe.Add(a, _consts[61])) = c
	*(*int64)(unsafe.Add(a, _consts[62])) = 4622382067542392832
	*(*int64)(unsafe.Add(a, _consts[63])) = c
	*(*int64)(unsafe.Add(a, _consts[64])) = 4625196817309499392
	*(*int64)(unsafe.Add(a, _consts[65])) = c
	*(*int64)(unsafe.Add(a, _consts[66])) = 4625759767262920704
	u = 6
	*(*int64)(unsafe.Add(a, _consts[67])) = u
	*(*int64)(unsafe.Add(a, _consts[68])) = 4680248814756429824
	*(*int64)(unsafe.Add(a, _consts[69])) = u
	*(*int64)(unsafe.Add(a, _consts[70])) = 4680247715244802048
	*(*int64)(unsafe.Add(a, _consts[71])) = u
	*(*int64)(unsafe.Add(a, _consts[72])) = 4680248265000615936
	Fn1437(m, b+560)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[73])) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[74])) = bk
	Fn1437(m, b+560)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[75])) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[76])) = bm
	Fn1437(m, b+560)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[77])) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[78])) = bo
	Fn1437(m, b+560)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = 8
	*(*int64)(unsafe.Add(a, _consts[79])) = 1
	aW = 0
	*(*int64)(unsafe.Add(a, _consts[80])) = 4611686018427387904
	bp = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[81])) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[82])) = bq
	bI = *(*float64)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[83])) = base.I32_trunc_sat_f64_u(bI)
	bJ = *(*float64)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[84])) = base.I32_trunc_sat_f64_u(bJ)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	aa = 4680287847419215872
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aa
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn2108(m, b+560, b+192, b+176, b+160)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[85])) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[86])) = bs
	ac = 4692299462196854784
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ac
	ad = 6
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ad
	ae = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	Fn1788(m, b+608, b+144, b+128, 132808088)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ag
	ah = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	bt = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bw
	Fn1542(m, b+560, b+112, b+96, b+80, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[87])) = 7
	*(*int64)(unsafe.Add(a, _consts[88])) = 0
	G = b + 560
	H = 3
	Fn1522(m, G, H)
	a = m.M
	bx = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = by
	bK = *(*float64)(unsafe.Add(a, uint32(b)+624))
	i = p + base.I32_trunc_sat_f64_u(bK)
	v = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = v
	a0 = 2
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(a0)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = v
	a1 = 514
	*(*uint16)(unsafe.Add(a, uint32(i)+17)) = uint16(a1)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(H)
	a2 = Fn3796(m, 80848)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(a2)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	bz = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bB
	Fn2031(m, G, b+64, 1049752, b+48)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, _consts[89])) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, _consts[90])) = bD
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	aj = 4680294994244796416
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aj
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	Fn2108(m, b+560, b+32, b+16, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[91])) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[92])) = bF
	m.G0 = b + 640
	return
c:
	aq = Fn3718(m, x, 37)
	a = m.M
	k = aq
	goto d
a:
	return
e:
	aC = Fn3718(m, C, 72)
	a = m.M
	g = aC
	goto f
h:
	aI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h = *(*int64)(unsafe.Add(a, uint32(F+aI+0)))
	if h == 0 {
		Q = 0
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = Q
		*(*int64)(unsafe.Add(a, uint32(d))) = Q
		goto b
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(d))) = h
		goto b
	}
	if h&4398046511104 != 0 {
		Fn3697(m, d, h)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto b
}
func Fn1516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, aI, aJ, aK, aL, aM, H, I, J, K, L, p, N, O, aN, aO int64
	var aP, aQ, P, Q, aR, aS, R, S, aT, aU, aV, aW, T, aX, U, V int64
	var W, aY, aZ, a0, a1, a2, a3, X, a4, a5, a6, h, a7, a8, i, Y int64
	var Z, a9, ba, bb, aa, j, ab, bc, bd, be, bf, bg, bh, bi, bj, ac int64
	var ad, bk, bl, bm, bn, ae, bo, bp, af, ag, bq, br, bs, bt, bu, bv int64
	var ah, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int64
	var bI, b, bJ, ai, aj, ak, u, q, bK, bL, bM, v, bN, bO, bP, al int32
	var bQ, w, am, an, bR, l, x, ao, bS, bT, bU, bV, ap, aq, y, r int32
	var bW, bX, bY, bZ, n, b0, ar, s, as, b1, z, b2, b3, at, d, au int32
	var b4, b5, A, B, C, av, k, f, aw, b6, b7, ax, b8, b9, ca, cb int32
	var ay, cc, cd, ce, c, az, D, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var E, aA, co, o, aB, aC, t, F, cp int32
	var aD, cq, g, cr, cs, ct, cu, cv, aE, aF, cw, aG, aH, cx, cy, G float64
	_, _, _ = b2, cd, ci
	e = 0
	bI = m.G0
	b = bI - 656
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	bJ = 1
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	aj = 41
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<(uint(bJ)%32))+uint32(_consts[14]))))
	u = ai * 12
	q = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[15])))
	bK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[16])))
	if uint32(bK) <= uint32(q) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[15]))) = q + ak
	bL = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*uint8)(unsafe.Add(a, uint32(bL+int32(uint32(q)>>4)))) = uint8(aj)
	v = q
s:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 41
	aD = base.F64_convert_i32_u(v)
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aD
	bN = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bN != 0 {
		goto m
	}
	cq = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(cq) != 0 {
		goto m
	}
	p = -2251799813685248
e:
	bR = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(l+v))) = p
	x = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if x&-129 == 67 {
		goto c
	}
	if x < 6 {
		goto c
	}
	cr = *(*float64)(unsafe.Add(a, uint32(l5)))
	ao = 0
	if base.B2i32(x != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cr) != ao) == ao {
		goto c
	}
	N = 4663767685211881472
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = N
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = O
	aN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = O
	Fn1889(m, b+640, b+400, b+384)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_eq(cs, float64(0)) != 0 {
		goto c
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aQ
	Fn1778(m, l0, b+368)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = P
	Q = 4663767685211881472
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Q
	aR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = P
	Fn1788(m, b+576, b+352, b+336, 1689480292)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = R
	S = 4663767685211881472
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = S
	aT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = R
	aV = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aW
	Fn1822(m, b+640, b+320, b+304, b+288, 10)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
c:
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<1)+uint32(_consts[14]))))
	y = ap * 12
	r = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[15])))
	bW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[16])))
	if uint32(bW) <= uint32(r) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[15]))) = r + aq
	bX = *(*int32)(unsafe.Add(a, _consts[17]))
	bY = 72
	*(*uint8)(unsafe.Add(a, uint32(bX+int32(uint32(r)>>4)))) = uint8(bY)
	n = r
u:
	b0 = 0
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	s = ar + n
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 4
	as = n + 16
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	base.MemoryFill(m, ar+as, int32(0), int32(32))
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(n)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = V
	W = T & 4294967295
	if W == V {
		A = bR
		goto v
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aZ
	Fn1518(m, b+576, b+272)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a1
	z = b + 256
	b2 = 0
	b3 = m.G0
	at = 48
	d = b3 - at
	m.G0 = d
	ct = *(*float64)(unsafe.Add(a, uint32(z)))
	a2 = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a3
	au = base.I32_trunc_sat_f64_u(ct)
	Fn3793(m, au, 4, d+16)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, _consts[96]))
	b5 = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_s(b4 - b5)
	X = 1
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = X
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = X
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = a4
	Fn3793(m, au, 5, d)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, _consts[94])) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, _consts[95])) = a6
	m.G0 = d + at
	cu = *(*float64)(unsafe.Add(a, uint32(b)+576))
	A = base.I32_trunc_sat_f64_u(cu)
v:
	B = l + A
	cv = *(*float64)(unsafe.Add(a, uint32(l0)))
	C = l + base.I32_trunc_sat_f64_u(cv)
	av = 0
	k = av
	f = av
n:
	if W != 72 {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if aw <= f {
		goto f
	}
	if uint32(aw) <= uint32(f) {
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(b6) <= uint32(f) {
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	h = *(*int64)(unsafe.Add(a, uint32(l+b7+f<<3)))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h
h:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bx
	o = f + 1
i:
	by = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	G = base.F64_convert_i32_s(k)
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = G
	aB = k + 1
	if -1 < k {
		t = k
		goto y
	}
	if base.F64_gt(G, float64(0)) != 0 {
		goto z
	}
	aC = 0
A:
	t = aC
y:
	if aB < k {
		goto B
	}
	F = aB
C:
	if 2147483646 < uint32(t) {
		goto o
	}
	if base.F64_ne(G, base.F64_convert_i32_u(t)) != 0 {
		goto o
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	Fn3793(m, n, t, b)
	a = m.M
	k = F
	f = o
	goto n
r:
	bM = Fn3718(m, ak, aj)
	a = m.M
	v = bM
	goto s
m:
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aI&4294967167 != 67 {
		goto D
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aK
E:
	g = *(*float64)(unsafe.Add(a, uint32(b)+512))
	H = *(*int64)(unsafe.Add(a, uint32(b)+520))
	I = H + -1
	if 3 < uint64(I) {
		goto j
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto F
	}
	J = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(J) {
		goto G
	}
	K = J
H:
	p = K
	goto e
D:
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aM
	Fn1517(m, b+512, b+416)
	a = m.M
	bO = m.ExcPending
	if bO == 0 {
		goto E
	}
a:
	return
j:
	p = H<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto e
F:
	if base.F64_ge(g, float64(0)) == 0 {
		goto I
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto j
	}
I:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto p
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto p
	}
	an = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
J:
	p = base.I64_extend_i32_u(an) | -2212217395085312
	goto e
G:
	K = 9221120237041090560
	goto H
p:
	bP = 0
	al = Fn3696(m, bP, 4)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	w = al + bQ
	L = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(w))) = base.F64_lt(g, float64(0))
	if uint64(L) < 4294967296 {
		goto K
	}
	am = 2
L:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = am
	an = al
	goto J
K:
	am = 1
	goto L
t:
	bZ = Fn3718(m, aq, 72)
	a = m.M
	n = bZ
	goto u
g:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ah
	goto h
f:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if bb != 0 {
		goto M
	}
	if A == 0 {
		goto N
	}
M:
	cd = 0
	ce = m.G0
	c = ce - 16
	m.G0 = c
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	cw = *(*float64)(unsafe.Add(a, _consts[95]))
	D = az + base.I32_trunc_sat_f64_u(cw)
	cf = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(cf) < 5 {
		goto O
	}
	cg = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if 4 < uint32(cg) {
		goto P
	}
O:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(c))) = aa
d:
	ci = 0
	bc = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, _consts[94])) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, _consts[95])) = bd
	m.G0 = c + 16
	be = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bf
	Fn1600(m, b+640, b+208)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
N:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bh
	Fn1778(m, b+640, b+192)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bj
	ac = 4676633070768488448
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ac
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ad
	bk = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	bm = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bn
	Fn1822(m, b+640, b+176, b+160, b+144, 10)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 41
	*(*float64)(unsafe.Add(a, uint32(l0))) = aD
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(ae+-1) {
		goto Q
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l1)))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) == 1 {
		goto q
	}
b:
	m.G0 = b + 656
	return
w:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a8
	Fn1692(m, b+528, b+240)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(b9) < 3 {
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(ca) <= 2 {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(B)+4))
	i = *(*int64)(unsafe.Add(a, uint32(l+cb)+16))
	if i == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(i) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i
l:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(Z+-1) {
		goto S
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+448))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) != 1 {
		o = f
		goto i
	}
	goto f
x:
	if h&4398046511104 != 0 {
		ax = b + 640
		*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
k:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Y
	goto l
R:
	if i&4398046511104 != 0 {
		ay = b + 448
		*(*int64)(unsafe.Add(a, uint32(ay)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ay))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto l
S:
	if Z == 0 {
		o = f
		goto i
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ba
	cc = Fn3702(m, b+224)
	a = m.M
	if cc == 0 {
		o = f
		goto i
	}
	goto f
P:
	ch = *(*int32)(unsafe.Add(a, uint32(D)+4))
	j = *(*int64)(unsafe.Add(a, uint32(az+ch)+32))
	if j == 0 {
		ab = 0
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = ab
		*(*int64)(unsafe.Add(a, uint32(c))) = ab
		goto d
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(c))) = j
		goto d
	}
	if j&4398046511104 != 0 {
		Fn3697(m, c, j)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto d
q:
	cx = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cx) == 73688 {
		goto b
	}
	af = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = af
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ag
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	Fn1788(m, b+640, b+112, b+96, 132808088)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if E&-129 == 67 {
		goto b
	}
	if E < 6 {
		goto b
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+640))
	aA = 0
	if base.B2i32(E != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cy) != aA) == aA {
		goto b
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	Fn1797(m, b+608, b+80, b+64)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto b
Q:
	if ae == 0 {
		goto b
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bp
	cm = Fn3702(m, b+128)
	a = m.M
	if cm == 0 {
		goto b
	}
	goto q
z:
	aC = -1
	goto A
B:
	F = 2147483647
	goto C
o:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bH
	Fn1775(m, b+640, b+48, b+32, b+16)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	k = F
	f = o
	goto n
}
func Fn1632(m *base.Module, l0 int32) {
	a := m.M
	var di, dj, P, dk, bc, dl, dm float64
	var bd, b, t, be, Q, bf, dn, bg, bh, bi, u, R, bj, bk, do, bl int32
	var bm, bn, bo, v, dp, e, n, dq, dr, ds, S, dt, w, T, f, du int32
	var dv, dw, dx, dy, U, dz, dA, dB, dC, bp, x, V, g, dD, dE, dF int32
	var dG, dH, h, o, dI, dJ, dK, W, dL, y, X, i, dM, dN, dO, dP int32
	var dQ, Y, dR, dS, dT, dU, p, bq, z, dV, br, bs, A, Z, j, dW int32
	var dX, dY, dZ, d0, d1, bt, aa, bu, bv, bw, ab, d2, ac, bx, ad, by int32
	var d3, ae, af, bz, bA, ag, q, bB, bC, ah, ai, aj, ak, al, bD, bE int32
	var d4, am, an, bF, bG, ao, ap, aq, ar, bH, bI, d5, as, bJ, B, bK int32
	var at, au, av, bL, bM, d6, bN, c, d, aw, C, d7, bO, ax, ay, az int32
	var aA, aB, bP, bQ, bR, bS, bT, bU, bV, d8, bW, bX, D, bY, d9, bZ int32
	var r, b0, b1, aC, b2, E, aD, F, b3, aE, aF, b4, aG, aH, aI, b5 int32
	var ea, aJ, aK, G, b6, aL, aM, b7, aN, aO, b8, eb, aP, b9, ca, cb int32
	var aQ, aR, aS, cc, cd, ec, ce, cf, k, aT, cg, H, ed, ch, ee, ci int32
	var cj, ck, cl, I, cm, J, ef, eg, cn, co, eh, ei, ej, cp, cq, cr int32
	var ek, cs, el, ct, cu, cv, aU, cw, aV, cx, em, cy, aW, aX, cz, s int32
	var cA, en, aY, aZ, cB, cC, eo, a0, cD, cE, K, cF, a1, cG, ep, a2 int32
	var a3, eq, er, es, l, cH, cI, cJ, cK, a4, a5, cL, cM, cN, cO, cP int32
	var cQ, et, cR, cS, L, cT, cU, cV, cW, cX, cY int32
	var eu, ev, cZ, a6, ew, ex, c0, c1, a7, c2, a8, c3, c4, N, c5, c6 int64
	var c7, ey, ez, eA, c8, a9, eB, eC, c9, da, ba, db, bb, dc, dd, O int64
	var de, df, dg, eD, dh int64
	_, _, _, _, _, _, _, _, _ = dr, dz, dC, dJ, dR, dU, d7, d8, et
	di = *(*float64)(unsafe.Add(a, _consts[98]))
	if base.F64_ne(di, float64(0)) != 0 {
		goto b
	}
	bd = 0
	*(*int32)(unsafe.Add(a, _consts[99])) = 7204
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	t = 7205
	be = bd
	Q = bd
j:
	bf = int32(*(*int8)(unsafe.Add(a, uint32(b+t+-1))))
	dn = 0
	*(*int32)(unsafe.Add(a, _consts[99])) = t
	bg = t + 1
	bh = int32(int64(bf&127<<(uint(Q)%32)) | int64(be))
	if bf < dn {
		t = bg
		be = bh
		Q = Q + 7
		goto j
	}
	bi = 0
	u = bg
	R = bi
	bj = bi
k:
	bk = int32(*(*int8)(unsafe.Add(a, uint32(b+u+-1))))
	do = 0
	*(*int32)(unsafe.Add(a, _consts[99])) = u
	bl = int32(int64(bk&127<<(uint(R)%32)) | int64(bj))
	if bk < do {
		u = u + 1
		R = R + 7
		bj = bl
		goto k
	}
	bm = bl << 2
	bn = bh<<9 + 1280
	bo = bm + bn
	v = bo + 8192
	if uint32(v) < 8193 {
		goto l
	}
	dp = m.G0
	e = dp - 32
	m.G0 = e
	n = v
e:
	dq = *(*int32)(unsafe.Add(a, _consts[100]))
	if dq != 0 {
		goto m
	}
	Fn3720(m)
	a = m.M
	goto e
b:
	dh = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dh
	*(*int64)(unsafe.Add(a, uint32(l0))) = dh
	return
a:
	*(*int64)(unsafe.Add(a, _consts[101])) = 195
	bq = 2147483647
	if uint32(p) < uint32(bq) {
		goto n
	}
	z = bq
o:
	*(*float64)(unsafe.Add(a, _consts[98])) = base.F64_convert_i32_u(z)
	if v == 0 {
		goto p
	}
	base.MemoryFill(m, b+z, int32(0), v)
p:
	dV = 0
	br = z + bn
	*(*int32)(unsafe.Add(a, _consts[102])) = br + bm
	*(*int32)(unsafe.Add(a, _consts[103])) = br
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(bs<<1)+uint32(_consts[14]))))
	Z = bs * 12
	j = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[15])))
	dW = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[16])))
	if uint32(dW) <= uint32(j) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[15]))) = j + A
	dX = *(*int32)(unsafe.Add(a, _consts[17]))
	dY = -2
	*(*uint8)(unsafe.Add(a, uint32(dX+int32(uint32(j)>>4)))) = uint8(dY)
	if A == 0 {
		bt = j
		goto f
	}
	dZ = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, d0+j, dZ, A)
	aa = j
r:
	bu = 2147483647
	if uint32(aa) < uint32(bu) {
		goto s
	}
	bv = bu
t:
	bw = b + bv
	ab = 0
	base.MemoryFill(m, bw, ab, int32(72))
	d2 = *(*int32)(unsafe.Add(a, _consts[99]))
	ac = d2
	bx = ab
	ad = ab
u:
	by = int32(*(*int8)(unsafe.Add(a, uint32(b+ac))))
	d3 = 0
	ae = ac + 1
	*(*int32)(unsafe.Add(a, _consts[99])) = ae
	af = int32(int64(by&127<<(uint(ad)%32)) | int64(bx))
	if by < d3 {
		ac = ae
		bx = af
		ad = ad + 7
		goto u
	}
	bz = 1
	if af < bz {
		ct = ae
		cu = bz
		goto v
	}
	bA = b + 2
	ag = af
	q = 1
	bB = 0
w:
	bC = 0
	ah = *(*int32)(unsafe.Add(a, _consts[99]))
	ai = ah
	aj = bA + ah
	ak = bC
	al = ah + 3
	bD = bC
x:
	bE = int32(*(*int8)(unsafe.Add(a, uint32(b+ai))))
	d4 = 0
	am = 1
	an = ai + am
	*(*int32)(unsafe.Add(a, _consts[99])) = an
	bF = int32(int64(bE&127<<(uint(ak)%32)) | int64(bD))
	if bE < d4 {
		ai = an
		aj = aj + am
		ak = ak + 7
		al = al + am
		bD = bF
		goto x
	}
	bG = 0
	ao = an
	ap = bG
	aq = aj
	ar = al
	bH = bG
y:
	bI = int32(*(*int8)(unsafe.Add(a, uint32(b+ao))))
	d5 = 0
	as = 1
	bJ = ao + as
	*(*int32)(unsafe.Add(a, _consts[99])) = bJ
	B = int32(int64(bI&127<<(uint(ap)%32)) | int64(bH))
	if bI < d5 {
		ao = bJ
		ap = ap + 7
		aq = aq + as
		ar = ar + as
		bH = B
		goto y
	}
	bK = 0
	at = bK
	au = aq
	av = ar
	bL = bK
z:
	bM = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	d6 = 0
	*(*int32)(unsafe.Add(a, _consts[99])) = av
	bN = 1
	c = int32(int64(bM&127<<(uint(at)%32)) | int64(bL))
	if bM < d6 {
		at = at + 7
		au = au + bN
		av = av + bN
		bL = c
		goto z
	}
	d = B >> 2
	aw = c + 1
	C = bF + bB
	d7 = base.B2i32(c < 0)
	if c < 0 {
		goto A
	}
	bO = 8
	ax = 2
	dj = *(*float64)(unsafe.Add(a, _consts[98]))
	ay = C << 1
	az = q
	aA = b + q<<(uint(ax)%32)
	aB = C
	bP = aw
	P = dj
B:
	bQ = base.I32_trunc_sat_f64_u(P)
	bR = 2147483647
	if uint32(bQ) < uint32(bR) {
		goto C
	}
	bS = bR
D:
	bT = b + bS
	bU = bT + aB>>8
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if bV != 0 {
		bY = bV
		bc = P
		goto E
	}
	d8 = 0
	bW = *(*int32)(unsafe.Add(a, _consts[104]))
	bX = bW + 1
	if bX < bW {
		goto F
	}
	D = bX
G:
	*(*int32)(unsafe.Add(a, _consts[104])) = D
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(D)
	dk = *(*float64)(unsafe.Add(a, _consts[98]))
	bY = D
	bc = dk
E:
	d9 = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(aA+d9))) = d<<10 | B<<(uint(bO)%32)&768 + 1024
	*(*uint16)(unsafe.Add(a, uint32(bT+bY<<9+ay&510+768))) = uint16(az)
	bZ = bP + -1
	if bZ != 0 {
		ay = ay + 2
		az = az + (d + ax)
		aA = aA + (d<<(uint(ax)%32) + bO)
		aB = aB + 1
		bP = bZ
		P = bc
		goto B
	}
A:
	if d < 0 {
		goto H
	}
	r = 0
I:
	b0 = bw + r<<2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if c < 0 {
		ch = b1
		goto J
	}
	aC = 0
	b2 = aC
	E = aC
	aD = b1
	F = aC
K:
	if F < 1 {
		goto L
	}
	k = b2
	aT = F + -1
g:
	if k&1 == 0 {
		goto M
	}
	cg = 1
	H = aD - (k+cg)>>(uint(cg)%32)
N:
	ed = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(b+ed+(r+q+E*(d+2))<<2)+4)) = H
	if E != c {
		b2 = k
		E = E + 1
		aD = H
		F = aT
		goto K
	}
	ch = H
J:
	*(*int32)(unsafe.Add(a, uint32(b0))) = ch
	if r != d {
		r = r + 1
		goto I
	}
H:
	if B&3 != 0 {
		goto h
	}
	if c < 0 {
		goto h
	}
	ee = 0
	dl = *(*float64)(unsafe.Add(a, _consts[98]))
	ci = base.I32_trunc_sat_f64_u(dl)
	cj = 2147483647
	if uint32(ci) < uint32(cj) {
		goto O
	}
	ck = cj
P:
	cl = b + ck
	I = ee
Q:
	cm = *(*int32)(unsafe.Add(a, _consts[103]))
	J = I + C
	if 196607 < J {
		cn = cm
		goto R
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(cl+J>>8))))
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(cl+768+ef<<9+J<<1&510))))
	cn = eg<<2 + cm
R:
	co = b + cn
	eh = *(*int32)(unsafe.Add(a, uint32(co)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(co)+4))
	ej = *(*int32)(unsafe.Add(a, _consts[102]))
	cp = eh*3 + ei*67
S:
	cq = cp & 2047
	cr = b + ej + cq<<2
	ek = *(*int32)(unsafe.Add(a, uint32(cr)))
	if ek != 0 {
		cp = cq + 1
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = J
	if I != c {
		I = I + 1
		goto Q
	}
h:
	cs = aw*(d+2) + q
	if 1 < ag {
		ag = ag + -1
		q = cs
		bB = aw + C
		goto w
	}
	el = *(*int32)(unsafe.Add(a, _consts[99]))
	ct = el
	cu = cs
v:
	cv = 0
	aU = ct
	cw = cv
	aV = cv
T:
	cx = int32(*(*int8)(unsafe.Add(a, uint32(b+aU))))
	em = 0
	cy = aU + 1
	*(*int32)(unsafe.Add(a, _consts[99])) = cy
	aW = int32(int64(cx&127<<(uint(aV)%32)) | int64(cw))
	if cx < em {
		aU = cy
		cw = aW
		aV = aV + 7
		goto T
	}
	if aW < 1 {
		goto b
	}
	aX = aW
	cz = 0
	s = cu
U:
	cA = 0
	en = *(*int32)(unsafe.Add(a, _consts[99]))
	aY = en
	aZ = cA
	cB = cA
V:
	cC = int32(*(*int8)(unsafe.Add(a, uint32(b+aY))))
	eo = 0
	a0 = aY + 1
	*(*int32)(unsafe.Add(a, _consts[99])) = a0
	cD = int32(int64(cC&127<<(uint(aZ)%32)) | int64(cB))
	if cC < eo {
		aY = a0
		aZ = aZ + 7
		cB = cD
		goto V
	}
	cE = 0
	K = a0
	cF = cE
	a1 = cE
W:
	cG = int32(*(*int8)(unsafe.Add(a, uint32(b+K))))
	ep = 0
	a2 = K + 1
	*(*int32)(unsafe.Add(a, _consts[99])) = a2
	a3 = int32(int64(cG&127<<(uint(a1)%32)) | int64(cF))
	if cG < ep {
		K = a2
		cF = a3
		a1 = a1 + 7
		goto W
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(b+a2))))
	er = 0
	cY = 2
	*(*int32)(unsafe.Add(a, _consts[99])) = K + cY
	es = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(b+es+s<<(uint(cY)%32)))) = eq | 512
	l = cD + cz
	if a3 < er {
		cV = l
		goto X
	}
	cH = a3 + l
	if l < cH {
		goto Y
	}
	cI = l
Z:
	cJ = 1
	cK = cI + cJ
	a4 = l << (uint(cJ) % 32)
	a5 = l
aa:
	dm = *(*float64)(unsafe.Add(a, _consts[98]))
	cL = base.I32_trunc_sat_f64_u(dm)
	cM = 2147483647
	if uint32(cL) < uint32(cM) {
		goto ab
	}
	cN = cM
ac:
	cO = b + cN
	cP = cO + a5>>8
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	if cQ != 0 {
		cT = cQ
		goto ad
	}
	et = 0
	cR = *(*int32)(unsafe.Add(a, _consts[104]))
	cS = cR + 1
	if cS < cR {
		goto ae
	}
	L = cS
af:
	*(*int32)(unsafe.Add(a, _consts[104])) = L
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(L)
	cT = L
ad:
	*(*uint16)(unsafe.Add(a, uint32(cO+cT<<9+a4&510+768))) = uint16(s)
	cU = a5 + 1
	if cK != cU {
		a4 = a4 + 2
		a5 = cU
		goto aa
	}
	cV = cK
X:
	cW = s + 1
	if cW < s {
		goto ag
	}
	cX = cW
ah:
	if 1 < aX {
		aX = aX + -1
		cz = cV
		s = cX
		goto U
	}
	goto b
l:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bo+8199)>>3))+uint32(_consts[105]))))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<1)+uint32(_consts[14]))))
	V = bp * 12
	g = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[15])))
	dD = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[16])))
	if uint32(dD) <= uint32(g) {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[15]))) = g + x
	dE = 0
	dF = *(*int32)(unsafe.Add(a, _consts[17]))
	dG = 254
	*(*uint8)(unsafe.Add(a, uint32(dF+int32(uint32(g)>>4)))) = uint8(dG)
	if x == dE {
		p = g
		goto a
	}
	base.MemoryFill(m, b+g, int32(0), x)
	p = g
	goto a
aj:
	p = U
	goto a
ak:
	dz = 0
	dA = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = dA
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	ey = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(ey) >> 20)
	dB = *(*int32)(unsafe.Add(a, _consts[108]))
	dC = Fn3690(m, dB, 33562026, e)
	a = m.M
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = e + 32
	goto aj
al:
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[15]))) = f + w
	dv = *(*int32)(unsafe.Add(a, _consts[17]))
	dw = -2
	*(*uint8)(unsafe.Add(a, uint32(dv+int32(uint32(f)>>4)))) = uint8(dw)
	if w == 0 {
		U = f
		goto c
	}
	dx = 0
	dy = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, dy+f, dx, w)
	U = f
	goto c
m:
	dr = 0
	eu = *(*int64)(unsafe.Add(a, _consts[109]))
	ev = *(*int64)(unsafe.Add(a, _consts[110]))
	cZ = eu + ev
	a6 = int64(*(*uint32)(unsafe.Add(a, _consts[111])))
	ew = *(*int64)(unsafe.Add(a, _consts[112]))
	if ew < 51 {
		a8 = a6
		goto am
	}
	ex = *(*int64)(unsafe.Add(a, _consts[113]))
	c0 = ex << 1
	c1 = 134217728
	if c0 < c1 {
		goto an
	}
	a7 = c1
ao:
	if a6 < a7 {
		goto ap
	}
	c2 = a6
aq:
	a8 = c2
am:
	c3 = 134217728
	c4 = int64(*(*uint32)(unsafe.Add(a, _consts[106])))
	if uint64(c4) < uint64(c3) {
		goto ar
	}
	N = 0
as:
	c5 = 1048576
	if uint64(c5) < uint64(N) {
		goto at
	}
	c6 = c5
au:
	if uint64(N) < uint64(a8) {
		goto av
	}
	c7 = a8
aw:
	if cZ < c7 {
		goto ax
	}
	*(*int64)(unsafe.Add(a, _consts[109])) = 0
	Fn3739(m, cZ)
	a = m.M
ax:
	if uint32(n) < 8193 {
		goto ay
	}
	ds = Fn3740(m, n, 0)
	a = m.M
	U = ds
	goto c
an:
	a7 = c0
	goto ao
ap:
	c2 = a7
	goto aq
ar:
	N = int64(uint64(c3-c4) >> 2)
	goto as
at:
	c6 = N
	goto au
av:
	c7 = c6
	goto aw
ay:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[105]))))
	dt = Fn3738(m, S)
	a = m.M
	if dt == 0 {
		goto ak
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[14]))))
	T = S * 12
	f = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[15])))
	du = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[16])))
	if uint32(du) <= uint32(f) {
		n = w
		goto e
	}
	goto al
ai:
	dH = m.G0
	h = dH - 32
	m.G0 = h
	o = x
i:
	dI = *(*int32)(unsafe.Add(a, _consts[100]))
	if dI != 0 {
		goto az
	}
	Fn3720(m)
	a = m.M
	goto i
aA:
	p = Y
	goto a
aB:
	dR = 0
	dS = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = dS
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	eD = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(eD) >> 20)
	dT = *(*int32)(unsafe.Add(a, _consts[108]))
	dU = Fn3690(m, dT, 33562026, h)
	a = m.M
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = h + 32
	goto aA
aC:
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[15]))) = i + y
	dN = *(*int32)(unsafe.Add(a, _consts[17]))
	dO = -2
	*(*uint8)(unsafe.Add(a, uint32(dN+int32(uint32(i)>>4)))) = uint8(dO)
	if y == 0 {
		Y = i
		goto d
	}
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, dQ+i, dP, y)
	Y = i
	goto d
az:
	dJ = 0
	ez = *(*int64)(unsafe.Add(a, _consts[109]))
	eA = *(*int64)(unsafe.Add(a, _consts[110]))
	c8 = ez + eA
	a9 = int64(*(*uint32)(unsafe.Add(a, _consts[111])))
	eB = *(*int64)(unsafe.Add(a, _consts[112]))
	if eB < 51 {
		bb = a9
		goto aD
	}
	eC = *(*int64)(unsafe.Add(a, _consts[113]))
	c9 = eC << 1
	da = 134217728
	if c9 < da {
		goto aE
	}
	ba = da
aF:
	if a9 < ba {
		goto aG
	}
	db = a9
aH:
	bb = db
aD:
	dc = 134217728
	dd = int64(*(*uint32)(unsafe.Add(a, _consts[106])))
	if uint64(dd) < uint64(dc) {
		goto aI
	}
	O = 0
aJ:
	de = 1048576
	if uint64(de) < uint64(O) {
		goto aK
	}
	df = de
aL:
	if uint64(O) < uint64(bb) {
		goto aM
	}
	dg = bb
aN:
	if c8 < dg {
		goto aO
	}
	*(*int64)(unsafe.Add(a, _consts[109])) = 0
	Fn3739(m, c8)
	a = m.M
aO:
	if uint32(o) < 8193 {
		goto aP
	}
	dK = Fn3740(m, o, 0)
	a = m.M
	Y = dK
	goto d
aE:
	ba = c9
	goto aF
aG:
	db = ba
	goto aH
aI:
	O = int64(uint64(dc-dd) >> 2)
	goto aJ
aK:
	df = O
	goto aL
aM:
	dg = df
	goto aN
aP:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[105]))))
	dL = Fn3738(m, W)
	a = m.M
	if dL == 0 {
		goto aB
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[14]))))
	X = W * 12
	i = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[15])))
	dM = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[16])))
	if uint32(dM) <= uint32(i) {
		o = y
		goto i
	}
	goto aC
n:
	z = p
	goto o
f:
	aa = bt
	goto r
q:
	d1 = Fn3718(m, A, dV)
	a = m.M
	bt = d1
	goto f
s:
	bv = aa
	goto t
C:
	bS = bQ
	goto D
F:
	D = 2147483647
	goto G
L:
	b3 = 0
	aE = *(*int32)(unsafe.Add(a, _consts[99]))
	aF = aE
	b4 = b3
	aG = b3
	aH = bA + aE
	aI = aE + 3
aQ:
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(b+aF))))
	ea = 0
	aJ = 1
	aK = aF + aJ
	*(*int32)(unsafe.Add(a, _consts[99])) = aK
	G = int32(int64(b5&127<<(uint(aG)%32)) | int64(b4))
	if b5 < ea {
		aF = aK
		b4 = G
		aG = aG + 7
		aH = aH + aJ
		aI = aI + aJ
		goto aQ
	}
	if G != 1 {
		goto aR
	}
	b6 = 0
	aL = aK
	aM = b6
	b7 = b6
	aN = aH
	aO = aI
aS:
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(b+aL))))
	eb = 0
	aP = 1
	b9 = aL + aP
	*(*int32)(unsafe.Add(a, _consts[99])) = b9
	ca = int32(int64(b8&127<<(uint(aM)%32)) | int64(b7))
	if b8 < eb {
		aL = b9
		aM = aM + 7
		b7 = ca
		aN = aN + aP
		aO = aO + aP
		goto aS
	}
	cb = 0
	aQ = cb
	aR = aN
	aS = aO
	cc = cb
aT:
	cd = int32(*(*int8)(unsafe.Add(a, uint32(aR))))
	ec = 0
	*(*int32)(unsafe.Add(a, _consts[99])) = aS
	ce = 1
	cf = int32(int64(cd&127<<(uint(aQ)%32)) | int64(cc))
	if cd < ec {
		aQ = aQ + 7
		aR = aR + ce
		aS = aS + ce
		cc = cf
		goto aT
	}
	k = ca
	aT = cf + 2
	goto g
aR:
	k = G - base.B2i32(0 < G)
	aT = F
	goto g
M:
	H = k>>1 + aD
	goto N
O:
	ck = ci
	goto P
Y:
	cI = cH
	goto Z
ab:
	cN = cL
	goto ac
ae:
	L = 2147483647
	goto af
ag:
	cX = 2147483647
	goto ah
}
func Fn1640(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, e, o, b, f, U, p, q, V, r, W, h, s, t, X, Y int32
	var u, v, Z, w, x, aa, ab, ac, y, ad, ae, i, af, ag, ah, j int32
	var ai, aj, z, ak, al, am, c, A, B, C, an, ao, ap, D, E, aq int32
	var F, G, ar, as, at, au int32
	var av, d, g float64
	var H, I, J, K, L, k, N, aw, ax, ay, l, O, P, Q, az, n int64
	var aA, aB, R, S int64
	T = m.G0
	e = T - 32
	m.G0 = e
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	av = *(*float64)(unsafe.Add(a, uint32(l1)))
	b = base.I32_trunc_sat_f64_u(av)
	f = o + b
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	if U != 0 {
		goto e
	}
	p = f + 8
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	I = H + -1
	if 3 < uint64(I) {
		goto b
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto j
	}
	J = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(J) {
		goto k
	}
	K = J
l:
	k = K
f:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = N
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = N
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(X)
	*(*int64)(unsafe.Add(a, uint32(f))) = k
	if b == 0 {
		goto a
	}
	Y = 0
	u = *(*int32)(unsafe.Add(a, _consts[100]))
	if u == Y {
		goto a
	}
	v = int32(uint32(b) >> 4)
	if uint32(b) < uint32(u) {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, _consts[114]))
	w = int32(uint32(b) >> 5)
	x = Z + w&134217472 + w&224
	aw = *(*int64)(unsafe.Add(a, uint32(x)))
	ax = *(*int64)(unsafe.Add(a, uint32(x)+16))
	if aw&(int64(1)<<(uint(base.I64_extend_i32_u(v))%64))&(ax^-1) == 0 {
		goto n
	}
m:
	aa = *(*int32)(unsafe.Add(a, _consts[115]))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(aa+int32(uint32(b)>>9)))) = uint8(ab)
n:
	ac = *(*int32)(unsafe.Add(a, _consts[17]))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(ac+v))))
	if y == 32 {
		goto a
	}
	if y == 246 {
		goto a
	}
	ad = 32
	ae = *(*int32)(unsafe.Add(a, _consts[116]))
	i = int32(uint32(b) >> 13)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+i))))
	switch af + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
a:
	if q == 0 {
		goto e
	}
	c = q
q:
	A = o + c
	B = *(*int32)(unsafe.Add(a, uint32(A)+24))
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = 0
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(e))) = ay
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l
	C = e + 16
	g = *(*float64)(unsafe.Add(a, uint32(e)))
	O = l + -1
	if 3 < uint64(O) {
		goto c
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto r
	}
	P = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(P) {
		goto s
	}
	Q = P
t:
	n = Q
g:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(ao+c)+16)) = n
	if c == an {
		goto d
	}
	ap = 0
	D = *(*int32)(unsafe.Add(a, _consts[100]))
	if D == ap {
		goto d
	}
	E = int32(uint32(c) >> 4)
	if uint32(c) < uint32(D) {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, _consts[114]))
	F = int32(uint32(c) >> 5)
	G = aq + F&134217472 + F&224
	aA = *(*int64)(unsafe.Add(a, uint32(G)))
	aB = *(*int64)(unsafe.Add(a, uint32(G)+16))
	if aA&(int64(1)<<(uint(base.I64_extend_i32_u(E))%64))&(aB^-1) == 0 {
		goto v
	}
u:
	ar = *(*int32)(unsafe.Add(a, _consts[115]))
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(c)>>9)))) = uint8(as)
v:
	at = *(*int32)(unsafe.Add(a, _consts[17]))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+E))))
	switch au + -246 {
	case 0, 2:
		goto d
	default:
	}
	Fn3741(m, c, 248)
	a = m.M
d:
	Fn3699(m, c)
	a = m.M
	R = 0
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(C))) = R
	if B != 0 {
		c = B
		goto q
	}
e:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	m.G0 = e + 32
	return
b:
	k = H<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto f
j:
	if base.F64_ge(d, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
w:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	t = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
x:
	k = base.I64_extend_i32_u(t) | -2212217395085312
	goto f
k:
	K = 9221120237041090560
	goto l
h:
	V = 0
	r = Fn3696(m, V, 4)
	a = m.M
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	h = r + W
	L = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(h))) = base.F64_lt(d, float64(0))
	if uint64(L) < 4294967296 {
		goto y
	}
	s = 2
z:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	t = r
	goto x
y:
	s = 1
	goto z
i:
	am = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(b)>>4)))) = uint8(ad)
	goto a
p:
	if b&8191 != 0 {
		goto a
	}
	goto i
o:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[117]))
	j = ah + i*12
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if ai&8 == ag {
		z = i
		goto A
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = aj
A:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	al = base.I32_rem_u_s(b-z<<13, ak)
	if al == 0 {
		goto i
	}
	goto a
c:
	n = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
r:
	if base.F64_ge(g, float64(0)) == 0 {
		goto B
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
B:
	az = Fn3819(m, g)
	a = m.M
	n = az
	goto g
s:
	Q = 9221120237041090560
	goto t
}
func Fn1887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bH, b, bI, bJ, bK, c, v, K, an, i, L, ao, ap, aq, ar, as int32
	var N, O, n, at, au, av, aw, P, w, o, ax, ay, az, Q, R, aA int32
	var aB, aC, aD, aE, S, x, aF, aG, bL, aH, y, T, bM, aI, U, aJ int32
	var aK, p, aL, aM, g, d, e, z, bN, V, q, aN, aO, aP, aQ, A int32
	var aR, bO, bP, aS, aT, r, W, bQ, aU, bR, aV, aW, bS, aX, B, bT int32
	var X, Y, C, aY, aZ, bU, D, Z, E, bV, a0, s, a1, a2, bW, a3 int32
	var a4, bX, a5, aa, bY, bZ, a6, ab, a7, a8, t, a9, b0, b1, ac, ad int32
	var ae, b2, ba, b3, j, b4, bb, b5, b6, b7, F, af, b8, b9, bc, bd int32
	var be, bf, bg, G, ca, ag, ah, cb, bh, bi, cc, H, bj, cd, bk, bl int32
	var ce, bm, bn, ai, cf, cg, I, J, bo, ch, ci, cj, ck, cl, cm, cn int32
	var co, k, bp, bq, cp, br, bs, bt, cq, bu, bv, cr, bw, bx, cs, ct int32
	var cu, by, cv, cw, aj, cx, cy, cz, ak, cA, cB, bz, cC, cD, cE int32
	var cF, cG, cH, cI, h, bA, bB, cJ, cK, cL, cM, bC, bD, cN, cO, bE int64
	var cP, cQ, cR, cS, cT, cU, cV, cW, al, cX, cY, bF int64
	var f, am, cZ, u, l, bG float64
	_ = cl
	bH = m.G0
	b = bH - 224
	m.G0 = b
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bI == 7 {
		goto p
	}
	cF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cG
	Fn1778(m, b+208, b+160)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto f
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l1))) = cI
p:
	bK = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = base.I32_wrap_i64(h)
	if v == 5 {
		g = bK
		goto g
	}
	K = base.I32_trunc_sat_f64_u(f)
	an = 2147483647
	if uint32(K) < uint32(an) {
		goto q
	}
	i = an
r:
	L = *(*int32)(unsafe.Add(a, uint32(c+K)))
	if v != 67 {
		goto s
	}
	ao = 1
	ap = L << (uint(ao) % 32)
	if ao <= ap {
		goto t
	}
	p = 374761393
e:
	aL = (int32(uint32(p)>>15) ^ p) * -2048144777
	aM = (int32(uint32(aL)>>13) ^ aL) * -1028477379
	g = int32(uint32(aM)>>16) ^ aM
g:
	am = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(am)
	if d == 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e = c + d
	z = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if z != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bA
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = am
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	V = bN * 20
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = V + q
	if v != 5 {
		goto v
	}
	if V < 1 {
		goto a
	}
	aO = base.I32_trunc_sat_f64_u(f)
	aP = 2147483647
	if uint32(aO) < uint32(aP) {
		goto w
	}
	aQ = aP
x:
	A = q
y:
	aR = c + A
	bO = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	if bO != aQ {
		goto z
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aR+18))))
	if bP&255 == 5 {
		j = A
		goto c
	}
z:
	aS = A + 20
	if aS < aN {
		A = aS
		goto y
	}
a:
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cU
	cf = Fn1543(m, b+16, b, g, 14)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto f
	}
	k = cf
h:
	bp = c + d
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bG = *(*float64)(unsafe.Add(a, uint32(l3)))
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(bp)+6)))
	if cp != 0 {
		goto A
	}
	br = c + bq + k*20
	*(*uint8)(unsafe.Add(a, uint32(br)+17)) = uint8(al)
	*(*float64)(unsafe.Add(a, uint32(br)+8)) = bG
B:
	if uint32(base.I32_wrap_i64(al)) < 3 {
		goto b
	}
	if d == 0 {
		goto b
	}
	cq = 0
	bu = *(*int32)(unsafe.Add(a, _consts[100]))
	if bu == cq {
		goto b
	}
	bv = int32(uint32(d) >> 4)
	if uint32(d) < uint32(bu) {
		goto C
	}
	cr = *(*int32)(unsafe.Add(a, _consts[114]))
	bw = int32(uint32(d) >> 5)
	bx = cr + bw&134217472 + bw&224
	cX = *(*int64)(unsafe.Add(a, uint32(bx)))
	cY = *(*int64)(unsafe.Add(a, uint32(bx)+16))
	if cX&(int64(1)<<(uint(base.I64_extend_i32_u(bv))%64))&(cY^-1) == 0 {
		goto D
	}
C:
	cs = *(*int32)(unsafe.Add(a, _consts[115]))
	ct = 1
	*(*uint8)(unsafe.Add(a, uint32(cs+int32(uint32(d)>>9)))) = uint8(ct)
D:
	cu = *(*int32)(unsafe.Add(a, _consts[17]))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(cu+bv))))
	if by == 7 {
		goto b
	}
	if by == 246 {
		goto b
	}
	cv = 7
	cw = *(*int32)(unsafe.Add(a, _consts[116]))
	aj = int32(uint32(d) >> 13)
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw+aj))))
	switch cx + -1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
b:
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF
	m.G0 = b + 224
	return
f:
	return
q:
	i = K
	goto r
s:
	S = L + i
	if L < 4 {
		y = i
		T = 374761393
		goto G
	}
	x = i
	aF = 374761393
H:
	aG = x + 4
	bL = *(*int32)(unsafe.Add(a, uint32(c+4+x)))
	aH = base.I32_rotl(bL*-1028477379+aF, int32(17)) * 668265263
	if x+8 <= S {
		x = aG
		aF = aH
		goto H
	}
	y = aG
	T = aH
G:
	if S == y {
		U = T
		goto I
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c+y)+4))
	aI = -1
	U = base.I32_rotl(bM&int32(int64(aI<<(uint((S-y)<<3)%32))^int64(aI))*-1028477379+T, int32(17)) * 668265263
I:
	aJ = (int32(uint32(U)>>15) ^ U) * -2048144777
	aK = (int32(uint32(aJ)>>13) ^ aJ) * -1028477379
	g = int32(uint32(aK)>>16) ^ aK
	goto g
t:
	aq = ap + i
	ar = 0
	as = ar
	N = ar
	O = 374761393
	n = i + 2
J:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+n+2))))
	au = int32(int64(at&255<<(uint(N)%32)) | int64(as))
	av = N + 8
	if av != 32 {
		P = au
		w = av
		o = O
		goto K
	}
	aw = 0
	P = aw
	w = aw
	o = base.I32_rotl(au*-1028477379+O, int32(17)) * 668265263
K:
	ax = int32(uint32(at) >> 8)
	if ax == 0 {
		Q = P
		R = w
		goto L
	}
	ay = int32(int64(ax<<(uint(w)%32)) | int64(P))
	az = w + 8
	if az == 32 {
		goto M
	}
	Q = ay
	R = az
L:
	if aq <= n {
		goto N
	}
	aC = Q
	aD = R
	aE = o
O:
	as = aC
	N = aD
	O = aE
	n = n + 2
	goto J
N:
	if R == 0 {
		p = o
		goto e
	}
	p = base.I32_rotl(Q*-1028477379+o, int32(17)) * 668265263
	goto e
M:
	aA = base.I32_rotl(ay*-1028477379+o, int32(17)) * 668265263
	aB = 0
	if n < aq {
		aC = aB
		aD = aB
		aE = aA
		goto O
	}
	p = aA
	goto e
d:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bA
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = am
	J = I + -1
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if bo == 0 {
		goto P
	}
	ch = *(*int32)(unsafe.Add(a, _consts[118]))
	ci = *(*int32)(unsafe.Add(a, uint32(c+ch+bo*24)+8))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(c+ci+J*12+16))))
	if cj == 14 {
		k = J
		goto h
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cW
	Fn1544(m, b+208, b+32)
	a = m.M
P:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ck&16 == 0 {
		goto Q
	}
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = cm + 1
Q:
	cn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	co = 14
	*(*uint8)(unsafe.Add(a, uint32(c+cn+J*20)+16)) = uint8(co)
	k = J
	goto h
R:
	I = af + 1
	goto d
i:
	if ai != 0 {
		I = ai
		goto d
	}
	goto a
j:
	if base.F64_lt(l, float64(0)) != 0 {
		goto S
	}
	bm = 2147483647
T:
	if base.F64_ne(l, l) != 0 {
		goto U
	}
	bn = bm
V:
	ai = bn
	goto i
u:
	if v != 5 {
		goto W
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if bb == 0 {
		goto a
	}
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[118]))
	b7 = *(*int32)(unsafe.Add(a, uint32(c+b6+z*24)+8))
	F = b7 + c + 17
	af = b5
X:
	b8 = *(*int32)(unsafe.Add(a, uint32(F+-5)))
	if b8 != base.I32_trunc_sat_f64_u(f) {
		goto Y
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if b9&255 == 5 {
		goto R
	}
Y:
	bc = af + 1
	if bb != bc {
		F = F + 12
		af = bc
		goto X
	}
	goto a
c:
	if j == 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = base.F64_add(base.F64_div(base.F64_convert_i32_s(j-b4), float64(20)), float64(1))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto j
	}
	ai = base.I32_trunc_sat_f64_s(l)
	goto i
v:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aT&8 != 0 {
		goto Z
	}
	if V < 1 {
		goto a
	}
	r = q
aa:
	W = c + r
	bQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if bQ != g {
		goto ab
	}
	aU = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if aU == base.I32_trunc_sat_f64_u(f) {
		j = r
		goto c
	}
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(W+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(aU)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bB
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cK
	bR = Fn3809(m, b+64, b+48)
	a = m.M
	if bR != 0 {
		j = r
		goto c
	}
ab:
	aV = r + 20
	if aV < aN {
		r = aV
		goto aa
	}
	goto a
w:
	aQ = aO
	goto x
Z:
	if aT&32 == 0 {
		goto ac
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cM
	aW = b + 208
	bS = 0
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	cZ = *(*float64)(unsafe.Add(a, uint32(b+112)))
	B = aX + base.I32_trunc_sat_f64_u(cZ)
	bT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	X = aX + bT
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+19)))
	C = Y & 31
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	aZ = int32(1) << (uint(Y) % 32)
	if aZ < 16 {
		D = bS
		goto k
	}
	if 15 < uint32(C) {
		goto ad
	}
	u = base.F64_convert_i32_u(int32(5) << (uint(C) % 32))
ae:
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto l
	}
	D = base.I32_trunc_sat_f64_s(u)
k:
	Z = int32(int64(X) + int64(int32(20)<<(uint(Y)%32)))
	if D == 0 {
		goto af
	}
	base.MemoryFill(m, Z, int32(0), D)
af:
	if aY < 1 {
		goto ag
	}
	E = 0
ah:
	bV = *(*int32)(unsafe.Add(a, uint32(X+E*20)))
	a0 = bV
ai:
	s = a0 & int32(int64(int32(2)<<(uint(C)%32))+int64(int32(-1)))
	if aZ < 32769 {
		goto aj
	}
	a1 = 2
	a2 = Z + int32(uint32(s)>>(uint(a1)%32))*20 + s<<(uint(a1)%32)&12
	bW = *(*int32)(unsafe.Add(a, uint32(a2)))
	if bW != 0 {
		goto m
	}
	a3 = E + 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	aa = a3
ak:
	if aa != aY {
		E = aa
		goto ah
	}
ag:
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(aW))) = bC
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = bC
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	bZ = bY & 223
	*(*uint8)(unsafe.Add(a, uint32(B)+4)) = uint8(bZ)
ac:
	a6 = c + q
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+19)))
	a7 = int32(int64(a6) + int64(int32(20)<<(uint(ab)%32)))
	a8 = g
al:
	t = a8 & int32(int64(int32(2)<<(uint(ab)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ab)%32) < 32769 {
		goto am
	}
	a9 = 2
	b0 = *(*int32)(unsafe.Add(a, uint32(a7+int32(uint32(t)>>(uint(a9)%32))*20+t<<(uint(a9)%32)&12)))
	ac = b0
an:
	if ac == 0 {
		goto a
	}
	ad = q + -20 + ac*20
	ae = c + ad
	b2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if b2 != g {
		goto ao
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if ba == base.I32_trunc_sat_f64_u(f) {
		j = ad
		goto c
	}
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(ba)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bD
	cN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cO
	b3 = Fn3809(m, b+96, b+80)
	a = m.M
	if b3 != 0 {
		j = ad
		goto c
	}
ao:
	a8 = t + 1
	goto al
l:
	bU = Fn3705(m, u)
	a = m.M
	D = bU
	goto k
ad:
	u = base.F64_convert_i32_s(int32(10) << (uint(C) % 32))
	goto ae
ap:
	a5 = E + 1
	*(*uint16)(unsafe.Add(a, uint32(a4))) = uint16(a5)
	aa = a5
	goto ak
m:
	a0 = s + 1
	goto ai
aj:
	a4 = Z + s>>3*20 + s<<1&14
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	if bX == 0 {
		goto ap
	}
	goto m
am:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(a7+t>>3*20+t<<1&14))))
	ac = b1
	goto an
W:
	if z == 1 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, _consts[118]))
	be = z * 24
	bf = bd + be
	bg = c + bf
	G = int32(*(*uint16)(unsafe.Add(a, uint32(bg)+6)))
	if 11 < uint32(G) {
		goto aq
	}
	if G == 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	ag = c + ca + 8
	ah = 0
ar:
	cb = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cb == g {
		goto as
	}
	bh = ah + 1
	if G != bh {
		ag = ag + 12
		ah = bh
		goto ar
	}
	goto a
n:
	cd = *(*int32)(unsafe.Add(a, uint32(c+bj+be)+8))
	bk = c + cd + H*12
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl == base.I32_trunc_sat_f64_u(f) {
		I = H
		goto d
	}
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(bk+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(bl)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bE
	cP = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cQ
	ce = Fn3809(m, b+144, b+128)
	a = m.M
	if ce == 0 {
		goto a
	}
	I = H
	goto d
as:
	H = ah + 1
	bj = bd
	goto n
aq:
	bi = Fn2061(m, bf, G, g)
	a = m.M
	if bi == 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, _consts[118]))
	H = bi
	bj = cc
	goto n
S:
	bm = -2147483648
	goto T
U:
	bn = 0
	goto V
A:
	bs = c + bq
	bt = k << 3
	*(*float64)(unsafe.Add(a, uint32(bs+bt+k&-8+8))) = bG
	*(*uint8)(unsafe.Add(a, uint32(bs+k+bt&-64))) = uint8(al)
	goto B
o:
	cE = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*uint8)(unsafe.Add(a, uint32(cE+int32(uint32(d)>>4)))) = uint8(cv)
	goto b
F:
	if d&8191 != 0 {
		goto b
	}
	goto o
E:
	cy = 0
	cz = *(*int32)(unsafe.Add(a, _consts[117]))
	ak = cz + aj*12
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+2)))
	if cA&8 == cy {
		bz = aj
		goto at
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	bz = cB
at:
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	cD = base.I32_rem_u_s(d-bz<<13, cC)
	if cD == 0 {
		goto o
	}
	goto b
	goto b
}
func Fn1909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, am, an, ao, ap, r, s, aq, ar, t, u, as, at, v, au, av int64
	var w, x, aw, ax, ay, az, y, z, aA, aB, A, aC, aD, B, C, aE int64
	var aF, D, E, aG, aH, F, G, aI, aJ, aK, aL, H, I, aM, aN, J int64
	var aO, aP, K, L, aQ, aR, N, O, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, b, bb, bc, bd, P, Q, R, be, o, bf, bg, S, T, U, bh int32
	var p, bi, V, W, X, bj, Y, Z, aa, bk, bl, ab, ac, ad, bm, q int32
	var bn, bo, ae, bp, af, l, bq, br int32
	var d, bs, e, ag, ah, f, ai, aj, g, h, i, ak, al, n, bt, j float64
	var bu, c float64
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
	Fn1703(m, b+688, b+496, b+480)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	d = float64(0)
	bs = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_eq(bs, d) != 0 {
		c = d
		goto b
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = r
	s = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = s
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = r
	Fn1788(m, b+720, b+464, b+448, 378559351)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = t
	u = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = u
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = u
	Fn1889(m, b+688, b+432, b+416)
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
	w = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = x
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	Fn1788(m, b+688, b+384, b+368, -2091850227)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = az
	y = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = z
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	Fn1889(m, b+688, b+352, b+336)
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
	B = 4659079367631044608
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = C
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	Fn1889(m, b+688, b+304, b+288)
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
	D = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = E
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	Fn1889(m, b+592, b+272, b+256)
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
	F = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = G
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	Fn1788(m, b+688, b+240, b+224, 1217607948)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aL
	H = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = I
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	Fn1889(m, b+688, b+208, b+192)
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
	K = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = L
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	Fn1889(m, b+688, b+160, b+144)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	n = float64(1)
	bt = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_eq(bt, float64(0)) != 0 {
		c = n
		goto b
	}
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = N
	O = 4659149736375222272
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
	Fn1788(m, b+704, b+128, b+112, 344506837)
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
	Fn3716(m, 42, 55904)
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
	be = Fn3702(m, b+400)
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
	bh = Fn3702(m, b+320)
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
	bm = Fn3702(m, b+176)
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
	Fn1775(m, b+688, b+32, b+16, b)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	c = n
	goto b
x:
	bu = *(*float64)(unsafe.Add(a, uint32(b)+720))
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
	Fn3793(m, base.I32_trunc_sat_f64_u(bu), l, b+48)
	a = m.M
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
	Fn1775(m, b+688, b+96, b+80, b+64)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	c = n
	goto b
}
func Fn1987(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1889(m, b+672, b+464, b+448)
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
	Fn1788(m, b+656, b+432, b+416, 344506837)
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
	bb = Fn1988(m, b+368)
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
	Fn1889(m, b+672, b+352, b+336)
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
	Fn1788(m, b+672, b+320, b+304, 378559351)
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
	Fn3716(m, 42, 3936)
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
	Fn3716(m, 42, 3936)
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
	bA = Fn1988(m, b)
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
	Fn3716(m, 42, 3936)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn3716(m, 42, 3936)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn3716(m, 42, 3936)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn3716(m, 45, 3248)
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
	Fn1525(m, b+672, b+400)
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
	Fn1525(m, b+672, b+384)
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
	Fn1889(m, b+672, b+272, b+256)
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
	Fn1788(m, b+672, b+240, b+224, -2091850227)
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
	bf = Fn3702(m, b+288)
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
	Fn1889(m, b+672, b+192, b+176)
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
	Fn1889(m, b+528, b+160, b+144)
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
	Fn1889(m, b+672, b+128, b+112)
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
	bi = Fn3702(m, b+208)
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
	Fn1788(m, b+672, b+96, b+80, 1217607948)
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
	bn = Fn3702(m, b+64)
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
	Fn1806(m, b+672, b+48, b+32)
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
	bs = Fn1988(m, b+16)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = o & 7
	*(*uint8)(unsafe.Add(a, uint32(i+bs)+16)) = uint8(bu)
N:
	Fn3716(m, 42, 3976)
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
func Fn2181(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, fn, c, d, al, b, am, bR, an, ao, bS, ap, bT, bU, bV, bW int32
	var N, bX, aq, ar, bY, O, bZ, as, fo, fp, fq, b0, at, fr, b1, f int32
	var fs, b2, P, au, p, ft, fu, fv, fw, fx, fy, fz, y, b3, av, fA int32
	var fB, b4, b5, fC, fD, fE, b6, b7, b8, b9, fF, fG, ca, fH, cb, aw int32
	var cc, cd, ce, g, Q, e, ax, cf, ay, h, cg, az, ch, ci, cj, aA int32
	var aB, ck, cl, aC, aD, cm, cn, co, cp, aE, aF, cq, R, cr, q, cs int32
	var ct, cu, cv, cw, cx, aG, cy, aH, aI, cz, aJ, cA, cB, cC, aK, aL int32
	var cD, aM, cE, aN, cF, cG, aO, cH, cI, cJ, fI, fJ, fK, cK, aP, fL int32
	var cL, i, fM, cM, S, aQ, r, fN, fO, fP, fQ, fR, fS, fT, z, cN int32
	var aR, fU, fV, cO, cP, fW, fX, fY, cQ, cR, cS, cT, cU, cV, fZ, f0 int32
	var aS, T, cW, f1, aT, U, aU, cX, cY, cZ, f2, f3, c0, aV, f4, c1 int32
	var j, f5, c2, V, aW, s, f6, f7, f8, f9, ga, gb, gc, A, c3, aX int32
	var gd, ge, c4, c5, gf, gg, gh, c6, c7, c8, c9, da, gi, gj, db, dc int32
	var aY, aZ, dd, de, df, gk, gl, dg, a0, gm, dh, k, gn, di, W, a1 int32
	var t, gp, gq, gr, gs, gt, gu, gv, B, dj, a2, gw, gx, dk, dl, gy int32
	var gz, gA, dm, dn, do, dp, gB, gC, dq, a3, l, dr, ds, a4, a5, dt int32
	var du, dv, dw, dx, dy, dz, a6, X, Y, gD, a7, gE, gF, dA, a8, gG int32
	var dB, n, gH, dC, Z, a9, u, gI, gJ, gK, gL, gM, gN, gO, C, dD int32
	var ba, gP, gQ, dE, dF, gR, gS, gT, dG, dH, dI, dJ, gU, gV, dK, aa int32
	var dL, dM, ab, dN, dO, dP, dQ, gW, bb, dR, dS, bc, bd, be, dT, bf int32
	var bg, bh, dU, dV, bi, dW, dX, dY, bj, dZ, bk, bl, d0, bm, d1, d2 int32
	var d3, bn, bo, d4, d5, d6, bp, d7, bq, d8, d9, ea, eb, ec, br, bs int32
	var ed, ee, bt, bu, ef, eg, bv, eh, bw, bx, ei, by, ej, ek, bz, el int32
	var em, bA, gX, en, gY, gZ, eo, bB, g0, ep, o, g1, eq, ac, bC, v int32
	var g2, g3, g4, g5, g6, g7, g8, D, er, bD, g9, ha, es, et, hb, hc int32
	var hd, eu, ev, ew, ex, he, hf, ey, ad, ez, bE, eA, bF, eB, hg, bG int32
	var bH, eC, w, bI, eD, hh, eE, E, eF, eG, eH, eI, eJ, eK, eL, hi int32
	var eM, eN, bJ, eO, eP, eQ, eR, eS, bK, hj, ae, af, eT, ag, x, eU int32
	var bL, bM, eV, eW, eX, hk, eY, eZ, e0, e1, e2, e3, e4, e5, ah, e6 int32
	var bN, e7 int32
	var F, e8, hl, hm, G, e9, hn, ho, bO, H, fa, fb, bP, I, fc, fd float64
	var ai, bQ, J, fe, ff, aj, ak, K, fg, hp, hq, hr float64
	var fh, fi, fj, fk, fl, fm int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fp, fC, fD, fF, fJ, fW, fX, fZ, f2, gf, gg, gi, gk, gy, gz, gB
	_, _, _, _, _, _, _, _, _, _, _ = gE, gR, gS, gU, gW, gY, hb, hc, he, hg, hj
	L = 0
	fn = m.G0
	c = fn - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, _consts[120])) = L
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	al = d + 67764
	b = *(*int32)(unsafe.Add(a, _consts[121]))
	am = L
	bR = L
	an = L
y:
	ao = am + 1
	bS = int32(*(*int8)(unsafe.Add(a, uint32(al+am))))
	ap = int32(int64(bS&127<<(uint(an)%32)) | int64(bR))
	if bS < 0 {
		am = ao
		bR = ap
		an = an + 7
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = ao
	if ap < 1 {
		g = b
		goto z
	}
	bT = 0
	bU = ao
	bV = b
	bW = bT
	N = bT
A:
	bX = 0
	aq = bU
	ar = bX
	bY = bX
B:
	O = aq + 1
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(al+aq))))
	as = int32(int64(bZ&127<<(uint(ar)%32)) | int64(bY))
	if bZ < 0 {
		aq = O
		ar = ar + 7
		bY = as
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = O
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(al+O))))
	if l0 != fo {
		cb = O
		aw = bV
		goto C
	}
	fp = 0
	fq = *(*int32)(unsafe.Add(a, _consts[121]))
	b0 = (fq + 1) << 3
	at = *(*int32)(unsafe.Add(a, _consts[122]))
	if b0 <= at {
		goto D
	}
	if at != 0 {
		goto E
	}
	F = float64(4096)
F:
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto i
	}
	b1 = base.I32_trunc_sat_f64_s(F)
G:
	f = b1
H:
	if f < b0 {
		f = f << 1
		goto H
	}
	if uint32(f) < 8193 {
		goto I
	}
	fs = Fn3718(m, f, 0)
	a = m.M
	y = fs
a:
	b3 = 2147483647
	if uint32(y) < uint32(b3) {
		goto J
	}
	av = b3
K:
	e8 = *(*float64)(unsafe.Add(a, _consts[123]))
	if base.F64_eq(e8, float64(0)) != 0 {
		goto j
	}
	fA = 0
	fB = *(*int32)(unsafe.Add(a, _consts[121]))
	b4 = fB << 3
	if b4 == fA {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, b5+av, b5+base.I32_trunc_sat_f64_u(e8), b4)
j:
	*(*int64)(unsafe.Add(a, _consts[124])) = 195
	fC = 0
	*(*float64)(unsafe.Add(a, _consts[123])) = base.F64_convert_i32_u(av)
	*(*int32)(unsafe.Add(a, _consts[122])) = f
D:
	fh = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fh
	*(*int64)(unsafe.Add(a, uint32(c))) = fh
	fD = 0
	fE = *(*int32)(unsafe.Add(a, _consts[121]))
	hl = *(*float64)(unsafe.Add(a, _consts[123]))
	b6 = fE<<3 + base.I32_trunc_sat_f64_u(hl)
	b7 = 2147483647
	if uint32(b6) < uint32(b7) {
		goto L
	}
	b8 = b7
M:
	b9 = d + b8
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = N + as + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = N
	fF = 0
	fG = *(*int32)(unsafe.Add(a, _consts[121]))
	ca = fG + 1
	*(*int32)(unsafe.Add(a, _consts[121])) = ca
	fH = *(*int32)(unsafe.Add(a, _consts[120]))
	cb = fH
	aw = ca
C:
	cc = 1
	cd = cb + cc
	*(*int32)(unsafe.Add(a, _consts[120])) = cd
	ce = bW + cc
	if ce != ap {
		bU = cd
		bV = aw
		bW = ce
		N = as + N
		goto A
	}
	g = aw
z:
	hm = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ne(hm, float64(0)) != 0 {
		goto N
	}
	e7 = g - b
O:
	m.G0 = c + 16
	return e7
i:
	fr = Fn3705(m, F)
	a = m.M
	b1 = fr
	goto G
E:
	F = base.F64_convert_i32_s(at)
	goto F
I:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[105]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(b2<<1)+uint32(_consts[14]))))
	au = b2 * 12
	p = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[15])))
	ft = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[16])))
	if uint32(ft) <= uint32(p) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[15]))) = p + P
	fu = 0
	fv = *(*int32)(unsafe.Add(a, _consts[17]))
	fw = 254
	*(*uint8)(unsafe.Add(a, uint32(fv+int32(uint32(p)>>4)))) = uint8(fw)
	if P == fu {
		y = p
		goto a
	}
	fx = 0
	fy = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, fy+p, fx, P)
	y = p
	goto a
P:
	fz = Fn3718(m, P, 0)
	a = m.M
	y = fz
	goto a
J:
	av = y
	goto K
L:
	b8 = b6
	goto M
N:
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[120])) = Q
	e = d + 71300
	ax = Q
	cf = Q
	ay = Q
Q:
	h = ay + 1
	cg = int32(*(*int8)(unsafe.Add(a, uint32(e+ay))))
	az = int32(int64(cg&127<<(uint(ax)%32)) | int64(cf))
	if cg < 0 {
		ax = ax + 7
		cf = az
		ay = h
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = h
	if az < 1 {
		co = h
		goto R
	}
	ch = h
	ci = 0
S:
	cj = 0
	aA = cj
	aB = ch
	ck = cj
T:
	cl = int32(*(*int8)(unsafe.Add(a, uint32(e+aB))))
	aC = int32(int64(cl&127<<(uint(aA)%32)) | int64(ck))
	aD = aB + 1
	if cl < 0 {
		aA = aA + 7
		aB = aD
		ck = aC
		goto T
	}
	cm = aC + aD
	*(*int32)(unsafe.Add(a, _consts[120])) = cm
	cn = ci + 1
	if cn != az {
		ch = cm
		ci = cn
		goto S
	}
	co = aC + aD
R:
	cp = 0
	aE = cp
	aF = co
	cq = cp
U:
	R = aF + 1
	cr = int32(*(*int8)(unsafe.Add(a, uint32(e+aF))))
	q = int32(int64(cr&127<<(uint(aE)%32)) | int64(cq))
	if cr < 0 {
		aE = aE + 7
		aF = R
		cq = q
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = R
	cs = g - b
	if 1 <= q {
		goto V
	}
	de = 0
	df = g
W:
	gk = 0
	gl = *(*int32)(unsafe.Add(a, _consts[121]))
	dg = (gl + 1) << 3
	a0 = *(*int32)(unsafe.Add(a, _consts[122]))
	if dg <= a0 {
		goto X
	}
	if a0 != 0 {
		goto Y
	}
	I = float64(4096)
Z:
	if base.F64_gt(I, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(I, float64(2.147483648e+09)) == 0 {
		goto k
	}
	dh = base.I32_trunc_sat_f64_s(I)
aa:
	k = dh
ab:
	if k < dg {
		k = k << 1
		goto ab
	}
	if uint32(k) < 8193 {
		goto ac
	}
	gn = Fn3718(m, k, 0)
	a = m.M
	B = gn
b:
	dj = 2147483647
	if uint32(B) < uint32(dj) {
		goto ad
	}
	a2 = dj
ae:
	fc = *(*float64)(unsafe.Add(a, _consts[123]))
	if base.F64_eq(fc, float64(0)) != 0 {
		goto l
	}
	gw = 0
	gx = *(*int32)(unsafe.Add(a, _consts[121]))
	dk = gx << 3
	if dk == gw {
		goto l
	}
	dl = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, dl+a2, dl+base.I32_trunc_sat_f64_u(fc), dk)
l:
	*(*int64)(unsafe.Add(a, _consts[124])) = 195
	gy = 0
	*(*float64)(unsafe.Add(a, _consts[123])) = base.F64_convert_i32_u(a2)
	*(*int32)(unsafe.Add(a, _consts[122])) = k
X:
	fk = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fk
	*(*int64)(unsafe.Add(a, uint32(c))) = fk
	gz = 0
	gA = *(*int32)(unsafe.Add(a, _consts[121]))
	fd = *(*float64)(unsafe.Add(a, _consts[123]))
	dm = gA<<3 + base.I32_trunc_sat_f64_u(fd)
	dn = 2147483647
	if uint32(dm) < uint32(dn) {
		goto af
	}
	do = dn
ag:
	dp = d + do
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(dp))) = de
	gB = 0
	gC = *(*int32)(unsafe.Add(a, _consts[121]))
	dq = gC + 1
	*(*int32)(unsafe.Add(a, _consts[121])) = dq
	a3 = df
	l = dq
	ai = fd
ah:
	if 1 <= cs {
		goto ai
	}
	ab = l
	ak = ai
c:
	dN = ab - l
	dO = dN << 3
	if dO == 0 {
		goto aj
	}
	dP = d + base.I32_trunc_sat_f64_u(ak)
	dQ = 3
	base.MemoryCopy(m, dP+b<<(uint(dQ)%32), dP+l<<(uint(dQ)%32), dO)
aj:
	gW = 0
	*(*int32)(unsafe.Add(a, _consts[120])) = R
	bb = dN + b
	*(*int32)(unsafe.Add(a, _consts[121])) = bb
	if q < 1 {
		eA = bb
		goto m
	}
	dR = 0
	dS = dR
	bc = R
	bd = dR
	be = bb
ak:
	dT = 0
	bf = d + 71302 + bc
	bg = dT
	bh = bc
	dU = dT
al:
	dV = 1
	bi = bh + dV
	dW = int32(*(*int8)(unsafe.Add(a, uint32(e+bh))))
	dX = int32(int64(dW&127<<(uint(bg)%32)) | int64(dU))
	if dW < 0 {
		bf = bf + dV
		bg = bg + 7
		bh = bi
		dU = dX
		goto al
	}
	dY = 0
	*(*int32)(unsafe.Add(a, _consts[120])) = bi
	bj = dY
	dZ = dY
	bk = bf
	bl = bi
am:
	d0 = 1
	bm = bl + d0
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(e+bl))))
	d2 = int32(int64(d1&127<<(uint(bj)%32)) | int64(dZ))
	if d1 < 0 {
		bj = bj + 7
		dZ = d2
		bk = bk + d0
		bl = bm
		goto am
	}
	d3 = 0
	*(*int32)(unsafe.Add(a, _consts[120])) = bm
	bn = d3
	bo = bk
	d4 = d3
	d5 = bm
an:
	d6 = 1
	bp = d5 + d6
	d7 = int32(*(*int8)(unsafe.Add(a, uint32(bo))))
	bq = int32(int64(d7&127<<(uint(bn)%32)) | int64(d4))
	if d7 < 0 {
		bn = bn + 7
		bo = bo + d6
		d4 = bq
		d5 = bp
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = h
	d8 = dX + dS
	d9 = d2 + d8
	if bq < 1 {
		bv = h
		goto ao
	}
	ea = 0
	eb = h
ap:
	ec = 0
	br = ec
	bs = eb
	ed = ec
aq:
	ee = int32(*(*int8)(unsafe.Add(a, uint32(e+bs))))
	bt = int32(int64(ee&127<<(uint(br)%32)) | int64(ed))
	bu = bs + 1
	if ee < 0 {
		br = br + 7
		bs = bu
		ed = bt
		goto aq
	}
	ef = bt + bu
	*(*int32)(unsafe.Add(a, _consts[120])) = ef
	eg = ea + 1
	if eg != bq {
		ea = eg
		eb = ef
		goto ap
	}
	bv = bt + bu
ao:
	eh = 0
	bw = eh
	bx = bv
	ei = eh
	by = d + 71301 + bv
ar:
	ej = 1
	ek = int32(*(*int8)(unsafe.Add(a, uint32(e+bx))))
	bz = int32(int64(ek&127<<(uint(bw)%32)) | int64(ei))
	el = bx + ej
	if ek < 0 {
		bw = bw + 7
		bx = el
		ei = bz
		by = by + ej
		goto ar
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = el
	if bz < 1 {
		ad = be
		goto d
	}
	em = bz
	bA = by
as:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if l0 == gX {
		goto at
	}
	en = em + -1
	if en == 0 {
		ad = be
		goto d
	}
	em = en
	bA = bA + 1
	goto as
V:
	ct = 0
	cu = ct
	cv = ct
au:
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[120]))
	aG = cw
	cy = cw
	aH = cx
	aI = d + 71302 + cx
av:
	cz = 1
	aJ = aH + cz
	cA = int32(*(*int8)(unsafe.Add(a, uint32(e+aH))))
	cB = int32(int64(cA&127<<(uint(aG)%32)) | int64(cy))
	if cA < 0 {
		aG = aG + 7
		cy = cB
		aH = aJ
		aI = aI + cz
		goto av
	}
	cC = 0
	*(*int32)(unsafe.Add(a, _consts[120])) = aJ
	aK = aJ
	aL = cC
	cD = cC
	aM = aI
aw:
	cE = 1
	aN = aK + cE
	cF = int32(*(*int8)(unsafe.Add(a, uint32(e+aK))))
	cG = int32(int64(cF&127<<(uint(aL)%32)) | int64(cD))
	if cF < 0 {
		aK = aN
		aL = aL + 7
		cD = cG
		aM = aM + cE
		goto aw
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = aN
	aO = aM
	cH = aN
ax:
	cI = 1
	cJ = cH + cI
	fI = int32(*(*int8)(unsafe.Add(a, uint32(aO))))
	if fI < 0 {
		aO = aO + cI
		cH = cJ
		goto ax
	}
	fJ = 0
	*(*int32)(unsafe.Add(a, _consts[120])) = cJ
	fK = *(*int32)(unsafe.Add(a, _consts[121]))
	cK = (fK + 1) << 3
	aP = *(*int32)(unsafe.Add(a, _consts[122]))
	if cK <= aP {
		goto ay
	}
	if aP != 0 {
		goto az
	}
	G = float64(4096)
aA:
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto n
	}
	cL = base.I32_trunc_sat_f64_s(G)
aB:
	i = cL
aC:
	if i < cK {
		i = i << 1
		goto aC
	}
	if uint32(i) < 8193 {
		goto aD
	}
	fM = Fn3718(m, i, 0)
	a = m.M
	z = fM
e:
	cN = 2147483647
	if uint32(z) < uint32(cN) {
		goto aE
	}
	aR = cN
aF:
	e9 = *(*float64)(unsafe.Add(a, _consts[123]))
	if base.F64_eq(e9, float64(0)) != 0 {
		goto o
	}
	fU = 0
	fV = *(*int32)(unsafe.Add(a, _consts[121]))
	cO = fV << 3
	if cO == fU {
		goto o
	}
	cP = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, cP+aR, cP+base.I32_trunc_sat_f64_u(e9), cO)
o:
	*(*int64)(unsafe.Add(a, _consts[124])) = 195
	fW = 0
	*(*float64)(unsafe.Add(a, _consts[123])) = base.F64_convert_i32_u(aR)
	*(*int32)(unsafe.Add(a, _consts[122])) = i
ay:
	fi = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fi
	*(*int64)(unsafe.Add(a, uint32(c))) = fi
	fX = 0
	fY = *(*int32)(unsafe.Add(a, _consts[121]))
	hn = *(*float64)(unsafe.Add(a, _consts[123]))
	cQ = fY<<3 + base.I32_trunc_sat_f64_u(hn)
	cR = 2147483647
	if uint32(cQ) < uint32(cR) {
		goto aG
	}
	cS = cR
aH:
	cT = d + cS
	cU = cB + cv
	cV = cG + cU
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	fZ = 0
	f0 = *(*int32)(unsafe.Add(a, _consts[121]))
	aS = 1
	T = f0 + aS
	*(*int32)(unsafe.Add(a, _consts[121])) = T
	cW = cu + aS
	if cW != q {
		cu = cW
		cv = cV + aS
		goto au
	}
	f1 = 0
	ho = *(*float64)(unsafe.Add(a, _consts[123]))
	aT = g + 1
	U = d + g<<3
	aU = f1
	cX = T
	bO = ho
aI:
	cY = base.I32_trunc_sat_f64_u(bO)
	cZ = *(*int32)(unsafe.Add(a, uint32(U+cY)))
	if cZ <= aU {
		dc = cY
		aY = cX
		bP = bO
		goto aJ
	}
	f2 = 0
	f3 = *(*int32)(unsafe.Add(a, _consts[121]))
	c0 = (f3 + 1) << 3
	aV = *(*int32)(unsafe.Add(a, _consts[122]))
	if c0 <= aV {
		goto aK
	}
	if aV != 0 {
		goto aL
	}
	H = float64(4096)
aM:
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto p
	}
	c1 = base.I32_trunc_sat_f64_s(H)
aN:
	j = c1
aO:
	if j < c0 {
		j = j << 1
		goto aO
	}
	if uint32(j) < 8193 {
		goto aP
	}
	f5 = Fn3718(m, j, 0)
	a = m.M
	A = f5
f:
	c3 = 2147483647
	if uint32(A) < uint32(c3) {
		goto aQ
	}
	aX = c3
aR:
	fa = *(*float64)(unsafe.Add(a, _consts[123]))
	if base.F64_eq(fa, float64(0)) != 0 {
		goto q
	}
	gd = 0
	ge = *(*int32)(unsafe.Add(a, _consts[121]))
	c4 = ge << 3
	if c4 == gd {
		goto q
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, c5+aX, c5+base.I32_trunc_sat_f64_u(fa), c4)
q:
	*(*int64)(unsafe.Add(a, _consts[124])) = 195
	gf = 0
	*(*float64)(unsafe.Add(a, _consts[123])) = base.F64_convert_i32_u(aX)
	*(*int32)(unsafe.Add(a, _consts[122])) = j
aK:
	fj = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fj
	*(*int64)(unsafe.Add(a, uint32(c))) = fj
	gg = 0
	gh = *(*int32)(unsafe.Add(a, _consts[121]))
	fb = *(*float64)(unsafe.Add(a, _consts[123]))
	c6 = base.I32_trunc_sat_f64_u(fb)
	c7 = gh<<3 + c6
	c8 = 2147483647
	if uint32(c7) < uint32(c8) {
		goto aS
	}
	c9 = c8
aT:
	da = d + c9
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = aU
	gi = 0
	gj = *(*int32)(unsafe.Add(a, _consts[121]))
	db = gj + 1
	*(*int32)(unsafe.Add(a, _consts[121])) = db
	dc = c6
	aY = db
	bP = fb
aJ:
	aZ = *(*int32)(unsafe.Add(a, uint32(U+dc+4)))
	dd = aZ + 1
	if 1114110 < aZ {
		goto aU
	}
	if aT < g+q {
		aT = aT + 1
		U = U + 8
		aU = dd
		cX = aY
		bO = bP
		goto aI
	}
aU:
	if 1114110 < aZ {
		a3 = T
		l = aY
		ai = bP
		goto ah
	}
	de = dd
	df = T
	goto W
n:
	fL = Fn3705(m, G)
	a = m.M
	cL = fL
	goto aB
az:
	G = base.F64_convert_i32_s(aP)
	goto aA
aD:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[105]))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(cM<<1)+uint32(_consts[14]))))
	aQ = cM * 12
	r = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[15])))
	fN = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[16])))
	if uint32(fN) <= uint32(r) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[15]))) = r + S
	fO = 0
	fP = *(*int32)(unsafe.Add(a, _consts[17]))
	fQ = 254
	*(*uint8)(unsafe.Add(a, uint32(fP+int32(uint32(r)>>4)))) = uint8(fQ)
	if S == fO {
		z = r
		goto e
	}
	fR = 0
	fS = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, fS+r, fR, S)
	z = r
	goto e
aV:
	fT = Fn3718(m, S, 0)
	a = m.M
	z = fT
	goto e
aE:
	aR = z
	goto aF
aG:
	cS = cQ
	goto aH
p:
	f4 = Fn3705(m, H)
	a = m.M
	c1 = f4
	goto aN
aL:
	H = base.F64_convert_i32_s(aV)
	goto aM
aP:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[105]))))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c2<<1)+uint32(_consts[14]))))
	aW = c2 * 12
	s = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[15])))
	f6 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[16])))
	if uint32(f6) <= uint32(s) {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[15]))) = s + V
	f7 = 0
	f8 = *(*int32)(unsafe.Add(a, _consts[17]))
	f9 = 254
	*(*uint8)(unsafe.Add(a, uint32(f8+int32(uint32(s)>>4)))) = uint8(f9)
	if V == f7 {
		A = s
		goto f
	}
	ga = 0
	gb = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, gb+s, ga, V)
	A = s
	goto f
aW:
	gc = Fn3718(m, V, 0)
	a = m.M
	A = gc
	goto f
aQ:
	aX = A
	goto aR
aS:
	c9 = c7
	goto aT
k:
	gm = Fn3705(m, I)
	a = m.M
	dh = gm
	goto aa
Y:
	I = base.F64_convert_i32_s(a0)
	goto Z
ac:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[105]))))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(di<<1)+uint32(_consts[14]))))
	a1 = di * 12
	t = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[15])))
	gp = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[16])))
	if uint32(gp) <= uint32(t) {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[15]))) = t + W
	gq = 0
	gr = *(*int32)(unsafe.Add(a, _consts[17]))
	gs = 254
	*(*uint8)(unsafe.Add(a, uint32(gr+int32(uint32(t)>>4)))) = uint8(gs)
	if W == gq {
		B = t
		goto b
	}
	gt = 0
	gu = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, gu+t, gt, W)
	B = t
	goto b
aX:
	gv = Fn3718(m, W, 0)
	a = m.M
	B = gv
	goto b
ad:
	a2 = B
	goto ae
af:
	do = dm
	goto ag
ai:
	dr = l - a3
	if !(1 <= dr) {
		ab = l
		ak = ai
		goto c
	}
	ds = 0
	a4 = ds
	a5 = ds
	dt = l
	bQ = ai
aY:
	du = d + base.I32_trunc_sat_f64_u(bQ)
	dv = 3
	dw = du + (a5+b)<<(uint(dv)%32)
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = du + (a4+a3)<<(uint(dv)%32)
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	if dz < dx {
		goto aZ
	}
	a6 = dz
a0:
	X = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	gD = base.B2i32(X < Y)
	if X < Y {
		goto a1
	}
	a7 = Y
a2:
	if a7 < a6 {
		aa = dt
		aj = bQ
		goto a3
	}
	gE = 0
	gF = *(*int32)(unsafe.Add(a, _consts[121]))
	dA = (gF + 1) << 3
	a8 = *(*int32)(unsafe.Add(a, _consts[122]))
	if dA <= a8 {
		goto a4
	}
	if a8 != 0 {
		goto a5
	}
	J = float64(4096)
a6:
	if base.F64_gt(J, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(J, float64(2.147483648e+09)) == 0 {
		goto r
	}
	dB = base.I32_trunc_sat_f64_s(J)
a7:
	n = dB
a8:
	if n < dA {
		n = n << 1
		goto a8
	}
	if uint32(n) < 8193 {
		goto a9
	}
	gH = Fn3718(m, n, 0)
	a = m.M
	C = gH
g:
	dD = 2147483647
	if uint32(C) < uint32(dD) {
		goto ba
	}
	ba = dD
bb:
	fe = *(*float64)(unsafe.Add(a, _consts[123]))
	if base.F64_eq(fe, float64(0)) != 0 {
		goto s
	}
	gP = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[121]))
	dE = gQ << 3
	if dE == gP {
		goto s
	}
	dF = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, dF+ba, dF+base.I32_trunc_sat_f64_u(fe), dE)
s:
	*(*int64)(unsafe.Add(a, _consts[124])) = 195
	gR = 0
	*(*float64)(unsafe.Add(a, _consts[123])) = base.F64_convert_i32_u(ba)
	*(*int32)(unsafe.Add(a, _consts[122])) = n
a4:
	fl = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fl
	*(*int64)(unsafe.Add(a, uint32(c))) = fl
	gS = 0
	gT = *(*int32)(unsafe.Add(a, _consts[121]))
	ff = *(*float64)(unsafe.Add(a, _consts[123]))
	dG = gT<<3 + base.I32_trunc_sat_f64_u(ff)
	dH = 2147483647
	if uint32(dG) < uint32(dH) {
		goto bc
	}
	dI = dH
bd:
	dJ = d + dI
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(dJ))) = a6
	gU = 0
	gV = *(*int32)(unsafe.Add(a, _consts[121]))
	dK = gV + 1
	*(*int32)(unsafe.Add(a, _consts[121])) = dK
	aa = dK
	aj = ff
a3:
	dL = a5 + gD
	if cs <= dL {
		ab = aa
		ak = aj
		goto c
	}
	dM = a4 + base.B2i32(Y <= X)
	if dM < dr {
		a4 = dM
		a5 = dL
		dt = aa
		bQ = aj
		goto aY
	}
	ab = aa
	ak = aj
	goto c
aZ:
	a6 = dx
	goto a0
a1:
	a7 = X
	goto a2
r:
	gG = Fn3705(m, J)
	a = m.M
	dB = gG
	goto a7
a5:
	J = base.F64_convert_i32_s(a8)
	goto a6
a9:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[105]))))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(dC<<1)+uint32(_consts[14]))))
	a9 = dC * 12
	u = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[15])))
	gI = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[16])))
	if uint32(gI) <= uint32(u) {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[15]))) = u + Z
	gJ = 0
	gK = *(*int32)(unsafe.Add(a, _consts[17]))
	gL = 254
	*(*uint8)(unsafe.Add(a, uint32(gK+int32(uint32(u)>>4)))) = uint8(gL)
	if Z == gJ {
		C = u
		goto g
	}
	gM = 0
	gN = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, gN+u, gM, Z)
	C = u
	goto g
be:
	gO = Fn3718(m, Z, 0)
	a = m.M
	C = gO
	goto g
ba:
	ba = C
	goto bb
bc:
	dI = dG
	goto bd
m:
	bF = eA - b
	eB = bF + b
	if bF < 2 {
		goto bf
	}
	hg = 0
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
	hq = *(*float64)(unsafe.Add(a, _consts[123]))
	bH = base.I32_trunc_sat_f64_u(hq)
	eC = bG + bH
	w = b + 1
bg:
	bI = w << 3
	eD = eC + bI
	hh = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	if w <= b {
		bJ = bI
		goto t
	}
	E = bI
	eF = w + -1
bh:
	eG = eC + E
	eH = *(*int32)(unsafe.Add(a, uint32(eG+-8)))
	if eH <= eE {
		bJ = E
		goto t
	}
	eI = bH + E
	eJ = 2147483647
	if uint32(eI) < uint32(eJ) {
		goto bi
	}
	eK = eJ
bj:
	eL = bG + eK
	hi = *(*int32)(unsafe.Add(a, uint32(eG+-4)))
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = hi
	*(*int32)(unsafe.Add(a, uint32(eL))) = eH
	eM = E + -8
	eN = eF + -1
	if b <= eN {
		E = eM
		eF = eN
		goto bh
	}
	bJ = eM
t:
	eO = bJ + bH
	eP = 2147483647
	if uint32(eO) < uint32(eP) {
		goto bk
	}
	eQ = eP
bl:
	eR = bG + eQ
	*(*int32)(unsafe.Add(a, uint32(eR)+4)) = hh
	*(*int32)(unsafe.Add(a, uint32(eR))) = eE
	eS = w + 1
	if eS < w {
		goto bm
	}
	bK = eS
bn:
	if bK < eB {
		w = bK
		goto bg
	}
bf:
	if bF < 1 {
		bN = b
		goto bo
	}
	hj = 0
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	hr = *(*float64)(unsafe.Add(a, _consts[123]))
	af = base.I32_trunc_sat_f64_u(hr)
	eT = ae + af
	ag = ae + (af + b<<3)
	x = b
	eU = b
bp:
	bL = x << 3
	bM = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	eV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if x <= b {
		goto u
	}
	eW = *(*int32)(unsafe.Add(a, uint32(eT+bL+-4)))
	if eW+1 < eV {
		goto u
	}
	if bM <= eW {
		ah = x
		goto v
	}
	eX = bL + -8
	hk = *(*int32)(unsafe.Add(a, uint32(eT+eX)))
	eY = eX + af
	eZ = 2147483647
	if uint32(eY) < uint32(eZ) {
		goto bq
	}
	e0 = eZ
br:
	e1 = ae + e0
	*(*int32)(unsafe.Add(a, uint32(e1)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(e1))) = hk
	ah = x
v:
	e6 = eU + 1
	if e6 < eB {
		ag = ag + 8
		x = ah
		eU = e6
		goto bp
	}
	bN = ah
bo:
	*(*int32)(unsafe.Add(a, _consts[121])) = bN
	e7 = bN - b
	goto O
bs:
	eA = ad
	goto m
d:
	*(*int32)(unsafe.Add(a, _consts[120])) = bp
	ez = bd + 1
	if ez < bd {
		goto bt
	}
	bE = ez
bu:
	if bE < q {
		dS = d9 + 1
		bc = bp
		bd = bE
		be = ad
		goto ak
	}
	goto bs
at:
	gY = 0
	gZ = *(*int32)(unsafe.Add(a, _consts[121]))
	eo = (gZ + 1) << 3
	bB = *(*int32)(unsafe.Add(a, _consts[122]))
	if eo <= bB {
		goto bv
	}
	if bB != 0 {
		goto bw
	}
	K = float64(4096)
bx:
	if base.F64_gt(K, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(K, float64(2.147483648e+09)) == 0 {
		goto w
	}
	ep = base.I32_trunc_sat_f64_s(K)
by:
	o = ep
bz:
	if o < eo {
		o = o << 1
		goto bz
	}
	if uint32(o) < 8193 {
		goto bA
	}
	g1 = Fn3718(m, o, 0)
	a = m.M
	D = g1
h:
	er = 2147483647
	if uint32(D) < uint32(er) {
		goto bB
	}
	bD = er
bC:
	fg = *(*float64)(unsafe.Add(a, _consts[123]))
	if base.F64_eq(fg, float64(0)) != 0 {
		goto x
	}
	g9 = 0
	ha = *(*int32)(unsafe.Add(a, _consts[121]))
	es = ha << 3
	if es == g9 {
		goto x
	}
	et = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, et+bD, et+base.I32_trunc_sat_f64_u(fg), es)
x:
	*(*int64)(unsafe.Add(a, _consts[124])) = 195
	hb = 0
	*(*float64)(unsafe.Add(a, _consts[123])) = base.F64_convert_i32_u(bD)
	*(*int32)(unsafe.Add(a, _consts[122])) = o
bv:
	fm = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fm
	*(*int64)(unsafe.Add(a, uint32(c))) = fm
	hc = 0
	hd = *(*int32)(unsafe.Add(a, _consts[121]))
	hp = *(*float64)(unsafe.Add(a, _consts[123]))
	eu = hd<<3 + base.I32_trunc_sat_f64_u(hp)
	ev = 2147483647
	if uint32(eu) < uint32(ev) {
		goto bD
	}
	ew = ev
bE:
	ex = d + ew
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = d9
	*(*int32)(unsafe.Add(a, uint32(ex))) = d8
	he = 0
	hf = *(*int32)(unsafe.Add(a, _consts[121]))
	ey = hf + 1
	*(*int32)(unsafe.Add(a, _consts[121])) = ey
	ad = ey
	goto d
w:
	g0 = Fn3705(m, K)
	a = m.M
	ep = g0
	goto by
bw:
	K = base.F64_convert_i32_s(bB)
	goto bx
bA:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[105]))))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(eq<<1)+uint32(_consts[14]))))
	bC = eq * 12
	v = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[15])))
	g2 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[16])))
	if uint32(g2) <= uint32(v) {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[15]))) = v + ac
	g3 = 0
	g4 = *(*int32)(unsafe.Add(a, _consts[17]))
	g5 = 254
	*(*uint8)(unsafe.Add(a, uint32(g4+int32(uint32(v)>>4)))) = uint8(g5)
	if ac == g3 {
		D = v
		goto h
	}
	g6 = 0
	g7 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, g7+v, g6, ac)
	D = v
	goto h
bF:
	g8 = Fn3718(m, ac, 0)
	a = m.M
	D = g8
	goto h
bB:
	bD = D
	goto bC
bD:
	ew = eu
	goto bE
bt:
	bE = 2147483647
	goto bu
bi:
	eK = eI
	goto bj
bk:
	eQ = eO
	goto bl
bm:
	bK = 2147483647
	goto bn
u:
	e2 = bL + af
	e3 = 2147483647
	if uint32(e2) < uint32(e3) {
		goto bG
	}
	e4 = e3
bH:
	e5 = ae + e4
	*(*int32)(unsafe.Add(a, uint32(e5)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(e5))) = eV
	ah = x + 1
	goto v
bq:
	e0 = eY
	goto br
bG:
	e4 = e2
	goto bH
}
func Fn2219(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, aE, aF, L, aG, aH, N, f, O, P, Q, aI, aJ, aK, aL, aM int64
	var R, aN, aO, aP, g, S, T, aQ, aR, o, aS, aT, aU, aV, aW, aX int64
	var U, aY, aZ, a0, a1, a2, h, V, a3, a4, a5, a6, W, a7, a8, a9 int64
	var ba, bb, i, X, bc, bd, p, be, bf, bg, bh, bi, bj, bk, bl int64
	var bm, b, bn, bo, Y, Z, aa, y, q, bp, bq, br, bs, j, bt, ab int32
	var r, ac, ad, s, z, k, bu, bv, bw, bx, by, bz, ae, e, af, ag int32
	var ah, ai, d, t, bA, aj, ak, bB, al, am, bC, bD, bE, an, bF, bG int32
	var A, bH, bI, bJ, B, bK, bL, ao, bM, bN, bO, ap, bP, bQ, bR, C int32
	var bS, bT, bU, aq, bV, u, bW, ar, D, E, F, bX, bY, bZ, G, v int32
	var as, at, b0, H, I, au, av, b1, b2, b3, b4, aw, ax, J, w, b5 int32
	var b6, b7, b8, n, b9, ay, x, az, ca, l, cb, cc, cd, aA, aB, ce int32
	var cf, aC, cg, ch, ci, cj, ck, aD, cl, cm, cn, co, cp, cq int32
	var cr, K, cs, ct, cu, cv, cw, cx, cy float64
	c = 0
	bm = m.G0
	b = bm - 528
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bn != 11 {
		goto m
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aF
	Fn1582(m, b+512, b+336)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 72
	cr = *(*float64)(unsafe.Add(a, uint32(b)+512))
	Y = base.I32_trunc_sat_f64_u(cr)
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[14]))))
	y = Z * 12
	q = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[15])))
	bp = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[16])))
	if uint32(bp) <= uint32(q) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[15]))) = q + aa
	bq = *(*int32)(unsafe.Add(a, _consts[17]))
	br = 72
	*(*uint8)(unsafe.Add(a, uint32(bq+int32(uint32(q)>>4)))) = uint8(br)
	j = q
o:
	bt = 0
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	r = ab + j
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 4
	ac = j + 16
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	base.MemoryFill(m, ab+ac, int32(0), int32(32))
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1)+uint32(_consts[14]))))
	z = ad * 12
	k = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[15])))
	bu = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[16])))
	if uint32(bu) <= uint32(k) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[15]))) = k + s
	bv = *(*int32)(unsafe.Add(a, _consts[17]))
	bw = -2
	*(*uint8)(unsafe.Add(a, uint32(bv+int32(uint32(k)>>4)))) = uint8(bw)
	if s == 0 {
		ae = k
		goto j
	}
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, by+k, bx, s)
	e = k
q:
	if -1 < j {
		ah = j
		goto r
	}
	K = base.F64_convert_i32_u(j)
	if base.F64_lt(K, float64(0)) != 0 {
		goto s
	}
	af = 2147483647
t:
	if base.F64_ne(K, K) != 0 {
		goto u
	}
	ag = af
v:
	ah = ag
r:
	ai = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	t = d + e
	L = 0
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 11
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	if e == ai {
		goto b
	}
	bA = 0
	aj = *(*int32)(unsafe.Add(a, _consts[100]))
	if aj == bA {
		goto b
	}
	ak = int32(uint32(e) >> 4)
	if uint32(e) < uint32(aj) {
		goto w
	}
	bB = *(*int32)(unsafe.Add(a, _consts[114]))
	al = int32(uint32(e) >> 5)
	am = bB + al&134217472 + al&224
	aG = *(*int64)(unsafe.Add(a, uint32(am)))
	aH = *(*int64)(unsafe.Add(a, uint32(am)+16))
	if aG&(int64(1)<<(uint(base.I64_extend_i32_u(ak))%64))&(aH^-1) == 0 {
		goto x
	}
w:
	bC = *(*int32)(unsafe.Add(a, _consts[115]))
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(bC+int32(uint32(e)>>9)))) = uint8(bD)
x:
	bE = *(*int32)(unsafe.Add(a, _consts[17]))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(bE+ak))))
	if an == 11 {
		goto b
	}
	if an == 246 {
		goto b
	}
	bF = 11
	bG = *(*int32)(unsafe.Add(a, _consts[116]))
	A = int32(uint32(e) >> 13)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG+A))))
	switch bH + -1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	cs = *(*float64)(unsafe.Add(a, uint32(l1)))
	ap = d + base.I32_trunc_sat_f64_u(cs)
	bP = *(*int32)(unsafe.Add(a, uint32(ap)))
	bQ = *(*int32)(unsafe.Add(a, uint32(d+bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_sub(base.F64_convert_i32_u(bQ), base.F64_convert_i32_s(bR))
	C = d + Y
	bS = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(bS) < 2 {
		goto A
	}
	bT = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if 1 < uint32(bT) {
		goto B
	}
A:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = N
c:
	P = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Q
	aI = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	bV = Fn3821(m, b+320, b+304)
	a = m.M
	if 0 < bV {
		goto C
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aL
	ct = *(*float64)(unsafe.Add(a, uint32(b)+432))
	u = d + base.I32_trunc_sat_f64_u(ct)
	bW = *(*int32)(unsafe.Add(a, uint32(u)+20))
	aM = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	D = ar
	E = ar
	F = bW
D:
	if D != E {
		goto E
	}
	G = D
	v = F
F:
	as = d + G
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at <= v {
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	H = d + (b0 + v<<3)
	I = v
G:
	g = *(*int64)(unsafe.Add(a, uint32(H)))
	if g != -1 {
		goto H
	}
	au = I + 1
	if at != au {
		H = H + 8
		I = au
		goto G
	}
d:
	m.G0 = b + 528
	return
m:
	Fn3716(m, 42, 58552)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
n:
	bs = Fn3718(m, aa, 72)
	a = m.M
	j = bs
	goto o
j:
	e = ae
	goto q
p:
	bz = Fn3718(m, s, 0)
	a = m.M
	ae = bz
	goto j
s:
	af = -2147483648
	goto t
u:
	ag = 0
	goto v
k:
	bO = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*uint8)(unsafe.Add(a, uint32(bO+int32(uint32(e)>>4)))) = uint8(bF)
	goto b
z:
	if e&8191 != 0 {
		goto b
	}
	goto k
y:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[117]))
	B = bJ + A*12
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	if bK&8 == bI {
		ao = A
		goto I
	}
	bL = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ao = bL
I:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	bN = base.I32_rem_u_s(e-ao<<13, bM)
	if bN == 0 {
		goto k
	}
	goto b
B:
	bU = *(*int32)(unsafe.Add(a, uint32(C)+4))
	f = *(*int64)(unsafe.Add(a, uint32(d+bU)+8))
	if f == 0 {
		O = 0
		*(*int64)(unsafe.Add(a, uint32(b)+520)) = O
		*(*int64)(unsafe.Add(a, uint32(b)+512)) = O
		goto c
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+512)) = f
		goto c
	}
	if f&4398046511104 != 0 {
		aq = b + 512
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto c
J:
	Fn3716(m, 42, 49120)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn3716(m, 42, 49120)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aX
	Fn1581(m, b+512, b+288)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 72
	cv = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cv))
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[14]))))
	J = aw * 12
	w = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[15])))
	b5 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[16])))
	if uint32(b5) <= uint32(w) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[15]))) = w + ax
	b6 = *(*int32)(unsafe.Add(a, _consts[17]))
	b7 = 72
	*(*uint8)(unsafe.Add(a, uint32(b6+int32(uint32(w)>>4)))) = uint8(b7)
	n = w
M:
	b9 = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	x = ay + n
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = b9
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 4
	az = n + 16
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	base.MemoryFill(m, ay+az, int32(0), int32(32))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(n)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = U
	aY = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a0
	Fn1583(m, b+512, b+272, b+256)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_eq(cw, float64(0)) != 0 {
		goto d
	}
	l = d + n
	cx = *(*float64)(unsafe.Add(a, uint32(l1)))
	a1 = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	a2 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
N:
	cb = *(*int32)(unsafe.Add(a, uint32(l)))
	if cb == 0 {
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cc == 0 {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+cd)))
	if h == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(h) {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
f:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a4
	if a2 != 11 {
		goto P
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(cx))+8))
	if aB == 0 {
		goto g
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a6
	ce = Fn2112(m, b+240)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_s(ce)
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	aC = Fn2113(m, b+224, b+208, b+192)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if aC == -1 {
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d+aB+aC<<2)))
	if ch == 0 {
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	if ci == 0 {
		goto h
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cj == 0 {
		goto h
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+ck)))
	if i == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(i) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i
i:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bd
	if a1 != 11 {
		goto K
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = p
	be = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	Fn1602(m, b+496, b+176, b+160, b+144)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
g:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bl
	Fn1583(m, b+512, b+128, b+112)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_ne(cy, float64(0)) != 0 {
		goto N
	}
	goto d
E:
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_s(E)
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	bX = Fn2134(m, b+96, b+80, F)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(u)))
	G = bZ
	v = bX
	goto F
H:
	if 18444492273895866367 < uint64(g) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
l:
	S = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = T
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	Fn2186(m, b+512, b+64, b+48)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_eq(cu, float64(0)) != 0 {
		goto S
	}
	if aM != 11 {
		goto J
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = o
	aS = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn1602(m, b+496, b+32, b+16, b)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
S:
	b3 = *(*int32)(unsafe.Add(a, uint32(u)))
	D = b3
	E = G
	F = I + 1
	goto D
R:
	if g&4398046511104 != 0 {
		av = b + 512
		*(*int64)(unsafe.Add(a, uint32(av)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto l
L:
	b8 = Fn3718(m, ax, 72)
	a = m.M
	n = b8
	goto M
e:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = V
	goto f
O:
	if h&4398046511104 != 0 {
		aA = b + 512
		*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aA))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto f
h:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = X
	goto i
P:
	Fn3716(m, 42, 54920)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if i&4398046511104 != 0 {
		aD = b + 512
		*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto i
}
func Fn2388(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var G, a, H, I, J, K, L, N, O, P, Q, R, S, T, U, V int32
	var W, X, Y, f, g, c, h, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var d, ai, aj, ak, al, i, am, an, ao, ap, aq, ar, as, at, au, av int64
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, j, k, l, n, aU, aV, o, p int64
	var aW, aX, aY, aZ, q, r, a0, a1, a2, a3, s, t, a4, a5, a6, a7 int64
	var a8, a9, u, ba, bb, bc, bd, be, bf, bg, bh, bi, v, w, x, bj int64
	var bk, bl, bm, bn, bo, bp, bq, y, z, A, B, br, bs, bt, bu, C int64
	var D, e, bv, bw, bx, by int64
	var E, F, bz, bA, bB, bC, bD, bE, bF float64
	G = m.G0
	a = G - 2912
	m.G0 = a
	if 33030144 <= uint32(a+864) {
		goto b
	}
	H = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(H-(a+864)) < 131073 {
		goto b
	}
	Fn1438(m, a+864)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = d
	ai = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aj
	Fn3828(m, a+832, a+576, 401624, 1712744)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = al
	Fn2295(m, a+848, a+560)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if 1 < uint64(i+-1) {
		goto f
	}
	E = *(*float64)(unsafe.Add(b, uint32(l2)))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto c
	}
d:
	aC = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aD
	Fn3828(m, a+800, a+432, 370960, 1713032)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aH
	Fn3828(m, a+768, a+416, 371064, 1713104)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aL
	Fn3828(m, a+736, a+400, 370984, 1713176)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aR
	Fn2299(m, a+720, a+384, a+368, a+352)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aT
g:
	j = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = j
	k = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = k
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = l
	n = 1
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = n
	Fn2482(m, a+720, a+336, a+320)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aV
	o = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = o
	p = 1
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = p
	aW = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aX
	Fn2482(m, a+720, a+304, a+288)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aZ
	q = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = q
	r = 1
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = r
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = a1
	Fn2482(m, a+784, a+272, a+256)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = a3
	Fn3828(m, a+720, a+240, 371200, 1713248)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = s
	f = 4
	Fn1522(m, a+720, f)
	b = m.M
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = a5
	g = *(*int32)(unsafe.Add(b, _consts[1]))
	bz = *(*float64)(unsafe.Add(b, uint32(a)+736))
	c = g + base.I32_trunc_sat_f64_u(bz)
	bA = *(*float64)(unsafe.Add(b, uint32(a)+832))
	*(*float64)(unsafe.Add(b, uint32(c)+24)) = bA
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*uint8)(unsafe.Add(b, uint32(c)+16)) = uint8(a6)
	bB = *(*float64)(unsafe.Add(b, uint32(a)+800))
	*(*float64)(unsafe.Add(b, uint32(c)+32)) = bB
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*uint8)(unsafe.Add(b, uint32(c)+17)) = uint8(a7)
	bC = *(*float64)(unsafe.Add(b, uint32(a)+784))
	*(*float64)(unsafe.Add(b, uint32(c)+40)) = bC
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*uint8)(unsafe.Add(b, uint32(c)+18)) = uint8(a8)
	bD = *(*float64)(unsafe.Add(b, uint32(a)+752))
	*(*float64)(unsafe.Add(b, uint32(c)+48)) = bD
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(a9)
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(f)
	h = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[125])))
	if h != 0 {
		goto h
	}
	Z = Fn3796(m, 402864)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = base.F64_convert_i32_u(Z)
	u = 72
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = u
	ba = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bc
	Fn2031(m, a+720, a+224, 1701944, a+208)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
i:
	bd = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = be
	Fn2296(m, a+720, a+192)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bi
	Fn3828(m, a+720, a+176, 401624, 1713320)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = v
	Fn2387(m, a+720, a+160)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = x
	bj = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+840))
	if bk != 1 {
		goto e
	}
	if x != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = 1
	bE = *(*float64)(unsafe.Add(b, uint32(a)+832))
	bF = *(*float64)(unsafe.Add(b, uint32(a)+784))
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = base.F64_add(bE, bF)
j:
	Fn1522(m, a+752, 2)
	b = m.M
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = y
	z = 4645322278144311296
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = A
	B = 4692271699528253440
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = A
	Fn1788(m, a+640, a+112, a+96, 132808088)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bu
	Fn1797(m, a+720, a+80, a+64)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = 4692271699528253440
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = C
	D = 6
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = D
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	*(*int64)(unsafe.Add(b, uint32(a))) = e
	bv = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = by
	Fn2302(m, l0, a+48, a+32, a+16, a)
	b = m.M
	ah = m.ExcPending
	if ah == 0 {
		m.G0 = a + 2912
		return
	}
a:
	return
c:
	ao = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ap
	Fn3828(m, a+800, a+528, 370960, 1712816)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = at
	Fn3828(m, a+768, a+512, 371064, 1712888)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = av
	Fn3828(m, a+736, a+496, 370984, 1712960)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aB
	Fn2386(m, a+832, a+480, a+464, a+448)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto g
f:
	if i == 0 {
		goto d
	}
	am = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = am
	an = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = an
	L = Fn3702(m, a+544)
	b = m.M
	if L == 0 {
		goto d
	}
	goto c
h:
	*(*uint16)(unsafe.Add(b, uint32(c)+6)) = uint16(h)
	goto i
e:
	bl = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bo
	Fn1985(m, a+720, a+144, a+128)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bq
	goto j
}
func Fn2395(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, b, J, K, L, N, O, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, aa, ab, e, ac, ad, ae, af, ag, ah, ai, aj, d int32
	var ak, al, f, am, an, g, ao, ap, aq, ar, as, h, at, au, av, aw int64
	var ax, i, ay, az, aA, aB, aC, j, aD, aE, aF, aG, aH, k, aI, aJ int64
	var aK, aL, aM, l, aN, aO, aP, aQ, aR, n, aS, aT, aU, aV, aW, o int64
	var aX, aY, aZ, a0, a1, p, a2, a3, a4, a5, a6, q, a7, a8, a9, ba int64
	var bb, r, bc, bd, be, bf, bg, s, t, u, v, w, x, y int64
	var z, A, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, B, C, D float64
	var E, F, G, H, c float64
	I = m.G0
	b = I - 2448
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+384)) < 131073 {
		goto n
	}
	Fn1438(m, b+384)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
n:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = al
	Fn2389(m, b+2432, b+368)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if 1 < uint64(f+-1) {
		goto v
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto c
	}
	c = float64(1)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 2448
	return
b:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4638707616191610880
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = g
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ao != g {
		goto w
	}
	bh = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_lt(bh, float64(128)) != 0 {
		goto o
	}
x:
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4665729213955833856
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = o
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aX != o {
		goto y
	}
	bo = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(bo, float64(8192)) != 0 {
		goto p
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4667981013769519104
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = q
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a7 != q {
		goto z
	}
	bq = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(bq, float64(12288)) != 0 {
		goto q
	}
e:
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if s != 1 {
		goto A
	}
	if base.F64_ne(B, float64(161)) != 0 {
		goto f
	}
	c = float64(1)
	goto a
v:
	if f == 0 {
		goto c
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = an
	N = Fn3702(m, b+352)
	a = m.M
	if N == 0 {
		goto c
	}
	c = float64(1)
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4631952216750555136
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = h
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if at != h {
		goto B
	}
	bi = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(bi, float64(48)) != 0 {
		goto r
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4634274385308418048
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = j
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aD != j {
		goto C
	}
	bk = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(bk, float64(65)) != 0 {
		goto s
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4636526185122103296
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = l
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aN != l {
		goto D
	}
	bm = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(bm, float64(97)) != 0 {
		goto t
	}
	c = float64(1)
	goto a
w:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = as
	O = Fn3822(m, b+336, b+320)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O != -1 {
		goto x
	}
	goto o
r:
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4633218854145753088
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = i
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ay != i {
		goto E
	}
	bj = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(bj, float64(57)) == 0 {
		goto g
	}
	c = float64(0)
	goto a
B:
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	Q = Fn3822(m, b+176, b+160)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if 1 < uint32(Q) {
		goto g
	}
	goto r
E:
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	S = Fn3822(m, b+144, b+128)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if 1 <= S {
		goto g
	}
	c = float64(0)
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4636033603912859648
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = k
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aI != k {
		goto F
	}
	bl = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(bl, float64(90)) == 0 {
		goto h
	}
	c = float64(0)
	goto a
C:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	U = Fn3822(m, b+112, b+96)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if 1 < uint32(U) {
		goto h
	}
	goto s
F:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	W = Fn3822(m, b+80, b+64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if 1 <= W {
		goto h
	}
	c = float64(0)
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4638285403726544896
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = n
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aS != n {
		goto G
	}
	bn = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.F64_le(bn, float64(122))
H:
	c = base.F64_convert_i32_u(e ^ 1)
	goto a
D:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	Y = Fn3822(m, b+48, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if uint32(Y) <= 1 {
		goto t
	}
	c = float64(1)
	goto a
G:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	aa = Fn3822(m, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	e = base.B2i32(aa < 1)
	goto H
p:
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4665790236851175424
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = p
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a2 != p {
		goto I
	}
	bp = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(bp, float64(8303)) == 0 {
		goto d
	}
	c = float64(1)
	goto a
y:
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a1
	ac = Fn3822(m, b+304, b+288)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if 1 < uint32(ac) {
		goto d
	}
	goto p
I:
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a6
	ae = Fn3822(m, b+272, b+256)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if 1 <= ae {
		goto d
	}
	c = float64(1)
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4668015648385794048
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = r
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bc != r {
		goto J
	}
	br = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(br, float64(12351)) == 0 {
		goto e
	}
	c = float64(1)
	goto a
z:
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bb
	ag = Fn3822(m, b+240, b+224)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if 1 < uint32(ag) {
		goto e
	}
	goto q
J:
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bg
	ai = Fn3822(m, b+208, b+192)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if 1 <= ai {
		goto e
	}
	c = float64(1)
	goto a
f:
	C = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if t != 1 {
		goto K
	}
	if base.F64_ne(C, float64(167)) != 0 {
		goto i
	}
	c = float64(1)
	goto a
A:
	if base.I32_wrap_i64(s) != 1 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(B) != 161 {
		goto f
	}
	c = float64(1)
	goto a
i:
	D = *(*float64)(unsafe.Add(a, uint32(l1)))
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if u != 1 {
		goto L
	}
	if base.F64_ne(D, float64(171)) != 0 {
		goto j
	}
	c = float64(1)
	goto a
K:
	if base.I32_wrap_i64(t) != 1 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(C) != 167 {
		goto i
	}
	c = float64(1)
	goto a
j:
	E = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if v != 1 {
		goto M
	}
	if base.F64_ne(E, float64(182)) != 0 {
		goto k
	}
	c = float64(1)
	goto a
L:
	if base.I32_wrap_i64(u) != 1 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(D) != 171 {
		goto j
	}
	c = float64(1)
	goto a
k:
	F = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w != 1 {
		goto N
	}
	if base.F64_ne(F, float64(183)) != 0 {
		goto l
	}
	c = float64(1)
	goto a
M:
	if base.I32_wrap_i64(v) != 1 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(E) != 182 {
		goto k
	}
	c = float64(1)
	goto a
l:
	G = *(*float64)(unsafe.Add(a, uint32(l1)))
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x != 1 {
		goto O
	}
	if base.F64_ne(G, float64(187)) != 0 {
		goto m
	}
	c = float64(1)
	goto a
N:
	if base.I32_wrap_i64(w) != 1 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(F) != 183 {
		goto l
	}
	c = float64(1)
	goto a
m:
	H = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if y != 1 {
		goto P
	}
	d = base.F64_eq(H, float64(191))
u:
	c = base.F64_convert_i32_u(d)
	goto a
O:
	if base.I32_wrap_i64(x) != 1 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(G) != 187 {
		goto m
	}
	c = float64(1)
	goto a
P:
	if base.I32_wrap_i64(y) != 1 {
		d = 0
		goto u
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(H) == 191)
	goto u
}
func Fn3869(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var dW, b, bq, br, bs, bt, bu, bv, u, ap, bw, v, aq, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, R, bI, bJ, w, bK, bL int32
	var bM, x, y, h, bN, S, bO, o, bP, bQ, bR, bS, ar, as, dX, dY int64
	var at, au, bT, bU, av, aw, dZ, d0, bV, z, e, p, ax, i, bW, d int64
	var bX, A, B, bY, bZ, T, b0, b1, b2, b3, b4, ay, d1, az, C, b5 int64
	var b6, U, b7, b8, b9, ca, cb, d2, d3, D, cc, E, cd, ce, V, cf int64
	var cg, ch, ci, cj, aA, d4, aB, F, ck, cl, W, cm, cn, co, cp, cq int64
	var d5, d6, G, cr, H, cs, ct, X, cu, cv, cw, cx, cy, aC, d7, aD int64
	var I, cz, cA, Y, cB, cC, cD, cE, cF, d8, d9, J, cG, K, cH, cI int64
	var Z, cJ, cK, cL, cM, cN, aE, ea, aF, L, cO, cP, aa, cQ, cR, cS int64
	var cT, cU, eb, ec, N, cV, O, cW, cX, ab, cY, cZ, c0, c1, c2, aG int64
	var ed, aH, P, c3, c4, ac, c5, c6, c7, c8, c9, da, db, c, ad, aI int64
	var ee, ef, dc, dd, j, de, df, dg, q, k, dh, aJ, di, dj, aK, aL int64
	var dk, dl, aM, aN, dm, aO, dn, do, dp, dq, dr, aP, ds, dt, aQ, aR int64
	var du, dv, aS, aT, dw, aU, aV, dx, ae, dy, af, dz, ag, aW, ah, ai int64
	var aX, aY, dA, aZ, a0, a1, a2, dB, a3, a4, dC, a5, a6, a7, a8, dD int64
	var dE, a9, Q, l, n, ba, aj, bb, dF, bc, bd, be, dG, bf, dH, dI int64
	var ak, r, bg, al, bh, dJ, bi, bj, bk, dK, bl, bm, dL, s, t, am int64
	var an, dM, dN, dO, dP, dQ, dR, bn, ao, dS, bo, bp, eg, eh, dT, dU int64
	var dV, f, g int64
	dW = m.G0
	b = dW - 208
	m.G0 = b
	bM = 281474976710655
	x = l4 & bM
	y = l2 & bM
	h = (l4 ^ l2) & int64(-9223372036854775807-1)
	bN = 48
	bq = 32767
	br = base.I32_wrap_i64(int64(uint64(l4)>>(uint(bN)%64))) & bq
	bs = base.I32_wrap_i64(int64(uint64(l2)>>(uint(bN)%64))) & bq
	if uint32(bs+-32767) < 4294934530 {
		goto g
	}
	if 4294934530 <= uint32(br+-32767) {
		z = l1
		e = l3
		p = x
		ax = y
		aq = 0
		goto b
	}
g:
	S = l2 & 9223372036854775807
	bO = 9223090561878065152
	if S == bO {
		goto h
	}
	bt = base.B2i32(uint64(S) < uint64(bO))
i:
	if bt != 0 {
		goto j
	}
	f = l1
	g = l2 | 140737488355328
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	m.G0 = b + 208
	return
b:
	bx = b + 160
	i = p | 281474976710656
	bW = i << 15
	d = int64(uint64(e)>>49) | bW
	bX = 0
	A = 8432131806905394308 - d
	B = 32
	bY = int64(uint64(A) >> (uint(B) % 64))
	bZ = int64(uint64(d) >> (uint(B) % 64))
	T = 4294967295
	b0 = A & T
	b1 = d & T
	b2 = b0 * b1
	b3 = int64(uint64(b2)>>(uint(B)%64)) + b0*bZ
	b4 = b3&T + bY*b1
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = bX*d + bX*A + bY*bZ + int64(uint64(b3)>>(uint(B)%64)) + int64(uint64(b4)>>(uint(B)%64))
	*(*int64)(unsafe.Add(a, uint32(bx))) = b4<<(uint(B)%64) | b2&T
	by = b + 144
	ay = 0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	az = ay - d1
	C = 32
	b5 = int64(uint64(A) >> (uint(C) % 64))
	b6 = int64(uint64(az) >> (uint(C) % 64))
	U = 4294967295
	b7 = A & U
	b8 = az & U
	b9 = b7 * b8
	ca = int64(uint64(b9)>>(uint(C)%64)) + b7*b6
	cb = ca&U + b5*b8
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = ay*az + ay*A + b5*b6 + int64(uint64(ca)>>(uint(C)%64)) + int64(uint64(cb)>>(uint(C)%64))
	*(*int64)(unsafe.Add(a, uint32(by))) = cb<<(uint(C)%64) | b9&U
	bz = b + 128
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	D = int64(uint64(d2)>>63) | d3<<1
	cc = 0
	E = 32
	cd = int64(uint64(d) >> (uint(E) % 64))
	ce = int64(uint64(D) >> (uint(E) % 64))
	V = 4294967295
	cf = d & V
	cg = D & V
	ch = cf * cg
	ci = int64(uint64(ch)>>(uint(E)%64)) + cf*ce
	cj = ci&V + cd*cg
	*(*int64)(unsafe.Add(a, uint32(bz)+8)) = cc*D + cc*d + cd*ce + int64(uint64(ci)>>(uint(E)%64)) + int64(uint64(cj)>>(uint(E)%64))
	*(*int64)(unsafe.Add(a, uint32(bz))) = cj<<(uint(E)%64) | ch&V
	bA = b + 112
	aA = 0
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	aB = aA - d4
	F = 32
	ck = int64(uint64(aB) >> (uint(F) % 64))
	cl = int64(uint64(D) >> (uint(F) % 64))
	W = 4294967295
	cm = aB & W
	cn = D & W
	co = cm * cn
	cp = int64(uint64(co)>>(uint(F)%64)) + cm*cl
	cq = cp&W + ck*cn
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = aA*D + aA*aB + ck*cl + int64(uint64(cp)>>(uint(F)%64)) + int64(uint64(cq)>>(uint(F)%64))
	*(*int64)(unsafe.Add(a, uint32(bA))) = cq<<(uint(F)%64) | co&W
	bB = b + 96
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	G = int64(uint64(d5)>>63) | d6<<1
	cr = 0
	H = 32
	cs = int64(uint64(d) >> (uint(H) % 64))
	ct = int64(uint64(G) >> (uint(H) % 64))
	X = 4294967295
	cu = d & X
	cv = G & X
	cw = cu * cv
	cx = int64(uint64(cw)>>(uint(H)%64)) + cu*ct
	cy = cx&X + cs*cv
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = cr*G + cr*d + cs*ct + int64(uint64(cx)>>(uint(H)%64)) + int64(uint64(cy)>>(uint(H)%64))
	*(*int64)(unsafe.Add(a, uint32(bB))) = cy<<(uint(H)%64) | cw&X
	bC = b + 80
	aC = 0
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	aD = aC - d7
	I = 32
	cz = int64(uint64(aD) >> (uint(I) % 64))
	cA = int64(uint64(G) >> (uint(I) % 64))
	Y = 4294967295
	cB = aD & Y
	cC = G & Y
	cD = cB * cC
	cE = int64(uint64(cD)>>(uint(I)%64)) + cB*cA
	cF = cE&Y + cz*cC
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = aC*G + aC*aD + cz*cA + int64(uint64(cE)>>(uint(I)%64)) + int64(uint64(cF)>>(uint(I)%64))
	*(*int64)(unsafe.Add(a, uint32(bC))) = cF<<(uint(I)%64) | cD&Y
	bD = b + 64
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	J = int64(uint64(d8)>>63) | d9<<1
	cG = 0
	K = 32
	cH = int64(uint64(d) >> (uint(K) % 64))
	cI = int64(uint64(J) >> (uint(K) % 64))
	Z = 4294967295
	cJ = d & Z
	cK = J & Z
	cL = cJ * cK
	cM = int64(uint64(cL)>>(uint(K)%64)) + cJ*cI
	cN = cM&Z + cH*cK
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = cG*J + cG*d + cH*cI + int64(uint64(cM)>>(uint(K)%64)) + int64(uint64(cN)>>(uint(K)%64))
	*(*int64)(unsafe.Add(a, uint32(bD))) = cN<<(uint(K)%64) | cL&Z
	bE = b + 48
	aE = 0
	ea = *(*int64)(unsafe.Add(a, uint32(b)+72))
	aF = aE - ea
	L = 32
	cO = int64(uint64(aF) >> (uint(L) % 64))
	cP = int64(uint64(J) >> (uint(L) % 64))
	aa = 4294967295
	cQ = aF & aa
	cR = J & aa
	cS = cQ * cR
	cT = int64(uint64(cS)>>(uint(L)%64)) + cQ*cP
	cU = cT&aa + cO*cR
	*(*int64)(unsafe.Add(a, uint32(bE)+8)) = aE*J + aE*aF + cO*cP + int64(uint64(cT)>>(uint(L)%64)) + int64(uint64(cU)>>(uint(L)%64))
	*(*int64)(unsafe.Add(a, uint32(bE))) = cU<<(uint(L)%64) | cS&aa
	bF = b + 32
	eb = *(*int64)(unsafe.Add(a, uint32(b)+48))
	ec = *(*int64)(unsafe.Add(a, uint32(b)+56))
	N = int64(uint64(eb)>>63) | ec<<1
	cV = 0
	O = 32
	cW = int64(uint64(d) >> (uint(O) % 64))
	cX = int64(uint64(N) >> (uint(O) % 64))
	ab = 4294967295
	cY = d & ab
	cZ = N & ab
	c0 = cY * cZ
	c1 = int64(uint64(c0)>>(uint(O)%64)) + cY*cX
	c2 = c1&ab + cW*cZ
	*(*int64)(unsafe.Add(a, uint32(bF)+8)) = cV*N + cV*d + cW*cX + int64(uint64(c1)>>(uint(O)%64)) + int64(uint64(c2)>>(uint(O)%64))
	*(*int64)(unsafe.Add(a, uint32(bF))) = c2<<(uint(O)%64) | c0&ab
	bG = b + 16
	aG = 0
	ed = *(*int64)(unsafe.Add(a, uint32(b)+40))
	aH = aG - ed
	P = 32
	c3 = int64(uint64(aH) >> (uint(P) % 64))
	c4 = int64(uint64(N) >> (uint(P) % 64))
	ac = 4294967295
	c5 = aH & ac
	c6 = N & ac
	c7 = c5 * c6
	c8 = int64(uint64(c7)>>(uint(P)%64)) + c5*c4
	c9 = c8&ac + c3*c6
	*(*int64)(unsafe.Add(a, uint32(bG)+8)) = aG*N + aG*aH + c3*c4 + int64(uint64(c8)>>(uint(P)%64)) + int64(uint64(c9)>>(uint(P)%64))
	*(*int64)(unsafe.Add(a, uint32(bG))) = c9<<(uint(P)%64) | c7&ac
	bH = aq + (bs - br)
	da = 2
	db = z << (uint(da) % 64)
	c = 32
	ad = int64(uint64(db) >> (uint(c) % 64))
	aI = 0
	ee = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ef = *(*int64)(unsafe.Add(a, uint32(b)+24))
	dc = -1
	dd = int64(uint64(ee)>>63) | ef<<1 + dc
	j = int64(uint64(dd) >> (uint(c) % 64))
	de = e << 15
	df = int64(uint64(de) >> (uint(c) % 64))
	dg = j * df
	q = 4294967295
	k = dd & q
	dh = d & q
	aJ = dg + k*dh
	di = de & 4294934528
	dj = j * di
	aK = dj + k*df
	aL = aJ + (int64(uint64(aK)>>(uint(c)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(aK) < uint64(dj)))<<(uint(c)%64))
	dk = j * dh
	dl = int64(uint64(bW) >> (uint(c) % 64))
	aM = dk + k*dl
	aN = aL + aM<<(uint(c)%64)
	dm = aK << (uint(c) % 64)
	aO = aN + base.I64_extend_i32_u(base.B2i32(uint64(dm+k*di) < uint64(dm)))
	dn = aI - aO
	do = int64(uint64(dn) >> (uint(c) % 64))
	dp = do * j
	dq = aI - (int64(uint64(aM)>>(uint(c)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(aM) < uint64(dk)))<<(uint(c)%64) + j*dl + (base.I64_extend_i32_u(base.B2i32(uint64(aJ) < uint64(dg))) + base.I64_extend_i32_u(base.B2i32(uint64(aL) < uint64(aJ))) + base.I64_extend_i32_u(base.B2i32(uint64(aN) < uint64(aL))) + base.I64_extend_i32_u(base.B2i32(uint64(aO) < uint64(aN)))) + base.I64_extend_i32_u(base.B2i32(aO != aI)))
	dr = dq & q
	aP = dp + dr*k
	ds = dn & q
	dt = ds * j
	aQ = dt + do*k
	aR = aP + (int64(uint64(aQ)>>(uint(c)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(aQ) < uint64(dt)))<<(uint(c)%64))
	du = dr * j
	dv = int64(uint64(dq) >> (uint(c) % 64))
	aS = du + dv*k
	aT = aR + aS<<(uint(c)%64)
	dw = aQ << (uint(c) % 64)
	aU = aT + base.I64_extend_i32_u(base.B2i32(uint64(dw+ds*k) < uint64(dw)))
	aV = aU + -2
	dx = base.I64_extend_i32_u(base.B2i32(uint64(aP) < uint64(dp))) + base.I64_extend_i32_u(base.B2i32(uint64(aR) < uint64(aP))) + base.I64_extend_i32_u(base.B2i32(uint64(aT) < uint64(aR))) + (int64(uint64(aS)>>(uint(c)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(aS) < uint64(du)))<<(uint(c)%64) + dv*j) + base.I64_extend_i32_u(base.B2i32(uint64(aU) < uint64(aT))) + base.I64_extend_i32_u(base.B2i32(uint64(aV) < uint64(aU))) + dc
	ae = int64(uint64(dx) >> (uint(c) % 64))
	dy = ad * ae
	af = int64(uint64(aV) >> (uint(c) % 64))
	dz = ax << (uint(da) % 64)
	ag = int64(uint64(dz)>>(uint(c)%64)) | 262144
	aW = dy + af*ag
	ah = dx & q
	ai = (int64(uint64(z)>>62) | dz) & q
	aX = aW + ah*ai
	aY = aV & q
	dA = aY * ai
	aZ = dA + af*ad
	a0 = db & 4294967292
	a1 = aZ + ah*a0
	a2 = aX + (base.I64_extend_i32_u(base.B2i32(uint64(aZ) < uint64(dA))) + base.I64_extend_i32_u(base.B2i32(uint64(a1) < uint64(aZ))))
	dB = ah * ag
	a3 = dB + ai*ae
	a4 = a2 + a3<<(uint(c)%64)
	dC = aY * ag
	a5 = dC + af*ai
	a6 = a5 + a0*ae
	a7 = a6 + ah*ad
	a8 = a4 + (int64(uint64(a7)>>(uint(c)%64)) | (base.I64_extend_i32_u(base.B2i32(uint64(a5) < uint64(dC)))+base.I64_extend_i32_u(base.B2i32(uint64(a6) < uint64(a5)))+base.I64_extend_i32_u(base.B2i32(uint64(a7) < uint64(a6))))<<(uint(c)%64))
	dD = aY * ad
	dE = dD + af*a0
	a9 = a1 + (int64(uint64(dE)>>(uint(c)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(dE) < uint64(dD)))<<(uint(c)%64))
	Q = a8 + (base.I64_extend_i32_u(base.B2i32(uint64(a9) < uint64(a1))) + base.I64_extend_i32_u(base.B2i32(uint64(a9+a7<<(uint(c)%64)) < uint64(a9))))
	l = base.I64_extend_i32_u(base.B2i32(uint64(aW) < uint64(dy))) + base.I64_extend_i32_u(base.B2i32(uint64(aX) < uint64(aW))) + ag*ae + base.I64_extend_i32_u(base.B2i32(uint64(a2) < uint64(aX))) + (base.I64_extend_i32_u(base.B2i32(uint64(a3) < uint64(dB)))<<(uint(c)%64) | int64(uint64(a3)>>(uint(c)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(a4) < uint64(a2))) + base.I64_extend_i32_u(base.B2i32(uint64(a8) < uint64(a4))) + base.I64_extend_i32_u(base.B2i32(uint64(Q) < uint64(a8)))
	if 562949953421312 <= uint64(l) {
		goto k
	}
	n = 32
	ba = int64(uint64(Q) >> (uint(n) % 64))
	aj = 4294967295
	bb = e & aj
	dF = ba * bb
	bc = Q & aj
	bd = int64(uint64(e) >> (uint(n) % 64))
	be = dF + bc*bd
	dG = be << (uint(n) % 64)
	bf = dG + bc*bb
	dH = 0
	s = dH - bf
	t = Q
	am = l
	R = bH + -1
	an = z<<49 - (base.I64_extend_i32_u(base.B2i32(uint64(bf) < uint64(dG))) + (int64(uint64(be)>>(uint(n)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(be) < uint64(dF)))<<(uint(n)%64) + (bc*(p&aj) + ba*bd + l&aj*bb)) + (e*int64(uint64(l)>>(uint(n)%64))+Q*int64(uint64(i)>>(uint(n)%64))+ba*p+bd*l)<<(uint(n)%64)) - base.I64_extend_i32_u(base.B2i32(bf != dH))
l:
	if R <= 16383 {
		goto m
	}
	f = 0
	g = h | 9223090561878065152
	goto a
j:
	o = l4 & 9223372036854775807
	bP = 9223090561878065152
	if o == bP {
		goto n
	}
	bu = base.B2i32(uint64(o) < uint64(bP))
o:
	if bu != 0 {
		goto p
	}
	f = l3
	g = l4 | 140737488355328
	goto a
h:
	bt = base.B2i32(l1 == 0)
	goto i
p:
	if l1|(S^9223090561878065152) != 0 {
		goto q
	}
	if base.B2i32(l3|(o^9223090561878065152) == 0) == 0 {
		goto r
	}
	f = 0
	g = 9223231299366420480
	goto a
n:
	bu = base.B2i32(l3 == 0)
	goto o
c:
	f = 0
	g = bV
	goto a
q:
	if l3|(o^9223090561878065152) == 0 {
		bV = h
		goto c
	}
	if l1|S != 0 {
		goto s
	}
	if l3|o == 0 {
		goto t
	}
	bQ = h
u:
	f = 0
	g = bQ
	goto a
r:
	bV = h | 9223090561878065152
	goto c
s:
	if l3|o != 0 {
		goto v
	}
	f = 0
	g = h | 9223090561878065152
	goto a
t:
	bQ = 9223231299366420480
	goto u
v:
	if 281474976710656 <= uint64(S) {
		at = l1
		au = y
		ap = 0
		goto w
	}
	bv = b + 192
	if y != 0 {
		goto x
	}
	bR = base.I64_clz(l1) + 64
y:
	u = (base.I32_wrap_i64(bR) + -15) & 255
	if u <= 63 {
		goto z
	}
	ar = 0
	as = l1 << (uint(base.I64_extend_i32_u(u)) % 64)
d:
	*(*int64)(unsafe.Add(a, uint32(bv))) = ar
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = as
	dX = *(*int64)(unsafe.Add(a, uint32(b)+200))
	dY = *(*int64)(unsafe.Add(a, uint32(b)+192))
	at = dY
	au = dX
	ap = 1 - u
w:
	if 281474976710656 <= uint64(o) {
		z = at
		e = l3
		p = x
		ax = au
		aq = ap
		goto b
	}
	bw = b + 176
	if x != 0 {
		goto A
	}
	bT = base.I64_clz(l3) + 64
B:
	v = (base.I32_wrap_i64(bT) + -15) & 255
	if v <= 63 {
		goto C
	}
	av = 0
	aw = l3 << (uint(base.I64_extend_i32_u(v)) % 64)
e:
	*(*int64)(unsafe.Add(a, uint32(bw))) = av
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = aw
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+184))
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	z = at
	e = d0
	p = dZ
	ax = au
	aq = v + ap + -1
	goto b
x:
	bR = base.I64_clz(y)
	goto y
z:
	if u == 0 {
		ar = l1
		as = y
		goto d
	}
	bS = base.I64_extend_i32_u(u)
	ar = l1 << (uint(bS) % 64)
	as = int64(uint64(l1)>>(uint(base.I64_extend_i32_u(0-u))%64)) | y<<(uint(bS)%64)
	goto d
A:
	bT = base.I64_clz(x)
	goto B
C:
	if v == 0 {
		av = l3
		aw = x
		goto e
	}
	bU = base.I64_extend_i32_u(v)
	av = l3 << (uint(bU) % 64)
	aw = int64(uint64(l3)>>(uint(base.I64_extend_i32_u(0-v))%64)) | x<<(uint(bU)%64)
	goto e
k:
	dI = 1
	ak = int64(uint64(Q)>>(uint(dI)%64)) | l<<63
	r = 32
	bg = int64(uint64(ak) >> (uint(r) % 64))
	al = 4294967295
	bh = e & al
	dJ = bg * bh
	bi = ak & al
	bj = int64(uint64(e) >> (uint(r) % 64))
	bk = dJ + bi*bj
	dK = bk << (uint(r) % 64)
	bl = dK + bi*bh
	bm = int64(uint64(l) >> (uint(dI) % 64))
	dL = 0
	s = dL - bl
	t = ak
	am = bm
	R = bH
	an = z<<48 - (base.I64_extend_i32_u(base.B2i32(uint64(bl) < uint64(dK))) | (ak*int64(uint64(i)>>(uint(r)%64))+e*int64(uint64(l)>>33)+bj*bm+bg*p)<<(uint(r)%64) + (int64(uint64(bk)>>(uint(r)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(bk) < uint64(dJ)))<<(uint(r)%64) + (bm&al*bh + bg*bj + bi*(p&al)))) - base.I64_extend_i32_u(base.B2i32(bl != dL))
	goto l
m:
	bI = R + 16383
	if -16383 < R {
		goto D
	}
	if bI != 0 {
		goto E
	}
	dM = 1
	dN = an<<(uint(dM)%64) | int64(uint64(s)>>63)
	if dN == i {
		goto F
	}
	bJ = base.B2i32(uint64(i) < uint64(dN))
G:
	dO = t + base.I64_extend_i32_u(bJ)
	dP = am&281474976710655 + base.I64_extend_i32_u(base.B2i32(uint64(dO) < uint64(t)))
	if uint64(dP) < 281474976710656 {
		goto H
	}
	f = 0
	g = h | 281474976710656
	goto a
I:
	f = 0
	g = h
	goto a
D:
	dT = 1
	dU = an<<(uint(dT)%64) | int64(uint64(s)>>63)
	if dU == i {
		goto J
	}
	bL = base.B2i32(uint64(i) <= uint64(dU))
K:
	dV = t + base.I64_extend_i32_u(bL)
	f = dV
	g = am&281474976710655 | h + base.I64_extend_i32_u(base.B2i32(uint64(dV) < uint64(t))) + base.I64_extend_i32_u(bI)<<48
	goto a
E:
	w = (2 - R) & 127
	if 112 < uint32(w) {
		goto I
	}
	dQ = 1
	dR = an<<(uint(dQ)%64) | int64(uint64(s)>>63)
	if dR == i {
		goto L
	}
	bK = base.B2i32(uint64(i) < uint64(dR))
M:
	bn = t + base.I64_extend_i32_u(bK)
	ao = am + base.I64_extend_i32_u(base.B2i32(uint64(bn) < uint64(t)))
	if w <= 63 {
		goto N
	}
	bo = int64(uint64(ao) >> (uint(base.I64_extend_i32_u(w)) % 64))
	bp = 0
f:
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	eg = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eh = *(*int64)(unsafe.Add(a, uint32(b)))
	f = eh
	g = eg&281474976710655 | h
	goto a
H:
	f = dO
	g = dP | h
	goto a
F:
	bJ = base.B2i32(uint64(e) < uint64(s<<(uint(dM)%64)))
	goto G
L:
	bK = base.B2i32(uint64(e) < uint64(s<<(uint(dQ)%64)))
	goto M
N:
	if w == 0 {
		bo = bn
		bp = ao
		goto f
	}
	dS = base.I64_extend_i32_u(w)
	bo = ao<<(uint(base.I64_extend_i32_u(0-w))%64) | int64(uint64(bn)>>(uint(dS)%64))
	bp = int64(uint64(ao) >> (uint(dS) % 64))
	goto f
J:
	bL = base.B2i32(uint64(e) <= uint64(s<<(uint(dT)%64)))
	goto K
}
